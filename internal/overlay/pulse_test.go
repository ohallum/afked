package overlay

import (
	"testing"

	"afked/internal/briefing"
	"afked/internal/layout"
)

func TestPulseDiagnostics(t *testing.T) {
	b := briefing.Briefing{GameKey: "steam-1172470", GameName: "Apex Legends", Headline: "While You Were AFK — 3 days", State: briefing.StateCached, Offline: true}
	d := pulseDiagnostics(b, layout.UIState{}, 2560, 1440, 1.5).Sanitize()
	if d.Launcher != "steam" || d.Timeframe != "3 days" || d.Resolution != "2560x1440" || d.ScalePercent != 150 ||
		d.ContentStatus != "cached" || d.Section != "Overview" || len(d.SourceErrors) != 1 {
		t.Fatalf("got %+v", d)
	}
}
