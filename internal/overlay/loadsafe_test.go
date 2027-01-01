package overlay

import (
	"testing"

	"afked/internal/layout"
)

// TestMinimizeWhileLoading (founder, 2026-12-11): opening from the icon
// during loading neither fades nor refreshes again, and a fade ending
// during loading keeps the loading animation running.
func TestMinimizeWhileLoading(t *testing.T) {
	if f, r := restorePlan(true, true); f || r {
		t.Fatal("while loading: just show the window")
	}
	if f, r := restorePlan(false, false); f || !r {
		t.Fatal("nothing new: no loading-screen flash, just the quiet check")
	}
	if f, r := restorePlan(false, true); f || !r {
		t.Fatal("something new: shown at once (no see-through fade, founder 2026-12-13), then the check")
	}
	if !fadeEndKeepsTimer(true) || fadeEndKeepsTimer(false) {
		t.Fatal("the loading animation's timer must survive a fade")
	}
}

// TestReopenKeepsPlace (founder, 2026-12-11): minimizing and reopening in
// Settings (or anywhere) keeps the page and the scroll.
func TestReopenKeepsPlace(t *testing.T) {
	st := layout.UIState{Minimized: true, Teaser: 3, Page: layout.PageSettings, Tab: 2, Scroll: 0}
	got := reopenState(st, 640, []int{1})
	if got.Minimized || got.Teaser != 0 || got.Page != layout.PageSettings || got.Tab != 2 || got.Scroll != 640 || len(got.Fresh) != 1 {
		t.Fatalf("reopen: %+v", got)
	}
}

// QA v0.95.2-RC4: "Update Complete. 100%" stayed after a manual refresh.
func TestLoadingWatchdogKeepsFramesComing(t *testing.T) {
	if !loadWatchdog(true, true, false) || !loadWatchdog(true, false, true) {
		t.Fatal("the loading screen and its fade must always have a running animation timer")
	}
	if loadWatchdog(true, false, false) || loadWatchdog(false, true, false) {
		t.Fatal("no timer when nothing is animating or the window is hidden")
	}
}

func TestGlideEndsWhenThePageCannotScroll(t *testing.T) {
	// A wheel glide aimed at 640 px on the briefing; then Refresh shows the
	// loading screen, which can't scroll: the glide must end.
	if !glideStops(0, 640, 0) {
		t.Fatal("a glide whose target the page can't reach must stop")
	}
	if glideStops(0, 640, 900) {
		t.Fatal("a reachable glide keeps going")
	}
	if !glideStops(899.8, 900, 900) {
		t.Fatal("a glide at its target stops")
	}
}
