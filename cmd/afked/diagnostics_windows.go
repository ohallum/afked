package main

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"afked/internal/app"
	"afked/internal/detect"
	"afked/internal/winapi"
)

// writeDiagnostics bundles what's needed to debug AFKed on a player's PC
// into one zip on their Desktop (tray › Save diagnostics…, 2026-12-08).
// Nothing is sent anywhere: the player decides whether to share it.
// Contains: afked.log, settings.json, the last self-test's cloud-blocked
// feed report (if any) and a summary (version, Windows, current game,
// launcher libraries found, games running now).
func writeDiagnostics(a *app.App, w *detect.Watcher, dataDir, dir string) (string, error) {
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, "Desktop")
		if _, err := os.Stat(dir); err != nil {
			dir = home
		}
	}
	out := filepath.Join(dir, "AFKed-diagnostics-"+time.Now().Format("2006-01-02-1504")+".zip")
	f, err := os.Create(out)
	if err != nil {
		return "", err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	add := func(name string, b []byte) {
		if wr, err := z.Create(name); err == nil {
			wr.Write(b)
		}
	}
	for _, n := range []string{"afked.log", "settings.json", "crash.log"} {
		if b, err := os.ReadFile(filepath.Join(dataDir, n)); err == nil {
			add(n, b)
		}
	}
	var s strings.Builder
	fmt.Fprintf(&s, "AFKed %s (%s)\r\n%s · %s/%s\r\nSaved %s\r\n\r\n", version, commit, winapi.WindowsVersion(), runtime.GOOS, runtime.GOARCH, time.Now().Format(time.RFC1123))
	if a == nil {
		// self-test: no running app
	} else if key, name := a.CurrentGame(); key != "" {
		fmt.Fprintf(&s, "Current game: %s (%s)\r\n\r\n", name, key)
	}
	now := time.Now()
	running, weak := w.Diagnose(now)
	fmt.Fprintf(&s, "Games running now (%d):\r\n", len(running))
	for _, g := range running {
		fmt.Fprintf(&s, "  %s  [%s via %s, pid %d]\r\n", g.Name, g.Key, g.Source, g.PID)
	}
	fmt.Fprintf(&s, "Possible games (not confirmed) (%d):\r\n", len(weak))
	for _, g := range weak {
		fmt.Fprintf(&s, "  %s  [%s, pid %d]\r\n", g.Name, g.Key, g.PID)
	}
	lib := w.Library(now)
	fmt.Fprintf(&s, "\r\nInstalled games found in launcher libraries (%d):\r\n", len(lib))
	for _, g := range lib {
		tool := ""
		if g.Tool {
			tool = " (tool)"
		}
		fmt.Fprintf(&s, "  %s  [%s, %s]%s\r\n", g.Name, g.Key, g.Launcher, tool)
	}
	add("summary.txt", []byte(s.String()))
	if err := z.Close(); err != nil {
		return "", err
	}
	return out, nil
}
