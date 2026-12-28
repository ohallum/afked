package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.9-RC2 (third build in a row for GTA V's Watch): the video job
// dropped HAMID-T GAMING's Bangla roleplay video, but a player who upgraded
// in place still saw it, because news-steam-271590.json kept every video an
// earlier data file had listed. A player with an old cache must see what a
// fresh install sees, on every game: GTA V, Fortnite and Rust here, through
// a cache read and through a refresh that writes the cache back.
func TestDroppedVideosLeaveAnExistingCache(t *testing.T) {
	games := []string{"steam-271590", "epic-fortnite", "steam-252490"}
	now := t0
	file := sources.TopVideoFile{}
	video := func(id, via string) sources.TopVideo {
		return sources.TopVideo{ID: id, Title: "Video " + id, Channel: "Some creator", Via: via, Published: now.Add(-48 * time.Hour)}
	}
	for _, g := range games {
		// Today's file: the kept search video and the kept creator video,
		// not the dropped one.
		file[g] = sources.TopVideoSet{Updated: now, Videos: []sources.TopVideo{video("kept"+g, "search"), video("creator"+g, "")}}
	}
	b, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeFetcher{}
	a, _, _, _ := newApp(t, f)
	a.TopVideoData = func() []byte { return b }
	a.FetchTimeout = 10 * time.Second
	for _, g := range games {
		// The cache an upgrading player has: yesterday's videos, including
		// the one the job has since left out, beside news and an RSS video.
		cached := []sources.Item{
			{ID: "yts:dropped" + g, Title: "Franklin Cartel Boss | SHINCHAN and CHOP", Source: "HAMID-T GAMING", Category: sources.CatVideo, Published: now.Add(-8 * 24 * time.Hour)},
			{ID: "yts:kept" + g, Title: "Video kept" + g, Category: sources.CatVideo, Published: now.Add(-48 * time.Hour)},
			{ID: "yt:creator" + g, Title: "Video creator" + g, Category: sources.CatVideo, Published: now.Add(-48 * time.Hour)},
			{ID: "steam-news-1" + g, Title: "Patch notes", Category: sources.CatPatch, Published: now.Add(-24 * time.Hour)},
			{ID: "https://www.youtube.com/watch?v=rss" + g, Title: "Official trailer", Category: sources.CatVideo, Published: now.Add(-72 * time.Hour)},
		}
		if err := a.Store.SaveNews(g, store.CachedNews{FetchedAt: now.Add(-time.Hour), Items: cached}); err != nil {
			t.Fatal(err)
		}
	}
	ids := func(c *store.CachedNews) map[string]bool {
		m := map[string]bool{}
		if c != nil {
			for _, it := range c.Items {
				m[it.ID] = true
			}
		}
		return m
	}
	for _, g := range games {
		got := ids(a.loadNews(g))
		if got["yts:dropped"+g] {
			t.Errorf("%s: a cache read still has the dropped video", g)
		}
		for _, want := range []string{"yts:kept" + g, "yt:creator" + g, "steam-news-1" + g, "https://www.youtube.com/watch?v=rss" + g} {
			if !got[want] {
				t.Errorf("%s: a cache read lost %s", g, want)
			}
		}
		// A refresh writes the cleaned list back: the file on disk is clean.
		if _, err := a.refresh(context.Background(), g, 271590); err != nil {
			t.Fatal(err)
		}
		if ids(a.Store.LoadNews(g))["yts:dropped"+g] {
			t.Errorf("%s: the cache on disk still has the dropped video after a refresh", g)
		}
	}
	// No data file (offline, or not fetched yet): the cache is left alone.
	a.TopVideoData = func() []byte { return nil }
	if err := a.Store.SaveNews("steam-271590", store.CachedNews{FetchedAt: now, Items: []sources.Item{{ID: "yts:x", Title: "x", Category: sources.CatVideo, Published: now}}}); err != nil {
		t.Fatal(err)
	}
	if !ids(a.loadNews("steam-271590"))["yts:x"] {
		t.Error("with no data file, a cached video was removed")
	}
}
