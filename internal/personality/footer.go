package personality

import (
	_ "embed"
	"encoding/json"
	"math/rand"
	"strings"
)

// Footer & sharing copy (Personality Engine V2 handoff, 2026-12-12): the
// end of the briefing and its share block speak the game's language.
// Local data only (footer.json); no network, no generation.

//go:embed footer.json
var footerRaw []byte

// Pair is a headline and its supporting joke.
type Pair struct {
	ID       string `json:"id"`
	Headline string `json:"headline"`
	Subtitle string `json:"subtitle"`
	Button   string `json:"button,omitempty"` // a variant's own button (universal)
}

// FooterSet is the copy for a game, franchise, genre or the fallback.
type FooterSet struct {
	ID       string   `json:"id"`
	Games    []string `json:"games,omitempty"` // exact catalog IDs
	Tags     []string `json:"tags,omitempty"`  // genre sets: catalog tags
	Label    string   `json:"label"`           // community label (guild, squad…)
	Button   string   `json:"button"`
	Confirms []string `json:"confirms"`
	Share    []Pair   `json:"share"`
	Brief    []Pair   `json:"brief"`
}

// FooterLib is the whole library.
type FooterLib struct {
	Helper    string      `json:"helper"`
	Failure   string      `json:"failure"`
	Games     []FooterSet `json:"games"`
	Genres    []FooterSet `json:"genres"`
	Universal FooterSet   `json:"universal"`
}

var footerLib = mustFooter(footerRaw)

func mustFooter(b []byte) *FooterLib {
	var l FooterLib
	if err := json.Unmarshal(b, &l); err != nil {
		panic("personality: footer: " + err.Error())
	}
	return &l
}

// Footers is the embedded library.
func Footers() *FooterLib { return footerLib }

// Resolve: the exact game ID first (every title of a franchise is listed
// under it), then genre by catalog tags in the library's order, then the
// universal set. Level says which matched: game | genre | universal.
func (l *FooterLib) Resolve(gameID string, tags []string) (set *FooterSet, level string) {
	for i := range l.Games {
		for _, id := range l.Games[i].Games {
			if id == gameID {
				return &l.Games[i], "game"
			}
		}
	}
	has := map[string]bool{}
	for _, t := range tags {
		has[strings.ToLower(t)] = true
	}
	for i := range l.Genres {
		for _, t := range l.Genres[i].Tags {
			if has[t] {
				return &l.Genres[i], "genre"
			}
		}
	}
	return &l.Universal, "universal"
}

// FooterCopy is one chosen footer: stable until the next launch or
// completed manual refresh.
type FooterCopy struct {
	Set      string
	Level    string
	Label    string
	Brief    Pair
	Share    Pair
	Button   string
	Confirm  string
	Helper   string
	Failure  string
	IDs      []string // for the recent-history
	Resolved bool
}

// PickFooter chooses paired copy for a game, avoiding recently shown IDs;
// when a pool is exhausted it resets (repeats allowed).
func (l *FooterLib) PickFooter(gameID string, tags []string, recent []string, rnd *rand.Rand) FooterCopy {
	if rnd == nil {
		rnd = rand.New(rand.NewSource(rand.Int63()))
	}
	set, level := l.Resolve(gameID, tags)
	seen := map[string]bool{}
	for _, id := range recent {
		seen[id] = true
	}
	pick := func(ps []Pair) Pair {
		var fresh []Pair
		for _, p := range ps {
			if !seen[p.ID] {
				fresh = append(fresh, p)
			}
		}
		if len(fresh) == 0 {
			fresh = ps
		}
		if len(fresh) == 0 {
			return Pair{}
		}
		return fresh[rnd.Intn(len(fresh))]
	}
	c := FooterCopy{Set: set.ID, Level: level, Label: set.Label, Helper: l.Helper, Failure: l.Failure, Resolved: true}
	c.Brief = pick(set.Brief)
	if c.Brief.ID == "" {
		c.Brief = pick(l.Universal.Brief)
	}
	c.Share = pick(set.Share)
	if c.Share.ID == "" {
		c.Share = pick(l.Universal.Share)
	}
	c.Button = set.Button
	if c.Share.Button != "" {
		c.Button = c.Share.Button
	}
	if len(set.Confirms) > 0 {
		c.Confirm = set.Confirms[rnd.Intn(len(set.Confirms))]
	} else {
		c.Confirm = "Link copied."
	}
	c.IDs = []string{c.Brief.ID, c.Share.ID}
	return c
}

// UniversalFooter: the first universal pair, for places with no game.
func (l *FooterLib) UniversalFooter() FooterCopy {
	u := l.Universal
	c := FooterCopy{Set: u.ID, Level: "universal", Label: u.Label, Brief: u.Brief[0], Share: u.Share[0], Button: u.Button, Confirm: u.Confirms[0], Helper: l.Helper, Failure: l.Failure, Resolved: true}
	if c.Share.Button != "" {
		c.Button = c.Share.Button
	}
	return c
}
