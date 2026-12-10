package pulse

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Errors returned by Submit.
var (
	ErrTooShort  = errors.New("write a few words first")
	ErrCategory  = errors.New("pick what kind of feedback this is")
	ErrRateLimit = errors.New("that's a lot of feedback for now: try again later")
	ErrDuplicate = errors.New("you've already sent this one")
)

// Config is the remote switch for sending (afked.ai/pulse.json). An empty
// endpoint or Enabled=false keeps feedback queued on the PC.
type Config struct {
	Enabled  bool   `json:"enabled"`
	Endpoint string `json:"endpoint"`
}

// Usable reports whether feedback can be sent now.
func (c Config) Usable() bool {
	return c.Enabled && strings.HasPrefix(c.Endpoint, "https://")
}

type queued struct {
	Sub      Submission `json:"submission"`
	Attempts int        `json:"attempts"`
	NextTry  time.Time  `json:"nextTry"`
}

type sentRecord struct {
	At   time.Time `json:"at"`
	Hash string    `json:"hash"` // normalised text, to spot duplicates
}

type state struct {
	InstallID string       `json:"installId"`
	Queue     []queued     `json:"queue"`
	Recent    []sentRecord `json:"recent"` // accepted submissions, last 24 h (rate limit + duplicates)
	Delivered int          `json:"delivered"`
}

// Outbox holds feedback on the PC until it is delivered. Safe for
// concurrent use. The file lives in the app's data folder.
type Outbox struct {
	Path       string
	AppVersion string
	Client     *http.Client
	Now        func() time.Time
	Config     func() Config // nil or unusable: keep queued

	mu sync.Mutex
	st state
	ok bool // loaded
}

const (
	maxQueued = 50
	maxAge    = 30 * 24 * time.Hour // undelivered feedback older than this is dropped
)

func (o *Outbox) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o *Outbox) load() {
	if o.ok {
		return
	}
	o.ok = true
	if b, err := os.ReadFile(o.Path); err == nil {
		_ = json.Unmarshal(b, &o.st)
	}
}

func (o *Outbox) save() error {
	if err := os.MkdirAll(filepath.Dir(o.Path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(o.st, "", " ")
	tmp := o.Path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, o.Path)
}

// InstallID returns this install's random feedback ID, creating it once.
func (o *Outbox) InstallID() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.load()
	if o.st.InstallID == "" {
		o.st.InstallID = NewID()
		_ = o.save()
	}
	return o.st.InstallID
}

// ResetInstallID replaces the install ID with a new random one.
func (o *Outbox) ResetInstallID() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.load()
	o.st.InstallID = NewID()
	_ = o.save()
}

// Pending is the number of submissions waiting to be delivered.
func (o *Outbox) Pending() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.load()
	return len(o.st.Queue)
}

func textHash(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// Build makes the submission exactly as it would be sent (used by the
// preview and by Submit). diag is attached only when includeDiag is true.
func (o *Outbox) Build(cat Category, text string, includeDiag bool, diag *Diagnostics) Submission {
	s := Submission{
		ID: NewID(), CreatedAt: o.now().UTC().Truncate(time.Second), Category: cat,
		Text: SanitizeText(text), AppVersion: field(o.AppVersion), InstallID: o.InstallID(),
	}
	if includeDiag {
		s.Diagnostics = diag.Sanitize()
	}
	return s
}

// Preview returns the JSON a submission would send, for the player to read
// before sending.
func Preview(s Submission) string {
	b, _ := json.MarshalIndent(s, "", "  ")
	return string(b)
}

// Submit validates, rate-limits and queues a submission. It never sends
// on the caller's goroutine; call Flush (the app does, in the background).
func (o *Outbox) Submit(s Submission) error {
	if !s.Category.Valid() {
		return ErrCategory
	}
	if len([]rune(s.Text)) < MinTextRunes {
		return ErrTooShort
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.load()
	now := o.now()
	keep := o.st.Recent[:0]
	hour, day := 0, 0
	h := textHash(s.Text)
	for _, r := range o.st.Recent {
		if now.Sub(r.At) >= DuplicateAfter {
			continue
		}
		keep = append(keep, r)
		day++
		if now.Sub(r.At) < time.Hour {
			hour++
		}
		if r.Hash == h {
			return ErrDuplicate
		}
	}
	o.st.Recent = keep
	if hour >= PerHour || day >= PerDay {
		return ErrRateLimit
	}
	o.st.Recent = append(o.st.Recent, sentRecord{At: now, Hash: h})
	o.st.Queue = append(o.st.Queue, queued{Sub: s, NextTry: now})
	if len(o.st.Queue) > maxQueued {
		o.st.Queue = o.st.Queue[len(o.st.Queue)-maxQueued:]
	}
	return o.save()
}

// backoff after a failed delivery: 1 min, 5 min, 30 min, 2 h, then 6 h.
func backoff(attempts int) time.Duration {
	steps := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}
	if attempts-1 < len(steps) {
		return steps[max(attempts-1, 0)]
	}
	return 6 * time.Hour
}

// Flush delivers what is due. It returns how many were delivered. Without a
// usable Config nothing is sent and nothing is lost.
func (o *Outbox) Flush(ctx context.Context) (int, error) {
	if o.Config == nil {
		return 0, nil
	}
	cfg := o.Config()
	if !cfg.Usable() {
		return 0, nil
	}
	o.mu.Lock()
	o.load()
	now := o.now()
	var due []queued
	var rest []queued
	for _, q := range o.st.Queue {
		switch {
		case now.Sub(q.Sub.CreatedAt) > maxAge:
			// too old: dropped
		case !now.Before(q.NextTry):
			due = append(due, q)
		default:
			rest = append(rest, q)
		}
	}
	o.mu.Unlock()

	sent := 0
	var lastErr error
	for _, q := range due {
		err := o.send(ctx, cfg.Endpoint, q.Sub)
		switch {
		case err == nil:
			sent++
		case errors.Is(err, errRejected):
			lastErr = err // the service refused it for good (malformed, too large): drop
		default:
			lastErr = err
			q.Attempts++
			q.NextTry = o.now().Add(backoff(q.Attempts))
			rest = append(rest, q)
		}
	}
	o.mu.Lock()
	// Keep anything submitted while we were sending.
	inFlight := map[string]bool{}
	for _, q := range due {
		inFlight[q.Sub.ID] = true
	}
	for _, q := range o.st.Queue {
		if !inFlight[q.Sub.ID] && !containsID(rest, q.Sub.ID) && o.now().Sub(q.Sub.CreatedAt) <= maxAge {
			rest = append(rest, q)
		}
	}
	o.st.Queue = rest
	o.st.Delivered += sent
	err := o.save()
	o.mu.Unlock()
	if err != nil {
		return sent, err
	}
	return sent, lastErr
}

func containsID(qs []queued, id string) bool {
	for _, q := range qs {
		if q.Sub.ID == id {
			return true
		}
	}
	return false
}

var errRejected = errors.New("feedback rejected by the service")

func (o *Outbox) send(ctx context.Context, endpoint string, s Submission) error {
	body, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("%w: %v", errRejected, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AFKed/"+o.AppVersion+" (+https://afked.ai; feedback)")
	c := o.Client
	if c == nil {
		c = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return fmt.Errorf("feedback service: HTTP %d", resp.StatusCode)
	default:
		return fmt.Errorf("%w: HTTP %d", errRejected, resp.StatusCode)
	}
}

// Endpoint is where feedback is sent (the AFKed Pulse Worker). Empty until
// the founder approves and creates the free Cloudflare account; until then
// feedback waits on the PC. The catalog kill switch "pulse" also stops it.
var Endpoint = ""
