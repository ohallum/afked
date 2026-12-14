package overlay

import "testing"

// TestMinimizedGetsClosedFinds (founder, 2026-12-14): after Time to Play
// (minimized), new stories found during play reach the small icon.
func TestMinimizedGetsClosedFinds(t *testing.T) {
	if routeClosed(true, true, false, true) != routeMinimized {
		t.Fatal("a minimized icon dropped the find: no count, pulse or sound")
	}
	if routeClosed(true, false, false, true) != routeDrop || routeClosed(true, true, false, false) != routeDrop || routeClosed(false, false, true, true) != routeDrop {
		t.Fatal("open, another game or loading: nothing to bring up")
	}
	if routeClosed(false, false, false, true) != routeBringUp {
		t.Fatal("closed: the small icon comes up")
	}
}
