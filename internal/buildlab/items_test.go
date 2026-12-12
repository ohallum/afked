package buildlab

import (
	"testing"
	"time"
)

// TestGearStats (founder, 2026-12-12: "talents plus gear on top of base
// stats"): equipped items add their stats, armor and equip effects.
func TestGearStats(t *testing.T) {
	f := &ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]Item{
		"10041": {ID: 10041, Name: "Dreamweave Circlet", Quality: "RARE", Slot: "Head", Armor: 62, Stats: []ItemStat{{"Intellect", 15}, {"Spirit", 10}},
			Equips: []string{"Equip: Increases damage and healing done by magical spells and effects by up to 12."}},
		"20037": {ID: 20037, Name: "Arcane Crystal Pendant", Quality: "EPIC", Slot: "Neck", Stats: []ItemStat{{"Intellect", 6}},
			Equips: []string{"Equip: Improves your chance to get a critical strike with spells by 1%."}},
	}}
	got := map[string]StatLine{}
	for _, l := range f.GearStats(map[string]int{"Head": 10041, "Neck": 20037}) {
		got[l.Label] = l
	}
	if got["Intellect"].Value != 21 || got["Armor"].Value != 62 || got["Spirit"].Value != 10 {
		t.Fatalf("stats %+v", got)
	}
	if got["Damage and healing done by magical spells and effects"].Value != 12 {
		t.Fatalf("equip bonus %+v", got)
	}
	if l, ok := got["Critical strike chance (spells)"]; !ok || l.Value != 1 || l.Unit != "%" {
		t.Fatalf("equip crit %+v", got)
	}
	if !SlotAccepts("Finger 2", "Finger") || SlotAccepts("Head", "Neck") || !SlotAccepts("Main Hand", "Two-Hand") {
		t.Fatal("slots")
	}
}
