package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

var now = time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

func item(id string, cat sources.Category, ageH int) sources.Item {
	return sources.Item{ID: id, Title: "Story " + id, Category: cat, Source: "Steam News", Published: now.Add(-time.Duration(ageH) * time.Hour)}
}

func TestFirstLaunchRanksByPriority(t *testing.T) {
	items := []sources.Item{
		item("news", sources.CatNews, 2),
		item("sale", sources.CatSale, 1),
		item("patch", sources.CatPatch, 48),
		item("maint", sources.CatMaintenance, 5),
		item("event", sources.CatEvent, 24),
		item("old", sources.CatPatch, 24*60), // outside 30-day first-run window
	}
	b := Build(Input{GameKey: "g", GameName: "Game", Items: items, Settings: store.DefaultSettings(), Now: now})
	if b.CaughtUp || b.Headline != Headline || b.Subtitle != SubtitleFirst {
		t.Fatalf("header = %q / %q", b.Headline, b.Subtitle)
	}
	var order []string
	for _, s := range b.Stories {
		order = append(order, s.ID)
	}
	want := []string{"maint", "patch", "event", "news", "sale"}
	if len(order) != len(want) {
		t.Fatalf("order = %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
	if !b.Stories[0].Highlight || !b.Stories[1].Highlight || b.Stories[2].Highlight {
		t.Fatal("maintenance and patch are must-know highlights")
	}
}

func TestRepeatLaunchShowsOnlyNewThenCaughtUp(t *testing.T) {
	st := store.DefaultSettings()
	g := &store.GameState{Name: "Game", Launches: 1, LastEnd: now.Add(-3 * time.Hour), Shown: map[string]int64{}}
	items := []sources.Item{item("a", sources.CatPatch, 10), item("b", sources.CatNews, 20)}

	b1 := Build(Input{GameKey: "g", Items: items, Game: g, Settings: st, Now: now})
	if len(b1.Stories) != 2 || b1.Headline != "While You Were AFK — Since your last session" || b1.Subtitle != SubtitleNews {
		t.Fatalf("first = %+v", b1)
	}
	MarkShown(g, b1, now)

	b2 := Build(Input{GameKey: "g", Items: items, Game: g, Settings: st, Now: now.Add(time.Hour)})
	if !b2.CaughtUp || b2.Subtitle != SubtitleCaughtUp || len(b2.Stories) != 0 {
		t.Fatalf("same-day relaunch must be caught up, got %+v", b2)
	}

	items = append(items, item("c", sources.CatEvent, 0))
	b3 := Build(Input{GameKey: "g", Items: items, Game: g, Settings: st, Now: now.Add(2 * time.Hour)})
	if len(b3.Stories) != 1 || b3.Stories[0].ID != "c" {
		t.Fatalf("only the new story should appear: %+v", b3.Stories)
	}
}

func TestReturningAfterLongBreak(t *testing.T) {
	g := &store.GameState{Launches: 4, LastEnd: now.AddDate(0, -5, 0), Shown: map[string]int64{}}
	items := []sources.Item{item("4mo", sources.CatPatch, 24*120), item("8mo", sources.CatPatch, 24*240)}
	b := Build(Input{Items: items, Game: g, Settings: store.DefaultSettings(), Now: now})
	if len(b.Stories) != 1 || b.Stories[0].ID != "4mo" {
		t.Fatalf("returning player sees what changed since last play: %+v", b.Stories)
	}
}

func TestFiltersAndDedupe(t *testing.T) {
	st := store.DefaultSettings()
	st.Categories[sources.CatSale] = false
	a := item("a", sources.CatNews, 1)
	dup := item("dup", sources.CatNews, 2)
	dup.Title = "  STORY   a "
	b := Build(Input{Items: []sources.Item{a, dup, item("s", sources.CatSale, 1)}, Settings: st, Now: now})
	if len(b.Stories) != 1 || b.Stories[0].ID != "a" {
		t.Fatalf("stories = %+v", b.Stories)
	}
}

func TestAffinityBoostsClickedCategory(t *testing.T) {
	ev := item("ev", sources.CatEvent, 1)
	up := item("up", sources.CatUpdate, 1)
	plain := Score(up, nil, now) - Score(ev, nil, now)
	boosted := Score(up, map[sources.Category]int{sources.CatUpdate: 10}, now) - Score(ev, nil, now)
	if plain >= 0 || boosted <= plain {
		t.Fatalf("affinity should raise score: plain=%v boosted=%v", plain, boosted)
	}
	if Score(item("m", sources.CatMaintenance, 24*5), nil, now) >= Score(item("p", sources.CatPatch, 24*5), nil, now) {
		t.Fatal("stale maintenance should drop below patches")
	}
}

func TestAwayFor(t *testing.T) {
	cases := map[time.Duration]string{
		3 * time.Hour: "Since your last session", 30 * time.Hour: "Since yesterday",
		3 * 24 * time.Hour: "3 days", 15 * 24 * time.Hour: "2 weeks", 7 * 24 * time.Hour: "7 days",
		95 * 24 * time.Hour: "3 months", 400 * 24 * time.Hour: "1 year", 800 * 24 * time.Hour: "2 years",
		40 * 24 * time.Hour: "5 weeks", 61 * 24 * time.Hour: "2 months",
	}
	for d, want := range cases {
		if got := AwayFor(now.Add(-d), now); got != want {
			t.Errorf("AwayFor(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestAgo(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Second: "just now", 5 * time.Minute: "5m ago", 3 * time.Hour: "3h ago",
		30 * time.Hour: "yesterday", 4 * 24 * time.Hour: "4 days ago", 40 * 24 * time.Hour: "Oct 27",
	}
	for d, want := range cases {
		if got := Ago(now.Add(-d), now); got != want {
			t.Errorf("Ago(%v) = %q, want %q", d, got, want)
		}
	}
	if got := Ago(now.AddDate(-1, 0, 0), now); got != "Dec 6, 2025" {
		t.Errorf("last year = %q", got)
	}
}

func TestSponsoredSlot(t *testing.T) {
	st := store.DefaultSettings()
	sp := &sources.Item{ID: "ad1", Title: "Try Nebula Drift", Sponsor: "Example Studio", Published: now}
	items := []sources.Item{item("a", sources.CatPatch, 1), item("b", sources.CatNews, 2), item("c", sources.CatEvent, 3)}
	g := &store.GameState{Launches: 1, LastEnd: now.Add(-48 * time.Hour), Shown: map[string]int64{}}
	b := Build(Input{Items: items, Game: g, Settings: st, Now: now, Sponsored: sp})
	if len(b.Stories) != 4 || !b.Stories[SponsorSlot].Sponsored || b.Stories[SponsorSlot].Category != sources.CatSponsored {
		t.Fatalf("sponsored card should sit at slot %d: %+v", SponsorSlot, b.Stories)
	}
	if b.Stories[0].Sponsored || b.NewsCount() != 3 || b.SponsoredItem() == nil {
		t.Fatal("never first; not counted as news")
	}
	MarkShown(g, b, now)
	if _, ok := g.Shown["ad1"]; ok {
		t.Fatal("sponsored items are not recorded as seen stories")
	}
	// Caught up: no ad.
	c := Build(Input{Game: g, Settings: st, Now: now, Sponsored: sp})
	if !c.CaughtUp || len(c.Stories) != 0 {
		t.Fatalf("no sponsored card in the caught-up state: %+v", c.Stories)
	}
	// Short briefing: card goes after the only story.
	one := Build(Input{Items: []sources.Item{item("z", sources.CatNews, 1)}, Settings: st, Now: now, Sponsored: sp})
	if len(one.Stories) != 2 || !one.Stories[1].Sponsored {
		t.Fatalf("short briefing = %+v", one.Stories)
	}
	// Player opted out.
	st.ShowSponsored = false
	if off := Build(Input{Items: items, Settings: st, Now: now, Sponsored: sp}); off.SponsoredItem() != nil {
		t.Fatal("respect showSponsored=false")
	}
}
