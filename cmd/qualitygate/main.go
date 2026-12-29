// Command qualitygate runs docs/LEARNED_RULES.md's rules on every catalog
// game's real briefing (founder, 2026-12-15: "Before shipping, run an eval
// of the rubric checks on every game in the catalog. Ship only when it
// passes, and include the eval output with the release").
//
//	go run ./cmd/qualitygate -cache DIR          # replay a player's cache
//	go run ./cmd/qualitygate -live               # fetch every game (CI)
//
// It writes report.md and report.json to -out and compares each rule's
// count with -baseline: a rule may only stay level or improve, and the
// rules marked zero in the baseline must stay at zero. -update writes the
// new counts as the baseline (only when they're no worse).
package main

import (
	"afked/internal/store"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
	"afked/internal/quality"
	"afked/internal/sources"
	"afked/internal/validate"
)

// Baseline: the most findings each rule may have (the gate only ratchets
// down), and the ranked games reported first.
type Baseline struct {
	Updated string         `json:"updated"`
	Max     map[string]int `json:"max"`
	Zero    []string       `json:"zero"` // rules that must stay at 0
	Note    string         `json:"note,omitempty"`
}

func main() {
	cache := flag.String("cache", "", "replay news-*.json files in this folder")
	live := flag.Bool("live", false, "fetch every catalog game's sources")
	only := flag.String("games", "", "comma-separated keys (default: every game in the cache / catalog)")
	out := flag.String("out", "docs/quality", "where report.md / report.json go")
	basePath := flag.String("baseline", "docs/quality/baseline.json", "per-rule maximums")
	update := flag.Bool("update", false, "lower the baseline to these counts")
	top := flag.String("top", "docs/quality/top30.txt", "ranked games (listed first in the report)")
	statePath := flag.String("state", "", "a player's state.json: replay what they've seen and when they played (with -cache)")
	flag.Parse()

	cat, err := catalog.Load()
	if err != nil {
		fail("catalog: %v", err)
	}
	var player *store.State
	if *statePath != "" {
		bs, err := os.ReadFile(*statePath)
		if err != nil {
			fail("state: %v", err)
		}
		player = &store.State{}
		if err := json.Unmarshal(bs, player); err != nil {
			fail("state: %v", err)
		}
	}
	var results []quality.Result
	keys := gameKeys(cat, *cache, *only)
	for _, key := range keys {
		g := cat.LookupKey(cat.Canonical(key))
		if g == nil {
			continue
		}
		name := cat.NameFor(key)
		switch {
		case *live:
			now := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			b, items, err := validate.Live(ctx, cat, key, now)
			cancel()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", key, err)
				continue
			}
			r := quality.Check(cat, key, b, now)
			r.Findings = append(r.Findings, stable(cat, g, key, name, items, now)...)
			results = append(results, r)
		default:
			items, at, ok := readCache(*cache, key)
			if !ok {
				continue
			}
			now := at.Add(10 * time.Minute)
			items = sources.Relevant(cat, key, "", nil, items)
			var gs *store.GameState
			if player != nil {
				gs = player.Games[key]
			}
			b := validate.BuildForState(cat, g, key, name, items, now, gs)
			r := quality.Check(cat, key, b, now)
			r.Findings = append(r.Findings, stable(cat, g, key, name, items, now)...)
			results = append(results, r)
		}
	}
	if len(results) == 0 {
		fail("no games checked")
	}
	if fs := quality.CatalogFindings(cat); len(fs) > 0 {
		results = append(results, quality.Result{Key: "catalog", Name: "Catalog", Findings: fs})
	}
	rank := readTop(*top)
	sort.SliceStable(results, func(i, j int) bool { return rankOf(rank, results[i].Key) < rankOf(rank, results[j].Key) })

	counts := map[string]int{}
	gamesWith := map[string]map[string]bool{}
	for _, r := range results {
		for _, f := range r.Findings {
			counts[f.Rule]++
			if gamesWith[f.Rule] == nil {
				gamesWith[f.Rule] = map[string]bool{}
			}
			gamesWith[f.Rule][r.Key] = true
		}
	}
	base := readBaseline(*basePath)
	var broke []string
	for _, rule := range quality.Rules {
		n, max := counts[rule.ID], base.Max[rule.ID]
		_, known := base.Max[rule.ID]
		switch {
		case contains(base.Zero, rule.ID) && n > 0:
			broke = append(broke, fmt.Sprintf("%s: %d (must be 0)", rule.ID, n))
		case known && n > max:
			broke = append(broke, fmt.Sprintf("%s: %d (baseline %d)", rule.ID, n, max))
		}
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail("%v", err)
	}
	js, _ := json.MarshalIndent(map[string]any{"checked": len(results), "counts": counts, "results": results}, "", "  ")
	_ = os.WriteFile(filepath.Join(*out, "report.json"), js, 0o644)
	_ = os.WriteFile(filepath.Join(*out, "report.md"), []byte(markdown(results, counts, gamesWith, base, broke, rank)), 0o644)

	fmt.Printf("checked %d games\n", len(results))
	for _, rule := range quality.Rules {
		fmt.Printf("  %-24s %4d findings on %3d games (baseline %d)\n", rule.ID, counts[rule.ID], len(gamesWith[rule.ID]), base.Max[rule.ID])
	}
	if *update {
		if len(broke) > 0 {
			fail("not updating the baseline: %s", strings.Join(broke, "; "))
		}
		base.Updated = time.Now().Format("2006-01-02")
		if base.Max == nil {
			base.Max = map[string]int{}
		}
		for _, rule := range quality.Rules {
			base.Max[rule.ID] = counts[rule.ID]
		}
		js, _ := json.MarshalIndent(base, "", "  ")
		_ = os.WriteFile(*basePath, append(js, '\n'), 0o644)
		fmt.Println("baseline updated")
	}
	if len(broke) > 0 {
		// The findings behind each broken rule, in the log itself (CI's
		// report artifact isn't always reachable).
		for _, r := range results {
			for _, f := range r.Findings {
				for _, b := range broke {
					if strings.HasPrefix(b, f.Rule+":") {
						fmt.Fprintf(os.Stderr, "  %s  %s: %s\n", f.Rule, r.Name, f.Detail)
					}
				}
			}
		}
		fail("QUALITY GATE FAILED: %s", strings.Join(broke, "; "))
	}
	fmt.Println("QUALITY GATE PASSED")
}

func markdown(results []quality.Result, counts map[string]int, gamesWith map[string]map[string]bool, base Baseline, broke []string, rank map[string]int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AFKed quality gate\n\nChecked %d games. Rules: docs/LEARNED_RULES.md.\n\n", len(results))
	if len(broke) > 0 {
		fmt.Fprintf(&b, "**FAILED:** %s\n\n", strings.Join(broke, "; "))
	} else {
		b.WriteString("**PASSED** (no rule worse than the baseline).\n\n")
	}
	b.WriteString("| Rule | What it checks | Findings | Games | Baseline |\n|---|---|---|---|---|\n")
	for _, r := range quality.Rules {
		fmt.Fprintf(&b, "| %s | %s | %d | %d | %d |\n", r.ID, r.What, counts[r.ID], len(gamesWith[r.ID]), base.Max[r.ID])
	}
	b.WriteString("\n## By game\n\n")
	for _, r := range results {
		tag := ""
		if n, ok := rank[r.Key]; ok {
			tag = fmt.Sprintf(" (top-30 #%d)", n)
		}
		fmt.Fprintf(&b, "### %s%s: %d findings\n\n", r.Name, tag, len(r.Findings))
		fmt.Fprintf(&b, "Tabs: %s. Card: %s.\n\n", strings.Join(r.Tabs, ", "), list(r.Card))
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "- `%s` %s\n", f.Rule, f.Detail)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// stable: R21, the same items built with and without three new videos.
func stable(cat *catalog.Catalog, g *catalog.Game, key, name string, items []sources.Item, now time.Time) []quality.Finding {
	before := validate.BuildForState(cat, g, key, name, items, now, nil)
	after := validate.BuildForState(cat, g, key, name, append(append([]sources.Item{}, items...), quality.NewVideos(name, now)...), now, nil)
	return quality.Stable(key, before, after, now)
}

func list(s []string) string {
	if len(s) == 0 {
		return "(hidden)"
	}
	q := make([]string, len(s))
	for i, x := range s {
		q[i] = fmt.Sprintf("%q", x)
	}
	return strings.Join(q, " / ")
}

var reCacheName = regexp.MustCompile(`^news-(.+)\.json$`)

// gameKeys: the games to check. A cache file's name is the game key with
// unsafe characters as "_" (bnet-wow@classic → news-bnet-wow_classic.json).
func gameKeys(cat *catalog.Catalog, cache, only string) []string {
	if only != "" {
		return strings.Split(only, ",")
	}
	all := map[string]string{} // safe file key → real key
	for i := range cat.Games {
		g := &cat.Games[i]
		if !g.OnPC() {
			continue // R27: not in the playable PC catalog
		}
		k := cat.KeyOf(g)
		all[safe(k)] = k
		for _, ed := range g.Editions {
			all[safe(k+"@"+ed.ID)] = k + "@" + ed.ID
		}
	}
	var keys []string
	if cache == "" {
		for _, k := range all {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return keys
	}
	ents, _ := os.ReadDir(cache)
	for _, e := range ents {
		if m := reCacheName.FindStringSubmatch(e.Name()); m != nil {
			if k, ok := all[m[1]]; ok {
				keys = append(keys, k)
			}
		}
	}
	return keys
}

var reUnsafe = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func safe(k string) string { return reUnsafe.ReplaceAllString(k, "_") }

func readCache(dir, key string) ([]sources.Item, time.Time, bool) {
	var c struct {
		Items     []sources.Item
		FetchedAt time.Time
	}
	bs, err := os.ReadFile(filepath.Join(dir, "news-"+safe(key)+".json"))
	if err != nil || json.Unmarshal(bs, &c) != nil || len(c.Items) == 0 {
		return nil, time.Time{}, false
	}
	return c.Items, c.FetchedAt, true
}

func readTop(p string) map[string]int {
	out := map[string]int{}
	bs, _ := os.ReadFile(p)
	n := 0
	for _, ln := range strings.Split(string(bs), "\n") {
		ln = strings.TrimSpace(strings.SplitN(ln, "#", 2)[0])
		if ln == "" {
			continue
		}
		n++
		out[ln] = n
	}
	return out
}

func rankOf(r map[string]int, k string) int {
	if n, ok := r[k]; ok {
		return n
	}
	return 1000
}

func readBaseline(p string) Baseline {
	var b Baseline
	bs, err := os.ReadFile(p)
	if err == nil {
		_ = json.Unmarshal(bs, &b)
	}
	return b
}

func contains(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}
