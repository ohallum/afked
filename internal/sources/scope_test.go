package sources

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"afked/internal/catalog"
)

// TestBO7TitleScope (v0.71 P0.2): Black Ops 7 shows Black Ops 7 stories,
// not Modern Warfare 4, Warzone-only or Black Ops 6 ones. 50 labelled
// headlines: precision ≥ 98% and no MW4 story at all.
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
	in := ScopeFilter(cat)
	kept, right := 0, 0
	for _, c := range cases {
		got := in("steam-1938090@bo7", Item{Title: c.T, Summary: c.S})
		if got != c.BO7 {
			t.Errorf("%q: kept=%v, want %v", c.T, got, c.BO7)
		}
		if got {
			kept++
			if c.BO7 {
				right++
			}
			mw4 := strings.Contains(c.T, "MW4") || strings.Contains(c.T, "Modern Warfare 4")
			if mw4 && !strings.Contains(c.T, "BO7") && !strings.Contains(c.T, "Black Ops 7") {
				t.Errorf("MW4 story in Black Ops 7: %q", c.T)
			}
		}
		// The hub keeps everything; an unscoped game is untouched.
		if !in("steam-1938090", Item{Title: c.T}) || !in("steam-730", Item{Title: c.T}) {
			t.Errorf("hub or other game filtered %q", c.T)
		}
	}
	if kept == 0 || float64(right)/float64(kept) < 0.98 {
		t.Errorf("precision %d/%d", right, kept)
	}
	// Black Ops 6 is scoped the same way.
	if in("steam-1938090@bo6", Item{Title: "Black Ops 7 Season 1 patch notes"}) || !in("steam-1938090@bo6", Item{Title: "BO6 Zombies Directed Mode guide"}) {
		t.Error("BO6 scope")
	}
}
