// Package personality is AFKed's gaming voice: the curated, local registry
// of loading phrases (UI & Animation Handoff §5–§9, §11). No AI calls; a
// new game gets its own lines by adding a franchise and messages to
// phrases.json.
package personality

import (
	_ "embed"
	"encoding/json"
	"math/rand"
	"regexp"
	"strings"
	"time"
)

//go:embed phrases.json
var raw []byte

// Message is one curated line.
type Message struct {
	ID    string `json:"id"`
	Scope string `json:"scope"` // "universal", "discovery" or a franchise ID
	Text  string `json:"text"`
	Humor string `json:"humor"`
	// First: may be shown on a game's first launch.
	First bool `json:"first"`
	// Season: optional "MM-DD..MM-DD" window (may wrap the new year).
	Season string `json:"season,omitempty"`
}

// Franchise groups games that share a voice (all Call of Duty titles…).
type Franchise struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Match []string `json:"match"` // whole words/phrases in the game's name
}

// Registry is the parsed phrase library.
type Registry struct {
	Franchises []Franchise `json:"franchises"`
	Messages   []Message   `json:"messages"`
	match      []*regexp.Regexp
}

var def = mustLoad(raw)

// Default is the embedded registry.
func Default() *Registry { return def }

func mustLoad(b []byte) *Registry {
	r, err := Load(b)
	if err != nil {
		panic("personality: " + err.Error())
	}
	return r
}

// Load parses a registry.
func Load(b []byte) (*Registry, error) {
	var r Registry
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	for _, f := range r.Franchises {
		var alts []string
		for _, m := range f.Match {
			alts = append(alts, regexp.QuoteMeta(strings.ToLower(m)))
		}
		r.match = append(r.match, regexp.MustCompile(`(^|[^a-z0-9])(`+strings.Join(alts, "|")+`)($|[^a-z0-9])`))
	}
	return &r, nil
}

// FranchiseOf returns the franchise ID for a game name ("" = none).
func (r *Registry) FranchiseOf(game string) string {
	g := strings.ToLower(game)
	for i, f := range r.Franchises {
		if r.match[i].MatchString(g) {
			return f.ID
		}
	}
	return ""
}

// Copy is what the loading screen shows: an optional first line (new game)
// then phrases, one at a time.
type Copy struct {
	Intro   string
	Phrases []string
	IDs     []string // shown-history entries for the first few phrases
}

// Pick chooses the loading copy for a launch. Game-specific lines lead,
// universal lines fill in; recently shown lines are avoided (§9); a first
// launch opens with "New game unlocked" and discovery lines (§11).
func (r *Registry) Pick(game string, firstLaunch bool, recent []string, now time.Time, rnd *rand.Rand) Copy {
	if rnd == nil {
		rnd = rand.New(rand.NewSource(now.UnixNano()))
	}
	fid := r.FranchiseOf(game)
	seen := map[string]bool{}
	for _, id := range recent {
		seen[id] = true
	}
	pool := func(scope string) []Message {
		var fresh, all []Message
		for _, m := range r.Messages {
			if m.Scope != scope || !inSeason(m.Season, now) || (firstLaunch && !m.First) {
				continue
			}
			all = append(all, m)
			if !seen[m.ID] {
				fresh = append(fresh, m)
			}
		}
		if len(fresh) < 2 {
			fresh = all // the library ran dry: allow repeats
		}
		rnd.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
		return fresh
	}
	var game_, uni, disc []Message
	if fid != "" {
		game_ = pool(fid)
	}
	uni = pool("universal")
	var c Copy
	var order [][]Message
	if firstLaunch {
		c.Intro = "New game unlocked: " + strings.TrimSpace(game) + "."
		disc = pool("discovery")
		if len(game_) > 0 {
			order = [][]Message{disc, game_, disc, uni}
		} else {
			order = [][]Message{disc, uni}
		}
	} else if len(game_) > 0 {
		order = [][]Message{game_, uni, game_}
	} else {
		order = [][]Message{uni}
	}
	used := map[string]bool{}
	idx := make([]int, len(order))
	for len(c.Phrases) < 10 {
		added := false
		for k, p := range order {
			for idx[k] < len(p) {
				m := p[idx[k]]
				idx[k]++
				if used[strings.ToLower(m.Text)] {
					continue
				}
				used[strings.ToLower(m.Text)] = true
				c.Phrases = append(c.Phrases, m.Text)
				if len(c.IDs) < 3 {
					c.IDs = append(c.IDs, m.ID)
				}
				added = true
				break
			}
			if len(c.Phrases) >= 10 {
				break
			}
		}
		if !added {
			break
		}
	}
	return c
}

// Remember appends shown IDs to the history, keeping the newest max.
func Remember(recent, ids []string, max int) []string {
	out := append(append([]string{}, recent...), ids...)
	if len(out) > max {
		out = out[len(out)-max:]
	}
	return out
}

func inSeason(s string, now time.Time) bool {
	if s == "" {
		return true
	}
	a, b, ok := strings.Cut(s, "..")
	if !ok {
		return true
	}
	md := now.Format("01-02")
	if a <= b {
		return md >= a && md <= b
	}
	return md >= a || md <= b // wraps the new year
}

// Terms returns the franchise's match words for a game (e.g. "warzone",
// "black ops" for Call of Duty), for relevance filtering.
func (r *Registry) Terms(game string) []string {
	id := r.FranchiseOf(game)
	for _, f := range r.Franchises {
		if f.ID == id {
			return f.Match
		}
	}
	return nil
}

// PickRefresh: copy for a manual refresh (Retention handoff: randomized
// game-specific refresh humor): a refresh line first, then game lines.
func (r *Registry) PickRefresh(game string, recent []string, now time.Time, rnd *rand.Rand) Copy {
	c := r.Pick(game, false, recent, now, rnd)
	var ref []Message
	for _, m := range r.Messages {
		if m.Scope == "refresh" {
			ref = append(ref, m)
		}
	}
	if rnd == nil {
		rnd = rand.New(rand.NewSource(now.UnixNano()))
	}
	if len(ref) > 0 {
		m := ref[rnd.Intn(len(ref))]
		c.Phrases = append([]string{m.Text}, c.Phrases...)
		c.IDs = append([]string{m.ID}, c.IDs...)
	}
	return c
}
