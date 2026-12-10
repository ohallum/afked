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
