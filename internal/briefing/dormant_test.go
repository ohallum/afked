package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.7-RC1: DARK SOULS: REMASTERED's newest Steam post is from
// November 2022, past the three-year archive, so its page was a bare "All
// caught up. Time to play." A dormant game's archive reaches its own last
// posts, dated and labelled, never counted as new.
func TestDormantGameShowsItsLastPosts(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	items := []sources.Item{
		{ID: "a", Title: "Online features for the PC version have been reactivated.", Summary: "Online features for the PC version of Dark Souls: Remastered have been reactivated.", Category: sources.CatPatch, Official: true, Source: "Steam News", Published: time.Date(2022, 11, 9, 13, 0, 0, 0, time.UTC), URL: "https://x/a"},
		{ID: "b", Title: "Dark Souls: Remastered has arrived", Category: sources.CatNews, Official: true, Source: "Steam News", Published: time.Date(2018, 5, 25, 16, 0, 0, 0, time.UTC), URL: "https://x/b"},
	}
	for _, g := range []*store.GameState{nil, {Launches: 2, LastEnd: now.Add(-time.Hour)}} {
		b := Build(Input{GameKey: "steam-570940", GameName: "DARK SOULS: REMASTERED", Game: g, Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
		if len(b.Stories) == 0 || b.Stories[0].ID != "a" || !b.Stories[0].Older || b.NewsCount() != 0 || b.Subtitle != SubtitleArchive {
			t.Fatalf("game state %v: want the 2022 post as dated archive, got %d stories, news=%d, %q", g != nil, len(b.Stories), b.NewsCount(), b.Subtitle)
		}
	}
	// A game with a post inside three years keeps the three-year archive.
	items[0].Published = now.AddDate(-1, 0, 0)
	b := Build(Input{GameKey: "steam-570940", GameName: "DARK SOULS: REMASTERED", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	for _, s := range b.Stories {
		if s.ID == "b" {
			t.Fatal("an active game's archive reached back eight years")
		}
	}
}

// RC2 check, the founder's whole catalog: past three years only the game's
// own posts count (Dark Souls Remastered's feed promotes "ELDEN RING Coming
// Soon"); a newer post AFKed hides (Celeste's 2024 merch) doesn't stop the
// reach to its last patch; and a feed whose posts are all about another
// game (Slay the Spire's newsletter about Slay the Spire 2) says so.
func TestDeepArchiveIsTheGamesOwnPosts(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	terms := []string{"Dark Souls", "Dark Souls Remastered"}
	items := []sources.Item{
		{ID: "er", Title: "ELDEN RING Coming Soon", Summary: "The next adventure from FromSoftware awaits.", Category: sources.CatNews, Official: true, Source: "Steam News", Published: time.Date(2021, 8, 5, 12, 0, 0, 0, time.UTC), URL: "https://x/er"},
		{ID: "dsr", Title: "Dark Souls: Remastered has arrived", Category: sources.CatNews, Official: true, Source: "Steam News", Published: time.Date(2018, 5, 25, 12, 0, 0, 0, time.UTC), URL: "https://x/dsr"},
	}
	b := Build(Input{GameKey: "steam-570940", GameName: "DARK SOULS: REMASTERED", GameTerms: terms, Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	ids := map[string]bool{}
	for _, s := range b.Stories {
		ids[s.ID] = true
	}
	if ids["er"] || !ids["dsr"] {
		t.Fatalf("want only the game's own post past three years, got %v", ids)
	}

	celeste := []sources.Item{
		{ID: "merch", Title: "New Merch!", Category: sources.CatNews, Official: true, Source: "Steam News", Published: time.Date(2024, 11, 27, 12, 0, 0, 0, time.UTC), URL: "https://x/m"},
		{ID: "p", Title: "V1.4.0.0 Changelog", Summary: "Control rebinding.", Category: sources.CatPatch, Official: true, Source: "Steam News", Published: time.Date(2021, 3, 29, 12, 0, 0, 0, time.UTC), URL: "https://x/p"},
	}
	b = Build(Input{GameKey: "steam-504230", GameName: "Celeste", GameTerms: []string{"Celeste"}, Items: celeste, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	if b.Subtitle == SubtitleCaughtUp && len(b.Stories) == 0 && b.LatestPatch == nil {
		t.Fatal("Celeste: a bare page over a 2021 patch")
	}
}

func TestAllPostsAboutAnotherGameSaySo(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	items := []sources.Item{{ID: "n", Title: "Slay the Spire 2: The Neowsletter - October 2026", Category: sources.CatNews, Official: true, Source: "Steam News", Published: now.AddDate(0, -2, 0), URL: "https://x/n"}}
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	terms, other := sources.GameTermsForKey(cat, cat.LookupKey("steam-646570"), "steam-646570")
	b := Build(Input{GameKey: "steam-646570", GameName: "Slay the Spire", GameTerms: terms, OtherGames: other, Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	if len(b.Stories) != 0 || !strings.Contains(b.Subtitle, "are about other games") {
		t.Fatalf("got %d stories, %q", len(b.Stories), b.Subtitle)
	}
}
