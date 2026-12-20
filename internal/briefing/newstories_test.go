package briefing

import (
	"fmt"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.8-RC2: Dark Souls Remastered's "last patch post, from Nov 9,
// 2022" and its Patches & developer news turned into "No patch feed" once
// three new Dark Souls videos arrived. The same held for The Last of Us
// Part I's latest patch card and Frostpunk 2's Coming up row. Whatever new
// stories arrive, the game's newest patch post and its started or coming
// developer event stay.
func TestNewStoriesDoNotPushTheDevelopersWordOff(t *testing.T) {
	now := time.Date(2026, 12, 19, 5, 30, 0, 0, time.FixedZone("CT", -6*3600))
	vids := func(n int, name string) []sources.Item {
		var out []sources.Item
		for i := 0; i < n; i++ {
			out = append(out, sources.Item{ID: fmt.Sprintf("yts:v%d", i), Title: []string{name + " beginner guide: best build and tips explained", name + " boss guide: how to beat every boss", name + " tier list explained"}[i%3],
				URL: fmt.Sprintf("https://www.youtube.com/watch?v=v%d", i), Source: fmt.Sprintf("Creator%d", i), Publisher: "YouTube", Category: "video", Kind: "video", Role: "creator",
				Published: now.Add(-time.Duration(2+i) * time.Hour), Views: 50000})
		}
		return out
	}
	steam := func(id, title string, cat sources.Category, at time.Time, summary string) sources.Item {
		return sources.Item{ID: "steam:" + id, Title: title, Summary: summary, URL: "https://store.steampowered.com/news/app/1/view/" + id, Source: "Developer on Steam",
			Category: cat, Kind: "official", Role: "official", Official: true, Published: at}
	}
	for _, c := range []struct {
		name, key string
		items     []sources.Item
		check     func(b Briefing) string
	}{
		{"DARK SOULS: REMASTERED", "steam-570940", []sources.Item{
			steam("a", "Online features for the PC version have been reactivated.", sources.CatPatch, time.Date(2022, 11, 9, 13, 20, 0, 0, time.UTC), "Online features for the PC version of Dark Souls: Remastered have been reactivated."),
			steam("b", "Dark Souls: Remastered has arrived", "news", time.Date(2018, 5, 25, 17, 7, 0, 0, time.UTC), "Dark Souls: Remastered is out now."),
		}, func(b Briefing) string {
			for _, s := range b.Stories {
				if s.Title == "Online features for the PC version have been reactivated." {
					return ""
				}
			}
			return "the Nov 9, 2022 patch post left the page"
		}},
		{"The Last of Us Part I", "steam-1888930", []sources.Item{
			steam("c", "The Last of Us Part I v1.1.5 Patch Notes", sources.CatPatch, time.Date(2025, 7, 3, 17, 1, 0, 0, time.UTC), "Fixed a crash."),
			steam("d", "The Last of Us Part I v1.1.4 Patch Notes", sources.CatPatch, time.Date(2025, 1, 24, 17, 1, 0, 0, time.UTC), "Added AMD FSR3.1."),
			steam("e", "2026 PlayStation Winter Sale", "deal", time.Date(2026, 12, 17, 18, 46, 0, 0, time.UTC), "Save on The Last of Us Part I."),
		}, func(b Briefing) string {
			if p := b.TopPatch(); p == nil || p.Title != "The Last of Us Part I v1.1.5 Patch Notes" {
				return fmt.Sprintf("latest patch card: %v", p)
			}
			return ""
		}},
		{"Lethal Company", "steam-1966720", []sources.Item{
			steam("h", "Version 80 - The Blooming Update", sources.CatUpdate, time.Date(2026, 4, 5, 18, 0, 0, 0, time.UTC), "Version 80 is out."),
			steam("i", "Version 80 Beta!", sources.CatPatch, time.Date(2026, 3, 30, 18, 0, 0, 0, time.UTC), "Try the beta."),
			steam("j", "Handy Patch V73", sources.CatPatch, time.Date(2025, 10, 4, 18, 0, 0, 0, time.UTC), "Fixed several bugs."),
			steam("k", "V72 Bug fix patch", sources.CatPatch, time.Date(2025, 6, 5, 18, 0, 0, 0, time.UTC), "Fixed bugs."),
		}, func(b Briefing) string {
			// CI RC3 (R21): the card lost its patch once three videos came.
			if b.TopPatch() == nil {
				return "no latest update card"
			}
			return ""
		}},
		{"Frostpunk 2", "steam-1601580", []sources.Item{
			steam("f", "The Surge: Third Expansion Arrives December 14th", "event", time.Date(2026, 11, 2, 17, 59, 0, 0, time.UTC), "The Surge, the third expansion for Frostpunk 2, arrives on December 14th."),
			steam("g", "Hotfix 1.7.0 ver. 698730", sources.CatPatch, time.Date(2026, 12, 15, 14, 12, 0, 0, time.UTC), "We are preparing a bigger hotfix."),
		}, func(b Briefing) string {
			for _, u := range ComingUp(b, now) {
				if u.Name != "" && u.Start.Day() == 14 {
					return ""
				}
			}
			return fmt.Sprintf("Coming up lost The Surge: %v", ComingUp(b, now))
		}},
	} {
		for _, n := range []int{0, 3, 8} {
			b := Build(Input{GameKey: c.key, GameName: c.name, Items: append(append([]sources.Item{}, c.items...), vids(n, c.name)...), Settings: store.DefaultSettings(),
				Now: now, CachedAt: now, GameTerms: []string{c.name}})
			if why := c.check(b); why != "" {
				t.Errorf("%s with %d new videos: %s", c.name, n, why)
			}
		}
	}
}
