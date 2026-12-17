package overlay

import (
	"os"
	"strings"
	"testing"
)

// TestFontCacheBounded (QA v0.94.0/v0.94.1 B136: AFKed ended in ntdll.dll,
// c0000005, opening the ~10th game of a pass): the text measurer's GDI
// fonts are bounded and deleted, never one per animation frame forever;
// each briefing logs the GDI/USER object counts.
func TestFontCacheBounded(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	if !strings.Contains(s, "len(m.fonts) >= 48") || !strings.Contains(s, "winapi.DeleteObject(hh)") {
		t.Error("the measurer's font cache must be bounded and delete its fonts")
	}
	app, _ := os.ReadFile("../../cmd/afked/main_windows.go")
	if !strings.Contains(string(app), "winapi.GuiResources()") {
		t.Error("briefings must log GDI/USER object counts")
	}
}
