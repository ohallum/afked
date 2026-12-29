package quality

import (
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/sources"
)

// TestRulesDetect: the gate's own checks find the v0.91 audit's defects
// (2026-12-15) and pass the clean versions.
func TestRulesDetect(t *testing.T) {
	sib := []string{"WoW Forever", "Forever", "Midnight"}
	own := []string{"Classic", "MoP Classic"}
	if sources.LeadsWithSibling("New WoW Stats for WoW: Forever, Midnight and MoP Classic", own, sib) == "" {
		t.Error("a headline led by a sibling passes")
	}
	if sources.LeadsWithSibling("MoP Classic phase 4 and what it means for Forever", own, sib) != "" {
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

// TestGateSeesWhatTheTesterSaw (v0.92 QA, 2026-12-15): the tester's six
// AO.1 failures, as the v0.92 screens rendered them, are findings. The
// gate reported 0 because it only read the card's rows.
func TestGateSeesWhatTheTesterSaw(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	story := func(title string, sec intel.Section) briefing.Story {
		var s briefing.Story
		s.Title, s.Section, s.Published = title, sec, now.Add(-48*time.Hour)
		return s
	}
	for _, c := range []struct {
		game  string
		lines []string
		s     briefing.Story
	}{
		{"Roblox", []string{"The 30-second catch-up", "Official", "Pre-Roll Ads: A New Way to Earn on Roblox"}, story("Pre-Roll Ads: A New Way to Earn on Roblox", intel.Updates)},
		{"PUBG: BATTLEGROUNDS", []string{"The 30-second catch-up", "Official", "PGC 2026: Survival Stage Day 5 is LIVE!"}, story("PGC 2026: Survival Stage Day 5 is LIVE!", intel.Events)},
		{"Path of Exile 2", []string{"The 30-second catch-up", "Buff", "Table of contents: All Path of Exile 2 Act 5", "buffs"}, story("Table of contents: All Path of Exile 2 Act 5 buffs", intel.Meta)},
		{"VALORANT", []string{"Don't Miss Out", "View all →", "Watch The OPERATION NIGHTFALL Trailer and Claim a New", "Player Card", "End date not stated"}, story("Watch The OPERATION NIGHTFALL Trailer and Claim a New Player Card", intel.Events)},
		{"Overwatch 2", []string{"For Overwatch 2", "Heroes", "Hudson | New Hero Trailer | Overwatch 2"}, story("Hudson | New Hero Trailer | Overwatch 2", intel.Media)},
		{"Path of Exile 2", []string{"Your Next Move", "1", "Try", "Table of contents: All Path of Exile 2 Act 5 buffs"}, story("Table of contents: All Path of Exile 2 Act 5 buffs", intel.Meta)},
	} {
		if f := CheckCatchUp(c.lines, c.game, []briefing.Story{c.s}, now, nil); len(f) != 1 {
			t.Errorf("%s: %q not caught (%v)", c.game, c.s.Title, f)
		}
	}
	if sources.LeadsWithSibling("Slay the Spire 2: For Your Consideration", []string{"Slay the Spire 2", "StS2"}, []string{"Slay the Spire", "StS1"}) != "" {
		t.Error("a game's own name containing its sibling's is flagged")
	}
	// A real change on the card is fine.
	ok := story("Patch 3.2 notes: Warden fire rate 6.5 → 7", intel.Updates)
	if f := CheckCatchUp([]string{"The 30-second catch-up", "Patch 3.2 notes: Warden fire rate 6.5 → 7"}, "VALORANT", []briefing.Story{ok}, now, nil); len(f) != 0 {
		t.Errorf("a patch row flagged: %v", f)
	}
	// A title quoted inside a gameplay row isn't a row of its own.
	quoted := story("Finder’s Feast - Holiday Skin Event!", intel.Events)
	if f := CheckCatchUp([]string{"The 30-second catch-up", "Patch 3.2 notes: Warden fire rate 6.5 → 7", "Also: Finder’s Feast - Holiday Skin Event!"}, "VALORANT", []briefing.Story{ok, quoted}, now, map[string]bool{ok.Title: true}); len(f) != 0 {
		t.Errorf("a quoted title flagged as a row: %v", f)
	}

}

// TestChangeNamedRule (R9, v0.93.4 QA B15–B18).
func TestChangeNamedRule(t *testing.T) {
	for _, c := range []struct {
		line string
		bad  bool
	}{
		{"Topple Percent To AoE 45% → 45%", true},
		{"Over 250 items buffed", true},
		{"Related Articles: Warden buffs and TPM/Secureboot requirements coming soon to PC", true},
		{"First draw time increased", true},
		{"Akshan, Q - Avengerang: Damage 8 → 12", false},
		{"Paladin Holy Shock, Judgment and 1 more", false},
	} {
		got := !briefing.ChangeLineOK(c.line) || reUnnamedChange.MatchString(c.line)
		if got != c.bad {
			t.Errorf("%q: flagged %v, want %v", c.line, got, c.bad)
		}
	}
}

// R27: the catalog-wide rule is wired into the gate and is at zero.
func TestR27CatalogFindingsZero(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	if fs := CatalogFindings(cat); len(fs) != 0 {
		t.Errorf("R27.pc findings: %+v", fs)
	}
}
