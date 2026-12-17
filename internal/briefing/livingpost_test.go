package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.5: two copies of Blizzard's living hotfix post (the same URL,
// retitled each day) reach the briefing; only the newest is shown, in any
// order. Other
// stories at the same address keep theirs.
func TestOnlyTheNewestCopyOfALivingPost(t *testing.T) {
	url := "https://worldofwarcraft.blizzard.com/en-us/news/24315281"
	mk := func(id, title string, age time.Duration, u string) sources.Item {
		return sources.Item{ID: id, URL: u, Title: title, Category: sources.CatPatch, Official: true, Kind: "official",
			Source: "Blizzard", Publisher: "Blizzard", Published: now.Add(-age), Highlights: []string{"Druid: Lacerate damage 10% → 20%"}}
	}
	for _, order := range [][2]int{{0, 1}, {1, 0}} {
		pair := []sources.Item{
			mk("b15", "WoW: Forever Hotfixes - December 15, 2026", 30*time.Hour, url),
			mk("b16", "WoW: Forever Hotfixes - December 16, 2026", 6*time.Hour, url),
		}
		items := []sources.Item{pair[order[0]], pair[order[1]]}
		b := Build(Input{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
		var all []string
		for _, s := range append(append([]Story{}, b.Stories...), b.Announced...) {
			all = append(all, s.Title)
		}
		got := strings.Join(all, " | ")
		if strings.Contains(got, "December 15") || !strings.Contains(got, "December 16") {
			t.Errorf("order %v: %s", order, got)
		}
		if b.LatestPatch == nil || !strings.Contains(b.LatestPatch.Title, "December 16") {
			t.Errorf("order %v: latest patch %+v", order, b.LatestPatch)
		}
	}
}
