// Command afkedge builds AFKed's $0 static edge (v0.71 PR-6c, ADR 0029):
// it reads every catalog game's sources once, server-side, and writes one
// JSON file per game plus a manifest, ready for Cloudflare Pages. Run by
// .github/workflows/edge.yml every 2 hours.
//
//	go run ./cmd/afkedge -out edge-out [-games steam-730,bnet-wow@forever] [-prev https://afked-api.pages.dev/v1]
//
// The files carry what the app itself may show (the text rule: at most
// three short sentences of a source's own words, always linked), never
// Reddit content, and Blizzard-sourced items for at most 30 days.
//
// Serving a source from AFKed's own host is redistribution (COST-REGISTRY:
// licensing blocker). Until the founder confirms the terms per source, the
// edge carries only official items: Steam News (Steam Web API terms) and
// publishers' own feeds and channels. Press sites stay direct-from-PC.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

func main() {
	out := flag.String("out", "edge-out", "output folder (the Pages site root)")
	only := flag.String("games", "", "comma-separated game keys (default: every catalog game and edition)")
	limit := flag.Duration("limit", 40*time.Minute, "overall time limit")
	flag.Parse()
	cat, err := catalog.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *limit)
	defer cancel()
	now := time.Now().UTC()
	keys := Keys(cat)
	if *only != "" {
		keys = strings.Split(*only, ",")
	}
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	steam := sources.NewSteamNews()
	steam.NewsApp = cat.NewsAppFor
	man := sources.EdgeManifest{GeneratedAt: now, Games: map[string]sources.EdgeGameEntry{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, key := range keys {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			g, n := gather(ctx, cat, feeds, steam, key, now)
			if len(g.Items) == 0 {
				return // nothing read: no file (the app reads the sources itself)
			}
			b, _ := json.Marshal(g)
			sum := sha256.Sum256(b)
			if err := write(filepath.Join(*out, "v1", "games", key+".json"), b); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			mu.Lock()
			man.Games[key] = sources.EdgeGameEntry{ETag: hex.EncodeToString(sum[:8]), GeneratedAt: now, Items: len(g.Items)}
			mu.Unlock()
			fmt.Printf("%-28s %3d sources %4d items\n", key, n, len(g.Items))
		}(key)
	}
	wg.Wait()
	mb, _ := json.MarshalIndent(man, "", " ")
	if err := write(filepath.Join(*out, "v1", "manifest.json"), mb); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Cache rules for the CDN (§2C.7): games 5 min + revalidate, manifest 1 min.
	headers := "/v1/games/*\n  Cache-Control: public, max-age=300, stale-while-revalidate=900, stale-if-error=86400\n  Access-Control-Allow-Origin: *\n" +
		"/v1/manifest.json\n  Cache-Control: public, max-age=60, stale-while-revalidate=300\n"
	if err := write(filepath.Join(*out, "_headers"), []byte(headers)); err != nil {
		os.Exit(1)
	}
	fmt.Printf("%d of %d games written\n", len(man.Games), len(keys))
}

// Keys: every catalog game key and edition key, canonical, once.
func Keys(cat *catalog.Catalog) []string {
	seen := map[string]bool{}
	var out []string
	for i := range cat.Games {
		g := &cat.Games[i]
		ks := []string{cat.KeyOf(g)}
		for _, ed := range g.Editions {
			ks = append(ks, cat.KeyOf(g)+"@"+ed.ID)
		}
		for _, k := range ks {
			k = cat.Canonical(k)
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	sort.Strings(out)
	return out
}

func gather(ctx context.Context, cat *catalog.Catalog, feeds *sources.FeedFetcher, steam *sources.SteamNews, key string, now time.Time) (sources.EdgeGame, int) {
	g := sources.EdgeGame{Key: key, GeneratedAt: now, TTLSeconds: 7200}
	var all []sources.Item
	n := 0
	for _, fd := range feeds.FeedsFor(key) {
		if fd.Subreddit != "" || strings.Contains(strings.ToLower(fd.URL), "reddit.com") {
			continue // Reddit: link-out only
		}
		c, cancel := context.WithTimeout(ctx, 20*time.Second)
		items, err := feeds.FetchFeed(c, key, fd)
		cancel()
		if err == nil {
			n++
			all = append(all, items...)
		}
	}
	if cg := cat.LookupKey(key); cg != nil && cg.SteamAppID != 0 {
		c, cancel := context.WithTimeout(ctx, 20*time.Second)
		if items, err := steam.Fetch(c, key, cg.SteamAppID); err == nil {
			n++
			all = append(all, items...)
		}
		cancel()
	}
	g.Sources, g.Items = n, Clean(all, now)
	return g, n
}

// Clean applies the edge's publishing rules to what was read.
func Clean(items []sources.Item, now time.Time) []sources.Item {
	var out []sources.Item
	seen := map[string]bool{}
	for _, it := range items {
		host := strings.ToLower(it.URL)
		if strings.Contains(host, "reddit.com") || seen[it.URL+"|"+it.Title] {
			continue
		}
		if it.Kind != "official" && it.Role != "official" && it.Role != "dev" {
			continue // press and community: redistribution not confirmed
		}
		blizzard := strings.Contains(host, "blizzard.com") || strings.Contains(host, "worldofwarcraft.com")
		if blizzard && now.Sub(it.Published) > 30*24*time.Hour {
			continue // Blizzard's terms: their data kept 30 days at most
		}
		seen[it.URL+"|"+it.Title] = true
		it.Summary = sources.Excerpt(it.Summary) // the text rule
		it.TLDR, it.TLDRVotes = nil, 0           // discussion text stays with its site
		out = append(out, it)
	}
	return out
}

func write(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}
