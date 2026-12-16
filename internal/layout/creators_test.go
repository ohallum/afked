package layout

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
	"afked/internal/store"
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
	// Watch is the fixed button at the end of the tab bar on every game
	// (founder, 2026-12-16), not a tab.
	b.GameKey = "epic-fortnite"
	if !hasHit(Build(b, UIState{}, ApproxMeasurer{}, 760, 1200, now), ActWatch) {
		t.Fatal("no Watch button")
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
	// Content audit 2026-12-14 §6: no Game Discovery inside What's New (it
	// isn't news and broke the scroll); the card itself still opens games.
	wn := 0
	for _, td := range gameTabs(b) {
		if td.label == "What's New" {
			wn = td.id
		}
	}
	if L := Build(b, UIState{Tab: wn}, ApproxMeasurer{}, 760, 1e5, now); strings.Contains(allText(L), "Game Discovery") {
		t.Fatal("Game Discovery is back inside What's New")
	}
	_, _, cardHits := yourGamesCard(ApproxMeasurer{}, b, 700, UIState{})
	got := map[int]bool{}
	for _, h := range cardHits {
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
		TopVideos: []briefing.Story{mk("big", "Big video from last week: season guide", 500000, 6*24*time.Hour), mk("fresh", "Fresh climber: new patch changes", 60000, 5*time.Hour)}}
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
	// All videos now opens with Newest (founder, 2026-12-11), so "by
	// views" is checked on Top this week.
	if first("top") != "big" || first("trending") != "fresh" || first("latest") != "fresh" {
		t.Fatalf("Top by views, Trending by momentum, Newest by age: got %s / %s / %s", first("top"), first("trending"), first("latest"))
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
		add(fmt.Sprintf("t%d", i), fmt.Sprintf("Raid night recap %d: boss tips", i), 100000-i*1000, time.Duration(20+i*10)*time.Hour, false)
	}
	for i := 0; i < 4; i++ {
		add(fmt.Sprintf("s%d", i), fmt.Sprintf("Funny moment %d with the new class", i), 50000, 10*time.Hour, true)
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
	for _, h := range []string{"Newest", "Top this week", "Trending now", "Shorts", "Guides"} {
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
		ptr = ptr || (h.Action == ActTab && h.Index == TabToolkit && h.InContent)
	}
	if strings.Contains(allText(C), "WoW Forever Discord") || !ptr {
		t.Fatal("Community points to Toolkit instead of repeating the links")
	}
}

// Founder (2026-12-11): "when I star a video, it stars all of them"
// (starring favorited the creator, lighting all their videos). The star
// saves that one video; Follow favorites the creator. Saved videos have
// their own Watch filter.
func TestVideoStarSavesOneVideo(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	mk := func(id string, age time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: id, Title: "Video " + id + " best build guide", Kind: "video", Role: "creator", Source: "WhosImmortal",
			ChannelURL: "https://www.youtube.com/channel/UCx", Views: 1000, Published: now.Add(-age), URL: "https://www.youtube.com/watch?v=" + id}}
	}
	b := briefing.Briefing{GameKey: "cod", GameName: "Call of Duty", State: briefing.StateFresh, Generated: now,
		TopVideos: []briefing.Story{mk("a", 2*time.Hour), mk("b", 20*time.Hour), mk("c", 40*time.Hour)}}
	st := UIState{Tab: TabWatch, TabFilter: "latest", SavedVideos: []store.SavedVideo{{URL: "https://www.youtube.com/watch?v=a", Title: "Video a"}}}
	L := Build(b, st, ApproxMeasurer{}, 760, 1400, now)
	saved, saves, follows := 0, 0, 0
	for _, h := range L.Hits {
		switch h.Action {
		case ActSaveVideo:
			saves++
			if strings.HasPrefix(h.Tip, "Remove") {
				saved++
				if !strings.HasSuffix(h.URL, "v=a") {
					t.Fatalf("the saved one is video a, got %s", h.URL)
				}
			}
		case ActCreatorStar:
			follows++
		}
	}
	if saves != 3 || saved != 1 || follows != 0 {
		t.Fatalf("each video: its own save star (3, 1 saved), no Follow button (founder); got saves=%d saved=%d follows=%d", saves, saved, follows)
	}
	var ids []string
	for _, f := range watchFilters(b, st) {
		ids = append(ids, f.ID)
	}
	if j := strings.Join(ids, ","); !strings.Contains(j, "latest") || !strings.Contains(j, "saved") || ids[len(ids)-1] != "fav" {
		t.Fatalf("filters: %s", j)
	}
	st.TabFilter = "saved"
	L = Build(b, st, ApproxMeasurer{}, 760, 1400, now)
	opened := false
	for _, h := range L.Hits {
		opened = opened || (h.Action == ActOpen && strings.HasSuffix(h.URL, "v=a"))
	}
	if !opened || !strings.Contains(allText(L), "Saved videos") {
		t.Fatal("Saved lists the saved video, opening it on YouTube")
	}
}

// Founder (2026-12-11): COD had many new videos on YouTube, but AFKed
// showed older, bigger ones. All videos opens with Newest, and what's new
// since you last played ranks first in every list.
func TestNewestVideosFirst(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	mk := func(id string, views int, age time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: id, Title: "Clip " + id + " patch guide", Kind: "video", Role: "creator", Source: "C" + id, Views: views, Published: now.Add(-age), URL: "https://youtu.be/" + id}}
	}
	b := briefing.Briefing{GameKey: "cod", GameName: "Call of Duty", State: briefing.StateFresh, Generated: now,
		AwayFrom:  now.Add(-6 * time.Hour),
		TopVideos: []briefing.Story{mk("old", 900000, 3*24*time.Hour), mk("new", 3800, 2*time.Hour)}}
	L := Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 760, 1400, now)
	txt := allText(L)
	if n := strings.Index(txt, "Newest"); n < 0 || (strings.Contains(txt, "Top this week") && n > strings.Index(txt, "Top this week")) || strings.Index(txt, "Clip new") > strings.Index(txt, "Clip old") {
		t.Fatal("Newest section first, with the 2-hour-old video on top")
	}
	L = Build(b, UIState{Tab: TabWatch, TabFilter: "top"}, ApproxMeasurer{}, 760, 1400, now)
	if txt := allText(L); NewVideo(b, b.TopVideos[1]) && strings.Index(txt, "Clip new") > strings.Index(txt, "Clip old") {
		t.Fatal("new since you last played ranks first even in Top")
	}
	if WheelStep < 90 {
		t.Fatal("wheel scroll sped up (founder)")
	}
}
