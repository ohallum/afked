package intel

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"afked/internal/sources"
)

var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the and or of to in on for with at by from is are was were be been it its this that these those
	you your we our they their he she his her as into about after before over new now just how why what when where who which
	all more most out up get got has have had will can could would should not no vs via season update patch notes game games
	player players official today week here there one two first than then also too much really very is isn still back`) {
		stop[w] = true
	}
}

func tokens(s string) map[string]bool {
	out := map[string]bool{}
	var b strings.Builder
	flush := func() {
		w := b.String()
		b.Reset()
		if len(w) < 2 || stop[w] {
			return
		}
		// Light stemming so "nerfed"/"nerf" and "buffs"/"buff" match.
		switch {
		case len(w) > 5 && strings.HasSuffix(w, "ing"):
			w = w[:len(w)-3]
		case len(w) > 4 && strings.HasSuffix(w, "ed"):
			w = w[:len(w)-2]
		case len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss"):
			w = w[:len(w)-1]
		}
		out[w] = true
	}
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func similarity(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for w := range a {
		if b[w] {
			inter++
		}
	}
	small := len(a)
	if len(b) < small {
		small = len(b)
	}
	// Overlap coefficient: short Reddit titles vs long press headlines.
	return float64(inter) / float64(small)
}

// cluster groups reports of the same thing: similar titles published within
// four days of each other. Greedy, newest-most-trusted first; O(n²) on at
// most a few hundred items.
func cluster(items []sources.Item) [][]sources.Item {
	sorted := append([]sources.Item(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if trust(sorted[i]) != trust(sorted[j]) {
			return trust(sorted[i]) > trust(sorted[j])
		}
		return sorted[i].Published.After(sorted[j].Published)
	})
	type group struct {
		items []sources.Item
		toks  map[string]bool
	}
	// Background words: in a game's feed, words in most headlines (its
	// name: "wow", "forever") say nothing about whether two headlines are
	// the same story (founder, 2026-12-10: two different Wowhead tier
	// articles were merged into one card).
	df := map[string]int{}
	for _, it := range sorted {
		for w := range tokens(it.Title) {
			df[w]++
		}
	}
	background := func(tk map[string]bool) map[string]bool {
		if len(sorted) < 5 {
			return tk
		}
		out := map[string]bool{}
		for w := range tk {
			if float64(df[w]) <= 0.3*float64(len(sorted)) {
				out[w] = true
			}
		}
		return out
	}
	var groups []*group
	for _, it := range sorted {
		tk := background(tokens(it.Title))
		var best *group
		bestSim := 0.0
		for _, g := range groups {
			lead := g.items[0]
			if d := lead.Published.Sub(it.Published); d > 96*time.Hour || d < -96*time.Hour {
				continue
			}
			if len(tk) < 3 || len(g.toks) < 3 {
				continue // too short to judge: never merge on two words
			}
			if samePublisherOtherArticle(g.items, it) {
				continue // an outlet doesn't publish the same news twice
			}
			if s := similarity(tk, g.toks); s > bestSim {
				best, bestSim = g, s
			}
		}
		if best != nil && bestSim >= 0.6 {
			best.items = append(best.items, it)
			continue
		}
		groups = append(groups, &group{items: []sources.Item{it}, toks: tk})
	}
	out := make([][]sources.Item, len(groups))
	for i, g := range groups {
		out[i] = g.items
	}
	return out
}

// samePublisherOtherArticle: it comes from a publisher already in the
// group, under a different URL: a different article, never the same story.
func samePublisherOtherArticle(group []sources.Item, it sources.Item) bool {
	pub := strings.ToLower(firstNonEmptyStr(it.Publisher, it.Source))
	if pub == "" || it.URL == "" || it.Kind == "community" {
		return false // Reddit threads from one subreddit can be the same story
	}
	for _, g := range group {
		if strings.ToLower(firstNonEmptyStr(g.Publisher, g.Source)) == pub && g.URL != it.URL {
			return true
		}
	}
	return false
}

func firstNonEmptyStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
