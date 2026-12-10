package overlay

import (
	"strconv"
	"strings"

	"afked/internal/briefing"
	"afked/internal/layout"
	"afked/internal/pulse"
)

// pulseDiagnostics is the technical context the overlay knows for AFKed
// Pulse (allowlisted fields only; the app adds the OS and version). It is
// attached only when the player ticks "Include technical details".
func pulseDiagnostics(b briefing.Briefing, st layout.UIState, screenW, screenH int, scale float64) *pulse.Diagnostics {
	d := &pulse.Diagnostics{GameID: b.GameKey, GameName: b.GameName}
	if i := strings.IndexByte(b.GameKey, '-'); i > 0 {
		d.Launcher = b.GameKey[:i]
	}
	d.Section = pulseSection(b, st)
	if _, after, ok := strings.Cut(b.Headline, "—"); ok {
		d.Timeframe = strings.TrimSpace(after)
	}
	if screenW > 0 && screenH > 0 {
		d.Resolution = strconv.Itoa(screenW) + "x" + strconv.Itoa(screenH)
	}
	if scale > 0 {
		d.ScalePercent = int(scale*100 + 0.5)
	}
	d.ContentStatus = map[briefing.State]string{
		briefing.StateFresh: "fresh", briefing.StateRefreshing: "refreshing", briefing.StateCached: "cached",
		briefing.StateLoading: "loading", briefing.StateUnavailable: "unavailable", briefing.StateCaughtUp: "caught-up",
		briefing.StateNoSource: "no-source",
	}[b.State]
	if b.Offline {
		d.SourceErrors = append(d.SourceErrors, "briefing:offline")
	}
	if b.NoNetwork {
		d.SourceErrors = append(d.SourceErrors, "network:unreachable")
	}
	return d
}

// pulseSection names where the player was before opening the page.
func pulseSection(b briefing.Briefing, st layout.UIState) string {
	switch st.Page {
	case "", layout.PageFeedback:
	default:
		return st.Page
	}
	if st.Reader != 0 {
		return "reader"
	}
	for _, t := range layout.GameTabs(b) {
		if t.ID == st.Tab {
			return t.Label
		}
	}
	return "Overview"
}
