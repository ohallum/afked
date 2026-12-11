package layout

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// TestCreatorsTab: founder, 2026-12-10. A Creators tab lists the game's
// top creators with link-out buttons (verified links only), each opening
// the creator's own page.
func TestCreatorsTab(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameName: "Fortnite", Creators: []briefing.Creator{
		{Name: "SypherPK", Videos: 6, Views: 4200000, Latest: now.Add(-5 * time.Hour), Index: -1,
			Links: [][2]string{{"YouTube", "https://www.youtube.com/@SypherPK"}, {"Twitch", "https://www.twitch.tv/sypherpk"}, {"Discord", "https://discord.gg/SypherPK"}}},
		{Name: "Lachlan", Videos: 2, Views: 900000, Index: -1, Pending: true, Links: [][2]string{{"YouTube", "https://www.youtube.com/@Lachlan"}}},
	}}
	found := false
	for _, tb := range gameTabs(b) {
		found = found || (tb.id == TabWatch && tb.label == "Watch")
	}
	if !found {
		t.Fatal("no Watch tab")
	}
	L := Build(b, UIState{Tab: TabCreators}, ApproxMeasurer{}, 760, 3000, now) // legacy route: Watch
	txt := allText(L)
	for _, want := range []string{"1. SypherPK", "2. Lachlan", "Twitch", "Discord", "6 videos this month"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q", want)
		}
	}
	urls := map[string]bool{}
	for _, h := range L.Hits {
		if h.Action == ActOpen && h.URL != "" {
			if urls[h.URL] {
				t.Fatalf("duplicate link hit %s", h.URL)
			}
			urls[h.URL] = true
		}
	}
	if !urls["https://www.twitch.tv/sypherpk"] || !urls["https://discord.gg/SypherPK"] {
		t.Fatalf("links: %v", urls)
	}
}

// TestGameDiscoveryOpensYourGames: founder, 2026-12-10 ("game discovery
// isn't working… games that I play and I click them and it takes me to
// that briefing"). The card lists the other games you play, each a
// keyboard-reachable button that opens its briefing.
func TestGameDiscoveryOpensYourGames(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	b.MyGames = []briefing.GameRef{
		{Key: b.GameKey, Name: b.GameName, Current: true},
		{Key: "riot-lol", Name: "League of Legends", LastPlayed: now.Add(-48 * time.Hour)},
		{Key: "epic-fortnite", Name: "Fortnite", LastPlayed: now.Add(-72 * time.Hour)},
		{Key: "steam-1", Name: "Installed Only", Installed: true},
	}
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, now)
	if !strings.Contains(allText(L), "Game Discovery") {
		t.Fatal("no Game Discovery card")
	}
	got := map[int]bool{}
	for _, h := range L.Hits {
		if h.Action == ActGame && h.Key {
			got[h.Index] = true
		}
	}
	if !got[1] || !got[2] || got[0] || got[3] {
		t.Fatalf("game buttons: %v (want 1 and 2 only)", got)
	}
}

// TestWatchIsMoreThanCreators (founder, 2026-12-10): Watch always offers
// videos to open, not only the creators list: AFKed's own videos when it
// has them, and links out to YouTube guides, new uploads and Twitch.
func TestWatchIsMoreThanCreators(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", State: briefing.StateFresh,
		Creators: []briefing.Creator{{Name: "Xaryu", Index: -1}}}
	L := Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 760, 1400, now)
	links := 0
	for _, h := range L.Hits {
		if h.Action == ActOpen && (strings.Contains(h.URL, "youtube.com/results") || strings.Contains(h.URL, "twitch.tv/search")) {
			links++
		}
	}
	txt := allText(L)
	if links != 3 || !strings.Contains(txt, "More to watch") || strings.Contains(strings.ToLower(txt), "live now") {
		t.Fatalf("links=%d\n%s", links, txt)
	}
}

// TestTrendingIsNotForThisGame (founder, 2026-12-10: "trending and for
// this game on youtube isnt working right"): Trending ranks this week's
// videos by views per hour, so a fresh climber beats an older big video;
// YouTube links are correctly encoded and name the right game.
func TestTrendingIsNotForThisGame(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	mk := func(id, title string, views int, age time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: id, Title: title, Kind: "video", Role: "creator", Source: "C" + id, Views: views, Published: now.Add(-age), URL: "https://youtu.be/" + id}}
	}
	b := briefing.Briefing{GameKey: "steam-2623190", GameName: "The Elder Scrolls IV: Oblivion Remastered", State: briefing.StateFresh, Generated: now,
		TopVideos: []briefing.Story{mk("big", "Big video from last week", 500000, 6*24*time.Hour), mk("fresh", "Fresh climber", 60000, 5*time.Hour)}}
	first := func(filter string) string {
		L := Build(b, UIState{Tab: TabWatch, TabFilter: filter}, ApproxMeasurer{}, 760, 1400, now)
		txt := allText(L)
		bi, fi := strings.Index(txt, "Big video"), strings.Index(txt, "Fresh climber")
		if bi < 0 || fi < 0 {
			t.Fatalf("%q: both videos expected", filter)
		}
		if fi < bi {
			return "fresh"
		}
		return "big"
	}
	if first("") != "big" || first("trending") != "fresh" {
		t.Fatalf("For This Game by views, Trending by momentum: got %s / %s", first(""), first("trending"))
	}
	L := Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 760, 1400, now)
	for _, h := range L.Hits {
		if strings.Contains(h.URL, "%253D") {
			t.Fatalf("double-encoded link: %s", h.URL)
		}
	}
	if txt := allText(L); strings.Contains(txt, "The Elder Scrolls videos") || strings.Contains(txt, "The Elder Scrolls guides") {
		t.Fatal("links must name Oblivion Remastered, not the franchise")
	}
}

// TestWatchIsOrganized (founder, 2026-12-10: "it's just a long list of
// videos now… sorted better, maybe top, trending, shorts"): For This Game
// is sections (Top this week, Trending now, Shorts, Guides, Latest
// uploads), each video once, with "See all" when a section has more.
// Meta shows guide videos with a link into Watch › Guides.
func TestWatchIsOrganized(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var vids []briefing.Story
	add := func(id, title string, views int, age time.Duration, short bool) {
		u := "https://www.youtube.com/watch?v=" + id
		if short {
			u = "https://www.youtube.com/shorts/" + id
		}
		vids = append(vids, briefing.Story{Item: sources.Item{ID: id, Title: title, Kind: "video", Role: "creator", Source: "C" + id, Views: views, Published: now.Add(-age), URL: u}})
	}
	for i := 0; i < 16; i++ {
		add(fmt.Sprintf("t%d", i), fmt.Sprintf("Raid night recap %d", i), 100000-i*1000, time.Duration(20+i*10)*time.Hour, false)
	}
	for i := 0; i < 4; i++ {
		add(fmt.Sprintf("s%d", i), fmt.Sprintf("Funny moment %d", i), 50000, 10*time.Hour, true)
	}
	for i := 0; i < 5; i++ {
		add(fmt.Sprintf("g%d", i), fmt.Sprintf("Complete guide to raid boss %d", i), 8000, 3*24*time.Hour, false)
	}
	b := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", State: briefing.StateFresh, Generated: now, TopVideos: vids}
	L := Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 760, 6000, now)
	var heads []string
	for _, op := range L.Content {
		if op.Kind == OpText && op.Font == FontTitle {
			heads = append(heads, op.Text)
		}
	}
	txt := strings.Join(heads, "|")
	last := -1
	for _, h := range []string{"Top this week", "Trending now", "Shorts", "Guides", "Latest uploads"} {
		i := strings.Index(txt, h)
		if i < 0 || i < last {
			t.Fatalf("section %q missing or out of order: %s", h, txt)
		}
		last = i
	}
	seen := map[int]int{}
	seeAll := 0
	for _, h := range L.Hits {
		if h.Action == ActOpen && h.Index >= 0 {
			seen[h.Index]++
		}
		if h.Action == ActTabFilter && h.Index == -1 && h.URL != "" {
			seeAll++
		}
	}
	for idx, n := range seen {
		if n > 1 {
			t.Fatalf("video %d shown %d times", idx, n)
		}
	}
	if seeAll == 0 {
		t.Fatal("See all when a section has more")
	}
	// See all opens the full list, and "Show less" (top and bottom) leads
	// back to the sections (founder, 2026-12-11).
	full := Build(b, UIState{Tab: TabWatch, TabFilter: "top"}, ApproxMeasurer{}, 760, 6000, now)
	less := 0
	for _, h := range full.Hits {
		if h.Action == ActTabFilter && h.URL == ShowLess {
			less++
		}
	}
	if less != 2 {
		t.Fatalf("the full list needs Show less at the top and bottom, got %d", less)
	}
	for _, f := range []string{"shorts", "guides", "trending"} {
		ok := false
		for _, c := range TabFilters(b, UIState{Tab: TabWatch}) {
			ok = ok || c.ID == f
		}
		if !ok {
			t.Fatalf("filter %q", f)
		}
	}
	M := Build(b, UIState{Tab: tabID("meta")}, ApproxMeasurer{}, 760, 6000, now)
	link := false
	for _, h := range M.Hits {
		link = link || (h.Action == ActTabFilter && h.Index == -2 && h.URL == "guides")
	}
	if !link || !strings.Contains(allText(M), "Guide videos") {
		t.Fatal("Meta: guide videos with a link into Watch › Guides")
	}
}

// TestCommunityPlacesInToolkit (founder, 2026-12-10): Discord servers and
// subreddits sit at the bottom of Toolkit; Community points there.
func TestCommunityPlacesInToolkit(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", State: briefing.StateFresh, Generated: now,
		Communities: []briefing.Link{{Group: "Discord", Label: "WoW Forever Discord", URL: "https://discord.gg/x"}}}
	T := Build(b, UIState{Tab: TabToolkit}, ApproxMeasurer{}, 760, 3000, now)
	if !strings.Contains(allText(T), "WoW Forever Discord") {
		t.Fatal("Toolkit lists the community")
	}
	C := Build(b, UIState{Tab: tabID("reddit")}, ApproxMeasurer{}, 760, 3000, now)
	ptr := false
	for _, h := range C.Hits {
		ptr = ptr || (h.Action == ActTab && h.Index == TabToolkit && h.Y > 100)
	}
	if strings.Contains(allText(C), "WoW Forever Discord") || !ptr {
		t.Fatal("Community points to Toolkit instead of repeating the links")
	}
}
