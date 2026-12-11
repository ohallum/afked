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

// Founder (2026-12-11): "if I pull discord up myself then press the
// discord button, won't work… prob the same for curse forge". An app the
// player opened is "up" when it's in front, or showing above the game,
// even if the game or AFKed has the focus; then the button minimizes it.
func TestOnTop(t *testing.T) {
	isD := func(w Window) bool { return IsDiscordExe(w.Exe) }
	d := Window{Handle: 2, Exe: `C:\x\Discord\app-1\Discord.exe`, Title: "#general - Discord", Visible: true}
	game := Window{Handle: 3, Exe: `C:\g\cod.exe`, Title: "", Visible: true, Game: true}
	afk := Window{Handle: 1, Exe: `C:\a\AFKed.exe`, Title: "AFKed", Visible: true, Self: true}
	if OnTop([]Window{afk, d, game}, 3, isD) != 2 {
		t.Fatal("Discord showing above the game (focus in the game): it's up")
	}
	if OnTop([]Window{afk, d, game}, 2, isD) != 2 {
		t.Fatal("Discord in front: it's up")
	}
	if OnTop([]Window{afk, game, d}, 3, isD) != 0 {
		t.Fatal("Discord behind the game (even an untitled game window): not up")
	}
	md := d
	md.Minimized = true
	if OnTop([]Window{afk, md, game}, 3, isD) != 0 {
		t.Fatal("minimized: not up")
	}
	if OnTop([]Window{afk, d}, 1, isD) != 2 {
		t.Fatal("no game window, Discord showing: up")
	}
}
