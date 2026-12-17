package briefing_test

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/validate"
)

// QA v0.94.3 (2 builds): PC Gamer's "They spent about 92 hours grinding
// XP…" sat inside Path of Exile 2's 1.0 card. The two stories cluster;
// the card's TL;DR read every member's facts. A patch card's lines come
// from the patch post only (INTEL-RULES).
func TestPatchCardLinesComeFromThePatchPost(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 17, 2, 0, 0, 0, time.UTC)
	items := []sources.Item{
		{ID: "steam:1", GameKey: "ggg-poe2", Title: "Path of Exile 2 1.0 Full Release is Here!", URL: "https://store.steampowered.com/news/1",
			Source: "Steam News", Category: "update", Official: true, Kind: "official", Published: now.Add(-100 * time.Hour),
			Summary:    "Path of Exile 2 is now fully released! With the epic conclusion to the campaign, two new playable classes and a new league.",
			Highlights: []string{"Path of Exile 2 is now fully released!"}},
		{ID: "pcgamer:2", GameKey: "ggg-poe2", Title: "After 92 hours of grinding, Path of Exile 2 player sacrifices level 100 character to become the first martyr of its 1.0 release",
			URL: "https://www.pcgamer.com/x", Source: "PC Gamer", Category: "update", Kind: "press", Published: now.Add(-5 * time.Hour),
			Highlights: []string{"They spent about 92 hours grinding XP, only just barely beating the second highest level player",
				"In June, developer Grinding Gear Games released a major update that added a bunch of secrets"}},
	}
	b := validate.BuildForState(cat, cat.LookupKey("ggg-poe2"), "ggg-poe2", "Path of Exile 2", items, now, nil)
	p := b.TopPatch()
	if p == nil || !strings.Contains(p.Title, "1.0 Full Release") {
		t.Fatalf("top patch = %+v", p)
	}
	for _, l := range briefing.PatchFirstLines(p, 5) {
		if strings.Contains(l, "92 hours") || strings.Contains(l, "In June") {
			t.Errorf("press line on the patch card: %q", l)
		}
	}
}
