package sources

import (
	"strings"
	"testing"
)

// TestChangeLinesNameThingAndPart (v0.93.4 QA B17, B18): a change under a
// champion's heading and its ability's heading names both; a weapon's
// heading names the weapon.
func TestChangeLinesNameThingAndPart(t *testing.T) {
	html := `<h2>Champions</h2><h3>Akshan</h3><h4>Q - Avengerang</h4><ul><li>Damage: 8 / 16 / 24 ⇒ 12 / 21 / 30</li></ul>` +
		`<h4>Passive - Dirty Fighting</h4><ul><li>On-Hit and On-Attack Effects: 25% Damage ⇒ 30% Damage</li></ul>` +
		`<h3>Kai'Sa</h3><h4>Q - Icathian Rain</h4><ul><li>Damage: 40 / 55 / 70 ⇒ 35 / 50 / 65</li></ul>` +
		`<h2>Weapons</h2><h3>C.A.R. SMG</h3><ul><li>First draw time increased from 0.4 to 0.5 seconds</li></ul>`
	hl := strings.Join(ExtractHighlights(html, 12), "\n")
	for _, want := range []string{"Akshan, Q - Avengerang: Damage", "Akshan, Passive - Dirty Fighting: On-Hit", "Kai'Sa, Q - Icathian Rain: Damage", "C.A.R. SMG: First draw time increased"} {
		if !strings.Contains(hl, want) {
			t.Errorf("missing %q in:\n%s", want, hl)
		}
	}
}
