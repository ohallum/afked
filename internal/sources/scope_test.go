package sources

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"afked/internal/catalog"
)

// TestBO7TitleScope (v0.71 P0.2; audit 2026-12-14 P0-3): a Black Ops 7
// install shows Black Ops 7, Warzone and general Call of Duty stories and
// never a story naming only Modern Warfare 4 or Black Ops 6, through the
// shared relevance step (titles: the edition's defaults). The hub with a
// player's choice filters the same way; nothing chosen shows everything.
func TestBO7TitleScope(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		T   string `json:"t"`
		S   string `json:"s"`
		BO7 bool   `json:"bo7"`
	}
	b, err := os.ReadFile("testdata/cod-headlines.json")
	if err != nil || json.Unmarshal(b, &cases) != nil || len(cases) != 50 {
		t.Fatalf("fixture: %v (%d cases)", err, len(cases))
	}
	keep := func(key, ed string, chosen []string, title string) bool {
		return len(Relevant(cat, key, ed, chosen, []Item{{Title: title}})) == 1
	}
	names := func(t string, terms ...string) bool {
		for _, x := range terms {
			if strings.Contains(t, x) {
				return true
			}
		}
		return false
	}
	for _, c := range cases {
		got := keep("steam-1938090@bo7", "", nil, c.T)
		otherOnly := names(c.T, "MW4", "Modern Warfare 4", "BO6", "Black Ops 6") && !names(c.T, "BO7", "Black Ops 7", "Warzone", "WZ", "Verdansk")
		if got && otherOnly {
			t.Errorf("another title's story in Black Ops 7: %q", c.T)
		}
		if c.BO7 && !got {
			t.Errorf("a Black Ops 7 story left out: %q", c.T)
		}
		// The umbrella entry, played as Black Ops 7, filters the same way.
		if keep("steam-1938090", "bo7", nil, c.T) != got {
			t.Errorf("umbrella played as BO7 differs: %q", c.T)
		}
		// Nothing chosen and no edition: everything.
		if !cat.OffTopic("steam-1938090", c.T) && !keep("steam-1938090", "", nil, c.T) {
			t.Errorf("filtered without a choice: %q", c.T)
		}
	}
	// Black Ops 6 the same way; a player's own choice wins.
	if keep("steam-1938090@bo6", "", nil, "Black Ops 7 Season 1 patch notes") || !keep("steam-1938090@bo6", "", nil, "BO6 Zombies Directed Mode guide") {
		t.Error("BO6 scope")
	}
	if !keep("steam-1938090@bo7", "", []string{"Modern Warfare 4"}, "Modern Warfare 4 open beta PC specs") {
		t.Error("the player's choice of Modern Warfare 4 shows it")
	}
}

// TestOSRSNoRS3 (audit 2026-12-14 P1-8): an RS3 promo on Jagex's shared
// feed ("Room For RuneScape? Free Trial & Major Updates!") never reaches
// Old School RuneScape, on any tab (one relevance step for all of them);
// Old School's own posts stay.
func TestOSRSNoRS3(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	in := []Item{
		{ID: "a", Title: "Room For RuneScape? Free Trial & Major Updates!", Role: "site", Kind: "press"},
		{ID: "b", Title: "RS3 Necromancy rework lands", Role: "site", Kind: "press"},
		{ID: "c", Title: "Old School RuneScape: Varlamore Part 3 is live", Role: "official", Kind: "official", Official: true},
		{ID: "d", Title: "Sailing skill update and Christmas event", Role: "official", Kind: "official", Official: true},
	}
	var got []string
	for _, it := range Relevant(cat, "jagex-osrs", "", nil, in) {
		got = append(got, it.ID)
	}
	if strings.Join(got, ",") != "c,d" {
		t.Fatalf("kept %v", got)
	}
}

// TestLeaksAndComparisons (audit 2026-12-14 P1-15): a headline that names
// the game only as a comparison ("Genshin Impact-style") is another game's
// story; the game's own headlines stay.
func TestLeaksAndComparisons(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	in := []Item{
		{ID: "marvel", Title: "New Marvel gacha game leak reveals co-op ARPG with Genshin Impact-style mechanics", Role: "site", Kind: "press"},
		{ID: "like", Title: "This open-world game plays just like Genshin Impact", Role: "site", Kind: "press"},
		{ID: "own", Title: "Genshin Impact 6.3 banners: every character coming", Role: "site", Kind: "press"},
		{ID: "own2", Title: "Genshin Impact-style co-op comes to Genshin Impact in 6.4", Role: "site", Kind: "press"},
	}
	var got []string
	for _, it := range Relevant(cat, "mihoyo-genshin", "", nil, in) {
		got = append(got, it.ID)
	}
	if strings.Join(got, ",") != "own,own2" {
		t.Fatalf("kept %v", got)
	}
}

// TestChapterBuildQualifiers (audit 2026-12-14 P2, Warframe): a chapter's
// build qualifier ("No Forma", "Upgraded") is not the weapon's name.
func TestChapterBuildQualifiers(t *testing.T) {
	for title, want := range map[string]string{
		"No Forma Build & Kit Explained": "",
		"Upgraded Brysko Builds":         "Brysko",
		"Budget Soma Prime Build":        "Soma Prime",
	} {
		if got := ChapterWeapon(title, false); got != want {
			t.Errorf("%q → %q, want %q", title, got, want)
		}
	}
}
