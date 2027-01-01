package sources

import "testing"

// QA v0.95.2-RC3: Diablo IV's Patch Notes split "Before:" and "Now:" into
// two bullets, one of them truncated. Adjacent before/now lines of the same
// change become one "old → new" line, for any game.
func TestMergeBeforeNow(t *testing.T) {
	got := MergeBeforeNow([]string{
		"Horadric Items, Horadric Affixes: Before: +7-10% Damage when swapping weapons",
		"Horadric Items, Horadric Affixes: Now: +7-10% Vulnerable Damage",
		"Fixed a crash",
		"Ring of Starless Skies: Before: 10%",
		"Shako: Now: 20%",
	})
	if len(got) != 4 || got[0] != "Horadric Items, Horadric Affixes: +7-10% Damage when swapping weapons → +7-10% Vulnerable Damage" {
		t.Errorf("merged: %q", got)
	}
	if got[2] != "Ring of Starless Skies: Before: 10%" {
		t.Errorf("different changes merged: %q", got)
	}
}

// QA v0.95.2-RC4: the merged Necromancer line still ended "…reduced by…":
// the new text was cut off in the cache inside a clause the old text shares.
// That clause goes from both; the missing value is never filled in.
func TestMergeBeforeNowDropsSharedCut(t *testing.T) {
	got := MergeBeforeNow([]string{
		"Necromancer: Before: Your Critical Strike Chance is increased by 5%, but the amount of Skirmishers you can Summon is reduced by 50%",
		"Necromancer: Now: You gain 5% Critical Strike Chance and 10% Attack Speed, but the amount of Skirmishers you can Summon is reduced by…",
	})
	want := "Necromancer: Your Critical Strike Chance is increased by 5% → You gain 5% Critical Strike Chance and 10% Attack Speed"
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
