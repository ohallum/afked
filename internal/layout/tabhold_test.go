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

// QA v0.94.6-RC2: Valve's "FURIA, Champions of Singapore" said "Season
// Five of Premier ends on January 11th…", yet Counter-Strike 2 had no
// Premier tab (its one Premier video had been retitled). A developer's own
// post with a line led by the tab's name fills the tab, and the page shows
// that line, attributed. A press story, patch notes, a post older than 30
// days and a passing mention don't.
func TestDeveloperLinesFillTheirTab(t *testing.T) {
	now := catchNow
	build := func(its ...sources.Item) briefing.Briefing {
		// A story on another topic, so the briefing is a finished check
		// (before one, every tab shows).
		its = append(its, sources.Item{ID: "n0", Title: "Counter-Strike 2 Update", Category: sources.CatPatch, Official: true, Kind: "official",
			Source: "Steam News", Publisher: "Valve", URL: "https://store.steampowered.com/news/app/730/view/4999999", Published: now.Add(-30 * time.Hour), Highlights: []string{"Fixed a bug with smokes"}})
		return briefing.Build(briefing.Input{GameKey: "steam-730", GameName: "Counter-Strike 2", Now: now, CachedAt: now, Items: its,
			Intel: catalog.ProfileFor("steam-730"), Settings: store.Settings{FirstRunLookbackD: 60}})
	}
	post := func(id, title string, official bool, cat sources.Category, age time.Duration, hl ...string) sources.Item {
		return sources.Item{ID: id, Title: title, Official: official, Kind: map[bool]string{true: "official", false: "press"}[official], Category: cat,
			Source: "Valve on Steam", Publisher: "Valve", URL: "https://store.steampowered.com/news/app/730/view/" + id, Published: now.Add(-age), Highlights: hl}
	}
	has := func(b briefing.Briefing) bool {
		for _, td := range gameTabs(b) {
			if td.label == "Premier" {
				return true
			}
		}
		return false
	}
	furia := post("5000001", "FURIA, Champions of Singapore", true, sources.CatNews, 23*time.Hour,
		"Season Five of Premier ends on January 11th, which means you still have time rack up those Premier wins", "FURIA lifted the trophy in Singapore")
	b := build(furia)
	if !has(b) {
		t.Fatal("Valve's Premier line doesn't fill the Premier tab")
	}
	g, _ := navFor("steam-730")
	for _, d := range g.Dests {
		if d.Label == "Premier" {
			ops, _, _ := topicPage(b, d, UIState{}, ApproxMeasurer{}, 600, now)
			if tx := texts(Layout{Content: ops}); !strings.Contains(tx, "Season Five of Premier ends") || !strings.Contains(tx, "FURIA, Champions of Singapore") {
				t.Errorf("Premier page lacks the line or its source:\n%s", tx)
			}
		}
	}
	for name, it := range map[string]sources.Item{
		"press":      post("5000002", "FURIA win Singapore", false, sources.CatNews, 23*time.Hour, "Season Five of Premier ends on January 11th"),
		"patch":      post("5000003", "Counter-Strike 2 Update", true, sources.CatPatch, 23*time.Hour, "Premier: fixed a bug with the leaderboard"),
		"old":        post("5000004", "Major recap", true, sources.CatNews, 40*24*time.Hour, "Season Four of Premier ends on October 1st"),
		"in passing": post("5000005", "Holiday sale", true, sources.CatNews, 23*time.Hour, "The holiday sale has everything from stickers to cases, including a Premier sticker"),
	} {
		if has(build(it)) {
			t.Errorf("%s: filled the Premier tab", name)
		}
	}
}
