package layout

import (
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
		if len(empty) < len(g.Dests)+1 {
			t.Errorf("%s: %d tabs with no news, menu has %d destinations", k, len(empty), len(g.Dests))
		}
		for i, d := range g.Dests {
			if empty[i+1].Label != d.Label {
				t.Errorf("%s: tab %d is %q, profile says %q", k, i+1, empty[i+1].Label, d.Label)
			}
		}
	}
}
