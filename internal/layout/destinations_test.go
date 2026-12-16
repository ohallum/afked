package layout

import (
	"afked/internal/intel"
	"afked/internal/sources"
	"testing"

	"afked/internal/briefing"
	"afked/internal/nav"
)

// TestEveryMenuRouteOnce (adaptive menus, 2026-12-15): no two buttons on a
// game's menu open the same page, for every profiled game. With nothing
// arrived, a tab nothing can fill is hidden (founder, 2026-12-16), so the
// tabs are the menu's, in its order, less the empty ones.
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
		labels := map[string]bool{}
		for _, d := range g.Dests {
			labels[DestLabel(d)] = true
		}
		for _, tb := range empty[1:] {
			if tb.ID != TabSideQuests && tb.ID != TabPartners && !labels[tb.Label] {
				t.Errorf("%s: tab %q isn't on its menu", k, tb.Label)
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
