package briefing

import (
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// Demo returns a briefing for a fictional game, used by `--demo` and the
// design preview. It is deliberately fictional so no real game's patch
// notes or events are ever invented (brand spec §7).
func Demo(now time.Time) Briefing {
	h := func(n int) time.Time { return now.Add(-time.Duration(n) * time.Hour) }
	items := []sources.Item{
		{ID: "d1", Title: "Patch 3.2 \"Frostline\" Release Notes", Category: sources.CatPatch, Published: h(30),
			Summary: "Ranged weapon recoil reduced across the board, the Warden's shield now blocks explosive damage, and matchmaking times in high ranks should drop noticeably. Full balance list inside."},
		{ID: "d2", Title: "Scheduled maintenance tonight, 02:00–04:00 UTC", Category: sources.CatMaintenance, Published: h(5),
			Summary: "Ranked queues will be unavailable while servers are upgraded. Matches in progress at 02:00 will be allowed to finish."},
		{ID: "d3", Title: "Winter Solstice event is live until January 4", Category: sources.CatEvent, Published: h(52),
			Summary: "Complete daily frost challenges to earn the Glacier banner, three new emotes and a limited weapon skin. Double progression on weekends."},
		{ID: "d4", Title: "Hotfix 3.2.1: crash on loading into Harbor map fixed", Category: sources.CatPatch, Published: h(20),
			Summary: "Fixes a crash some players hit when loading Harbor with high texture settings, plus a sound bug on the main menu."},
		{ID: "d5", Title: "Season 9 roadmap: new map, two heroes and ranked rework", Category: sources.CatUpdate, Published: h(96),
			Summary: "The team shared what's coming in Season 9, including a desert map, two new heroes and placement changes to ranked."},
		{ID: "d6", Title: "Community tournament finals this Saturday", Category: sources.CatNews, Published: h(120),
			Summary: "Sixteen teams qualified. The finals stream starts at 18:00 UTC with in-game drops for viewers."},
		{ID: "d7", Title: "Holiday sale: Deluxe Edition 40% off", Category: sources.CatSale, Published: h(140),
			Summary: "The Deluxe Edition upgrade is discounted until December 20."},
	}
	for i := range items {
		items[i].Source = "Steam News"
		items[i].Publisher = "Official"
		items[i].GameKey = "demo"
		items[i].URL = "https://afked.ai/sample/" + items[i].ID // fictional sample stories
	}
	g := &store.GameState{Name: "Starfall Arena", Launches: 3, LastEnd: now.Add(-6 * 24 * time.Hour), Shown: map[string]int64{}}
	return Build(Input{GameKey: "demo", GameName: "Starfall Arena", Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now.Add(-10 * time.Minute)})
}

// DemoSponsor is a fictional sponsored card used only for design previews.
func DemoSponsor(now time.Time) *sources.Item {
	return &sources.Item{ID: "sp-demo", Title: "Nebula Drift: new co-op roguelite, free demo this week",
		Summary: "Team up with three friends to scavenge derelict starships. Free demo on Steam until Sunday.",
		URL:     "https://store.steampowered.com/", Source: "Sponsored", Sponsor: "Example Studio", Published: now.Add(-2 * time.Hour)}
}

// DemoWithSponsor is Demo plus the reserved sponsored slot filled.
func DemoWithSponsor(now time.Time) Briefing {
	b := Demo(now)
	sp := Story{Item: *DemoSponsor(now), Sponsored: true}
	sp.Category = sources.CatSponsored
	b.Stories = append(b.Stories[:SponsorSlot], append([]Story{sp}, b.Stories[SponsorSlot:]...)...)
	return b
}

// DemoCaughtUp returns the compact "all caught up" briefing.
func DemoCaughtUp(now time.Time) Briefing {
	g := &store.GameState{Name: "Starfall Arena", Launches: 4, LastEnd: now.Add(-2 * time.Hour), Shown: map[string]int64{}}
	return Build(Input{GameKey: "demo", GameName: "Starfall Arena", Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now.Add(-10 * time.Minute)})
}
