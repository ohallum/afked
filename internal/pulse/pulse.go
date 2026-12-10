// Package pulse is AFKed Pulse's client side: the "Make AFKed Better"
// feedback a player chooses to send (docs/proposals/pulse.md).
//
// Privacy by construction:
//   - Only the fields of Submission and Diagnostics can ever leave the PC
//     (an allowlist; there is no free-form log upload).
//   - Diagnostics are attached only when the player ticks the box, and the
//     preview shows exactly what will be sent (Preview).
//   - Text and diagnostics are sanitised first (Sanitize): Windows user
//     paths are cut, control characters removed, sizes capped.
//   - The install ID is random (crypto/rand), never derived from hardware,
//     disclosed in the preview and resettable.
//
// Feedback waits in a local outbox and is sent when an endpoint is
// configured (afked.ai/pulse.json); AFKed works the same without it.
package pulse

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Category is what kind of feedback this is.
type Category string

const (
	CatFeature Category = "feature"
	CatBroken  Category = "broken"
	CatContent Category = "content"
	CatOther   Category = "other"
)

// Categories in display order, with the labels the player sees.
var Categories = []struct {
	ID    Category
	Label string
}{
	{CatFeature, "Feature idea"},
	{CatBroken, "Something's broken"},
	{CatContent, "Missing content"},
	{CatOther, "Something else"},
}

// Valid reports whether c is one of the four categories.
func (c Category) Valid() bool {
	for _, k := range Categories {
		if k.ID == c {
			return true
		}
	}
	return false
}

// Limits.
const (
	MaxTextRunes   = 2000
	MinTextRunes   = 3
	maxFieldRunes  = 80
	maxErrorCodes  = 20
	maxErrorRunes  = 60
	PerHour        = 5
	PerDay         = 20
	DuplicateAfter = 24 * time.Hour // the same text again is a duplicate within this window
)

// Diagnostics is the complete allowlist of technical context. Nothing else
// is ever attached. Every field is optional.
type Diagnostics struct {
	GameID        string   `json:"gameId,omitempty"`        // catalog key, e.g. "riot-lol"
	GameName      string   `json:"gameName,omitempty"`      // e.g. "League of Legends"
	Launcher      string   `json:"launcher,omitempty"`      // e.g. "Riot", "Steam"
	Section       string   `json:"section,omitempty"`       // active AFKed tab or page
	Timeframe     string   `json:"timeframe,omitempty"`     // briefing window, e.g. "7 days"
	OS            string   `json:"os,omitempty"`            // e.g. "Windows 11 (26100)"
	Resolution    string   `json:"resolution,omitempty"`    // e.g. "2560x1440"
	ScalePercent  int      `json:"scalePercent,omitempty"`  // display scaling
	BriefingMs    int      `json:"briefingMs,omitempty"`    // last briefing build time
	SourceErrors  []string `json:"sourceErrors,omitempty"`  // e.g. "steam-news:http-503"
	ContentStatus string   `json:"contentStatus,omitempty"` // e.g. "fresh", "cached", "partial"
	ErrorCodes    []string `json:"errorCodes,omitempty"`    // AFKed's own error codes
}

// Submission is one piece of feedback exactly as it would be sent.
type Submission struct {
	ID          string       `json:"id"`
	CreatedAt   time.Time    `json:"createdAt"`
	Category    Category     `json:"category"`
	Text        string       `json:"text"`
	AppVersion  string       `json:"appVersion"`
	InstallID   string       `json:"installId,omitempty"`   // random, resettable (see package doc)
	Diagnostics *Diagnostics `json:"diagnostics,omitempty"` // only when the player opted in
}

// NewID returns a random 128-bit hex identifier.
func NewID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// reUserPath: Windows profile paths ("C:\Users\Alex\…", "/Users/alex/…").
var reUserPath = regexp.MustCompile(`(?i)([a-z]:\\users\\|/users/|/home/)[^\\/\s"']+`)

// reSecret: long key-like runs (API keys, tokens) are never sent.
var reSecret = regexp.MustCompile(`\b[A-Za-z0-9_\-]{32,}\b`)

// SanitizeText cleans what the player typed: control characters removed
// (newlines kept, at most two in a row), user paths and key-like strings
// redacted, trimmed and capped at MaxTextRunes.
func SanitizeText(s string) string {
	var b strings.Builder
	nl := 0
	for _, r := range s {
		switch {
		case r == '\r':
			continue
		case r == '\n':
			nl++
			if nl > 2 {
				continue
			}
			b.WriteRune(r)
			continue
		case r == '\t':
			r = ' '
		case unicode.IsControl(r) || r == '\uFEFF':
			continue
		}
		nl = 0
		b.WriteRune(r)
	}
	out := reUserPath.ReplaceAllString(b.String(), "$1…")
	out = reSecret.ReplaceAllString(out, "[removed]")
	out = strings.TrimSpace(out)
	if r := []rune(out); len(r) > MaxTextRunes {
		out = strings.TrimSpace(string(r[:MaxTextRunes]))
	}
	return out
}

// reCode: what an error code may look like.
var reCode = regexp.MustCompile(`^[a-z0-9][a-z0-9:._/-]{0,59}$`)

// field cleans a short diagnostic value.
func field(s string) string {
	s = SanitizeText(strings.ReplaceAll(s, "\n", " "))
	if r := []rune(s); len(r) > maxFieldRunes {
		s = string(r[:maxFieldRunes])
	}
	return s
}

func codes(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range in {
		c = strings.ToLower(strings.TrimSpace(c))
		c = reUserPath.ReplaceAllString(c, "")
		if !reCode.MatchString(c) || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
		if len(out) == maxErrorCodes {
			break
		}
	}
	return out
}

// Sanitize returns a cleaned copy of d (nil stays nil).
func (d *Diagnostics) Sanitize() *Diagnostics {
	if d == nil {
		return nil
	}
	c := Diagnostics{
		GameID: field(d.GameID), GameName: field(d.GameName), Launcher: field(d.Launcher),
		Section: field(d.Section), Timeframe: field(d.Timeframe), OS: field(d.OS),
		Resolution: field(d.Resolution), ContentStatus: field(d.ContentStatus),
		SourceErrors: codes(d.SourceErrors), ErrorCodes: codes(d.ErrorCodes),
	}
	if d.ScalePercent > 0 && d.ScalePercent <= 500 {
		c.ScalePercent = d.ScalePercent
	}
	if d.BriefingMs > 0 && d.BriefingMs < 10*60*1000 {
		c.BriefingMs = d.BriefingMs
	}
	return &c
}

// Confirmations: shown after sending. None implies a feature is approved
// or scheduled (handoff §3).
var Confirmations = []string{
	"Feedback received. XP earned.",
	"Thanks for helping us level up.",
	"Your idea has entered the development queue for review.",
	"Even legendary loot starts somewhere.",
	"The devs have been summoned.",
	"+1 to making AFKed better.",
	"Thanks, gamer. We're listening.",
}

// ConfirmationFor picks a confirmation for a submission (stable per ID).
func ConfirmationFor(id string) string {
	h := 0
	for _, r := range id {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return Confirmations[h%len(Confirmations)]
}
