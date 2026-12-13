package intel

import (
	"strings"
	"testing"
)

// TestSectionLabelIsNotTheSubject: founder 2026-12-09, the Call of Duty
// summary read "Multiplayer 3x→1.4x" for "MULTIPLAYER: Decreased Minimap zoom
// out for Birdseye Perk from 3x to 1.4x".
func TestSectionLabelIsNotTheSubject(t *testing.T) {
	c := Quantify(Fact{Kind: "nerf", Text: "MULTIPLAYER: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x"})
	if c.Subject != "Minimap zoom out for Birdseye Perk" || c.From != 3 || c.To != 1.4 {
		t.Fatalf("subject %q, %v→%v", c.Subject, c.From, c.To)
	}
	if c := Quantify(Fact{Kind: "buff", Text: "Sniper damage increased from 80 to 90"}); c.Subject != "Sniper damage" {
		t.Fatalf("plain lines unchanged: %q", c.Subject)
	}
	if c := Quantify(Fact{Kind: "buff", Text: "Ahri: Q damage 40 → 50"}); !strings.HasPrefix(c.Subject, "Ahri") {
		t.Fatalf("a name before a colon is kept: %q", c.Subject)
	}
}

// Founder review 2026-12-12: an editor's correction isn't a change, and a
// section label glued onto a line isn't what changed.
func TestNotASubjectAndSectionLabels(t *testing.T) {
	if s := ChangeSubject("This article originally mentioned that max rank increased by 20%"); s != "" {
		t.Errorf("subject %q", s)
	}
	if s := ChangeSubject("Mage Ice Barrier shield increased by 20%"); s != "Mage Ice Barrier shield" {
		t.Errorf("subject %q", s)
	}
	if got := StripSectionLabel("Hotfixes: Lacerate weapon damage per stack increased to 20%"); got != "Lacerate weapon damage per stack increased to 20%" {
		t.Errorf("%q", got)
	}
	if got := StripSectionLabel("Feral: 5 Set: Shred costs 5 less energy"); got != "Feral: 5 Set: Shred costs 5 less energy" {
		t.Errorf("a real label was stripped: %q", got)
	}
}

// TestSizesSayWhat (founder, 2026-12-12): "Health granted (+25%)" named
// nothing; ranked sizes are "up to"; a later "to 3 (was 5)" isn't the size
// of an earlier "by 30%".
func TestSizesSayWhat(t *testing.T) {
	for in, want := range map[string]string{
		"Health granted by bandages, food, and healing potions (including rejuvenation and discolored potions) increased by 25%": "Health from bandages, food, and healing potions (+25%)",
		"Mana gained from drinks increased by 25%":                                             "Mana from drinks (+25%)",
		"Fire Ward and Frost Ward base points of Ranks 1-3 increased by 30% and Rank 4 by 15%": "Fire Ward and Frost Ward (up to +30%)",
		"Classes Paladin Holy Shock base healing (before spell power) increased by 100%":       "Paladin Holy Shock base healing (+100%)",
	} {
		if got := Quantify(Fact{Kind: "buff", Text: in}).Compact(); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
	// "stat-increase" isn't the verb ("Alchemy All stat"); "Rewards" is a section.
	if got := Quantify(Fact{Kind: "buff", Text: "Professions Alchemy All stat-increase Elixirs with a 30 minute duration have had their duration increased to 1 hour"}).Subject; got != "Elixirs with a 30 minute duration" {
		t.Errorf("Alchemy subject %q", got)
	}
	if got := Quantify(Fact{Kind: "buff", Text: "Rewards Damaged Undermine Supply Crate Now provides significantly increased yields"}).Subject; got != "Damaged Undermine Supply Crate" {
		t.Errorf("crate subject %q", got)
	}
	c := Quantify(Fact{Kind: "nerf", Text: "Deepscar Brute’s War Stomp damage reduced by 30%, Cleave damage reduced by 40%, Cleave now chains to 3 targets (was 5)"})
	if c.Pct != -30 {
		t.Errorf("War Stomp: %+v", c)
	}
}
