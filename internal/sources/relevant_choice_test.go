package sources

import (
	"testing"

	"afked/internal/catalog"
)

// TestTitleChoiceFiltersNewsOnly (founder 2026-12-16, QA v0.93.9 B122):
// with Call of Duty set to "Black Ops 7" only, Modern Warfare 4's patch
// notes and loadout articles stay; its news and videos go.
func TestTitleChoiceFiltersNewsOnly(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	items := []Item{
		{ID: "p", Title: "Call of Duty: Modern Warfare 4 Season 1 Reloaded Patch Notes", Source: "Steam News", Official: true},
		{ID: "m", Title: "This is the NEW META in Warzone Season 1 Reloaded.", Source: "Dexerto"},
		{ID: "n", Title: "Modern Warfare 4 sales top the charts", Source: "Dexerto"},
		{ID: "v", Title: "Modern Warfare 4 Best Loadout", Source: "JoeWo", Kind: "video"},
	}
	got := map[string]bool{}
	for _, it := range Relevant(cat, "steam-1938090", "", []string{"Black Ops 7"}, items) {
		got[it.ID] = true
	}
	if !got["p"] || !got["m"] {
		t.Errorf("patch notes and meta must stay: %v", got)
	}
	if got["n"] || got["v"] {
		t.Errorf("other titles' news and videos must go: %v", got)
	}
}

// TestNoDeveloperPosts (QA v0.94.0 B127): Roblox's DevForum posts are for
// creators; no briefing shows them.
func TestNoDeveloperPosts(t *testing.T) {
	cat, _ := catalog.Load()
	items := []Item{
		{ID: "d", Title: "[Early Access] Improved Navigation", Source: "Roblox (DevForum announcements)", Official: true},
		{ID: "g", Title: "Roblox Giftsplosion starts December 17", Source: "Roblox", Official: true},
	}
	out := Relevant(cat, "roblox", "", nil, items)
	if len(out) != 1 || out[0].ID != "g" {
		t.Errorf("got %+v", out)
	}
}
