// Package browserwin finds a browser window already showing a site, so a
// Toolkit link can bring it forward instead of opening a new tab (founder,
// 2026-12-11: "if… it's already opened, it shouldn't open a new tab").
// Windows only exposes each browser window's title, which names the site
// of the tab that's showing; AFKed reads titles locally and stores nothing.
package browserwin

import (
	"net/url"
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
}

var desktopApps = map[string]DesktopApp{
	"curseforge.com": {Scheme: "curseforge", Exe: "curseforge.exe", Title: "CurseForge",
		Paths: []string{`Programs\CurseForge Windows\CurseForge.exe`, `Programs\CurseForge\CurseForge.exe`}},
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

// PickApp: the app's main window among top-level windows (by its program,
// or its exact title when it runs inside a host such as Overwolf); 0 if
// none.
func PickApp(ws []discordapp.Window, app DesktopApp) uintptr {
	for _, w := range ws {
		if !w.Visible || w.Owned || strings.TrimSpace(w.Title) == "" {
			continue
		}
		if strings.EqualFold(filepath.Base(strings.ReplaceAll(w.Exe, `\`, "/")), app.Exe) || (app.Title != "" && strings.EqualFold(strings.TrimSpace(w.Title), app.Title)) {
			return w.Handle
		}
	}
	return 0
}
