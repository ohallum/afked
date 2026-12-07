package sources

import "testing"

func TestCleanTextBBCodeAttributes(t *testing.T) {
	for _, in := range []string{`[p align="justify"]Even the Cloak works now.[/p]`, `[p align=&quot;justify&quot;]Even the Cloak works now.[/p]`} {
		if got := CleanText(in); got != "Even the Cloak works now." {
			t.Errorf("CleanText(%q) = %q", in, got)
		}
	}
}
