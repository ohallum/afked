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
			if g.ID == "" || seen[k] || !g.OnPC() { // R27: not out on PC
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

// plainLetter: accented letters as typed on an English keyboard.
var plainLetter = func() map[rune]string {
	m := map[rune]string{'ß': "ss", 'œ': "oe", 'æ': "ae", 'ø': "o", 'đ': "d", 'ł': "l"}
	for plain, acc := range map[string]string{"a": "áàâäãåā", "c": "çćč", "e": "éèêëēė", "i": "íìîïī", "n": "ñń", "o": "óòôöõō", "u": "úùûüū", "y": "ýÿ", "s": "śš", "z": "źżž"} {
		for _, r := range acc {
			m[r] = plain
		}
	}
	return m
}()

// foldName: a name as typed or listed, compared without case or
// punctuation ("honkai star rail" finds "Honkai: Star Rail"; audit
// 2026-12-14 v0.81.1).
func foldName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if a, ok := plainLetter[r]; ok {
			b.WriteString(a) // "ragnarok" finds "God of War Ragnarök" (QA v0.94.8-RC3)
			continue
		}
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

// Catalog audit (founder, 2026-12-17): a search for a game AFKed doesn't
// have must not silently open a different game in its series ("dark souls
// 2" opened Dark Souls Remastered, "diablo ii" Diablo III, "portal" Portal
// 2). NotInAFKed says so honestly when the query's number in the series
// matches none of the first hit's names with the same words.

var romans = map[string]string{"ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9", "x": "10"}

// seriesMark splits a folded name into its words and its number in a
// series ("dark souls iii" → "dark souls", "3"). A first game's number is
// "" ("left 4 dead 1" is "left 4 dead").
func seriesMark(f string) (base, mark string) {
	w := strings.Fields(f)
	if len(w) < 2 {
		return f, ""
	}
	last := w[len(w)-1]
	if r, ok := romans[last]; ok {
		last = r
	}
	if last == "" || strings.Trim(last, "0123456789") != "" || len(last) > 2 {
		return f, ""
	}
	if last == "1" {
		last = ""
	}
	return strings.Join(w[:len(w)-1], " "), last
}

// NotInAFKed: "Dark Souls 2 isn't in AFKed yet. Showing DARK SOULS:
// REMASTERED" when q names another game in the series of hits[0], else "".
func NotInAFKed(q string, hits []GameHit) string {
	if len(hits) == 0 {
		return ""
	}
	qf := foldName(q)
	qb, qm := seriesMark(qf)
	if qb == "" {
		return ""
	}
	if qm == "" {
		// No number: only when the hit is the series' second game by its
		// own name ("portal" → Portal 2), so the query is the first one.
		// A series name ("battlefield", "fallout") finds its latest game.
		if b, m := seriesMark(foldName(hits[0].Name)); b != qb || m != "2" {
			return ""
		}
	}
	same := false
	for _, nm := range hits[0].names {
		nf := foldName(nm)
		if nf == qf {
			return ""
		}
		if b, m := seriesMark(nf); b == qb {
			if m == qm {
				return ""
			}
			same = true
		}
	}
	if !same {
		return ""
	}
	return displayTitle(q) + " isn't in AFKed yet. Showing " + hits[0].Name
}

// displayTitle: the query as typed, shown as a title ("dark souls ii" →
// "Dark Souls II", "call of duty 4" → "Call of Duty 4"). Words typed with
// capitals keep them.
func displayTitle(q string) string {
	small := map[string]bool{"of": true, "the": true, "and": true, "a": true, "an": true, "to": true, "in": true, "on": true, "for": true}
	w := strings.Fields(q)
	for i, s := range w {
		l := strings.ToLower(s)
		switch {
		case s != l:
		case i > 0 && romans[l] != "":
			w[i] = strings.ToUpper(s)
		case i > 0 && small[l]:
		default:
			r := []rune(s)
			r[0] = unicode.ToUpper(r[0])
			w[i] = string(r)
		}
	}
	return strings.Join(w, " ")
}
