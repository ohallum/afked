package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// v0.95.0 (QA: No Man's Sky said "No patch feed"): Hello Games names its
// content updates ("Introducing. No Man's Sky: FORSAKEN") and Steam News
// files them as news. The developer's own named update leads the Latest
// update card. Official posts only, and only ones naming this game.
func TestNamedUpdate(t *testing.T) {
	off := func(title string) sources.Item {
		return sources.Item{Title: title, Official: true, Source: "Steam News", Category: sources.CatNews}
	}
	for _, c := range []struct {
		it   sources.Item
		game string
		want bool
	}{
		{off("Introducing. No Man's Sky: FORSAKEN"), "No Man's Sky", true},
		{off("Introducing No Man's Sky Xeno Arena"), "No Man's Sky", true},
		{off("A complete overhaul to space arrives in the form of No Man's Sky COSMOS (7.0)"), "No Man's Sky", true},
		{off("Introducing. No Man's Sky: The Swarm"), "No Man's Sky", true},
		// Not a named update of this game:
		{off("No Man's Sky coming to iPhone and iPad"), "No Man's Sky", false},
		{off("5 Labor of Love nominations without a win. Could our 10th year be the one?"), "No Man's Sky", false},
		{off("Introducing Cloud Play: Smoother, More Stable Gameplay on Lower-End Devices"), "Roblox", false},
		{off("Introducing Roblox Archives (.rbx)"), "Roblox", false}, // tooling
		{off("Introducing The Forever Files: Wowhead's Forever Newsletter"), "World of Warcraft", false},
		{off("Introducing No Man's Sky: FORSAKEN"), "Starfield", false},
		{sources.Item{Title: "Introducing No Man's Sky: FORSAKEN", Source: "PC Gamer", Kind: "press"}, "No Man's Sky", false},
		{off("Introducing. No Man's Sky: FORSAKEN"), "", false},
	} {
		if got := NamedUpdate(c.it, c.game); got != c.want {
			t.Errorf("NamedUpdate(%q, %q) = %v, want %v", c.it.Title, c.game, got, c.want)
		}
	}
}

// End to end on No Man's Sky's Steam News (QA's cache, Dec 17): the card
// shows FORSAKEN (Oct 28), the newest named update, though newer posts are
// news (Labor of Love, Nov 25).
func TestNamedUpdateLeadsTheCard(t *testing.T) {
	now := time.Date(2026, 12, 28, 20, 0, 0, 0, time.UTC)
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 17, 0, 0, 0, time.UTC) }
	mk := func(id, title string, at time.Time) sources.Item {
		return sources.Item{ID: id, Title: title, URL: "https://store.steampowered.com/news/app/275850/view/" + id, Source: "Steam News", Publisher: "Hello Games", Official: true, Kind: "official", Role: "official", Category: sources.CatNews, Published: at, Summary: "Includes all 40+ updates so far."}
	}
	items := []sources.Item{
		mk("1", "5 Labor of Love nominations without a win. Could our 10th year be the one?", day(11, 25)),
		mk("2", "Introducing. No Man's Sky: FORSAKEN", day(10, 28)),
		mk("3", "No Man's Sky coming to iPhone and iPad", day(10, 12)),
		mk("4", "A complete overhaul to space arrives in the form of No Man's Sky COSMOS (7.0)", day(9, 9)),
	}
	gs := &store.GameState{Name: "No Man's Sky", LastStart: now.Add(-5 * 24 * time.Hour), LastEnd: now.Add(-5*24*time.Hour + time.Hour), Shown: map[string]int64{}}
	b := Build(Input{GameKey: "steam-275850", GameName: "No Man's Sky", Items: items, Game: gs, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	p := b.TopPatch()
	if p == nil || p.Title != "Introducing. No Man's Sky: FORSAKEN" {
		var got string
		if p != nil {
			got = p.Title
		}
		t.Fatalf("Latest update card = %q, want FORSAKEN", got)
	}
}
