package briefing

import (
	"testing"

	"afked/internal/sources"
)

// QA v0.95.2-RC3/RC4: Apex Legends Mobile and Rust Console videos on the PC
// games' Watch and meta tabs. A separate edition's videos stay off; a
// catalog game that is that edition keeps them.
func TestOtherEditionVideos(t *testing.T) {
	v := func(title string) sources.Item {
		return sources.Item{Title: title, Kind: "video", URL: "https://www.youtube.com/watch?v=x"}
	}
	for _, c := range []struct {
		title, game string
		terms       []string
		drop        bool
	}{
		{"APEX LEGENDS MOBILE IS BACK!? BEST PING, VPN & SETTINGS GUIDE", "Apex Legends", []string{"Apex Legends", "Apex"}, true},
		{"Excavator Update & Skins 🛢 Rust Console 🎮 PS5, XBOX", "Rust", []string{"Rust"}, true},
		{"70 KILLS IN 20 MINUTES NEW FASTEST RUSH GAMEPLAY PUBG Mobile - BGMI", "PUBG: BATTLEGROUNDS", []string{"PUBG", "Battlegrounds"}, true},
		{"Apex Legends Season 27 ranked guide", "Apex Legends", []string{"Apex Legends", "Apex"}, false},
		{"Rust on PS5 vs PC: which to buy", "Rust", []string{"Rust"}, false},
		{"Best sensitivity for PUBG Mobile", "PUBG Mobile", []string{"PUBG Mobile"}, false},
	} {
		if got := otherEdition(v(c.title), c.game, c.terms); got != c.drop {
			t.Errorf("%q on %s: drop=%v, want %v", c.title, c.game, got, c.drop)
		}
	}
	// QA v0.95.2-RC6: the edition as a hashtag.
	hv := sources.Item{Kind: "video", Title: "700k Scar-H Phantom Blade Hacker build - Delta Force #deltaforcemobile", URL: "https://www.youtube.com/watch?v=x"}
	if !OtherEdition(hv, "Delta Force") {
		t.Error("#deltaforcemobile kept on Delta Force")
	}
	if OtherEdition(sources.Item{Kind: "video", Title: "Best Scar-H build #deltaforce #fps", URL: "https://www.youtube.com/watch?v=y"}, "Delta Force") {
		t.Error("#deltaforce is the PC game")
	}
}
