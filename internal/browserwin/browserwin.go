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
