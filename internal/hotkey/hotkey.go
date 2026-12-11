// Package hotkey turns a custom reopen shortcut ("ctrl+alt+f9") into the
// modifier flags and virtual-key code RegisterHotKey takes, and back.
// Platform-neutral so it can be tested anywhere (founder, 2026-12-11:
// "have a way that there can be a custom hot key").
package hotkey

import (
	"fmt"
	"strings"
)

// RegisterHotKey modifier flags.
const (
	Alt   uint32 = 0x1
	Ctrl  uint32 = 0x2
	Shift uint32 = 0x4
	Win   uint32 = 0x8
)

var modNames = []struct {
	flag      uint32
	id, label string
}{{Win, "win", "Win"}, {Ctrl, "ctrl", "Ctrl"}, {Alt, "alt", "Alt"}, {Shift, "shift", "Shift"}}

// KeyName is the label of a supported key ("" if the key can't be used).
func KeyName(vk uint32) string {
	switch {
	case vk >= 'A' && vk <= 'Z', vk >= '0' && vk <= '9':
		return string(rune(vk))
	case vk >= 0x70 && vk <= 0x7B:
		return fmt.Sprintf("F%d", vk-0x6F)
	}
	return ""
}

func keyCode(s string) (uint32, bool) {
	s = strings.ToUpper(s)
	if len(s) == 1 && (s[0] >= 'A' && s[0] <= 'Z' || s[0] >= '0' && s[0] <= '9') {
		return uint32(s[0]), true
	}
	var n int
	if _, err := fmt.Sscanf(s, "F%d", &n); err == nil && n >= 1 && n <= 12 && s == fmt.Sprintf("F%d", n) {
		return uint32(0x6F + n), true
	}
	return 0, false
}

// Reserved combinations Windows or games rely on.
func reserved(mods, vk uint32) bool {
	return (mods == Alt && vk == 0x73) || // Alt+F4 closes the game
		mods&Win != 0 && mods&^Win == 0 && (vk == 'L' || vk == 'D' || vk == 'E' || vk == 'R') ||
		mods == Ctrl && (vk == 'C' || vk == 'V' || vk == 'X' || vk == 'Z' || vk == 'A' || vk == 'S')
}

// Valid reports whether a combination can be used as the shortcut: a
// supported key, with Ctrl, Alt or Win held (F-keys may stand alone or
// with Shift), and not a combination Windows or games need.
func Valid(mods, vk uint32) error {
	name := KeyName(vk)
	if name == "" {
		return fmt.Errorf("use a letter, a number or F1–F12")
	}
	fkey := vk >= 0x70
	if !fkey && mods&(Ctrl|Alt|Win) == 0 {
		return fmt.Errorf("hold Ctrl, Alt or Win with %s", name)
	}
	if reserved(mods, vk) {
		return fmt.Errorf("%s is used by Windows or your game", Label(Format(mods, vk)))
	}
	return nil
}

// Format is the saved ID of a combination ("ctrl+alt+f9").
func Format(mods, vk uint32) string {
	var p []string
	for _, m := range modNames {
		if mods&m.flag != 0 {
			p = append(p, m.id)
		}
	}
	return strings.Join(append(p, strings.ToLower(KeyName(vk))), "+")
}

// Parse reads a saved ID back. ok is false for anything malformed or
// not Valid, so a bad settings file never registers a stray shortcut.
func Parse(id string) (mods, vk uint32, ok bool) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(id)), "+")
	if len(parts) < 1 || parts[0] == "" {
		return 0, 0, false
	}
	for _, p := range parts[:len(parts)-1] {
		found := false
		for _, m := range modNames {
			if p == m.id && mods&m.flag == 0 {
				mods |= m.flag
				found = true
			}
		}
		if !found {
			return 0, 0, false
		}
	}
	vk, ok = keyCode(parts[len(parts)-1])
	if !ok || Valid(mods, vk) != nil {
		return 0, 0, false
	}
	return mods, vk, true
}

// Label is how a saved ID reads in the app ("Ctrl+Alt+F9").
func Label(id string) string {
	parts := strings.Split(id, "+")
	for i, p := range parts {
		if i == len(parts)-1 {
			parts[i] = strings.ToUpper(p)
			continue
		}
		for _, m := range modNames {
			if p == m.id {
				parts[i] = m.label
			}
		}
	}
	return strings.Join(parts, "+")
}

// Preset: a ready-made shortcut offered in Settings.
type Preset struct{ ID, Label string }

// Presets: the shortcuts Settings offers before "Custom…". There is no Off
// (founder, 2026-12-11: "don't give an option for off on overlay
// shortcut"): the shortcut is how a player gets AFKed back mid-game.
var Presets = []Preset{{"", "Alt+Shift+A"}, {"ctrl+shift+a", "Ctrl+Shift+A"}, {"ctrl+alt+a", "Ctrl+Alt+A"}}

// Normalize: a saved choice AFKed still offers ("off" from earlier
// versions goes back to the default).
func Normalize(id string) string {
	if strings.EqualFold(strings.TrimSpace(id), "off") {
		return ""
	}
	return id
}
