package quality

import "testing"

// TestRulesDetect: the gate's own checks find the v0.91 audit's defects
// (2026-12-15) and pass the clean versions.
func TestRulesDetect(t *testing.T) {
	sib := []string{"WoW Forever", "Forever", "Midnight"}
	own := []string{"Classic", "MoP Classic"}
	if leadSibling("New WoW Stats for WoW: Forever, Midnight and MoP Classic", sib, own) == "" {
		t.Error("a headline led by a sibling passes")
	}
	if leadSibling("MoP Classic phase 4 and what it means for Forever", sib, own) != "" {
		t.Error("a headline led by this edition is flagged")
	}
	if namedSibling("Try Cities: Skylines II this weekend for free", []string{"Cities: Skylines II"}, []string{"Cities: Skylines"}) == "" {
		t.Error("a body about the sequel passes")
	}
	for _, h := range []string{"Dev Comment: Due to a bug, Frontline Ironborn remained", "Minion Updates: Old: Mission: End your turn", "Buff: Table of contents: All PoE2 Act 5 buffs", "Read the full announcement here."} {
		if !reHeading.MatchString(h) {
			t.Errorf("heading %q passes", h)
		}
	}
	for _, ok := range []string{"Frostbolt damage increased by 5%", "New Kid now costs 2 mana"} {
		if reHeading.MatchString(ok) {
			t.Errorf("%q flagged as a heading", ok)
		}
	}
	if d := dupSentences([]string{"Rejuvenator now heals for 200 over 4 seconds.", "Rejuvenator now heals for 200 over", "4 seconds. Other text here."}); len(d) != 1 {
		t.Errorf("duplicate sentence not found: %v", d)
	}
	if overlap("Akshan: Q damage 20 → 25", "Akshan: Q damage 20 → 25 at all ranks") < 0.8 {
		t.Error("a copied card line passes")
	}
	if !reVerb.MatchString("Try the new Warden build") || reVerb.MatchString("Fortnite Shatters Records") {
		t.Error("move verb rule")
	}
}
