package sources

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"afked/internal/catalog"
)

// TestBO7TitleScope (v0.71 P0.2; content audit 2026-12-14 §1, which
// overrides audit 2026-12-14 P0-3): Modern Warfare 4 launched Oct 23,
// 2026 and is a current Call of Duty, so a Black Ops 7 install shows every
// title until the player chooses (no MW4 filter); its own title comes
// first and every row is labelled. A player's choice filters.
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
		if names(c.T, "MW4", "Modern Warfare 4") && !cat.OffTopic("steam-1938090", c.T) && !got {
			t.Errorf("a Modern Warfare 4 story hidden without a choice: %q", c.T)
		}
		if got && !keep("steam-1938090@bo7", "", []string{"Black Ops 7", "Warzone"}, c.T) && !names(c.T, "MW4", "Modern Warfare 4", "BO6", "Black Ops 6", "DMZ", "CDL", "Call of Duty League") {
			t.Errorf("choosing BO7 + Warzone dropped a story naming neither another title: %q", c.T)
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
	// A player's own choice wins.
	if keep("steam-1938090@bo7", "", []string{"Black Ops 7"}, "MW4 DMZ gets a PvE mode in Season 1 Reloaded") {
		t.Error("a choice of Black Ops 7 still showed Modern Warfare 4")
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

// TestEditionGuard (audit v0.86 P0-1, rule 8): retail World of Warcraft
// shows no WoW Forever raids or hotfixes; Call of Duty played as Black
// Ops 7 shows no MW4 or its DMZ, even when the headline doesn't say MW4.
func TestEditionGuard(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	keep := func(key, ed, title string) bool {
		return len(Relevant(cat, key, ed, nil, []Item{{Title: title, Official: true}})) == 1
	}
	for _, out := range []string{
		"More Changes to Anara Chillwind in Hyjal Summit - WoW: Forever Hotfixes for December 11th",
		"Massive WoW: Forever Raid Nerfs to Barrow Deeps and Hyjal Summit - 25% Melee Damage Across the Board",
		"Blizzard Increasing Item Level of Some Drops in Barrow Deeps and Hyjal Summit Raids",
		"How to Earn Tier 0.5 Gear in WoW: Forever - Gear Up for Raid",
	} {
		if keep("bnet-wow", "forever", out) {
			t.Errorf("retail WoW shows a Forever story: %q", out)
		}
		if !keep("bnet-wow@forever", "", out) {
			t.Errorf("WoW Forever lost its own story: %q", out)
		}
	}
	for _, in := range []string{
		"More Talebound Nerfs on Normal Difficulty - Patch 12.1.7 Hotfixes for December 11th",
		"Discover Midnight: Echoes of the Worldcore, Talebound, the WoW: Forever Podcast, and More in WoW Weekly",
	} {
		if !keep("bnet-wow", "", in) {
			t.Errorf("retail WoW lost its own story: %q", in)
		}
	}
	if !keep("steam-1938090", "bo7", "DMZ gets PvE mode in Modern Warfare 4 Season 1 Reloaded") {
		t.Error("Call of Duty (Black Ops 7) hid a current Modern Warfare 4 story (content audit 2026-12-14 §1)")
	}
	if !keep("steam-1938090", "bo7", "Warzone Season 1 Reloaded patch notes") {
		t.Error("Call of Duty lost Warzone")
	}
}
