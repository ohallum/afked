// AFKed for Windows — You Were AFK. We Weren't.
// Install once, launch a game, see what you missed, get back to playing.
package main

import (
	"afked/internal/images"
	"afked/internal/intel"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"afked/internal/app"
	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/detect"
	"afked/internal/overlay"
	"afked/internal/sources"
	"afked/internal/store"
	"afked/internal/tray"
	"afked/internal/winapi"
)

var (
	version = "0.16.1-dev"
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
	cmdPrivacy
	cmdLargerText
	cmdDeep
	cmdClearData
	cmdReset
	cmdCornerTR
	cmdCornerTL
	cmdCornerBR
	cmdCornerBL
	cmdSize320
	cmdSize400
	cmdSize480
	cmdFullscreenNotice
)

const privacyText = "AFKed runs on this PC only.\n\n" +
	"• No account, no sign-in, no telemetry.\n" +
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
	steam := sources.NewGuard(sources.NewSteamNews(), "steam-news")
	steam.Disabled = cat.SourceDisabled
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	feeds.Disabled = cat.SourceDisabled // per-source kill switch (reddit, youtube, site IDs)
	feedGuard := sources.NewGuard(feeds, "game-feeds")
	feedGuard.Disabled = cat.SourceDisabled
	a := app.New(st, watcher, ov, steam, feedGuard)
	imgCache := images.New(filepath.Join(st.Dir(), "images"))
	a.Images = imgCache
	ov.Images = imgCache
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
	// Game Discovery: similar catalog games the player doesn't have.
	a.Discover = func(key string) []intel.Suggestion {
		owned := map[string]bool{}
		for _, ig := range watcher.Library(time.Now()) {
			if g := cat.LookupKey(ig.Key); g != nil {
				owned[g.ID] = true
			}
		}
		return intel.Recommend(cat, key, owned, 3)
	}
	a.Log = logf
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
	ov.CB = overlay.Callbacks{Dismiss: a.Dismiss, Expanded: a.Expanded, Open: a.OpenStory, SetShow: a.SetGameShow,
		OpenGame: func(key string) { go a.ShowGame(key) }}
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

	t := &tray.Tray{Tip: "AFKed — watching for games", QuitMsg: msgTrayQuit}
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
				{ID: cmdCornerTL, Text: "Top left", Checked: corner == "top-left"},
				{ID: cmdCornerBR, Text: "Bottom right", Checked: corner == "bottom-right"},
				{ID: cmdCornerBL, Text: "Bottom left", Checked: corner == "bottom-left"},
			}},
			{Text: "Size", Sub: []winapi.MenuItem{
				{ID: cmdSize320, Text: "Compact (single column)", Checked: width <= 480},
				{ID: cmdSize400, Text: "Standard (sections, default)", Checked: width == 760},
				{ID: cmdSize480, Text: "Large (sections)", Checked: width == 900},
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
	t.OnCmd = func(id uint32) {
		st := a.Settings()
		save := func() { a.SetSettings(st); watcher.DeepInspection = st.DeepDetection }
		switch id {
		case cmdShow:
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
			winapi.MessageBox(appName, "You're running AFKed "+version+".\n\nAutomatic, signed updates arrive with the public release. Until then, get new builds from the same place you got this one.")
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
		case cmdCornerTR, cmdCornerTL, cmdCornerBR, cmdCornerBL:
			st.Overlay.Corner = map[uint32]string{cmdCornerTR: "top-right", cmdCornerTL: "top-left", cmdCornerBR: "bottom-right", cmdCornerBL: "bottom-left"}[id]
			save()
		case cmdSize320, cmdSize400, cmdSize480:
			st.Overlay.Width = map[uint32]int{cmdSize320: 400, cmdSize400: 760, cmdSize480: 900}[id]
			save()
		case cmdPrivacy:
			winapi.MessageBox("AFKed privacy", privacyText)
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
		case cmdQuit:
			winapi.PostQuitMessage(0)
		}
	}
	t.OnNotifyClick = func() { a.ShowLast() }
	// Alt+Shift+A: bring the briefing back (or close it), any time.
	t.OnHotkey = func() { go a.ToggleLast() }
	ov.CB.Covered = func() { a.Covered(t.Notify) }
	ov.CB.Settings = func() { t.ShowSubmenu("Settings") }
	if err := t.Start(); err != nil {
		logf("tray: %v", err)
	} else if !t.HotkeyOK {
		logf("hotkey Alt+Shift+A is taken by another app; use the tray icon")
	}
	if firstRun {
		t.Notify("You're set. Just play.", "Launch a game and AFKed shows what you missed, top-right. Press Alt+Shift+A any time to bring it back.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	logf("started %s (data %s, first run %v)", version, dataDir, firstRun)

	switch {
	case *demo:
		showDemo()
	case *demoCaught:
		ov.Show(briefing.DemoCaughtUp(time.Now()))
	}

	winapi.MessageLoop()

	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	t.Remove()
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
