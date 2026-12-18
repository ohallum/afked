package app

import (
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
	"afked/internal/store"
)

// TestCreatorFavoritesAreGlobal (navigation handoff acceptance): favorite
// a creator in game A, see them in game B and after a restart, unfavorite
// in game B and they're gone everywhere. Duplicates are merged by key.
func TestCreatorFavoritesAreGlobal(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := New(st, &fakePoller{}, &fakeUI{upd: make(chan struct{}, 4)}, &fakeFetcher{})
	t.Cleanup(a.Wait)
	a.Now = func() time.Time { return t0 }
	xaryu := briefing.FavoriteFor(briefing.Creator{Key: "youtube:@xaryu", Name: "Xaryu", URL: "https://www.youtube.com/@Xaryu"}, "World of Warcraft", t0)
	a.ToggleCreatorFavorite(xaryu) // in WoW
	// The same creator starred again from a video card (another game) is
	// the same favorite: toggling it removes it, it never duplicates.
	if got := a.FavCreators(); len(got) != 1 || got[0].Name != "Xaryu" {
		t.Fatalf("after favoriting: %+v", got)
	}
	// Seen in Call of Duty's creator videos: tagged with that game too,
	// latest video recorded, still one entry.
	a.mu.Lock()
	a.touchFavoritesLocked("Call of Duty", []sources.Item{{Kind: "video", Source: "Xaryu", ChannelURL: "https://www.youtube.com/@Xaryu", Title: "CoD with friends", URL: "https://youtu.be/x", Published: t0}})
	a.mu.Unlock()
	if got := a.FavCreators(); len(got) != 1 || len(got[0].Games) != 2 || got[0].LatestTitle != "CoD with friends" {
		t.Fatalf("after seeing them in CoD: %+v", got)
	}
	// Restart: still there.
	st2, _ := store.Open(dir)
	a2 := New(st2, &fakePoller{}, &fakeUI{upd: make(chan struct{}, 4)}, &fakeFetcher{})
	t.Cleanup(a2.Wait)
	if got := a2.FavCreators(); len(got) != 1 || got[0].Key != "youtube:@xaryu" {
		t.Fatalf("after restart: %+v", got)
	}
	// Unfavorite from Call of Duty (a video card): gone everywhere.
	a2.ToggleCreatorFavorite(briefing.FavoriteForStory(briefing.Story{Item: sources.Item{Source: "Xaryu", ChannelURL: "https://www.youtube.com/@xaryu/videos"}}, "Call of Duty", t0))
	if got := a2.FavCreators(); len(got) != 0 {
		t.Fatalf("after unfavoriting in another game: %+v", got)
	}
}

// TestDiscoverOpensUninstalledGame: a suggested game from Discover opens
// its briefing (look-only: no launch counted, not added to My Games).
func TestDiscoverOpensUninstalledGame(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.CatalogGame = func(key string) (string, int, bool) {
		if key == "steam-620" {
			return "Portal 2", 620, true
		}
		return "", 0, false
	}
	if !a.ShowGame("steam-620") {
		t.Fatal("a catalog game must open")
	}
	a.mu.Lock()
	gs := a.state.Games["steam-620"]
	mine := a.myGamesLocked()
	a.mu.Unlock()
	if gs == nil || !gs.LookOnly || gs.Launches != 0 {
		t.Fatalf("look-only entry: %+v", gs)
	}
	for _, g := range mine {
		if g.Key == "steam-620" && !g.Installed {
			t.Fatal("a game only looked at is not one of My Games")
		}
	}
	if a.ShowGame("nope-123") {
		t.Fatal("unknown games don't open")
	}
}

// TestSavedAliasNameIsFixed (founder, 2026-12-11: "still showing cod25"):
// a game saved under a launcher code before detection knew it shows, and
// keeps, its real name.
func TestSavedAliasNameIsFixed(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.CatalogAlias = func(name string) (string, bool) {
		if name == "cod25" {
			return "Call of Duty: Black Ops 7", true
		}
		return "", false
	}
	a.mu.Lock()
	a.state.Games["local-cod25"] = &store.GameState{Name: "cod25", Launches: 3, LastEnd: t0, Shown: map[string]int64{}}
	mine := a.myGamesLocked()
	name := a.state.Games["local-cod25"].Name
	a.mu.Unlock()
	found := false
	for _, g := range mine {
		found = found || g.Name == "Call of Duty: Black Ops 7"
		if g.Name == "cod25" {
			t.Fatal("still cod25")
		}
	}
	if !found || name != "Call of Duty: Black Ops 7" {
		t.Fatalf("saved name not fixed: %q %+v", name, mine)
	}
}
