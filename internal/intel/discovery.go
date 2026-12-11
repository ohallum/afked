package intel

import (
	"sort"
	"strings"

	"afked/internal/catalog"
)

// Suggestion is a game the player might enjoy, from the local catalog.
type Suggestion struct {
	GameID, Name, Blurb, Reason string
	SteamAppID                  int
	Image                       string // art override (else the Steam header)
}

// Recommend suggests up to n catalog games similar to what the player plays,
// excluding games they already have. Local and explainable: shared genre
// tags, weighted toward the current game. No tracking, no server.
func Recommend(cat *catalog.Catalog, current string, owned map[string]bool, n int) []Suggestion {
	cur := cat.LookupKey(current)
	if cur == nil || len(cur.Tags) == 0 {
		return nil
	}
	// Tags from everything they play, the current game counting most.
	weightT := map[string]float64{}
	for _, t := range cur.Tags {
		weightT[t] += 3
	}
	for k := range owned {
		if g := cat.LookupKey(k); g != nil && g.ID != cur.ID {
			for _, t := range g.Tags {
				weightT[t] += 0.5
			}
		}
	}
	type cand struct {
		g      *catalog.Game
		score  float64
		shared []string
	}
	var cands []cand
	seenName := map[string]bool{strings.ToLower(cur.Name): true}
	for i := range cat.Games {
		g := &cat.Games[i]
		if g.ID == cur.ID || owned[g.ID] || seenName[strings.ToLower(g.Name)] || len(g.Tags) == 0 || sameFranchise(g.Name, cur.Name) {
			continue
		}
		c := cand{g: g}
		for _, t := range g.Tags {
			if w := weightT[t]; w > 0 {
				c.score += w
				if w >= 3 {
					c.shared = append(c.shared, t)
				}
			}
		}
		// One real genre in common is enough (founder, 2026-12-11: "it
		// needs to show a lot more games"); two-tag matches rank first.
		if len(c.shared) >= 2 || (len(c.shared) == 1 && c.shared[0] != "free-to-play") {
			cands = append(cands, c)
			seenName[strings.ToLower(g.Name)] = true
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].score > cands[j].score })
	var out []Suggestion
	for _, c := range cands {
		if len(out) == n {
			break
		}
		shared := c.shared
		if len(shared) > 2 {
			shared = shared[:2]
		}
		out = append(out, Suggestion{
			GameID: c.g.ID, Name: c.g.Name, Blurb: c.g.Blurb, SteamAppID: c.g.SteamAppID,
			Reason: "Like " + cur.Name + ": " + strings.Join(shared, ", "),
		})
	}
	return out
}

// sameFranchise: "Call of Duty: Black Ops 6" is not a discovery for a Call
// of Duty player, nor "World of Warcraft Classic" for a WoW player.
func sameFranchise(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	if strings.HasPrefix(a, b) || strings.HasPrefix(b, a) {
		return true
	}
	cut := func(s string) string {
		if i := strings.IndexAny(s, ":-"); i > 0 {
			return strings.TrimSpace(s[:i])
		}
		return s
	}
	return cut(a) == cut(b)
}
