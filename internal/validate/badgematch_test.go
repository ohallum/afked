package validate

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.95.0-RC1: Fortnite's Patch Notes tab said "9+" over "Nothing here
// in the last 30 days": the badge counted the developer's channel videos
// and store news the page leaves out. A tab's count badge is the number
// of unread items its page lists, on every game.
func TestTabBadgeMatchesItsPage(t *testing.T) {
	now := time.Date(2026, 12, 29, 7, 30, 0, 0, time.UTC)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"epic-fortnite", "steam-1938090", "steam-2767030"} {
		g := cat.LookupKey(key)
		name := cat.NameFor(key)
		var items []sources.Item
		for i := 0; i < 6; i++ {
			items = append(items,
				sources.Item{ID: fmt.Sprintf("yt:v%d", i), GameKey: key, Title: fmt.Sprintf("New collab %d is dropping into %s!", i, name), URL: fmt.Sprintf("https://www.youtube.com/watch?v=x%d%s", i, key),
					Source: "YouTube · " + name, Channel: name, Kind: "video", Role: "official", Official: true, Category: sources.CatVideo, Published: now.Add(-time.Duration(i+1) * time.Hour)},
				sources.Item{ID: fmt.Sprintf("n%d", i), GameKey: key, Title: fmt.Sprintf("Studio game %d has been indefinitely removed from the Epic Games Store ahead of %s collab", i, name), URL: fmt.Sprintf("https://www.pcgamer.com/%d-%s", i, key),
					Source: "PC Gamer", Kind: "press", Role: "press", Category: sources.CatNews, Published: now.Add(-time.Duration(i+2) * time.Hour)})
		}
		// A returning player: every tab had something this week (TabHold).
		b0 := BuildForState(cat, g, key, name, items, now, nil)
		filled, empty := layout.FilledDests(b0)
		gs := &store.GameState{Name: name, LastStart: now.Add(-72 * time.Hour), LastEnd: now.Add(-70 * time.Hour), Shown: map[string]int64{}, TabsSeen: map[string]time.Time{}}
		for _, d := range append(filled, empty...) {
			gs.TabsSeen[d] = now.Add(-24 * time.Hour)
		}
		b := BuildForState(cat, g, key, name, items, now, gs)
		b.TabsSeen = gs.TabsSeen
		for _, tb := range layout.Tabs(b) {
			sig := layout.TabSignals(b, now)[tb.ID]
			if sig.Kind != layout.SigCount {
				continue
			}
			var tx strings.Builder
			for _, op := range layout.Build(b, layout.UIState{Tab: tb.ID}, layout.ApproxMeasurer{}, 627, 3000, now).Content {
				tx.WriteString(op.Text + "\n")
			}
			if strings.Contains(tx.String(), "Nothing here in the last 30 days") {
				t.Errorf("%s: %q shows a %d badge over an empty page", name, tb.Label, sig.Count)
			}
		}
	}
}
