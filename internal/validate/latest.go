package validate

// Latest official update per catalog game, for AFKed.ai's game pages (SEO
// tracker #15). Built weekly in CI from AFKed's own pipeline: the newest
// official patch and at most 3 of its concrete changes, each ≤200 chars,
// credited and linked (text rule). Games without an official patch in the
// last 60 days get no block (never stale "latest" claims).

import (
	"context"
	"sync"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// LatestUpdate is one game's block.
type LatestUpdate struct {
	Game   string    `json:"game"`
	Title  string    `json:"title"`
	Date   time.Time `json:"date"`
	Facts  []string  `json:"facts,omitempty"`
	Source string    `json:"source"`
	URL    string    `json:"url"`
}

// LatestWindow: older patches aren't shown as "latest".
const LatestWindow = 60 * 24 * time.Hour

// Latest builds the blocks for every catalog game (one shared fetcher, so
// shared press feeds are downloaded once).
func Latest(ctx context.Context, cat *catalog.Catalog, now time.Time) map[string]LatestUpdate {
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	steam := sources.NewSteamNews()
	steam.NewsApp = cat.NewsAppFor
	out := map[string]LatestUpdate{}
	for i := range cat.Games {
		g := &cat.Games[i]
		var mu sync.Mutex
		var all []sources.Item
		var wg sync.WaitGroup
		sem := make(chan struct{}, 6)
		for _, fd := range feeds.FeedsFor(g.ID) {
			if fd.Subreddit != "" {
				continue // Reddit: link-out only
			}
			wg.Add(1)
			go func(fd sources.Feed) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				c, cancel := context.WithTimeout(ctx, 20*time.Second)
				items, err := feeds.FetchFeed(c, g.ID, fd)
				cancel()
				if err == nil {
					mu.Lock()
					all = append(all, items...)
					mu.Unlock()
				}
			}(fd)
		}
		wg.Wait()
		if g.SteamAppID != 0 {
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			if items, err := steam.Fetch(c, g.ID, g.SteamAppID); err == nil {
				all = append(all, items...)
			}
			cancel()
		}
		b := BuildFor(cat, g, g.ID, g.Name, all, now)
		p := b.LatestPatch
		if p == nil || now.Sub(p.Published) > LatestWindow || p.URL == "" {
			continue
		}
		u := LatestUpdate{Game: g.Name, Title: clip(p.Title, 120), Date: p.Published, Source: p.Source, URL: p.URL}
		for _, f := range p.Facts {
			if len(u.Facts) == 3 {
				break
			}
			if t := clip(f.Text, 200); t != "" {
				u.Facts = append(u.Facts, t)
			}
		}
		out[g.ID] = u
	}
	return out
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
