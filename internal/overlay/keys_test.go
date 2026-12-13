package overlay

import (
	"testing"

	"afked/internal/layout"
)

// TestBuildLabTyping (tester P0, 2026-12-13): Build Lab text fields take
// typing (they had no route at all), and Ctrl+Z / Ctrl+Y undo and redo the
// build when no field is being typed in.
func TestBuildLabTyping(t *testing.T) {
	if got := charTarget(layout.PageBuildLab, "weapon", true, false); got != charLab {
		t.Fatalf("a focused Build Lab field gets the typing, got %q", got)
	}
	if got := charTarget(layout.PageBuildLab, "", true, false); got != charNone {
		t.Fatalf("no field focused: nothing typed, got %q", got)
	}
	if got := charTarget(layout.PageBuildLab, "weapon", false, false); got != charNone {
		t.Fatal("no keyboard focus: nothing typed")
	}
	if charTarget(layout.PageSearch, "", true, false) != charSearch || charTarget(layout.PageFeedback, "", true, false) != charPulse || charTarget("", "", true, true) != charSearch {
		t.Fatal("search, feedback and tab search keep their routes")
	}
	if labShortcut(layout.PageBuildLab, true, 'Z', false) != "undo" || labShortcut(layout.PageBuildLab, true, 'Y', false) != "redo" {
		t.Fatal("Ctrl+Z / Ctrl+Y in Build Lab")
	}
	if labShortcut(layout.PageBuildLab, true, 'Z', true) != "" || labShortcut("", true, 'Z', false) != "" || labShortcut(layout.PageBuildLab, false, 'Z', false) != "" {
		t.Fatal("only Ctrl, only in Build Lab, not while typing in a field")
	}
}
