package overlay

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestNoDragOutlivesTheClick (v0.93 QA, 2026-12-15): after a drag whose
// capture change never arrived, every click was swallowed (Settings, Menu,
// search dead) while the wheel still scrolled. Button-up ends every drag
// itself, and hide() clears them.
func TestNoDragOutlivesTheClick(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	up := regexp.MustCompile(`(?s)case winapi.WM_LBUTTONUP:.*?o.click\(o.point\(l\)\)`).FindString(s)
	for _, want := range []string{"o.textUp, o.textDrag = false, false", "o.sbDrag = false", "o.endResize()"} {
		if !strings.Contains(up, want) {
			t.Errorf("button-up doesn't end the drag itself: missing %q", want)
		}
	}
	hide := regexp.MustCompile(`(?s)func \(o \*Overlay\) hide\(\) \{.*?\n\}`).FindString(s)
	if !strings.Contains(hide, "o.textDrag, o.textUp, o.sbDrag, o.mdrag = false, false, false, false") {
		t.Error("hide() must clear every drag")
	}
}
