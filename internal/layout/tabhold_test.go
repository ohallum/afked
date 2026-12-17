package layout

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.6-RC: Counter-Strike 2's Premier tab and Battlefield 6's
// Optimize were each filled by one video; when the video list changed
// between two passes, the tabs vanished. Founder, 2026-12-17 (option c):
// tabs fill from 30 days of videos, and a tab that had something stays 7
// days after its content goes, saying so.
func TestTabsHoldForSevenDaysAndFillFromThirtyDaysOfVideos(t *testing.T) {
	now := catchNow
	build := func(videoAge time.Duration, seen map[string]time.Time) briefing.Briefing {
		var items []sources.Item
		if videoAge > 0 {
			file := []byte(fmt.Sprintf(`{"steam-730":{"updated":"%s","videos":[{"id":"p1","title":"CS2 Premier Season 5 ranked games are wild","channel":"Anomaly","views":30000,"via":"search","published":"%s","thumb":"https://i.ytimg.com/vi/p1/hq.jpg"}]}}`,
				now.Add(-time.Hour).Format(time.RFC3339), now.Add(-videoAge).Format(time.RFC3339)))
			items = sources.TopVideoItems(file, "steam-730", now)
		}
		items = append(items, sources.Item{ID: "n1", Title: "Counter-Strike 2 Update", Category: sources.CatPatch, Official: true, Kind: "official",
			Source: "Steam News", Publisher: "Valve", URL: "https://store.steampowered.com/news/1", Published: now.Add(-30 * time.Hour), Highlights: []string{"Fixed a bug with smokes"}})
		return briefing.Build(briefing.Input{GameKey: "steam-730", GameName: "Counter-Strike 2", Now: now, CachedAt: now, Items: items,
			Intel: catalog.ProfileFor("steam-730"), Settings: store.Settings{FirstRunLookbackD: 30}, TabsSeen: seen})
	}
	has := func(b briefing.Briefing) bool {
		for _, td := range gameTabs(b) {
			if td.label == "Premier" {
				return true
			}
		}
		return false
	}
	g, _ := navFor("steam-730")
	var premier string
	for _, d := range g.Dests {
		if d.Label == "Premier" {
			premier = DestID(d)
		}
	}
	if premier == "" {
		t.Fatal("setup: Counter-Strike 2 has no Premier destination")
	}
	if !has(build(20*24*time.Hour, nil)) {
		t.Error("a 20-day-old Premier video fills the tab")
	}
	b := build(20*24*time.Hour, nil)
	if filled, _ := FilledDests(b); !strings.Contains(strings.Join(filled, "|"), premier) {
		t.Errorf("FilledDests %v lacks %s", filled, premier)
	}
	if has(build(0, nil)) {
		t.Error("nothing about Premier and never seen: the tab stays hidden")
	}
	if !has(build(0, map[string]time.Time{premier: now.Add(-3 * 24 * time.Hour)})) {
		t.Error("Premier had something 3 days ago: the tab stays")
	}
	if has(build(0, map[string]time.Time{premier: now.Add(-8 * 24 * time.Hour)})) {
		t.Error("Premier last had something 8 days ago: the tab goes")
	}
}
