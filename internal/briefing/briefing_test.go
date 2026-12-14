package briefing

import (
	"afked/internal/intel"
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

var now = time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

func item(id string, cat sources.Category, ageH int) sources.Item {
	return sources.Item{ID: id, Title: "Story " + id, Category: cat, Source: "Steam News", Published: now.Add(-time.Duration(ageH) * time.Hour)}
}

func TestFirstLaunchRanksByPriority(t *testing.T) {
	items := []sources.Item{
		item("news", sources.CatNews, 2),
		item("sale", sources.CatSale, 1),
		item("patch", sources.CatPatch, 48),
		item("maint", sources.CatMaintenance, 5),
		item("event", sources.CatEvent, 24),
		item("old", sources.CatPatch, 24*60), // outside 30-day first-run window
	}
	b := Build(Input{GameKey: "g", GameName: "Game", Items: items, Settings: store.DefaultSettings(), Now: now})
	if b.CaughtUp || b.Headline != Headline || b.Subtitle != SubtitleFirst {
		t.Fatalf("header = %q / %q", b.Headline, b.Subtitle)
	}
	var order []string
	for _, s := range b.Stories {
		order = append(order, s.ID)
	}
	// Directive §25: live issues first; an event (something to join/claim)
	// can outrank a patch post; plain news comes last.
	want := []string{"maint", "event", "patch", "sale", "news"}
	if len(order) != len(want) {
		t.Fatalf("order = %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
	if !b.Stories[2].Highlight || b.Stories[1].Highlight {
		t.Fatal("the patch is a must-know highlight")
	}
}

func TestRepeatLaunchShowsOnlyNewThenCaughtUp(t *testing.T) {
	st := store.DefaultSettings()
	g := &store.GameState{Name: "Game", Launches: 1, LastEnd: now.Add(-3 * time.Hour), Shown: map[string]int64{}}
	items := []sources.Item{item("a", sources.CatPatch, 10), item("b", sources.CatNews, 20)}

	b1 := Build(Input{GameKey: "g", Items: items, Game: g, Settings: st, Now: now})
	if len(b1.Stories) != 2 || b1.Headline != "While You Were AFK — Since your last session" || b1.Subtitle != SubtitleNews {
		t.Fatalf("first = %+v", b1)
	}
	MarkShown(g, b1, now)

	b2 := Build(Input{GameKey: "g", Items: items, Game: g, Settings: st, Now: now.Add(time.Hour), CachedAt: now})
	// Nothing new: no repeat of the feed, only where the game stands now
	// (latest patch; the old news item is not repeated).
	if b2.CaughtUp || !b2.Recap || b2.Subtitle != SubtitleRecap || len(b2.Stories) < 1 || b2.Stories[0].ID != "a" || !allEarlierAfter(b2.Stories, 1) {
		t.Fatalf("same-day relaunch: current-state recap only, got %+v", b2)
	}

	items = append(items, item("c", sources.CatEvent, 0))
	b3 := Build(Input{GameKey: "g", Items: items, Game: g, Settings: st, Now: now.Add(2 * time.Hour)})
	// Only "c" is new; earlier stories may fill the briefing but are
	// labelled Earlier and never counted as new.
	if len(b3.Stories) < 1 || b3.Stories[0].ID != "c" || b3.NewsCount() != 1 || !allEarlierAfter(b3.Stories, 1) {
		t.Fatalf("only the new story is new: %+v", b3.Stories)
	}
}

func TestReturningAfterLongBreak(t *testing.T) {
	g := &store.GameState{Launches: 4, LastEnd: now.AddDate(0, -5, 0), Shown: map[string]int64{}}
	items := []sources.Item{item("4mo", sources.CatPatch, 24*120), item("8mo", sources.CatPatch, 24*240)}
	b := Build(Input{Items: items, Game: g, Settings: store.DefaultSettings(), Now: now})
	if b.NewsCount() != 1 || b.Stories[0].ID != "4mo" || (len(b.Stories) > 1 && !b.Stories[1].Older) {
		t.Fatalf("returning player sees what changed since last play (older history dated): %+v", b.Stories)
	}
}

func TestFiltersAndDedupe(t *testing.T) {
	st := store.DefaultSettings()
	st.Categories[sources.CatSale] = false
	a := item("a", sources.CatNews, 1)
	dup := item("dup", sources.CatNews, 2) // same day, same headline
	dup.Title = "  STORY   a "
	b := Build(Input{Items: []sources.Item{a, dup, item("s", sources.CatSale, 1)}, Settings: st, Now: now})
	if len(b.Stories) != 1 || b.Stories[0].ID != "a" {
		t.Fatalf("stories = %+v", b.Stories)
	}
}

func TestAffinityBoostsClickedCategory(t *testing.T) {
	ev := item("ev", sources.CatEvent, 1)
	up := item("up", sources.CatUpdate, 1)
	plain := Score(up, nil, now) - Score(ev, nil, now)
	boosted := Score(up, map[sources.Category]int{sources.CatUpdate: 10}, now) - Score(ev, nil, now)
	if plain >= 0 || boosted <= plain {
		t.Fatalf("affinity should raise score: plain=%v boosted=%v", plain, boosted)
	}
	if Score(item("m", sources.CatMaintenance, 24*5), nil, now) >= Score(item("p", sources.CatPatch, 24*5), nil, now) {
		t.Fatal("stale maintenance should drop below patches")
	}
}

func TestAwayFor(t *testing.T) {
	cases := map[time.Duration]string{
		3 * time.Hour: "Since your last session", 30 * time.Hour: "Since yesterday",
		3 * 24 * time.Hour: "3 days", 15 * 24 * time.Hour: "2 weeks", 7 * 24 * time.Hour: "7 days",
		95 * 24 * time.Hour: "3 months", 400 * 24 * time.Hour: "1 year", 800 * 24 * time.Hour: "2 years",
		40 * 24 * time.Hour: "5 weeks", 61 * 24 * time.Hour: "2 months",
	}
	for d, want := range cases {
		if got := AwayFor(now.Add(-d), now); got != want {
			t.Errorf("AwayFor(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestAgo(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Second: "just now", 5 * time.Minute: "5m ago", 3 * time.Hour: "3h ago",
		30 * time.Hour: "yesterday", 4 * 24 * time.Hour: "4 days ago", 40 * 24 * time.Hour: "Oct 27",
	}
	for d, want := range cases {
		if got := Ago(now.Add(-d), now); got != want {
			t.Errorf("Ago(%v) = %q, want %q", d, got, want)
		}
	}
	if got := Ago(now.AddDate(-1, 0, 0), now); got != "Dec 6, 2025" {
		t.Errorf("last year = %q", got)
	}
}

func TestSponsoredSlot(t *testing.T) {
	st := store.DefaultSettings()
	sp := &sources.Item{ID: "ad1", Title: "Try Nebula Drift", Sponsor: "Example Studio", Published: now}
	items := []sources.Item{item("a", sources.CatPatch, 1), item("b", sources.CatNews, 2), item("c", sources.CatEvent, 3)}
	g := &store.GameState{Launches: 1, LastEnd: now.Add(-48 * time.Hour), Shown: map[string]int64{}}
	b := Build(Input{Items: items, Game: g, Settings: st, Now: now, Sponsored: sp})
	if len(b.Stories) != 4 || !b.Stories[SponsorSlot].Sponsored || b.Stories[SponsorSlot].Category != sources.CatSponsored {
		t.Fatalf("sponsored card should sit at slot %d: %+v", SponsorSlot, b.Stories)
	}
	if b.Stories[0].Sponsored || b.NewsCount() != 3 || b.SponsoredItem() == nil {
		t.Fatal("never first; not counted as news")
	}
	MarkShown(g, b, now)
	if _, ok := g.Shown["ad1"]; ok {
		t.Fatal("sponsored items are not recorded as seen stories")
	}
	// Caught up: no ad.
	c := Build(Input{Game: g, Settings: st, Now: now, Sponsored: sp, CachedAt: now})
	if !c.CaughtUp || len(c.Stories) != 0 {
		t.Fatalf("no sponsored card in the caught-up state: %+v", c.Stories)
	}
	// Short briefing: card goes after the only story.
	one := Build(Input{Items: []sources.Item{item("z", sources.CatNews, 1)}, Settings: st, Now: now, Sponsored: sp})
	if len(one.Stories) != 2 || !one.Stories[1].Sponsored {
		t.Fatalf("short briefing = %+v", one.Stories)
	}
	// Player opted out.
	st.ShowSponsored = false
	if off := Build(Input{Items: items, Settings: st, Now: now, Sponsored: sp}); off.SponsoredItem() != nil {
		t.Fatal("respect showSponsored=false")
	}
}

func TestHonestFreshnessStates(t *testing.T) {
	st := store.DefaultSettings()
	g := &store.GameState{Launches: 2, LastEnd: now.Add(-72 * time.Hour), Shown: map[string]int64{}}
	items := []sources.Item{item("a", sources.CatPatch, 5)}
	cached := now.Add(-3 * time.Hour)

	cases := []struct {
		name   string
		in     Input
		state  State
		sub    string
		status string
	}{
		{"first launch, nothing cached, fetching", Input{Game: g, Fetching: true}, StateLoading, SubtitleLoading, "Checking for updates…"},
		{"nothing cached, fetch failed", Input{Game: g, Offline: true}, StateUnavailable, SubtitleFailed, ""},
		// v0.71 P0.3: not checked yet is checking, never an error (the cold-start flash).
		{"never fetched is never 'caught up'", Input{Game: g}, StateLoading, SubtitleLoading, "Checking for updates…"},
		{"stale cache while refreshing", Input{Game: g, Items: items, CachedAt: cached, Fetching: true}, StateRefreshing, SubtitleNews, "Saved 3h ago · checking for more"},
		{"stale cache, refresh failed", Input{Game: g, Items: items, CachedAt: cached, Offline: true}, StateCached, SubtitleNews, "Saved 3h ago · Couldn't check for updates right now"},
		{"fresh", Input{Game: g, Items: items, CachedAt: now}, StateFresh, SubtitleNews, "1 new update"},
		// Audit 2026-12-14 P1-5: sources with nothing at all say so.
		{"fresh, nothing new", Input{Game: g, CachedAt: now}, StateCaughtUp, fmt.Sprintf(SubtitleQuietFor, "this game's"), ""},
		{"no source", Input{Game: g, NoSources: true}, StateNoSource, fmt.Sprintf(SubtitleNoSourceFor, "this game"), ""},
	}
	for _, c := range cases {
		c.in.Settings, c.in.Now = st, now
		b := Build(c.in)
		if b.State != c.state || b.Subtitle != c.sub || b.Status != c.status {
			t.Errorf("%s: state=%d sub=%q status=%q", c.name, b.State, b.Subtitle, b.Status)
		}
		if b.CaughtUp != (c.state == StateCaughtUp) {
			t.Errorf("%s: CaughtUp must only be claimed with fresh data", c.name)
		}
	}
}

func TestDedupeByCanonicalURL(t *testing.T) {
	a := item("a", sources.CatPatch, 1)
	a.URL = "https://store.steampowered.com/news/app/730/view/1?utm=x"
	b := item("b", sources.CatPatch, 2)
	b.Title = "Different headline, same article"
	b.URL = "http://www.store.steampowered.com/news/app/730/view/1/"
	bb := Build(Input{Items: []sources.Item{a, b}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if len(bb.Stories) != 1 {
		t.Fatalf("same original link must dedupe: %d", len(bb.Stories))
	}
}

func TestUpdateCompleteOnlyOnSuccess(t *testing.T) {
	st := store.DefaultSettings()
	items := []sources.Item{item("a", sources.CatPatch, 1)}
	ok := Build(Input{Items: items, Settings: st, Now: now, CachedAt: now})
	cu := Build(Input{Settings: st, Now: now, CachedAt: now})
	if !ok.Complete || !cu.Complete {
		t.Fatal("successful check (fresh or caught up) shows Update Complete")
	}
	for _, in := range []Input{
		{Items: items, CachedAt: now.Add(-time.Hour), Offline: true},
		{Items: items, CachedAt: now.Add(-time.Hour), Fetching: true},
		{Fetching: true},
		{Offline: true},
		{NoSources: true},
	} {
		in.Settings, in.Now = st, now
		if b := Build(in); b.Complete {
			t.Fatalf("never a false completion state: %+v", in)
		}
	}
}

func TestReusedHeadlinesAreNotDuplicates(t *testing.T) {
	// Real data (self-test on Windows, 2026-12-06): Valve titles every CS2
	// patch "Counter-Strike 2 Update".
	var items []sources.Item
	for i, h := range []int{5, 30, 80, 150} {
		it := item(string(rune('a'+i)), sources.CatPatch, h)
		it.Title = "Counter-Strike 2 Update"
		it.URL = "https://store.steampowered.com/news/app/730/view/" + string(rune('a'+i))
		items = append(items, it)
	}
	b := Build(Input{Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if len(b.Stories) != 4 {
		t.Fatalf("distinct patches with the same headline must all show: %d", len(b.Stories))
	}
}

func TestFirstBriefingCoversTimeSinceLauncherLastPlayed(t *testing.T) {
	// Real run (2026-12-06): a first launch after months away showed "All
	// caught up" because only the last 30 days were considered.
	items := []sources.Item{item("old", sources.CatPatch, 24*75), item("ancient", sources.CatPatch, 24*500)}
	b := Build(Input{Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now,
		LastPlayedHint: now.AddDate(0, -4, 0)})
	// Plus the older, dated history beneath it (never counted as new).
	if b.CaughtUp || b.NewsCount() != 1 || b.Stories[0].ID != "old" || (len(b.Stories) > 1 && !b.Stories[1].Older) {
		t.Fatalf("first briefing should cover news since the launcher's last-played time (max 1 year): %+v", b.Stories)
	}
	// No last-played info at all: recent lookback only.
	b = Build(Input{Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if !b.CaughtUp {
		t.Fatalf("without a last-played time, 75-day-old news is outside the 30-day window")
	}
}

func TestRelevantNow(t *testing.T) {
	// Real CoD briefing (2026-12-06) included a Veterans Day post 25 days old.
	items := []sources.Item{
		item("vet", sources.CatNews, 24*25),
		item("ev-old", sources.CatEvent, 24*20),
		item("srv-old", sources.CatMaintenance, 24*4),
		item("p1", sources.CatPatch, 24*30), item("p2", sources.CatPatch, 24*40), item("p3", sources.CatPatch, 24*50), item("p4", sources.CatPatch, 24*60),
		item("now", sources.CatPatch, 24*2),
	}
	g := &store.GameState{Launches: 1, LastEnd: now.AddDate(0, -3, 0), Shown: map[string]int64{}}
	b := Build(Input{Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	ids := map[string]bool{}
	for _, s := range b.Stories {
		ids[s.ID] = true
	}
	if ids["vet"] || ids["ev-old"] || ids["srv-old"] {
		t.Fatalf("stale time-limited posts must drop: %v", ids)
	}
	if !ids["now"] || len(ids) != 4 || ids["p4"] {
		t.Fatalf("current patch + top 3 older lasting changes: %v", ids)
	}
}

func TestCaughtUpShowsWhatStillMatters(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	it := sources.Item{ID: "p1", Title: "Season 1 Reloaded patch notes", Category: sources.CatPatch, Published: now.Add(-48 * time.Hour), URL: "https://x/p1"}
	g := &store.GameState{Launches: 5, LastEnd: now.Add(-time.Hour), Shown: map[string]int64{"p1": now.Add(-2 * time.Hour).Unix()}}
	b := Build(Input{GameKey: "k", GameName: "CoD", Game: g, Items: []sources.Item{it}, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	if !b.Recap || b.NewsCount() != 1 || b.CaughtUp || b.Subtitle != SubtitleRecap || !b.Complete {
		t.Fatalf("want recap of still-relevant items, got recap=%v n=%d caughtUp=%v %q", b.Recap, b.NewsCount(), b.CaughtUp, b.Subtitle)
	}
	old := it
	old.Published = now.AddDate(0, 0, -40)
	b = Build(Input{GameKey: "k", GameName: "CoD", Game: g, Items: []sources.Item{old}, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	// Nothing recent: still honestly all caught up, but the screen shows
	// the dated history instead of nothing (founder, 2026-12-10).
	if b.NewsCount() != 0 || len(b.Stories) != 1 || !b.Stories[0].Earlier {
		t.Fatalf("nothing recent: the latest state, never counted new, got n=%d stories=%d", b.NewsCount(), len(b.Stories))
	}
	old.Published = now.AddDate(0, -8, 0)
	b = Build(Input{GameKey: "k", GameName: "CoD", Game: g, Items: []sources.Item{old}, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	if !b.CaughtUp || !b.Archive || b.NewsCount() != 0 || len(b.Stories) != 1 || !b.Stories[0].Older || b.Subtitle != SubtitleArchive {
		t.Fatalf("months old: all caught up with dated history, got caughtUp=%v archive=%v n=%d stories=%d %q", b.CaughtUp, b.Archive, b.NewsCount(), len(b.Stories), b.Subtitle)
	}
}

// TestQuietGameReachesBack: Oblivion Remastered (founder, 2026-12-10)
// posts every few months and showed "no information". A quiet game's
// briefing reaches back up to three years, dated and never counted new.
func TestQuietGameReachesBack(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var items []sources.Item
	titles := []string{"Update 1.4: stability and performance fixes", "Update 1.3 adds ultrawide support", "Hotfix for save corruption on PC", "Update 1.2: new graphics options", "Patch 1.1 release notes"}
	for i, months := range []int{14, 18, 22, 27, 31} { // all over a year old
		items = append(items, sources.Item{ID: fmt.Sprintf("o%d", i), Title: titles[i], Category: sources.CatPatch, Official: true,
			Published: now.AddDate(0, -months, 0), URL: fmt.Sprintf("https://x/o%d", i), Source: "Steam News"})
	}
	for _, g := range []*store.GameState{nil, {Launches: 3, LastEnd: now.Add(-24 * time.Hour)}} {
		b := Build(Input{GameKey: "steam-2623190", GameName: "The Elder Scrolls IV: Oblivion Remastered", Game: g, Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
		if len(b.Stories) < 3 || b.NewsCount() != 0 {
			var ts []string
			for _, s := range b.Stories {
				ts = append(ts, s.Title)
			}
			t.Fatalf("want history on screen, got %d stories %v patch=%v (dropped %v)", len(b.Stories), ts, b.LatestPatch != nil, b.Dropped)
		}
		for _, s := range b.Stories {
			if !s.Older && s.Published.Before(now.AddDate(0, 0, -60)) {
				t.Fatalf("old story not labelled Older: %q", s.Title)
			}
		}
	}
}

func TestLatestPatchAlwaysShown(t *testing.T) {
	p := sources.Item{ID: "p9", Title: "Patch 9.1 notes", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, 0, -40),
		Highlights: []string{"Sniper damage reduced from 120 to 100", "Fixed a crash on Harbor", "New map: Dunes"}}
	g := &store.GameState{Launches: 9, LastEnd: now.Add(-time.Hour), Shown: map[string]int64{"p9": now.AddDate(0, 0, -39).Unix()}}
	b := Build(Input{Items: []sources.Item{p}, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if b.LatestPatch == nil || b.LatestPatch.ID != "p9" || b.LatestPatchNew {
		t.Fatalf("latest patch must always be shown (seen, 40 days old): %+v", b.LatestPatch)
	}
	if len(b.LatestPatch.Facts) != 3 || b.LatestPatch.Facts[0].Kind != "nerf" {
		t.Fatalf("every listed change, classified: %+v", b.LatestPatch.Facts)
	}
}

func TestTopVideosByViews(t *testing.T) {
	mk := func(id string, views, hrs int, role string) sources.Item {
		return sources.Item{ID: id, Title: id, Kind: "video", Role: role, Views: views, Published: now.Add(-time.Duration(hrs) * time.Hour), URL: "https://y/" + id}
	}
	items := []sources.Item{mk("small", 9000, 5, "creator"), mk("big", 900000, 30, "creator"), mk("old", 5000000, 24*20, "creator"),
		mk("official", 2000000, 5, "official"), mk("mid", 300000, 10, "creator")}
	b := Build(Input{Items: items, Game: &store.GameState{Shown: map[string]int64{"big": 1}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	var ids []string
	for _, v := range b.TopVideos {
		ids = append(ids, v.ID)
	}
	// Creators and the official channel, last 30 days, by views fading
	// every 3 days (founder, 2026-12-14: "why is worth watching still
	// showing old videos?"); seen included (2026-12-10).
	if strings.Join(ids, ",") != "official,big,mid,small,old" {
		t.Fatalf("videos by views: %v", ids)
	}
	// The founder's WoW Forever case: 2.7 days and 205K views beats 5.9
	// days and 419K.
	b = Build(Input{Items: []sources.Item{mk("week", 419148, 142, "creator"), mk("fresh", 204902, 65, "creator")}, Game: &store.GameState{Shown: map[string]int64{}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if len(b.TopVideos) == 0 || b.TopVideos[0].ID != "fresh" {
		t.Fatalf("a week-old hit leads Worth Watching")
	}
}

func TestTimeAwayModesAndBeforeYouPlay(t *testing.T) {
	mk := func(id, title string, cat sources.Category, hrs int, role string, eng int) sources.Item {
		return sources.Item{ID: id, Title: title, Category: cat, Published: now.Add(-time.Duration(hrs) * time.Hour), Role: role, Kind: map[string]string{"community": "community", "site": "press", "official": "official"}[role],
			Official: role == "official", Source: id, Publisher: id, Engagement: eng, URL: "https://x/" + id}
	}
	items := []sources.Item{
		mk("p1", "Patch 2.1 notes", sources.CatPatch, 50, "official", 0),
		mk("ev", "Free camo event live until Dec 7", sources.CatEvent, 20, "site", 0),
		mk("meta", "Best SMG loadout after Patch 2.1", sources.CatNews, 10, "site", 0),
		mk("disc", "Hidden bunker found under the dam", sources.CatNews, 8, "community", 4200),
		mk("meme", "When the sniper glint hits different", sources.CatNews, 6, "community", 9000),
		mk("old1", "Patch 1.9 notes", sources.CatPatch, 24*60, "official", 0),
		mk("old2", "Patch 2.0 notes", sources.CatPatch, 24*30, "official", 0),
	}
	items[0].Highlights = []string{"Dash cooldown reduced from 8s to 6s", "Sniper damage reduced from 120 to 100"}
	items[4].Media = true
	// Away 3 months: returning-player briefing with every patch since.
	g := &store.GameState{Launches: 3, LastEnd: now.AddDate(0, -3, 0), Shown: map[string]int64{}}
	b := Build(Input{Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if b.Mode != ModeReturning || len(b.SincePatches) != 3 {
		t.Fatalf("returning: mode %v, patches %d", b.Mode, len(b.SincePatches))
	}
	if n := len(b.BeforeYouPlay); n < 3 || n > 5 {
		t.Fatalf("3-5 takeaways, got %d", n)
	}
	for _, tk := range b.BeforeYouPlay {
		if tk.Section == intel.Viral || tk.Source == "" || tk.Why == "" {
			t.Fatalf("takeaways are valuable, attributed and explained: %+v", tk)
		}
	}
	var verbs []string
	for _, ti := range b.TryToday {
		verbs = append(verbs, ti.Verb)
	}
	if strings.Join(verbs, ",") != "Claim,Try,Test" {
		t.Fatalf("try today grounded in real stories: %+v", b.TryToday)
	}
	// Back after two hours: short mode.
	g2 := &store.GameState{Launches: 3, LastEnd: now.Add(-2 * time.Hour), Shown: map[string]int64{}}
	if b2 := Build(Input{Items: items, Game: g2, Settings: store.DefaultSettings(), Now: now, CachedAt: now}); b2.Mode != ModeShort {
		t.Fatalf("short mode: %v", b2.Mode)
	}
}

func TestGuidesNeverEmptyWhenOlderExist(t *testing.T) {
	old := sources.Item{ID: "g1", Title: "Fastest way to level weapons guide", Category: sources.CatGuide, Role: "site", Kind: "press", Source: "Dot Esports", Published: now.AddDate(0, 0, -75), URL: "https://x/g1"}
	older := old
	older.ID, older.Title, older.Published, older.URL = "g2", "Best camo grind route guide", now.AddDate(0, 0, -120), "https://x/g2"
	meta := sources.Item{ID: "m1", Title: "Best SMG loadout tier list", Role: "site", Kind: "press", Source: "CharlieIntel", Published: now.AddDate(0, 0, -50), URL: "https://x/m1"}
	b := Build(Input{GameName: "Call of Duty", Items: []sources.Item{old, older, meta}, Game: &store.GameState{Shown: map[string]int64{}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	g := b.Library[intel.Guides]
	if len(g) != 2 || g[0].ID != "g1" || !g[0].Older {
		t.Fatalf("most recent guides, newest first, marked older: %+v", g)
	}
	if m := b.Library[intel.Meta]; len(m) != 1 || !m[0].Older {
		t.Fatalf("meta fallback: %+v", m)
	}
}

func TestYouTubeTrendingLinkAlwaysThere(t *testing.T) {
	b := Build(Input{GameName: "World of Warcraft", Game: &store.GameState{Shown: map[string]int64{}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if b.YouTubeTrending != "https://www.youtube.com/results?search_query=World+of+Warcraft&sp=CAMSAggD" {
		t.Fatal(b.YouTubeTrending)
	}
}

// allEarlierAfter: stories after the first n are labelled Earlier (backfill).
func allEarlierAfter(ss []Story, n int) bool {
	for _, s := range ss[n:] {
		if !s.Earlier {
			return false
		}
	}
	return true
}

// Footer status (layout refinement): honest states, "You're caught up" only
// after a successful check that found nothing new.
func TestFooterStatus(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	base := Briefing{CachedAt: now.Add(-10 * time.Minute)}
	cases := []struct {
		b    Briefing
		kind StatusKind
		has  string
	}{
		{func() Briefing { b := base; b.State, b.CaughtUp, b.Complete = StateCaughtUp, true, true; return b }(), StatusCurrent, "You're caught up"},
		{func() Briefing {
			b := base
			b.State = StateRefreshing
			b.LoadingPhrases = []string{"Bribing the patch notes"}
			return b
		}(), StatusRefreshing, "Bribing the patch notes"},
		{func() Briefing {
			b := base
			b.State = StateLoading
			b.LoadingPhrases = []string{"Bribing the patch notes"}
			return b
		}(), StatusRefreshing, "Bribing the patch notes"},
		{func() Briefing { b := base; b.State = StateCached; return b }(), StatusCached, "saved"},
		{func() Briefing { b := base; b.State, b.NoNetwork = StateCached, true; return b }(), StatusOffline, "offline"},
		{func() Briefing { b := base; b.State = StateUnavailable; return b }(), StatusUnavailable, "Couldn't check"},
		{func() Briefing { b := base; b.State = StateNoSource; return b }(), StatusNoSource, "No news source"},
		{func() Briefing { b := base; b.NoteKind, b.Note = "failed", "x"; return b }(), StatusCached, "Couldn't refresh"},
		{func() Briefing { b := base; b.NoteKind, b.Note = "new", "2 new since you last looked"; return b }(), StatusNew, "2 new"},
	}
	for i, c := range cases {
		title, sub, kind := c.b.FooterStatus(now)
		if kind != c.kind || !strings.Contains(title+" "+sub, c.has) {
			t.Errorf("%d: %q / %q kind %v, want %v %q", i, title, sub, kind, c.kind, c.has)
		}
		if kind != StatusCurrent && strings.Contains(title, "caught up") {
			t.Errorf("%d: caught up without a successful check", i)
		}
	}
}

// Text rule (founder, 2026-12-07): verbatim source text is at most 3 short
// sentences (≤200 chars) per source, always attributed; limited sources
// are disclosed.
func TestDigestTextRule(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	long := strings.Repeat("word ", 60)
	s := Story{Item: sources.Item{Title: "Patch 3.2", Source: "Official", URL: "https://example.com/p",
		Highlights: []string{"Warden shield health increased from 400 to 500 for all modes.", "Longbow headshot damage reduced from 180 to 150 in ranked.", "New lighting on Harbor improves visibility at dusk.", "A fourth sentence that should be dropped by the cap.", long}}}
	d := DigestFor(Briefing{}, s, now)
	if len(d.Quotes) != MaxQuotesPerSource {
		t.Fatalf("quotes per source capped at %d, got %d", MaxQuotesPerSource, len(d.Quotes))
	}
	for _, q := range d.Quotes {
		if q.Source == "" || len([]rune(q.Text)) > MaxQuoteChars {
			t.Fatalf("quote must be short and attributed: %+v", q)
		}
	}
	if d.Original.URL == "" || d.Limited {
		t.Fatal("original linked; not limited when the source text was available")
	}
	bare := DigestFor(Briefing{}, Story{Item: sources.Item{Title: "Headline only", Source: "Site", URL: "https://x"}}, now)
	if !bare.Limited || !strings.Contains(bare.LimitNote, "Only the headline") {
		t.Fatal("metadata-only items disclose the limitation")
	}
	if bare.ReadMins < 1 {
		t.Fatal("reading time")
	}
}

func TestDigestNoRepeats(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	b := Demo(now)
	if b.LatestPatch == nil {
		t.Skip("demo has no patch")
	}
	d := DigestFor(b, *b.LatestPatch, now)
	for _, q := range d.Quotes {
		for _, f := range b.LatestPatch.Facts {
			if strings.EqualFold(strings.Trim(q.Text, "."), strings.Trim(f.Text, ".")) {
				t.Fatalf("quote repeats a key point: %q", q.Text)
			}
		}
	}
}

// Founder 2026-12-07: no internal ranking labels as "Why it matters", no
// claim label on videos, one link per source.
func TestDigestNoInternalLabels(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	v := Story{Item: sources.Item{ID: "v", Title: "#CDL2027 Kickoff Classic | Day 3", Source: "Call of Duty", URL: "https://youtube.com/watch?v=1", Category: sources.CatVideo, Kind: "video", Views: 38000},
		Value: []string{"You'd have searched for this"}, Claim: "FACT",
		Evidence: nil}
	v.Evidence = append(v.Evidence, intelEv("Call of Duty", "https://a"), intelEv("Call of Duty", "https://b"))
	b := Briefing{Edge: &Edge{Story: v, Why: "You'd have searched for this", Do: "Check it out this session"}}
	d := DigestFor(b, v, now)
	if d.Why != "" || d.Do != "" || d.Claim != "" {
		t.Fatalf("video digest leaks internal labels: why=%q do=%q claim=%q", d.Why, d.Do, d.Claim)
	}
	if len(d.Sources) != 1 {
		t.Fatalf("one link per source name, got %d", len(d.Sources))
	}
}

func intelEv(src, u string) intel.Evidence { return intel.Evidence{Kind: "video", Source: src, URL: u} }

func TestCommunityLabel(t *testing.T) {
	cases := map[string]string{
		CommunityLabel("World of Warcraft", 1_234_000, true): "World of Warcraft · 1.2M members · Official",
		CommunityLabel("Dreamgrove", 98_500, false):          "Dreamgrove · 98K members",
		CommunityLabel("Tiny", 0, false):                     "Tiny",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}

func TestWeakLine(t *testing.T) {
	for _, s := range []string{"Read the full announcement here.", "In addition, we've recently addressed the following issues", "Patch notes:"} {
		if !weakLine(s) {
			t.Errorf("%q should be weak", s)
		}
	}
	if weakLine("Fixed a crash when receiving status effects") {
		t.Error("a real fix is not weak")
	}
}

// TestTopVideosMixesCreators: founder 2026-12-09 "it is just showing a single
// youtuber". His COD cache: JGOD had the most views on every video. Each
// channel's best video comes first, and no channel takes more than 3.
func TestTopVideosMixesCreators(t *testing.T) {
	var items []sources.Item
	add := func(ch string, n, views int) {
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("%s-%d", ch, i)
			items = append(items, sources.Item{ID: id, Title: id, Kind: "video", Role: "creator", Source: ch, Views: views - i*1000,
				Published: now.Add(-time.Duration(5+i) * time.Hour), URL: "https://y/" + id})
		}
	}
	add("JGOD", 11, 900000)
	add("WhosImmortal", 11, 200000)
	add("TrueGameData", 7, 90000)
	add("IceManIsaac", 7, 60000)
	b := Build(Input{Items: items, Game: &store.GameState{Shown: map[string]int64{}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	per := map[string]int{}
	var first []string
	for i, v := range b.TopVideos {
		per[v.Source]++
		if i < 4 {
			first = append(first, v.Source)
		}
	}
	if strings.Join(first, ",") != "JGOD,WhosImmortal,TrueGameData,IceManIsaac" {
		t.Fatalf("first picks must be four different creators, got %v", first)
	}
	for ch, n := range per {
		if n > MaxVideosPerChannel {
			t.Fatalf("%s has %d videos (max %d)", ch, n, MaxVideosPerChannel)
		}
	}
	if len(b.TopVideos) < 30 {
		t.Fatalf("a long list now (founder 2026-12-10): %d", len(b.TopVideos))
	}
}

// TestLastUpdateMonthsAgo (founder, 2026-12-10): a game whose last update
// was 3-4 months ago still fills the screen, first launch or not, seen or
// not, dated and never counted as new.
func TestLastUpdateMonthsAgo(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	items := []sources.Item{
		{ID: "u3", Title: "Update 2.1: new quests and fixes", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -3, -10), URL: "https://x/u3", Source: "Steam News"},
		{ID: "u4", Title: "Hotfix 2.0.1 for crashes on launch", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -4, 0), URL: "https://x/u4", Source: "Steam News"},
		{ID: "u8", Title: "Update 2.0 adds photo mode", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -8, 0), URL: "https://x/u8", Source: "Steam News"},
	}
	seen := map[string]int64{"u3": now.AddDate(0, -3, 0).Unix(), "u4": now.AddDate(0, -3, 0).Unix(), "u8": now.AddDate(0, -7, 0).Unix()}
	for name, g := range map[string]*store.GameState{
		"first launch":        nil,
		"played last week":    {Launches: 6, LastEnd: now.AddDate(0, 0, -7)},
		"seen it all already": {Launches: 20, LastEnd: now.AddDate(0, 0, -1), Shown: seen},
	} {
		b := Build(Input{GameKey: "steam-1", GameName: "Quiet Game", Game: g, Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
		if len(b.Stories) == 0 || b.LatestPatch == nil || b.NewsCount() != 0 {
			t.Fatalf("%s: want dated history and the latest patch, got %d stories (news %d) patch=%v %q", name, len(b.Stories), b.NewsCount(), b.LatestPatch != nil, b.Subtitle)
		}
		for _, s := range b.Stories {
			if !s.Older {
				t.Fatalf("%s: %q must be labelled Older", name, s.Title)
			}
		}
	}
}

// TestFooterNeverClaimsAFakeCheck (founder, 2026-12-10): the game's funny
// loading lines show only while a check runs; an incomplete briefing that
// isn't checking says what's on screen, never "Checking for news…".
func TestFooterNeverClaimsAFakeCheck(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := Briefing{State: StateFresh, CachedAt: now.Add(-11 * time.Minute), LoadingPhrases: []string{"Counting loot goblins"}}
	title, _, kind := b.FooterStatus(now)
	if strings.Contains(title, "Checking") || title == "Counting loot goblins" || kind == StatusRefreshing {
		t.Fatalf("not checking, got %q (%v)", title, kind)
	}
	b.State = StateRefreshing
	if title, _, _ := b.FooterStatus(now); title != "Counting loot goblins" {
		t.Fatalf("a real refresh shows the game's line, got %q", title)
	}
}

// TestWatchTopsUpVideos (founder, 2026-12-10: Watch showed only the
// creators list): with few videos this fortnight, older ones fill the list
// below the recent ones, dated as older.
func TestWatchTopsUpVideos(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var items []sources.Item
	for i, d := range []int{2, 5, 30, 45, 60, 90, 120} {
		items = append(items, sources.Item{ID: fmt.Sprintf("v%d", i), Title: fmt.Sprintf("Forever video %d", i), Kind: "video", Role: "creator",
			Source: fmt.Sprintf("Creator%d", i), Views: 1000 * (i + 1), Published: now.AddDate(0, 0, -d), URL: fmt.Sprintf("https://youtu.be/v%d", i)})
	}
	b := Build(Input{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	if len(b.TopVideos) < 6 {
		t.Fatalf("want at least 6 videos, got %d", len(b.TopVideos))
	}
	if b.TopVideos[0].Older || b.TopVideos[1].Older || !b.TopVideos[2].Older {
		t.Fatalf("recent first, older after and dated: %v %v %v", b.TopVideos[0].Older, b.TopVideos[1].Older, b.TopVideos[2].Older)
	}
}

// TestNothingNewShowsLastChanges (founder, 2026-12-10, Destiny 2): when
// nothing is new for the player, the briefing still shows the last changes
// the game published (dated, not counted as new), active game or quiet.
func TestNothingNewShowsLastChanges(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var items []sources.Item
	seen := map[string]int64{}
	titles := []string{"Update 9.5.0.2", "Hotfix 9.5.0.1", "This Week in Destiny", "Update 9.5.0", "Season pass rewards update", "Bungie Foundation charity event"}
	for i, d := range []int{3, 10, 25, 40, 70, 95} {
		id := fmt.Sprintf("d%d", i)
		cat := sources.CatPatch
		if i == 2 || i == 5 {
			cat = sources.CatNews
		}
		items = append(items, sources.Item{ID: id, Title: titles[i], Category: cat, Official: true, Published: now.AddDate(0, 0, -d), URL: "https://www.bungie.net/7/en/News/Article/" + id, Source: "Bungie"})
		seen[id] = now.AddDate(0, 0, -d+1).Unix()
	}
	b := Build(Input{GameKey: "steam-1085660", GameName: "Destiny 2", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings(),
		Game: &store.GameState{Launches: 40, LastEnd: now.Add(-20 * time.Hour), Shown: seen}})
	if len(b.Stories) < 4 || b.CaughtUp && len(b.Stories) == 0 {
		t.Fatalf("want the last published changes on screen: news=%d stories=%d (%q)", b.NewsCount(), len(b.Stories), b.Subtitle)
	}
}

// TestShortNameKeepsTheGame (founder, 2026-12-10: Oblivion Remastered's
// YouTube link said "The Elder Scrolls").
func TestShortNameKeepsTheGame(t *testing.T) {
	for in, want := range map[string]string{
		"The Elder Scrolls IV: Oblivion Remastered":   "Oblivion Remastered",
		"Call of Duty: Black Ops 7":                   "Call of Duty: Black Ops 7",
		"Marvel's Spider-Man Remastered":              "Spider-Man Remastered",
		"Tom Clancy's Rainbow Six Siege":              "Rainbow Six Siege",
		"Warhammer 40,000: Space Marine 2":            "Space Marine 2",
		"The Elder Scrolls V: Skyrim Special Edition": "Skyrim Special Edition",
		"Ghost of Tsushima DIRECTOR'S CUT":            "Ghost of Tsushima",
		"World of Warcraft":                           "World of Warcraft",
		"WoW Forever":                                 "WoW Forever",
		"Counter-Strike 2":                            "Counter-Strike 2",
	} {
		if got := ShortName(in); got != want {
			t.Errorf("ShortName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestEveryVideoIsItsOwnLink: YouTube links differ only by ?v=, and the
// duplicate check dropped the query, so a game kept one video per check
// (founder: "Lots of games are not showing anything in the watch section").
func TestEveryVideoIsItsOwnLink(t *testing.T) {
	if canonicalURL("https://www.youtube.com/watch?v=abc") == canonicalURL("https://youtube.com/watch?v=def") {
		t.Fatal("two videos must not be one link")
	}
	if canonicalURL("https://www.youtube.com/watch?v=abc&utm_source=x") != canonicalURL("https://m.youtube.com/watch?v=abc#t=3") {
		t.Fatal("the same video linked two ways must still be one link")
	}
	if canonicalURL("https://site.com/news/?utm=1") != canonicalURL("http://www.site.com/news") {
		t.Fatal("tracking parameters must still be ignored")
	}
}
