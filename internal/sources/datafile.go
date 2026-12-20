package sources

// DataFile: a static file AFKed publishes on afked.ai (GitHub Pages, free),
// built by its own CI jobs from permitted sources (e.g. weekly WoW class
// builds from Warcraft Logs). Cache-first: the cached copy is served, a
// background refresh runs when it is older than TTL; launch never waits.

import (
	"afked/internal/safe"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type DataFile struct {
	URL      string
	Path     string // on-disk cache
	TTL      time.Duration
	Client   *http.Client
	Disabled func(id string) bool
	ID       string // registry/kill-switch id
	// Override: a local file used instead of URL when it exists, and never
	// fetched or replaced (QA, 2026-12-18: a release candidate's Watch data
	// is checked on the running app from the test kit, without changing
	// afked.ai). Empty: off. Deleting the file turns it off on next read.
	Override string
	Logf     func(format string, args ...any)

	mu         sync.Mutex
	data       []byte
	fetched    time.Time
	loaded     bool
	refreshing bool
	failedAt   time.Time
	overriding bool
}

// Bytes returns the cached file (nil when none yet), refreshing it in the
// background when stale.
func (d *DataFile) Bytes() []byte {
	if d.Disabled != nil && d.Disabled(d.ID) {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Override != "" {
		if b, err := os.ReadFile(d.Override); err == nil && len(b) > 0 {
			if d.Logf != nil && !d.overriding {
				d.Logf("%s: using the local file %s, not %s", d.ID, d.Override, d.URL)
			}
			d.overriding = true
			return b
		}
		d.overriding = false
	}
	if !d.loaded {
		d.loaded = true
		if b, err := os.ReadFile(d.Path); err == nil && len(b) > 0 {
			d.data = b
			if st, err := os.Stat(d.Path); err == nil {
				d.fetched = st.ModTime()
			}
		}
	}
	if (d.data == nil || time.Since(d.fetched) > d.TTL) && !d.refreshing && time.Since(d.failedAt) > time.Hour {
		d.refreshing = true
		safe.Go("d.refresh", func() { d.refresh() })
	}
	return d.data
}

func (d *DataFile) refresh() {
	d.mu.Lock()
	since := time.Time{}
	if d.data != nil {
		since = d.fetched
	}
	d.mu.Unlock()
	b, err := d.fetch(since)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.refreshing = false
	if err != nil {
		d.failedAt = time.Now()
		return
	}
	now := time.Now()
	if b == nil { // 304: unchanged; checked again in a TTL
		d.fetched = now
		if d.Path != "" {
			_ = os.Chtimes(d.Path, now, now)
		}
		return
	}
	d.data, d.fetched = b, now
	if d.Path != "" {
		_ = os.WriteFile(d.Path, b, 0o644)
	}
}

// fetch downloads the file; with since set it asks only for a newer one
// (If-Modified-Since) and returns nil, nil when there is none (founder,
// 2026-12-13: a new item file waited a day on the player's PC).
func (d *DataFile) fetch(since time.Time) ([]byte, error) {
	c := d.Client
	if c == nil {
		c = PoliteClient(15 * time.Second)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if !since.IsZero() {
		req.Header.Set("If-Modified-Since", since.UTC().Format(http.TimeFormat))
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", d.URL, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
