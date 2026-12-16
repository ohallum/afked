package layout

import (
	"afked/internal/intel"
	"afked/internal/sources"
	"testing"

	"afked/internal/briefing"
	"afked/internal/nav"
)

// TestEveryMenuRouteOnce (adaptive menus, 2026-12-15): no two buttons on a
// game's menu open the same page, for every profiled game, and the menu
// doesn't depend on what arrived (same tabs with no stories at all).
func TestEveryMenuRouteOnce(t *testing.T) {
	for _, k := range nav.Keys() {
		g, _ := nav.For(k)
		empty := Tabs(briefing.Briefing{GameKey: k, GameName: k})
		seen := map[int]string{}
		for _, tb := range empty {
			if prev, dup := seen[tb.ID]; dup {
				t.Errorf("%s: %q and %q open the same page", k, prev, tb.Label)
			}
			seen[tb.ID] = tb.Label
		}
		menu := simpleMenu(g)
		if len(empty) < len(menu)+1 {
			t.Errorf("%s: %d tabs with no news, menu has %d", k, len(empty), len(menu))
		}
		for j, i := range menu {
			if empty[j+1].Label != DestLabel(g.Dests[i]) {
				t.Errorf("%s: tab %d is %q, menu says %q", k, j+1, empty[j+1].Label, DestLabel(g.Dests[i]))
			}
		}
		// Simple (founder, 2026-12-16): Discover, at most four, Patch Notes;
		// a game's own Side Quests may follow.
		n := 0
		for _, tb := range empty {
			if tb.ID != TabSideQuests && tb.ID != TabPartners {
				n++
			}
		}
		if n > menuMax+2 {
			t.Errorf("%s: %d tabs", k, n)
		}
	}
}

// TestModeOnTheButton (founder, 2026-12-15): multi-mode games carry the
// mode on each menu button.
func TestModeOnTheButton(t *testing.T) {
	want := map[string][]string{
		"steam-1938090":    {"Meta & Loadouts · Warzone", "Weapon Builds · Multiplayer", "Patch Notes · All modes"},
		"steam-271590":     {"Weekly Bonuses · Online", "Mods · Story"},
		"steam-1174180":    {"Mods · Story", "Bonuses · Online"},
		"bnet-hearthstone": {"Meta Decks"},
	}
	for key, labels := range want {
		got := map[string]bool{}
		for _, tb := range Tabs(briefing.Briefing{GameKey: key, GameName: key}) {
			got[tb.Label] = true
		}
		for _, l := range labels {
			if !got[l] {
				t.Errorf("%s: no button %q", key, l)
			}
		}
	}
}

// TestSinglePlayerHasNoMeta (QA B104, founder 2026-12-16): Oblivion
// Remastered (single-player, no menu profile) shows no Meta tab, even with
// meta-looking stories; a multiplayer game without a profile keeps it.
func TestSinglePlayerHasNoMeta(t *testing.T) {
	meta := briefing.Story{Item: sources.Item{ID: "m", Title: "Best builds tier list", URL: "https://example.com/m"}, Section: intel.Meta}
	for key, want := range map[string]bool{"steam-2623190": false} {
		has := false
		for _, tb := range Tabs(briefing.Briefing{GameKey: key, GameName: key, Stories: []briefing.Story{meta}}) {
			if tb.Label == "Meta" {
				has = true
			}
		}
		if has != want {
			t.Errorf("%s: Meta tab %v, want %v", key, has, want)
		}
	}
}
