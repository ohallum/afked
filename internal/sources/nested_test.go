package sources

import (
	"os"
	"strings"
	"testing"
)

// TestNestedListNamesItsItems (QA v0.94.0 B121): Riot's TFT notes name a
// trait or unit in a list item that holds its changes; each change line
// keeps that name.
func TestNestedListNamesItsItems(t *testing.T) {
	html := `<h2>Traits</h2><p>Classical: we're moving power.</p><ul><li>Arcanist<ul><li>6-Piece Teamwide AP: 30% → 35%</li><li>6-Piece Arcanist AP: 75% → 80%</li></ul></li><li>Classical<ul><li>4-Piece Classical Heal: 10% → 8%</li><li>6-Piece Damage Amp: 35% → 38%</li></ul></li><li>Heartsteel<ul><li>7-Piece Enhanced Effect: +120% → +140%</li></ul></li></ul><h2>Units</h2><ul><li>Kayle<ul><li>Ability Duration: 4s → 4.5s</li></ul></li></ul>`
	got := strings.Join(ExtractHighlights(html, 12), "\n")
	for _, want := range []string{"Classical", "6-Piece Damage Amp: 35% → 38%", "Arcanist", "Kayle"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	for _, l := range strings.Split(got, "\n") {
		if strings.Contains(l, "Damage Amp") && !strings.Contains(l, "Classical") {
			t.Errorf("unnamed: %q", l)
		}
		if strings.Contains(l, "Ability Duration") && !strings.Contains(l, "Kayle") {
			t.Errorf("unnamed: %q", l)
		}
	}
}

// TestTFTNotesNameEveryChange: the real TFT 19.2 notes (read on the
// founder's PC, Dec 16 2026): every change line names its trait or unit.
func TestTFTNotesNameEveryChange(t *testing.T) {
	raw, err := os.ReadFile("testdata/tft-19-2.html")
	if err != nil {
		t.Fatal(err)
	}
	hs := ExtractHighlights(string(raw), 20)
	got := strings.Join(hs, "\n")
	for _, want := range []string{"Classical", "Arcanist", "Lillia", "Ziggs", "Damage Amp", "Heal: 305"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	names := []string{"Arcanist", "Classical", "Heartsteel", "Hitmaker", "Illbeats", "Jazz", "True Damage", "Lillia", "Neeko", "Varus", "Ziggs", "Ionic Spark"}
	for _, l := range hs {
		if !strings.Contains(l, "→") {
			continue
		}
		ok := false
		for _, n := range names {
			ok = ok || strings.Contains(l, n)
		}
		if !ok {
			t.Errorf("unnamed change: %q", l)
		}
	}
}
