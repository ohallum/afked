package intel

import (
	"testing"

	"afked/internal/catalog"
)

// R27: Discover never suggests a game that isn't out on PC.
func TestR27DiscoverSkipsGamesNotOutOnPC(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, cur := range []string{"steam-271590", "steam-1174180", "steam-1938090", ""} {
		for _, s := range Recommend(cat, cur, nil, 50) {
			if g := cat.LookupKey(s.GameID); g != nil && !g.OnPC() {
				t.Errorf("Discover from %q suggests %s (not out on PC)", cur, g.Name)
			}
		}
	}
}
