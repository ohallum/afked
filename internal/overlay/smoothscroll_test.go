package overlay

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestWheelGlidesWithoutRebuilding (founder, 2026-12-15: "scrolling is still
// super choppy … only on pages with lots of text like on wow forever catch
// up"): a wheel notch sets a target and starts the glide; the glide moves
// with setScroll (no layout rebuild) and rebuilds once when it stops; scroll
// frames come from the content cache, and hiding frees it. The overlay is
// Windows-only; this guards the source on every platform, and the Windows
// self-test times the frames ("smooth scrolling").
func TestWheelGlidesWithoutRebuilding(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	wheel := regexp.MustCompile(`(?s)case winapi.WM_MOUSEWHEEL:.*?case winapi.WM_TIMER:`).FindString(s)
	if wheel == "" {
		t.Fatal("wheel handler not found")
	}
	if !strings.Contains(wheel, "glideTo") || !strings.Contains(wheel, "SetTimer(hwnd, glideID") {
		t.Error("a wheel notch must set a target and start the glide")
	}
	if strings.Count(wheel, "o.relayout()") > 1 {
		t.Error("the wheel rebuilds the layout on every notch (only the reduced-motion jump may)")
	}
	glide := regexp.MustCompile(`(?s)if w == glideID \{.*?\n\t\t\}`).FindString(s)
	if glide == "" || !strings.Contains(glide, "o.setScroll(") || strings.Count(glide, "o.relayout()") != 1 {
		t.Error("the glide must move with setScroll and rebuild once, when it stops")
	}
	if !strings.Contains(s, "o.paintContentCached(") {
		t.Error("paint doesn't draw scroll frames from the content cache")
	}
	hide := regexp.MustCompile(`(?s)func \(o \*Overlay\) hide\(\) \{.*?\n\}`).FindString(s)
	if !strings.Contains(hide, "o.freeCache()") || !strings.Contains(hide, "KillTimer(o.hwnd, glideID)") {
		t.Error("hide() must stop the glide and free the content cache")
	}
	cache, err := os.ReadFile("scrollcache_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cache), "!o.scrolling") {
		t.Error("the cache must be built only while scrolling (a hover change mustn't redraw three screens)")
	}
}
