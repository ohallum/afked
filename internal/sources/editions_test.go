package sources

import (
	"testing"

	"afked/internal/catalog"
)

// TestEditionGuardBothWays (RT-P01, v0.92 QA B01, 2026-12-15): every
// edition keeps out the others' posts, the default edition ("bnet-wow"
// is retail) included, and siblings work in both directions.
func TestEditionGuardBothWays(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	about := func(key string, it Item) bool {
		g := cat.LookupKey(cat.Canonical(key))
		if g == nil {
			t.Fatalf("no game %s", key)
		}
		terms, other := GameTermsForKey(cat, g, key)
		return AboutAnotherGame(it, terms, other)
	}
	undermine := Item{Title: "Undermine Supply Crates Now Drop More Valuable Rewards", Summary: "The Undermine Supply Crates bought with Reals are now much more lucrative.", Kind: "press"}
	for _, c := range []struct {
		key  string
		it   Item
		drop bool
	}{
		{"bnet-wow", undermine, true}, // B01: a Forever post with no edition in its headline
		{"bnet-wow", Item{Title: "Adjustments to WoW: Forever Consumables Now Live", Kind: "press"}, true},
		{"bnet-wow", Item{Title: "New Level 60 Only Zone Content Coming in Future Patch", Summary: "Designed for leveling 57 to 60 in WoW: Forever.", Kind: "press"}, true},
		{"bnet-wow", Item{Title: "Midnight Patch 12.2 PTR: Mythic+ changes", Kind: "press"}, false},
		{"bnet-wow@forever", undermine, false},
		{"bnet-wow@forever", Item{Title: "Midnight Patch 12.2 PTR: Mythic+ changes", Kind: "press"}, true},
		{"bnet-wow@classic", Item{Title: "New WoW Stats for WoW: Forever, Midnight and MoP Classic", Kind: "press"}, true},
		{"bnet-wow@classic", Item{Title: "TBC Anniversary Phase 4 starts January 14", Kind: "press"}, false},
		{"steam-255710", Item{Title: "Park Adventures | Release Trailer | Cities: Skylines II", Kind: "video"}, true},
		{"steam-646570", Item{Title: "Slay the Spire 2: For Your Consideration", Official: true}, true},
		{"steam-2868840", Item{Title: "Slay the Spire 2: For Your Consideration", Official: true}, false},
		{"steam-2868840", Item{Title: "Slay the Spire: Ascension 20 guide", Kind: "press"}, true}, // symmetric: StS1 is StS2's sibling
	} {
		if got := about(c.key, c.it); got != c.drop {
			t.Errorf("%s / %q: dropped=%v, want %v", c.key, c.it.Title, got, c.drop)
		}
	}
}
