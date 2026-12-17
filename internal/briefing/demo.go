package briefing

import (
	"fmt"
	"time"

	"afked/internal/intel"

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
	items[0].Highlights = []string{"Ranged weapon recoil reduced by 15% across all rifles", "Warden's shield now blocks explosive damage", "High-rank matchmaking range widened from ±2 to ±3 tiers"}
	items[3].Highlights = []string{"Fixed a crash when loading Harbor with Ultra textures", "Fixed main-menu audio cutting out after a match"}
	extra := []sources.Item{
		{ID: "d8", Title: "Season 9 tier list: the Warden is the new top pick", Category: sources.CatMeta, Published: h(10), Source: "Dot Esports", Kind: "press",
			Highlights: []string{"Warden jumps to S-tier after the shield change"}},
		{ID: "d9", Title: "Best long-range Vanta AR loadout after Patch 3.2", Category: sources.CatMeta, Published: h(26), Source: "Dot Esports", Kind: "press", URL: "https://example.invalid/demo-vanta",
			Summary: "The Vanta AR's lower recoil makes it the steadiest long-range rifle this patch.",
			Loadout: []sources.Slot{{Name: "Muzzle", Value: "Hush-9 Compensator"}, {Name: "Barrel", Value: "22\" Longline Barrel"}, {Name: "Optic", Value: "Kestrel 3x"}, {Name: "Underbarrel", Value: "Anchor Grip"}, {Name: "Magazine", Value: "40-Round Drum"}}},
		{ID: "d9b", Title: "Close-range Riot SMG build for ranked", Category: sources.CatMeta, Published: h(30), Source: "Dot Esports", Kind: "press", URL: "https://example.invalid/demo-riot",
			Summary: "Fastest time-to-kill inside 10 metres after the Dash cooldown change.",
			Loadout: []sources.Slot{{Name: "Barrel", Value: "Short Stub"}, {Name: "Laser", Value: "Hipfire Laser"}, {Name: "Stock", Value: "No Stock"}, {Name: "Magazine", Value: "45-Round Mag"}}},
		{ID: "d10", Title: "Recoil changes: did they go too far?", Category: sources.CatNews, Published: h(8), Source: "r/StarfallArena", Kind: "community", Role: "community", Flair: "Discussion", Engagement: 2400, Comments: 812,
			TLDR: []string{"Recoil is fine on rifles, but SMGs now outclass them under 15m because their recoil got the same 15% cut.", "Use the compensator on the Vexa: it nearly removes the new horizontal kick."}, TLDRVotes: 640},
		{ID: "d11", Title: "Players want a solo queue for ranked", Category: sources.CatNews, Published: h(30), Source: "r/StarfallArena", Kind: "community", Role: "community", Flair: "Discussion", Engagement: 1800, Comments: 433},
		{ID: "d12", Title: "Hidden room found under the Harbor docks", Category: sources.CatGuide, Published: h(18), Source: "r/StarfallArena", Kind: "community"},
		{ID: "d13", Title: "Frost challenge guide: all 12 locations", Category: sources.CatGuide, Published: h(40), Source: "PC Gamer", Kind: "press"},
		{ID: "d14", Title: "Patch 3.2 dev update: what changed and why", Category: sources.CatVideo, Published: h(28), Source: "YouTube", Kind: "video", Role: "official"},
		{ID: "d14b", Title: "Developer update: ranked matchmaking changes next week", Category: sources.CatNews, Published: h(27), Source: "Starfall Arena", Kind: "official", Role: "official", Official: true,
			Summary: "Matchmaking will weigh recent placement more heavily, starting with next week's hotfix."},
		{ID: "d15", Title: "Warden shield nerf? Devs say explosive block is working as intended", Published: h(12), Source: "r/StarfallArena", Kind: "community", Role: "community", DevPost: true, Engagement: 3100,
			Highlights: []string{"Shield will stay as is; explosive splash damage reduced by 10% next hotfix"}},
		{ID: "d16", Title: "When the Warden blocks your whole team's rockets", Published: h(9), Source: "r/StarfallArena", Kind: "community", Role: "community", Media: true, Engagement: 9800},
		{ID: "d17", Title: "Clip: 1v4 clutch on Harbor with the new recoil", Published: h(22), Source: "r/StarfallArena", Kind: "community", Role: "community", Media: true, Engagement: 6400},
		{ID: "d18", Title: "Recoil changes reduced rifle recoil by 15%, players report", Category: sources.CatMeta, Published: h(25), Source: "Dot Esports", Kind: "press", Role: "site"},
	}
	for i := range extra {
		extra[i].URL = "https://afked.ai/sample/" + extra[i].ID
		extra[i].GameKey = "demo"
	}
	for i := range items {
		items[i].Source = "Steam News"
		items[i].Kind = "official"
		items[i].Official = true
		items[i].Publisher = "Official"
		items[i].GameKey = "demo"
		items[i].URL = "https://afked.ai/sample/" + items[i].ID // fictional sample stories
	}
	items = append(items, extra...)
	// The sample patch's change list, and creator videos with view counts.
	for i := range items {
		if items[i].ID == "d1" {
			items[i].Highlights = []string{
				"Ranged weapon recoil reduced by 15%",
				"Warden shield health increased from 400 to 500",
				"Sniper rifle headshot damage reduced from 180 to 150",
				"Grenade cooldown increased from 12s to 15s",
				"Dash cooldown reduced from 8s to 6s",
				"Fixed an issue where ranked matches could end in a draw",
				"Fixed audio cutting out on Harbor",
				"Matchmaking in Diamond+ now searches wider after 90 seconds",
			}
		}
	}
	for i, v := range []struct {
		title, ch  string
		views, hrs int
	}{
		{"The NEW #1 loadout after Patch 3.2 (absurd TTK)", "LoadoutLab", 842000, 20},
		{"Warden is BROKEN now — full guide", "ArenaCoach", 515000, 30},
		{"I tested every rifle after the recoil change", "StatSheet", 388000, 44},
		{"Top 10 plays of the week #48", "StarfallDaily", 120000, 60},
		{"Ranked tips nobody tells you", "ArenaCoach", 64000, 90},
	} {
		id := fmt.Sprintf("v%d", i+1)
		items = append(items, sources.Item{ID: id, GameKey: "demo", Title: v.title, Source: v.ch, Channel: v.ch, Kind: "video", Role: "creator",
			Category: sources.CatVideo, Views: v.views, Published: h(v.hrs), URL: "https://afked.ai/sample/" + id,
		})
	}
	g := &store.GameState{Name: "Starfall Arena", Launches: 3, LastEnd: now.Add(-6 * 24 * time.Hour), Shown: map[string]int64{}}
	b := Build(Input{GameKey: "demo", GameName: "Starfall Arena", Subreddits: []string{"StarfallArena"}, Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now.Add(-10 * time.Minute),
		// Fictional suggestions for the sample (real briefings use the catalog).
		Discover: []intel.Suggestion{
			{Name: "Nebula Drift", Blurb: "Co-op roguelite shooter", Reason: "Like Starfall Arena: shooter, co-op"},
			{Name: "Ironclad Tactics", Blurb: "Tactical 5v5 hero shooter", Reason: "Like Starfall Arena: hero, competitive"},
			{Name: "Skyline Rush", Blurb: "Free-to-play arena shooter", Reason: "Like Starfall Arena: shooter, free-to-play"},
		}})
	b.Profile = Profile{Name: "AFK Hero", Games: 12} // sample player
	return b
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
	return Build(Input{GameKey: "demo", GameName: "Starfall Arena", Subreddits: []string{"StarfallArena"}, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now.Add(-10 * time.Minute)})
}
