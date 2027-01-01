package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

// QA v0.95.2-RC3/RC4: the referral card closed every briefing. When it has
// already closed another game's briefing today, only the caught-up ending
// shows.
func TestShareCardOncePerDay(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	with := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 6000, now))
	b.HideShareEnd = true
	without := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 6000, now))
	if !strings.Contains(with, ShareEndLabel) && !strings.Contains(with, "AFKed") {
		t.Skip("demo briefing has no share card")
	}
	if strings.Count(without, "Copies the AFKed link") != 0 || strings.Count(with, "Copies the AFKed link") == 0 {
		t.Errorf("share card: with=%v without=%v", strings.Contains(with, "Copies the AFKed link"), strings.Contains(without, "Copies the AFKed link"))
	}
}
