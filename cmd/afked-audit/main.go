// Command afked-audit checks briefings against the intelligence rules
// (docs/INTEL-RULES.md, briefing.Audit) for every game in an AFKed cache
// folder (the app's %LOCALAPPDATA%\AFKed\cache, or a copy). Nothing is
// fetched: it reads the saved news exactly as the app would show it.
//
//	go run ./cmd/afked-audit -cache path/to/cache [-v]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/store"
	"afked/internal/validate"
)

func main() {
	dir := flag.String("cache", "", "AFKed cache folder (news-*.json)")
	verbose := flag.Bool("v", false, "print each game's catch-up too")
	flag.Parse()
	cat, err := catalog.Load()
	if err != nil {
		fail(err)
	}
	files, _ := filepath.Glob(filepath.Join(*dir, "news-*.json"))
	sort.Strings(files)
	total, games := 0, 0
	for _, f := range files {
		key := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "news-"), ".json")
		key = strings.Replace(key, "_", "@", 1) // cacheName turns @ into _
		key = cat.Canonical(key)
		g := cat.LookupKey(key)
		if g == nil {
			continue
		}
		var c store.CachedNews
		b, err := os.ReadFile(f)
		if err != nil || json.Unmarshal(b, &c) != nil {
			continue
		}
		now := c.FetchedAt.Add(10 * time.Minute)
		br := validate.BuildFor(cat, g, key, cat.NameFor(key), c.Items, now)
		vs := briefing.Audit(br, now)
		games++
		total += len(vs)
		fmt.Printf("## %s: %d issue(s)\n", cat.NameFor(key), len(vs))
		if *verbose {
			for _, r := range briefing.Compose(br, now).CatchUp {
				fmt.Printf("   · %s\n", r.Text)
			}
		}
		for _, v := range vs {
			fmt.Println("   ✗ " + v.String())
		}
	}
	fmt.Printf("\n%d game(s), %d issue(s)\n", games, total)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
