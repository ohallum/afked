package validate

// Source health check (2026-12-08): every distinct feed AFKed uses across
// the catalog, plus Steam News for every catalog Steam game. Answers "does
// it still respond, and is it still publishing?". Run by hand
// (.github/workflows/health.yml); never part of the app. Reddit feeds are
// skipped (link-out only, no requests).

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// StaleAfter: a source whose newest item is older than this is flagged.
const StaleAfter = 60 * 24 * time.Hour

// SourceHealth is one source's result.
type SourceHealth struct {
	Name, Kind, Where string // Where: URL, @handle or "Steam app N"
	Games             []string
	Items             int
	Newest            time.Time
	Err               string
}

// Status: ok | stale | empty | error | skipped (AFKed's own per-site
// back-off after another feed on the same site failed: not tested).
func (h SourceHealth) Status(now time.Time) string {
	switch {
	case strings.Contains(h.Err, "cooling down"):
		return "skipped"
	case h.Err != "":
		return "error"
	case h.Items == 0:
		return "empty"
	case now.Sub(h.Newest) > h.cadence():
		return "stale"
	}
	return "ok"
}

// cadence: how long a source may go quiet before it's flagged (source
// intel B1-13, 2026-12-14): press and news sites publish weekly at least,
// a developer's patch feed every 45 days; anything else 60 days.
func (h SourceHealth) cadence() time.Duration {
	switch h.Kind {
	case "Gaming press", "Game sites":
		return 7 * 24 * time.Hour
	case "Official (non-Steam)", "Steam":
		return 45 * 24 * time.Hour
	}
	return StaleAfter
}

// Health checks every source once (concurrency 8, 25 s each).
func Health(ctx context.Context, cat *catalog.Catalog, now time.Time) []SourceHealth {
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	steam := sources.NewSteamNews()
	steam.NewsApp = cat.NewsAppFor
	type job struct {
		key string
		fd  *sources.Feed
		app int
	}
	byKey := map[string]*SourceHealth{}
	var jobs []job
	for i := range cat.Games {
		g := &cat.Games[i]
		for _, fd := range feeds.FeedsFor(g.ID) {
			if fd.Subreddit != "" {
				continue // Reddit: link-out only
			}
			where := fd.URL
			if fd.Handle != "" {
				where = "@" + fd.Handle
			}
			if where == "" {
				continue
			}
			if h, ok := byKey[where]; ok {
				h.Games = append(h.Games, g.Name)
				continue
			}
			f := fd
			byKey[where] = &SourceHealth{Name: fd.Name, Kind: Family(fd), Where: where, Games: []string{g.Name}}
			jobs = append(jobs, job{key: where, fd: &f})
		}
		if g.SteamAppID != 0 {
			where := fmt.Sprintf("Steam app %d", g.SteamAppID)
			if _, ok := byKey[where]; !ok {
				byKey[where] = &SourceHealth{Name: "Steam News", Kind: "Steam", Where: where, Games: []string{g.Name}}
				jobs = append(jobs, job{key: where, app: g.SteamAppID})
			}
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			c, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			var items []sources.Item
			var err error
			if j.fd != nil {
				items, err = feeds.FetchRaw(c, *j.fd) // unfiltered: is the feed alive?
			} else {
				items, err = steam.Fetch(c, "health", j.app)
			}
			mu.Lock()
			defer mu.Unlock()
			h := byKey[j.key]
			if err != nil {
				h.Err = err.Error()
				return
			}
			h.Items = len(items)
			for _, it := range items {
				if it.Published.After(h.Newest) {
					h.Newest = it.Published
				}
			}
		}(j)
	}
	wg.Wait()
	out := make([]SourceHealth, 0, len(byKey))
	for _, h := range byKey {
		out = append(out, *h)
	}
	rank := map[string]int{"error": 0, "empty": 1, "skipped": 2, "stale": 3, "ok": 4}
	sort.Slice(out, func(i, j int) bool {
		a, b := rank[out[i].Status(now)], rank[out[j].Status(now)]
		if a != b {
			return a < b
		}
		return out[i].Where < out[j].Where
	})
	return out
}

// HealthMarkdown renders the report; problems first.
func HealthMarkdown(hs []SourceHealth, now time.Time) string {
	n := map[string]int{}
	for _, h := range hs {
		n[h.Status(now)]++
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# AFKed source health — %s\n\n", now.UTC().Format("2006-01-02 15:04 UTC"))
	fmt.Fprintf(&b, "%d sources: **%d ok**, %d stale (nothing new in %d days), %d empty, %d errors, %d skipped.\n\n",
		len(hs), n["ok"], n["stale"], int(StaleAfter.Hours()/24), n["empty"], n["error"], n["skipped"])
	b.WriteString("Checked from a GitHub cloud server. Some sites block cloud servers (HTTP 403, bot checks) but answer players' PCs normally; the Windows self-test checks feeds from a real PC. *Skipped*: another feed on the same site failed first, so AFKed's back-off didn't try it.\n\n")
	b.WriteString("| Status | Source | Type | Where | Items | Newest | Games |\n|---|---|---|---|---|---|---|\n")
	for _, h := range hs {
		st := h.Status(now)
		newest := "—"
		if !h.Newest.IsZero() {
			newest = h.Newest.Format("2006-01-02")
		}
		detail := h.Err
		if len(detail) > 80 {
			detail = detail[:80] + "…"
		}
		games := strings.Join(h.Games, ", ")
		if len(h.Games) > 3 {
			games = fmt.Sprintf("%s +%d more", strings.Join(h.Games[:3], ", "), len(h.Games)-3)
		}
		if detail != "" {
			st += ": " + strings.ReplaceAll(detail, "|", "/")
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %s | %s |\n", st, h.Name, h.Kind, h.Where, h.Items, newest, games)
	}
	return b.String()
}

// Broken is the share of sources that error or return nothing.
func Broken(hs []SourceHealth, now time.Time) float64 {
	if len(hs) == 0 {
		return 0
	}
	bad := 0
	for _, h := range hs {
		if s := h.Status(now); s == "error" || s == "empty" { // skipped isn't counted
			bad++
		}
	}
	return float64(bad) / float64(len(hs))
}
