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
	"afked/internal/arcade"
	"afked/internal/art"
	"afked/internal/xp"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/images"
	"afked/internal/intel"
	"afked/internal/layout"
	"afked/internal/resources"
	"afked/internal/sources"
	"afked/internal/validate"
)

func main() {
	game := flag.String("game", "bnet-wow@forever", "catalog game key")
	out := flag.String("out", "capture", "output folder")
	gallery := flag.Bool("gallery", false, "Discover gallery only: the Catch Up screen and intelligence coverage (no link check, no tab shots)")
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
	// Marketing shots: no publisher logo or key art (their trademarks);
	// the banner shows the game's name in AFKed's own type instead.
	b.Logo, b.Hero, b.Art = "", "", ""
	// The game's toolkit, as the app builds it (debug pass 2026-12-10: the
	// site's Toolkit picture said "No verified resources").
	b.Resources = resources.For(*game, cat, cat.CommunitiesFor(*game))
	if g := cat.LookupKey(*game); g != nil {
		b.ApplyTags(g.Tags)
	}
	dir := filepath.Join(*out, strings.NewReplacer("@", "-", "/", "-").Replace(*game))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	// Real pictures, as the app caches them (game art + item thumbnails),
	// embedded so the SVGs are self-contained.
	ic := images.New(filepath.Join(*out, ".images"))
	urls := []string{}
	if g := cat.LookupKey(*game); g != nil && g.SteamAppID != 0 {
		urls = append(urls, sources.SteamLogo(g.SteamAppID), sources.SteamHero(g.SteamAppID), sources.SteamHeader(g.SteamAppID))
	}
	for _, it := range items {
		urls = append(urls, it.Image)
	}
	for _, mv := range append(briefing.MetaFor(b).Rising, briefing.MetaFor(b).Falling...) {
		urls = append(urls, mv.Image)
	}
	ictx, icancel := context.WithTimeout(context.Background(), 60*time.Second)
	for _, r := range b.Resources { // Toolkit site icons, as the app fetches them
		if k := images.IconKey(r.URL); k != "" {
			urls = append(urls, k)
		}
	}
	ic.Prefetch(ictx, urls)
	icancel()
	layout.SVGImage = func(u string) string {
		if b := art.Bytes(u); b != nil {
			// AFKed's own artwork (ADR 0031): embedded as its JPEG, which
			// the marketing blur (for third-party PNGs) leaves sharp.
			return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b)
		}
		img, ok := ic.Get(u)
		if !ok {
			return ""
		}
		var buf bytes.Buffer
		png.Encode(&buf, img)
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	}
	st := layout.UIState{HasImage: ic.Has}
	m := layout.ApproxMeasurer{}
	if *gallery {
		// Founder brief 2026-12-12 §19: every game's Discover screen with
		// real content, plus what each primary category actually holds.
		write(filepath.Join(dir, "discover-760x1400.svg"), layout.Build(b, st, m, 760, 1400, now).SVG(0))
		write(filepath.Join(dir, "discover-440x900.svg"), layout.Build(b, st, m, 440, 900, now).SVG(0))
		write(filepath.Join(dir, "coverage.json"), coverageJSON(b, len(items), now))
		return
	}
	for _, w := range []float64{760, 440} {
		L := layout.Build(b, st, m, w, 2400, now)
		write(filepath.Join(dir, fmt.Sprintf("overview-%d.svg", int(w))), L.SVG(0))
	}
	// The overlay at its real window size, bottom bar and Time to Play
	// included (founder, 2026-12-10: the site's pictures cut it off).
	write(filepath.Join(dir, "window-440x750.svg"), layout.Build(b, st, m, 440, 750, now).SVG(0))
	if L := layout.Build(b, func() layout.UIState { v := st; v.Tab = videoTab(b); return v }(), m, 760, 720, now); videoTab(b) != 0 {
		write(filepath.Join(dir, "window-videos-760x720.svg"), L.SVG(0))
	}
	// AFK Arcade's landing page (the same for every game).
	write(filepath.Join(dir, "window-arcade-560x980.svg"), layout.Build(b, func() layout.UIState {
		v := st
		v.Page = layout.PageArcade
		x := xp.New(now)
		v.XP = &x
		return v
	}(), m, 560, 980, now).SVG(0))
	// Don't Stand in the Fire, the Endless Raid, mid-fight: today's ranked
	// raid stepped a few seconds in by a simple circling player.
	write(filepath.Join(dir, "window-raid-560x980.svg"), layout.Build(b, func() layout.UIState {
		v := st
		v.Page = layout.PageArcade
		x := xp.New(now)
		v.XP = &x
		a := &layout.ArcadeState{}
		a.Do("daily:fire", now)
		for i := 0; i < 60*7 && a.Fire != nil && !a.Fire.Dead; i++ {
			a.Fire.SetInput(arcade.FireInput{Mouse: true, MX: 0.5 + 0.3*math.Cos(float64(i)/70), MY: 0.55 + 0.3*math.Sin(float64(i)/70)})
			a.Fire.Step()
		}
		v.Arcade = a
		return v
	}(), m, 560, 980, now).SVG(0))
	// The Toolkit tab (verified tools + the community to join).
	write(filepath.Join(dir, "window-toolkit-760x720.svg"), layout.Build(b, func() layout.UIState { v := st; v.Tab = layout.TabToolkit; return v }(), m, 760, 720, now).SVG(0))
	// The game's own menu (Adaptive Menus, site repositioning 2026-12-28):
	// Discover at 760 px, where the whole tab row fits.
	write(filepath.Join(dir, "window-menu-760x720.svg"), layout.Build(b, st, m, 760, 720, now).SVG(0))
	// Pinned site slots (R3 hotfix, 2026-12-30): every tab as a real-size
	// window, plus tabs.txt (index|label), so scripts/marketing-pins.txt can
	// pin a game AND a tab per hero and Adaptive Menus slot and the
	// twice-weekly refresh keeps the variety.
	var tl strings.Builder
	for i, t := range layout.GameTabs(b) {
		ts := st
		ts.Tab = t.ID
		write(filepath.Join(dir, fmt.Sprintf("win-tab%d-760x720.svg", i)), layout.Build(b, ts, m, 760, 720, now).SVG(0))
		write(filepath.Join(dir, fmt.Sprintf("win-tab%d-440x750.svg", i)), layout.Build(b, ts, m, 440, 750, now).SVG(0))
		fmt.Fprintf(&tl, "%d|%s\n", i, t.Label)
	}
	write(filepath.Join(dir, "tabs.txt"), tl.String())
	for _, kind := range []string{"catch-up", "next-move", "events"} {
		if svg := layout.CardSVG(b, st, m, 430, kind, now); svg != "" {
			write(filepath.Join(dir, "card-"+kind+".svg"), svg)
		}
	}
	for _, t := range layout.GameTabs(b) {
		if t.ID == 0 {
			continue
		}
		ts := st
		ts.Tab = t.ID
		for _, w := range []float64{760, 440} {
			L := layout.Build(b, ts, m, w, 2400, now)
			write(filepath.Join(dir, fmt.Sprintf("tab-%s-%d.svg", strings.ToLower(t.Label), int(w))), L.SVG(0))
		}
	}
	// The latest patch in the in-app reader: what changed, in AFKed's words.
	if b.LatestPatch != nil {
		ps := st
		ps.Reader = layout.ReaderPatch
		write(filepath.Join(dir, "patch-440.svg"), layout.Build(b, ps, m, 440, 2400, now).SVG(0))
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

// videoTab is the game's Watch tab ID (named Videos before v0.40.0), or
// 0. Debug pass 2026-12-10: still matching "Videos" left the site's video
// picture stale after the rename.
func videoTab(b briefing.Briefing) int {
	for _, t := range layout.GameTabs(b) {
		if strings.EqualFold(t.Label, "Watch") || strings.EqualFold(t.Label, "Videos") {
			return int(t.ID)
		}
	}
	return 0
}

// coverageJSON: for each primary and secondary topic of the game's
// profile, how many answers today's real briefing holds (new, established
// and published builds), so coverage is measured, not claimed.
func coverageJSON(b briefing.Briefing, fetched int, now time.Time) string {
	type topic struct {
		ID, Label, Kind  string
		Primary          bool
		New, Established int
		Picks            int
		Example          string
	}
	out := struct {
		Game, Name string
		Fetched    int
		Captured   string
		Topics     []topic
	}{Game: b.GameKey, Name: b.GameName, Fetched: fetched, Captured: now.Format(time.RFC3339)}
	if b.Intel == nil {
		j, _ := json.MarshalIndent(out, "", " ")
		return string(j)
	}
	got := map[string]briefing.IntelTopic{}
	for _, t := range b.IntelTopics(nil, "", now) {
		got[t.Topic.ID] = t
	}
	for _, t := range b.Intel.Topics() {
		_, primary := b.Intel.IsPrimary(t.ID)
		x := topic{ID: t.ID, Label: t.Label, Kind: t.Kind, Primary: primary}
		for _, r := range got[t.ID].Rows {
			switch {
			case r.Pick != nil:
				x.Picks++
			case r.Established:
				x.Established++
			default:
				x.New++
			}
			if x.Example == "" && r.Story != nil {
				x.Example = r.Story.Line()
			}
		}
		out.Topics = append(out.Topics, x)
	}
	j, _ := json.MarshalIndent(out, "", " ")
	return string(j)
}
