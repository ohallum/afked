package buildlab

import "testing"

// TestNoItemTwice (audit 2026-12-14 v0.81.1): no gear list or set, for
// any class, spec or phase, wears the same ring or trinket in both slots.
func TestNoItemTwice(t *testing.T) {
	check := func(where string, c Config, prefix string) {
		for _, a := range []string{"Finger 1", "Ring 1", "Trinket 1"} {
			if SameItem(c[prefix+a], c[prefix+PairedSlot(a)]) {
				t.Errorf("%s wears %q in %s and %s", where, c[prefix+a], a, PairedSlot(a))
			}
		}
	}
	// The audit's list: Combat Rogue's dungeon gear names one trinket twice.
	SetGearData(map[string]GearBlock{ForeverKey: {Gear: []GearSpec{{Class: "Rogue", Spec: "Combat", Gear: []GearSlot{
		{Slot: "Trinket 1", Name: "Blackhand's Breadth", ID: 13965}, {Slot: "Trinket 2", Name: "Blackhand's Breadth", ID: 13965},
		{Slot: "Ring 1", Name: "Band A", ID: 1}, {Slot: "Ring 2", Name: "Band B", ID: 2}}}}}})
	defer SetGearData(nil)
	n := 0
	for _, class := range GearClasses() {
		for _, spec := range GearSpecs(class) {
			for _, p := range GearPhases {
				c := Config{}
				WriteGear(c, p.ID, class, spec)
				check(p.ID+" "+spec+" "+class, c, "slot.")
				n++
			}
		}
		for _, gs := range GearSets(class) {
			check(gs.Label+" "+class, ApplySet(Config{}, gs), "g.")
			n++
		}
	}
	if n == 0 {
		t.Fatal("no gear lists to check")
	}
	// The case the audit saw: a list naming one trinket twice.
	c := Config{"slot.Trinket 1": "Blackhand's Breadth|13965", "slot.Trinket 2": "Blackhand's Breadth|13965", "slot.Finger 1": "Band|1", "slot.Finger 2": "Other band|2"}
	DedupePairs(c, "slot.")
	if c["slot.Trinket 2"] != "" || c["slot.Finger 2"] == "" {
		t.Fatalf("dedupe: %v", c)
	}
}

// TestOneRowPerStat (audit 2026-12-14 v0.81.1): a stat in points and in
// percent is one row ("Critical strike chance +6% · +70"), however the
// source names it.
func TestOneRowPerStat(t *testing.T) {
	got := MergeStats([]StatLine{
		{Label: "Critical Strike", Value: 70},
		{Label: "Critical strike chance", Value: 6, Unit: "%"},
		{Label: "Hit chance", Value: 30},
		{Label: "Hit chance", Value: 4, Unit: "%"},
		{Label: "Hit Rating", Value: 10},
		{Label: "Stamina", Value: 12},
	})
	rows := map[string]string{}
	for _, l := range got {
		if _, dup := rows[l.Label]; dup {
			t.Fatalf("%s twice: %v", l.Label, got)
		}
		rows[l.Label] = l.Text()
	}
	want := map[string]string{"Critical strike chance": "+6% · +70", "Hit chance": "+4% · +40", "Stamina": "+12"}
	for k, v := range want {
		if rows[k] != v {
			t.Fatalf("%s: %q, want %q (all %v)", k, rows[k], v, rows)
		}
	}
	if len(rows) != len(want) {
		t.Fatalf("rows %v", rows)
	}
}

// TestCompareOneRowPerStat: comparing a build whose crit is in percent
// with one whose crit is in points gives one row and no made-up difference.
func TestCompareOneRowPerStat(t *testing.T) {
	a := MergeStats([]StatLine{{Label: "Critical strike chance", Value: 6, Unit: "%"}, {Label: "Critical Strike", Value: 70}})
	b := MergeStats([]StatLine{{Label: "Critical Strike", Value: 35}})
	d := CompareStats(a, b)
	if len(d) != 1 || d[0].TA != "+6% · +70" || d[0].TB != "+35" || !d[0].Mixed {
		t.Fatalf("%+v", d)
	}
	same := CompareStats(MergeStats([]StatLine{{Label: "Stamina", Value: 12}}), MergeStats([]StatLine{{Label: "Stamina", Value: 5}}))
	if len(same) != 1 || same[0].Mixed || same[0].A-same[0].B != 7 {
		t.Fatalf("%+v", same)
	}
}

// TestTTKBodyIgnoresAccuracy (audit 2026-12-14 v0.81.1): the body TTK is
// every shot landing; only "your mix and accuracy" moves with accuracy.
func TestTTKBodyIgnoresAccuracy(t *testing.T) {
	get := func(acc string) (body, mix string) {
		for _, r := range ttkResults("", Config{"dmg": "25", "rpm": "750", "hp": "100", "acc": acc}) {
			switch r.Label {
			case "TTK (body, every shot hits)":
				body = r.Value
			case "TTK (your mix and accuracy)":
				mix = r.Value
			}
		}
		return
	}
	b100, m100 := get("100")
	b50, m50 := get("50")
	if b100 == "" || b100 != b50 || m100 == m50 {
		t.Fatalf("body %s/%s, mix %s/%s", b100, b50, m100, m50)
	}
}

// TestEveryListWearable (audit v0.86 P0-2, rule 9; gear P1): whatever the
// data says, no list wears a unique ring or trinket twice, no neck/ring/
// trinket is enchanted, and enchants read one way. Uses the Dec 12 data
// pattern (Blackhand's Breadth twice, "Agility +5" on the neck).
func TestEveryListWearable(t *testing.T) {
	s := GearSpec{Class: "Rogue", Spec: "Combat",
		Gear: []GearSlot{{Slot: "Trinket 1", Name: "Blackhand's Breadth", ID: 13965}, {Slot: "Trinket 2", Name: "Blackhand's Breadth", ID: 13965},
			{Slot: "Ring 1", Name: "Fordring's Seal", ID: 1}, {Slot: "Ring 2", Name: "Fordring's Seal", ID: 1}, {Slot: "Neck", Name: "Mark of Fordring", ID: 2},
			{Slot: "Main hand", Name: "Dal'Rend's Sacred Charge", ID: 3}, {Slot: "Off hand", Name: "Dal'Rend's Tribal Guardian", ID: 4}},
		Enchant: []GearSlot{{Slot: "Neck", Name: "Agility +5"}, {Slot: "Wrist", Name: "+9 Agility"}, {Slot: "Back", Name: "+5 Agility"},
			{Slot: "Hands", Name: "Agility +10"}, {Slot: "Main hand", Name: "Crusader"}, {Slot: "Head", Name: "Healing Spells +11, Damage Spells +4"}}}
	CleanGearSpec(&s)
	seen := map[int]bool{}
	for _, g := range s.Gear {
		if seen[g.ID] {
			t.Fatalf("%s worn twice", g.Name)
		}
		seen[g.ID] = true
	}
	if len(s.Gear) != 5 {
		t.Fatalf("other slots lost: %+v", s.Gear)
	}
	got := map[string]string{}
	for _, e := range s.Enchant {
		got[e.Slot] = e.Name
	}
	if _, ok := got["Neck"]; ok {
		t.Fatal("the neck is enchanted")
	}
	if got["Wrist"] != "Agility +9" || got["Back"] != "Agility +5" || got["Main hand"] != "Crusader" || got["Head"] != "Healing Spells +11, Damage Spells +4" {
		t.Fatalf("enchants: %v", got)
	}
	if EnchantOptionsFor("Rogue", "Neck") != nil {
		t.Fatal("the neck offers enchants")
	}
}
