package discordapp

import "testing"

// TestPickDiscordWindow: the main Discord window is chosen over its popups
// and other apps; a Discord hidden in the tray yields 0 (use the link).
func TestPickDiscordWindow(t *testing.T) {
	ws := []Window{
		{Handle: 1, Exe: `C:\Games\wow.exe`, Title: "World of Warcraft", Visible: true},
		{Handle: 2, Exe: `C:\Users\a\AppData\Local\Discord\app-1.0.9\Discord.exe`, Title: "", Visible: true},
		{Handle: 3, Exe: `C:\Users\a\AppData\Local\Discord\app-1.0.9\Discord.exe`, Title: "Discord Updater", Visible: true, Owned: true},
		{Handle: 4, Exe: `C:\Users\a\AppData\Local\DiscordPTB\app-1.0\DiscordPTB.exe`, Title: "#general - Discord", Visible: true},
	}
	if got := Pick(ws); got != 4 {
		t.Fatalf("Pick = %d, want 4", got)
	}
	ws[3].Visible = false // closed to tray
	if Pick(ws) != 0 {
		t.Fatal("hidden in the tray: no window to raise")
	}
	if IsDiscordExe("notdiscord.exe") || !IsDiscordExe("DiscordCanary.exe") {
		t.Fatal("IsDiscordExe")
	}
}
