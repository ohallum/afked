package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// Founder via QA, 2026-12-18: official dev posts leave after 14 days, but
// when that would leave the page with no official update, the most recent
// one stays, dated, until a newer official post replaces it.
func TestLatestOfficialWordStays(t *testing.T) {
	now := time.Date(2026, 12, 19, 13, 0, 0, 0, time.UTC)
	blog := sources.Item{ID: "dev", Title: "Dev Blog: Ranked Solo/Duo and Ranked Flex", Summary: "Ranked is splitting into Solo/Duo and Flex queues next season.", Category: sources.CatNews, Official: true, Source: "Ubisoft (Rainbow Six Siege)", Published: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC), URL: "https://x/dev"}
	press := sources.Item{ID: "p", Title: "Rainbow Six Siege operator tier list for Y11S4", Summary: "Every operator ranked for ranked play.", Category: sources.CatNews, Source: "Dexerto", Kind: "press", Published: now.Add(-6 * time.Hour), URL: "https://x/p"}
	// A full page: eight current press stories, so nothing is backfilled.
	var pressAll []sources.Item
	ops := []string{"Ash", "Thermite", "Jager", "Bandit", "Mira", "Sledge", "Doc", "Rook"}
	for i, op := range ops {
		p := press
		p.ID, p.URL = "p"+op, "https://x/"+op
		p.Title = []string{"Ash elite skin unlock guide", "Thermite loadout guide for ranked", "Best Oregon callouts guide", "Jager ADS placement guide for Clubhouse", "Mira window setups guide for Bank", "Sledge loadout guide after the buff", "Doc revive timing tips for anchors", "Rook armor refill exploit found by players"}[i] + " (Rainbow Six Siege)"
		p.Source = []string{"Dexerto", "IGN", "GameRant", "PCGamesN", "TheGamer", "GamesRadar+", "Polygon", "Kotaku"}[i]
		p.Published = now.Add(-time.Duration(2+i) * time.Hour)
		pressAll = append(pressAll, p)
	}
	build := func(items ...sources.Item) Briefing {
		return Build(Input{GameKey: "steam-359550", GameName: "Tom Clancy's Rainbow Six Siege", Items: append(items, pressAll...), Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	}
	b := build(blog)
	if len(b.Stories) < 8 {
		var ts []string
		for _, s := range b.Stories {
			ts = append(ts, s.Title)
		}
		t.Fatalf("setup: %d stories, want a full page: %q %v %v", len(b.Stories), ts, b.Dropped, b.Examples)
	}
	found := false
	for _, s := range b.Stories {
		if s.ID == "dev" {
			found = true
			if !s.Earlier && !s.Older {
				t.Error("the kept dev blog is presented as new")
			}
		}
	}
	if !found {
		var ts []string
		for _, s := range b.Stories {
			ts = append(ts, s.Title)
		}
		t.Fatalf("no official update left and the dev blog is gone: %v", ts)
	}
	// A newer official post replaces it: the 14-day drop stands.
	newer := sources.Item{ID: "patch", Title: "Y11S4.1 Patch Notes", Summary: "Fixed an issue where operators could clip through walls.", Category: sources.CatPatch, Official: true, Source: "Ubisoft (Rainbow Six Siege)", Published: now.AddDate(0, 0, -4), URL: "https://x/patch"}
	b = build(blog, newer)
	for _, s := range b.Stories {
		if s.ID == "dev" {
			t.Errorf("kept the dev blog although a newer official post is on the page: %s", strings.TrimSpace(s.Title))
		}
	}
}
