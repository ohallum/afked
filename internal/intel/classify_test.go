package intel

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
)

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

// Founder (2026-12-11, WoW Forever): Wowhead's "Adjustments to WoW: Forever
// Consumables Now Live - Duration Increases and Reductions to Herb Costs"
// (posted about an hour before) wasn't in the overlay. It matched no
// pattern, fell through to Community, and the junk filter drops
// single-source press in Community. A plain-words gameplay change is an
// update; community chatter stays community.
func TestPlainWordsGameChangeIsAnUpdate(t *testing.T) {
	// The real items from the founder's cache (title and summary as fetched).
	summaries := map[string]string{
		"Adjustments to WoW: Forever Consumables Now Live - Duration Increases and Reductions to Herb Costs": "Blizzard has announced adjustments to WoW: Forever consumables, which increase the duration of some Elixirs and reduce the herb cost of many recipes.",
		"Josh Greenfield Announces Significant Reduction to Consumable Cost Coming in WoW: Forever":          "Josh Greenfield has announced on social media that the resource costs of many consumables will be significantly reduced soon in WoW: Forever.",
	}
	highlights := []string{
		"Blizzard has announced adjustments to WoW: Forever consumables, which increase the duration of some Elixirs and reduce the herb cost of…",
		"Over the first 48 hours of raids and the adjustments that we made to encounters yesterday, we’ve been keeping a close eye on raid…",
		"Rewards Damaged Undermine Supply Crate Now provides significantly increased yields across the crate’s material pool, with stronger…",
		"No longer rewards Raw Winter Squid, Stonescale Eel, Devilsaur Leather, or Huge Emerald",
	}
	press := func(title string) sources.Item {
		it := sources.Item{Title: title, Summary: summaries[title], Source: "Wowhead", Publisher: "Wowhead", Kind: "press", Role: "site", Category: sources.CatNews, URL: "https://www.wowhead.com/news=1/x",
			Published: time.Date(2026, 12, 11, 22, 16, 0, 0, time.UTC)} // as posted (16:16 CST)
		if strings.Contains(title, "Now Live") {
			it.Highlights = highlights
		}
		return it
	}
	for _, title := range []string{
		"Adjustments to WoW: Forever Consumables Now Live - Duration Increases and Reductions to Herb Costs",
		"Josh Greenfield Announces Significant Reduction to Consumable Cost Coming in WoW: Forever",
	} {
		it := press(title)
		if Classify(it) == Community {
			t.Fatalf("%q classified as Community", title)
		}
		stories, stats := AnalyzeStats([]sources.Item{it}, nil, time.Date(2026, 12, 11, 23, 0, 0, 0, time.UTC))
		if len(stories) != 1 {
			t.Fatalf("%q dropped: %v", title, stats.Examples)
		}
	}
	if got := Classify(press("Adjustments to WoW: Forever Consumables Now Live - Duration Increases and Reductions to Herb Costs")); got != Updates {
		t.Fatalf("a change that's live is What Actually Changed, got %s", got)
	}
	if got := Classify(sources.Item{Title: "Anyone else think the herb cost reduction is too small?", Source: "r/wow", Kind: "community", Category: sources.CatNews}); got == Updates {
		t.Fatal("community chatter about a change stays community")
	}
}

// TestAccountRecapIsNotMeta: B38 (v0.90 test, 2026-12-14).
func TestAccountRecapIsNotMeta(t *testing.T) {
	it := sources.Item{Title: "How to get your Battle.net 30-year recap", Category: sources.CatMeta, Official: true}
	if Classify(it) == Meta {
		t.Error("a Battle.net recap is in Meta")
	}
}

// TestEsportsIsNotAnEvent (v0.92 QA, 2026-12-15).
func TestEsportsIsNotAnEvent(t *testing.T) {
	for _, title := range []string{"FNCS Global Championship 2026 drama: pros call out the format", "PGC 2026: Survival Stage Day 5 is LIVE!"} {
		if s := Classify(sources.Item{Title: title, Category: sources.CatEvent}); s == Events {
			t.Errorf("%q in Events", title)
		}
	}
}
