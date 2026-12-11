package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
)

// Founder (2026-12-11, WoW Forever): "there was a big update reducing cost
// of consumables… the wowhead article was only posted like an hour ago,
// but the overlay doesn't have anything about it yet". The article was
// fetched but dropped as Community chatter. End to end: it's in the
// briefing, as new, at the top.
func TestLiveChangeArticleReachesTheBriefing(t *testing.T) {
	now := time.Date(2026, 12, 11, 23, 8, 0, 0, time.UTC)
	it := sources.Item{ID: "wowhead-news:https://www.wowhead.com/news=384200", GameKey: "bnet-wow@forever",
		Title:   "Adjustments to WoW: Forever Consumables Now Live - Duration Increases and Reductions to Herb Costs",
		Summary: "Blizzard has announced adjustments to WoW: Forever consumables, which increase the duration of some Elixirs and reduce the herb cost of many recipes.",
		URL:     "https://www.wowhead.com/news=384200/adjustments-to-wow-forever-consumables-now-live-duration-increases-and",
		Source:  "Wowhead", Publisher: "Wowhead", Category: sources.CatNews, Kind: "press", Role: "site",
		Published: time.Date(2026, 12, 11, 22, 16, 34, 0, time.UTC),
		Highlights: []string{"Blizzard has announced adjustments to WoW: Forever consumables, which increase the duration of some Elixirs and reduce the herb cost of…",
			"No longer rewards Raw Winter Squid, Stonescale Eel, Devilsaur Leather, or Huge Emerald"}}
	b := Build(Input{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Items: []sources.Item{it}, Now: now, CachedAt: now})
	if b.NewsCount() < 1 || len(b.Stories) == 0 || !strings.Contains(b.Stories[0].Title, "Consumables Now Live") {
		var got []string
		for _, s := range b.Stories {
			got = append(got, s.Title)
		}
		t.Fatalf("the live change must lead the briefing as new; got %d new, stories %q", b.NewsCount(), got)
	}
}
