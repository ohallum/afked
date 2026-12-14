package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
)

// TestDiscoverSearch (founder, 2026-12-14: "In the discovery games is
// there a search bar? Needs to be"): Discover has a search box; typing
// filters your games and finds any other game AFKed knows.
func TestDiscoverSearch(t *testing.T) {
	b := briefing.Demo(catchNow)
	b.MyGames = []briefing.GameRef{{Key: "bnet-wow@forever", Name: "WoW Forever"}, {Key: "steam-730", Name: "Counter-Strike 2"}}
	L := Build(b, UIState{Page: PageDiscover}, ApproxMeasurer{}, 560, 1200, catchNow)
	if !strings.Contains(texts(L), "Search games") {
		t.Fatal("Discover has no search box")
	}
	S := Build(b, UIState{Page: PageDiscover, Query: "elden", SearchFocus: true}, ApproxMeasurer{}, 560, 1200, catchNow)
	tx := texts(S)
	if strings.Contains(tx, "Counter-Strike 2") || strings.Contains(tx, "WoW Forever") {
		t.Fatal("the search doesn't filter your games")
	}
	found := false
	for _, h := range S.Hits {
		found = found || (h.Action == ActDiscoverGame && strings.Contains(strings.ToLower(h.Tip), "elden ring"))
	}
	if !found {
		t.Fatalf("Elden Ring isn't found:\n%s", tx)
	}
	N := Build(b, UIState{Page: PageDiscover, Query: "zzzqqq"}, ApproxMeasurer{}, 560, 1200, catchNow)
	if !strings.Contains(texts(N), "No game matches") {
		t.Fatal("no honest empty result")
	}
}
