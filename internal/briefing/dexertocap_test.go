package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.94.7-RC3: GTA VI lost its whole "While you were AFK". Dexerto's
// three places went to the cut-locations story's two copies (its game
// feed and its site feed) and a GTA 5 actor story the junk filter drops
// later. Three articles, copies once, junk headlines take no place.
func TestGeneralSiteCapCountsArticles(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 23, 0, 0, time.UTC)
	cut := "https://www.dexerto.com/gta/gta-6-players-uncover-more-cut-locations-that-were-removed-before-launch-3437682/"
	items := []sources.Item{
		{ID: "dexerto:a", Source: "Dexerto", Title: "GTA 5 Michael actor says GTA 6's story is \"much better\" than his game", URL: "https://www.dexerto.com/gta/a-3437948/", Published: now.Add(-40 * time.Minute)},
		{ID: "dexerto:b", Source: "Dexerto", Title: "GTA 6 players may have figured out who Vicki had a baby with", URL: "https://www.dexerto.com/gta/b-3437800/", Published: now.Add(-15 * time.Hour)},
		{ID: "dexerto-gta6:" + cut, Source: "Dexerto", Title: "GTA 6 players uncover more cut locations that were removed before launch", URL: cut, Published: now.Add(-23 * time.Hour)},
		{ID: "dexerto:" + cut, Source: "Dexerto", Title: "GTA 6 players uncover more cut locations that were removed before launch", URL: cut, Published: now.Add(-23 * time.Hour)},
		{ID: "dexerto:c", Source: "Dexerto", Title: "How to find every GTA 6 hidden package", URL: "https://www.dexerto.com/gta/c-3437000/", Published: now.Add(-30 * time.Hour)},
		{ID: "dexerto:d", Source: "Dexerto", Title: "GTA 6 best cars ranked", URL: "https://www.dexerto.com/gta/d-3436000/", Published: now.Add(-40 * time.Hour)},
	}
	out := capGeneralSites(items, now)
	has := map[string]bool{}
	for _, it := range out {
		has[it.ID] = true
	}
	if !has["dexerto-gta6:"+cut] || !has["dexerto:"+cut] || !has["dexerto:b"] || !has["dexerto:c"] {
		t.Fatalf("want the cut-locations copies, Vicki and the hidden-package guide; got %v", has)
	}
	if has["dexerto:d"] {
		t.Error("a fourth article got through the cap")
	}
}
