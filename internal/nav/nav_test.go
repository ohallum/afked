package nav

import (
	"strings"
	"testing"
)

// TestAcceptanceMenus (founder QA, 2026-12-15, ADAPTIVE_MENUS_HANDOFF §11).
func TestAcceptanceMenus(t *testing.T) {
	has := func(key, label string) bool {
		g, ok := For(key)
		if !ok {
			t.Fatalf("%s has no menu", key)
		}
		for _, d := range g.Dests {
			if d.Label == label {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		key, label string
		want       bool
	}{
		{"mojang-minecraft", "Mods", true}, {"mojang-minecraft", "Farms & Redstone", true}, {"mojang-minecraft", "Meta", false},
		{"steam-1938090", "Meta & Loadouts", true}, {"steam-1938090", "Patch Notes", true},
		{"bnet-wow", "Builds & Talents", true}, {"bnet-wow", "Raids & Mythic+", true},
		{"steam-271590", "Weekly Bonuses", true}, {"steam-271590", "Meta", false},
		{"bnet-hearthstone", "Meta Decks", true}, {"bnet-hearthstone", "Meta", false},
		{"roblox", "Meta", false},
	} {
		if got := has(c.key, c.label); got != c.want {
			t.Errorf("%s %q: got %v, want %v", c.key, c.label, got, c.want)
		}
	}
	if g, _ := For("steam-271590"); g.Dests[0].Label != "Weekly Bonuses" {
		t.Error("GTA must lead with Weekly Bonuses")
	}
	// Editions keep their own menus (no Forever menu on retail).
	f, _ := For("bnet-wow@forever")
	r, _ := For("bnet-wow")
	if f.Profile == r.Profile {
		t.Error("WoW Forever and retail share a menu")
	}
	for _, k := range Keys() {
		g, _ := For(k)
		if n := len(g.Dests); n < 2 || n > 7 { // the spec gives a few small games 2
			t.Errorf("%s: %d destinations (spec: 4–7)", k, n)
		}
	}
}

// TestForeverHasNoMythicPlus (founder, 2026-12-15: "I hope raids and
// mythic+ wont be on wow forever"): Forever and Classic get Raids &
// Dungeons; Raids & Mythic+ is retail's.
func TestForeverHasNoMythicPlus(t *testing.T) {
	for _, k := range []string{"bnet-wow@forever", "bnet-wowclassic", "bnet-wow@classic"} {
		g, _ := For(k)
		for _, d := range g.Dests {
			for _, s := range append([]string{d.Label}, d.Subs...) {
				if strings.Contains(strings.ToLower(s), "mythic") {
					t.Errorf("%s: %q", k, s)
				}
			}
		}
	}
}
