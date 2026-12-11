package hotkey

import (
	"strings"
	"testing"
)

// TestCustomHotkey: a recorded combination saves, reads back and labels
// the same; unusable and reserved combinations are refused.
func TestCustomHotkey(t *testing.T) {
	for _, c := range []struct {
		mods, vk  uint32
		id, label string
	}{
		{Ctrl | Alt, 0x78, "ctrl+alt+f9", "Ctrl+Alt+F9"},
		{Ctrl | Shift, 'Q', "ctrl+shift+q", "Ctrl+Shift+Q"},
		{0, 0x7A, "f11", "F11"},
		{Win | Shift, '7', "win+shift+7", "Win+Shift+7"},
	} {
		if err := Valid(c.mods, c.vk); err != nil {
			t.Fatalf("%s should be allowed: %v", c.id, err)
		}
		if got := Format(c.mods, c.vk); got != c.id {
			t.Fatalf("Format = %q, want %q", got, c.id)
		}
		m, v, ok := Parse(c.id)
		if !ok || m != c.mods || v != c.vk || Label(c.id) != c.label {
			t.Fatalf("%s did not round-trip (%v %x %x %q)", c.id, ok, m, v, Label(c.id))
		}
	}
	for _, c := range []struct{ mods, vk uint32 }{
		{0, 'A'}, {Shift, 'A'}, {Alt, 0x73}, {Ctrl, 'C'}, {Win, 'L'}, {Ctrl, 0x20},
	} {
		if Valid(c.mods, c.vk) == nil {
			t.Fatalf("%x+%x should be refused", c.mods, c.vk)
		}
	}
	for _, bad := range []string{"", "ctrl+", "ctrl+ctrl+a", "hyper+a", "a", "alt+f4", "ctrl+f13", "ctrl+alt+f01"} {
		if _, _, ok := Parse(bad); ok {
			t.Fatalf("Parse(%q) should fail", bad)
		}
	}
}

// Founder (2026-12-11): "in settings, don't give an option for off on
// overlay shortcut"; an earlier "off" goes back to the default.
func TestNoOffShortcut(t *testing.T) {
	for _, p := range Presets {
		if strings.EqualFold(p.Label, "off") || p.ID == "off" {
			t.Fatal("Settings must not offer Off")
		}
	}
	if Normalize("off") != "" || Normalize("ctrl+alt+a") != "ctrl+alt+a" {
		t.Fatal("normalize")
	}
}
