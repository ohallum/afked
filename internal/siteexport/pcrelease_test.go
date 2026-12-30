package siteexport

import (
	"strings"
	"testing"

	"afked/internal/catalog"
)

// R27: the site lists only games that are out on PC: no page, no related
// link and no search row for Grand Theft Auto VI (PS5 and Xbox only).
func TestR27SiteListsOnlyGamesOutOnPC(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	pages := gamePages(cat, chromeFrom(""))
	for p, b := range pages {
		if strings.Contains(p, "grand-theft-auto-vi") {
			t.Errorf("page %s exists for a game not out on PC", p)
		}
		if strings.Contains(string(b), "/games/grand-theft-auto-vi/") {
			t.Errorf("%s links to Grand Theft Auto VI", p)
		}
	}
	if _, ok := pages["games/grand-theft-auto-v/index.html"]; !ok {
		t.Error("Grand Theft Auto V lost its page")
	}
	if n, got := len(cat.Playable()), strings.Count(string(pages["games/index.html"]), `class="afk-row"`); got != n {
		t.Errorf("games hub lists %d games, want the %d playable PC games", got, n)
	}
}
