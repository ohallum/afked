package layout

import "strings"

// EditText applies one typed character to a text box at its caret and
// selection (TextSel): Ctrl+A selects everything, Ctrl+C copies the
// selection (everything when nothing is selected), Ctrl+X cuts likewise,
// Ctrl+V pastes over the selection, and typing, Backspace and Enter
// (multiline) replace the selection or work at the caret.
// multiline keeps line breaks (feedback); max caps the length in runes.
// It returns the new text and selection, and text to put on the clipboard
// ("" for none).
func EditText(text string, sel TextSel, r rune, paste func() string, multiline bool, max int) (string, TextSel, string) {
	t := []rune(text)
	n := len(t)
	lo, hi, c := sel.Span(n)
	if lo == hi {
		lo, hi = c, c
	}
	insert := func(ins []rune) (string, TextSel, string) {
		out := append(append(append([]rune{}, t[:lo]...), ins...), t[hi:]...)
		if max > 0 && len(out) > max {
			keep := max - (len(out) - len(ins))
			if keep < 0 {
				keep = 0
			}
			ins = ins[:keep]
			out = append(append(append([]rune{}, t[:lo]...), ins...), t[hi:]...)
		}
		at := lo + len(ins)
		return string(out), SelFrom(len(out), at, at), ""
	}
	switch {
	case r == 1: // Ctrl+A
		return text, SelectAllOf(text), ""
	case r == 3: // Ctrl+C
		if lo < hi {
			return text, sel, string(t[lo:hi])
		}
		return text, sel, text
	case r == 24: // Ctrl+X
		if lo < hi {
			cut := string(t[lo:hi])
			s, ns, _ := insert(nil)
			return s, ns, cut
		}
		return "", TextSel{}, text
	case r == 22: // Ctrl+V
		p := ""
		if paste != nil {
			p = strings.ReplaceAll(paste(), "\r", "")
		}
		if !multiline {
			p = strings.Join(strings.Fields(strings.ReplaceAll(p, "\n", " ")), " ")
		}
		return insert([]rune(p))
	case r == 8: // Backspace
		if lo < hi {
			return insert(nil)
		}
		if lo == 0 {
			return text, sel, ""
		}
		lo--
		return insert(nil)
	case r == 13 && multiline:
		return insert([]rune{'\n'})
	case r == 27 || r == 13 || r == 11: // Esc, Enter, Ctrl+K: handled as keys
		return text, sel, ""
	case r >= 32 || (r == 9 && multiline):
		return insert([]rune{r})
	}
	return text, sel, ""
}
