package intel

import "testing"

// QA v0.95.2-RC4: Diablo IV's Builds and TL;DR read "Necromancer: (−50%)"
// from "Critical Strike Chance is increased by 5%, but the amount of
// Skirmishers you can Summon is reduced by 50%". Changes going different
// ways in one line aren't one number; same-way ones still are.
func TestMixedChangesAreNotOneNumber(t *testing.T) {
	if c := Quantify(Fact{Text: "Necromancer: Your Critical Strike Chance is increased by 5%, but the amount of Skirmishers you can Summon is reduced by 50%"}); c.Numeric {
		t.Errorf("mixed change quantified: %+v", c)
	}
	if c := Quantify(Fact{Text: "Necromancer: Now: You gain 20% Damage Reduction, but the amount of Cold Mages you can Summon is reduced by 50%"}); c.Numeric {
		t.Errorf("trade-off quantified: %+v", c)
	}
	if c := Quantify(Fact{Text: "War Stomp damage reduced by 30%, Cleave damage reduced by 40%"}); !c.Numeric {
		t.Errorf("same-way change lost its number: %+v", c)
	}
}
