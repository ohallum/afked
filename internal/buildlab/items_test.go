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

// TestClassWeapons (audit 2026-12-14 P0-4): each class's weapon pickers
// list only what it can wield in WoW Forever, for main hand, off hand and
// ranged: a Mage sees no two-handed maces or axes.
func TestClassWeapons(t *testing.T) {
	w := func(slot, kind string) Item { return Item{Slot: slot, Kind: kind} }
	cases := []struct {
		class, slot string
		it          Item
		want        bool
	}{
		{"Mage", "Main Hand", w("Two-Hand", "Mace"), false},
		{"Mage", "Main Hand", w("Two-Hand", "Axe"), false},
		{"Mage", "Main Hand", w("Two-Hand", "Sword"), false},
		{"Mage", "Main Hand", w("Two-Hand", "Staff"), true},
		{"Mage", "Main Hand", w("One-Hand", "Dagger"), true},
		{"Mage", "Main Hand", w("Main Hand", "Sword"), true},
		{"Mage", "Off Hand", w("Held In Off-hand", "Miscellaneous"), true},
		{"Mage", "Off Hand", w("Off Hand", "Shield"), false},
		{"Mage", "Ranged", w("Ranged", "Wand"), true},
		{"Mage", "Ranged", w("Ranged", "Bow"), false},
		{"Priest", "Main Hand", w("One-Hand", "Mace"), true},
		{"Priest", "Main Hand", w("Main Hand", "Sword"), false},
		{"Rogue", "Main Hand", w("Two-Hand", "Sword"), false},
		{"Rogue", "Off Hand", w("One-Hand", "Dagger"), true},
		{"Rogue", "Ranged", w("Ranged", "Wand"), false},
		{"Warrior", "Main Hand", w("Two-Hand", "Mace"), true},
		{"Warrior", "Off Hand", w("Two-Hand", "Sword"), false},
		{"Warrior", "Off Hand", w("Off Hand", "Shield"), true},
		{"Paladin", "Main Hand", w("One-Hand", "Dagger"), false},
		{"Paladin", "Ranged", w("Relic", "Libram"), true},
		{"Paladin", "Off Hand", w("One-Hand", "Sword"), false},
		{"Shaman", "Off Hand", w("Off Hand", "Shield"), true},
		{"Shaman", "Ranged", w("Relic", "Totem"), true},
		{"Druid", "Ranged", w("Relic", "Idol"), true},
		{"Druid", "Main Hand", w("One-Hand", "Sword"), false},
		{"Hunter", "Ranged", w("Ranged", "Gun"), true},
		{"Hunter", "Main Hand", w("One-Hand", "Mace"), false},
		{"Warlock", "Main Hand", w("Two-Hand", "Staff"), true},
		{"Warlock", "Main Hand", w("One-Hand", "Axe"), false},
	}
	for _, c := range cases {
		if got := CanWear(c.class, c.slot, c.it); got != c.want {
			t.Errorf("%s %s %s %s: %v, want %v", c.class, c.slot, c.it.Slot, c.it.Kind, got, c.want)
		}
	}
	// Every class has a weapon for each of its slots in the real data's types.
	for class := range weaponSkills {
		if !CanWear(class, "Main Hand", w("Two-Hand", "Staff")) && !CanWear(class, "Main Hand", w("One-Hand", "Sword")) && !CanWear(class, "Main Hand", w("One-Hand", "Mace")) {
			t.Errorf("%s has no main hand", class)
		}
	}
}
