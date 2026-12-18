package sources

import (
	"testing"

	"afked/internal/catalog"
)

// QA catalog audit (2026-12-17): Path of Exile's page led with "Path of
// Exile 2 Patch Should Make Your Armies Much Less Expensive", and World of
// Warcraft Classic's with "WoW: Forever Class Design…". A headline that
// names only a longer catalog title is about that game. A longer title
// that is this game's own name ("WoW Classic") or one of its hub's titles
// (Black Ops 7 in Call of Duty) is not.
func TestLongerTitleIsAnotherGame(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	about := func(key, title string) bool {
		g := cat.LookupKey(key)
		if g == nil {
			t.Fatalf("no %s", key)
		}
		terms, other := GameTermsForKey(cat, g, key)
		return AboutAnotherGame(Item{Title: title, Kind: "press", Source: "IGN"}, terms, other)
	}
	for _, c := range []struct {
		key, title string
		other      bool
	}{
		{"steam-238960", "Path of Exile 2 Patch Should Make Your Armies Much Less Expensive", true},
		{"steam-238960", "Path of Exile 3.27 league announced", false},
		{"ggg-poe2", "Path of Exile 2 Patch Should Make Your Armies Much Less Expensive", false},
		{"bnet-wowclassic", "WoW: Forever Class Design, Patch 12.1.7, WoW Anniversary - WoW Weekly", true},
		{"bnet-wowclassic", "WoW Classic Anniversary realms get a new phase", false},
		{"steam-1938090", "Black Ops 7 Season 1 Patch Notes", false},
	} {
		if got := about(c.key, c.title); got != c.other {
			t.Errorf("%s: %q about another game = %v, want %v", c.key, c.title, got, c.other)
		}
	}
}
