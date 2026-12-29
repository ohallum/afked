package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/nav"
	"afked/internal/resources"
	"afked/internal/sources"
)

// TestComingUpFromOlderAnnouncement (B93, RT-ComingUp-D3): Diablo III's
// Season 41 was announced Nov 28 for Dec 18. With nothing new in a 7-day
// absence, Discover still shows "Coming up · Season 41: Eternal Conflict ·
// Fri Dec 18 · in 2 days".
func TestComingUpFromOlderAnnouncement(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 16, 6, 0, 0, 0, loc)
	ann := briefing.Story{Item: sources.Item{ID: "s41", Title: "Season 41: Eternal Conflict", Summary: "Season 41: Eternal Conflict begins on December 18 at 5 p.m. PST.",
		URL: "https://news.blizzard.com/en-us/article/24315748/season-41-eternal-conflict", Source: "Blizzard (Diablo III)", Official: true, Kind: "official",
		Published: time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC)}}
	b := briefing.Briefing{GameKey: "bnet-diablo3", GameName: "Diablo III", State: briefing.StateFresh, Generated: now, CachedAt: now,
		Subtitle: briefing.SubtitleCaughtUp, Announced: []briefing.Story{ann}}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 2000, now))
	if !strings.Contains(tx, "Coming up") || !strings.Contains(tx, "Season 41: Eternal Conflict · Fri Dec 18 · in 2 days") {
		t.Fatalf("no Coming up:\n%s", tx)
	}
}

// TestAFKBlockHasNoVideos (QA v0.93.5 B113, overriding v0.93.4's
// RT-AFK-nonempty): a week of only videos (Diablo IV: creator guides and a
// trailer) puts no video in "While you were AFK"; the screen says in one
// line that nothing changed.
func TestAFKBlockHasNoVideos(t *testing.T) {
	now := catchNow
	v := func(title, src string, h time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: title, Title: title, URL: "https://www.youtube.com/watch?v=" + strings.ReplaceAll(title, " ", ""), Source: src, Kind: "video", Published: now.Add(-h * time.Hour)}}
	}
	b := briefing.Briefing{GameKey: "bnet-diablo4", GameName: "Diablo IV", State: briefing.StateFresh, Generated: now, CachedAt: now,
		Stories: []briefing.Story{
			v("Diablo IV Season 16 | Official Trailer", "Diablo", 10),
			v("Top 10 Best Builds for Diablo 4 Season 16 (All Classes)", "Rhykker", 20),
		}}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now))
	if strings.Contains(tx, "While you were AFK") {
		t.Errorf("videos filled the block:\n%s", tx)
	}
	// One way of saying nothing changed (v0.94.1: the update card on top,
	// never a second "No balance changes" line under it).
	card, line := strings.Contains(tx, "No Diablo IV patch notes in AFKed's sources yet"), strings.Contains(tx, "No balance changes")
	if card == line {
		t.Errorf("want exactly one of the card and the line:\n%s", tx)
	}
}

// TestAFKRowsSinceLastSession (QA v0.93.5 B114): no row older than the
// player's last session.
func TestAFKRowsSinceLastSession(t *testing.T) {
	now := catchNow
	mk := func(title string, h time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: title, Title: title, URL: "https://example.com/" + strings.ReplaceAll(title, " ", ""), Source: "Rockstar Newswire", Official: true, Kind: "official", Published: now.Add(-h * time.Hour)}}
	}
	b := briefing.Briefing{GameKey: "steam-271590", GameName: "Grand Theft Auto V", State: briefing.StateFresh, Generated: now, CachedAt: now, AwayFrom: now.Add(-9 * 24 * time.Hour),
		Stories: []briefing.Story{mk("GTA Online Halloween Week: Spooky Bonuses", 50*24), mk("Enjoy the Holidays in GTA Online with a Free Maibatsu MonstroCiti", 3*24)}}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now))
	// The newest post leads (v0.93.9: GTA Online's weekly update is the
	// game's latest update, said once on top); the one from before the
	// time away is nowhere.
	if strings.Contains(tx, "Halloween") || !strings.Contains(tx, "Latest update") || !strings.Contains(tx, "Enjoy the Holidays") {
		blk := tx
		t.Errorf("top: %s", blk)
	}
}

// TestAFKRowsAreAboutTheGame (RC1, RT-AFK-type): press filler, opinion,
// search bait, developer-API notices and other platforms' news never fill
// "While you were AFK".
func TestAFKRowsAreAboutTheGame(t *testing.T) {
	for _, c := range []struct {
		title, src, game string
		official, want   bool
	}{
		{"Fortnite Shatters Records With Out of Time Event", "Game Rant", "Fortnite", false, false},
		{"Fortnite Winterfest 2026 release countdown: Exact release date and time", "Destructoid", "Fortnite", false, false},
		{"Path of Exile 2 Players Are Realizing They'll Have to Play a Long Campaign", "IGN", "Path of Exile 2", false, false},
		{"Sunsetting ProductId in GetProductInfoAsync", "Roblox (DevForum announcements)", "Roblox", true, false},
		{"Nintendo announces banning on \"copycat\" games on the eShop", "Dexerto", "Roblox", false, false},
		{"Introducing Cloud Play: Smoother, More Stable Gameplay on Lower-End Devices", "Roblox", "Roblox", true, true},
		{"Path of Exile 2 1.0 Full Release is Here!", "Path of Exile", "Path of Exile 2", true, true},
	} {
		s := briefing.Story{Item: sources.Item{Title: c.title, Source: c.src, Official: c.official}}
		if got := briefing.TopRowOK(s, c.game); got != c.want {
			t.Errorf("%q (%s): %v, want %v", c.title, c.src, got, c.want)
		}
	}
}

// TestMetaFilledByBalanceChanges (QA B37, founder 2026-12-16: tabs that
// can be filled are filled): Marvel Rivals' Hero Meta, with no tier lists
// or picks, shows the developer's latest balance changes.
func TestMetaFilledByBalanceChanges(t *testing.T) {
	now := catchNow
	s := briefing.Story{Item: sources.Item{ID: "bal", Title: "Marvel Rivals Version 20261211 Balance Post", URL: "https://example.com/bal", Source: "Steam News", Official: true, Published: now.Add(-48 * time.Hour)},
		Facts: []intel.Fact{{Text: "Peni Parker: Shield Value 350 → 300", Kind: "nerf"}}}
	b := briefing.Briefing{GameKey: "steam-2767030", GameName: "Marvel Rivals", State: briefing.StateFresh, Generated: now, CachedAt: now, Stories: []briefing.Story{s}}
	tx := allText(Build(b, UIState{Tab: MetaTabID()}, ApproxMeasurer{}, 560, 3000, now))
	if !strings.Contains(tx, "Latest balance changes") || strings.Contains(tx, "No meta content") {
		t.Fatalf("Hero Meta isn't filled:\n%s", tx)
	}
}

// TestUpdateFirst (founder, 2026-12-16: "the update changes … should
// always be the top thing"): the first block under the header is "Latest
// patch · <date>" with a named change, above Coming up, even when the
// patch is older than the last session.
func TestUpdateFirst(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 16, 9, 0, 0, 0, loc)
	patch := briefing.Story{Item: sources.Item{ID: "p", Title: "Hotfixes for December 15", URL: "https://example.com/p", Source: "Wowhead", Published: now.Add(-20 * time.Hour)},
		Facts: []intel.Fact{{Kind: "buff", Text: "Paladin Holy Shock damage increased by 100%"}, {Kind: "nerf", Text: "Shaman Stormstrike damage reduced from 150% to 100%"}}}
	ann := briefing.Story{Item: sources.Item{ID: "a", Title: "Feast of Winter Veil begins December 18", Source: "Blizzard", Official: true, Kind: "official", Published: now.Add(-48 * time.Hour)}}
	b := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", State: briefing.StateFresh, Generated: now, CachedAt: now,
		AwayFrom: now.Add(-2 * time.Hour), Stories: []briefing.Story{patch}, Announced: []briefing.Story{ann}}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now))
	lp, cu := strings.Index(tx, "Latest patch · Tue Dec 15"), strings.Index(tx, "Coming up")
	if lp < 0 || cu < 0 || lp > cu {
		t.Fatalf("update not first (latest@%d, coming up@%d):\n%s", lp, cu, tx)
	}
	if !strings.Contains(tx[lp:], "Stormstrike") {
		t.Errorf("no named change in the first block:\n%s", tx)
	}
}

// TestAddonsOpenWithCurseForge (founder, 2026-12-16: "add-ons should go to
// CurseForge, and everything under a menu has to match that menu").
func TestAddonsOpenWithCurseForge(t *testing.T) {
	now := catchNow
	gold := briefing.Story{Item: sources.Item{ID: "g", Title: "Best gold farming spots in WoW Forever", Summary: "Use these addons to track your gold.", URL: "https://example.com/g", Source: "Game Rant", Published: now.Add(-24 * time.Hour)}}
	b := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", State: briefing.StateFresh, Generated: now, CachedAt: now, Stories: []briefing.Story{gold},
		Resources: []resources.Resource{{ID: "cf", Name: "CurseForge", URL: "https://www.curseforge.com/wow", Desc: "Addons for every version."}}}
	route := -1
	g, _ := nav.For("bnet-wow@forever")
	for i, d := range g.Dests {
		if d.Key == "mods" {
			route = destRoute(g, i)
		}
	}
	tx := allText(Build(b, UIState{Tab: route}, ApproxMeasurer{}, 560, 3000, now))
	if !strings.Contains(tx, "CurseForge →") {
		t.Fatalf("Add-ons doesn't open with CurseForge:\n%s", tx)
	}
	if strings.Contains(tx, "gold farming") {
		t.Errorf("a gold article under Add-ons:\n%s", tx)
	}
}

// TestNoEmptyTabs (QA v0.93.8, founder 2026-12-16: fill or hide): after a
// check, a topic nothing fills is off the menu; one a creator video fills
// stays and shows it.
func TestNoEmptyTabs(t *testing.T) {
	now := catchNow
	b := briefing.Briefing{GameKey: "riot-lol", GameName: "League of Legends", State: briefing.StateFresh, Generated: now, CachedAt: now,
		Stories:   []briefing.Story{{Item: sources.Item{ID: "p", Title: "League of Legends Patch 26.24 Notes", URL: "https://example.com/p", Source: "League of Legends", Official: true, Published: now.Add(-24 * time.Hour)}}},
		TopVideos: []briefing.Story{{Item: sources.Item{ID: "v", Kind: "video", Title: "Best Counters for every lane in 26.24", URL: "https://www.youtube.com/watch?v=x", Source: "Creator", Published: now.Add(-24 * time.Hour)}}}}
	var labels []string
	route := -1
	for _, tb := range Tabs(b) {
		labels = append(labels, tb.Label)
		if tb.Label == "Counters" {
			route = tb.ID
		}
	}
	got := strings.Join(labels, "|")
	if strings.Contains(got, "Ranked") || strings.Contains(got, "Builds & Runes") {
		t.Errorf("empty tabs shown: %s", got)
	}
	if route < 0 {
		t.Fatalf("Counters hidden though a video fills it: %s", got)
	}
	tx := allText(Build(b, UIState{Tab: route}, ApproxMeasurer{}, 560, 3000, now))
	if !strings.Contains(tx, "Best Counters for every lane") || strings.Contains(tx, "Nothing new on") {
		t.Errorf("Counters page:\n%s", tx)
	}
}

// TestNoPatchFeedSaid (QA v0.93.8 acceptance 1): a game with no update
// source says so on top of Discover, and a caught-up game still leads with
// its latest update (Diablo III had none).
func TestNoPatchFeedSaid(t *testing.T) {
	now := catchNow
	press := briefing.Story{Item: sources.Item{ID: "n", Title: "Fortnite players are ditching Reload", URL: "https://example.com/n", Source: "Dexerto", Published: now.Add(-24 * time.Hour)}}
	b := briefing.Briefing{GameKey: "epic-fortnite", GameName: "Fortnite", State: briefing.StateFresh, Generated: now, CachedAt: now, AwayFrom: now.Add(-48 * time.Hour), Stories: []briefing.Story{press}}
	if tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now)); !strings.Contains(tx, "No Fortnite patch notes in AFKed's sources yet") {
		t.Errorf("no honest no-patch-notes line:\n%s", tx)
	}
	season := briefing.Story{Item: sources.Item{ID: "s", Title: "Season 41: Eternal Conflict Patch Notes", URL: "https://example.com/s", Source: "Blizzard (Diablo III)", Official: true, Kind: "official", Published: now.Add(-20 * 24 * time.Hour)}}
	c := briefing.Briefing{GameKey: "bnet-diablo3", GameName: "Diablo III", State: briefing.StateFresh, Generated: now, CachedAt: now, CaughtUp: true, Subtitle: briefing.SubtitleCaughtUp, Announced: []briefing.Story{season}}
	if tx := allText(Build(c, UIState{}, ApproxMeasurer{}, 560, 3000, now)); !strings.Contains(tx, "Latest patch") || !strings.Contains(tx, "Season 41") {
		t.Errorf("caught up without its latest update:\n%s", tx)
	}
}
