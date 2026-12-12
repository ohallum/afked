package overlay

import (
	"testing"
	"time"

	"afked/internal/layout"
)

// v0.71 P0.6: one minimized position, and Discord never under the pointer
// after a collapse.
func TestOneMiniPosition(t *testing.T) {
	for _, sc := range []float64{1, 1.5, 2} { // 1080p 100%, 1440p/150%, 4K 200%
		for _, minus := range []int32{2234, 1800, 3700} {
			right := int32(2540)
			// "-", Time to Play and the hotkey all pass the same "-" centre.
			dx := miniShift(minus, right, sc)
			open := miniButtonCentre(right+dx, sc, false)
			if d := open - minus; d < -1 || d > 1 {
				t.Errorf("scale %v: open button at %d, '-' at %d", sc, open, minus)
			}
			disc := miniButtonCentre(right+dx, sc, true)
			if float64(minus-disc) < 48*sc {
				t.Errorf("scale %v: Discord centre %d px from '-', want ≥ %v", sc, minus-disc, 48*sc)
			}
		}
	}
	if layout.MiniRefreshW+layout.MiniDiscordGap < 48 {
		t.Error("Discord gap")
	}
}

func TestDiscordDebounce(t *testing.T) {
	var g clickGuard
	t0 := time.Date(2026, 12, 12, 9, 26, 52, 0, time.UTC)
	if !g.discordOK(t0) || g.discordOK(t0.Add(300*time.Millisecond)) {
		t.Error("two clicks within 300 ms: one toggle")
	}
	if !g.discordOK(t0.Add(2 * time.Second)) {
		t.Error("a later click toggles")
	}
	g.flipped(t0.Add(3 * time.Second))
	if g.clickOK(t0.Add(3*time.Second+500*time.Millisecond)) || g.discordOK(t0.Add(3*time.Second+500*time.Millisecond)) {
		t.Error("clicks within 600 ms of a collapse are ignored")
	}
	if !g.clickOK(t0.Add(3*time.Second + 700*time.Millisecond)) {
		t.Error("after 600 ms clicks count")
	}
}
