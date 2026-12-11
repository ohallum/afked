package sources

import (
	"reflect"
	"strings"
	"testing"
)

// TestExtractGroups (founder, 2026-12-10: Wowhead "Tier Token Grouping":
// three tokens, three classes each, should be readable in the overlay).
func TestExtractGroups(t *testing.T) {
	tier := `<p>The first tier of WoW: Forever drops tier tokens from across all three raids.</p>
<ul><li><strong>Venerated</strong>: Paladin, Priest, Shaman</li><li>Zenith - Warrior, Hunter and Druid</li><li>Dreadful (Rogue, Mage, Warlock)</li></ul>`
	want := []string{"Venerated: Paladin, Priest, Shaman", "Zenith: Warrior, Hunter, Druid", "Dreadful: Rogue, Mage, Warlock"}
	if got := ExtractGroups(tier); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	table := `<table><tr><th>Token</th><th>Classes</th></tr><tr><td>Conqueror</td><td>Paladin, Priest, Warlock</td></tr><tr><td>Protector</td><td>Warrior, Hunter, Shaman</td></tr></table>`
	if got := ExtractGroups(table); len(got) != 2 || got[0] != "Conqueror: Paladin, Priest, Warlock" {
		t.Fatalf("table: %q", got)
	}
	for _, prose := range []string{
		`<p>Over 300 new items were discovered yesterday. Here are some of the coolest: swords, shields and more.</p>`,
		`<ul><li>Fixed: a crash, a hang</li><li>Note: players can farm reputation</li></ul>`,
		`<ul><li>Venerated: Paladin, Priest, Shaman</li></ul>`, // a single line is not a set
	} {
		if got := ExtractGroups(prose); got != nil {
			t.Errorf("not a group list, got %q", got)
		}
	}
}

// TestTierBonusTable (founder screenshot, 2026-12-10): a set-bonus table
// whose class cell spans two rows keeps the class on both bonuses, and
// sentences from adjacent elements don't run together.
func TestTierBonusTable(t *testing.T) {
	raw := `<p>The bonuses for the upcoming WoW: Forever tier sets have been updated on live servers.</p>
<table><tr><th>Spec</th><th>Bonus</th></tr>
<tr><td rowspan="2">Feral</td><td>2 Set: Increases the damage of your Rake ability by 10%.</td></tr>
<tr><td>5 Set: Reduces the cooldown of your Berserk ability by 15.0 sec.Barkskin ability by 20 sec</td></tr>
<tr><td>Restoration</td><td>3 Set: Reduces the cooldown of your Barkskin spell by 10 sec.Increases the range of your Rebirth spell by 15 yards.</td></tr></table>`
	hs := ExtractHighlights(raw, 6)
	joined := strings.Join(hs, " | ")
	if !strings.Contains(joined, "Feral: 5 Set") || strings.Contains(joined, "sec.Barkskin") || strings.Contains(joined, "sec.Increases") {
		t.Fatalf("highlights: %q", hs)
	}
	if got := Excerpt("The bonuses were updated on live servers. . "); strings.Contains(got, ". .") {
		t.Fatalf("stray period: %q", got)
	}
}
