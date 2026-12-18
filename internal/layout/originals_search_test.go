package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
)

// Catalog audit (2026-12-17): a search for the original opened the sequel.
// The original ranks first now, and the sequel's own name still finds the
// sequel.
func TestSearchFindsTheOriginalFirst(t *testing.T) {
	for q, want := range map[string]string{
		"left 4 dead":    "steam-500",
		"l4d":            "steam-500",
		"left 4 dead 2":  "steam-550",
		"dark souls":     "steam-570940",
		"dark souls iii": "steam-374320",
		"dark souls 3":   "steam-374320",
	} {
		hits := SearchGames(q, 5)
		if len(hits) == 0 || hits[0].Key != want {
			got := ""
			if len(hits) > 0 {
				got = hits[0].Key + " " + hits[0].Name
			}
			t.Errorf("search %q: first hit %q, want %s", q, got, want)
		}
	}
}

// Founder (2026-12-17): a search for a game AFKed doesn't have must not
// silently open another game in its series. Both search screens say so;
// the series' own games, and a series name alone, don't.
func TestSearchSaysWhenTheGameIsntInAFKed(t *testing.T) {
	b := briefing.Demo(catchNow)
	for q, want := range map[string]string{
		"dark souls 2":   "Dark Souls 2 isn't in AFKed yet. Showing DARK SOULS: REMASTERED",
		"dark souls ii":  "Dark Souls II isn't in AFKed yet. Showing DARK SOULS III",
		"diablo ii":      "Diablo II isn't in AFKed yet. Showing Diablo III",
		"portal":         "Portal isn't in AFKed yet. Showing Portal 2",
		"call of duty 4": "Call of Duty 4 isn't in AFKed yet. Showing Call of Duty",
		"left 4 dead":    "",
		"left 4 dead 2":  "",
		"dark souls":     "",
		"dark souls iii": "",
		"battlefield":    "",
		"fallout":        "",
		"gta":            "",
		"ea fc":          "",
		"battlefield 1":  "",
	} {
		if got := NotInAFKed(q, SearchGames(q, 6)); got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
		for _, pg := range []string{PageSearch, PageDiscover} {
			L := Build(b, UIState{Page: pg, Query: q, SearchFocus: true}, ApproxMeasurer{}, 701, 2000, catchNow)
			tx := strings.Join(strings.Fields(allText(L)), " ")
			if want != "" && !strings.Contains(tx, want) {
				t.Errorf("page %v, %q: no honest line in\n%s", pg, q, tx)
			}
			if want == "" && strings.Contains(tx, "isn't in AFKed yet") {
				t.Errorf("page %v, %q: a line where the game is found", pg, q)
			}
		}
	}
}

// QA v0.94.7-RC1: with Dark Souls III open, Discover games for "dark souls
// iii" listed only Dark Souls Remastered, and the search page said "0
// results for "dark souls iii" in DARK SOULS III" under the game itself.
// The open game is listed when it's what the search asks for, and the
// game row is the answer, with no empty-results lines under it.
func TestSearchForTheOpenGameFindsIt(t *testing.T) {
	b := briefing.Demo(catchNow)
	b.GameKey, b.GameName = "steam-374320", "DARK SOULS III"
	for _, q := range []string{"dark souls iii", "dark souls 3"} {
		L := Build(b, UIState{Page: PageDiscover, Query: q, SearchFocus: true}, ApproxMeasurer{}, 701, 2000, catchNow)
		tx := allText(L)
		i, j := strings.Index(tx, "DARK SOULS III"), strings.Index(tx, "DARK SOULS: REMASTERED")
		if i < 0 || (j >= 0 && j < i) {
			t.Errorf("Discover %q: DARK SOULS III not first:\n%s", q, tx)
		}
		L = Build(b, UIState{Page: PageSearch, Query: q, SearchFocus: true}, ApproxMeasurer{}, 701, 2000, catchNow)
		tx = allText(L)
		if !strings.Contains(tx, "Open now") || strings.Contains(tx, "0 results") || strings.Contains(tx, "Nothing in AFKed's intelligence") {
			t.Errorf("Search %q: want the open game and no empty-results lines:\n%s", q, tx)
		}
	}
	// Without a query the open game stays off the Discover list.
	L := Build(b, UIState{Page: PageDiscover}, ApproxMeasurer{}, 701, 2000, catchNow)
	if strings.Contains(allText(L), "Open now") {
		t.Error("Discover without a query lists the open game")
	}
}
