package sources

import (
	"testing"

	"afked/internal/catalog"
)

// Catalog audit (2026-12-17): "left 4 dead" opened Left 4 Dead 2 and
// "dark souls" opened Dark Souls III. The originals are their own catalog
// games now, and each one's page treats the sequel's stories as another
// game's (and the sequel treats the original's the same way).
func TestOriginalsAreTheirOwnGames(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	about := func(key, title string) bool {
		g := cat.LookupKey(key)
		if g == nil {
			t.Fatalf("no %s in the catalog", key)
		}
		terms, other := GameTermsForKey(cat, g, key)
		return AboutAnotherGame(Item{Title: title, Kind: "press", Source: "IGN"}, terms, other)
	}
	for _, c := range []struct {
		key, title string
		other      bool
	}{
		{"steam-500", "Left 4 Dead 2 gets a new community update", true},
		{"steam-500", "Left 4 Dead servers get a stability fix", false},
		{"steam-550", "Left 4 Dead 2 gets a new community update", false},
		{"steam-570940", "Dark Souls III patch 1.15 is live", true},
		{"steam-570940", "Dark Souls Remastered servers are back online", false},
		{"steam-374320", "Dark Souls III patch 1.15 is live", false},
	} {
		if got := about(c.key, c.title); got != c.other {
			t.Errorf("%s: %q about another game = %v, want %v", c.key, c.title, got, c.other)
		}
	}
}
