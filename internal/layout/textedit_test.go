package layout

import "testing"

// TestTextBoxShortcuts (founder, 2026-12-11): Ctrl+A, Ctrl+C, Ctrl+V and
// Ctrl+X work in AFKed's text boxes.
func TestTextBoxShortcuts(t *testing.T) {
	clip := func() string { return "  shadow\r\npriest  build " }
	all := SelectAllOf("holy")
	s, sel, cp := EditText("holy", TextSel{}, 1, nil, false, 60)
	if s != "holy" || !sel.All(s) || cp != "" {
		t.Fatal("Ctrl+A selects all")
	}
	if _, _, cp = EditText("holy", sel, 3, nil, false, 60); cp != "holy" {
		t.Fatal("Ctrl+C copies the text")
	}
	if s, sel, _ = EditText("holy", all, 22, clip, false, 60); s != "shadow priest build" || sel.All(s) {
		t.Fatalf("Ctrl+V replaces a selection, one line: %q", s)
	}
	if s, _, _ = EditText("best ", TextSel{}, 22, clip, false, 60); s != "best shadow priest build" {
		t.Fatalf("Ctrl+V appends: %q", s)
	}
	if s, _, _ = EditText("holy", all, 'x', nil, false, 60); s != "x" {
		t.Fatal("typing replaces a selection")
	}
	if s, _, _ = EditText("holy", all, 8, nil, false, 60); s != "" {
		t.Fatal("Backspace clears a selection")
	}
	if s, _, cp = EditText("holy", all, 24, nil, false, 60); s != "" || cp != "holy" {
		t.Fatal("Ctrl+X cuts")
	}
	if s, _, _ = EditText("a", TextSel{}, 22, clip, true, 60); s != "a  shadow\npriest  build " {
		t.Fatalf("multiline paste keeps lines: %q", s)
	}
	if s, _, _ = EditText("abc", TextSel{}, 'd', nil, false, 3); s != "abc" {
		t.Fatal("length cap")
	}
}

// Founder (2026-12-11): "double clicking text… highlight all of it… or
// clicking and dragging to highlight". A part of the text can be selected,
// copied, replaced and deleted, and the caret moves with the keys.
func TestTextBoxPartialSelection(t *testing.T) {
	txt := "shadow priest build"
	sel := SelFrom(19, 7, 13) // drag over "priest"
	if lo, hi, c := sel.Span(19); lo != 7 || hi != 13 || c != 13 {
		t.Fatalf("span %d %d %d", lo, hi, c)
	}
	if _, _, cp := EditText(txt, sel, 3, nil, false, 60); cp != "priest" {
		t.Fatalf("copy the selection: %q", cp)
	}
	s, sel2, _ := EditText(txt, sel, 'X', nil, false, 60)
	if s != "shadow X build" {
		t.Fatalf("typing replaces the selection: %q", s)
	}
	if s, _, _ = EditText(s, sel2, 'Y', nil, false, 60); s != "shadow XY build" {
		t.Fatalf("typing continues at the caret: %q", s)
	}
	if s, _, cp := EditText(txt, SelFrom(19, 13, 7), 24, nil, false, 60); s != "shadow  build" || cp != "priest" {
		t.Fatalf("cut a backwards drag: %q %q", s, cp)
	}
	// Keys: Left collapses to the start, Shift+End extends, Delete removes.
	_, k, _ := EditKey(txt, sel, 0x25, false)
	if lo, hi, c := k.Span(19); lo != 7 || hi != 7 || c != 7 {
		t.Fatal("Left collapses to the selection's start")
	}
	_, k, _ = EditKey(txt, k, 0x23, true)
	if lo, hi, _ := k.Span(19); lo != 7 || hi != 19 {
		t.Fatal("Shift+End selects to the end")
	}
	if s, _, _ := EditKey(txt, k, 0x2E, false); s != "shadow " {
		t.Fatalf("Delete removes the selection: %q", s)
	}
	if s, _, _ := EditText("ab", SelFrom(2, 1, 1), 8, nil, false, 60); s != "b" {
		t.Fatalf("Backspace at the caret: %q", s)
	}
	// The zero selection is "caret at the end": text set elsewhere types on.
	if s, _, _ := EditText("best", TextSel{}, '!', nil, false, 60); s != "best!" {
		t.Fatal("default caret at the end")
	}
}

// TestTextBoxMouseMapping: the pointer maps to the gap between characters
// on the right line, and the lines of wrapped text find their starts.
func TestTextBoxMouseMapping(t *testing.T) {
	m := ApproxMeasurer{}
	f := FontBody
	lines := []EditLine{{X: 10, Y: 0, Start: 0, Text: "hello world", Font: f}, {X: 10, Y: lineH(f), Start: 12, Text: "again", Font: f}}
	if i := IndexAt(m, lines, 10, 2); i != 0 {
		t.Fatalf("start: %d", i)
	}
	if i := IndexAt(m, lines, 10+m.Width("hello", f), 2); i != 5 {
		t.Fatalf("after hello: %d", i)
	}
	if i := IndexAt(m, lines, 999, lineH(f)+3); i != 17 {
		t.Fatalf("end of line 2: %d", i)
	}
	text := "hello world again\n\nlast"
	ls := []string{"hello world", "again", "", "last"}
	st := lineStarts(text, ls)
	if st[0] != 0 || st[1] != 12 || st[2] != 18 || st[3] != 19 {
		t.Fatalf("starts %v", st)
	}
}

// Founder (2026-12-11): a right-click menu in text boxes: Cut and Copy for
// the highlighted text, Paste where you can type, Select all. Each item
// does exactly what its shortcut does.
func TestTextBoxRightClickMenu(t *testing.T) {
	txt := "shadow priest"
	items := TextMenu(txt, SelFrom(13, 7, 13), true)
	if len(items) != 4 || items[0].Label != "Cut" || items[1].Label != "Copy" || items[2].Label != "Paste" || items[3].Label != "Select all" {
		t.Fatalf("menu: %+v", items)
	}
	for _, it := range items {
		if !it.Enabled {
			t.Fatalf("%s should be on with a selection and a clipboard", it.Label)
		}
	}
	if _, _, cp := EditText(txt, SelFrom(13, 7, 13), items[1].Key, nil, false, 60); cp != "priest" {
		t.Fatal("Copy copies the highlighted text")
	}
	none := TextMenu(txt, TextSel{}, false)
	if none[0].Enabled || none[1].Enabled || none[2].Enabled || !none[3].Enabled {
		t.Fatalf("no selection, empty clipboard: only Select all: %+v", none)
	}
	if all := TextMenu(txt, SelectAllOf(txt), false); all[3].Enabled {
		t.Fatal("Select all is off when everything is selected")
	}
	if s, _, _ := EditText("", TextSel{}, TextMenu("", TextSel{}, true)[2].Key, func() string { return "wowhead" }, false, 60); s != "wowhead" {
		t.Fatal("Paste pastes into an empty box")
	}
}
