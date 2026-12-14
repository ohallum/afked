// Command afked-audit checks briefings against the intelligence rules
// (docs/INTEL-RULES.md, briefing.Audit) for every game in an AFKed cache
// folder (the app's %LOCALAPPDATA%\AFKed\cache, or a copy). Nothing is
// fetched: it reads the saved news exactly as the app would show it.
//
//	go run ./cmd/afked-audit -cache path/to/cache [-v] [-dump dir]
//
// -dump writes every tab of every game, rendered as the app lays it out,
// to dir/<game>.txt (what a player reads; audit 2026-12-14 rule 9: check
// every surface, not only the catch-up).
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
	"afked/internal/layout"
	"afked/internal/store"
	"afked/internal/validate"
)

func main() {
	dir := flag.String("cache", "", "AFKed cache folder (news-*.json)")
	verbose := flag.Bool("v", false, "print each game's catch-up too")
	quality := flag.Bool("q", true, "the quality benchmark: findings and a 0–100 score per game")
	dump := flag.String("dump", "", "write every tab's rendered text to this folder")
	flag.Parse()
	cat, err := catalog.Load()
	if err != nil {
		fail(err)
	}
	files, _ := filepath.Glob(filepath.Join(*dir, "news-*.json"))
	sort.Strings(files)
	total, games := 0, 0
	var scores []float64
	type scored struct {
		name  string
		score float64
		n     int
	}
	var table []scored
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
		if *dump != "" {
			writeDump(*dump, key, br, now)
		}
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
		if *quality {
			q := briefing.Quality(br, now)
			fmt.Printf("   quality %.0f/100 · primary topics %d/%d · %d finding(s)\n", q.Score, q.PrimaryPopulated, q.PrimaryTopics, len(q.Findings))
			for _, f := range q.Findings {
				fmt.Println("   · " + f.String())
			}
			scores = append(scores, q.Score)
			table = append(table, scored{cat.NameFor(key), q.Score, len(q.Findings)})
		}
	}
	fmt.Printf("\n%d game(s), %d issue(s)\n", games, total)
	if len(scores) > 0 {
		// The benchmark summary: weakest first (what to fix next).
		sum := 0.0
		for _, s := range scores {
			sum += s
		}
		sort.SliceStable(table, func(i, j int) bool { return table[i].score < table[j].score })
		fmt.Printf("quality benchmark: average %.1f/100 over %d games (automated; not the founder's hand scores)\n", sum/float64(len(scores)), len(scores))
		for i, t := range table {
			if i == 10 {
				break
			}
			fmt.Printf("  %5.0f  %s (%d)\n", t.score, t.name, t.n)
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// writeDump renders every tab of a game's briefing and writes its text.
func writeDump(dir, key string, b briefing.Briefing, now time.Time) {
	_ = os.MkdirAll(dir, 0o755)
	var sb strings.Builder
	for _, t := range layout.GameTabs(b) {
		fmt.Fprintf(&sb, "\n===== %s =====\n", t.Label)
		L := layout.Build(b, layout.UIState{Tab: t.ID}, layout.ApproxMeasurer{}, 560, 40000, now)
		for _, op := range append(append([]layout.Op{}, L.Header...), L.Content...) {
			if op.Kind == layout.OpText && strings.TrimSpace(op.Text) != "" {
				sb.WriteString(op.Text + "\n")
			}
		}
	}
	// Story View for every story (audit 2026-12-14 §4: "open a story and
	// check the 9 rules there").
	for i := range b.Stories {
		fmt.Fprintf(&sb, "\n===== Story %d =====\n", i+1)
		L := layout.Build(b, layout.UIState{Reader: i + 1}, layout.ApproxMeasurer{}, 560, 40000, now)
		for _, op := range append(append(append([]layout.Op{}, L.Header...), L.Content...), L.Top...) {
			if op.Kind == layout.OpText && strings.TrimSpace(op.Text) != "" {
				sb.WriteString(op.Text + "\n")
			}
		}
	}
	name := strings.NewReplacer("@", "_", "/", "_").Replace(key)
	_ = os.WriteFile(filepath.Join(dir, name+".txt"), []byte(sb.String()), 0o644)
}
