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
