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
	// Minimized and Game: for OnTop (the list is front to back).
	Minimized bool
	Game      bool // the running game's window
	Self      bool // AFKed's own window
	// Helper: a pop-up or toast (tool window), a window Windows has
	// cloaked, or one too small to be an app's main window. Never the
	// window the buttons act on (founder, 2026-12-11: pressing Discord
	// nine times kept "minimizing" one of Discord's notification pop-ups).
	Helper bool
}

// mainCandidate: could be an app's main window.
func mainCandidate(w Window) bool {
	return w.Visible && !w.Owned && !w.Helper && strings.TrimSpace(w.Title) != ""
}

// OnTop: the app's window that is up on screen, or 0. Up means the window
// in front, or visible, not minimized and above the game in the window
// stack (founder, 2026-12-11: "if I pull discord up myself then press the
// discord button, won't work": opening Discord from its taskbar and then
// clicking into AFKed or the game left it visible but not "in front", so
// the button tried to raise it instead of minimizing it). ws is front to
// back; fg is the foreground window.
func OnTop(ws []Window, fg uintptr, isApp func(Window) bool) uintptr {
	for _, w := range ws {
		if w.Handle == fg && mainCandidate(w) && !w.Minimized && !w.Self && isApp(w) {
			return w.Handle
		}
	}
	for _, w := range ws {
		if w.Game && w.Visible && !w.Minimized && !w.Owned {
			return 0 // the game is above any of the app's windows
		}
		if !mainCandidate(w) || w.Self {
			continue
		}
		if isApp(w) && !w.Minimized {
			return w.Handle
		}
	}
	return 0
}

// Pick returns Discord's main window: visible, unowned and titled
// (minimized windows count; a window hidden in the tray isn't listed as
// visible, so the discord:// link shows it instead). 0 if none.
func Pick(ws []Window) uintptr {
	for _, w := range ws {
		if mainCandidate(w) && IsDiscordExe(w.Exe) {
			return w.Handle
		}
	}
	return 0
}
