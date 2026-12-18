package briefing

import (
	"testing"
	"time"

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
