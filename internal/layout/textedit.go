package layout

import "strings"

// EditText applies one typed character to a text box (founder, 2026-12-11:
// "ctrl a doesn't work… copy paste needs to work"). The boxes have no
// cursor, so selection is all-or-nothing: Ctrl+A selects everything, Ctrl+C
// copies the whole text, Ctrl+X cuts it, Ctrl+V pastes (replacing a
// selection), and typing or Backspace replaces or clears a selection.
// multiline keeps line breaks (feedback); max caps the length in runes.
// It returns the new text, whether everything is selected, and text to put
// on the clipboard ("" for none).
func EditText(text string, selAll bool, r rune, paste func() string, multiline bool, max int) (string, bool, string) {
	t := []rune(text)
	switch {
	case r == 1: // Ctrl+A
		return text, len(t) > 0, ""
	case r == 3: // Ctrl+C
		return text, selAll, text
	case r == 24: // Ctrl+X
		return "", false, text
	case r == 22: // Ctrl+V
		p := ""
		if paste != nil {
			p = strings.ReplaceAll(paste(), "\r", "")
		}
		if !multiline {
			p = strings.Join(strings.Fields(strings.ReplaceAll(p, "\n", " ")), " ")
		}
		if selAll {
			t = nil
		}
		t = append(t, []rune(p)...)
	case r == 8: // Backspace
		if selAll {
			t = nil
		} else if len(t) > 0 {
			t = t[:len(t)-1]
		}
	case r == 13 && multiline:
		if selAll {
			t = nil
		}
		t = append(t, '\n')
	case r == 27 || r == 13 || r == 11: // Esc, Enter, Ctrl+K: handled as keys
		return text, selAll, ""
	case r >= 32 || (r == 9 && multiline):
		if selAll {
			t = nil
		}
		t = append(t, r)
	default:
		return text, selAll, ""
	}
	if max > 0 && len(t) > max {
		t = t[:max]
	}
	return string(t), false, ""
}
