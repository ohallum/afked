package layout

import "testing"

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
