package browserwin

import (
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
