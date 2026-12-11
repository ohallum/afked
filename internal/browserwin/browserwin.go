// Package browserwin finds a browser window already showing a site, so a
// Toolkit link can bring it forward instead of opening a new tab (founder,
// 2026-12-11: "if… it's already opened, it shouldn't open a new tab").
// Windows only exposes each browser window's title, which names the site
// of the tab that's showing; AFKed reads titles locally and stores nothing.
package browserwin

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"afked/internal/discordapp"
)

var browsers = map[string]bool{"chrome.exe": true, "msedge.exe": true, "firefox.exe": true, "brave.exe": true,
	"opera.exe": true, "opera_gx.exe": true, "vivaldi.exe": true, "arc.exe": true, "librewolf.exe": true}

// IsBrowser: a common desktop browser's executable.
func IsBrowser(exe string) bool {
	return browsers[strings.ToLower(filepath.Base(strings.ReplaceAll(exe, `\`, "/")))]
}

// SiteWords: how a site's name shows in tab titles, from its domain
// ("www.icy-veins.com" → "icy-veins", "icy veins"). Short labels are
// skipped (too likely to match by chance).
func SiteWords(site string) []string {
	u, err := url.Parse(site)
	if err != nil {
		return nil
	}
	parts := strings.Split(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), ".")
	if len(parts) < 2 {
		return nil
	}
	label := parts[len(parts)-2]
	if len(parts) > 2 && len(label) <= 3 { // co.uk
		label = parts[len(parts)-3]
	}
	if len(label) < 4 {
		return nil
	}
	out := []string{label}
	if s := strings.ReplaceAll(label, "-", " "); s != label {
		out = append(out, s)
	}
	return out
}

// Pick: a visible browser window whose title names the site; 0 if none.
func Pick(ws []discordapp.Window, site string) uintptr {
	words := SiteWords(site)
	if len(words) == 0 {
		return 0
	}
	for _, w := range ws {
		if !w.Visible || w.Owned || !IsBrowser(w.Exe) {
			continue
		}
		t := strings.ToLower(w.Title)
		for _, wd := range words {
			if strings.Contains(t, wd) {
				return w.Handle
			}
		}
	}
	return 0
}

// DesktopApp is a site's desktop app: opened instead of the website when
// it's installed (founder, 2026-12-11: "for curse forge, I want it to open
// the app… if I don't have the app, it opens the website").
type DesktopApp struct {
	Scheme string   // its registered link protocol (the registry names its program)
	Exe    string   // its program file, to find a running window and to launch
	Title  string   // its window title (when it runs inside another host)
	Paths  []string // usual install places, under %LOCALAPPDATA%
	// Shortcut: its Start menu shortcut's name. Founder's PC (2026-12-11):
	// CurseForge was the Overwolf edition, with no CurseForge.exe; the
	// shortcut (Overwolf's launcher plus the app's id) is the one way that
	// opens it exactly as the player does, so it's tried first.
	Shortcut string
}

var desktopApps = map[string]DesktopApp{
	"curseforge.com": {Scheme: "curseforge", Exe: "curseforge.exe", Title: "CurseForge",
		Paths:    []string{`Programs\CurseForge Windows\CurseForge.exe`, `Programs\CurseForge\CurseForge.exe`},
		Shortcut: "CurseForge"},
}

// CommandExe: the program in a registered protocol's open command
// ("\"C:\…\CurseForge.exe\" \"%1\"" → C:\…\CurseForge.exe).
func CommandExe(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	if strings.HasPrefix(cmd, `"`) {
		if i := strings.Index(cmd[1:], `"`); i > 0 {
			return cmd[1 : i+1]
		}
		return ""
	}
	if i := strings.Index(strings.ToLower(cmd), ".exe"); i > 0 {
		return cmd[:i+4]
	}
	return ""
}

// AppFor: the desktop app for a site, if AFKed knows one.
func AppFor(site string) (DesktopApp, bool) {
	u, err := url.Parse(site)
	if err != nil {
		return DesktopApp{}, false
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	a, ok := desktopApps[h]
	return a, ok
}

// IsApp: a window belongs to the app (its program, or its exact title when
// it runs inside a host such as Overwolf).
func IsApp(exe, title string, app DesktopApp) bool {
	if strings.EqualFold(filepath.Base(strings.ReplaceAll(exe, `\`, "/")), app.Exe) {
		return true
	}
	return app.Title != "" && strings.EqualFold(strings.TrimSpace(title), app.Title)
}

// PickApp: the app's main window among top-level windows; 0 if none.
func PickApp(ws []discordapp.Window, app DesktopApp) uintptr {
	for _, w := range ws {
		if !w.Visible || w.Owned || strings.TrimSpace(w.Title) == "" {
			continue
		}
		if IsApp(w.Exe, w.Title, app) {
			return w.Handle
		}
	}
	return 0
}

// PickHidden: the app's main window while it's closed to the tray (hidden,
// still running), so it can be shown instead of launched a second time.
func PickHidden(ws []discordapp.Window, app DesktopApp) uintptr {
	for _, w := range ws {
		if w.Visible || w.Owned || strings.TrimSpace(w.Title) == "" {
			continue
		}
		if strings.EqualFold(filepath.Base(strings.ReplaceAll(w.Exe, `\`, "/")), app.Exe) {
			return w.Handle
		}
	}
	return 0
}

// FindShortcut: "<name>.lnk" in the Start menu folders (each root and up to
// two folders down, e.g. Programs\Overwolf\CurseForge.lnk); "" if none.
func FindShortcut(roots []string, name string) string {
	want := strings.ToLower(name) + ".lnk"
	var walk func(dir string, depth int) string
	walk = func(dir string, depth int) string {
		es, err := os.ReadDir(dir)
		if err != nil {
			return ""
		}
		for _, e := range es {
			if !e.IsDir() && strings.ToLower(e.Name()) == want {
				return filepath.Join(dir, e.Name())
			}
		}
		if depth == 0 {
			return ""
		}
		for _, e := range es {
			if e.IsDir() {
				if p := walk(filepath.Join(dir, e.Name()), depth-1); p != "" {
					return p
				}
			}
		}
		return ""
	}
	for _, r := range roots {
		if r == "" {
			continue
		}
		if p := walk(r, 2); p != "" {
			return p
		}
	}
	return ""
}

// CommandArgs: the arguments after the program in a registered open
// command, without the link placeholder ("%1"). Overwolf's CurseForge
// needs its "-launchapp <id>": started bare, Overwolf opened on its own.
func CommandArgs(cmd string) []string {
	cmd = strings.TrimSpace(cmd)
	exe := CommandExe(cmd)
	if exe == "" {
		return nil
	}
	rest := cmd[strings.Index(cmd, exe)+len(exe):]
	rest = strings.TrimPrefix(rest, `"`)
	var out []string
	for _, f := range splitArgs(rest) {
		if f != "" && !strings.Contains(f, "%1") && !strings.Contains(f, "%L") {
			out = append(out, f)
		}
	}
	return out
}

func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case (r == ' ' || r == '\t') && !quoted:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	return append(out, cur.String())
}
