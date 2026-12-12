package store

import (
	"sort"
	"time"

	"afked/internal/resources"
)

// Migration 003 (v0.71 P0.5): Toolkit stars and pins become per game.
// Each global star or pin goes to the games where the resource is mapped
// and the player actually opened it (Obie: curseforge-wow opened under
// bnet-wow@forever → a Forever pin). Without an open, it goes to the
// mapped games the player has played; a link built for one game (a Steam
// hub, a profile link) goes to the games where it was opened. Anything
// still unplaced stays in the old lists: kept, never shown, never lost.

// toolHomes: the canonical keys a resource is mapped to (tests replace it).
var toolHomes = func(id string) []string {
	return resources.MappedKeys(id, canonicalCatalog())
}

func migrateScopedTools(s *Store, st *State, now time.Time, rec *MigrationRecord) {
	if len(st.FavTools) == 0 && len(st.PinTools) == 0 {
		return
	}
	keys := make([]string, 0, len(st.Games))
	for k := range st.Games {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	homes := func(id string) []string {
		mapped := toolHomes(id)
		isMapped := map[string]bool{}
		for _, k := range mapped {
			isMapped[k] = true
		}
		var opened, played []string
		for _, k := range keys {
			g := st.Games[k]
			if g == nil {
				continue
			}
			if _, ok := g.ResOpened[id]; ok && (len(mapped) == 0 || isMapped[k]) {
				opened = append(opened, k)
			}
			if isMapped[k] {
				played = append(played, k)
			}
		}
		if len(opened) > 0 {
			return opened
		}
		return played
	}
	if st.FavToolsByGame == nil {
		st.FavToolsByGame = map[string][]FavTool{}
	}
	if st.PinToolsByGame == nil {
		st.PinToolsByGame = map[string][]string{}
	}
	var keepFav []FavTool
	for _, f := range st.FavTools {
		hs := homes(f.ID)
		if len(hs) == 0 {
			keepFav = append(keepFav, f)
			rec.Unplaced++
			continue
		}
		for _, k := range hs {
			if !hasFav(st.FavToolsByGame[k], f.ID) {
				st.FavToolsByGame[k] = append(st.FavToolsByGame[k], f)
				rec.Scoped++
			}
		}
	}
	var keepPin []string
	for _, id := range st.PinTools {
		hs := homes(id)
		placed := false
		for _, k := range hs {
			if !hasFav(st.FavToolsByGame[k], id) {
				// A pin is a starred site's: star it here too (v0.69 files
				// carried the pin without the star).
				x, ok := resources.ByID(id)
				if !ok {
					continue
				}
				cat := ""
				if len(x.Categories) > 0 {
					cat = x.Categories[0]
				}
				st.FavToolsByGame[k] = append(st.FavToolsByGame[k], FavTool{ID: x.ID, Name: x.Name, URL: x.URL, Desc: x.Desc, Category: cat})
			}
			if !contains(st.PinToolsByGame[k], id) {
				st.PinToolsByGame[k] = append(st.PinToolsByGame[k], id)
				rec.Scoped++
			}
			placed = true
		}
		if !placed {
			keepPin = append(keepPin, id)
			rec.Unplaced++
		}
	}
	st.FavTools, st.PinTools = keepFav, keepPin
	if len(st.FavToolsByGame) == 0 {
		st.FavToolsByGame = nil
	}
	if len(st.PinToolsByGame) == 0 {
		st.PinToolsByGame = nil
	}
	if s != nil && s.Logf != nil {
		s.Logf("migration 003: %d tool star(s)/pin(s) placed on games, %d kept unplaced", rec.Scoped, rec.Unplaced)
	}
}

func hasFav(xs []FavTool, id string) bool {
	for _, x := range xs {
		if x.ID == id {
			return true
		}
	}
	return false
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
