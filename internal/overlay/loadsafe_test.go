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
