package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestAutoRefreshRules (founder, 2026-12-11): per-source intervals for
// automatic refreshes, kept across restarts, staggered per install;
// launches and manual refreshes aren't held back.
func TestAutoRefreshRules(t *testing.T) {
	for _, c := range []struct {
		fd   Feed
		want time.Duration
	}{
		{Feed{URL: "https://www.wowhead.com/news/rss/classic", Kind: "press"}, EveryNews},
		{Feed{URL: "https://www.wowhead.com/guides/rss", Kind: "press"}, EveryMeta},
		{Feed{URL: "https://www.icy-veins.com/wow/rss"}, EveryMeta},
		{Feed{ID: "youtube", Kind: "video", Handle: "Xaryu"}, EveryVideo},
		{Feed{ID: "reddit", Subreddit: "wow"}, EveryVideo},
		{Feed{URL: "https://game8.co/games/x/feed"}, EveryGuides},
		{Feed{URL: "https://news.blizzard.com/en-us/feed", Kind: "official"}, EveryNews},
		{Feed{URL: "https://example.com/patch-notes.rss", Name: "Patch notes"}, EveryPatch},
	} {
		if got := AutoEvery(c.fd); got != c.want {
			t.Fatalf("%s: %v, want %v", c.fd.URL+c.fd.Handle, got, c.want)
		}
	}

	path := filepath.Join(t.TempDir(), "s.json")
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	s := &Schedule{Path: path}
	if !s.Due("feed:x", EveryMeta, now) {
		t.Fatal("never read: due")
	}
	s.Mark("feed:x", now)
	again := &Schedule{Path: path} // AFKed restarted
	if again.Due("feed:x", EveryMeta, now.Add(5*time.Hour)) {
		t.Fatal("a restart must not reset the interval")
	}
	if !again.Due("feed:x", EveryMeta, now.Add(EveryMeta+EveryMeta/10+time.Second)) {
		t.Fatal("due once the interval (and stagger) passed")
	}
	if again.Salt == "" || again.Salt != s.Salt {
		t.Fatal("the stagger salt is per install and kept")
	}
	a, b := &Schedule{Salt: "pc-a"}, &Schedule{Salt: "pc-b"}
	if a.stagger("feed:x", time.Hour) == b.stagger("feed:x", time.Hour) && a.stagger("feed:y", time.Hour) == b.stagger("feed:y", time.Hour) {
		t.Fatal("installs should be staggered")
	}

	// A background read within the interval reuses the cache; a manual
	// (foreground) one still fetches.
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`<rss><channel><item><title>Wowhead news</title><link>https://x/1</link></item></channel></rss>`))
	}))
	defer srv.Close()
	old := DefaultSchedule
	DefaultSchedule = &Schedule{Path: filepath.Join(t.TempDir(), "d.json")}
	defer func() { DefaultSchedule = old }()
	ff := &FeedFetcher{Client: srv.Client()}
	fd := Feed{ID: "t", Name: "T", URL: srv.URL + "/feed"}
	bg := WithBackground(context.Background())
	if _, err := ff.fetchOne(bg, "g", fd); err != nil || hits != 1 {
		t.Fatalf("first background read fetches (%v, %d)", err, hits)
	}
	ff.raw = nil // past the 15-minute share window
	if _, err := ff.fetchOne(bg, "g", fd); err != nil || hits != 1 {
		t.Fatalf("not due: background reuses the cache (%d requests)", hits)
	}
	if _, err := ff.fetchOne(context.Background(), "g", fd); err != nil || hits != 2 {
		t.Fatalf("a manual refresh isn't held back by the automatic interval (%d)", hits)
	}
}

// Founder (2026-12-11): "a big new wow update came out like 10 minutes ago…
// hitting refresh button should scan for you too or any time you launch
// it". A feed read minutes ago (inside the old 15-minute share window) is
// read again by a launch or the refresh button; background checks still
// reuse it; a site asking AFKed to wait is always respected. Patch notes
// and official news are checked every 30 minutes in the background.
func TestPlayerRefreshReadsAgain(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`<rss><channel><item><title>Patch notes</title><link>https://x/1</link></item></channel></rss>`))
	}))
	defer srv.Close()
	old := DefaultSchedule
	DefaultSchedule = &Schedule{Path: filepath.Join(t.TempDir(), "d.json")}
	defer func() { DefaultSchedule = old }()
	ff := &FeedFetcher{Client: srv.Client()}
	fd := Feed{ID: "t", Name: "T", URL: srv.URL + "/feed"}
	if _, err := ff.fetchOne(context.Background(), "g", fd); err != nil || hits != 1 {
		t.Fatalf("launch reads (%v, %d)", err, hits)
	}
	// Ten minutes later (inside the old 15-minute window).
	ff.raw[fd.URL] = rawFeed{at: time.Now().Add(-10 * time.Minute), items: ff.raw[fd.URL].items}
	if _, err := ff.fetchOne(context.Background(), "g", fd); err != nil || hits != 2 {
		t.Fatalf("the refresh button reads the site again (%d requests)", hits)
	}
	if !reuseCached(false, 5*time.Second, false, false) {
		t.Fatal("within one refresh, a shared feed is read once")
	}
	if !reuseCached(true, 10*time.Minute, false, false) || reuseCached(false, 10*time.Minute, true, false) {
		t.Fatal("background reuses within the window; the player's refresh doesn't")
	}
	if !reuseCached(false, time.Hour, false, true) {
		t.Fatal("a site asking AFKed to wait is always respected")
	}
	if EveryPatch > 30*time.Minute || EveryNews > 30*time.Minute {
		t.Fatal("patch notes and official news every 30 minutes")
	}
}

// TestRefusedAccessSuspends: a 403 leaves that address alone instead of
// retrying; a site refusing three different addresses is left alone
// altogether. One refused address never blocks its site (founder,
// 2026-12-14: one Steam app's 403 cut every game's Steam news for a week).
func TestRefusedAccessSuspends(t *testing.T) {
	old := DefaultSchedule
	DefaultSchedule = &Schedule{}
	defer func() { DefaultSchedule = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer srv.Close()
	p := &Polite{}
	c := &http.Client{Transport: p}
	get := func(path string) {
		if resp, err := c.Get(srv.URL + path); err == nil {
			resp.Body.Close()
		}
	}
	later := time.Now().Add(6 * 24 * time.Hour)
	get("/news?appid=1240410")
	if !p.Cooling(srv.URL + "/news?appid=1240410") {
		t.Fatal("the refused address is retried")
	}
	if p.Cooling(srv.URL+"/news?appid=2399830") || DefaultSchedule.Denied(hostOf(srv.URL), later) {
		t.Fatal("one refused address blocked the whole site")
	}
	get("/news?appid=2")
	get("/news?appid=3")
	if !p.Cooling(srv.URL+"/news?appid=4") || !DefaultSchedule.Denied(hostOf(srv.URL), later) {
		t.Fatal("a site refusing three addresses: leave it alone")
	}
}

// TestOldSiteDenialsCleared: site-wide denials saved before v0.86 (one
// refused address was enough) are cleared once.
func TestOldSiteDenialsCleared(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/refresh-schedule.json"
	os.WriteFile(path, []byte(`{"salt":"x","last":{},"deny":{"api.steampowered.com":"2099-01-01T00:00:00Z"}}`), 0o644)
	s := &Schedule{Path: path}
	if s.Denied("api.steampowered.com", time.Now()) {
		t.Fatal("an old one-address denial still blocks Steam")
	}
	s.Deny("www.example.com", time.Now().Add(time.Hour))
	s2 := &Schedule{Path: path}
	if !s2.Denied("www.example.com", time.Now()) {
		t.Fatal("a new denial isn't kept")
	}
}

// TestFavoriteCreatorFeeds: a favorite creator's channel is read for the
// active game, filtered to it; addresses parse from @handles and URLs.
func TestFavoriteCreatorFeeds(t *testing.T) {
	for in, want := range map[string]CreatorRef{
		"@Xaryu":                              {Handle: "Xaryu", Name: "Xaryu"},
		"https://www.youtube.com/@MrGM":       {Handle: "MrGM", Name: "MrGM"},
		"youtube.com/channel/UC123abc/videos": {ChannelID: "UC123abc", Name: "UC123abc"},
	} {
		if got, ok := CreatorRefFromURL(in); !ok || got != want {
			t.Fatalf("%s: %+v %v", in, got, ok)
		}
	}
	for _, bad := range []string{"Xaryu", "@", "https://twitch.tv/xaryu", "@two words"} {
		if _, ok := CreatorRefFromURL(bad); ok {
			t.Fatalf("%q should not parse", bad)
		}
	}
}

// Founder (2026-12-11): a hotfix article filed as news kept only 4 lines,
// cutting changes off. Any change-list headline keeps up to 10 lines.
func TestChangeListsKeepAllChanges(t *testing.T) {
	for _, c := range []struct {
		cat   Category
		title string
		want  int
	}{
		{CatNews, "Mage and Priest Shields Buffed in Latest Hotfixes for WoW: Forever", 10},
		{CatNews, "Valorant 9.04 balance changes: Jett nerfed, Sova buffed", 10},
		{CatNews, "Weapon adjustments coming to Warzone next week", 10},
		{CatPatch, "Patch 3.2", 10},
		{CatNews, "Blizzard announces new cinematic", 4},
	} {
		if got := HighlightLimit(c.cat, c.title); got != c.want {
			t.Fatalf("%q: %d lines, want %d", c.title, got, c.want)
		}
	}
}

// TestSessionFetchBudget (v0.71 P0.6, §2C.6): over a 3 h session checked
// every 10 min, a source is read at most 6 times, and an unchanged one
// backs off (×2 per unchanged read, up to 4×) with no re-read inside its
// window; a change resets it.
func TestSessionFetchBudget(t *testing.T) {
	s := &Schedule{Salt: "x"}
	t0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		changes bool
		max     int
	}{{"changing", true, 6}, {"unchanged", false, 3}} {
		key := "feed:https://example.com/" + tc.name
		reads, h := 0, uint64(1)
		var last time.Time
		var window time.Duration
		for m := 0; m <= 180; m += 10 {
			now := t0.Add(time.Duration(m) * time.Minute)
			if !s.Due(key, EveryNews, now) {
				continue
			}
			if !last.IsZero() && now.Sub(last) < window {
				t.Fatalf("%s: re-read inside the backoff window", tc.name)
			}
			reads++
			if tc.changes {
				h++
			}
			s.MarkContent(key, now, h, false)
			s.mu.Lock()
			window = s.everyLocked(key, EveryNews)
			s.mu.Unlock()
			last = now
		}
		if reads > tc.max {
			t.Errorf("%s: %d reads in 3 h, want ≤ %d", tc.name, reads, tc.max)
		}
	}
	// 304s count as unchanged; the cap is 4×; a change resets.
	k := "steam:730"
	for i := 0; i < 5; i++ {
		s.MarkContent(k, t0, 0, true)
	}
	s.mu.Lock()
	if got := s.everyLocked(k, EveryNews); got != 4*EveryNews {
		t.Errorf("backoff %v, want 4×", got)
	}
	s.mu.Unlock()
	s.MarkContent(k, t0, 99, false)
	s.mu.Lock()
	if got := s.everyLocked(k, EveryNews); got != EveryNews {
		t.Errorf("after a change %v", got)
	}
	s.mu.Unlock()
}
