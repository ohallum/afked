// AFKed for Windows — You Were AFK. We Weren't.
// Install once, launch a game, see what you missed, get back to playing.
package main

import (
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

var version = "0.2.0-dev"

const appName = "AFKed"

// Tray menu command IDs.
const (
	cmdShow = iota + 100
	cmdDemo
	cmdAutostart
	cmdUnmute
	cmdData
	cmdQuit
)

// winSystem implements detect.System using read-only OS queries.
type winSystem struct{}

func (winSystem) Processes() ([]detect.Process, error) {
	ps, err := winapi.Processes()
	if err != nil {
		return nil, err
	}
	out := make([]detect.Process, len(ps))
	for i, p := range ps {
		out[i] = detect.Process{PID: p.PID, Exe: p.Exe}
	}
	return out, nil
}
func (winSystem) ProcessPath(pid uint32) string { return winapi.ProcessPath(pid) }
func (winSystem) SteamRunningAppID() int {
	return int(winapi.RegDWORD(`Software\Valve\Steam`, "RunningAppID"))
}
func (winSystem) SteamPath() string {
	return filepath.FromSlash(winapi.RegString(`Software\Valve\Steam`, "SteamPath"))
}
func (winSystem) EpicManifestDir() string {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	return filepath.Join(pd, "Epic", "EpicGamesLauncher", "Data", "Manifests")
}

func main() {
	demo := flag.Bool("demo", false, "show a sample briefing for a fictional game")
	demoCaught := flag.Bool("demo-caughtup", false, "show the compact caught-up state")
	background := flag.Bool("background", false, "started by Windows at login")
	showVersion := flag.Bool("version", false, "print version")
	uninstall := flag.Bool("uninstall", false, "remove from startup and exit (data folder is kept)")
	flag.Parse()
	_ = background
	if *showVersion {
		fmt.Println(appName, version)
		return
	}
	if *uninstall {
		_ = winapi.SetAutostart(appName, "", false)
		return
	}

	// All windows live on this OS thread with one message loop.
	runtime.LockOSThread()
	winapi.EnablePerMonitorDPI()
	if !winapi.SingleInstance(`Local\AFKed.SingleInstance`) {
		return
	}

	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	dataDir := filepath.Join(base, appName)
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
	ov := &overlay.Overlay{}
	a := app.New(st, watcher, ov, sources.NewSteamNews())
	a.Log = logf
	a.Opener = winapi.OpenURL
	ov.Settings = func() store.OverlaySettings { return a.Settings().Overlay }
	ov.GamePID = func() uint32 {
		if g := watcher.Active(); g != nil {
			return g.PID
		}
		return 0
	}
	ov.CB = overlay.Callbacks{Dismiss: a.Dismiss, Expanded: a.Expanded, Open: a.OpenStory, Mute: a.MuteGame}
	if err := ov.Start(); err != nil {
		logf("overlay: %v", err)
		return
	}

	exe, _ := os.Executable()
	syncAutostart := func(on bool) {
		if err := winapi.SetAutostart(appName, `"`+exe+`" --background`, on); err != nil {
			logf("autostart: %v", err)
		}
	}
	if firstRun {
		a.SetSettings(a.Settings()) // persist defaults
	}
	syncAutostart(a.Settings().Autostart)
	_ = winapi.SetAutostart("GameIntel", "", false) // remove pre-rebrand prototype entry, if any

	t := &tray.Tray{Tip: "AFKed — watching for games"}
	t.Menu = func() []winapi.MenuItem {
		status := "Watching for games"
		active := watcher.Active()
		if active != nil {
			status = "Now playing: " + active.Name
		}
		items := []winapi.MenuItem{
			{ID: 1, Text: "AFKed " + version + " — " + status, Grayed: true},
			{},
			{ID: cmdShow, Text: "Show briefing", Grayed: active == nil},
			{ID: cmdDemo, Text: "Preview a sample briefing"},
			{},
			{ID: cmdAutostart, Text: "Start with Windows", Checked: a.Settings().Autostart},
		}
		if n := a.MutedCount(); n > 0 {
			items = append(items, winapi.MenuItem{ID: cmdUnmute, Text: fmt.Sprintf("Unmute games (%d muted)", n)})
		}
		return append(items,
			winapi.MenuItem{ID: cmdData, Text: "Open data folder"},
			winapi.MenuItem{},
			winapi.MenuItem{ID: cmdQuit, Text: "Quit AFKed"},
		)
	}
	t.OnCmd = func(id uint32) {
		switch id {
		case cmdShow:
			a.ShowLast()
		case cmdDemo:
			ov.Show(briefing.Demo(time.Now()))
		case cmdAutostart:
			s := a.Settings()
			s.Autostart = !s.Autostart
			a.SetSettings(s)
			syncAutostart(s.Autostart)
		case cmdUnmute:
			a.UnmuteAll()
		case cmdData:
			winapi.OpenURL(dataDir)
		case cmdQuit:
			winapi.PostQuitMessage(0)
		}
	}
	if err := t.Start(); err != nil {
		logf("tray: %v", err)
	}
	if firstRun {
		t.Notify("You're set. Just play.", "Launch a game and AFKed shows what you missed, top-right. You Were AFK. We Weren't.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	logf("started %s (data %s, first run %v)", version, dataDir, firstRun)

	switch {
	case *demo:
		ov.Show(briefing.Demo(time.Now()))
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
