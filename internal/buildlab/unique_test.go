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
