package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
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

// TestRefusedAccessSuspends: a 403 suspends automatic retrieval from that
// site instead of retrying.
func TestRefusedAccessSuspends(t *testing.T) {
	old := DefaultSchedule
	DefaultSchedule = &Schedule{}
	defer func() { DefaultSchedule = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer srv.Close()
	p := &Polite{}
	c := &http.Client{Transport: p}
	resp, err := c.Get(srv.URL + "/feed")
	if err == nil {
		resp.Body.Close()
	}
	if !p.Cooling(srv.URL+"/feed") || !DefaultSchedule.Denied(hostOf(srv.URL), time.Now().Add(6*24*time.Hour)) {
		t.Fatal("refused automated access: leave the site alone")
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
