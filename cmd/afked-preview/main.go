// afked-preview renders the overlay layout to SVG on any OS, for design review
// and visual checks without a Windows machine.
//
//	go run ./cmd/afked-preview -out docs/design
package main

import (
	"afked/internal/catalog"
	"afked/internal/resources"
	"bytes"
	"encoding/base64"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"afked/internal/briefing"
	"afked/internal/images"
	"afked/internal/layout"
	"afked/internal/sources"
	"afked/internal/store"
)

func main() {
	out := flag.String("out", "preview", "output directory")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	now := time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)
	m := layout.ApproxMeasurer{}
	write := func(name string, L layout.Layout, scroll float64) {
		p := filepath.Join(*out, name)
		if err := os.WriteFile(p, []byte(L.SVG(scroll)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s  %.0fx%.0f  content=%.0f maxScroll=%.0f\n", p, L.W, L.H, L.ContentH, L.MaxScroll)
	}
	b := briefing.Demo(now)
	// Signature loading animation: frames while gathering, then completion.
	{
		lb := b
		lb.State = briefing.StateLoading
		lb.LoadingIntro, lb.LoadingPhrases = "", []string{"Standing in Reddit. Not standing in fire.", "Doing the side quests so you don't have to."}
		for _, f := range []struct {
			name  string
			t, rt float64
			ready bool
		}{{"a", 0.9, 0, false}, {"b", 2.0, 0, false}, {"c", 3.6, 0.6, true}, {"d", 4.0, 1.0, true}, {"e", 4.3, 1.3, true}, {"f", 4.8, 1.8, true}} {
			write("loading-"+f.name+".svg", layout.Build(lb, layout.UIState{AnimT: f.t, ReadyT: f.rt, Ready: f.ready}, m, 640, 900, now), 0)
			write("light-loading-"+f.name+".svg", layout.Build(lb, layout.UIState{AnimT: f.t, ReadyT: f.rt, Ready: f.ready, Light: true}, m, 640, 900, now), 0)
		}
		db := b
		db.Tags = []string{"shooter"}
		db.MyGames = []briefing.GameRef{{Key: "g", Name: "Starfall Arena", Current: true}, {Key: "h", Name: "Skyward Tactics", LastPlayed: now.AddDate(0, 0, -3)}, {Key: "i", Name: "Hollow Reach", LastPlayed: now.AddDate(0, -2, 0)}}
		write("overlay-drawer.svg", layout.Build(db, layout.UIState{DrawerT: 1, Hover: layout.HoverKey{Action: layout.ActNav, Index: layout.NavVideos}}, m, 760, 900, now), 0)
		write("overlay-mygames.svg", layout.Build(db, layout.UIState{Page: layout.PageGames}, m, 760, 600, now), 0)
		write("overlay-full-shooter.svg", layout.Build(db, layout.UIState{}, m, 900, 1000, now), 0)
		write("overlay-tab-videos.svg", layout.Build(db, layout.UIState{Tab: 6}, m, 760, 900, now), 0)
		write("overlay-tab-events.svg", layout.Build(db, layout.UIState{Tab: layout.TabEvents}, m, 760, 900, now), 0)
		srows := []layout.SettingRow{
			{Group: "General", Label: "Pause all briefings", Toggle: true, Cmd: 20},
			{Group: "General", Label: "Start with Windows", Toggle: true, On: true, Cmd: 21},
			{Group: "General", Label: "Shortcut to reopen or close AFKed", Desc: "Works anywhere, even in game.", Choices: []layout.SettingChoice{{Label: "Alt+Shift+A", Cmd: 2, On: true}, {Label: "Ctrl+Shift+A", Cmd: 3}, {Label: "Ctrl+Alt+A", Cmd: 4}, {Label: "Off", Cmd: 5}}},
			{Group: "Briefings", Label: "Automatic briefings for Starfall Arena", Toggle: true, On: true, Cmd: 1},
			{Group: "Briefings", Label: "When I relaunch a game soon after", Desc: "Within 3 hours of your last briefing.", Choices: []layout.SettingChoice{{Label: "Always show the briefing", Cmd: 22, On: true}, {Label: "Only if something's new", Cmd: 23}}},
			{Group: "Briefings", Label: "Show new stories and reading time", Desc: "Under the game's name.", Toggle: true, On: true, Cmd: 24},
			{Group: "Briefings", Label: "Mark stories that changed since you read them", Toggle: true, On: true, Cmd: 25},
			{Group: "Appearance", Label: "Theme", Choices: []layout.SettingChoice{{Label: "Dark", Cmd: 26, On: true}, {Label: "Light", Cmd: 27}}},
			{Group: "Appearance", Label: "Size", Desc: "Or drag the overlay's inner edge.", Choices: []layout.SettingChoice{{Label: "Compact", Cmd: 28}, {Label: "Standard", Cmd: 29, On: true}, {Label: "Large", Cmd: 30}}},
			{Group: "Appearance", Label: "Position", Desc: "Or hold Ctrl and drag the overlay anywhere.", Choices: []layout.SettingChoice{{Label: "Top right", Cmd: 6, On: true}, {Label: "Top left", Cmd: 7}, {Label: "Bottom right", Cmd: 8}, {Label: "Bottom left", Cmd: 9}}},
			{Group: "Appearance", Label: "Larger text", Toggle: true, Cmd: 10},
			{Group: "Privacy & data", Label: "Privacy", Desc: "What AFKed stores, and what it never does.", Cmd: 31},
			{Group: "Privacy & data", Label: "Open data folder", Cmd: 32},
			{Group: "Privacy & data", Label: "Save diagnostics for support", Desc: "A zip on your Desktop. Nothing is sent.", Cmd: 33},
			{Group: "Advanced", Label: "Deep detection for unknown games", Toggle: true, Cmd: 34},
			{Group: "Advanced", Label: "Reset what AFKed has learned", Cmd: 11},
		}
		write("minimized.svg", layout.Build(db, layout.UIState{Minimized: true}, m, 760, 900, now), 0)
		write("overlay-settings.svg", layout.Build(db, layout.UIState{Page: layout.PageSettings, Settings: srows}, m, 760, 1700, now), 0)
		rb := db
		rb.Note, rb.NoteKind = "Already caught up · checked just now", "caughtup"
		write("overlay-refreshed.svg", layout.Build(rb, layout.UIState{HotkeyHint: "Alt+Shift+A reopens AFKed"}, m, 760, 700, now), 0)
		write("loading-switch-game.svg", layout.Build(db, layout.UIState{TransitionTo: "Skyward Tactics", Ready: true, ReadyT: layout.TransitionStart + 0.45}, m, 640, 700, now), 0)
		sb := db
		sb.Tags = []string{"shooter"}
		write("overlay-search.svg", layout.Build(sb, layout.UIState{Page: layout.PageSearch, Query: "recoil", SearchFocus: true}, m, 760, 800, now), 0)
		write("overlay-search-empty.svg", layout.Build(sb, layout.UIState{Page: layout.PageSearch, Query: "jetpack", SearchFocus: true}, m, 760, 600, now), 0)
		// Creators tab (fictional creators; links shown as they'd appear).
		crb := db
		crb.Creators = []briefing.Creator{
			{Name: "LoadoutLab", Videos: 6, Views: 4200000, Latest: now.Add(-5 * time.Hour), Index: -1, Links: [][2]string{{"YouTube", "https://www.youtube.com/@example"}, {"Twitch", "https://www.twitch.tv/example"}, {"X", "https://x.com/example"}, {"Discord", "https://discord.gg/example"}}},
			{Name: "ArenaCoach", Videos: 3, Views: 1500000, Latest: now.Add(-30 * time.Hour), Index: -1, Pending: true, Links: [][2]string{{"YouTube", "https://www.youtube.com/@example2"}}},
		}
		for i := 3; i <= 25; i++ {
			crb.Creators = append(crb.Creators, briefing.Creator{Name: fmt.Sprintf("Creator %d", i), Videos: 30 - i, Views: 1600000 - i*50000, Latest: now.Add(-time.Duration(i) * 7 * time.Hour), Index: -1, Pending: true, Links: [][2]string{{"YouTube", fmt.Sprintf("https://www.youtube.com/channel/example%d", i)}}})
		}
		write("creators-760.svg", layout.Build(crb, layout.UIState{Tab: layout.TabCreators}, m, 760, 900, now), 0)
		write("creators-400.svg", layout.Build(crb, layout.UIState{Tab: layout.TabCreators}, m, 400, 900, now), 0)
		// Navigation handoff (v0.40.0): seven tabs, Watch, favorites, drawer,
		// narrow widths, quick resize.
		favs := []store.FavCreator{
			{Key: "youtube:@loadoutlab", Platform: "youtube", Name: "LoadoutLab", URL: "https://www.youtube.com/@example", Games: []string{db.GameName, "Skyward Tactics"}, LatestTitle: "Best settings after the patch", LatestURL: "https://youtu.be/example", LatestAt: now.Add(-5 * time.Hour), LatestGame: db.GameName},
			{Key: "youtube:@quietquests", Platform: "youtube", Name: "QuietQuests", URL: "https://www.youtube.com/@example3", Games: []string{"Oblivion Remastered"}, LatestTitle: "Every hidden quest you missed", LatestURL: "https://youtu.be/example3", LatestAt: now.Add(-50 * time.Hour), LatestGame: "Oblivion Remastered"},
		}
		write("nav-catchup-760.svg", layout.Build(crb, layout.UIState{FavCreators: favs}, m, 760, 1400, now), 0)
		write("nav-watch-760.svg", layout.Build(crb, layout.UIState{Tab: layout.TabWatch, FavCreators: favs}, m, 760, 1400, now), 0)
		write("nav-favorites-760.svg", layout.Build(crb, layout.UIState{Tab: layout.TabWatch, TabFilter: "fav", FavCreators: favs}, m, 760, 900, now), 0)
		write("nav-favorites-empty-760.svg", layout.Build(crb, layout.UIState{Tab: layout.TabWatch, TabFilter: "fav"}, m, 760, 700, now), 0)
		dsb := crb
		dsb.MyGames = []briefing.GameRef{{Key: crb.GameKey, Name: crb.GameName, Current: true}, {Key: "bnet-wow@forever", Name: "WoW Forever", LastPlayed: now.AddDate(0, 0, -1)},
			{Key: "steam-730", Name: "Counter-Strike 2", LastPlayed: now.AddDate(0, 0, -3)}, {Key: "steam-2623190", Name: "The Elder Scrolls IV: Oblivion Remastered", LastPlayed: now.AddDate(0, 0, -9)}}
		write("discover-760.svg", layout.Build(dsb, layout.UIState{Page: layout.PageDiscover}, m, 760, 900, now), 0)
		wb := crb
		wb.TopVideos = wb.TopVideos[:min(2, len(wb.TopVideos))]
		write("watch-few-760.svg", layout.Build(wb, layout.UIState{Tab: layout.TabWatch}, m, 760, 1100, now), 0)
		write("nav-drawer-760.svg", layout.Build(crb, layout.UIState{DrawerT: 1}, m, 760, 900, now), 0)
		write("nav-narrow-440.svg", layout.Build(crb, layout.UIState{Tab: layout.TabWatch, FavCreators: favs}, m, 440, 1100, now), 0)
		write("resize-grip-760.svg", layout.Build(crb, layout.UIState{ResizeEdge: "left", Hover: layout.HoverKey{Action: layout.ActResize}}, m, 760, 700, now), 0)
		write("resize-menu-760.svg", layout.Build(crb, layout.UIState{ProfileOpen: true, OverlayWidth: 760, ResizeEdge: "left"}, m, 760, 700, now), 0)
		// Quiet game: nothing new in months, history from the archive.
		qi := []sources.Item{
			{ID: "q1", Title: "Update 1.4: stability and performance fixes", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -3, -12), URL: "https://example.com/q1", Source: "Steam News", Highlights: []string{"Fixed save corruption on PC", "Improved frame pacing in the Imperial City"}},
			{ID: "q2", Title: "Update 1.3 adds ultrawide support", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -5, 0), URL: "https://example.com/q2", Source: "Steam News"},
			{ID: "q3", Title: "Hotfix for crashes on launch", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -9, 0), URL: "https://example.com/q3", Source: "Steam News"},
		}
		qb := briefing.Build(briefing.Input{GameKey: "steam-2623190", GameName: "The Elder Scrolls IV: Oblivion Remastered", Items: qi, Now: now, CachedAt: now, Settings: store.DefaultSettings(),
			Game: &store.GameState{Launches: 8, LastEnd: now.AddDate(0, 0, -2)}})
		write("quiet-archive-760.svg", layout.Build(qb, layout.UIState{}, m, 760, 1200, now), 0)
		// Resources: real registry and catalog, several games and editions.
		if rc, err := catalog.Load(); err == nil {
			rb := func(key, name string) briefing.Briefing {
				var cm []catalog.Community
				if g := rc.LookupKey(key); g != nil {
					cm = g.Communities
				}
				return briefing.Briefing{GameKey: key, GameName: name, Resources: resources.For(key, rc, cm)}
			}
			wr := rb("bnet-wow@retail", "World of Warcraft")
			fav := resources.Prefs{Favorites: map[string]bool{"raidbots": true, "warcraftlogs": true}}
			write("resources-wow-retail-760.svg", layout.Build(wr, layout.UIState{Page: layout.PageResources, ResPrefs: fav}, m, 760, 1500, now), 0)
			write("resources-wow-classic-440.svg", layout.Build(rb("bnet-wow@classic", "WoW Classic"), layout.UIState{Page: layout.PageResources}, m, 440, 1300, now), 0)
			write("resources-poe2-760.svg", layout.Build(rb("ggg-poe2", "Path of Exile 2"), layout.UIState{Page: layout.PageResources}, m, 760, 1300, now), 0)
			write("resources-portal2-440.svg", layout.Build(rb("steam-620", "Portal 2"), layout.UIState{Page: layout.PageResources}, m, 440, 1100, now), 0)
			write("resources-filter-760.svg", layout.Build(wr, layout.UIState{Page: layout.PageResources, ResIntent: "analyze gameplay", Query: "logs", SearchFocus: true}, m, 760, 900, now), 0)
			write("resources-light-760.svg", layout.Build(rb("steam-730", "Counter-Strike 2"), layout.UIState{Page: layout.PageResources, Light: true}, m, 760, 1100, now), 0)
			write("nav-toolkit-760.svg", layout.Build(wr, layout.UIState{Tab: layout.TabToolkit, ResPrefs: fav}, m, 760, 1500, now), 0)
			write("toolkit-forever-760.svg", layout.Build(rb("bnet-wow@forever", "WoW Forever"), layout.UIState{Tab: layout.TabToolkit}, m, 760, 1500, now), 0)
			write("nav-toolkit-440.svg", layout.Build(wr, layout.UIState{Tab: layout.TabToolkit}, m, 440, 1300, now), 0)
			write("resources-drawer-760.svg", layout.Build(wr, layout.UIState{Page: layout.PageResources, DrawerT: 1}, m, 760, 900, now), 0)
		}
		// Light mode (Settings › Appearance).
		write("light-overview-760.svg", layout.Build(db, layout.UIState{Light: true}, m, 760, 1600, now), 0)
		write("light-overview-400.svg", layout.Build(db, layout.UIState{Light: true, Depth: layout.DepthQuick}, m, 400, 1200, now), 0)
		write("light-settings-760.svg", layout.Build(db, layout.UIState{Light: true, Page: layout.PageSettings, Settings: srows}, m, 760, 900, now), 0)
		// Intelligence 2.0: the Overview at each depth (same data).
		write("overview-quick-760.svg", layout.Build(db, layout.UIState{Depth: layout.DepthQuick}, m, 760, 2000, now), 0)
		write("overview-sweaty-760.svg", layout.Build(db, layout.UIState{Depth: layout.DepthSweaty}, m, 760, 1400, now), 0)
		write("overview-quick-400.svg", layout.Build(db, layout.UIState{Depth: layout.DepthQuick}, m, 400, 2000, now), 0)
		// AFKed Pulse: the "Make AFKed Better" page (empty, composing with
		// technical details previewed, sent).
		write("pulse-empty-440.svg", layout.Build(sb, layout.UIState{Page: layout.PageFeedback, SearchFocus: true}, m, 440, 900, now), 0)
		write("pulse-compose-760.svg", layout.Build(sb, layout.UIState{Page: layout.PageFeedback, SearchFocus: true, Pulse: layout.PulseUI{Cat: 1, Diag: true,
			Text:    "Give me a catch-up mode for when I've been away for months.\nSomething like the top 5 things that changed since I last played.",
			Preview: "{\n  \"id\": \"5f0c…\",\n  \"category\": \"feature\",\n  \"text\": \"Give me a catch-up mode…\",\n  \"appVersion\": \"0.38.0\",\n  \"installId\": \"a1b2…\",\n  \"diagnostics\": {\n    \"gameId\": \"steam-1172470\",\n    \"section\": \"Overview\",\n    \"os\": \"Windows 11 (26100)\"\n  }\n}"}}, m, 760, 1100, now), 0)
		write("pulse-sent-440.svg", layout.Build(sb, layout.UIState{Page: layout.PageFeedback, Pulse: layout.PulseUI{Sent: "Feedback received. XP earned."}}, m, 440, 700, now), 0)
		write("overlay-tab-reddit-links.svg", layout.Build(db, layout.UIState{Tab: 5}, m, 760, 900, now), 0)
		// Meta V2: Overview picks and the Meta tab with an expanded build.
		for _, w := range []float64{760, 440} {
			write(fmt.Sprintf("meta-v2-overview-%d.svg", int(w)), layout.Build(db, layout.UIState{}, m, w, 1600, now), 0)
			write(fmt.Sprintf("meta-v2-tab-%d.svg", int(w)), layout.Build(db, layout.UIState{Tab: layout.MetaTabIndex(), BuildOpen: 1}, m, w, 1800, now), 0)
		}
		// Community tab with a ranked top-servers list (fixture names only).
		cb := db
		cb.Communities = []briefing.Link{
			{Group: "Discord", Label: briefing.CommunityLabel("Starfall Arena", 1_240_000, true), URL: "https://discord.gg/example1"},
			{Group: "Discord", Label: briefing.CommunityLabel("Starfall Competitive", 312_000, false), URL: "https://discord.gg/example2"},
			{Group: "Discord", Label: briefing.CommunityLabel("Starfall Builds Hub", 88_400, false), URL: "https://discord.gg/example3"},
			{Group: "Discord", Label: briefing.CommunityLabel("Starfall LFG", 41_000, false), URL: "https://discord.gg/example4"},
			{Group: "Discord", Label: briefing.CommunityLabel("Starfall Modding", 9_800, false), URL: "https://discord.gg/example5"},
		}
		for _, t := range layout.GameTabs(cb) {
			if t.Label == "Community" {
				write("overlay-tab-community.svg", layout.Build(cb, layout.UIState{Tab: t.ID}, m, 760, 1000, now), 0)
			}
		}
		nb := lb
		nb.LoadingIntro, nb.NewGame = "New game unlocked: Starfall Arena.", true
		write("loading-newgame.svg", layout.Build(nb, layout.UIState{AnimT: 0.6}, m, 560, 900, now), 0)
	}
	// Images: only real, cached pictures are drawn; the fictional demo has
	// none, so previews show the text-card design (directive §28).
	tmp, _ := os.MkdirTemp("", "afked-img")
	defer os.RemoveAll(tmp)
	ic := images.New(tmp)
	layout.SVGImage = func(u string) string {
		img, ok := ic.Get(u)
		if !ok {
			return ""
		}
		var buf bytes.Buffer
		png.Encode(&buf, img)
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	}
	withImg := layout.UIState{HasImage: ic.Has, Full: true}
	write("overlay-launch-760.svg", layout.Build(b, layout.UIState{HasImage: ic.Has}, m, 760, 1100, now), 0)
	write("overlay-launch-760-full-scroll.svg", layout.Build(b, layout.UIState{HasImage: ic.Has}, m, 760, 4000, now), 0)
	write("overlay-launch-400.svg", layout.Build(b, layout.UIState{HasImage: ic.Has}, m, 400, 1400, now), 0)
	write("overlay-launch-caught-up.svg", layout.Build(briefing.DemoCaughtUp(now), layout.UIState{}, m, 760, 900, now), 0)
	write("overlay-wide-images.svg", layout.Build(b, withImg, m, 760, 2600, now), 0)
	write("overlay-wide-media.svg", layout.Build(b, layout.UIState{HasImage: ic.Has, Tab: 6, Full: true}, m, 760, 1400, now), 0)
	write("overlay-wide-meta.svg", layout.Build(b, layout.UIState{HasImage: ic.Has, Tab: 2, Full: true}, m, 760, 1400, now), 0)
	write("overlay-wide-adslot-preview.svg", layout.Build(b, layout.UIState{HasImage: ic.Has, PreviewAdSlot: true, Full: true}, m, 760, 1500, now), 0)
	write("overlay-wide-images-updates.svg", layout.Build(b, layout.UIState{HasImage: ic.Has, Tab: 8, Full: true}, m, 760, 1600, now), 0)
	write("overlay-wide-overview.svg", layout.Build(b, layout.UIState{}, m, 760, 1000, now), 0)
	write("overlay-wide-overview-full.svg", layout.Build(b, layout.UIState{}, m, 760, 2400, now), 0)
	write("overlay-wide-tab-dev.svg", layout.Build(b, layout.UIState{Tab: 7}, m, 760, 1000, now), 0)
	write("overlay-wide-tab-updates.svg", layout.Build(b, layout.UIState{Tab: 1}, m, 760, 1000, now), 0)
	write("overlay-wide-caught-up.svg", layout.Build(briefing.DemoCaughtUp(now), layout.UIState{}, m, 760, 1000, now), 0)
	write("overlay-briefing.svg", layout.Build(b, layout.UIState{}, m, 400, 820, now), 0)
	st := layout.UIState{Expanded: map[int]bool{1: true}, Hover: layout.HoverKey{Action: layout.ActDismiss}}
	L := layout.Build(b, st, m, 400, 820, now)
	write("overlay-scrolled-expanded.svg", L, L.MaxScroll)
	write("overlay-sponsored-slot.svg", layout.Build(briefing.DemoWithSponsor(now), layout.UIState{}, m, 400, 820, now), 0)
	write("overlay-caught-up.svg", layout.Build(briefing.DemoCaughtUp(now), layout.UIState{}, m, 400, 820, now), 0)

	// Shared chrome (layout refinement 2026-12-07): every overlay size
	// (compact 400, larger text ≈ 320 logical, standard 760, large 900) and
	// every footer state, plus the profile menu, tooltip and focus ring.
	for _, w := range []float64{320, 400, 760, 900} {
		write(fmt.Sprintf("chrome-%d.svg", int(w)), layout.Build(b, layout.UIState{HasImage: ic.Has}, m, w, 700, now), 0)
	}
	rf := b
	rf.State, rf.Complete = briefing.StateRefreshing, false
	write("chrome-footer-refreshing.svg", layout.Build(rf, layout.UIState{ProgDone: 12, ProgTotal: 31}, m, 760, 700, now), 0)
	cb := b
	cb.State, cb.Complete, cb.Offline = briefing.StateCached, false, true
	write("chrome-footer-cached.svg", layout.Build(cb, layout.UIState{}, m, 760, 700, now), 0)
	ob := cb
	ob.NoNetwork = true
	write("chrome-footer-offline.svg", layout.Build(ob, layout.UIState{}, m, 400, 700, now), 0)
	write("chrome-footer-caughtup.svg", layout.Build(briefing.DemoCaughtUp(now), layout.UIState{}, m, 760, 700, now), 0)
	write("chrome-profile-menu.svg", layout.Build(b, layout.UIState{ProfileOpen: true, Hover: layout.HoverKey{Action: layout.ActLock}}, m, 760, 700, now), 0)
	write("chrome-tooltip.svg", layout.Build(b, layout.UIState{Hover: layout.HoverKey{Action: layout.ActSearch}}, m, 760, 700, now), 0)
	write("chrome-focus.svg", layout.Build(b, layout.UIState{FocusOn: true, Focus: layout.HoverKey{Action: layout.ActRefresh}}, m, 760, 700, now), 0)
	// Orbital Collapse frames (60 fps) for the dismissal preview video.
	if os.Getenv("AFKED_EXIT_FRAMES") != "" {
		for k := 0; k <= 45; k++ {
			sec := float64(k) / 60
			write(fmt.Sprintf("exit-%03d.svg", k), layout.Build(b, layout.UIState{Exiting: true, ExitT: sec, HasImage: ic.Has}, m, 760, 900, now), 0)
		}
	}
	// In-app reader (In-App Content Consumption Mandate).
	for i := range b.Stories {
		if i == 0 || b.Stories[i].Category == "video" {
			write(fmt.Sprintf("reader-%d.svg", i), layout.Build(b, layout.UIState{Reader: i + 1, HasImage: ic.Has}, m, 760, 1400, now), 0)
		}
	}
	if b.LatestPatch != nil {
		write("reader-patch.svg", layout.Build(b, layout.UIState{Reader: layout.ReaderPatch}, m, 760, 1400, now), 0)
	}
	write("chrome-unlocked.svg", layout.Build(b, layout.UIState{Unlocked: true}, m, 760, 700, now), 0)
}
