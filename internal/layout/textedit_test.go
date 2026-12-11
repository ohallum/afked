package layout

import "testing"

// TestTextBoxShortcuts (founder, 2026-12-11): Ctrl+A, Ctrl+C, Ctrl+V and
// Ctrl+X work in AFKed's text boxes.
func TestTextBoxShortcuts(t *testing.T) {
	clip := func() string { return "  shadow\r\npriest  build " }
	s, sel, cp := EditText("holy", false, 1, nil, false, 60)
	if s != "holy" || !sel || cp != "" {
		t.Fatal("Ctrl+A selects all")
	}
	if _, _, cp = EditText("holy", sel, 3, nil, false, 60); cp != "holy" {
		t.Fatal("Ctrl+C copies the text")
	}
	if s, sel, _ = EditText("holy", true, 22, clip, false, 60); s != "shadow priest build" || sel {
		t.Fatalf("Ctrl+V replaces a selection, one line: %q", s)
	}
	if s, _, _ = EditText("best ", false, 22, clip, false, 60); s != "best shadow priest build" {
		t.Fatalf("Ctrl+V appends: %q", s)
	}
	if s, _, _ = EditText("holy", true, 'x', nil, false, 60); s != "x" {
		t.Fatal("typing replaces a selection")
	}
	if s, _, _ = EditText("holy", true, 8, nil, false, 60); s != "" {
		t.Fatal("Backspace clears a selection")
	}
	if s, _, cp = EditText("holy", true, 24, nil, false, 60); s != "" || cp != "holy" {
		t.Fatal("Ctrl+X cuts")
	}
	if s, _, _ = EditText("a", false, 22, clip, true, 60); s != "a  shadow\npriest  build " {
		t.Fatalf("multiline paste keeps lines: %q", s)
	}
	if s, _, _ = EditText("abc", false, 'd', nil, false, 3); s != "abc" {
		t.Fatal("length cap")
	}
}
