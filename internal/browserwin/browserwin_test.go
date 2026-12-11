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
