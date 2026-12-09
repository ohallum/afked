// afked-partnerdemo renders a presenting partner's placements (loading,
// briefing header, header hover, Time to Play) across several games, as
// SVG, for private partnership previews. Partner configs stay outside the
// repository; this tool only reads the path it is given.
//
//	go run ./cmd/afked-partnerdemo -config partner.json -out shots \
//	  -game "steam-1938090=Call of Duty=cache/news-steam-1938090.json" \
//	  -game "riot-lol=League of Legends="
//
// A game with no cache file uses AFKed's sample briefing content.
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"afked/internal/app"
	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
	"afked/internal/sponsor"
	"afked/internal/store"
)

type games []string

func (g *games) String() string     { return strings.Join(*g, ",") }
func (g *games) Set(v string) error { *g = append(*g, v); return nil }

func main() {
	cfgPath := flag.String("config", "", "partner config (JSON, kept private)")
	out := flag.String("out", "partner-shots", "output directory")
	width := flag.Float64("w", 760, "overlay width")
	video := flag.Bool("video", false, "also write a 30 fps frame sequence (first game) to <out>/seq")
	var gs games
	flag.Var(&gs, "game", "key=Name=cachefile (repeatable; cachefile optional)")
	flag.Parse()
	b, err := os.ReadFile(*cfgPath)
	die(err)
	cfg, err := sponsor.Parse(b)
	die(err)
	die(os.MkdirAll(*out, 0o755))
	m := layout.ApproxMeasurer{}
	cat, err := catalog.Load()
	die(err)
	// Partner logos referenced as "embedded:<file>" sit next to the config.
	logos := map[string]string{}
	for _, sp := range cfg.Sponsors {
		if strings.HasPrefix(sp.Logo, "embedded:") {
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(*cfgPath), strings.TrimPrefix(sp.Logo, "embedded:"))); err == nil {
				logos[sp.Logo] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
			}
		}
	}
	layout.SVGImage = func(url string) string { return logos[url] }
	hasImg := func(url string) bool { return logos[url] != "" }
	for _, spec := range gs {
		p := strings.SplitN(spec, "=", 3)
		for len(p) < 3 {
			p = append(p, "")
		}
		key, name, cache := p[0], p[1], p[2]
		now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.Local)
		var br briefing.Briefing
		sample := true
		if cache != "" {
			if raw, err := os.ReadFile(cache); err == nil {
				var c struct {
					Items     []sources.Item `json:"items"`
					FetchedAt time.Time      `json:"fetchedAt"`
				}
				if json.Unmarshal(raw, &c) == nil && len(c.Items) > 0 {
					now = c.FetchedAt
					items := c.Items[:0:0]
					for _, it := range c.Items { // same creator-video topic filter as the app
						if !(it.Kind == "video" && it.Role == "creator" && cat.OffTopic(key, it.Title)) {
							items = append(items, it)
						}
					}
					br = briefing.Build(briefing.Input{GameKey: key, GameName: name, Items: items,
						Game: &store.GameState{Shown: map[string]int64{}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
					sample = false
				}
			}
		}
		if sample {
			br = briefing.Demo(now)
			br.GameKey, br.GameName = key, name
		}
		sp := cfg.Presenting(key, nil, now, true)
		if sp == nil {
			die(fmt.Errorf("no presenting partner for %s", key))
		}
		br.Presenter = app.Presenter(sp)
		slug := strings.NewReplacer(" ", "-", ":", "", "'", "").Replace(strings.ToLower(name))
		lb := br
		lb.State = briefing.StateLoading
		frames := []struct {
			name string
			b    briefing.Briefing
			st   layout.UIState
		}{
			{"1-loading", lb, layout.UIState{AnimT: 1.6, HasImage: hasImg}},
			{"2-briefing", br, layout.UIState{HasImage: hasImg}},
			{"3-hover", br, layout.UIState{HasImage: hasImg, Hover: layout.HoverKey{Action: layout.ActPresenter}}},
			{"4-closing", br, layout.UIState{HasImage: hasImg, Exiting: true, ExitT: 0.30}},
			{"5-videos", br, layout.UIState{HasImage: hasImg, Tab: 6}},
			{"6-partners", br, layout.UIState{HasImage: hasImg, Tab: layout.TabPartners}},
		}
		for _, f := range frames {
			L := layout.Build(f.b, f.st, m, *width, 900, now)
			path := filepath.Join(*out, slug+"-"+f.name+".svg")
			die(os.WriteFile(path, []byte(L.SVG(0)), 0o644))
		}
		if *video && spec == gs[0] {
			writeSequence(filepath.Join(*out, "seq"), br, lb, m, *width, now, hasImg)
		}
		fmt.Printf("%s: %d stories, %d videos (sample content: %v)\n", name, len(br.Stories), len(br.TopVideos), sample)
	}
}

// writeSequence: launch (loading animation, completion), the briefing, the
// partner hover, then Time to Play, at 30 fps, as numbered SVGs.
func writeSequence(dir string, br, lb briefing.Briefing, m layout.Measurer, w float64, now time.Time, has func(string) bool) {
	die(os.MkdirAll(dir, 0o755))
	n := 0
	put := func(b briefing.Briefing, st layout.UIState, repeat int) {
		st.HasImage = has
		svg := []byte(layout.Build(b, st, m, w, 900, now).SVG(0))
		for i := 0; i < repeat; i++ {
			die(os.WriteFile(filepath.Join(dir, fmt.Sprintf("%04d.svg", n)), svg, 0o644))
			n++
		}
	}
	const fps = 30.0
	for i := 0; i < 78; i++ { // 2.6 s gathering
		put(lb, layout.UIState{AnimT: float64(i) / fps}, 1)
	}
	for i := 0; i < 60; i++ { // briefing ready: collapse, lock, Update Complete
		put(lb, layout.UIState{AnimT: 2.6 + float64(i)/fps, Ready: true, ReadyT: float64(i) / fps}, 1)
	}
	put(br, layout.UIState{}, 75)
	put(br, layout.UIState{Hover: layout.HoverKey{Action: layout.ActPresenter}}, 45)
	put(br, layout.UIState{Tab: layout.TabPartners}, 60)
	for i := 0; float64(i)/fps < layout.ExitDur; i++ {
		put(br, layout.UIState{Exiting: true, ExitT: float64(i) / fps}, 1)
	}
	put(br, layout.UIState{Exiting: true, ExitT: layout.ExitDur}, 12)
	fmt.Printf("sequence: %d frames in %s\n", n, dir)
}

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
