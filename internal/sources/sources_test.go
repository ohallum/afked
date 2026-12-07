package sources

import (
	"context"
	"encoding/json"

	"afked/internal/catalog"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		title string
		tags  []string
		want  Category
	}{
		{"Release Notes for 12/4/2026", nil, CatPatch},
		{"Hotfix 1.4.2", nil, CatPatch},
		{"Anything at all", []string{"patchnotes"}, CatPatch},
		{"Scheduled Server Maintenance – Dec 8", nil, CatMaintenance},
		{"Servers are down: known issues", nil, CatMaintenance},
		{"Winter Festival begins now!", nil, CatEvent},
		{"Season 12: Frostbite Battle Pass", nil, CatEvent},
		{"Autumn Sale: 50% off", nil, CatSale},
		{"The Frozen Depths expansion is out now", nil, CatUpdate},
		{"2027 Roadmap", nil, CatUpdate},
		{"A message from the team", nil, CatNews},
	}
	for _, c := range cases {
		if got := Classify(c.title, "", c.tags); got != c.want {
			t.Errorf("Classify(%q) = %s, want %s", c.title, got, c.want)
		}
	}
	if got := Classify("Heads up", "Servers will be offline for maintenance tonight", nil); got != CatMaintenance {
		t.Errorf("body maintenance = %s", got)
	}
}

func TestCleanAndTruncate(t *testing.T) {
	in := `[h1]Gameplay[/h1][list][*]Fixed a bug &amp; a crash[/list] {STEAM_CLAN_IMAGE}/123/abc.png [img]http://x/y.png[/img] <b>Bold</b> see https://example.com/x [url=https://a.b]link[/url]`
	got := CleanText(in)
	want := "Gameplay. Fixed a bug & a crash. Bold see link"
	if got != want {
		t.Fatalf("CleanText = %q\nwant      %q", got, want)
	}
	long := strings.Repeat("word ", 100)
	tr := Truncate(long, 50)
	if len([]rune(tr)) > 50 || !strings.HasSuffix(tr, "…") {
		t.Fatalf("Truncate = %q", tr)
	}
	if Truncate("short", 50) != "short" {
		t.Fatal("short strings unchanged")
	}
}

func TestSteamNewsFetch(t *testing.T) {
	fixture, err := os.ReadFile("../../testdata/steam_news_730.json")
	if err != nil {
		t.Fatal(err)
	}
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		if r.URL.Path != "/ISteamNews/GetNewsForApp/v2/" {
			http.NotFound(w, r)
			return
		}
		w.Write(fixture)
	}))
	defer srv.Close()

	s := NewSteamNews()
	s.BaseURL = srv.URL
	items, err := s.Fetch(context.Background(), "steam-730", 730)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "appid=730") || !strings.Contains(gotQuery, "feeds=steam_community_announcements") {
		t.Fatalf("query = %s", gotQuery)
	}
	if len(items) != 4 {
		t.Fatalf("items = %d, want 4 (external press item dropped)", len(items))
	}
	if items[0].Category != CatPatch || items[0].GameKey != "steam-730" || items[0].ID == "" {
		t.Fatalf("first item = %+v", items[0])
	}
	for _, it := range items {
		if strings.ContainsAny(it.Summary, "[]{}") {
			t.Errorf("summary not cleaned: %q", it.Summary)
		}
	}

	if items, err := s.Fetch(context.Background(), "x", 0); err != nil || items != nil {
		t.Fatal("appID 0 should be a no-op")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer bad.Close()
	s.BaseURL = bad.URL
	if _, err := s.Fetch(context.Background(), "steam-730", 730); err == nil {
		t.Fatal("HTTP error should surface")
	}
}

type flaky struct {
	err   error
	calls int
}

func (f *flaky) Name() string { return "flaky" }
func (f *flaky) Fetch(context.Context, string, int) ([]Item, error) {
	f.calls++
	return nil, f.err
}

func TestGuardKillSwitchBackoffAndCap(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	f := &flaky{err: errors.New("503")}
	g := NewGuard(f, "steam-news")
	g.Now = func() time.Time { return now }
	ctx := context.Background()

	if _, err := g.Fetch(ctx, "k", 1); err == nil {
		t.Fatal("first error passes through")
	}
	if _, err := g.Fetch(ctx, "k", 1); !errors.Is(err, ErrBackoff) || f.calls != 1 {
		t.Fatalf("second call must back off without hitting the source: %v calls=%d", err, f.calls)
	}
	now = now.Add(2 * time.Minute)
	f.err = nil
	if _, err := g.Fetch(ctx, "k", 1); err != nil {
		t.Fatalf("after backoff: %v", err)
	}
	g.Disabled = func(id string) bool { return id == "steam-news" }
	if _, err := g.Fetch(ctx, "k", 1); !errors.Is(err, ErrDisabled) {
		t.Fatal("kill switch")
	}
	g.Disabled = nil
	g.Info.MaxPerDay = 3
	for i := 0; i < 5; i++ {
		g.Fetch(ctx, "k", 1)
	}
	if _, err := g.Fetch(ctx, "k", 1); !errors.Is(err, ErrDailyLimit) {
		t.Fatalf("daily cap: %v", err)
	}
	now = now.Add(24 * time.Hour)
	if _, err := g.Fetch(ctx, "k", 1); err != nil {
		t.Fatal("cap resets next day")
	}
}

func TestSteamConditionalGET(t *testing.T) {
	fixture, _ := os.ReadFile("../../testdata/steam_news_730.json")
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Write(fixture)
	}))
	defer srv.Close()
	s := NewSteamNews()
	s.BaseURL = srv.URL
	if items, err := s.Fetch(context.Background(), "steam-730", 730); err != nil || len(items) == 0 {
		t.Fatal(err)
	}
	if _, err := s.Fetch(context.Background(), "steam-730", 730); !errors.Is(err, ErrNotModified) || hits != 2 {
		t.Fatalf("second fetch should be a conditional 304: %v", err)
	}
}

func TestFeedsParseFilterAndLabel(t *testing.T) {
	rss := `<?xml version="1.0"?><rss version="2.0"><channel><title>Site</title>
<item><title>Overwatch 2 Season 20 tier list: best heroes right now</title><link>https://site.example/ow-tier</link><guid>1</guid><pubDate>Sat, 05 Dec 2026 13:00:00 -0600</pubDate><description>&lt;p&gt;Who to pick after the patch. Continue reading »&lt;/p&gt;</description></item>
<item><title>Overwatch 2 hidden Easter egg discovered on Busan</title><link>https://site.example/ow-egg</link><guid>2</guid><pubDate>Fri, 04 Dec 2026 10:00:00 -0600</pubDate><description>Players found it.</description></item>
<item><title>Valorant patch 11.2 notes</title><link>https://site.example/val</link><guid>3</guid><pubDate>Fri, 04 Dec 2026 09:00:00 -0600</pubDate></item>
</channel></rss>`
	atom := `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/"><title>r/Overwatch</title>
<entry><title>Mercy changes are wild</title><id>t3_abc</id><updated>2026-12-05T10:00:00+00:00</updated><link href="https://www.reddit.com/r/Overwatch/comments/abc/"/><content type="html">post</content></entry></feed>`
	mux := http.NewServeMux()
	mux.HandleFunc("/news", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(rss)) })
	mux.HandleFunc("/reddit", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(atom)) })
	mux.HandleFunc("/down", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ff := NewFeedFetcher(func(string) []Feed {
		return []Feed{
			{ID: "site", Name: "Site", URL: srv.URL + "/news", Kind: "press", Keywords: []string{"Overwatch 2", "Overwatch"}},
			{ID: "reddit", Name: "r/Overwatch", URL: srv.URL + "/reddit", Kind: "community"},
			{ID: "broken", Name: "Broken", URL: srv.URL + "/down", Kind: "press"},
		}
	})
	items, err := ff.Fetch(context.Background(), "bnet-overwatch2", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("keyword filter keeps 2 Overwatch stories + 1 reddit post (Valorant dropped, broken feed ignored): %d %+v", len(items), items)
	}
	cats := map[string]Category{}
	for _, it := range items {
		cats[it.Title] = it.Category
		if it.Official {
			t.Fatal("press/community are not official")
		}
		if strings.Contains(it.Summary, "Continue reading") || strings.Contains(it.Summary, "<p>") {
			t.Fatalf("summary not cleaned: %q", it.Summary)
		}
	}
	if cats["Overwatch 2 Season 20 tier list: best heroes right now"] != CatMeta {
		t.Fatalf("tier list = %s", cats["Overwatch 2 Season 20 tier list: best heroes right now"])
	}
	if cats["Overwatch 2 hidden Easter egg discovered on Busan"] != CatGuide {
		t.Fatalf("discovery = %s", cats["Overwatch 2 hidden Easter egg discovered on Busan"])
	}
	if !MentionsAny("Rust update", []string{"Rust"}) || MentionsAny("Rusty tools", []string{"Rust"}) {
		t.Fatal("whole-word keyword matching")
	}
}

func TestCatalogFeedsForGames(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	feeds := CatalogFeeds(cat)
	wow := feeds("battlenet-world-of-warcraft")
	have := map[string]bool{}
	for _, f := range wow {
		have[f.ID] = true
	}
	if !have["wowhead-news"] || !have["youtube"] || !have["pcgamer"] {
		t.Fatalf("WoW via Battle.net should get Wowhead, YouTube and news sites: %+v", wow)
	}
	if have["reddit"] {
		t.Fatal("no Reddit requests without an authorized agreement (Founder Cost Mandate §9)")
	}
	if len(feeds("steam-1938090")) == 0 || len(feeds("epic-Fortnite")) == 0 || len(feeds("steam-976730")) == 0 {
		t.Fatal("CoD (Steam), Fortnite (Epic) and Halo MCC need sources")
	}
	if feeds("local-some-indie-game") != nil {
		t.Fatal("unknown games get no feeds")
	}
}

func TestCleanTextKeepsHeadingBreaks(t *testing.T) {
	// Shape of a real CoD Warzone post (founder's PC, 2026-12-06).
	in := "[h1]CALL OF DUTY: WARZONE[/h1][h2]EVENTS[/h2][p]War on Christmas[/p][p]Celebrate the holidays.[/p]"
	got := CleanText(in)
	want := "CALL OF DUTY: WARZONE. EVENTS. War on Christmas. Celebrate the holidays."
	if got != want {
		t.Fatalf("CleanText = %q\nwant      %q", got, want)
	}
}

func TestExtractHighlightsFindsRealChanges(t *testing.T) {
	// Shape of a real CoD "Season 1 Reloaded Patch Notes" post.
	raw := `[p]Season 1 Reloaded is bringing holiday chaos with new content, updates, and more![/p]
[h2]DMZ[/h2][list][*]PVE OPTION: Based on our recent in-game survey, we're adding a dedicated PvE playlist.[/list]
[h2]WEAPONS[/h2][list]
[*]MCW 6.8: Damage reduced from 38 to 34 at close range.
[*]Kastov 762: Recoil increased by 10%.
[*]Fixed an issue where the Riot Shield could block explosives through walls.
[/list][h2]STORE[/h2][list][*]Check out the new Holiday Bundle, available now in the Store![/list]
[h2]GENERAL[/h2][list][*]Stability improvements.[*]New Map: Frostbite Docks joins 6v6 rotation.[/list]`
	got := ExtractHighlights(raw, 3)
	if len(got) != 3 {
		t.Fatalf("want 3 highlights, got %q", got)
	}
	joined := strings.Join(got, " | ")
	for _, must := range []string{"Damage reduced from 38 to 34", "Recoil increased by 10%"} {
		if !strings.Contains(joined, must) {
			t.Fatalf("missing %q in %q", must, joined)
		}
	}
	for _, bad := range []string{"holiday chaos", "Holiday Bundle", "Stability improvements"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("marketing/generic line kept: %q", joined)
		}
	}
	if ExtractHighlights("Join us for a celebration stream this weekend! Tune in!", 3) != nil {
		t.Fatal("pure PR has no highlights")
	}
}

func TestHighlightsFromArticleProse(t *testing.T) {
	// A typical press/meta article body (content:encoded): prose, no lists.
	raw := `<p>If you're looking for the best Warzone loadouts this season, you've come to the right place. In this guide we round up everything you need to know.</p>
<p>The MCW 6.8 is now the strongest assault rifle after its recoil was reduced by 12% in the latest patch. Pair it with the Kastov 762 for long range, which still deals 38 damage per shot.</p>
<p>Make sure to follow us on X for more. The Season 1 Reloaded event rewards are available until December 20, so unlock the free camo before it ends.</p>`
	got := ExtractHighlights(raw, 3)
	j := strings.Join(got, " | ")
	if !strings.Contains(j, "MCW 6.8 is now the strongest assault rifle") || !strings.Contains(j, "available until December 20") {
		t.Fatalf("should keep player-relevant sentences: %q", got)
	}
	if strings.Contains(j, "come to the right place") || strings.Contains(j, "follow us") {
		t.Fatalf("filler kept: %q", got)
	}
}

func TestFeedUsesFullContentForHighlights(t *testing.T) {
	rss := `<?xml version="1.0"?><rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel>
<item><title>Warzone meta update</title><link>https://x.example/a</link><guid>a</guid><pubDate>Sat, 05 Dec 2026 13:00:00 -0600</pubDate>
<description>Short teaser.</description>
<content:encoded><![CDATA[<p>Intro text that sets the scene for readers today.</p><ul><li>The Kar98k one-shot range was reduced from 60m to 45m.</li><li>SMG movement speed increased by 5%.</li></ul>]]></content:encoded></item>
</channel></rss>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(rss)) }))
	defer srv.Close()
	ff := NewFeedFetcher(func(string) []Feed { return []Feed{{ID: "x", Name: "X", URL: srv.URL, Kind: "press"}} })
	items, err := ff.Fetch(context.Background(), "k", 0)
	if err != nil || len(items) != 1 {
		t.Fatal(err, items)
	}
	if len(items[0].Highlights) != 2 || !strings.Contains(items[0].Highlights[0], "Kar98k") {
		t.Fatalf("highlights from full content: %q", items[0].Highlights)
	}
}

func TestSharedSiteServesEveryGame(t *testing.T) {
	// Regression: one general site, two games. The second game used to get
	// a 304 and therefore nothing from that site.
	rss := `<?xml version="1.0"?><rss version="2.0"><channel>
<item><title>Warzone Season 1 Reloaded patch notes</title><link>https://n.example/1</link><guid>1</guid><pubDate>Sat, 05 Dec 2026 13:00:00 -0600</pubDate></item>
<item><title>Fortnite live event date confirmed</title><link>https://n.example/2</link><guid>2</guid><pubDate>Sat, 05 Dec 2026 12:00:00 -0600</pubDate></item>
</channel></rss>`
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Write([]byte(rss))
	}))
	defer srv.Close()
	kw := map[string][]string{"cod": {"Call of Duty", "Warzone"}, "fn": {"Fortnite"}}
	ff := NewFeedFetcher(func(k string) []Feed {
		return []Feed{{ID: "site", Name: "Site", URL: srv.URL, Kind: "press", Keywords: kw[k]}}
	})
	a, err := ff.Fetch(context.Background(), "cod", 0)
	if err != nil || len(a) != 1 || a[0].GameKey != "cod" {
		t.Fatalf("cod: %v %+v", err, a)
	}
	b, err := ff.Fetch(context.Background(), "fn", 0)
	if err != nil || len(b) != 1 || b[0].GameKey != "fn" || !strings.Contains(b[0].Title, "Fortnite") {
		t.Fatalf("fortnite must get its story from the same site: %v %+v", err, b)
	}
	if hits != 1 {
		t.Fatalf("one request serves every game within the shared window, hits=%d", hits)
	}
}

func TestRedditListing(t *testing.T) {
	js := `{"data":{"children":[
{"data":{"id":"a1","title":"Dev response: ranked changes coming next week","permalink":"/r/x/comments/a1/","created_utc":1765000000,"score":5400,"num_comments":800,"link_flair_text":"Discussion","author_flair_text":"Riot Games","subreddit":"x","selftext":"We are reducing LP loss by 20% for dodges."}},
{"data":{"id":"a2","title":"When the ult lands perfectly","permalink":"/r/x/comments/a2/","created_utc":1765000000,"score":12000,"num_comments":300,"link_flair_text":"Clip","is_video":true,"domain":"v.redd.it","subreddit":"x"}},
{"data":{"id":"a3","title":"nsfw","permalink":"/r/x/comments/a3/","created_utc":1765000000,"over_18":true,"subreddit":"x"}}]}}`
	var l RedditListing
	if err := json.Unmarshal([]byte(js), &l); err != nil {
		t.Fatal(err)
	}
	items := ParseRedditListing(l, "lol", Feed{Name: "r/x"})
	if len(items) != 2 {
		t.Fatalf("nsfw dropped: %+v", items)
	}
	if !items[0].DevPost || items[0].Engagement != 5400 || items[0].URL != "https://www.reddit.com/r/x/comments/a1/" || len(items[0].Highlights) == 0 {
		t.Fatalf("dev post: %+v", items[0])
	}
	if !items[1].Media || items[1].Flair != "Clip" {
		t.Fatalf("clip: %+v", items[1])
	}
}

func TestImageURLsFromSources(t *testing.T) {
	if got := FirstImage(`[img]{STEAM_CLAN_IMAGE}/123/abc.png[/img] text`); got != SteamClanImage+"/123/abc.png" {
		t.Fatalf("steam clan image: %q", got)
	}
	if got := FirstImage(`<p><img src="https://x.example/pixel.gif"><img src="https://x.example/hero.jpg"></p>`); got != "https://x.example/hero.jpg" {
		t.Fatalf("skip tracking pixels: %q", got)
	}
	rss := `<?xml version="1.0"?><rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel>
<item><title>Season 2 patch notes</title><link>https://x.example/a</link><guid>a</guid><pubDate>Sat, 05 Dec 2026 13:00:00 -0600</pubDate>
<media:thumbnail url="https://x.example/thumb.jpg"/></item>
<item><title>Event guide</title><link>https://x.example/b</link><guid>b</guid><pubDate>Sat, 05 Dec 2026 12:00:00 -0600</pubDate>
<enclosure url="https://x.example/enc.png" type="image/png"/></item></channel></rss>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(rss)) }))
	defer srv.Close()
	ff := NewFeedFetcher(func(string) []Feed { return []Feed{{ID: "x", Name: "X", URL: srv.URL, Kind: "press"}} })
	items, err := ff.Fetch(context.Background(), "k", 0)
	if err != nil || len(items) != 2 || items[0].Image != "https://x.example/thumb.jpg" || items[1].Image != "https://x.example/enc.png" {
		t.Fatalf("%v %+v", err, items)
	}
}

func TestYouTubeFeedViews(t *testing.T) {
	atom := `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/">
<entry><id>yt:video:abc</id><title>NEW Best Warzone Loadout</title><link rel="alternate" href="https://www.youtube.com/watch?v=abc"/>
<author><name>JGOD</name></author><published>2026-12-05T18:00:00+00:00</published>
<media:group><media:thumbnail url="https://i.ytimg.com/vi/abc/hqdefault.jpg"/><media:description>Loadout</media:description>
<media:community><media:statistics views="812345"/></media:community></media:group></entry></feed>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(atom)) }))
	defer srv.Close()
	ff := NewFeedFetcher(func(string) []Feed {
		return []Feed{{ID: "y", Name: "YouTube", URL: srv.URL, Kind: "video", Role: "creator"}}
	})
	items, err := ff.Fetch(context.Background(), "k", 0)
	if err != nil || len(items) != 1 {
		t.Fatal(err, items)
	}
	v := items[0]
	if v.Views != 812345 || v.Channel != "JGOD" || v.Source != "JGOD" || v.Kind != "video" || v.Image == "" {
		t.Fatalf("%+v", v)
	}
}

func TestCommentTLDR(t *testing.T) {
	cs := []RedditComment{
		{Body: "lol", Score: 900},
		{Body: "The trick is that the shield only blocks explosives from the front, so flank it with grenades.", Score: 640},
		{Body: "I agree", Score: 300},
		{Body: "Spam bot comment with a link", Score: 3},
		{Body: "Sticky rules", Score: 5000, Stickied: true},
		{Body: "You can also reset the cooldown by swapping weapons right after the dash ends.", Score: 220},
	}
	got, top := CommentTLDR(cs, 4000)
	if len(got) != 2 || !strings.Contains(got[0], "flank it with grenades") || top != 640 {
		t.Fatalf("%q %d", got, top)
	}
}

func TestOfficialPageReader(t *testing.T) {
	page := `<html><body><nav><a href="/en-us/news/">News</a></nav>
<a href="/en-us/news/game-updates/patch-25-24-notes/" class="card"><div><h2>Patch 25.24 Notes</h2><time datetime="2026-12-02T18:00:00Z">Dec 2</time></div></a>
<a href="/en-us/news/game-updates/patch-25-23-notes/"><span>Patch 25.23 Notes</span></a>
<a href="/en-us/news/game-updates/patch-25-24-notes/">Patch 25.24 Notes</a>
<a href="/en-us/news/esports/worlds-recap/">Worlds recap and highlights</a></body></html>`
	article := `<html><head><meta property="og:image" content="https://cdn.example/patch2524.jpg"><meta property="article:published_time" content="2026-12-02T18:00:00Z"></head>
<body><header>menu</header><article><h2>Champions</h2><ul><li>Ahri Q damage increased from 40 to 50</li><li>Zed W cooldown increased from 18s to 20s</li><li>Fixed a bug where Flash could fail</li></ul></article></body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "patch-25") {
			w.Write([]byte(article))
			return
		}
		w.Write([]byte(page))
	}))
	defer srv.Close()
	fd := Feed{ID: "riot", Name: "Riot", URL: srv.URL + "/en-us/news/game-updates/", Kind: "official", Role: "official", LinkPattern: `^/en-us/news/game-updates/[a-z0-9-]+/?$`}
	ff := NewFeedFetcher(func(string) []Feed { return []Feed{fd} })
	items, err := ff.Fetch(context.Background(), "lol", 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("%v %+v", err, items)
	}
	var p *Item
	for i := range items {
		if strings.Contains(items[i].Title, "25.24") {
			p = &items[i]
		}
	}
	if p == nil || p.Category != CatPatch || p.Image != "https://cdn.example/patch2524.jpg" || len(p.Highlights) < 3 || p.Undated || !p.Official {
		t.Fatalf("enriched patch: %+v", p)
	}
}

func TestExtractLoadout(t *testing.T) {
	html := `<p>The Feng 82 is the best LMG right now.</p><h2>Best Feng 82 loadout</h2><ul>
<li><strong>Muzzle:</strong> VT-7 Spiritfire Suppressor</li><li><strong>Barrel:</strong> 16.5" Feng Long Barrel</li>
<li><strong>Optic:</strong> Slate Reflector</li><li><strong>Underbarrel:</strong> DR-6 Handstop</li><li><strong>Magazine:</strong> 60 Round Mag</li></ul>
<p>Pair it with the following perks.</p>`
	lo := ExtractLoadout("Best Feng 82 loadout in Warzone", html)
	if len(lo) != 5 || lo[0] != (Slot{Name: "Muzzle", Value: "VT-7 Spiritfire Suppressor"}) || lo[4].Value != "60 Round Mag" {
		t.Fatalf("%+v", lo)
	}
	if LoadoutName("Best Feng 82 loadout in Warzone") != "Feng 82" {
		t.Fatal(LoadoutName("Best Feng 82 loadout in Warzone"))
	}
	if ExtractLoadout("Warzone patch notes", html) != nil {
		t.Fatal("only loadout/build articles")
	}
	if ExtractLoadout("Best SMG loadout", "<p>Weapon: X</p>") != nil {
		t.Fatal("a stray line is not a build")
	}
}

func TestEditionScopedFeeds(t *testing.T) {
	rss := `<?xml version="1.0"?><rss version="2.0"><channel>
<item><title>WoW Forever: Ahn'Qiraj opens next week</title><link>https://w.example/1</link><guid>1</guid><pubDate>Sat, 05 Dec 2026 13:00:00 -0600</pubDate></item>
<item><title>Patch 12.2 Mage tuning for Midnight</title><link>https://w.example/2</link><guid>2</guid><pubDate>Sat, 05 Dec 2026 12:00:00 -0600</pubDate></item>
<item><title>World of Warcraft Forever raid tier list</title><link>https://w.example/3</link><guid>3</guid><pubDate>Sat, 05 Dec 2026 11:00:00 -0600</pubDate></item>
</channel></rss>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(rss)) }))
	defer srv.Close()
	run := func(fd Feed) []string {
		ff := NewFeedFetcher(func(string) []Feed { return []Feed{fd} })
		items, _ := ff.Fetch(context.Background(), "k", 0)
		var t []string
		for _, it := range items {
			t = append(t, it.Title)
		}
		return t
	}
	// Dedicated site, WoW Forever: only Forever items.
	if got := run(Feed{ID: "a", Name: "Wowhead", URL: srv.URL, Keywords: []string{"Forever"}}); len(got) != 2 {
		t.Fatalf("forever only: %v", got)
	}
	// Retail: Forever items excluded.
	if got := run(Feed{ID: "b", Name: "Wowhead", URL: srv.URL, Exclude: []string{"Forever"}}); len(got) != 1 || !strings.Contains(got[0], "Midnight") {
		t.Fatalf("retail excludes Forever: %v", got)
	}
	// General site: game AND edition.
	if got := run(Feed{ID: "c", Name: "PC Gamer", URL: srv.URL, Keywords: []string{"World of Warcraft", "WoW"}, Require: []string{"Forever"}}); len(got) != 2 {
		t.Fatalf("general site: %v", got)
	}
}
