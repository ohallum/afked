package app

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// slowFetcher: the first game's check hangs until AFKed stops it.
type slowFetcher struct{ stopped atomic.Int32 }

func (f *slowFetcher) Name() string { return "slow" }
func (f *slowFetcher) Fetch(ctx context.Context, key string, _ int) ([]sources.Item, error) {
	if key != "steam-1" {
		return []sources.Item{it("b1", sources.CatPatch, 1)}, nil
	}
	select {
	case <-ctx.Done():
		f.stopped.Add(1)
		return nil, ctx.Err()
	case <-time.After(5 * time.Second):
		return nil, nil
	}
}

// TestNextBriefStopsTheLast (founder, 2026-12-14: "lets say I brief like
// 10 games in a row… it seems like it might be slowing down the tool"):
// opening another game stops the check started for the one before; the
// stopped check counts as no failure and never takes over the briefing
// the app holds.
func TestNextBriefStopsTheLast(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	f := &slowFetcher{}
	a.Fetchers = []sources.Fetcher{f}
	a.state.Games["steam-1"] = &store.GameState{Name: "Game One", SteamAppID: 1, Shown: map[string]int64{}}
	a.state.Games["steam-2"] = &store.GameState{Name: "Game Two", SteamAppID: 2, Shown: map[string]int64{}}
	a.ShowGame("steam-1")
	time.Sleep(100 * time.Millisecond) // its check is running
	a.ShowGame("steam-2")
	a.Wait()
	if f.stopped.Load() != 1 {
		t.Fatalf("Game One's check wasn't stopped (stopped=%d)", f.stopped.Load())
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.last.GameKey != "steam-2" {
		t.Fatalf("the app holds %q, not the game on screen", a.last.GameKey)
	}
	if a.state.Metrics.FetchErrors != 0 {
		t.Fatalf("a stopped check counted as %d fetch errors", a.state.Metrics.FetchErrors)
	}
}

// TestLabGamesLiveAndSoon (founder, 2026-12-14: "I only want COD and WOW
// Forever build lab showing right now… maybe just put on some of the
// other games put coming soon, but it should only be popular games, not
// like bad company 2"; "path of exile 2 is what most people play now").
func TestLabGamesLiveAndSoon(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	all := []LabGameInfo{
		{Key: "steam-24960", Name: "Battlefield: Bad Company 2"},
		{Key: "ggg-poe2", Name: "Path of Exile 2"},
		{Key: "steam-238960", Name: "Path of Exile"},
		{Key: "bnet-wow@forever", Name: "WoW Forever"},
		{Key: "steam-1938090@bo7", Name: "Black Ops 7"},
		{Key: "epic-fortnite", Name: "Fortnite"},
	}
	got := a.LabGames("steam-24960", all)
	var keys []string
	for _, g := range got {
		keys = append(keys, g.Key)
		if g.Soon != (g.Key == "ggg-poe2" || g.Key == "epic-fortnite") {
			t.Errorf("%s: Soon=%v", g.Key, g.Soon)
		}
	}
	if len(got) != 4 || !labLive(got[0].Key) || !labLive(got[1].Key) {
		t.Fatalf("want the 2 live games first, then the 2 popular ones: %v", keys)
	}
}
