package intel

import "testing"

// TestOfferKind: founder, 2026-12-10 ("is purple campfire really an
// event?"). Cosmetics and drops are rewards; shop items aren't events.
func TestOfferKind(t *testing.T) {
	for title, want := range map[string]string{
		"Twitch Drops: Purple Campfire":                 "reward",
		"Purple Campfire":                               "reward",
		"Free Purple Campfire skin, claim it now":       "reward",
		"Winter Solstice event is live until January 4": "event",
		"Community tournament finals this Saturday":     "event",
		"Double XP weekend starts Friday":               "event",
		"Holiday sale: Deluxe Edition 40% off":          "shop",
		"New bundle in the item shop":                   "shop",
	} {
		if got := OfferKind(title); got != want {
			t.Errorf("%q: got %s, want %s", title, got, want)
		}
	}
}

// TestGuideTitles: founder, 2026-12-10 (CS2 screenshot): commentary is not
// a guide just because it says "farm".
func TestGuideTitles(t *testing.T) {
	for title, want := range map[string]bool{
		"CS2 2026 - Year of the Bot Farm":           false,
		"The state of Gold Nova in 2026":            false,
		"CS2 smoke lineups for Mirage (every site)": true,
		"Best CS2 settings for FPS in 2026":         true,
		"How to farm gold fast in WoW Classic":      true,
		"Beginner's guide to Path of Exile 2":       true,
		"Diablo 4 XP farming guide Season 9":        true,
	} {
		if got := IsGuideTitle(title); got != want {
			t.Errorf("%q: got %v, want %v", title, got, want)
		}
	}
}
