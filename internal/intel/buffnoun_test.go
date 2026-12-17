package intel

import (
	"testing"

	"afked/internal/sources"
)

// QA v0.94.3: WoW's Winter Veil post ("the NPC will gain the Winter Veil
// Fright buff", "once the buff wears off") read as class buffs on the
// Weekly Reset card ("▲ New This Year: When the event begins…").
func TestBuffAsAuraNameIsNotABalanceBuff(t *testing.T) {
	it := sources.Item{Highlights: []string{
		"New This Year: When the event begins, the NPC will gain the “Winter Veil Fright” buff, which lasts 30 minutes",
		"New This Year: Once the buff wears off, the event can start again",
		"Arcane Missiles damage increased by 10%",
		"Paladin: Divine Toll buffed",
	}}
	var buffs []string
	for _, f := range extractFacts([]sources.Item{it}) {
		if f.Kind == "buff" {
			buffs = append(buffs, f.Text)
		}
	}
	if len(buffs) != 2 {
		t.Errorf("buffs = %q, want the two real changes only", buffs)
	}
}
