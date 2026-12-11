package browserwin

import (
	"os"
	"path/filepath"
	"testing"

	"afked/internal/discordapp"
)

// TestReuseOpenSiteWindow: a browser already on Wowhead is reused; other
// sites, other apps and short domains are not matched.
func TestReuseOpenSiteWindow(t *testing.T) {
	ws := []discordapp.Window{
		{Handle: 1, Exe: `C:\Games\Wow.exe`, Title: "World of Warcraft - Wowhead fan", Visible: true},
		{Handle: 2, Exe: `C:\Program Files\Google\Chrome\Application\chrome.exe`, Title: "Raid tier list - Icy Veins - Google Chrome", Visible: true},
		{Handle: 3, Exe: `C:\Program Files\Google\Chrome\Application\chrome.exe`, Title: "Onyxia Guide - Wowhead - Google Chrome", Visible: true},
	}
	if got := Pick(ws, "https://www.wowhead.com/classic"); got != 3 {
		t.Fatalf("Wowhead window: got %d", got)
	}
	if got := Pick(ws, "https://www.icy-veins.com/wow/"); got != 2 {
		t.Fatalf("Icy Veins (hyphen in domain): got %d", got)
	}
	if Pick(ws, "https://www.curseforge.com") != 0 {
		t.Fatal("not open: open a new tab")
	}
	if Pick(ws, "https://u.gg") != 0 {
		t.Fatal("short domains are too ambiguous to match")
	}
}

// TestDesktopAppForSite: CurseForge links open its app when installed.
func TestDesktopAppForSite(t *testing.T) {
	a, ok := AppFor("https://www.curseforge.com/wow")
	if !ok || a.Scheme != "curseforge" {
		t.Fatal("CurseForge has a desktop app")
	}
	if _, ok := AppFor("https://www.wowhead.com"); ok {
		t.Fatal("Wowhead has no app")
	}
	ws := []discordapp.Window{{Handle: 7, Exe: `C:\Users\a\AppData\Local\Programs\CurseForge Windows\CurseForge.exe`, Title: "CurseForge", Visible: true}}
	if PickApp(ws, a) != 7 {
		t.Fatal("running app window")
	}
	overwolf := []discordapp.Window{{Handle: 9, Exe: `C:\Program Files (x86)\Overwolf\Overwolf.exe`, Title: "CurseForge", Visible: true}}
	if PickApp(overwolf, a) != 9 {
		t.Fatal("CurseForge inside Overwolf, found by its title")
	}
	if got := CommandExe(`"C:\Users\a\AppData\Local\Programs\CurseForge Windows\CurseForge.exe" "%1"`); got != `C:\Users\a\AppData\Local\Programs\CurseForge Windows\CurseForge.exe` {
		t.Fatalf("CommandExe: %q", got)
	}
	if got := CommandExe(`C:\Apps\cf.exe --url=%1`); got != `C:\Apps\cf.exe` {
		t.Fatalf("CommandExe unquoted: %q", got)
	}
}

// Founder (2026-12-11): "for some reason the curse forge opened overwolf".
// His CurseForge is the Overwolf edition: no CurseForge.exe, its window is
// Overwolf's, titled "CurseForge". It's found by its Start menu shortcut,
// recognised by title, and minimized when it's the window in front.
func TestCurseForgeOverwolfEdition(t *testing.T) {
	app, ok := AppFor("https://www.curseforge.com/wow")
	if !ok || app.Shortcut == "" {
		t.Fatal("CurseForge needs a Start menu shortcut name")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "Overwolf")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	lnk := filepath.Join(dir, "CurseForge.lnk")
	if err := os.WriteFile(lnk, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FindShortcut([]string{"", filepath.Join(root, "missing"), root}, app.Shortcut); got != lnk {
		t.Fatalf("shortcut: got %q, want %q", got, lnk)
	}
	if got := FindShortcut([]string{root}, "Nothing"); got != "" {
		t.Fatalf("no shortcut: got %q", got)
	}
	ow := `C:\Users\p\AppData\Local\Overwolf\OverwolfBrowser.exe`
	if !IsApp(ow, "CurseForge", app) || IsApp(ow, "Overwolf", app) {
		t.Fatal("the Overwolf-hosted window is CurseForge by its title only")
	}
	ws := []discordapp.Window{
		{Handle: 1, Exe: ow, Title: "Overwolf", Visible: true},
		{Handle: 2, Exe: ow, Title: "CurseForge", Visible: true},
	}
	if got := PickApp(ws, app); got != 2 {
		t.Fatalf("running: got %d", got)
	}
	hidden := []discordapp.Window{{Handle: 7, Exe: `C:\x\CurseForge.exe`, Title: "CurseForge", Visible: false}}
	if PickApp(hidden, app) != 0 || PickHidden(hidden, app) != 7 {
		t.Fatal("closed to the tray: shown again, not launched twice")
	}
}

func TestCommandArgsKeepAppID(t *testing.T) {
	cmd := `"C:\Program Files (x86)\Overwolf\OverwolfLauncher.exe" -launchapp cchhcaiapeikjbdbpfplgmpobbcdkdaphclbmkbj -from-protocol "%1"`
	got := CommandArgs(cmd)
	want := []string{"-launchapp", "cchhcaiapeikjbdbpfplgmpobbcdkdaphclbmkbj", "-from-protocol"}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q", got)
		}
	}
	if a := CommandArgs(`"C:\x\CurseForge.exe" "%1"`); len(a) != 0 {
		t.Fatalf("plain: got %q", a)
	}
}
