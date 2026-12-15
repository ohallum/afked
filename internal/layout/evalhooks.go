package layout

import (
	"time"

	"afked/internal/briefing"
)

// TabRef is one of a game's tabs (quality gate, 2026-12-15).
type TabRef struct {
	ID    int
	Label string
}

// Tabs lists the game's tabs, in order, as the overlay shows them.
func Tabs(b briefing.Briefing) []TabRef {
	var out []TabRef
	for _, t := range gameTabs(b) {
		out = append(out, TabRef{t.id, t.label})
	}
	return out
}

// Screen is one tab as the player reads it: the header lines and the
// page lines, at the default width.
type Screen struct {
	Tab     TabRef
	Header  []string
	Content []string
}

// Render returns every tab's text lines.
func Render(b briefing.Briefing, now time.Time) []Screen {
	var out []Screen
	for _, t := range Tabs(b) {
		L := Build(b, UIState{Tab: t.ID}, ApproxMeasurer{}, 560, 1e5, now)
		s := Screen{Tab: t}
		for _, op := range L.Header {
			if op.Kind == OpText {
				s.Header = append(s.Header, op.Text)
			}
		}
		for _, op := range append(append([]Op{}, L.Content...), L.Top...) {
			if op.Kind == OpText {
				s.Content = append(s.Content, op.Text)
			}
		}
		out = append(out, s)
	}
	return out
}
