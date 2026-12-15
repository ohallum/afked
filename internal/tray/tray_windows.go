// Package tray is AFKed's notification-area icon: the only persistent
// UI. It shows what AFKed is doing and holds the few settings a user
// might ever want, so there is no settings window to learn.
package tray

import (
	"afked/internal/hotkey"
	"afked/internal/safe"
	"fmt"
	"syscall"

	"afked/internal/winapi"
)

const (
	msgTray = winapi.WM_APP + 50
	iconID  = 1
)

// Tray is the notification-area icon.
type Tray struct {
	Tip     string
	Menu    func() []winapi.MenuItem // built fresh each time it opens
	OnCmd   func(id uint32)
	QuitMsg uint32 // message that asks this instance to exit (updates/uninstall)
	// OnNotifyClick runs when the user clicks a notification from the tray.
	OnNotifyClick func()
	// OnHotkey runs on Alt+Shift+A (bring the briefing back / close it).
	OnHotkey func()
	// HotkeyOK reports whether the shortcut could be registered (another
	// app may own it).
	HotkeyOK bool
	// Hotkey is the requested shortcut ID ("" default, "off"); ActiveHotkey
	// the one actually registered (a fallback when another app owns it).
	Hotkey, ActiveHotkey string
	hwnd                 uintptr
	icon                 uintptr
	created              uint32 // "TaskbarCreated" message: re-add icon if Explorer restarts
}

var the *Tray

// Start creates the hidden owner window and adds the icon (UI thread).
func (t *Tray) Start() error {
	the = t
	if err := winapi.RegisterClass("AFKedTray", syscall.NewCallback(wndProc)); err != nil {
		return err
	}
	h, err := winapi.CreateWindow(winapi.WS_EX_TOOLWINDOW, "AFKedTray", "AFKed tray", winapi.WS_POPUP, 0, 0, 0, 0)
	if err != nil {
		return err
	}
	t.hwnd = h
	t.created = winapi.RegisterWindowMessage("TaskbarCreated")
	// Tray icons are 16 px at 100% scaling; pick the matching size.
	px, n := IconPixels(int(16 * winapi.DPI(0) / 96))
	t.icon = winapi.CreateIconRGBA(n, n, px)
	t.add()
	t.SetHotkey(t.Hotkey)
	return nil
}

// Hotkeys AFKed offers, in fallback order.
var Hotkeys = []struct {
	ID, Label string
	mods, key uint32
}{
	{"alt+shift+a", "Alt+Shift+A", winapi.MOD_ALT | winapi.MOD_SHIFT, 'A'},
	{"ctrl+shift+a", "Ctrl+Shift+A", winapi.MOD_CONTROL | winapi.MOD_SHIFT, 'A'},
	{"ctrl+alt+a", "Ctrl+Alt+A", winapi.MOD_CONTROL | winapi.MOD_ALT, 'A'},
}

// SetHotkey registers the reopen shortcut ("" = default, "off" = none). If
// another app already owns it, the next free one is used (conflict
// detection); ActiveHotkey reports what is registered. Only this one
// combination is ever intercepted; nothing is hooked or injected.
func (t *Tray) SetHotkey(id string) {
	winapi.UnregisterHotKey(t.hwnd, 1)
	t.Hotkey, t.ActiveHotkey, t.HotkeyOK = id, "", false
	if id == "off" {
		return
	}
	if id == "" {
		id = Hotkeys[0].ID
	}
	// A custom shortcut first; AFKed's own ones stay the fallback.
	if mods, vk, ok := hotkey.Parse(id); ok && !builtIn(id) {
		if winapi.RegisterHotKey(t.hwnd, 1, mods|winapi.MOD_NOREPEAT, vk) {
			t.ActiveHotkey, t.HotkeyOK = hotkey.Label(id), true
			return
		}
	}
	order := []int{}
	for i, h := range Hotkeys {
		if h.ID == id {
			order = append(order, i)
		}
	}
	for i := range Hotkeys {
		if Hotkeys[i].ID != id {
			order = append(order, i)
		}
	}
	for _, i := range order {
		h := Hotkeys[i]
		if winapi.RegisterHotKey(t.hwnd, 1, h.mods|winapi.MOD_NOREPEAT, h.key) {
			t.ActiveHotkey, t.HotkeyOK = h.Label, true
			return
		}
	}
}

func builtIn(id string) bool {
	for _, h := range Hotkeys {
		if h.ID == id {
			return true
		}
	}
	return false
}

// PauseHotkey lets the shortcut through while a new one is being recorded
// (pressing the current one would otherwise close AFKed).
func (t *Tray) PauseHotkey(pause bool) {
	if pause {
		winapi.UnregisterHotKey(t.hwnd, 1)
		return
	}
	t.SetHotkey(t.Hotkey)
}

// HotkeyLabel is the label of a hotkey ID.
func HotkeyLabel(id string) string {
	if id == "" {
		id = Hotkeys[0].ID
	}
	if !builtIn(id) {
		if _, _, ok := hotkey.Parse(id); ok {
			return hotkey.Label(id)
		}
	}
	for _, h := range Hotkeys {
		if h.ID == id {
			return h.Label
		}
	}
	return ""
}

func (t *Tray) nid() *winapi.NOTIFYICONDATAW {
	n := &winapi.NOTIFYICONDATAW{HWnd: t.hwnd, UID: iconID}
	return n
}

func (t *Tray) add() {
	n := t.nid()
	n.UFlags = winapi.NIF_MESSAGE | winapi.NIF_ICON | winapi.NIF_TIP
	n.UCallbackMessage = msgTray
	n.HIcon = t.icon
	winapi.CopyUTF16(n.SzTip[:], t.Tip)
	winapi.NotifyIcon(winapi.NIM_ADD, n)
}

// SetTip updates the hover text.
func (t *Tray) SetTip(s string) {
	t.Tip = s
	n := t.nid()
	n.UFlags = winapi.NIF_TIP
	winapi.CopyUTF16(n.SzTip[:], s)
	winapi.NotifyIcon(winapi.NIM_MODIFY, n)
}

// Notify shows a quiet balloon/toast (used once, on first run).
func (t *Tray) Notify(title, body string) {
	n := t.nid()
	n.UFlags = winapi.NIF_INFO
	n.DwInfoFlags = winapi.NIIF_NONE | winapi.NIIF_NOSOUND
	winapi.CopyUTF16(n.SzInfoTitle[:], title)
	winapi.CopyUTF16(n.SzInfo[:], body)
	winapi.NotifyIcon(winapi.NIM_MODIFY, n)
}

// Remove deletes the icon (on quit).
func (t *Tray) Remove() { winapi.NotifyIcon(winapi.NIM_DELETE, t.nid()) }

func wndProc(hwnd, msg, w, l uintptr) (ret uintptr) {
	// A panic while handling one message is reported and that message is
	// passed to Windows' default handler, so the window survives (class 7).
	defer func() {
		if r := recover(); r != nil {
			safe.Report("tray window message "+fmt.Sprint(msg), r)
			ret = winapi.DefWindowProc(hwnd, uint32(msg), w, l)
		}
	}()
	t := the
	if t != nil && hwnd == t.hwnd {
		switch {
		case uint32(msg) == msgTray:
			switch uint32(l & 0xFFFF) {
			case 0x0405: // NIN_BALLOONUSERCLICK
				if t.OnNotifyClick != nil {
					t.OnNotifyClick()
				}
			case winapi.WM_LBUTTONUP, winapi.WM_RBUTTONUP, winapi.WM_CONTEXTMENU:
				if t.Menu != nil {
					if id := winapi.PopupMenu(hwnd, t.Menu()); id != 0 && t.OnCmd != nil {
						t.OnCmd(id)
					}
				}
			}
			return 0
		case uint32(msg) == winapi.WM_HOTKEY:
			if t.OnHotkey != nil {
				t.OnHotkey()
			}
			return 0
		case t.QuitMsg != 0 && uint32(msg) == t.QuitMsg:
			winapi.PostQuitMessage(0)
			return 0
		case t.created != 0 && uint32(msg) == t.created:
			t.add()
			return 0
		}
	}
	return winapi.DefWindowProc(hwnd, uint32(msg), w, l)
}

// ShowSubmenu pops up one submenu of the tray menu (e.g. "Settings") at
// the cursor, for the overlay's settings button. UI thread only.
func (t *Tray) ShowSubmenu(name string) {
	if t.Menu == nil {
		return
	}
	for _, it := range t.Menu() {
		if it.Text == name && len(it.Sub) > 0 {
			if id := winapi.PopupMenu(t.hwnd, it.Sub); id != 0 && t.OnCmd != nil {
				t.OnCmd(id)
			}
			return
		}
	}
}
