// Command afked-capture produces genuine marketing material for one game:
// it fetches the game's approved sources live, builds the real briefing
// with the app's own pipeline (validate.Live), renders it with the app's
// layout engine (SVG, the same display list the Windows overlay draws),
// writes a Markdown record of every item with its source link, and checks
// each link's HTTP status. Nothing is invented; Reddit links are link-out
// only and never requested (Founder Cost Mandate).
//
//	go run ./cmd/afked-capture -game bnet-wow@forever -out capture
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/layout"
	"afked/internal/validate"
)

func main() {
	game := flag.String("game", "bnet-wow@forever", "catalog game key")
	out := flag.String("out", "capture", "output folder")
	flag.Parse()
	cat, err := catalog.Load()
	if err != nil {
		fail(err)
	}
	now := time.Now().UTC()
	b, items, err := validate.Live(context.Background(), cat, *game, now)
	if err != nil {
		fail(err)
	}
	dir := filepath.Join(*out, strings.NewReplacer("@", "-", "/", "-").Replace(*game))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	m := layout.ApproxMeasurer{}
	for _, w := range []float64{760, 440} {
		L := layout.Build(b, layout.UIState{}, m, w, 2400, now)
		write(filepath.Join(dir, fmt.Sprintf("overview-%d.svg", int(w))), L.SVG(0))
	}

	type row struct {
		kind, title, source, url string
		when                     time.Time
	}
	var rows []row
	add := func(kind string, s briefing.Story) {
		rows = append(rows, row{kind, s.Title, s.Source, s.URL, s.Published})
	}
	for _, s := range b.Stories {
		add("story/"+string(s.Section), s)
	}
	for _, s := range b.TopVideos {
		add("video", s)
	}
	for _, sec := range []intel.Section{intel.Meta, intel.Guides} {
		for _, s := range b.Library[sec] {
			add("library/"+string(sec), s)
		}
	}
	if b.LatestPatch != nil {
		add("latest-patch", *b.LatestPatch)
	}
	for _, l := range b.Communities {
		rows = append(rows, row{kind: "community/" + l.Group, title: l.Label, url: l.URL})
	}
	for _, l := range b.RedditLinks {
		rows = append(rows, row{kind: "reddit-link-out", title: l.Label, url: l.URL})
	}

	// Link check (never Reddit: link-out only).
	status := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	cl := &http.Client{Timeout: 15 * time.Second}
	for _, r := range rows {
		u := r.url
		if u == "" || status[u] != "" {
			continue
		}
		status[u] = "pending"
		if strings.Contains(u, "reddit.com") {
			status[u] = "not requested (Reddit link-out only)"
			continue
		}
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			st := "error"
			if req, err := http.NewRequest("GET", u, nil); err == nil {
				req.Header.Set("User-Agent", "AFKed/0.21 (+https://afked.ai) link-check")
				if resp, err := cl.Do(req); err == nil {
					st = fmt.Sprint(resp.StatusCode)
					resp.Body.Close()
				} else {
					st = "error: " + err.Error()
				}
			}
			mu.Lock()
			status[u] = st
			mu.Unlock()
		}(u)
	}
	wg.Wait()

	var md strings.Builder
	fmt.Fprintf(&md, "# Genuine AFKed briefing: %s\n\n", b.GameName)
	fmt.Fprintf(&md, "Captured %s by `cmd/afked-capture` (live approved sources, the app's own briefing pipeline and layout engine). Player profile: last played 7 days earlier (validation profile). %d items fetched.\n\n", now.Format("2006-01-02 15:04 UTC"), len(items))
	if e := b.Edge; e != nil {
		fmt.Fprintf(&md, "**AFKed Edge:** %s. %s (%s)\n\n", e.Headline, e.What, e.Story.Source)
	}
	for _, t := range b.BeforeYouPlay {
		fmt.Fprintf(&md, "- Before you play [%s]: %s (%s)\n", t.Section, t.Text, t.Source)
	}
	if p := b.LatestPatch; p != nil {
		fmt.Fprintf(&md, "\n**Latest patch:** %s (%s, %s)\n", p.Title, p.Source, p.Published.Format("Jan 2, 2006"))
		for _, f := range p.Facts {
			fmt.Fprintf(&md, "- [%s] %s\n", f.Kind, f.Text)
		}
	}
	fmt.Fprintf(&md, "\n| Kind | Title | Source | Published | Link | Status |\n|---|---|---|---|---|---|\n")
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].kind < rows[j].kind })
	for _, r := range rows {
		when := ""
		if !r.when.IsZero() {
			when = r.when.Format("2006-01-02")
		}
		fmt.Fprintf(&md, "| %s | %s | %s | %s | %s | %s |\n", r.kind, strings.ReplaceAll(r.title, "|", "/"), r.source, when, r.url, status[r.url])
	}
	write(filepath.Join(dir, "briefing.md"), md.String())
	fmt.Print(md.String())
}

func write(p, s string) {
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
