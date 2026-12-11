package overlay

import "testing"

// TestMinimizeWhileLoading (founder, 2026-12-11): opening from the icon
// during loading neither fades nor refreshes again, and a fade ending
// during loading keeps the loading animation running.
func TestMinimizeWhileLoading(t *testing.T) {
	if f, r := restorePlan(true); f || r {
		t.Fatal("while loading: just show the window")
	}
	if f, r := restorePlan(false); !f || !r {
		t.Fatal("after loading: quick fade and an in-place check")
	}
	if !fadeEndKeepsTimer(true) || fadeEndKeepsTimer(false) {
		t.Fatal("the loading animation's timer must survive a fade")
	}
}
