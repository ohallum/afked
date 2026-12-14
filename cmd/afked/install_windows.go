package main

import (
	"afked/internal/brand"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"afked/internal/winapi"
)

// Install once. Just play.
//
// The first time AFKed.exe is opened from anywhere (e.g. Downloads), it
// copies itself to %LOCALAPPDATA%\Programs\AFKed, registers in Windows'
// Installed Apps list (per-user, no admin rights), and restarts from there.
// Uninstalling from Settings › Apps removes the program, its startup entry
// and its local data.

const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\AFKed`

// msgTrayQuit asks a running AFKed to exit (sent to its tray window).
const msgTrayQuit = winapi.WM_APP + 60

func installDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	return filepath.Join(base, "Programs", appName)
}

func samePath(a, b string) bool {
	ca, _ := filepath.Abs(a)
	cb, _ := filepath.Abs(b)
	return strings.EqualFold(filepath.Clean(ca), filepath.Clean(cb))
}

// quitRunning asks an already-running AFKed to exit and waits briefly.
func quitRunning() {
	h := winapi.FindWindow("AFKedTray")
	if h == 0 {
		return
	}
	winapi.PostMessage(h, msgTrayQuit, 0, 0)
	for i := 0; i < 30 && winapi.FindWindow("AFKedTray") != 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	_ = os.Remove(dst)
	return os.Rename(tmp, dst)
}

// ensureInstalled installs (or updates) the per-user copy when running from
// elsewhere. It returns true if the installed copy was launched and this
// process should exit.
func ensureInstalled(exe string, extraArgs string) bool {
	dir := installDir()
	target := filepath.Join(dir, appName+".exe")
	if samePath(exe, target) {
		registerUninstall(target) // keep version/size current
		return false
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false // can't install: run portably from here
	}
	quitRunning() // replacing an older running copy
	if err := copyFile(exe, target); err != nil {
		return false
	}
	registerUninstall(target)
	args := "--installed"
	if extraArgs != "" {
		args += " " + extraArgs
	}
	return winapi.Run(target, args) == nil
}

func registerUninstall(target string) {
	var sizeKB uint32
	if fi, err := os.Stat(target); err == nil {
		sizeKB = uint32(fi.Size() / 1024)
	}
	_ = winapi.RegWriteHKCU(uninstallKey, map[string]string{
		"DisplayName":     appName,
		"DisplayVersion":  version,
		"Publisher":       "AFKed",
		"URLInfoAbout":    "https://afked.ai",
		"DisplayIcon":     target,
		"InstallLocation": filepath.Dir(target),
		"UninstallString": `"` + target + `" --uninstall`,
		"Comments":        brand.Slogan + " " + brand.Support + " " + brand.Tagline,
	}, map[string]uint32{"NoModify": 1, "NoRepair": 1, "EstimatedSize": sizeKB})
}

// uninstall removes startup + Installed Apps entries, then hands off file
// deletion to a temporary copy (a running exe can't delete itself).
func uninstall(exe, dataDir string) {
	quitRunning()
	_ = winapi.SetAutostart(appName, "", false)
	winapi.RegDeleteHKCU(uninstallKey)
	tmp := filepath.Join(os.TempDir(), "afked-uninstall.exe")
	if copyFile(exe, tmp) == nil {
		_ = winapi.Run(tmp, `--cleanup "`+installDir()+`" "`+dataDir+`"`)
		return
	}
	winapi.MessageBox(appName, "AFKed has been removed from startup. You can delete "+installDir()+" manually.")
}

// cleanup deletes the install and data folders once the old process exits.
func cleanup(dirs []string) {
	for _, d := range dirs {
		if d == "" || !strings.Contains(strings.ToLower(d), "afked") {
			continue // safety: only ever delete AFKed's own folders
		}
		for i := 0; i < 20; i++ {
			if os.RemoveAll(d) == nil {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
	winapi.MessageBox(appName, "AFKed has been uninstalled. Thanks for playing.")
}
