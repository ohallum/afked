package briefing

import (
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

// Older games: when little is new, established guides/builds/mods from up
// to 3 years back still help, always marked Older, never counted as new.
func TestOlderGameEvergreen(t *testing.T) {
	mk := func(id, title string, days int) sources.Item {
		return sources.Item{ID: id, Title: title, Source: "PC Gamer", Role: "press", Kind: "press", URL: "https://x/" + id,
			Published: now.AddDate(0, 0, -days), Category: sources.CatNews}
	}
	items := []sources.Item{
		mk("g1", "Skyrim best mods: the essential mod list", 500),
		mk("g2", "Skyrim widescreen and ultrawide fix guide", 800),
		mk("g3", "How to install mods: load order explained", 300),
		mk("n1", "Skyrim anniversary sale", 20),
	}
	g := &store.GameState{Launches: 3, LastEnd: now.AddDate(0, 0, -10), Shown: map[string]int64{}}
	b := Build(Input{GameKey: "sky", GameName: "Skyrim", Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	lib := b.Library[intel.Guides]
	if len(lib) < 2 {
		t.Fatalf("older game: evergreen guides from up to 3 years back: %+v", lib)
	}
	for _, s := range lib {
		if !s.Older {
			t.Fatalf("evergreen material must be marked Older: %q", s.Title)
		}
	}
	for _, s := range b.Stories {
		if s.Published.Before(now.Add(-60*24*time.Hour)) && !s.Earlier && !s.Older {
			t.Fatalf("old material presented as new: %q", s.Title)
		}
	}
}
