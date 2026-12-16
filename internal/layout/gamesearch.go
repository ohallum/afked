package layout

import (
	"sort"
	"strings"
	"sync"
	"unicode"

	"afked/internal/catalog"
)

// Global game search (tester P0, 2026-12-13: "Searching 'league of legends'
// still only searches inside the currently open game"; LoL, Dota 2,
// Minecraft, Roblox and others were unreachable). The search page finds
// any catalog game by name or alias and opens its briefing.

var (
	gameIndexOnce sync.Once
	gameIndex     []GameHit
)

// GameHit: a catalog game the search found.
type GameHit struct {
	Key, Name, Blurb string
	SteamAppID       int
	names            []string // lower-case name and aliases
}

func loadGameIndex() []GameHit {
	gameIndexOnce.Do(func() {
		cat, err := catalog.Load()
		if err != nil {
			return
		}
		seen := map[string]bool{}
		for _, g := range cat.Games {
			k := strings.ToLower(g.Name)
			if g.ID == "" || seen[k] {
				continue // one entry per name (Discover listed some twice)
			}
			seen[k] = true
			h := GameHit{Key: g.ID, Name: g.Name, Blurb: g.Blurb, SteamAppID: g.SteamAppID, names: []string{k}}
			for _, a := range append(append([]string{}, g.Aliases...), g.Search...) {
				h.names = append(h.names, strings.ToLower(a))
			}
			gameIndex = append(gameIndex, h)
			// Each edition is findable by its own name, and opens that
			// edition (audit 2026-12-14 P1-11: "wow forever" found nothing).
			for _, e := range g.Editions {
				en := strings.ToLower(e.Name)
				if e.ID == "" || en == "" || seen[en] {
					continue
				}
				seen[en] = true
				eh := GameHit{Key: g.ID + "@" + e.ID, Name: e.Name, Blurb: g.Blurb, SteamAppID: g.SteamAppID, names: []string{en}}
				for _, a := range e.Aliases {
					eh.names = append(eh.names, strings.ToLower(a))
				}
				gameIndex = append(gameIndex, eh)
			}
		}
	})
	return gameIndex
}

// SearchGames: catalog games matching q (a name or alias that starts with
// it ranks first, then one containing it), at most n.
func SearchGames(q string, n int) []GameHit {
	q = foldName(q)
	if len([]rune(q)) < 2 {
		return nil
	}
	type scored struct {
		h GameHit
		s int
	}
	var out []scored
	for _, h := range loadGameIndex() {
		best := 0
		for _, nm := range h.names {
			nm = foldName(nm)
			switch {
			case nm == q:
				best = max(best, 3)
			case strings.HasPrefix(nm, q):
				best = max(best, 2)
			case strings.Contains(nm, q) || (len(q) >= 4 && strings.Contains(q, nm) && len(nm) >= 4):
				best = max(best, 1)
			}
		}
		if best > 0 {
			out = append(out, scored{h, best})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].s != out[j].s {
			return out[i].s > out[j].s
		}
		return len(out[i].h.Name) < len(out[j].h.Name)
	})
	var res []GameHit
	for i, o := range out {
		if i == n {
			break
		}
		res = append(res, o.h)
	}
	return res
}

// foldName: a name as typed or listed, compared without case or
// punctuation ("honkai star rail" finds "Honkai: Star Rail"; audit
// 2026-12-14 v0.81.1).
func foldName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '\'' || r == '’':
			// "baldur's" = "baldurs"
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
