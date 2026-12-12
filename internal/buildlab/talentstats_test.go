package buildlab

import (
	"strings"
	"testing"
)

// TestTalentStats (founder, 2026-12-12): Blizzard's talent text at the
// held rank becomes signed, unit-carrying stat lines, added up by stat;
// abilities and procs aren't stats; two builds line up for comparison.
func TestTalentStats(t *testing.T) {
	cases := []struct{ text, want string }{
		{"Increases the critical strike chance of your Arcane spells by 6%.", "Critical strike chance (Arcane spells) +6%"},
		{"Improves your chance to hit with all spells by 6%.", "Hit chance (spells) +6%"},
		{"Reduces the mana cost of your Frost spells by 15% and reduces the threat caused by your Frost spells by 30%.", "Mana cost (Frost spells) −15%|Threat (Frost spells) −30%"},
		{"Increases the damage done by your spells by 3% and your critical strike chance by 3%.", "Damage (spells) +3%|Critical strike chance +3%"},
		{"Reduces the cooldown of your Fire Blast spell by 2 sec and increases its range by 15 yards.", "Cooldown (Fire Blast spell) −2 s|Range (Fire Blast spell) +15 yd"},
		{"Reduces the cooldown of your Shield Wall ability by 11.0 min.", "Cooldown (Shield Wall ability) −11 min"},
		{"Increases the area of effect of your Shouts by 50% and reduces the Rage cost by of your Shouts and Howls by 25%.", "Rage cost (Shouts and Howls) −25%"},
		{"Increases all damage you deal by 10% while a shield is equipped.", "Damage +10%"},
		{"Increases the damage dealt by your Cone of Cold spell by 35%.", "Damage (Cone of Cold spell) +35%"},
		{"When activated, increases your Physical damage done by 20% and makes you immune to Fear effects. Lasts 30 sec.", ""},
		{"Gives your Fire spells a 10% chance to stun the target for 2 sec.", ""},
	}
	for _, c := range cases {
		var got []string
		for _, l := range talentStats("T", c.text, 1, 1) {
			got = append(got, l.Label+" "+l.Text())
		}
		g := strings.Join(got, "|")
		for _, w := range strings.Split(c.want, "|") {
			if w != "" && !strings.Contains(g, w) {
				t.Errorf("%q\n got %q\nwant %q", c.text, g, w)
			}
		}
		if c.want == "" && g != "" {
			t.Errorf("%q: not a stat, got %q", c.text, g)
		}
	}
	a := []StatLine{{Label: "Hit chance (spells)", Value: 6, Unit: "%"}, {Label: "Intellect", Value: 10, Unit: "%"}}
	b := []StatLine{{Label: "Hit chance (spells)", Value: 4, Unit: "%"}, {Label: "Parry chance", Value: 5, Unit: "%"}}
	d := CompareStats(a, b)
	if len(d) != 3 || d[0].Label != "Hit chance (spells)" || d[0].A != 6 || d[0].B != 4 {
		t.Fatalf("compare %+v", d)
	}
}
