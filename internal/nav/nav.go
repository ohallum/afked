// Package nav is AFKed's adaptive navigation (founder QA, 2026-12-15,
// D27–D29): each game's menu comes from its capability profile, in the
// community's own words, and never from how many items arrived today.
// The data is static (internal/nav/nav.json, built by scripts/navgen.py
// from docs/spec/adaptive); resolving a menu makes no network calls.
package nav

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed nav.json
var raw []byte

// Dest is one destination in a game's menu.
type Dest struct {
	Key   string   `json:"key"`   // capability: meta, builds, patch, events, mods, farming…
	Label string   `json:"label"` // what players call it ("Meta Decks", "Farms & Redstone")
	Subs  []string `json:"subs"`  // what it covers
	Mode  string   `json:"mode"`  // the mode it comes from, when the game has several
}

// Game is a game's resolved menu.
type Game struct {
	Profile string   `json:"profile"`
	Modes   []string `json:"modes"`
	Dests   []Dest   `json:"dests"`
}

var (
	once  sync.Once
	games map[string]Game
)

func load() {
	var f struct {
		Games map[string]Game `json:"games"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		panic("nav.json: " + err.Error()) // embedded; a test checks it parses
	}
	games = f.Games
}

// For returns the menu for a catalog key ("bnet-wow@forever", "steam-730").
// A key with an edition falls back to its base game's menu only when the
// edition has none of its own; ok is false for games with no profile.
func For(key string) (Game, bool) {
	once.Do(load)
	if g, ok := games[key]; ok {
		return g, true
	}
	if i := strings.IndexByte(key, '@'); i > 0 {
		if strings.HasSuffix(key, "@retail") {
			g, ok := games[key[:i]]
			return g, ok
		}
	}
	return Game{}, false
}

// Keys lists every profiled catalog key.
func Keys() []string {
	once.Do(load)
	out := make([]string, 0, len(games))
	for k := range games {
		out = append(out, k)
	}
	return out
}
