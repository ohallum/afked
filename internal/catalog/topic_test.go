package catalog

import "testing"

// TestOffTopicCreatorVideos: founder 2026-12-09, GTA 6 videos from Call of
// Duty creators showed in the Call of Duty briefing. A title naming another
// game (and not this one or its family) is off topic; titles naming no game,
// family games and ordinary words that happen to be game names are kept.
func TestOffTopicCreatorVideos(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cod := "steam-1938090"
	for _, tc := range []struct {
		key, title string
		off        bool
	}{
		{cod, "GTA 6 PC UPDATE CONFIRMED, ONLINE TEASER, & More!", true},
		{cod, "GTA 6 - 40+ UNREAL Mechanics & Tips I Wish I Knew Sooner", true},
		{cod, "Grand Theft Auto VI: bullet proof cars", true},
		{cod, "Fortnite Chapter 7 is wild", true},
		{cod, "BEST SMG LOADOUT after the update", false},
		{cod, "Black Ops 7 ranked tips", false},
		{cod, "This SQUAD loadout is broken", false},
		{cod, "GTA 6 vs Call of Duty: which is bigger?", false},
		{"bnet-wow", "LOL this boss is insane", false},
		{"bnet-wow", "Best Mage build in WoW", false},
	} {
		if got := c.OffTopic(tc.key, tc.title); got != tc.off {
			t.Errorf("%s %q: off=%v, want %v", tc.key, tc.title, got, tc.off)
		}
	}
}
