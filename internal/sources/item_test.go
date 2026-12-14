package sources

import (
	"strings"
	"testing"
)

func TestCleanTextBBCodeAttributes(t *testing.T) {
	for _, in := range []string{`[p align="justify"]Even the Cloak works now.[/p]`, `[p align=&quot;justify&quot;]Even the Cloak works now.[/p]`} {
		if got := CleanText(in); got != "Even the Cloak works now." {
			t.Errorf("CleanText(%q) = %q", in, got)
		}
	}
}

func TestChaptersAndWeapons(t *testing.T) {
	desc := "To support my videos: 0:00 Intro and TGD Data Progress! 0:43 Best Stat Lookup Tool - Close Range 12:36 Jackal Best Build 14:34 Static HV Best Build 16:05 C9 Build (Easy Meta) 19:15 Kar98k Build (It is still great)"
	ch := ExtractChapters(desc)
	if len(ch) != 6 || ch[2].At != 756 || ch[2].Title != "Jackal Best Build" {
		t.Fatalf("chapters: %+v", ch)
	}
	var got []string
	for _, c := range ch {
		if w := ChapterWeapon(c.Title, false); w != "" {
			got = append(got, w)
		}
	}
	if strings.Join(got, ",") != "Jackal,Static HV,C9,Kar98k" {
		t.Errorf("weapons: %v", got)
	}
	if w := ChapterWeapon("#3 - XM4", true); w != "XM4" {
		t.Errorf("top-list rank: %q", w)
	}
	if w := ChapterWeapon("0:20 Best Perks & Equipment", true); w != "" {
		t.Errorf("not a weapon: %q", w)
	}
}

func TestChapterWeaponsRealFormats(t *testing.T) {
	cases := map[string]string{
		"WARZONE Best Mosin Nagant & M4 Hurricane META Loadout": "Mosin Nagant,M4 Hurricane",
		"WARZONE Best Axion & WZ.55 Striga META Loadout":        "Axion,WZ.55 Striga",
		"Cronen Squall & ISO Builds":                            "Cronen Squall,ISO",
		"M4, PPSH, Han & Vel Builds":                            "M4,PPSH,Han,Vel",
		"Striga & Cronen Final Class Setup":                     "Striga,Cronen",
		"WARZONE New Best Loadouts After Season 1 Reloaded":     "",
		"WARZONE Best Perks & Equipment After Update":           "",
		"TTK Spreadsheet & Shot Distribution Analysis":          "",
		"Jackal Best Build":                                     "Jackal",
	}
	for in, want := range cases {
		if got := strings.Join(ChapterWeapons(in, false), ","); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

func TestExtractTalents(t *testing.T) {
	code := "CcQAAAAAAAAAAAAAAAAAAAAAAAzMzMDzYmZmZmhZGMzYGAAAAAAAAAAAAzYmBmxMMzysMbMzYbmZGzMzMLzMLAA"
	desc := "Thanks for watching!\nRaid talents: " + code + "\nhttps://www.wowhead.com/talent-calc/x"
	got := ExtractTalents(desc)
	if len(got) != 1 || got[0].Code != code || got[0].Label != "Raid talents" {
		t.Fatalf("talents: %+v", got)
	}
	if len(ExtractTalents("ThisIsJustAVeryLongCamelCaseWordWithoutAnyDigitsThatGoesOnAndOnForeverAndEverAndEver ok")) != 0 {
		t.Error("a long word is not a talent string")
	}
}

func TestHighlightsKeepSubjectHeading(t *testing.T) {
	raw := "<h3>Annie</h3><ul><li>Tibbers Health: 1150 → 1275</li></ul><h3>Champions</h3><ul><li>Base armor increased from 30 to 32 for all ranged champions</li></ul>"
	h := ExtractHighlights(raw, 10)
	joined := strings.Join(h, " | ")
	if !strings.Contains(joined, "Annie: Tibbers Health") {
		t.Errorf("subject heading kept: %v", h)
	}
	if strings.Contains(joined, "Champions:") {
		t.Errorf("category headings are not subjects: %v", h)
	}
}

// TestNoEmptyBrackets (audit 2026-12-14 v0.81.1): a link stripped from
// inside brackets doesn't leave "()" behind.
func TestNoEmptyBrackets(t *testing.T) {
	got := CleanText(`Loot a Winterspring Blood Sample (https://www.wowhead.com/item=1 ) from oozes (<img src="x.png">).`)
	if g2 := CleanText("A Blood Sample (https://www.wowhead.com/item=1) drops."); g2 != "A Blood Sample drops." {
		t.Fatalf("%q", g2)
	}
	if strings.Contains(got, "()") || strings.Contains(got, "[]") || !strings.Contains(got, "Winterspring Blood Sample from oozes") {
		t.Fatalf("%q", got)
	}
}

// TestNavLine (founder, 2026-12-14): a site's menu scraped as highlights
// isn't article text; real lines with colons are.
func TestNavLine(t *testing.T) {
	for _, l := range []string{"Best PC games : Our all-time favorites", "Free PC games : Freebie fest"} {
		if !NavLine(l) {
			t.Errorf("%q is navigation", l)
		}
	}
	for _, l := range []string{"Hunter: Decreased the enemy detection radius from 30 meters to 22 meters", "Patch 1.17 is live.", "Lone Wolf now increases damage done while the Hunter has no pet by 15% (was 20%)", "Note: servers restart at 3 PM"} {
		if NavLine(l) {
			t.Errorf("%q isn't navigation", l)
		}
	}
}

// TestSpaceBeforePunct (founder audits): "ELDEN RING ." and "Path of
// Exile 2 , where" lose the stray space; numbers and ellipses stay.
func TestSpaceBeforePunct(t *testing.T) {
	for in, want := range map[string]string{
		"Patch 1.17 has been released for ELDEN RING .":     "Patch 1.17 has been released for ELDEN RING.",
		"the Shadow in Path of Exile 2 , where to put them": "the Shadow in Path of Exile 2, where to put them",
		"Version 1.0 is live.":                              "Version 1.0 is live.",
	} {
		if got := TidyBrackets(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

// TestTidyCaps (founder, 2026-12-14: Dota 2's "NEW HERO: BEX & BOGG").
func TestTidyCaps(t *testing.T) {
	for in, want := range map[string]string{
		"NEW HERO: BEX & BOGG":              "New Hero: Bex & Bogg",
		"PATCH 7.42 IS LIVE":                "Patch 7.42 Is Live",
		"NEW PTR CHANGES FOR DLC 2":         "New PTR Changes For DLC 2",
		"Dota 2 Update - 12/7/2026":         "Dota 2 Update - 12/7/2026",
		"The Dark Carnival Returns: COSMIC": "The Dark Carnival Returns: COSMIC",
	} {
		if got := TidyCaps(in); got != want {
			t.Errorf("TidyCaps(%q) = %q, want %q", in, got, want)
		}
	}
}
