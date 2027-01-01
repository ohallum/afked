package sources

import (
	"testing"

	"afked/internal/catalog"
)

// QA v0.95.2-RC5: "The Most Broken Item Combo In Dota History" was dropped
// from Dota 2's Watch as another game's. A numbered game's base name is its
// own when no other catalog game shares it.
func TestSeriesBaseNamesTheGame(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"steam-570": "Dota", "bnet-overwatch2": "Overwatch", "steam-730": "Counter-Strike"}
	for key, base := range want {
		g := cat.LookupKey(key)
		if g == nil {
			t.Fatalf("%s not in catalog", key)
		}
		terms, _ := GameTerms(cat, g)
		if !MentionsAny("The Most Broken Item Combo In "+base+" History", terms) {
			t.Errorf("%s: %q doesn't name the game", g.Name, base)
		}
	}
	if g := cat.ByName("Path of Exile 2"); g != nil {
		if seriesBase(cat, g) != "" {
			t.Error("Path of Exile 2 took Path of Exile's name")
		}
	}
}
