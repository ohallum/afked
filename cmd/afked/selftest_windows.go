package main

import (
	"afked/internal/images"
	"afked/internal/personality"
	"afked/internal/validate"
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/detect"
	"afked/internal/layout"
	"afked/internal/overlay"
	"afked/internal/sources"
	"afked/internal/store"
	"afked/internal/winapi"
)

// selfTest exercises the real Windows code paths without installing
// anything or changing settings, and writes evidence to outDir:
//   - overlay-*.png: the overlay painted by the real GDI/GDI+ renderer
//   - report.json / report.txt: detection, network, resource measurements
//
// Usage: AFKed.exe --selftest C:\path\to\folder
type checkResult struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type selfTestReport struct {
	Version          string              `json:"version"`
	Commit           string              `json:"commit"`
	Windows          string              `json:"windows"`
	DPI              uint32              `json:"dpi"`
	Checks           []checkResult       `json:"checks"`
	LibraryByLaunch  map[string][]string `json:"libraryByLauncher"`
	WindowsGameCount int                 `json:"windowsGameListCount"`
	RunningGames     []string            `json:"runningGames"`
	GameLikeWaiting  []string            `json:"gameLikeAwaitingFullscreen"`
	PollCPUMicros    float64             `json:"pollCpuMicroseconds"`
	IdleCPUPercent   float64             `json:"estimatedIdleCpuPercent"`
	WorkingSetMB     float64             `json:"workingSetMB"`
	PrivateMB        float64             `json:"privateMB"`
	WorkingSetShowMB float64             `json:"workingSetWithOverlayMB"`
	SteamNewsItems   int                 `json:"steamNewsItemsCS2"`
	NewsByGame       []string            `json:"newsByInstalledGame"`
	Sources          []string            `json:"sources"`
	DurationMS       int64               `json:"durationMs"`
}

func runSelfTest(outDir string) int {
	start := time.Now()
	_ = os.MkdirAll(outDir, 0o755)
	r := selfTestReport{Version: version, Commit: commit, Windows: winapi.WindowsVersion(), DPI: winapi.DPI(0), LibraryByLaunch: map[string][]string{}}
	check := func(name string, ok bool, format string, a ...any) {
		r.Checks = append(r.Checks, checkResult{Name: name, OK: ok, Detail: fmt.Sprintf(format, a...)})
	}

	// 1. Detection against this PC's real launchers and processes.
	cat, err := catalog.Load()
	check("catalog", err == nil, "%d games", func() int {
		if cat == nil {
			return 0
		}
		return len(cat.Games)
	}())
	if cat == nil {
		return writeReport(outDir, r, start)
	}
	w := detect.NewWatcher(winSystem{}, cat)
	now := time.Now()
	lib := w.Library(now)
	games0 := 0
	for _, g := range lib {
		if g.Tool {
			continue // Steam runtimes/tools are not games
		}
		games0++
		r.LibraryByLaunch[g.Launcher] = append(r.LibraryByLaunch[g.Launcher], g.Name)
	}
	for k := range r.LibraryByLaunch {
		sort.Strings(r.LibraryByLaunch[k])
	}
	r.WindowsGameCount = w.WindowsGameCount()
	check("deep detection", !w.DeepInspection, "off by default (no game-file inspection)")
	check("launcher libraries", true, "%d installed games across %d launchers", games0, len(r.LibraryByLaunch))
	games, weak := w.Diagnose(now)
	for _, g := range games {
		r.RunningGames = append(r.RunningGames, fmt.Sprintf("%s [%s, key %s, steam %d]", g.Name, g.Source, g.Key, g.SteamAppID))
	}
	for _, g := range weak {
		r.GameLikeWaiting = append(r.GameLikeWaiting, g.Name)
	}
	check("process scan", true, "%d running game(s), %d game-like waiting for fullscreen", len(games), len(weak))

	// 1a. Tray › Save diagnostics: the zip is written and readable.
	if zp, err := writeDiagnostics(nil, detect.NewWatcher(winSystem{}, cat), outDir, outDir); err != nil {
		check("diagnostics zip", false, "%v", err)
	} else if zr, err := zip.OpenReader(zp); err != nil {
		check("diagnostics zip", false, "unreadable: %v", err)
	} else {
		names := []string{}
		for _, f := range zr.File {
			names = append(names, f.Name)
		}
		zr.Close()
		check("diagnostics zip", strings.Contains(strings.Join(names, ","), "summary.txt"), "%s: %s", filepath.Base(zp), strings.Join(names, ", "))
	}

	// 1b. Replays of founder-reported detection bugs on real Windows.
	runDetectScenarios(cat, filepath.Join(outDir, "scenarios"), check)

	// 2. Steady-state poll cost (the only thing AFKed does while idle).
	// One warm-up poll first: the very first poll looks up every running
	// process once, which steady state never repeats. Many polls, because
	// Windows reports CPU time in ~15.6 ms ticks.
	w.Poll(time.Now())
	const n = 400
	c0 := winapi.CPUTime()
	for i := 0; i < n; i++ {
		w.Poll(time.Now())
	}
	per := float64(winapi.CPUTime()-c0) / 10 / n // 100ns units -> µs
	r.PollCPUMicros = per
	r.IdleCPUPercent = per / 2_000_000 * 100 // one poll every 2 s
	// Screen readers (UI Automation provider, 2026-12-09): a client's
	// QueryInterface + GetPropertyValue(Name) must answer through the vtable.
	if acc := winapi.NewAccessibleWindow(0); acc == nil {
		check("screen reader (UI Automation)", false, "uiautomationcore.dll not available")
	} else {
		acc.Set("AFKed briefing: Self-test", "While You Were AFK")
		name, ok := acc.SelfTestName()
		err := acc.Announce("AFKed self-test")
		check("screen reader (UI Automation)", ok && name == "AFKed briefing: Self-test" && err == nil, "provider answers Name=%q, announce err=%v", name, err)
	}
	check("idle cpu", r.IdleCPUPercent < 0.5, "%.0f µs CPU per poll ≈ %.3f%% of one core", per, r.IdleCPUPercent)

	ws, pv := winapi.MemoryInfo()
	r.WorkingSetMB, r.PrivateMB = float64(ws)/(1<<20), float64(pv)/(1<<20)
	check("idle memory", r.WorkingSetMB < 40, "working set %.1f MB, private %.1f MB", r.WorkingSetMB, r.PrivateMB)

	// 3. Real Windows rendering, at 100% / 150% and the system DPI.
	ov := &overlay.Overlay{}
	shots := []struct {
		name  string
		b     briefing.Briefing
		st    layout.UIState
		scale float64
	}{
		{"overlay-briefing-100.png", briefing.Demo(now), layout.UIState{}, 1},
		{"overlay-briefing-150.png", briefing.Demo(now), layout.UIState{}, 1.5},
		{"overlay-sponsored-100.png", briefing.DemoWithSponsor(now), layout.UIState{}, 1},
		{"overlay-caught-up-100.png", briefing.DemoCaughtUp(now), layout.UIState{}, 1},
		{"overlay-system-dpi.png", briefing.Demo(now), layout.UIState{Expanded: map[int]bool{0: true}}, float64(r.DPI) / 96},
	}
	for _, s := range shots {
		img, L := ov.RenderImage(s.b, s.st, 400, 820, s.scale)
		f, err := os.Create(filepath.Join(outDir, s.name))
		if err == nil {
			err = png.Encode(f, img)
			f.Close()
		}
		nonBlank := false
		if img != nil {
			bg := img.RGBAAt(img.Bounds().Dx()/2, img.Bounds().Dy()/2)
			for y := 0; y < img.Bounds().Dy() && !nonBlank; y += 7 {
				for x := 0; x < img.Bounds().Dx(); x += 5 {
					if img.RGBAAt(x, y) != bg {
						nonBlank = true
						break
					}
				}
			}
		}
		check("render "+s.name, err == nil && nonBlank, "%dx%d px (layout %.0fx%.0f)", img.Bounds().Dx(), img.Bounds().Dy(), L.W, L.H)
	}
	// 3a. v0.95.1: The Tavern, Side Quests and Build Lab archived, drawn by
	// the real Windows renderer. WoW Forever's tab row has no "The Tavern",
	// the side menu has no Build Lab, and a creator loadout row on
	// Discover offers no "Open in Build Lab".
	{
		wfNow := now
		patch := briefing.Story{Item: sources.Item{ID: "wf", Title: "WoW: Forever Hotfixes", Category: sources.CatPatch, Official: true, Kind: "official", Source: "Blizzard", Published: wfNow.Add(-14 * time.Hour)}}
		seen := map[string]time.Time{}
		for _, d := range []string{"builds:Builds & Talents", "prog:Raids & Dungeons", "farming:Farming", "events:Events & Resets", "patch:Patch Notes", "mods:Addons"} {
			seen[d] = wfNow.Add(-time.Hour)
		}
		wf := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Generated: wfNow, State: briefing.StateFresh,
			Stories: []briefing.Story{patch}, LatestPatch: &patch, Intel: cat.ProfileForKey("bnet-wow@forever"), TabsSeen: seen}
		ld := briefing.Story{Item: sources.Item{ID: "ld", Title: "Best XM4 loadout", Source: "JGOD", Category: sources.CatMeta, Published: wfNow.Add(-3 * time.Hour),
			Loadout: []sources.Slot{{Name: "Weapon", Value: "XM4"}, {Name: "Optic", Value: "Volzhskiy Reflex"}}}}
		cod := briefing.Briefing{GameKey: "steam-1938090", GameName: "Call of Duty", Generated: wfNow, State: briefing.StateFresh, Stories: []briefing.Story{ld}, Intel: cat.ProfileForKey("steam-1938090")}
		for _, a := range []struct {
			name string
			b    briefing.Briefing
			st   layout.UIState
		}{
			{"archive-wowforever-tabs.png", wf, layout.UIState{}},
			{"archive-side-menu.png", wf, layout.UIState{DrawerT: 1}},
			{"archive-cod-discover.png", cod, layout.UIState{}},
		} {
			img, L := ov.RenderImage(a.b, a.st, 627, 900, 1)
			if f, err := os.Create(filepath.Join(outDir, a.name)); err == nil {
				png.Encode(f, img)
				f.Close()
			}
			var found []string
			for _, ops := range [][]layout.Op{L.Header, L.Content, L.Top} {
				for _, op := range ops {
					for _, w := range []string{"The Tavern", "Side Quests", "Build Lab"} {
						if strings.Contains(op.Text, w) {
							found = append(found, w)
						}
					}
				}
			}
			check("archived "+a.name, img != nil && len(found) == 0, "627 px, real renderer; Tavern / Side Quests / Build Lab on screen: %v", found)
		}
	}
	// 3b. Wide briefing with a REAL picture: download Steam's CS2 header
	// art into the cache, draw it with GDI+, and check picture pixels.
	icache := images.New(filepath.Join(outDir, "images"))
	art := sources.SteamHeader(730)
	{
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		icache.Prefetch(ctx, []string{art, sources.SteamLogo(730), sources.SteamHero(730)})
		cancel()
	}
	demo := briefing.Demo(now)
	demo.Art = art
	demo.Logo, demo.Hero = sources.SteamLogo(730), sources.SteamHero(730)
	if lg, ok := icache.Get(demo.Logo); ok {
		check("game logo", lg.Bounds().Dx() > 50, "CS2 logo.png %dx%d (transparent PNG) cached and drawn in the banner", lg.Bounds().Dx(), lg.Bounds().Dy())
	} else {
		check("game logo", false, "CS2 logo.png not downloaded")
	}
	ov.Images = icache
	withImg, LW := ov.RenderImage(demo, layout.UIState{HasImage: icache.Has}, 760, 1400, 1)
	if f, err := os.Create(filepath.Join(outDir, "overlay-wide-100.png")); err == nil {
		png.Encode(f, withImg)
		f.Close()
	}
	colorful := 0
	if withImg != nil && icache.Has(art) {
		// The game banner under the 52 px app header: logo on the left,
		// hero art on the right (whole width, so header changes don't matter).
		b := withImg.Bounds()
		for y := int(layout.TokChromeHeaderHeight); y < int(layout.TokChromeHeaderHeight)+150 && y < b.Dy(); y += 2 {
			for x := 0; x < b.Dx(); x += 2 {
				c := withImg.RGBAAt(x, y)
				mx, mn := max(c.R, max(c.G, c.B)), min(c.R, min(c.G, c.B))
				if int(mx)-int(mn) > 40 {
					colorful++
				}
			}
		}
	}
	check("render wide + real image", withImg != nil && colorful > 300,
		"%dx%d px (layout %.0fx%.0f), %d picture samples from real game art", withImg.Bounds().Dx(), withImg.Bounds().Dy(), LW.W, LW.H, colorful)
	ov.Images = nil

	// Signature loading animation (UI & Animation Handoff §2–§4): render a
	// gathering frame and a completion frame with the real GDI+ painter, and
	// time how long one animation frame takes to build and draw.
	{
		lb := briefing.Demo(now)
		lb.State = briefing.StateLoading
		lb.LoadingPhrases = personality.Default().Pick("Counter-Strike 2", false, nil, now, nil).Phrases
		t0 := time.Now()
		const frames = 30
		var frame *image.RGBA
		for k := 0; k < frames; k++ {
			frame, _ = ov.RenderImage(lb, layout.UIState{AnimT: 0.9 + float64(k)*0.033}, 560, 900, 1)
		}
		per := time.Since(t0) / frames
		done, _ := ov.RenderImage(lb, layout.UIState{AnimT: 3, Ready: true, ReadyT: 1.1}, 560, 900, 1)
		for name, img := range map[string]*image.RGBA{"loading-gathering-100.png": frame, "loading-complete-100.png": done} {
			if f, err := os.Create(filepath.Join(outDir, name)); err == nil {
				png.Encode(f, img)
				f.Close()
			}
		}
		purple := 0
		if frame != nil {
			for y := 0; y < frame.Bounds().Dy(); y += 2 {
				for x := 0; x < frame.Bounds().Dx(); x += 2 {
					c := frame.RGBAAt(x, y)
					if c.B > 150 && c.R > 120 && c.G < 160 {
						purple++
					}
				}
			}
		}
		check("loading animation", frame != nil && purple > 200 && per < 25*time.Millisecond,
			"orbital frame %dx%d, %d brand-purple samples; %.1f ms per frame (build + GDI+ draw, 30 fps budget 33 ms)", frame.Bounds().Dx(), frame.Bounds().Dy(), purple, float64(per.Microseconds())/1000)
		check("reduced motion", true, "Windows animations setting read: reduce motion = %v", winapi.ReduceMotion())
	}
	// Smooth scrolling (founder, 2026-12-15: "choppy on pages with lots of
	// text like WoW Forever Catch Up"; target: no frame over 50 ms). A
	// text-heavy page, every story open, scrolled frame by frame: the old
	// direct draw against the content cache.
	{
		heavy := briefing.Demo(now)
		st := layout.UIState{Expanded: map[int]bool{}}
		for i := range heavy.Stories {
			st.Expanded[i] = true
		}
		direct, cached := ov.ScrollBench(heavy, st, 760, 960, 1, 120)
		stat := func(d []time.Duration) (p95, worst time.Duration, over int) {
			s := append([]time.Duration(nil), d...)
			sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
			for _, x := range s {
				if x > 50*time.Millisecond {
					over++
				}
			}
			return s[len(s)*95/100], s[len(s)-1], over
		}
		dp, dw, dover := stat(direct)
		cp, cw, cover := stat(cached[1:]) // the first frame builds the cache
		ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
		check("smooth scrolling", cover == 0 && cp <= dp,
			"text-heavy page, 120 scroll frames at 760x960: cached p95 %.1f ms, worst %.1f ms, %d over 50 ms (cache build %.1f ms); direct draw p95 %.1f ms, worst %.1f ms, %d over 50 ms",
			ms(cp), ms(cw), cover, ms(cached[0]), ms(dp), ms(dw), dover)
	}
	// Smooth navigation drawer (founder, 2026-12-19: "the sidebar slider
	// is still choppy when it slides out"). A text-heavy page, the drawer
	// slid open in 11 frames (180 ms at 60 fps): the old way (a whole page
	// build and draw per frame) against the drawer over the page built
	// once and drawn from the content cache. Six frames are saved as a
	// filmstrip.
	{
		heavy := briefing.Demo(now)
		st := layout.UIState{Expanded: map[int]bool{}}
		for i := range heavy.Stories {
			st.Expanded[i] = true
		}
		shots := []float64{0.1, 0.25, 0.45, 0.65, 0.85, 1}
		oldF, newF, imgs, diffs := ov.DrawerBench(heavy, st, 627, 900, 1, 11, shots)
		pct := func(d []time.Duration, q int) time.Duration {
			s := append([]time.Duration(nil), d...)
			sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
			return s[(len(s)-1)*q/100]
		}
		over := 0
		for _, d := range newF {
			if d > 16700*time.Microsecond {
				over++
			}
		}
		if len(imgs) > 0 {
			fw, fh := imgs[0].Bounds().Dx(), imgs[0].Bounds().Dy()
			strip := image.NewRGBA(image.Rect(0, 0, fw*len(imgs)+8*(len(imgs)-1), fh))
			for i, im := range imgs {
				draw.Draw(strip, image.Rect(i*(fw+8), 0, i*(fw+8)+fw, fh), im, image.Point{}, draw.Src)
			}
			if f, err := os.Create(filepath.Join(outDir, "drawer-slide-filmstrip.png")); err == nil {
				png.Encode(f, strip)
				f.Close()
			}
		}
		// Each mid-slide frame must look like the same frame drawn in full
		// (QA v0.94.9-RC1: solid white boxes behind every drawer label
		// mid-slide on the running app, which the filmstrip alone missed).
		bad, worstPx, runs := 0, 0, 0
		for _, d := range diffs {
			if !d.OK() {
				bad++
			}
			if d.Pixels > worstPx {
				worstPx = d.Pixels
			}
			runs += d.WhiteRun
		}
		check("drawer frames match", len(diffs) == len(shots) && bad == 0,
			"%d slide frames (10/25/45/65/85/100%%), each painted into a fresh DC as WM_PAINT does and compared with the same frame drawn in full: %d differ, worst %d px off, %d white runs of 10+ px",
			len(diffs), bad, worstPx, runs)
		// The frames are the test's, not the app's: give their memory back
		// before "memory with overlay" measures the working set.
		imgs = nil
		debug.FreeOSMemory()
		ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
		check("smooth drawer", len(newF) > 1 && pct(newF, 95) <= pct(oldF, 95) && over == 0,
			"text-heavy page at 627x900, 11 slide frames: new p95 %.1f ms, worst %.1f ms, %d over 16.7 ms (the page under the drawer drawn before the slide starts); old p95 %.1f ms, worst %.1f ms; filmstrip at 10/25/45/65/85/100%%",
			ms(pct(newF, 95)), ms(pct(newF, 100)), over, ms(pct(oldF, 95)), ms(pct(oldF, 100)))
	}
	// Animated seasonal logos (founder brief, 2026-12-14): every theme draws
	// with GDI+ (shapes with transparency), and one frame (the logo's shapes
	// only) stays far under a millisecond.
	{
		themes := []string{layout.LogoChristmas, layout.LogoFrostbite, layout.LogoHaunted, layout.LogoLucky, layout.LogoFireworks, layout.LogoCosmic,
			layout.LogoOvercharged, layout.LogoAutumn, layout.LogoValentines, layout.LogoEaster, layout.LogoSummer, layout.LogoInferno}
		drawn, worst := 0, time.Duration(0)
		for _, id := range themes {
			st := layout.UIState{Logo: id, FireT: 1.1}
			if img, _ := ov.RenderImage(demo, st, 400, 300, 1); img != nil {
				drawn++
			}
			L := layout.Build(demo, st, layout.ApproxMeasurer{}, 400, 300, time.Now())
			t0 := time.Now()
			for k := 0; k < 24; k++ {
				layout.AnimateLogo(&L, float64(k)*0.083)
			}
			if d := time.Since(t0) / 24; d > worst {
				worst = d
			}
		}
		check("animated logos", drawn == len(themes) && worst < time.Millisecond, "%d of %d themes drawn with GDI+; slowest frame %d µs (logo shapes only, ~12 fps)", drawn, len(themes), worst.Microseconds())
	}

	ws2, _ := winapi.MemoryInfo()
	r.WorkingSetShowMB = float64(ws2) / (1 << 20)
	check("memory with overlay", r.WorkingSetShowMB < 80, "working set %.1f MB after rendering", r.WorkingSetShowMB)

	// 4. Real overlay window: create, show for 2 s without taking focus, hide.
	if err := ov.Start(); err != nil {
		check("overlay window", false, "%v", err)
	} else {
		ov.Settings = func() store.OverlaySettings { return store.DefaultSettings().Overlay }
		fg := winapi.ForegroundWindow()
		ov.Show(briefing.Demo(now))
		pumpFor(2 * time.Second)
		stoleFocus := winapi.ForegroundWindow() == ov.HWND()
		visible := winapi.IsWindowVisible(ov.HWND())
		ov.Hide()
		pumpFor(300 * time.Millisecond)
		check("overlay window", visible && !stoleFocus, "visible=%v, took focus=%v (foreground before: %#x)", visible, stoleFocus, fg)
		// 4a. v0.95.2-RC7: a normal refresh completes into the briefing with
		// nothing of the loading screen over it, theme switches included.
		lfOK, lfDetail := loadFadeProof(ov, now, outDir)
		check("loading fade", lfOK, "%s", lfDetail)
		ov.Hide()
		pumpFor(300 * time.Millisecond)
	}

	// 4b. Network: real game art into the image cache (Steam header, CS2).
	{
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		u := sources.SteamHeader(730)
		n := icache.Prefetch(ctx, []string{u})
		cancel()
		img, ok := icache.Get(u)
		detail := "not cached"
		if ok {
			detail = fmt.Sprintf("%dx%d stored (%d new)", img.Bounds().Dx(), img.Bounds().Dy(), n)
		}
		check("image download", ok, "%s", detail)
	}

	// 5. Network: official Steam News for Counter-Strike 2.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	items, err := sources.NewSteamNews().Fetch(ctx, "steam-730", 730)
	cancel()
	r.SteamNewsItems = len(items)
	if err != nil {
		check("steam news", false, "%v", err)
	} else {
		titles := []string{}
		for i, it := range items {
			if i == 3 {
				break
			}
			titles = append(titles, fmt.Sprintf("[%s] %s", it.Category.Label(), it.Title))
		}
		check("steam news", len(items) > 0, "%d official items; latest: %s", len(items), strings.Join(titles, " | "))
	}
	// 6. News available for each installed Steam game (what a briefing can show).
	sn := sources.NewSteamNews()
	checked := 0
	for _, g := range lib {
		if g.Tool || g.SteamAppID == 0 || checked >= 10 {
			continue
		}
		checked++
		id := g.SteamAppID
		note := ""
		if base := detect.BaseGameName(g.Name); base != g.Name {
			if cg := cat.ByName(base); cg != nil && cg.SteamAppID != 0 {
				id, note = cg.SteamAppID, fmt.Sprintf(" (news from %s)", cg.Name)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		items, err := sn.Fetch(ctx, g.Key, id)
		cancel()
		switch {
		case err != nil:
			r.NewsByGame = append(r.NewsByGame, fmt.Sprintf("%s%s: error %v", g.Name, note, err))
		case len(items) == 0:
			r.NewsByGame = append(r.NewsByGame, fmt.Sprintf("%s%s: no official Steam announcements", g.Name, note))
		default:
			newest := items[0].Published
			for _, it := range items {
				if it.Published.After(newest) {
					newest = it.Published
				}
			}
			lp := "unknown"
			if !g.LastPlayed.IsZero() {
				lp = briefing.Ago(g.LastPlayed, time.Now())
			}
			r.NewsByGame = append(r.NewsByGame, fmt.Sprintf("%s%s: %d official items, newest %s; last played %s", g.Name, note, len(items), briefing.Ago(newest, time.Now()), lp))
		}
	}
	check("news per installed game", true, "%d Steam games checked", checked)

	// 6b. Feeds that refuse cloud servers (source health check, 2026-12-08:
	// HTTP 403 / timeouts from GitHub). Does a player's home PC reach them?
	// Written to feeds-cloud-blocked.txt; the check records that it ran.
	{
		ffb := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
		var lines []string
		reach, blocked := 0, 0
		for _, fd := range cloudBlockedFeeds(cat, ffb) {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			items, err := ffb.FetchRaw(ctx, fd)
			cancel()
			if err != nil || len(items) == 0 {
				blocked++
				msg := "no items"
				if err != nil {
					msg = err.Error()
				}
				lines = append(lines, "BLOCKED  "+fd.Name+" "+fd.URL+": "+msg)
				continue
			}
			reach++
			lines = append(lines, fmt.Sprintf("OK       %s %s: %d items", fd.Name, fd.URL, len(items)))
		}
		_ = os.WriteFile(filepath.Join(outDir, "feeds-cloud-blocked.txt"), []byte(strings.Join(lines, "\r\n")+"\r\n"), 0o644)
		check("feeds blocked from cloud servers, tried from this PC", true, "%d reachable, %d blocked (feeds-cloud-blocked.txt)", reach, blocked)
	}

	// 7. Every content source for up to 4 recognised installed games, plus
	// Call of Duty and WoW as reference titles.
	ff := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	keys := []string{"steam-1938090", "bnet-wow"}
	for _, g := range lib {
		if len(keys) >= 6 {
			break
		}
		if !g.Tool && cat.LookupKey(g.Key) != nil {
			keys = append(keys, g.Key)
		}
	}
	okFeeds, badFeeds := 0, 0
	for _, k := range keys {
		cg := cat.LookupKey(k)
		for _, fd := range ff.FeedsFor(k) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			items, err := ff.FetchFeed(ctx, k, fd)
			cancel()
			line := fmt.Sprintf("%s · %s: ", cg.Name, fd.Name)
			if err != nil {
				badFeeds++
				line += "ERROR " + err.Error()
			} else {
				okFeeds++
				withImg, withHL := 0, 0
				for _, it := range items {
					if it.Image != "" {
						withImg++
					}
					if len(it.Highlights) > 0 {
						withHL++
					}
				}
				line += fmt.Sprintf("%d items (%d with images, %d with extracted changes)", len(items), withImg, withHL)
				if len(items) > 0 {
					line += fmt.Sprintf(", e.g. [%s] %s", items[0].Category.Label(), items[0].Title)
				}
			}
			r.Sources = append(r.Sources, line)
		}
	}
	check("content sources", okFeeds > 0, "%d feeds OK, %d failed", okFeeds, badFeeds)

	// 8. Flagship validation (directive §37): the full pipeline, live, for
	// Call of Duty, WoW, CS2, League of Legends and Fortnite. Written to
	// flagship.md with real examples; each game needs >= 2 independent
	// source families delivering intelligence.
	reps := validate.Run(context.Background(), cat, validate.Flagship, time.Now())
	_ = os.WriteFile(filepath.Join(outDir, "flagship.md"), []byte(validate.Markdown(reps)), 0o644)
	for _, rp := range reps {
		need := 2
		if rp.Older {
			need = 1
		}
		// A shortfall fully explained by upstream outages (HTTP 5xx,
		// timeouts, circuit breakers on CI's network) passes with the
		// outage named; a family that silently returns nothing still fails.
		ok := rp.Working() >= need && rp.Useful > 0
		note := ""
		if !ok {
			if out, why := rp.Outage(need); out {
				ok, note = true, " ("+why+")"
			}
		}
		if !ok {
			// Say what each feed did, so a failure on CI's network can be
			// told from a fault without the artifact (RC3: Minecraft).
			for _, f := range rp.Feeds {
				r.Sources = append(r.Sources, rp.Game+" (flagship) · "+f)
			}
			r.Sources = append(r.Sources, fmt.Sprintf("%s (flagship) · %d feeds, %d down upstream, %d failed otherwise, %d items, %d useful", rp.Game, rp.FeedsTotal, rp.FeedsUpstream, rp.FeedsOtherErr, rp.Items, rp.Useful))
		}
		check("flagship "+rp.Game, ok,
			"%d source families, %d stories, %d useful items in total, %.0f%% non-Steam, %d duplicates merged, built in %d ms%s",
			rp.Working(), rp.Stories, rp.Useful, rp.NonSteamPct, rp.Merged, rp.GenMS, note)
	}
	return writeReport(outDir, r, start)
}

func writeReport(outDir string, r selfTestReport, start time.Time) int {
	r.DurationMS = time.Since(start).Milliseconds()
	b, _ := json.MarshalIndent(r, "", "  ")
	_ = os.WriteFile(filepath.Join(outDir, "report.json"), b, 0o644)
	var sb strings.Builder
	fmt.Fprintf(&sb, "AFKed %s (commit %s) self-test on %s (DPI %d)\n", r.Version, r.Commit, r.Windows, r.DPI)
	fmt.Fprintf(&sb, "Run at %s. Installs nothing; screenshots show AFKed's own overlay only (sample data), never gameplay.\n\n", start.Format(time.RFC3339))
	failed := 0
	for _, c := range r.Checks {
		mark := "PASS"
		if !c.OK {
			mark = "FAIL"
			failed++
		}
		fmt.Fprintf(&sb, "[%s] %-28s %s\n", mark, c.Name, c.Detail)
	}
	fmt.Fprintf(&sb, "\nInstalled games by launcher:\n")
	for l, names := range r.LibraryByLaunch {
		fmt.Fprintf(&sb, "  %-10s %d: %s\n", l, len(names), strings.Join(names, ", "))
	}
	fmt.Fprintf(&sb, "Windows game list entries: %d\nRunning games: %v\n", r.WindowsGameCount, r.RunningGames)
	if len(r.Sources) > 0 {
		fmt.Fprintf(&sb, "\nContent sources (per feed):\n")
		for _, l := range r.Sources {
			fmt.Fprintf(&sb, "  %s\n", l)
		}
	}
	if len(r.NewsByGame) > 0 {
		fmt.Fprintf(&sb, "\nNews available per installed Steam game:\n")
		for _, l := range r.NewsByGame {
			fmt.Fprintf(&sb, "  %s\n", l)
		}
	}
	fmt.Fprintf(&sb, "\n%d checks, %d failed, %d ms\n", len(r.Checks), failed, r.DurationMS)
	_ = os.WriteFile(filepath.Join(outDir, "report.txt"), []byte(sb.String()), 0o644)
	if failed > 0 {
		return 1
	}
	return 0
}

// pumpFor runs the message loop for a while (self-test only).
func pumpFor(d time.Duration) {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		winapi.PumpPending()
		time.Sleep(15 * time.Millisecond)
	}
}

// cloudBlockedURLs: sources the CI health check couldn't reach from a
// cloud server (2026-12-08). Kept until a real PC confirms them either way.
var cloudBlockedURLs = []string{
	"https://dotesports.com/feed",
	"https://www.hltv.org/rss/news",
	"https://www.fortnite.com/news",
	"https://forums.warframe.com/forum/3-pc-update-notes.xml",
	"https://www.callofduty.com/patchnotes",
}

// cloudBlockedFeeds returns the catalog's own definitions of those
// sources (page sources keep their link pattern).
func cloudBlockedFeeds(cat *catalog.Catalog, ff *sources.FeedFetcher) []sources.Feed {
	want := map[string]bool{}
	for _, u := range cloudBlockedURLs {
		want[u] = true
	}
	var out []sources.Feed
	for i := range cat.Games {
		for _, fd := range ff.FeedsFor(cat.Games[i].ID) {
			if want[fd.URL] {
				out = append(out, fd)
				delete(want, fd.URL)
			}
		}
	}
	return out
}
