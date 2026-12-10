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
	if got := a2.FavCreators(); len(got) != 1 || got[0].Key != "youtube:@xaryu" {
		t.Fatalf("after restart: %+v", got)
	}
	// Unfavorite from Call of Duty (a video card): gone everywhere.
	a2.ToggleCreatorFavorite(briefing.FavoriteForStory(briefing.Story{Item: sources.Item{Source: "Xaryu", ChannelURL: "https://www.youtube.com/@xaryu/videos"}}, "Call of Duty", t0))
	if got := a2.FavCreators(); len(got) != 0 {
		t.Fatalf("after unfavoriting in another game: %+v", got)
	}
}
