package app

import (
	"strings"

	"afked/internal/store"
	"testing"

	"afked/internal/buildlab"
)

// TestCompareXPOncePerPair (audit 2026-12-14 v0.81.1): comparing the same
// two builds again, either way round, pays nothing; a new pair pays.
func TestCompareXPOncePerPair(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	x := buildlab.Build{Tool: "loadout", Game: "steam-1938090", Config: buildlab.Config{"weapon": "XM4"}}
	y := buildlab.Build{Tool: "loadout", Game: "steam-1938090", Config: buildlab.Config{"weapon": "M4"}}
	z := buildlab.Build{Tool: "loadout", Game: "steam-1938090", Config: buildlab.Config{"weapon": "AK-27"}}
	xp0 := a.XPState().Lifetime
	a.BuildCompared(x, y)
	xp1 := a.XPState().Lifetime
	a.BuildCompared(x, y)
	a.BuildCompared(y, x)
	xp2 := a.XPState().Lifetime
	a.BuildCompared(x, z)
	xp3 := a.XPState().Lifetime
	if xp1 <= xp0 || xp2 != xp1 || xp3 <= xp2 {
		t.Fatalf("XP %d → %d (first) → %d (same pair again) → %d (new pair)", xp0, xp1, xp2, xp3)
	}
}

// TestInsiderNotInMyGames (founder, 2026-12-14: "halo infinite insider
// isnt a game"): a test build remembered from earlier detection is listed
// as the main game, once.
func TestInsiderNotInMyGames(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.state.Games["steam-2140670"] = &store.GameState{Name: "Halo Infinite - Insider", Launches: 1}
	a.state.Games["steam-1240440"] = &store.GameState{Name: "Halo Infinite", Launches: 1}
	a.mu.Lock()
	gs := a.myGamesLocked()
	a.mu.Unlock()
	names := ""
	for _, g := range gs {
		names += g.Name + "; "
	}
	if strings.Contains(names, "Insider") || strings.Count(names, "Halo Infinite") != 1 {
		t.Fatalf("My Games: %s", names)
	}
	delete(a.state.Games, "steam-1240440")
	a.mu.Lock()
	gs = a.myGamesLocked()
	a.mu.Unlock()
	if len(gs) != 1 || gs[0].Name != "Halo Infinite" {
		t.Fatalf("alone, the insider entry shows as Halo Infinite: %+v", gs)
	}
}
