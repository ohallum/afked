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
