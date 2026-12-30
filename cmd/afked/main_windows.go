// AFKed for Windows. Game time is for gaming. Not catching up.
// Install once, launch a game, see what you missed, get back to playing.
package main

import (
	"afked/internal/brand"
	"afked/internal/browserwin"
	"afked/internal/buildlab"
	"afked/internal/discordapp"
	"afked/internal/feedback"
	"afked/internal/hotkey"
	"afked/internal/images"
	"afked/internal/intel"
	"afked/internal/layout"
	"afked/internal/notify"
	"afked/internal/resources"
	"afked/internal/safe"
	"afked/internal/sponsor"
	"afked/internal/update"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"afked/internal/app"
	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/detect"
	"afked/internal/overlay"
	"afked/internal/sources"
	"afked/internal/store"
	"afked/internal/tray"
	"afked/internal/winapi"
	"afked/internal/xp"
)

var (
	version = "0.95.2"
	commit  = "unknown" // set by the build: -X main.commit=<sha>
)

const appName = "AFKed"

// Tray menu command IDs.
const (
	cmdShow = iota + 100
	cmdPause
	cmdDemo
	cmdAutostart
	cmdUnmute
	cmdData
	cmdQuit
	cmdUpdates
	cmdDiagnostics
	cmdPrivacy
	cmdLargerText
	cmdDeep
	cmdClearData
	cmdReset
	cmdCornerTR
	cmdRelaunchNew
	cmdRelaunchAlways
	cmdReadTime
	cmdUpdatedBadges
	cmdCornerCenter
	cmdCornerTL
	cmdCornerBR
	cmdCornerBL
	cmdSize320
	cmdSize400
	cmdSize480
	cmdFullscreenNotice
	cmdGameBriefings // automatic briefings for the current game
	cmdHotkeyDefault
	cmdHotkeyCtrlShift
	cmdHotkeyCtrlAlt
	cmdHotkeyCustom // record a custom shortcut
	cmdResetPersonal
	cmdSettingsAlt // reserved
	cmdPulseReset  // AFKed Pulse: new random feedback ID
	cmdThemeDark   // Appearance: dark (default)
	cmdThemeLight  // Appearance: light
	cmdMiniSame    // minimized icon: the overlay's own corner
	cmdMiniTR
	cmdMiniBR
	cmdMiniBL
	cmdMiniTL
	cmdMiniTools // minimized icon: show starred Toolkit sites
	cmdPlayMinimize
	cmdStartFull
	cmdStartMini
	cmdExitKeep
	cmdExitMinimize
	cmdXPToggle
	cmdPlayClose
	cmdNotifyAll
	cmdNotifyCustom
	cmdNotifyOff
	cmdNotifySound
	cmdMoveCtrl
	cmdMoveAlt
	cmdMoveShift
	cmdMiniCompact
	cmdCloseTray // v0.71 P0.7: the header X
	cmdClosePill
	cmdCloseQuit
	cmdPlayQuit
	cmdQuietHours // v0.71 P0.8
	cmdAlertsLow
	cmdAlertsNormal
	cmdAlertsNone
	cmdSponsored
	cmdResetTips
	cmdEdge // v0.71 PR-6c (beta)
)

const privacyText = "AFKed runs on this PC only.\n\n" +
	"• No account, no sign-in, no telemetry.\n" +
	"• Nothing about you is sent. Feedback from Help make AFKed better leaves this PC only when you press Send, with technical details only if you tick the box (you see exactly what's sent first).\n" +
	"• It reads launcher libraries and Windows' game list to recognise games, and the running process list. It never reads game memory, injects, captures your screen or automates anything.\n" +
	"• News is fetched directly from official sources (Steam News) for the games you play.\n" +
	"• Your settings, history and cached stories stay in your data folder and can be cleared from Settings."

func main() {
	demo := flag.Bool("demo", false, "show a sample briefing for a fictional game")
	demoCaught := flag.Bool("demo-caughtup", false, "show the compact caught-up state")
	background := flag.Bool("background", false, "started by Windows at login")
	showVersion := flag.Bool("version", false, "print version")
	doUninstall := flag.Bool("uninstall", false, "uninstall AFKed (program, startup entry and local data)")
	doCleanup := flag.Bool("cleanup", false, "internal: finish uninstall")
	portable := flag.Bool("portable", false, "run from the current folder without installing")
	selfTest := flag.String("selftest", "", "run diagnostics, write screenshots + report to this folder, exit (installs nothing)")
	_ = flag.Bool("installed", false, "internal: started by the installer")
	soak := flag.Int("soak", 0, "internal (crash hunt, B136): open every catalog game's briefing in turn for this many minutes, then exit")
	afterUpdate := flag.Bool("after-update", false, "internal: started by an automatic update")
	flag.Parse()
	_ = background
	if *showVersion {
		fmt.Println(appName, version)
		return
	}
	if *selfTest != "" {
		runtime.LockOSThread()
		winapi.EnablePerMonitorDPI()
		os.Exit(runSelfTest(*selfTest))
	}
	if *doCleanup {
		cleanup(flag.Args())
		return
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	dataDir := filepath.Join(base, appName)
	exe, _ := os.Executable()
	packaged := winapi.IsPackaged() // Microsoft Store (MSIX) build
	if *afterUpdate {
		finishUpdate(exe) // the previous version exits; its file is removed
	}
	if *doUninstall {
		if !packaged {
			uninstall(exe, dataDir)
		}
		return
	}
	if !*portable && !packaged {
		extra := ""
		if *demo {
			extra = "--demo"
		}
		if ensureInstalled(exe, extra) {
			return // the installed copy is now running
		}
	}

	// All windows live on this OS thread with one message loop.
	runtime.LockOSThread()
	winapi.EnablePerMonitorDPI()
	if !winapi.SingleInstance(`Local\AFKed.SingleInstance`) {
		return
	}

	st, err := store.Open(dataDir)
	if err != nil {
		return
	}
	logf := openLog(dataDir)
	cleanExit := captureCrashes(dataDir, logf)
	st.AppVersion, st.Logf = version, logf // state migrations (v0.71 P0.1)
	xp.SetInstallSalt(st.InstallSalt())    // signed XP history (v0.71 P0.4)
	_, statErr := os.Stat(filepath.Join(dataDir, "settings.json"))
	firstRun := os.IsNotExist(statErr)

	cat, err := catalog.Load()
	if err != nil {
		logf("catalog: %v", err)
		return
	}
	watcher := detect.NewWatcher(winSystem{}, cat)
	watcher.DeepInspection = st.LoadSettings().DeepDetection
	ov := &overlay.Overlay{}
	// Automatic refresh rules: when each source was last read, kept on
	// disk so restarts don't reset the intervals.
	sources.DefaultSchedule.Path = filepath.Join(st.Dir(), "refresh-schedule.json")
	sn := sources.NewSteamNews()
	sn.PatchTags = true // source intel B1-02
	sn.NewsApp = cat.NewsAppFor
	steam := sources.NewGuard(sn, "steam-news")
	steam.Disabled = cat.SourceDisabled
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	feeds.Disabled = cat.SourceDisabled // per-source kill switch (reddit, youtube, site IDs)
	feedGuard := sources.NewGuard(feeds, "game-feeds")
	feedGuard.Disabled = cat.SourceDisabled
	// Top videos from any creator (YouTube Data API, built daily in CI and
	// served on afked.ai: no key or YouTube call here). Empty until the
	// daily job publishes the file.
	topv := &sources.TopVideos{File: &sources.DataFile{ID: "top-videos", URL: "https://afked.ai/data/top-videos.json", Path: filepath.Join(st.Dir(), "top-videos.json"), TTL: sources.TopVideosTTL, Disabled: cat.SourceDisabled,
		// A release candidate's Watch data, put there by the test kit's
		// USE-KIT-WATCH-DATA.cmd and removed by STOP-KIT-WATCH-DATA.cmd.
		Override: filepath.Join(st.Dir(), "top-videos.test.json"), Logf: logf}}
	a := app.New(st, watcher, ov, steam, feedGuard, topv)
	a.TopVideoData = topv.File.Bytes
	a.GUIResources = func() string {
		g, u := winapi.GuiResources()
		return fmt.Sprintf("gdi %d, user %d", g, u)
	}
	imgCache := images.New(filepath.Join(st.Dir(), "images"))
	a.Images = imgCache
	ov.Images = imgCache
	ov.Logf = func(f string, x ...any) { a.Log(f, x...) }
	// Sponsorship (local config; empty and off in public builds).
	a.Partners, a.SponsorPreview = sponsor.Builtin(), sponsor.PreviewBuild()
	for _, sp := range a.Partners.Sponsors { // bundled partner logos into the image cache
		if b := sponsor.Embedded(sp.Logo); b != nil && !imgCache.Has(sp.Logo) {
			if err := imgCache.Store(sp.Logo, b); err != nil {
				logf("partner logo: %v", err)
			}
		}
	}
	a.OffTopic = cat.OffTopic
	a.GameStatus = func(key string) *catalog.GameStatus {
		if g := cat.LookupKey(key); g != nil {
			return g.Status
		}
		return nil
	}
	a.Relevant = func(key, ed string, chosen []string, items []sources.Item) []sources.Item {
		return sources.Relevant(cat, key, ed, chosen, items)
	}
	a.InScope = sources.ScopeFilter(cat) // v0.71 P0.2: a title's own stories
	xp.MasteryKey = cat.MasteryKey       // a hub's titles share its mastery
	a.GroupKey = cat.MasteryKey          // and one My Games entry
	a.GameTags = func(key string) []string {
		if g := cat.LookupKey(key); g != nil {
			return g.Tags
		}
		return nil
	}
	// The player's profile: Steam persona + cached avatar, read locally.
	a.Profile = func() briefing.Profile {
		p := detect.SteamProfile(winSystem{}.SteamPath())
		pr := briefing.Profile{Name: p.Name, Avatar: p.Avatar, Games: len(watcher.Library(time.Now()))}
		if pr.Avatar != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			imgCache.Prefetch(ctx, []string{pr.Avatar}) // local file: instant
			cancel()
		}
		return pr
	}
	// The fictional demo has no pictures: text cards, never placeholders.
	showDemo := func() { ov.Show(briefing.Demo(time.Now())) }
	// Game Discovery: similar catalog games the player doesn't have
	// (DiscoverCount; was 3).
	a.Discover = func(key string) []intel.Suggestion {
		owned := map[string]bool{}
		for _, ig := range watcher.Library(time.Now()) {
			if g := cat.LookupKey(ig.Key); g != nil {
				owned[g.ID] = true
			}
		}
		return intel.Recommend(cat, key, owned, DiscoverCount)
	}
	a.Log = logf
	feeds.OnError = func(key string, fd sources.Feed, err error) { logf("feed %s for %s: %v", fd.Name, key, err) }
	feeds.OnLate = func(key string) { safe.Go("late sources", func() { a.LateSources(key) }) }
	// Automatic updates: off for Store builds and until the key is built in.
	upd := &updater{exe: exe, logf: logf, idle: func() bool { return !a.Playing() && !winapi.IsWindowVisible(ov.Window()) }}
	if !packaged && update.PublicKey != "" {
		safe.Go("upd.run", func() { upd.run(context.Background()) })
	}
	a.Opener = winapi.OpenURL
	ov.Settings = func() store.OverlaySettings { return a.Settings().Overlay }
	ov.TextScale = func() float64 {
		if a.Settings().LargerText {
			return 1.15
		}
		return 1
	}
	ov.GamePID = func() uint32 {
		if g := watcher.Active(); g != nil {
			return g.PID
		}
		return 0
	}
	ov.CB = overlay.Callbacks{Dismiss: a.Dismiss, Presenter: a.OpenPresenter, Closing: a.ClosingShown, Expanded: a.Expanded, Open: a.OpenStory, Read: a.ReadStory, Metric: a.Metric, Viewed: a.Viewed, SetShow: a.SetGameShow,
		OpenGame: func(key string) { go a.ShowGame(key) }, IntelPrefs: a.SetIntelPrefs,
		XP: a.XPState, XPGain: a.XPGain, XPEquip: a.XPEquip, XPUnequip: a.XPUnequip, XPPrestige: a.XPPrestige, XPCelebrations: a.XPCelebrations, Shared: a.Shared, Activity: a.Activity}
	// Build Lab (ADR-0023).
	var labAll []app.LabGameInfo
	for _, g := range cat.Playable() {
		li := app.LabGameInfo{Key: g.ID, Name: g.Name, Tags: g.Tags}
		if p := catalog.ProfileFor(g.ID); p != nil {
			for _, t := range p.Topics() {
				li.Kinds = append(li.Kinds, t.Kind)
			}
			for _, md := range p.Modes {
				li.Modes = append(li.Modes, md.Name)
			}
		}
		labAll = append(labAll, li)
		for _, e := range g.Editions {
			if p := catalog.ProfileFor(g.ID + "@" + e.ID); p != nil {
				ei := app.LabGameInfo{Key: g.ID + "@" + e.ID, Name: e.Name, Tags: g.Tags}
				for _, t := range p.Topics() {
					ei.Kinds = append(ei.Kinds, t.Kind)
				}
				labAll = append(labAll, ei)
			}
		}
	}
	sort.Slice(labAll, func(i, j int) bool { return strings.ToLower(labAll[i].Name) < strings.ToLower(labAll[j].Name) })
	ov.Lab = overlay.LabCallbacks{
		Library: a.Library, Save: a.SaveBuild, Duplicate: a.DuplicateBuild, Delete: a.DeleteBuild, Favorite: a.FavoriteBuild,
		Import: a.ImportBuild, UseTool: a.UseTool, Compared: a.BuildCompared, Shared: a.BuildShared,
		SaveFile: a.ExportBuildFile, SaveImage: a.ExportBuildImage,
		Games: func(cur string) []layout.LabGame {
			var out []layout.LabGame
			for _, g := range a.LabGames(cur, labAll) {
				out = append(out, layout.LabGame{Key: g.Key, Name: g.Name, Soon: g.Soon, Tags: g.Tags, Kinds: g.Kinds, Modes: g.Modes})
			}
			return out
		},
		Creators: func() []buildlab.Build { return nil }, // approved creator manifests only (none yet)
		Reveal:   func(p string) { winapi.OpenURL(filepath.Dir(p)) },
		Briefing: a.LabBriefing,
	}
	ov.Arcade = overlay.ArcadeCallbacks{
		Records: a.ArcadeRecords, Finish: a.ArcadeFinish, Save: a.ArcadeSave, SaveImage: a.ExportArcadeImage,
		Reveal: func(p string) { winapi.OpenURL(filepath.Dir(p)) },
	}
	a.Version = version
	a.OriginalRoster = xp.OriginalRoster
	a.Terms = func(key string) ([]string, []string) {
		if g := cat.LookupKey(key); g != nil {
			return sources.GameTermsForKey(cat, g, key)
		}
		return nil, nil
	}
	a.IntelProfile = cat.ProfileForKey
	a.Subreddits = func(key string) []string {
		if g := cat.LookupKey(key); g != nil {
			return g.Subreddits
		}
		return nil
	}
	a.Edge = sources.NewEdgeFetcher("AFKed/" + version + " (windows)")
	// Resources: bundled registry + universal links from the catalog.
	a.Resources = func(key string) []resources.Resource {
		var comms []catalog.Community
		if g := cat.LookupKey(key); g != nil {
			comms = cat.CommunitiesFor(key)
		}
		return resources.For(key, cat, comms)
	}
	a.ToolServes = func(id, key string) bool { return resources.ServesKey(id, key, cat) }
	a.ToolEditions = func(id, key string) (string, []string) {
		keys := resources.EditionKeys(id, key, cat)
		fam := ""
		if g := cat.LookupKey(key); g != nil {
			fam = resources.ShortFamily(g.Name)
		}
		return fam, keys
	}
	a.Communities = func(key string) []briefing.Link {
		var out []briefing.Link // top servers, verified in CI, most members first
		for _, c := range cat.CommunitiesFor(key) {
			out = append(out, briefing.Link{Group: "Discord", Label: briefing.CommunityLabel(c.Name, c.Members, c.Official), URL: c.URL})
		}
		return out
	}
	// Meta V2: OpenDota statistics for Dota 2 (cached, background refresh).
	od := &sources.OpenDota{Path: filepath.Join(st.Dir(), "opendota.json"), Disabled: cat.SourceDisabled}
	a.MetaStats = func(key string) *briefing.MetaStats { return metaStatsFor(key, od) }
	// League of Legends: official champion icons (Riot Data Dragon, no key).
	dd := &sources.DataDragon{Dir: st.Dir(), Disabled: cat.SourceDisabled}
	a.EntityIcons = func(key string) map[string]string {
		if key == "riot-lol" {
			return dd.ChampionIcons()
		}
		return nil
	}
	// Official publisher logos for games without Steam art (afked.ai/brand).
	bl := &sources.DataFile{ID: "afked-data", URL: "https://afked.ai/brand/index.json", Path: filepath.Join(st.Dir(), "brand-index.json"), TTL: 24 * time.Hour, Disabled: cat.SourceDisabled}
	a.BrandLogo = func(key string) string { return briefing.BrandLogoFor(bl.Bytes(), key) }
	ss := &sources.SteamSearch{Disabled: cat.SourceDisabled}
	a.SteamResolve = func(ctx context.Context, name string) (int, string, error) {
		app, err := ss.Resolve(ctx, name)
		if err != nil || app == nil {
			return 0, "", err
		}
		return app.ID, app.Name, nil
	}
	a.FixCandidates = func(ctx context.Context, q string) ([]briefing.GameRef, error) {
		return fixCandidates(ctx, cat, ss, q)
	}
	a.Family = func(key string) string { f, _ := cat.FamilyOf(key); return f }
	a.CatalogGame = func(key string) (string, int, bool) {
		if g := cat.LookupKey(key); g != nil && g.OnPC() { // R27: never open a game not out on PC
			if e := g.EditionOf(key); e != nil && e.Name != "" {
				return e.Name, g.SteamAppID, true // "WoW Forever", not "World of Warcraft"
			}
			return g.Name, g.SteamAppID, true
		}
		return "", 0, false
	}
	a.CatalogAlias = func(name string) (string, bool) {
		if g := cat.ByName(name); g != nil {
			return g.Name, true
		}
		return "", false
	}
	a.SteamAppFor = func(key, name string) int {
		if g := cat.LookupKey(key); g != nil && g.SteamAppID != 0 {
			return g.SteamAppID
		}
		if g := cat.ByName(name); g != nil {
			return g.SteamAppID
		}
		return 0
	}
	// WoW class builds: one static file on afked.ai, refreshed daily.
	wb := &sources.DataFile{ID: "afked-data", URL: "https://afked.ai/data/wow-builds.json", Path: filepath.Join(st.Dir(), "wow-builds.json"), TTL: time.Hour, Disabled: cat.SourceDisabled}
	a.ClassBuilds = func(key string) *briefing.ClassBuilds { return briefing.ClassBuildsFor(wb.Bytes(), key) }
	// WoW Retail talent data (Blizzard Game Data API, built in CI; ADR-0023).
	// Refreshed daily; a copy older than 30 days is deleted (Blizzard terms).
	wt := &sources.DataFile{ID: "afked-data", URL: "https://afked.ai/data/wow-talents.json", Path: filepath.Join(st.Dir(), "wow-talents.json"), TTL: time.Hour, Disabled: cat.SourceDisabled}
	buildlab.SetRetailSource(wt.Bytes)
	// WoW Forever talents (Blizzard static-forever data, built in CI).
	wf := &sources.DataFile{ID: "afked-data", URL: "https://afked.ai/data/wow-talents-forever.json", Path: filepath.Join(st.Dir(), "wow-talents-forever.json"), TTL: time.Hour, Disabled: cat.SourceDisabled}
	buildlab.SetClassicSource(wf.Bytes)
	buildlab.ClassicStale = func() { _ = os.Remove(wf.Path) }
	// WoW Forever items for the character panel (stats and icons; ≤30 days).
	wi := &sources.DataFile{ID: "afked-data", URL: "https://afked.ai/data/wow-items-forever.json", Path: filepath.Join(st.Dir(), "wow-items-forever.json"), TTL: time.Hour, Disabled: cat.SourceDisabled}
	buildlab.SetItemSource(wi.Bytes)
	// WoW Forever gear progression (Build Lab): the same weekly builds file.
	buildlab.SetGearSource(wb.Bytes)
	buildlab.RetailStale = func() { _ = os.Remove(wt.Path) }
	a.NetworkUp = networkUp
	a.Tags = func(key string) []string {
		if g := cat.LookupKey(key); g != nil {
			return g.Tags
		}
		return nil
	}
	if err := ov.Start(); err != nil {
		logf("overlay: %v", err)
		return
	}

	syncAutostart := func(on bool) {
		if packaged {
			return // the MSIX startup task owns startup; see Settings › Apps › Startup
		}
		if *portable {
			return // a copy run from a folder never takes over the installed copy's startup entry
		}
		if err := winapi.SetAutostart(appName, `"`+exe+`" --background`, on); err != nil {
			logf("autostart: %v", err)
		}
	}
	if firstRun {
		a.SetSettings(a.Settings()) // persist defaults
	}
	syncAutostart(a.Settings().Autostart)
	if !packaged {
		_ = winapi.SetAutostart("GameIntel", "", false) // remove pre-rebrand prototype entry, if any
	}

	// No "Off" any more (founder, 2026-12-11): an earlier "off" goes back
	// to the default shortcut, saved so Settings shows it.
	if st := a.Settings(); st.Hotkey != hotkey.Normalize(st.Hotkey) {
		st.Hotkey = hotkey.Normalize(st.Hotkey)
		a.SetSettings(st)
	}
	t := &tray.Tray{Tip: "AFKed — watching for games", QuitMsg: msgTrayQuit, Hotkey: a.Settings().Hotkey}
	var mutedKey atomic.Value // game named by the last "briefings are off" notice
	mutedKey.Store("")
	a.OnMuted = func(key, name string) {
		mutedKey.Store(key)
		t.Notify("Briefings are off for "+name, "Click here to turn them back on and see what you missed.")
	}
	t.Menu = func() []winapi.MenuItem {
		st := a.Settings()
		status := "Watching for games"
		active := watcher.Active()
		if active != nil {
			status = "Now playing: " + active.Name
		}
		if a.Paused() {
			status = "Paused"
		}
		corner, width := st.Overlay.Corner, st.Overlay.Width
		startLabel := "Start with Windows"
		if packaged {
			startLabel = "Start with Windows (Windows settings)…"
		}
		settings := []winapi.MenuItem{
			{Text: "Position", Sub: []winapi.MenuItem{
				{ID: cmdCornerTR, Text: "Top right (default)", Checked: corner == "top-right"},
				{ID: cmdCornerCenter, Text: "Center of screen", Checked: corner == "center"},
				{ID: cmdCornerTL, Text: "Top left", Checked: corner == "top-left"},
				{ID: cmdCornerBR, Text: "Bottom right", Checked: corner == "bottom-right"},
				{ID: cmdCornerBL, Text: "Bottom left", Checked: corner == "bottom-left"},
			}},
			{Text: "Size", Sub: []winapi.MenuItem{
				{ID: cmdSize320, Text: "Compact (single column)", Checked: layout.SizeIndex(width) == 0},
				{ID: cmdSize400, Text: "Standard (sections, default)", Checked: layout.SizeIndex(width) == 1},
				{ID: cmdSize480, Text: "Large (sections)", Checked: layout.SizeIndex(width) == 2},
			}},
			{ID: cmdLargerText, Text: "Larger text", Checked: st.LargerText},
			{ID: cmdFullscreenNotice, Text: "Notify me at launch if a fullscreen game hides the briefing", Checked: st.FullscreenNotice},
			{ID: cmdAutostart, Text: startLabel, Checked: st.Autostart && !packaged},
			{},
			{ID: cmdUnmute, Text: fmt.Sprintf("Show briefings for all games again (%d off)", a.MutedCount()), Grayed: a.MutedCount() == 0},
			{ID: cmdDeep, Text: "Deep detection for unknown games (reads file names next to the game)", Checked: st.DeepDetection},
			{},
			{ID: cmdPrivacy, Text: "Privacy…"},
			{ID: cmdData, Text: "Open data folder"},
			{ID: cmdDiagnostics, Text: "Save diagnostics for support…"},
			{ID: cmdClearData, Text: "Clear local data…"},
			{ID: cmdReset, Text: "Reset settings…"},
		}
		pause := "Pause briefings"
		if a.Paused() {
			pause = "Resume briefings"
		}
		return []winapi.MenuItem{
			{ID: 1, Text: "AFKed " + version + " — " + status, Grayed: true},
			{},
			{ID: cmdShow, Text: "Open latest briefing\tAlt+Shift+A"},
			{ID: cmdPause, Text: pause},
			{Text: "Settings", Sub: settings},
			{ID: cmdDemo, Text: "Preview a sample briefing"},
			{ID: cmdUpdates, Text: "Check for updates"},
			{},
			{ID: cmdQuit, Text: "Quit AFKed"},
		}
	}
	// AFKed Pulse ("Make AFKed Better"): local outbox, sent only on Send.
	pc := newPulse(dataDir, version, winapi.WindowsVersion(), func() bool { return cat.SourceDisabled("pulse") })
	t.OnCmd = func(id uint32) {
		st := a.Settings()
		save := func() { a.SetSettings(st); watcher.DeepInspection = st.DeepDetection }
		if id >= cmdNotifyCat0 && id < cmdNotifyCat0+uint32(len(notify.Categories)) {
			// Customize: one category on/off; the choice is kept when the
			// mode changes.
			c := notify.Categories[id-cmdNotifyCat0].ID
			cats := map[string]bool{}
			src := st.Overlay.NotifyCats
			if src == nil {
				src = notify.DefaultCustom
			}
			for k, v := range src {
				cats[k] = v
			}
			cats[c] = !cats[c]
			st.Overlay.NotifyCats = cats
			save()
			return
		}
		switch id {
		case cmdShow:
			ov.WantKeys() // a reopen the player asked for: Ctrl+K works at once
			a.ShowLast()
		case cmdPause:
			a.SetPaused(!a.Paused())
			if a.Paused() {
				t.SetTip("AFKed — paused")
			} else {
				t.SetTip("AFKed — watching for games")
			}
		case cmdDemo:
			showDemo()
		case cmdUpdates:
			safe.Go("main_windows.go:594", func() {
				msg := "You're running AFKed " + version + ".\n" + brand.Slogan + " " + brand.Support + "\n" + brand.Tagline + "\n\n"
				switch {
				case packaged:
					msg += "The Microsoft Store keeps AFKed up to date."
				case update.PublicKey == "":
					msg += "Automatic updates are being set up. Until then, get new builds from the same place you got this one."
				default:
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
					v, err := upd.check(ctx)
					cancel()
					switch {
					case err != nil:
						msg += "Couldn't check for updates right now. AFKed will try again later."
					case v == "":
						msg += "You're up to date."
					default:
						msg += "AFKed " + v + " is downloaded and verified. It installs automatically the next time no game is running and AFKed is closed."
					}
				}
				winapi.MessageBox(appName, msg)
			})
		case cmdAutostart:
			if packaged {
				winapi.OpenURL("ms-settings:startupapps") // Store builds: Windows manages startup
				break
			}
			st.Autostart = !st.Autostart
			save()
			syncAutostart(st.Autostart)
		case cmdUnmute:
			a.UnmuteAll()
		case cmdFullscreenNotice:
			st.FullscreenNotice = !st.FullscreenNotice
			save()
		case cmdLargerText:
			st.LargerText = !st.LargerText
			save()
		case cmdDeep:
			st.DeepDetection = !st.DeepDetection
			save()
		case cmdCornerTR, cmdCornerTL, cmdCornerBR, cmdCornerBL, cmdCornerCenter:
			st.Overlay.Corner = map[uint32]string{cmdCornerTR: "top-right", cmdCornerTL: "top-left", cmdCornerBR: "bottom-right", cmdCornerBL: "bottom-left", cmdCornerCenter: "center"}[id]
			st.Overlay.Moved = false // a corner replaces a dragged position
			save()
		case cmdNotifyAll, cmdNotifyCustom, cmdNotifyOff:
			st.Overlay.NotifyMode = map[uint32]string{cmdNotifyAll: notify.ModeAll, cmdNotifyCustom: notify.ModeCustom, cmdNotifyOff: notify.ModeOff}[id]
			save()
		case cmdMiniCompact:
			st.Overlay.MiniFull = !st.Overlay.MiniFull
			save()
		case cmdMoveCtrl, cmdMoveAlt, cmdMoveShift:
			st.Overlay.MoveKey = map[uint32]string{cmdMoveCtrl: "", cmdMoveAlt: "alt", cmdMoveShift: "shift"}[id]
			save()
		case cmdNotifySound:
			st.Overlay.NotifySoundOff = !st.Overlay.NotifySoundOff
			save()
			if !st.Overlay.NotifySoundOff {
				winapi.PlayWave(notify.Sound) // turning it on: a preview (founder); off stays silent
			}
		case cmdExitKeep, cmdExitMinimize:
			st.Overlay.ExitMinimize = id == cmdExitMinimize
			save()
		case cmdXPToggle:
			a.SetXPEnabled(!a.XPState().Enabled)
		case cmdStartFull, cmdStartMini:
			st.Overlay.StartMini = id == cmdStartMini
			save()
		case cmdPlayMinimize, cmdPlayClose, cmdPlayQuit:
			st.OnTimeToPlay = map[uint32]string{cmdPlayMinimize: store.ClosePill, cmdPlayClose: store.CloseTray, cmdPlayQuit: store.CloseQuit}[id]
			save()
			if id == cmdPlayClose {
				a.MarkTrayHintKnown() // they chose the tray: they know where AFKed goes
			}
		case cmdCloseTray, cmdClosePill, cmdCloseQuit:
			st.OnClose = map[uint32]string{cmdCloseTray: store.CloseTray, cmdClosePill: store.ClosePill, cmdCloseQuit: store.CloseQuit}[id]
			save()
			if id == cmdCloseTray {
				a.MarkTrayHintKnown()
			}
		case cmdQuietHours:
			st.QuietHours.Enabled = !st.QuietHours.Enabled
			save()
		case cmdAlertsLow, cmdAlertsNormal, cmdAlertsNone:
			st.AlertsPerHour = map[uint32]int{cmdAlertsLow: 2, cmdAlertsNormal: 4, cmdAlertsNone: 0}[id]
			save()
		case cmdSponsored:
			st.ShowSponsored = !st.ShowSponsored
			save()
		case cmdResetTips:
			a.ResetTips()
		case cmdEdge:
			fl := map[string]bool{}
			for k, v := range st.Flags {
				fl[k] = v
			}
			fl["edge"] = !fl["edge"]
			st.Flags = fl
			save()
		case cmdMiniTools:
			st.Overlay.HideMiniTools = !st.Overlay.HideMiniTools
			save()
		case cmdMiniSame, cmdMiniTR, cmdMiniBR, cmdMiniBL, cmdMiniTL:
			st.Overlay.MiniCorner = map[uint32]string{cmdMiniSame: "", cmdMiniTR: "top-right", cmdMiniBR: "bottom-right", cmdMiniBL: "bottom-left", cmdMiniTL: "top-left"}[id]
			save()
		case cmdReadTime:
			st.HideReadTime = !st.HideReadTime
			save()
		case cmdUpdatedBadges:
			st.HideUpdated = !st.HideUpdated
			save()
		case cmdRelaunchNew, cmdRelaunchAlways:
			st.Relaunch = map[uint32]string{cmdRelaunchNew: "quiet", cmdRelaunchAlways: ""}[id]
			save()
		case cmdSize320, cmdSize400, cmdSize480:
			st.Overlay.Width = map[uint32]int{cmdSize320: 400, cmdSize400: 760, cmdSize480: 900}[id]
			save()
		case cmdPrivacy:
			winapi.MessageBox("AFKed privacy", privacyText)
		case cmdDiagnostics:
			if p, err := writeDiagnostics(a, watcher, dataDir, ""); err != nil {
				logf("diagnostics: %v", err)
				winapi.MessageBox(appName, "Couldn't save diagnostics: "+err.Error())
			} else {
				winapi.ShowInExplorer(p)
			}
		case cmdData:
			winapi.OpenURL(dataDir)
		case cmdClearData:
			if winapi.Confirm(appName, "Delete AFKed's local history and cached stories on this PC?\n\nYour settings are kept. This can't be undone.") {
				if err := a.ClearData(); err != nil {
					logf("clear data: %v", err)
				}
			}
		case cmdReset:
			if winapi.Confirm(appName, "Reset all AFKed settings to their defaults?") {
				a.ResetSettings()
				st = a.Settings()
				watcher.DeepInspection = st.DeepDetection
				syncAutostart(st.Autostart)
			}
		case cmdGameBriefings:
			if key, _ := a.CurrentGame(); key != "" {
				a.SetGameShow(key, st.MutedGames[key])
			}
		case cmdHotkeyCustom:
			ov.RecordHotkey()
		case cmdHotkeyDefault, cmdHotkeyCtrlShift, cmdHotkeyCtrlAlt:
			st.Hotkey = map[uint32]string{cmdHotkeyDefault: "", cmdHotkeyCtrlShift: "ctrl+shift+a", cmdHotkeyCtrlAlt: "ctrl+alt+a"}[id]
			save()
			t.SetHotkey(st.Hotkey)
		case cmdThemeDark, cmdThemeLight:
			st.Appearance = map[uint32]string{cmdThemeDark: "", cmdThemeLight: "light"}[id]
			save()
		case cmdPulseReset:
			if winapi.Confirm(appName, "Give this PC a new random feedback ID?\n\nFeedback you send later won't be linked to feedback you sent before.") {
				pc.ob.ResetInstallID()
			}
		case cmdResetPersonal:
			if winapi.Confirm(appName, "Forget what AFKed has learned about what you like to see?\n\nYour games, saved items and settings are kept.") {
				a.ResetPersonalization()
			}
		case cmdQuit:
			winapi.PostQuitMessage(0)
		}
	}
	// Close, Time to Play and notifications (v0.71 P0.7, P0.8).
	ov.CB.Lifecycle = a.Lifecycle
	ov.CB.Quit = func() { winapi.PostQuitMessage(0) }
	ov.CB.NotifyGate = a.NotifyGate
	ov.CB.TrayHidden = func() {
		pid := winapi.ForegroundFullscreenPID()
		open := (pid == 0 || pid == uint32(os.Getpid())) && !winapi.QuietHours()
		if a.TrayHintDue(open) {
			logf("hint: AFKed is still running in the tray (shown once)")
			t.Notify("AFKed is still running", "It's in your system tray, watching for your games. Click the icon to open it. If you can't see it, drag it out of the ^ menu. Settings › When I close AFKed changes this.")
		}
	}
	// The in-overlay Settings page: the same commands as the tray menu.
	ov.CB.Command = func(cmd int) { t.OnCmd(uint32(cmd)) }
	ov.CB.SettingsRows = func() []layout.SettingRow { return settingsRows(a, t, ov, packaged) }
	ov.CB.Refresh = func(key string) { safe.Go("refresh", func() { a.RefreshFromOverlay(context.Background(), key) }) }
	// Opening from the small icon: stale-while-revalidate (v0.71 P0.6). Each
	// source follows its schedule; it never forces a re-read of every feed
	// (the log showed the same 141 items re-read every ~11 min).
	ov.CB.RefreshInPlace = func(key string) { a.RefreshInPlace(sources.WithBackground(context.Background()), key) }
	// "Which game is this?": search runs in the app; a pick re-identifies.
	ov.CB.FixSearch = func(key, q string) { a.FixSearch(context.Background(), key, q) }
	ov.CB.Feedback = a.Feedback
	ov.CB.Depth = func() string { return a.Settings().BriefDepth }
	ov.CB.Light = func() bool { return a.Settings().Appearance == "light" }
	ov.CB.FavCreators = a.FavCreators
	ov.CB.ToggleCreator = a.ToggleCreatorFavorite
	ov.CB.SavedVideos = a.SavedVideos
	ov.CB.ToggleSavedVideo = a.ToggleSavedVideo
	// Favorite creators' own channels are read for the active game.
	sources.FavoriteCreators = func() []sources.CreatorRef {
		var out []sources.CreatorRef
		// Lock-free: this runs while the app builds a briefing under its lock.
		for _, u := range a.FavCreatorURLs() {
			if r, ok := sources.CreatorRefFromURL(u); ok {
				out = append(out, r)
			}
		}
		return out
	}
	// Follow a creator by @handle or channel address (Watch › Favorite
	// creators): their videos arrive with the next check.
	ov.CB.FollowCreator = func(addr string) bool {
		r, ok := sources.CreatorRefFromURL(addr)
		if !ok {
			return false
		}
		u := "https://www.youtube.com/@" + r.Handle
		if r.Handle == "" {
			u = "https://www.youtube.com/channel/" + r.ChannelID
		}
		for _, f := range a.FavCreators() {
			if strings.EqualFold(f.URL, u) {
				return true // already followed
			}
		}
		a.ToggleCreatorFavorite(store.FavCreator{Key: briefing.CreatorKey(u, r.Name), Platform: "youtube", Name: r.Name, URL: u, Added: time.Now()})
		return true
	}
	ov.CB.AppVersion = func() string { return version }
	ov.CB.ResourcePrefs = a.ResourcePrefs
	ov.CB.ToggleResource = a.ToggleResourceFavorite
	ov.CB.PinResource = a.ToggleResourcePin
	ov.CB.PinResourceAll = a.ToggleResourcePinAll
	ov.CB.ResourceOpened = a.ResourceOpened
	ov.CB.SetDepth = func(d string) {
		st := a.Settings()
		st.BriefDepth = d
		a.SetSettings(st)
	}
	ov.CB.PulsePreview = pc.Preview
	ov.CB.PulseSend = pc.Send
	ov.CB.FeedbackMail = func(subject, body string) {
		if err := winapi.OpenURL(feedback.Mailto(subject, body, version)); err != nil {
			log.Printf("feedback mail: %v", err)
			return
		}
		a.FeedbackOpened()
	}
	safe.Go("pc.Loop", func() { pc.Loop() })
	ov.CB.FixGame = func(key string, pick briefing.GameRef) { go a.FixGame(context.Background(), key, pick) }
	ov.CB.HotkeyHint = func() string {
		if t.ActiveHotkey == "" {
			return ""
		}
		return t.ActiveHotkey + " reopens AFKed"
	}
	t.OnNotifyClick = func() {
		if k, _ := mutedKey.Swap("").(string); k != "" {
			safe.Go("a.UnmuteAndShow", func() { a.UnmuteAndShow(context.Background(), k) })
			return
		}
		ov.WantKeys()
		a.ShowLast()
	}
	// Alt+Shift+A: bring the briefing back (or close it), any time.
	ov.CB.ToggleLast = a.ToggleLast
	ov.CB.ShowLast = a.ShowLast // a window shown from outside AFKed reopens properly
	ov.CB.NotifyDeliver = a.NotifyDeliver
	ov.CB.NotifyShown = a.NotifyShown
	ov.CB.ToggleGameFav = a.ToggleGameFavorite
	ov.CB.FocusSite = func(site string) bool {
		// A site with a desktop app (CurseForge): the app when installed,
		// brought forward if running; else the website as usual.
		if app, ok := browserwin.AppFor(site); ok {
			// Running: bring it forward, or minimize it when it's already in
			// front (like the Discord button). Its window may be another
			// program's (Overwolf hosts CurseForge), so it's matched by
			// program or title, the front one included.
			all := windowStack(ov, func(string) bool { return true }, false)
			isApp := func(w discordapp.Window) bool { return browserwin.IsApp(w.Exe, w.Title, app) }
			if h := discordapp.OnTop(all, winapi.ForegroundWindow(), isApp); h != 0 {
				// Up on screen, even if the player opened it themselves
				// (founder, 2026-12-11): minimize it, like Discord.
				winapi.ShowWindow(h, 6) // SW_MINIMIZE
				a.Log("%s button: minimized its window", app.Title)
				return true
			}
			if h := browserwin.PickApp(all, app); h != 0 {
				winapi.SetForegroundWindow(ov.Window()) // the player's click: allowed to hand focus on
				winapi.RaiseWindow(h)
				return true
			}
			if h := browserwin.PickHidden(all, app); h != 0 { // closed to the tray
				winapi.ShowWindow(h, 5) // SW_SHOW
				winapi.SetForegroundWindow(ov.Window())
				winapi.RaiseWindow(h)
				return true
			}
			// Installed, not running: its Start menu shortcut first (founder,
			// 2026-12-11: "the curse forge opened overwolf": the Overwolf
			// edition has no CurseForge.exe; its shortcut names the app).
			lnk := browserwin.FindShortcut([]string{
				filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`),
				filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs`),
				filepath.Join(os.Getenv("USERPROFILE"), "Desktop"),
			}, app.Shortcut)
			if lnk != "" && winapi.OpenURL(lnk) == nil {
				return true
			}
			// Else the standalone app's own program: the one its link
			// protocol names, or its usual install place. Never another
			// program started without the app's arguments.
			reg := winapi.RegStr(syscall.HKEY_CURRENT_USER, `Software\Classes\`+app.Scheme+`\shell\open\command`, "")
			if reg == "" {
				reg = winapi.RegStr(syscall.HKEY_CLASSES_ROOT, app.Scheme+`\shell\open\command`, "")
			}
			exe, args := browserwin.CommandExe(reg), browserwin.CommandArgs(reg)
			// A host's launcher (Overwolf) only with the app's own arguments.
			if exe == "" || (!strings.EqualFold(filepath.Base(exe), app.Exe) && len(args) == 0) {
				exe, args = "", nil
				for _, p := range app.Paths {
					if c := filepath.Join(os.Getenv("LOCALAPPDATA"), p); fileExists(c) {
						exe = c
						break
					}
				}
			}
			if exe != "" && fileExists(exe) {
				cmd := exec.Command(exe, args...)
				cmd.Dir = filepath.Dir(exe)
				if err := cmd.Start(); err == nil {
					return true
				}
			}
			// Not on this PC: the website, as usual.
		}
		var ws []discordapp.Window
		words := browserwin.SiteWords(site)
		for _, w := range winapi.TopWindows() {
			lt := strings.ToLower(w.Title)
			hit := false
			for _, wd := range words {
				hit = hit || strings.Contains(lt, wd)
			}
			if hit { // only windows naming the site get their process checked
				ws = append(ws, discordapp.Window{Handle: w.Handle, Exe: winapi.ProcessPath(w.PID), Title: w.Title, Visible: w.Visible, Owned: w.Owned})
			}
		}
		if h := browserwin.Pick(ws, site); h != 0 {
			winapi.SetForegroundWindow(ov.Window())
			winapi.RaiseWindow(h)
			return true
		}
		return false
	}
	t.OnHotkey = ov.Hotkey // full overlay ⇄ small icon, or open/close
	ov.CB.Covered = func() { a.Covered(t.Notify) }
	app.HiddenNotifier = t.Notify
	// Discord (founder, 2026-12-11): its desktop app registers discord://.
	// Read-only registry check, once; opening only launches or focuses it.
	hasDiscord := winapi.RegStr(syscall.HKEY_CURRENT_USER, `Software\Classes\discord\shell\open\command`, "") != "" ||
		winapi.RegStr(syscall.HKEY_CLASSES_ROOT, `discord\shell\open\command`, "") != ""
	ov.CB.HasDiscord = func() bool { return hasDiscord }
	isDiscord := func(w discordapp.Window) bool { return discordapp.IsDiscordExe(w.Exe) }
	discordTitle := func(t string) bool { return strings.Contains(strings.ToLower(t), "discord") }
	var showDiscord func()
	ov.CB.DiscordUp = func() bool {
		return discordapp.OnTop(windowStack(ov, discordTitle, true), winapi.ForegroundWindow(), isDiscord) != 0
	}
	ov.CB.OpenDiscord = func() {
		// Discord up on screen (in front, or showing above the game even
		// if the player opened it themselves): the button minimizes it
		// (founder, 2026-12-11: "click it again and it minimizes discord,
		// not exits"; "if I pull discord up myself… won't work").
		ws := windowStack(ov, discordTitle, true)
		if h := discordapp.OnTop(ws, winapi.ForegroundWindow(), isDiscord); h != 0 {
			winapi.ShowWindow(h, 6) // SW_MINIMIZE
			// Hand the keyboard straight back to the game, so Windows
			// doesn't pass it to AFKed's window (founder, 2026-12-11: AFKed
			// "flashes for a second" from the full overlay's button).
			gw := uintptr(0)
			for _, w := range ws {
				if w.Game && w.Visible && !w.Minimized {
					gw = w.Handle
					break
				}
			}
			if gw != 0 {
				winapi.SetForegroundWindow(gw)
			}
			a.Log("discord button: minimized %q (game focused: %v)", titleOf(ws, h), gw != 0)
			return
		}
		showDiscord()
	}
	// Share to Discord: always forward (founder: share "doesn't work").
	ov.CB.ShowDiscord = func() {
		a.Log("share to discord: bringing Discord forward")
		showDiscord()
	}
	showDiscord = func() {
		// Running (even minimized): restore and raise its window. Not
		// running or closed to the tray: the discord:// link starts or
		// shows it. Only Discord's own window is touched.
		ws := windowStack(ov, discordTitle, true) // its window title always names Discord
		if h := discordapp.Pick(ws); h != 0 {
			winapi.SetForegroundWindow(ov.Window()) // the player's click: allowed to hand focus on
			winapi.RaiseWindow(h)
			if winapi.ForegroundWindow() == h {
				a.Log("discord: brought forward %q", titleOf(ws, h))
				return
			}
			// Windows refused (focus-stealing protection, e.g. after the
			// player used other apps: founder, 2026-12-11, "if I have been
			// doing other things… the discord button doesn't work"): ask
			// Discord to show itself through its own link.
			a.Log("discord: Windows kept the focus; asking Discord through its link")
		}
		_ = winapi.OpenURL("discord://-/channels/@me")
	}
	ov.CB.SetWidth = func(w int) {
		st := a.Settings()
		st.Overlay.Width = w
		a.SetSettings(st)
	}
	ov.CB.SavePosition = func(x, y int, fromMini bool) {
		st := a.Settings()
		st.Overlay.MovedTo(x, y, fromMini)
		a.SetSettings(st)
	}
	ov.CB.SetHotkey = func(id string) {
		st := a.Settings()
		st.Hotkey = id
		a.SetSettings(st)
		t.SetHotkey(id)
	}
	ov.CB.PauseHotkey = t.PauseHotkey
	ov.CB.Settings = func() { t.ShowSubmenu("Settings") } // fallback; the gear opens the Settings page
	if err := t.Start(); err != nil {
		logf("tray: %v", err)
	} else if !t.HotkeyOK {
		logf("hotkey Alt+Shift+A is taken by another app; use the tray icon")
	}
	// Startup self-check (founder debug 2026-12-09): say in the log, and
	// once on a manual start, when AFKed won't be running at next sign-in.
	if !packaged && !*portable {
		ok, why := startupStatus(a.Settings().Autostart, winapi.AutostartCommand(appName), winapi.StartupApproval(appName), exe)
		logf("starts with Windows: %s (started by %s)", why, map[bool]string{true: "Windows at sign-in", false: "you"}[*background])
		if !ok && !firstRun && !*background {
			t.Notify("AFKed won't start with Windows", "Windows has it switched off, so it won't be watching after a restart. Turn AFKed on in Task Manager > Startup apps.")
		}
	}
	if firstRun {
		t.Notify("You're set. Just play.", "Launch a game and AFKed shows what you missed, top-right. Press Alt+Shift+A any time to bring it back.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	safe.Go("main_windows.go:1039", func() { a.Run(ctx); close(done) })
	logf("started %s (data %s, first run %v)", version, dataDir, firstRun)

	switch {
	case *demo:
		showDemo()
	case *demoCaught:
		ov.Show(briefing.DemoCaughtUp(time.Now()))
	}
	if *soak > 0 {
		// Crash hunt (B136): what the founder's QA pass does, unattended. Opens
		// each catalog game's briefing (live fetches, images, rendering) every
		// 3 s for -soak minutes, then exits 0. A native crash ends the process
		// first, with a non-zero exit code and the last action in "running".
		safe.Go("soak", func() {
			end := time.Now().Add(time.Duration(*soak) * time.Minute)
			for n := 0; time.Now().Before(end); n++ {
				key := cat.KeyOf(&cat.Games[n%len(cat.Games)])
				logf("soak %d: %s", n, key)
				a.ShowGame(key)
				time.Sleep(3 * time.Second)
			}
			logf("soak done")
			cleanExit()
			os.Exit(0)
		})
	}

	winapi.MessageLoop()

	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	t.Remove()
	cleanExit()
	logf("stopped")
}

// openLog returns a logger writing to afked.log (reset when > 1 MB).
func openLog(dir string) func(string, ...any) {
	p := filepath.Join(dir, "afked.log")
	if fi, err := os.Stat(p); err == nil && fi.Size() > 1<<20 {
		_ = os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return func(string, ...any) {}
	}
	l := log.New(f, "", log.LstdFlags)
	return func(format string, args ...any) {
		l.Println(strings.TrimSpace(fmt.Sprintf(format, args...)))
	}
}

// settingsRows builds the in-overlay Settings page from the same state and
// commands as the tray menu.
func settingsRows(a *app.App, t *tray.Tray, ov *overlay.Overlay, packaged bool) []layout.SettingRow {
	st := a.Settings()
	var rows []layout.SettingRow
	if key, name := a.CurrentGame(); key != "" {
		rows = append(rows, layout.SettingRow{Group: "Briefings", Label: "Automatic briefings for " + name,
			Desc:   "Show the briefing every time you launch it. Off: AFKed stays quiet, and the shortcut still opens it.",
			Toggle: true, On: !st.MutedGames[key], Cmd: cmdGameBriefings})
	}
	// Status (v0.71 P0.7): always an in-app answer to "is it still running?".
	status := "Watching for games"
	if a.Paused() {
		status = "Briefings paused"
	}
	rows = append([]layout.SettingRow{{Group: "General", Label: "AFKed is running in the tray", Desc: "v" + version + " · " + status + ". Closing the overlay keeps it running; Quit stops it.", Choices: []layout.SettingChoice{
		{Label: "Quit AFKed", Cmd: cmdQuit}}}}, rows...)
	hk := layout.SettingRow{Group: "General", Label: "Shortcut to reopen or close AFKed", Desc: "Works anywhere, even in game."}
	presetCmd := map[string]int{"": cmdHotkeyDefault, "ctrl+shift+a": cmdHotkeyCtrlShift, "ctrl+alt+a": cmdHotkeyCtrlAlt}
	for _, p := range hotkey.Presets { // no Off (founder, 2026-12-11)
		hk.Choices = append(hk.Choices, layout.SettingChoice{Label: p.Label, Cmd: presetCmd[p.ID], On: hotkey.Normalize(st.Hotkey) == p.ID})
	}
	// Custom (founder, 2026-12-11): shows the recorded keys once set;
	// clicking it records new ones.
	custom := layout.SettingChoice{Label: "Custom…", Cmd: cmdHotkeyCustom}
	if _, _, ok := hotkey.Parse(st.Hotkey); ok && st.Hotkey != "alt+shift+a" && st.Hotkey != "ctrl+shift+a" && st.Hotkey != "ctrl+alt+a" {
		custom.Label, custom.On = hotkey.Label(st.Hotkey), true
	}
	hk.Choices = append(hk.Choices, custom)
	if want := tray.HotkeyLabel(st.Hotkey); t.ActiveHotkey != want {
		if t.ActiveHotkey != "" {
			hk.Note = want + " is used by another app, so AFKed is using " + t.ActiveHotkey + "."
		} else {
			hk.Note = "Every shortcut is taken by other apps. Use the AFKed icon in the notification area."
		}
	}
	if p := ov.HotkeyPrompt(); p != "" {
		hk.Note = p
	}
	rows = append(rows, hk)
	corner := layout.SettingRow{Group: "Appearance", Label: "Position", Desc: "Or hold " + layout.MoveKeyLabel(st.Overlay.MoveKey) + " and drag the overlay anywhere."}
	rows = append(rows, layout.SettingRow{Group: "Appearance", Label: "Hold to move the locked overlay", Desc: "Hold this key and drag AFKed anywhere, without unlocking it.", Choices: []layout.SettingChoice{
		{Label: "Ctrl", Cmd: cmdMoveCtrl, On: st.Overlay.MoveKey == ""},
		{Label: "Alt", Cmd: cmdMoveAlt, On: st.Overlay.MoveKey == "alt"},
		{Label: "Shift", Cmd: cmdMoveShift, On: st.Overlay.MoveKey == "shift"}}})
	for _, c := range []struct {
		v, l string
		cmd  int
	}{{"top-right", "Top right", cmdCornerTR}, {"center", "Center", cmdCornerCenter}, {"top-left", "Top left", cmdCornerTL}, {"bottom-right", "Bottom right", cmdCornerBR}, {"bottom-left", "Bottom left", cmdCornerBL}} {
		corner.Choices = append(corner.Choices, layout.SettingChoice{Label: c.l, Cmd: c.cmd, On: st.Overlay.Corner == c.v && !st.Overlay.Moved})
	}
	size := layout.SettingRow{Group: "Appearance", Label: "Size", Desc: "Or drag the overlay's inner edge.", Choices: []layout.SettingChoice{
		{Label: "Compact", Cmd: cmdSize320, On: layout.SizeIndex(st.Overlay.Width) == 0},
		{Label: "Standard", Cmd: cmdSize400, On: layout.SizeIndex(st.Overlay.Width) == 1},
		{Label: "Large", Cmd: cmdSize480, On: layout.SizeIndex(st.Overlay.Width) == 2}}}
	relaunch := layout.SettingRow{Group: "Briefings", Label: "When I relaunch a game soon after", Desc: "Within 3 hours of your last briefing.", Choices: []layout.SettingChoice{
		{Label: "Always show the briefing", Cmd: cmdRelaunchAlways, On: st.Relaunch != "quiet"},
		{Label: "Only if something's new", Cmd: cmdRelaunchNew, On: st.Relaunch == "quiet"}}}
	// Notifications while minimized (handoff 2026-12-11).
	nm := st.Overlay.NotifyMode
	rows = append(rows, layout.SettingRow{Group: "Notifications", Label: "Notifications while minimized", Desc: "Choose what AFKed notifies you about while you play.", Choices: []layout.SettingChoice{
		{Label: "All notifications", Cmd: cmdNotifyAll, On: nm == notify.ModeAll},
		{Label: "Customize notifications", Cmd: cmdNotifyCustom, On: nm == notify.ModeCustom},
		{Label: "Off", Cmd: cmdNotifyOff, On: nm == notify.ModeOff}}})
	if nm == notify.ModeCustom {
		cats := st.Overlay.NotifyCats
		if cats == nil {
			cats = notify.DefaultCustom
		}
		for i, c := range notify.Categories {
			rows = append(rows, layout.SettingRow{Group: "Notifications", Label: c.Label, Toggle: true, On: cats[c.ID], Cmd: cmdNotifyCat0 + i})
		}
	}
	rows = append(rows, layout.SettingRow{Group: "Notifications", Label: "Notification sound", Desc: "A gentle sound with a new notification, at most once every 15 minutes.", Toggle: true, On: !st.Overlay.NotifySoundOff, Cmd: cmdNotifySound, Disabled: nm == notify.ModeOff})
	rows = append(rows, layout.SettingRow{Group: "Notifications", Label: "Never interrupt a fullscreen game", Desc: "Always on. AFKed never pops up over a fullscreen or borderless game; anything it holds back waits on the small icon's count.", Toggle: true, On: true, Disabled: true})
	rows = append(rows, layout.SettingRow{Group: "Notifications", Label: "Quiet hours", Desc: "No pulses or sounds from " + st.QuietHours.From + " to " + st.QuietHours.To + ". The count still updates.", Toggle: true, On: st.QuietHours.Enabled, Cmd: cmdQuietHours, Disabled: nm == notify.ModeOff})
	rows = append(rows, layout.SettingRow{Group: "Notifications", Label: "Max alerts per hour", Choices: []layout.SettingChoice{
		{Label: "Low (2)", Cmd: cmdAlertsLow, On: st.AlertsPerHour == 2},
		{Label: "Normal (4)", Cmd: cmdAlertsNormal, On: st.AlertsPerHour == 4},
		{Label: "No limit", Cmd: cmdAlertsNone, On: st.AlertsPerHour == 0}}, Disabled: nm == notify.ModeOff})
	rows = append(rows, layout.SettingRow{Group: "General", Label: "When a game starts", Desc: "Start minimized: the small icon shows up with the count of what's new; click it for the briefing.", Choices: []layout.SettingChoice{
		{Label: "Show the briefing", Cmd: cmdStartFull, On: !st.Overlay.StartMini},
		{Label: "Start minimized", Cmd: cmdStartMini, On: st.Overlay.StartMini}}})
	rows = append(rows, layout.SettingRow{Group: "General", Label: "AFKed XP", Desc: "Your level, rank and rewards in the header. Cosmetic only; nothing is ever locked behind a level.", Toggle: true, On: a.XPState().Enabled, Cmd: cmdXPToggle})
	rows = append(rows, layout.SettingRow{Group: "General", Label: "When I exit a game", Desc: "AFKed keeps the last game's briefing; the next game you launch takes over.", Choices: []layout.SettingChoice{
		{Label: "Keep AFKed open", Cmd: cmdExitKeep, On: !st.Overlay.ExitMinimize},
		{Label: "Automatically minimize AFKed", Cmd: cmdExitMinimize, On: st.Overlay.ExitMinimize}}})
	// Outcome-first labels; small icon, tray and Quit each mean one thing
	// (v0.71 P0.7 glossary).
	closeDesc := map[string]string{store.CloseTray: "AFKed hides and keeps running in the tray, watching for your games.",
		store.ClosePill: "The small icon stays in a corner, one click from the briefing.",
		store.CloseQuit: "AFKed stops. Nothing watches for games until you open it again."}
	rows = append(rows, layout.SettingRow{Group: "General", Label: "When I close AFKed (X)", Desc: closeDesc[st.OnClose], Choices: []layout.SettingChoice{
		{Label: "Minimize to tray", Cmd: cmdCloseTray, On: st.OnClose == store.CloseTray},
		{Label: "Keep the small icon", Cmd: cmdClosePill, On: st.OnClose == store.ClosePill},
		{Label: "Quit AFKed", Cmd: cmdCloseQuit, On: st.OnClose == store.CloseQuit}}})
	rows = append(rows, layout.SettingRow{Group: "General", Label: "When I click Time to Play", Desc: closeDesc[st.OnTimeToPlay], Choices: []layout.SettingChoice{
		{Label: "Keep the small icon", Cmd: cmdPlayMinimize, On: st.OnTimeToPlay == store.ClosePill},
		{Label: "Minimize to tray", Cmd: cmdPlayClose, On: st.OnTimeToPlay == store.CloseTray},
		{Label: "Quit AFKed", Cmd: cmdPlayQuit, On: st.OnTimeToPlay == store.CloseQuit}}})
	rows = append(rows, relaunch,
		layout.SettingRow{Group: "Briefings", Label: "Show new stories and reading time", Desc: "Under the game's name.", Toggle: true, On: !st.HideReadTime, Cmd: cmdReadTime},
		layout.SettingRow{Group: "Briefings", Label: "Mark stories that changed since you read them", Toggle: true, On: !st.HideUpdated, Cmd: cmdUpdatedBadges},
		corner, size,
		layout.SettingRow{Group: "Appearance", Label: "Theme", Choices: []layout.SettingChoice{{Label: "Dark", Cmd: cmdThemeDark, On: st.Appearance != "light"}, {Label: "Light", Cmd: cmdThemeLight, On: st.Appearance == "light"}}},
		layout.SettingRow{Group: "Appearance", Label: "When minimized", Desc: "Where the small AFKed icon sits. Click it to open the briefing.", Choices: []layout.SettingChoice{
			{Label: "Same corner", Cmd: cmdMiniSame, On: st.Overlay.MiniCorner == ""},
			{Label: "Top right", Cmd: cmdMiniTR, On: st.Overlay.MiniCorner == "top-right"},
			{Label: "Bottom right", Cmd: cmdMiniBR, On: st.Overlay.MiniCorner == "bottom-right"},
			{Label: "Bottom left", Cmd: cmdMiniBL, On: st.Overlay.MiniCorner == "bottom-left"},
			{Label: "Top left", Cmd: cmdMiniTL, On: st.Overlay.MiniCorner == "top-left"}}},
		layout.SettingRow{Group: "Appearance", Label: "Compact minimized icon", Desc: "Rests as \"powered by afked.ai\"; hover to show its buttons.", Toggle: true, On: !st.Overlay.MiniFull, Cmd: cmdMiniCompact},
		layout.SettingRow{Group: "Appearance", Label: "Pinned tools on the minimized icon", Desc: "Star a site in Toolkit, then pin it: up to three, one click away.", Toggle: true, On: !st.Overlay.HideMiniTools, Cmd: cmdMiniTools},
		layout.SettingRow{Group: "Appearance", Label: "Larger text", Toggle: true, On: st.LargerText, Cmd: cmdLargerText},
		layout.SettingRow{Group: "Briefings", Label: "Tell me if a fullscreen game hides the briefing", Toggle: true, On: st.FullscreenNotice, Cmd: cmdFullscreenNotice},
		layout.SettingRow{Group: "Advanced", Label: "Reset what AFKed has learned", Desc: "What you open and rate shapes your briefings, on this PC only.", Cmd: cmdResetPersonal},
		layout.SettingRow{Group: "General", Label: "Start with Windows", Toggle: !packaged, On: st.Autostart, Cmd: cmdAutostart},
		layout.SettingRow{Group: "Advanced", Label: "Deep detection for unknown games", Desc: "Reads file names next to an unrecognized game. Off by default.", Toggle: true, On: st.DeepDetection, Cmd: cmdDeep},
	)
	if n := a.MutedCount(); n > 0 {
		rows = append(rows, layout.SettingRow{Group: "Briefings", Label: fmt.Sprintf("Turn automatic briefings back on for all games (%d off)", n), Cmd: cmdUnmute})
	}
	rows = append(rows,
		layout.SettingRow{Group: "Privacy & data", Label: "Privacy", Desc: "What AFKed stores, and what it never does.", Cmd: cmdPrivacy},
		layout.SettingRow{Group: "Privacy & data", Label: "Show sponsored picks", Desc: "At most one per briefing, always labeled Sponsored.", Toggle: true, On: st.ShowSponsored, Cmd: cmdSponsored},
		layout.SettingRow{Group: "Privacy & data", Label: "Open data folder", Cmd: cmdData},
		layout.SettingRow{Group: "Privacy & data", Label: "Save diagnostics for support", Desc: "A zip on your Desktop. Nothing is sent.", Cmd: cmdDiagnostics},
		layout.SettingRow{Group: "Advanced", Label: "Reset feedback ID", Desc: "Feedback carries a random ID, never your name.", Cmd: cmdPulseReset},
		layout.SettingRow{Group: "Advanced", Label: "Reset tips", Desc: "Show one-time tips again, like where AFKed goes when you close it.", Cmd: cmdResetTips},
		layout.SettingRow{Group: "Advanced", Label: "Read news through AFKed's edge (beta)", Desc: "One shared copy of every source, updated every 2 hours, instead of each PC reading every site. Falls back to the sites if the edge is down.", Toggle: true, On: st.Flags["edge"], Cmd: cmdEdge},
		layout.SettingRow{Group: "Advanced", Label: "Clear local data…", Cmd: cmdClearData},
		layout.SettingRow{Group: "Advanced", Label: "Reset settings…", Cmd: cmdReset},
		// Founder (2026-12-11): last on the page; nobody should pause by
		// accident. The tray menu still has it.
		layout.SettingRow{Group: "Advanced", Label: "Pause all briefings", Desc: "No briefing for any game until you turn this off.", Toggle: true, On: a.Paused(), Cmd: cmdPause},
	)
	return rows
}

var pInternetGetConnectedState = syscall.NewLazyDLL("wininet.dll").NewProc("InternetGetConnectedState")

// networkUp asks Windows whether there is an internet connection, so a failed
// check can say "You're offline" rather than blaming the sources. Local only.
func networkUp() bool {
	if pInternetGetConnectedState.Find() != nil {
		return true // unknown: don't claim offline
	}
	var flags uint32
	r, _, _ := pInternetGetConnectedState.Call(uintptr(unsafe.Pointer(&flags)), 0)
	return r != 0
}

// metaStatsFor maps a game to its permitted statistics source.
func metaStatsFor(key string, od *sources.OpenDota) *briefing.MetaStats {
	if key != "steam-570" { // Dota 2
		return nil
	}
	s := od.Snapshot()
	if s == nil {
		return nil
	}
	ms := &briefing.MetaStats{Source: "OpenDota", URL: sources.OpenDotaURL, Bracket: s.Bracket, Window: "recent public matches", Fetched: s.Fetched}
	for i, h := range s.Heroes {
		if i == 10 {
			break
		}
		role := ""
		if len(h.Roles) > 0 {
			role = h.Roles[0]
		}
		ms.Picks = append(ms.Picks, briefing.StatPick{Name: h.Name, Role: role, WinRate: h.WinRate, Matches: h.Matches, PickRate: h.PickRate})
	}
	return ms
}

// DiscoverCount: "Worth a look" suggestions (founder, 2026-12-11).
const DiscoverCount = 12

// cmdNotifyCat0: Settings › Notifications › Customize, one command per
// notify.Categories entry (its own range: no clash with the menu IDs).
const cmdNotifyCat0 = 900

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// windowStack: top-level windows front to back for discordapp.OnTop, with
// the game's and AFKed's own marked. Only windows want() accepts by title
// get their program looked up (cheap enough for the 1 s Discord check).
func windowStack(ov *overlay.Overlay, want func(title string) bool, toolsAreHelpers bool) []discordapp.Window {
	var gp uint32
	if ov.GamePID != nil {
		gp = ov.GamePID()
	}
	self := uint32(os.Getpid())
	var out []discordapp.Window
	for _, w := range winapi.TopWindows() {
		game := gp != 0 && w.PID == gp
		if strings.TrimSpace(w.Title) == "" && !game {
			continue
		}
		dw := discordapp.Window{Handle: w.Handle, Title: w.Title, Visible: w.Visible, Owned: w.Owned, Minimized: w.Minimized, Game: game, Self: w.PID == self,
			// Pop-ups and toasts aren't a main window (Discord's notification
			// pop-ups are tool windows; Overwolf's apps can be, so not there).
			Helper: (toolsAreHelpers && w.Tool) || w.Cloaked || (!w.Minimized && (w.W < 200 || w.H < 120))}
		if want(w.Title) && !game {
			dw.Exe = winapi.ProcessPath(w.PID)
		}
		out = append(out, dw)
	}
	return out
}

// titleOf: a window's title in a stack (for the log).
func titleOf(ws []discordapp.Window, h uintptr) string {
	for _, w := range ws {
		if w.Handle == h {
			return w.Title
		}
	}
	return ""
}

// captureCrashes (class 7, 2026-12-15; v0.91 B76: crash.log held only
// start headers, and every start claimed a crash):
//   - a fatal Go error writes its stack to crash.log (SetCrashOutput);
//   - a recovered panic (safe.Go, window procedures) goes to crash.log and
//     afked.log, and AFKed carries on;
//   - "running" marks a run that hasn't shut down. If it's still there at
//     the next start, the run ended without stopping (a native crash Go
//     never sees, a kill, a power cut), and Windows' own Application Error
//     record for AFKed.exe (faulting module, exception code) is copied into
//     crash.log. Read locally with wevtutil; nothing leaves the PC.
func captureCrashes(dir string, logf func(string, ...any)) (clean func()) {
	p := filepath.Join(dir, "crash.log")
	if fi, err := os.Stat(p); err == nil && fi.Size() > 256<<10 {
		_ = os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return func() {}
	}
	var mu sync.Mutex
	write := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		_, _ = f.WriteString(s)
		_ = f.Sync()
	}
	marker := filepath.Join(dir, "running")
	if b, err := os.ReadFile(marker); err == nil {
		lines := strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)
		since, lastAct := strings.TrimSpace(lines[0]), ""
		if len(lines) == 2 {
			lastAct = strings.TrimSpace(lines[1])
		}
		logf("previous run (started %s) ended without shutting down (last action: %s); details in crash.log", since, lastAct)
		rec := windowsFaultRecord(since)
		if rec == "" {
			rec = "(Windows recorded no application error for AFKed.exe: likely ended by a kill, sign-out or power loss)\n"
		}
		write(fmt.Sprintf("\n--- previous run started %s ended without shutting down ---\nlast action: %s\n%s", since, lastAct, rec))
	}
	started := time.Now().Format(time.RFC3339)
	_ = os.WriteFile(marker, []byte(started), 0o644)
	// Each action rewrites the marker's second line (QA v0.94.0 B136: two
	// silent exits with nothing to say what AFKed was doing).
	safe.SetPersist(func(act string) { _ = os.WriteFile(marker, []byte(started+"\n"+act), 0o644) })
	// Let Windows record a crash in native code (GDI+, user32) as an
	// Application Error with its module and code: Go turns that record off
	// at start, so such a crash left no trace at all (B136).
	winapi.ReportNativeFaults()
	write(fmt.Sprintf("\n--- AFKed %s started %s ---\n", version, time.Now().Format(time.RFC3339)))
	_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	safe.SetReporter(func(msg string) {
		write(time.Now().Format(time.RFC3339) + " " + msg + "\n")
		logf("%s", strings.SplitN(msg, "\n", 2)[0])
	})
	return func() { safe.SetPersist(nil); _ = os.Remove(marker) }
}

// windowsFaultRecord returns Windows' Application Error / .NET Runtime /
// Windows Error Reporting entries for AFKed.exe since the run started.
func windowsFaultRecord(since string) string {
	t0, err := time.Parse(time.RFC3339, since)
	if err != nil {
		return ""
	}
	q := "*[System[(EventID=1000 or EventID=1001 or EventID=1002) and TimeCreated[@SystemTime>='" + t0.UTC().Format("2006-01-02T15:04:05") + "']]]"
	c := exec.Command("wevtutil", "qe", "Application", "/q:"+q, "/f:text", "/c:20")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	out, err := c.Output()
	if err != nil {
		return ""
	}
	var keep []string
	for _, ev := range strings.Split(string(out), "Event[") {
		if strings.Contains(strings.ToLower(ev), "afked.exe") {
			keep = append(keep, "Event["+strings.TrimSpace(ev))
		}
	}
	if len(keep) == 0 {
		return ""
	}
	s := strings.Join(keep, "\n") + "\n"
	if len(s) > 16<<10 {
		s = s[:16<<10] + "…\n"
	}
	return s
}
