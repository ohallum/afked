package validate

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.3: with "Black Ops 7" chosen, Call of Duty's "For Call of Duty"
// card showed a Modern Warfare 4 loadout article, and the title buttons
// lived only on that card (none on the Watch page). Other titles' posts
// stay for Patch Notes and the menu (D27) but never on the briefing; the
// title buttons sit under the page heading of Discover and Watch.
func TestChosenTitleHidesOtherTitlesOnTheBriefing(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	key := "steam-1938090"
	g := cat.LookupKey(key)
	now := time.Date(2026, 12, 17, 1, 40, 0, 0, time.UTC)
	items := []sources.Item{
		{ID: "steam:1", GameKey: key, Title: "Modern Warfare 4 Operators, Weapons, Equipment, and Multiplayer Loadout Intel", Source: "Steam News",
			Category: "meta", Official: true, Kind: "official", Published: now.AddDate(0, -2, 0), URL: "https://x/mw4",
			Highlights: []string{"Levels: The number of weapon levels it takes to reach maximum level, unlocking its Apex Attachment"}},
		{ID: "steam:2", GameKey: key, Title: "Call of Duty: Warzone Season 1 Reloaded Patch Notes", Source: "Steam News",
			Category: "patch", Official: true, Kind: "official", Published: now.Add(-14 * 24 * time.Hour), URL: "https://x/wz",
			Highlights: []string{"Hunter: Enemy detection radius 30 → 22"}},
	}
	gs := &store.GameState{Name: "Call of Duty", Launches: 5, LastEnd: now.AddDate(0, 0, -5), Shown: map[string]int64{},
		Intel: store.IntelPrefs{Pins: []string{"Black Ops 7"}}}
	b := BuildForState(cat, g, key, "Call of Duty", items, now, gs)
	disc := layout.Build(b, layout.UIState{Tab: 0}, layout.ApproxMeasurer{}, 560, 6000, now)
	watch := layout.Build(b, layout.UIState{Tab: layout.TabWatch}, layout.ApproxMeasurer{}, 560, 6000, now)
	text := func(L layout.Layout) string {
		var out []string
		for _, o := range L.Content {
			if o.Kind == layout.OpText {
				out = append(out, o.Text)
			}
		}
		return strings.Join(out, "\n")
	}
	if d := text(disc); strings.Contains(d, "Modern Warfare 4 Operators") {
		t.Errorf("MW4 article on the BO7 briefing:\n%s", d)
	}
	// QA v0.94.4: the Latest patch card under "Showing Black Ops 7" was
	// Warzone's. BO7's own patch, or a plain "no BO7 patch".
	if d := text(disc); strings.Contains(d, "Warzone Season 1 Reloaded") || !strings.Contains(d, "No Black Ops 7 patch notes") {
		t.Errorf("BO7 briefing's patch card:\n%s", d)
	}
	// QA v0.94.5: the fix above also hid the Patch Notes tab. The tab
	// keeps every title's notes ("Patch Notes · All modes", D27).
	hdr := func(L layout.Layout) string {
		var out []string
		for _, o := range L.Header {
			if o.Kind == layout.OpText {
				out = append(out, o.Text)
			}
		}
		return strings.Join(out, "\n")
	}
	if b.LatestPatch == nil || !strings.Contains(b.LatestPatch.Title, "Warzone") {
		t.Errorf("BO7 chosen: Patch Notes lost the newest notes of all modes: %+v", b.LatestPatch)
	}
	if h := hdr(layout.Build(b, layout.UIState{Tab: 0}, layout.ApproxMeasurer{}, 700, 6000, now)); !strings.Contains(h, "Patch Notes") {
		t.Errorf("BO7 chosen: the Patch Notes tab is gone:\n%s", h)
	}
	withBO7 := append(append([]sources.Item{}, items...), sources.Item{ID: "steam:3", GameKey: key, Title: "Call of Duty: Black Ops 7 Season 06 Patch Notes",
		Source: "Steam News", Category: "patch", Official: true, Kind: "official", Published: now.AddDate(0, -2, 0), URL: "https://x/bo7",
		Highlights: []string{"SMG damage 30 → 27"}})
	b7 := BuildForState(cat, g, key, "Call of Duty", withBO7, now, gs)
	if d := text(layout.Build(b7, layout.UIState{Tab: 0}, layout.ApproxMeasurer{}, 560, 6000, now)); !strings.Contains(d, "Black Ops 7 Season 06 Patch Notes") || strings.Contains(d, "Warzone Season 1 Reloaded") {
		t.Errorf("BO7's own patch should lead:\n%s", d)
	}
	for name, L := range map[string]layout.Layout{"Discover": disc, "Watch": watch} {
		tx := text(L)
		if !strings.Contains(tx, "\nBO7\n") || !strings.Contains(tx, "Showing Black Ops 7") {
			t.Errorf("%s: no title buttons:\n%s", name, tx)
		}
	}
}
