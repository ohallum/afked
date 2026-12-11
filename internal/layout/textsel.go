package layout

import (
	"math"
	"strings"
)

// Text selection in AFKed's text boxes (founder, 2026-12-11: "double
// clicking text in any typing field boxes needs to highlight all of it…
// or clicking and dragging to highlight"). A box has a caret and a
// selection; click places the caret, drag selects, double-click selects
// everything, Shift+arrows extend it, and typing, Backspace, Delete, cut
// and paste act on the selection.

// TextSel: the caret (B) and the selection's other end (A), counted back
// from the end of the text, so text set anywhere else starts with the
// caret at the end and nothing selected (the zero value).
type TextSel struct{ A, B int }

// SelFrom: a TextSel from absolute rune positions in a text of n runes.
func SelFrom(n, anchor, caret int) TextSel {
	return TextSel{A: n - clampI(anchor, 0, n), B: n - clampI(caret, 0, n)}
}

// SelectAllOf: everything selected, caret at the end.
func SelectAllOf(text string) TextSel {
	return TextSel{A: len([]rune(text))}
}

// Span: the selection's start and end and the caret, as rune positions.
func (s TextSel) Span(n int) (lo, hi, caret int) {
	a, b := n-clampI(s.A, 0, n), n-clampI(s.B, 0, n)
	lo, hi = a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	return lo, hi, b
}

// All: the whole (non-empty) text is selected.
func (s TextSel) All(text string) bool {
	n := len([]rune(text))
	lo, hi, _ := s.Span(n)
	return n > 0 && lo == 0 && hi == n
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// EditKey applies a navigation or delete key: Left, Right, Home, End
// (Shift extends the selection) and Delete. ok is false for other keys.
func EditKey(text string, sel TextSel, vk uint32, shift bool) (string, TextSel, bool) {
	t := []rune(text)
	n := len(t)
	lo, hi, c := sel.Span(n)
	anchor := n - clampI(sel.A, 0, n)
	move := func(to int) TextSel {
		to = clampI(to, 0, n)
		if shift {
			return SelFrom(n, anchor, to)
		}
		return SelFrom(n, to, to)
	}
	switch vk {
	case 0x25: // Left
		if !shift && lo < hi {
			return text, SelFrom(n, lo, lo), true
		}
		return text, move(c - 1), true
	case 0x27: // Right
		if !shift && lo < hi {
			return text, SelFrom(n, hi, hi), true
		}
		return text, move(c + 1), true
	case 0x24: // Home
		return text, move(0), true
	case 0x23: // End
		return text, move(n), true
	case 0x2E: // Delete
		if lo < hi {
			t = append(t[:lo:lo], t[hi:]...)
			return string(t), SelFrom(len(t), lo, lo), true
		}
		if c < n {
			t = append(t[:c:c], t[c+1:]...)
		}
		return string(t), SelFrom(len(t), c, c), true
	}
	return text, sel, false
}

// editLines: the box's visible lines as layout ops: the selection's
// highlight, the text, the caret (when focused), and an OpEdit marker per
// line so the window can map the pointer to a position. starts[k] is line
// k's first rune in the full text.
func editLines(m Measurer, text string, lines []string, starts []int, x, y float64, f Font, sel TextSel, focus bool, bg Color) []Op {
	T := Theme
	n := len([]rune(text))
	lo, hi, c := sel.Span(n)
	var ops []Op
	for k, ln := range lines {
		ly := y + float64(k)*lineH(f)
		r := []rune(ln)
		st := starts[k]
		if focus && hi > lo {
			a, b := clampI(lo-st, 0, len(r)), clampI(hi-st, 0, len(r))
			if b > a {
				x0 := x + m.Width(string(r[:a]), f)
				x1 := x + m.Width(string(r[:b]), f)
				ops = append(ops, Op{Kind: OpRoundRect, X: x0 - 1, Y: ly - 1, W: x1 - x0 + 2, H: lineH(f) + 2, Radius: 3, Fill: Mix(TokBrandAfkPurple, bg, 0.45)})
			}
		}
		ops = append(ops, Op{Kind: OpText, X: x, Y: ly, Text: ln, Font: f, Color: T.Text})
		ops = append(ops, Op{Kind: OpEdit, X: x, Y: ly, W: float64(st), Text: ln, Font: f})
	}
	if focus && len(lines) > 0 {
		// The caret's line: the last whose start is at or before it.
		k := 0
		for i := range lines {
			if starts[i] <= c {
				k = i
			}
		}
		r := []rune(lines[k])
		cx := x + m.Width(string(r[:clampI(c-starts[k], 0, len(r))]), f)
		ops = append(ops, Op{Kind: OpRoundRect, X: cx, Y: y + float64(k)*lineH(f) + 2, W: 1.5, H: lineH(f) - 4, Fill: TokBrandAfkPurple})
	}
	return ops
}

// lineStarts: where each wrapped line begins in the full text.
func lineStarts(text string, lines []string) []int {
	r := []rune(text)
	starts := make([]int, len(lines))
	pos := 0
	for k, ln := range lines {
		lr := []rune(ln)
		// Skip what wrapping dropped (spaces, line breaks) to the line.
		for pos < len(r) && len(lr) > 0 && !strings.HasPrefix(string(r[pos:]), ln) {
			pos++
		}
		starts[k] = pos
		pos += len(lr)
		if k+1 < len(lines) && lines[k+1] == "" && pos < len(r) && r[pos] == '\n' {
			pos++ // an empty line: past its break
		}
	}
	return starts
}

// EditLine: one line of the focused text box, read back from its OpEdit
// marker (X, Y in the space of the list it was found in).
type EditLine struct {
	X, Y  float64
	Start int
	Text  string
	Font  Font
}

// EditLines: the focused text box's lines in L (Header first, then
// Content), and whether they are in the scrolling content.
func EditLines(L Layout) ([]EditLine, bool) {
	get := func(ops []Op) []EditLine {
		var out []EditLine
		for _, o := range ops {
			if o.Kind == OpEdit {
				out = append(out, EditLine{X: o.X, Y: o.Y, Start: int(o.W), Text: o.Text, Font: o.Font})
			}
		}
		return out
	}
	if ls := get(L.Header); len(ls) > 0 {
		return ls, false
	}
	return get(L.Content), true
}

// IndexAt: the rune position in the full text nearest (x, y): the line
// under y (or the nearest one), then the gap between characters nearest x.
func IndexAt(m Measurer, lines []EditLine, x, y float64) int {
	if len(lines) == 0 {
		return 0
	}
	k := 0
	for i, l := range lines {
		if y >= l.Y {
			k = i
		}
	}
	l := lines[k]
	r := []rune(l.Text)
	best, bestD := 0, math.Inf(1)
	for i := 0; i <= len(r); i++ {
		d := math.Abs(l.X + m.Width(string(r[:i]), l.Font) - x)
		if d < bestD {
			best, bestD = i, d
		}
	}
	return l.Start + best
}

// TextMenuItem is one entry of a text box's right-click menu (founder,
// 2026-12-11: "we need a right click for highlighted text too that copies
// and pastes places where you can type"). Key is the control character
// EditText applies for it.
type TextMenuItem struct {
	Label   string
	Key     rune
	Enabled bool
}

// TextMenu: Cut, Copy, Paste, Select all for a box's text and selection.
// Cut and Copy need a selection, Paste something on the clipboard, Select
// all some text.
func TextMenu(text string, sel TextSel, canPaste bool) []TextMenuItem {
	n := len([]rune(text))
	lo, hi, _ := sel.Span(n)
	has := hi > lo
	return []TextMenuItem{
		{"Cut", 24, has},
		{"Copy", 3, has},
		{"Paste", 22, canPaste},
		{"Select all", 1, n > 0 && !(lo == 0 && hi == n)},
	}
}
