package overlay

import (
	"os"
	"regexp"
	"testing"
)

// TestLogoReplaysAfterHide (v0.92 QA B90, 2026-12-15): hiding the overlay
// stops the logo's clock, so the next show plays it from the start. The
// overlay is Windows-only; this guards the source on every platform.
func TestLogoReplaysAfterHide(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	hide := regexp.MustCompile(`(?s)func \(o \*Overlay\) hide\(\) \{.*?\n\}`).Find(src)
	if hide == nil {
		t.Fatal("hide() not found")
	}
	for _, want := range []string{"KillTimer(o.hwnd, fireID)", "o.fireOn = false"} {
		if !regexp.MustCompile(regexp.QuoteMeta(want)).Match(hide) {
			t.Errorf("hide() doesn't %s: the logo would carry on instead of replaying", want)
		}
	}
}

// TestRefreshLoadingHasAWayOut (founder, 2026-12-15): the loading screen
// Refresh draws keeps the briefing from before it, and the slow-check
// reveal falls back to it, so no answer can't trap the player.
func TestRefreshLoadingHasAWayOut(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"o.beforeLoad = o.b", "saved := o.beforeLoad", "Couldn't refresh right now"} {
		if !regexp.MustCompile(regexp.QuoteMeta(want)).Match(src) {
			t.Errorf("missing %q", want)
		}
	}
}
