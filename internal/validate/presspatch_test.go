package validate

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
)

// QA v0.95.0-RC1 to v0.95.1-RC3 (4+ builds): Fortnite said "No Fortnite
// patch notes in AFKed's sources yet" because Epic's patch notes can't be
// read. Founder, 2026-12-29: use credited reputable press (PC Gamer, IGN,
// Eurogamer, GamesRadar+, Dot Esports) for any live-service game whose
// official feed is blocked; attribute and link; never fabricate numbers.
func TestPressPatchFallback(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)
	for _, key := range []string{"epic-fortnite", "steam-252490", "steam-2507950"} {
		g := cat.LookupKey(key)
		if g == nil {
			continue
		}
		name := cat.NameFor(key)
		items := []sources.Item{
			{ID: "pcg1", GameKey: key, Title: name + "'s first balance patch nerfs the Crown Holder AR", URL: "https://www.pcgamer.com/games/x/", Source: "PC Gamer", Role: "press", Kind: "press", Category: sources.CatNews, Published: now.Add(-48 * time.Hour),
				Highlights: []string{"Crown Holder AR: damage 34 → 31"}},
			{ID: "dx1", GameKey: key, Title: name + " update leaks the next season", URL: "https://www.dexerto.com/x/", Source: "Dexerto", Role: "site", Kind: "press", Category: sources.CatNews, Published: now.Add(-2 * time.Hour)},
		}
		b := BuildForState(cat, g, key, name, items, now, nil)
		if b.LatestPatch == nil {
			t.Errorf("%s: no latest patch from the credited press article", name)
			continue
		}
		if b.LatestPatch.Source != "PC Gamer" || b.LatestPatch.URL != "https://www.pcgamer.com/games/x/" {
			t.Errorf("%s: latest patch is %q from %s, want PC Gamer's", name, b.LatestPatch.Title, b.LatestPatch.Source)
		}
		var tx strings.Builder
		for _, op := range layout.Build(b, layout.UIState{}, layout.ApproxMeasurer{}, 560, 3000, now).Content {
			tx.WriteString(op.Text + "\n")
		}
		s := tx.String()
		if strings.Contains(s, "patch notes in AFKed's sources yet") || !strings.Contains(s, "PC Gamer") || !strings.Contains(s, "34 → 31") {
			t.Errorf("%s: Discover doesn't credit PC Gamer's patch summary:\n%s", name, s[:min(len(s), 900)])
		}
	}
	// Never an unapproved outlet, a future patch or a stale article.
	g := cat.LookupKey("epic-fortnite")
	for _, it := range []sources.Item{
		{ID: "a", GameKey: "epic-fortnite", Title: "Fortnite update today adds Post Malone", Source: "Dexerto", Role: "site", Category: sources.CatNews, Published: now.Add(-time.Hour)},
		{ID: "b", GameKey: "epic-fortnite", Title: "Fortnite's next update will add a new map", Source: "IGN", Role: "press", Category: sources.CatNews, Published: now.Add(-time.Hour)},
		{ID: "c", GameKey: "epic-fortnite", Title: "Fortnite patch nerfs shotguns", Source: "IGN", Role: "press", Category: sources.CatNews, Published: now.AddDate(0, 0, -45)},
	} {
		if b := BuildForState(cat, g, "epic-fortnite", "Fortnite", []sources.Item{it}, now, nil); b.LatestPatch != nil {
			t.Errorf("%q from %s became the latest patch", it.Title, it.Source)
		}
	}
}
