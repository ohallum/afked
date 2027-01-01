package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC5: Fortnite's Latest update kept Destructoid's Dec 26 Lord of
// the Rings article while Destructoid's Dec 31 Winterfest article sat below
// it. The newest article about the running season or event wins; guides,
// sales figures and tournaments never do.
func TestPressUpdateIsTheNewestAboutTheLiveEvent(t *testing.T) {
	now := time.Date(2027, 1, 1, 13, 50, 0, 0, time.UTC)
	a := func(id, title, src string, cat sources.Category, days int) sources.Item {
		return sources.Item{ID: id, Title: title, Source: src, Kind: "press", Role: "press", Category: cat, URL: "https://example.com/" + id, Published: now.AddDate(0, 0, -days)}
	}
	in := Input{Now: now, Items: []sources.Item{
		a("lotr", "Fortnite gathers Lord of the Rings' Fellowship to fight Sauron as the final boss of 2026", "Destructoid", sources.CatNews, 6),
		a("wf", "Fortnite Winterfest Infinite Hours (Jan. 2) timings and perks", "Destructoid", sources.CatNews, 1),
		a("guide", "Eye of Sauron and The One Ring location in Fortnite Infinite Season 1", "Polygon", sources.CatGuide, 1),
		a("howto", "How to get The One Ring in Fortnite", "Destructoid", sources.CatGuide, 1),
	}}
	if p := pressPatch(in); p == nil || p.ID != "wf" {
		t.Fatalf("Fortnite: got %+v, want the Dec 31 Winterfest article", p)
	}
	// GTA 6 (sweep of QA's cache): a sales article is not the update.
	in = Input{Now: now, Items: []sources.Item{
		a("patch", "GTA 6's third big patch brings more autosave updates and fixes", "IGN", sources.CatNews, 24),
		a("sales", "GTA 6 US Sales Performance Revealed, PS5 and Xbox Series X and S Boost Confirmed", "IGN", sources.CatNews, 15),
		a("esports", "Apex Legends Global Series Championship schedule", "Dexerto", sources.CatNews, 1),
	}}
	if p := pressPatch(in); p == nil || p.ID != "patch" {
		t.Fatalf("GTA 6: got %+v, want the patch article", p)
	}
}
