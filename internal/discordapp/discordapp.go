// Package discordapp picks the player's Discord window so AFKed's Discord
// button can bring it forward (founder, 2026-12-11: "if my discord is open
// in background or minimized… it doesn't open discord up"). Platform-
// neutral selection; the Windows calls live in cmd/afked.
package discordapp

import (
	"path/filepath"
	"strings"
)

// IsDiscordExe: Discord's stable, PTB and Canary apps.
func IsDiscordExe(path string) bool {
	switch strings.ToLower(filepath.Base(strings.ReplaceAll(path, `\`, "/"))) {
	case "discord.exe", "discordptb.exe", "discordcanary.exe":
		return true
	}
	return false
}

// Window is a top-level window as Windows reports it.
type Window struct {
	Handle  uintptr
	Exe     string
	Title   string
	Visible bool
	Owned   bool // has an owner (popups, notifications)
}

// Pick returns Discord's main window: visible, unowned and titled
// (minimized windows count; a window hidden in the tray isn't listed as
// visible, so the discord:// link shows it instead). 0 if none.
func Pick(ws []Window) uintptr {
	for _, w := range ws {
		if w.Visible && !w.Owned && strings.TrimSpace(w.Title) != "" && IsDiscordExe(w.Exe) {
			return w.Handle
		}
	}
	return 0
}
