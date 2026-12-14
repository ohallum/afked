package buildlab

import (
	"strings"
	"testing"
	"time"
)

// TestGearSetsAndEnchants (founder, 2026-12-12: "add BIS gear and
// enchants, and compare to other sets and see what difference is + or
// minus … pieces of gear … where the gear is from").
func TestGearSetsAndEnchants(t *testing.T) {
	SetGearData(map[string]GearBlock{ForeverKey + ":raid": {Gear: []GearSpec{{Class: "Mage", Spec: "Frost", Sample: 8,
		Gear:    []GearSlot{{Slot: "Head", Name: "Spellweaver's Turban", ID: 1}, {Slot: "Ring 1", Name: "Channeler's Ring", ID: 2}},
		Enchant: []GearSlot{{Slot: "Head", Name: "Healing and Spell Damage +8", Share: 50}, {Slot: "Legs", Name: "Spell Power +6 and Armor +40", Share: 40}}}}}})
	defer SetGearData(nil)
	SetItems(&ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]Item{
		"1": {ID: 1, Name: "Spellweaver's Turban", Slot: "Head", Stats: []ItemStat{{"Intellect", 20}}, Source: "Onyxia · Onyxia's Lair"},
		"3": {ID: 3, Name: "Dreamweave Circlet", Slot: "Head", Stats: []ItemStat{{"Intellect", 15}, {"Stamina", 5}}},
	}})
	defer SetItems(nil)
	sets := GearSets("Mage")
	if len(sets) != 1 || sets[0].Label != "BiS · Frost" || sets[0].Gear["Finger 1"] != 2 || sets[0].Enchants["Head"] == "" {
		t.Fatalf("sets %+v", sets)
	}
	// Enchant stats from the enchant's own name; one name for spell power.
	got := map[string]float64{}
	for _, l := range MergeStats(EnchantStats("Spell Power +6 and Armor +40"), EnchantStats("Healing and Spell Damage +8")) {
		got[l.Label] = l.Value
	}
	if got["Spell Damage and Healing"] != 14 || got["Armor"] != 40 {
		t.Fatalf("enchant stats %v", got)
	}
	// Healing is one line however Classic words it.
	heal := MergeStats(EnchantStats("Healing Spells +11"), []StatLine{{Label: "Healing done by spells and effects", Value: 44}, {Label: "Spell Healing", Value: 9}}, EnchantStats("Damage Spells +4"), []StatLine{{Label: "Spell Damage", Value: 6}})
	if len(heal) != 2 || heal[0].Label != "Healing" || heal[0].Value != 64 || heal[1].Label != "Spell Damage" || heal[1].Value != 10 {
		t.Fatalf("healing and spell damage merge: %+v", heal)
	}
	// Wearing a set keeps talents; its gear and enchants count.
	mine := Config{"class": "8", "g.Head": "3"}
	worn := ApplySet(mine, sets[0])
	if worn["class"] != "8" || worn["g.Head"] != "1" || worn["e.Legs"] == "" {
		t.Fatalf("applied %v", worn)
	}
	stats := map[string]float64{}
	for _, l := range SetStats(worn) {
		stats[l.Label] = l.Value
	}
	if stats["Intellect"] != 20 || stats["Spell Damage and Healing"] != 14 {
		t.Fatalf("set stats %v", stats)
	}
	// Piece by piece: what's different, by name, even before the item file has it.
	diff := CompareGear(mine, worn)
	if len(diff) < 2 || diff[0].Slot != "Head" || diff[0].A != "Dreamweave Circlet" || diff[0].B != "Spellweaver's Turban" {
		t.Fatalf("gear diff %+v", diff)
	}
	if ItemName(2) != "Channeler's Ring" {
		t.Fatalf("name from the lists: %q", ItemName(2))
	}
	if opts := EnchantOptions("Head"); len(opts) != 1 || opts[0] != "Healing and Spell Damage +8" {
		t.Fatalf("enchant options %v", opts)
	}
	if it, _ := Items().Item(1); it.Source != "Onyxia · Onyxia's Lair" || WowheadItem(3) == "" {
		t.Fatal("where it's from")
	}
}

// TestClassArmor (tester, 2026-12-13: the Mage head list offered plate and
// mail helms): pickers offer what the class can wear.
func TestClassArmor(t *testing.T) {
	plate := Item{Name: "Lionheart Helm", Slot: "Head", Kind: "Plate"}
	mail := Item{Name: "Black Dragonscale Headgear", Slot: "Head", Kind: "Mail"}
	cloth := Item{Name: "Dreamweave Circlet", Slot: "Head", Kind: "Cloth"}
	if CanWear("Mage", "Head", plate) || CanWear("Mage", "Head", mail) || !CanWear("Mage", "Head", cloth) {
		t.Fatal("a Mage wears cloth")
	}
	if !CanWear("Warrior", "Head", plate) || !CanWear("Hunter", "Head", mail) || CanWear("Rogue", "Head", mail) {
		t.Fatal("Warrior plate, Hunter mail, Rogue leather")
	}
	if !CanWear("Mage", "Back", Item{Kind: "Cloth"}) || !CanWear("Mage", "Head", Item{}) {
		t.Fatal("cloaks, and items of unknown type, stay listed")
	}
}

// TestNoDuplicateUniqueGear (audit 2026-12-14 P1-2): BiS · Fury wore
// Blackhand's Breadth in both trinket slots; a set never wears the same
// ring or trinket twice, for every class and set.
func TestNoDuplicateUniqueGear(t *testing.T) {
	SetGearData(map[string]GearBlock{ForeverKey + ":raid": {Gear: []GearSpec{{Class: "Warrior", Spec: "Fury", Sample: 6,
		Gear: []GearSlot{{Slot: "Trinket 1", Name: "Blackhand's Breadth", ID: 13965}, {Slot: "Trinket 2", Name: "Blackhand's Breadth", ID: 13965},
			{Slot: "Ring 1", Name: "Magni's Will", ID: 4}, {Slot: "Ring 2", Name: "Don Julio's Band", ID: 5}}}}}})
	defer SetGearData(nil)
	for _, gs := range GearSets("Warrior") {
		if gs.Gear["Trinket 1"] == gs.Gear["Trinket 2"] || gs.Names["Trinket 2"] == "Blackhand's Breadth" {
			t.Fatalf("%s wears a unique trinket twice: %+v", gs.Label, gs.Gear)
		}
		if gs.Gear["Finger 1"] != 4 || gs.Gear["Finger 2"] != 5 {
			t.Fatalf("two different rings are both kept: %+v", gs.Gear)
		}
	}
}

// TestStatBucketsOnce (audit 2026-12-14 P2): one bucket per stat: hit in
// all its spellings, spell power in all of its, and "All Stats" counted
// in each base stat.
func TestStatBucketsOnce(t *testing.T) {
	got := map[string]float64{}
	for _, l := range MergeStats(
		[]StatLine{{Label: "Hit", Value: 1, Unit: "%"}, {Label: "Hit chance", Value: 2, Unit: "%"}, {Label: "Hit chance (spells and attacks)", Value: 1, Unit: "%"}},
		[]StatLine{{Label: "Spell power", Value: 6}, {Label: "Healing and Spell Damage", Value: 8}},
		[]StatLine{{Label: "All Stats", Value: 4}, {Label: "Strength", Value: 10}},
	) {
		got[l.Label] += l.Value
	}
	if got["Hit chance"] != 4 || got["Spell Damage and Healing"] != 14 || got["Strength"] != 14 || got["Spirit"] != 4 || got["All Stats"] != 0 || got["Hit"] != 0 {
		t.Fatalf("buckets %v", got)
	}
}

// TestEnchantChipsByClass (audit 2026-12-14 P2): a Mage's enchant chips
// are what Mages use; with none recorded, physical enchants are left out.
func TestEnchantChipsByClass(t *testing.T) {
	SetGearData(map[string]GearBlock{ForeverKey + ":raid": {Gear: []GearSpec{
		{Class: "Warrior", Spec: "Fury", Sample: 6, Enchant: []GearSlot{{Slot: "Hands", Name: "Agility +7", Share: 60}, {Slot: "Hands", Name: "Minor Haste +4", Share: 30}}},
		{Class: "Mage", Spec: "Frost", Sample: 6, Enchant: []GearSlot{{Slot: "Head", Name: "Healing and Spell Damage +8", Share: 50}}},
	}}})
	defer SetGearData(nil)
	if got := EnchantOptionsFor("Mage", "Head"); len(got) != 1 || got[0] != "Healing and Spell Damage +8" {
		t.Fatalf("Mage head %v", got)
	}
	for _, e := range EnchantOptionsFor("Mage", "Hands") {
		if strings.Contains(e, "Agility") || strings.Contains(e, "Haste") {
			t.Fatalf("Mage hands offered %q", e)
		}
	}
	if got := EnchantOptionsFor("Warrior", "Hands"); len(got) != 2 {
		t.Fatalf("Warrior hands %v", got)
	}
}
