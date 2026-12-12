// Package notify decides which new stories AFKed tells the player about
// while it's minimized, and when its signature sound may play (founder
// handoff "Notification experience", 2026-12-11). The sound is the
// supplied afked-nudge.wav, bundled byte for byte: no normalising, no
// volume control, no alternatives.
package notify

import (
	_ "embed"
	"sort"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// Sound is the approved "Gentle Nudge — Velvet" (mono PCM, 48 kHz, 16-bit,
// 235 ms, peak −25 dBFS), exactly as supplied.
//
//go:embed afked-nudge.wav
var Sound []byte

// Modes (Settings › Notifications while minimized).
const (
	ModeAll    = ""       // every eligible new notification (default)
	ModeCustom = "custom" // only the chosen categories
	ModeOff    = "off"    // none, and no sound
)

// Categories, in Settings order.
var Categories = []struct{ ID, Label string }{
	{"patch", "Patch notes and game updates"},
	{"meta", "Meta and balance changes"},
	{"creators", "Favorite creators"},
	{"events", "Events and limited-time rewards"},
	{"community", "Trending community news"},
	{"guides", "Guides and strategies"},
	{"news", "General gaming news"},
}

// DefaultCustom: what Customize starts with: everything on (founder,
// 2026-12-11), then the player turns off what they don't want.
var DefaultCustom = map[string]bool{"patch": true, "meta": true, "creators": true, "events": true, "community": true, "guides": true, "news": true}

// CategoryOf maps a story to its notification category (existing story
// types; no new sources).
func CategoryOf(s briefing.Story, favCreator bool) string {
	switch {
	case s.Kind == "video" && favCreator:
		return "creators"
	case s.Category == sources.CatPatch || s.Category == sources.CatUpdate || s.Category == sources.CatMaintenance:
		return "patch"
	case s.Category == sources.CatMeta:
		return "meta"
	case s.Category == sources.CatEvent:
		return "events"
	case s.Role == "community":
		return "community"
	case s.Category == sources.CatGuide:
		return "guides"
	case s.Category == sources.CatSponsored || s.Sponsored:
		return ""
	}
	return "news"
}

// Prefs are the saved choices.
type Prefs struct {
	Mode     string
	Cats     map[string]bool // ModeCustom; nil = DefaultCustom
	SoundOff bool
}

// Allows: whether a category is notified under these choices.
func (p Prefs) Allows(cat string) bool {
	switch {
	case cat == "" || p.Mode == ModeOff:
		return false
	case p.Mode == ModeCustom:
		c := p.Cats
		if c == nil {
			c = DefaultCustom
		}
		return c[cat]
	}
	return true
}

// Gate enforces the sound rules: once per genuinely new event (by stable
// ID, remembered across restarts by the caller), one sound per batch, at
// least 15 min apart, never queued.
type Gate struct {
	Seen map[string]time.Time // event ID -> when it was notified
	Last time.Time            // last sound
}

// MinInterval between sounds (v0.71 P0.8: at most one per 15 min).
const MinInterval = 15 * time.Minute

// Keep: how long notified IDs are remembered.
const Keep = 30 * 24 * time.Hour

// Deliver records a batch of delivered notifications and reports whether
// the sound plays for it: something in it is new, the sound is on, and the
// last sound was at least MinInterval ago. A batch inside the interval is
// shown silently (the sound is never queued).
func (g *Gate) Deliver(ids []string, p Prefs, quietOS bool, now time.Time) bool {
	if g.Seen == nil {
		g.Seen = map[string]time.Time{}
	}
	fresh := false
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := g.Seen[id]; !ok {
			fresh = true
			g.Seen[id] = now
		}
	}
	for id, t := range g.Seen {
		if now.Sub(t) > Keep {
			delete(g.Seen, id)
		}
	}
	if !fresh || p.SoundOff || p.Mode == ModeOff || quietOS || now.Sub(g.Last) < MinInterval {
		return false
	}
	g.Last = now
	return true
}

// IDsOf: stable IDs for stories (their member IDs, else link + title).
func IDsOf(ss []briefing.Story) []string {
	var out []string
	for _, s := range ss {
		if len(s.MemberIDs) > 0 {
			out = append(out, s.MemberIDs...)
		} else {
			out = append(out, s.URL+"|"+s.Title)
		}
	}
	sort.Strings(out)
	return out
}

// ---- The notification gate (v0.71 P0.8) ---------------------------------
//
// AFKed is a guest in the player's game: every pulse, teaser and sound
// passes Decide. Denied ones become the small icon's count (never dropped,
// never shown over a game).

// InQuiet: whether now (local) is inside quiet hours from–to ("22:00",
// "08:00"); the window may cross midnight.
func InQuiet(enabled bool, from, to string, now time.Time) bool {
	if !enabled {
		return false
	}
	f, err1 := time.Parse("15:04", from)
	t, err2 := time.Parse("15:04", to)
	if err1 != nil || err2 != nil || from == to {
		return false
	}
	m := now.Hour()*60 + now.Minute()
	fm, tm := f.Hour()*60+f.Minute(), t.Hour()*60+t.Minute()
	if fm < tm {
		return m >= fm && m < tm
	}
	return m >= fm || m < tm
}

// PulseGap: a pulse re-animates at most once per 10 min (the count still
// updates).
const PulseGap = 10 * time.Minute

// Pulses: when the small icon last pulsed (per-hour cap).
type Pulses struct{ At []time.Time }

// Allow reports whether a pulse may show now under perHour (0: no limit)
// and records it when it may.
func (p *Pulses) Allow(now time.Time, perHour int) bool {
	var keep []time.Time
	for _, t := range p.At {
		if now.Sub(t) < time.Hour {
			keep = append(keep, t)
		}
	}
	p.At = keep
	if n := len(keep); n > 0 && now.Sub(keep[n-1]) < PulseGap {
		return false
	}
	if perHour > 0 && len(keep) >= perHour {
		return false
	}
	p.At = append(p.At, now)
	return true
}

// Decide: whether a notification may show now, and why not. fullscreen:
// a game (or anything) covers the screen in front; osQuiet: Focus Assist,
// Do Not Disturb or presentation mode; userQuiet: AFKed's quiet hours.
func Decide(fullscreen, osQuiet, userQuiet bool) (bool, string) {
	switch {
	case fullscreen:
		return false, "a fullscreen game is in front"
	case osQuiet:
		return false, "Windows Do Not Disturb / Focus Assist"
	case userQuiet:
		return false, "your quiet hours"
	}
	return true, ""
}
