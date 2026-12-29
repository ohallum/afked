package layout

import "testing"

// R27: searching for GTA V (or GTA VI) never offers Grand Theft Auto VI,
// which isn't out on PC, as a game to open.
func TestR27SearchNeverListsUnreleasedPCGames(t *testing.T) {
	for _, q := range []string{"grand theft auto v", "grand theft auto", "gta", "gta 6", "gta vi", "leonida"} {
		for _, h := range SearchGames(q, 20) {
			if h.Key == "rockstar-gta6" || h.Name == "Grand Theft Auto VI" {
				t.Errorf("search %q lists %s (not out on PC)", q, h.Name)
			}
		}
	}
	hits := SearchGames("grand theft auto v", 5)
	if len(hits) == 0 || hits[0].Key != "steam-271590" {
		t.Errorf(`search "grand theft auto v" should still open Grand Theft Auto V first, got %+v`, hits)
	}
}
