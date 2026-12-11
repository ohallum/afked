package intel

import (
	"testing"
	"time"

	"afked/internal/sources"
)

func TestStaleNotice(t *testing.T) {
	now := time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC)
	title := "Blizzard has announced emergency WoW: Forever realm maintenance tonight to fix a critical issue"
	if !StaleNotice(title, "", now.Add(-22*time.Hour), time.Time{}, now) {
		t.Error("yesterday's 'tonight' maintenance has passed")
	}
	if StaleNotice(title, "", now.Add(-4*time.Hour), time.Time{}, now) {
		t.Error("this afternoon's notice for tonight is still ahead")
	}
	if StaleNotice("Maintenance: known issue with lost items, compensation coming", "", now.Add(-48*time.Hour), time.Time{}, now) {
		t.Error("an ongoing gameplay problem stays")
	}
	if !StaleNotice("Scheduled maintenance", "", now.Add(-2*time.Hour), now.Add(-time.Hour), now) {
		t.Error("ended")
	}
	if StaleNotice("Tier Token Grouping", "", now.Add(-72*time.Hour), time.Time{}, now) {
		t.Error("not a maintenance notice")
	}
}

func TestLowContextTitle(t *testing.T) {
	for title, want := range map[string]bool{
		"Ditto, we were thinking about playing WoW: Forever while writing this caption 😂": true,
		"😳🔥":                                     true,
		"WoW: Forever Raid Overview | Blizzard":  false,
		"New dungeon first look: Hall of Thanes": false,
		"Patch 1.60.2 hotfixes are now live":     false,
	} {
		if got := LowContextTitle(title); got != want {
			t.Errorf("%q: got %v want %v", title, got, want)
		}
	}
}

// TestRaidDropsAreNotRewards (founder review, 2026-12-10): "drops tier
// tokens from across all three raids" is loot, not a Twitch Drops event.
func TestRaidDropsAreNotRewards(t *testing.T) {
	loot := sources.Item{Title: "Tier Token Grouping The first tier of WoW: Forever drops tier tokens from across all three raids", Kind: "press", Role: "site"}
	if Classify(loot) == Events {
		t.Fatal("raid loot classified as a reward event")
	}
	if Classify(sources.Item{Title: "Twitch Drops are live: earn a free mount this weekend", Kind: "press", Role: "site"}) != Events {
		t.Fatal("real Twitch Drops are a reward event")
	}
}

// TestDifferentArticlesNeverMerge (founder, 2026-12-10: "the blurb under
// tier token grouping is unrelated to the tier tokens… really need you to
// learn from this"): two different articles from one outlet are never one
// story, and the game's name in every headline doesn't make them similar.
func TestDifferentArticlesNeverMerge(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	wh := func(id, title string) sources.Item {
		return sources.Item{ID: id, Title: title, URL: "https://www.wowhead.com/news/" + id, Source: "Wowhead", Publisher: "Wowhead", Kind: "press", Role: "site", Published: now.Add(-time.Hour)}
	}
	items := []sources.Item{
		wh("a", "Tier Token Grouping The first tier of WoW: Forever drops tier tokens from across all three raids"),
		wh("b", "Tier Set Bonuses Updated for WoW: Forever's First Raid Tier"),
		wh("c", "Over 300 new items were discovered from WoW: Forever's first raid tier"),
		wh("d", "WoW: Forever realm maintenance tonight"),
		wh("e", "WoW: Forever reputation farming with The Watchers"),
		wh("f", "WoW: Forever class tuning hotfixes for raid tier one"),
	}
	for _, g := range cluster(items) {
		if len(g) > 1 {
			var ts []string
			for _, x := range g {
				ts = append(ts, x.Title)
			}
			t.Fatalf("different Wowhead articles merged: %q", ts)
		}
	}
	// The same news from two outlets still merges.
	same := append(items[:0:0], items...)
	same = append(same, sources.Item{ID: "g", Title: "WoW Forever tier token grouping: the first tier drops tier tokens across all three raids", URL: "https://www.icy-veins.com/x", Source: "Icy Veins", Publisher: "Icy Veins", Kind: "press", Role: "site", Published: now.Add(-2 * time.Hour)})
	merged := false
	for _, g := range cluster(same) {
		merged = merged || len(g) == 2
	}
	if !merged {
		t.Fatal("the same news from two outlets is one story")
	}
}

// TestEsportsNewsIsNotAClaim (founder, 2026-12-10, CS2 Your Next Move:
// HLTV interviews labelled "Claim"): esports news is Community, and a
// "Claim" needs something claimable.
func TestEsportsNewsIsNotAClaim(t *testing.T) {
	hltv := func(title string) sources.Item {
		return sources.Item{Title: title, URL: "https://www.hltv.org/news/1/x", Source: "HLTV", Kind: "press", Role: "site"}
	}
	for _, it := range []sources.Item{
		hltv(`NertZ: "I think it's just easier for us because there is no pressure on us after a terrible season"`),
		hltv(`sycrone on MOUZ's season: "I give it a 7.5/10"`),
		hltv("Perfect World announce November 2028 event"),
		{Title: `ZywOo: "We played our best map"`, URL: "https://example.com/x", Kind: "press", Role: "site"},
	} {
		if c := Classify(it); c == Events {
			t.Errorf("%q classified as an event to claim", it.Title)
		}
	}
	if Classify(sources.Item{Title: "Major update 1.2: new map and ranked changes", Kind: "official", Role: "official", Official: true}) == Community {
		t.Error("'Major update' is not esports news")
	}
	if !IsClaimable("Twitch Drops are live: free case keys") || IsClaimable("Perfect World announce November 2028 event") {
		t.Error("claimable means something to claim")
	}
}
