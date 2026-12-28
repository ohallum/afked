package briefing

import (
	"sort"
	"strings"

	"afked/internal/intel"
	"afked/internal/sources"
)

// SearchResult is one Quick Intel match. Index is a StoryAt index; Change
// is set for a line of the latest patch notes (Index -1 = latest patch).
type SearchResult struct {
	Index  int // story index (Stories, then Refs); -1 a patch-note line; -4 a Toolkit site
	Change string
	Res    int // Index -4: b.Resources[Res]
	Score  float64
}

// synonyms widen a query word to how sources write it.
var synonyms = map[string][]string{
	"loadout":  {"loadout", "build", "class setup", "attachments", "setup"},
	"build":    {"build", "loadout", "talent", "spec"},
	"settings": {"settings", "sensitivity", "fov", "graphics", "fps", "performance", "keybind", "deadzone"},
	"patch":    {"patch", "update", "hotfix", "notes", "changes"},
	"xp":       {"xp", "double xp", "2xp", "experience"},
	"event":    {"event", "weekend", "festival", "limited"},
	"reward":   {"reward", "free", "drop", "drops", "claim", "code", "bundle"},
	"meta":     {"meta", "best", "tier list", "strongest", "broken"},
	"nerf":     {"nerf", "nerfed", "reduced", "decreased"},
	"buff":     {"buff", "buffed", "increased", "improved"},
}

var stop = map[string]bool{"the": true, "a": true, "an": true, "in": true, "for": true, "to": true, "of": true, "and": true, "is": true, "what": true, "how": true, "best": false}

// Search finds intelligence AFKed already has for this game (stories,
// still-current meta/guides, top videos, latest patch lines). It never
// invents an answer: no match, no result.
func (b Briefing) Search(q string) []SearchResult {
	var terms [][]string
	for _, w := range strings.Fields(strings.ToLower(q)) {
		w = strings.Trim(w, ".,!?\"'")
		if w == "" || stop[w] {
			continue
		}
		alts := []string{w}
		for k, v := range synonyms {
			if w == k || strings.TrimSuffix(w, "s") == k {
				alts = append(alts, v...)
			}
		}
		terms = append(terms, alts)
	}
	if len(terms) == 0 {
		return nil
	}
	match := func(text string, alts []string) bool {
		t := " " + strings.ToLower(text) + " "
		for _, a := range alts {
			if strings.Contains(t, a) {
				return true
			}
		}
		return false
	}
	scoreStory := func(s Story) float64 {
		body := s.Line() + " " + s.Summary + " " + strings.Join(s.Highlights, " ") + " " + strings.Join(s.TLDR, " ")
		var lo []string
		for _, sl := range s.Loadout {
			lo = append(lo, sl.Name+" "+sl.Value)
		}
		section := string(s.Section) + " " + string(s.Category)
		total, hits := 0.0, 0
		for _, alts := range terms {
			got := 0.0
			switch {
			case match(s.Title, alts):
				got = 3
			case match(strings.Join(lo, " "), alts):
				got = 2
			case match(section, alts):
				got = 1.5
			case match(body, alts):
				got = 1
			case match(s.Source, alts):
				got = 0.5
			}
			if got > 0 {
				hits++
			}
			total += got
		}
		if hits < len(terms) {
			return 0 // every word must match somewhere
		}
		return total + float64(s.Confidence)*0.2 + s.Score/1000 // confirmed facts first on ties
	}
	var out []SearchResult
	seen := map[string]bool{}
	add := func(i int, s Story) {
		if sc := scoreStory(s); sc > 0 && !seen[s.URL+s.Title] {
			seen[s.URL+s.Title] = true
			out = append(out, SearchResult{Index: i, Score: sc})
		}
	}
	for i, s := range b.Stories {
		add(i, s)
	}
	for k, s := range b.Refs() {
		add(len(b.Stories)+k, s)
	}
	if b.LatestPatch != nil {
		for _, f := range intel.PatchFacts(b.LatestPatch.Item, 40) {
			ok := true
			for _, alts := range terms {
				if !match(f.Text+" "+f.Kind, alts) {
					ok = false
				}
			}
			if ok {
				out = append(out, SearchResult{Index: -1, Change: f.Text, Score: 2.5})
			}
		}
	}
	// Toolkit sites (founder, 2026-12-11: "it should come up with videos,
	// builds, etc, everything").
	for k, r := range b.Resources {
		total, hits := 0.0, 0
		for _, alts := range terms {
			got := 0.0
			switch {
			case match(r.Name, alts):
				got = 3
			case match(strings.Join(r.Intents, " ")+" "+strings.Join(r.Categories, " "), alts):
				got = 2
			case match(r.Desc, alts):
				got = 1
			}
			if got > 0 {
				hits++
			}
			total += got
		}
		if hits == len(terms) {
			out = append(out, SearchResult{Index: -4, Res: k, Score: total * 0.9})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > 60 {
		out = out[:60]
	}
	return out
}

// SearchSuggestions: useful searches for this kind of game.
func SearchSuggestions(tags []string) []string {
	has := map[string]bool{}
	for _, t := range tags {
		has[t] = true
	}
	switch {
	case has["shooter"] || has["fps"] || has["battle royale"]:
		return []string{"best loadout", "patch notes", "nerf", "double XP", "settings", "events"}
	case has["mmo"] || has["rpg"]:
		return []string{"best build", "patch notes", "guides", "events", "nerf", "rewards"}
	case has["sandbox"] || has["survival"] || has["crafting"]:
		return []string{"update", "guides", "builds", "settings", "events"}
	}
	return []string{"patch notes", "guides", "events", "rewards", "settings"}
}

// SuggestionsFor: search ideas tailored to this game (founder, 2026-12-11:
// "the search needs to be tailored to each game"): names its own news and
// videos keep mentioning (classes, bosses, weapons, modes), then a couple of
// genre searches.
func SuggestionsFor(b Briefing) []string {
	skip := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(b.GameName)) {
		skip[strings.Trim(w, ":-'")] = true
	}
	common := map[string]bool{"patch": true, "update": true, "updates": true, "notes": true, "new": true, "best": true, "guide": true, "guides": true,
		"the": true, "this": true, "that": true, "with": true, "from": true, "your": true, "what": true, "when": true, "how": true, "why": true,
		"season": true, "week": true, "today": true, "news": true, "official": true, "full": true, "every": true, "after": true, "before": true,
		"here": true, "just": true, "more": true, "most": true, "game": true, "games": true, "video": true, "videos": true, "live": true,
		"tier": true, "list": true, "build": true, "builds": true, "loadout": true, "loadouts": true, "meta": true, "top": true, "now": true,
		"world": true, "warcraft": true, "call": true, "duty": true, "edition": true, "release": true, "trailer": true, "first": true, "still": true}
	count := map[string]int{}
	shown := map[string]string{}
	add := func(title string) {
		seen := map[string]bool{}
		words := strings.FieldsFunc(title, func(r rune) bool {
			return !(r == '-' || r == '\'' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z')
		})
		for i, w := range words {
			lw := strings.ToLower(strings.Trim(w, "-'"))
			if len(lw) < 4 || skip[lw] || common[lw] || stop[lw] || w[0] < 'A' || w[0] > 'Z' || strings.ToUpper(w) == w && len(w) > 4 {
				continue
			}
			term := lw
			// Two capitalised words together read as one name ("Arcane Mage").
			if i+1 < len(words) {
				n := words[i+1]
				ln := strings.ToLower(n)
				if len(n) >= 3 && n[0] >= 'A' && n[0] <= 'Z' && !common[ln] && !skip[ln] && !stop[ln] {
					term = lw + " " + ln
				}
			}
			if !seen[term] {
				seen[term] = true
				count[term]++
				if _, ok := shown[term]; !ok {
					shown[term] = term
				}
			}
		}
	}
	// Only articles: a video's title is the creator's words, not the game's
	// (QA v0.94.9-RC1: GTA V's chips read "sheru bhai", "bangla gameplay",
	// "franklin shinchan", all from roleplay video titles; founder: never
	// fill the chips from unverified YouTube titles).
	for _, st := range b.Stories {
		if !IsVideoStory(st) {
			add(st.Title)
		}
	}
	for _, st := range b.Refs() {
		if !IsVideoStory(st) {
			add(st.Title)
		}
	}
	type tc struct {
		t string
		n int
	}
	var ts []tc
	for t, n := range count {
		if n >= 2 {
			ts = append(ts, tc{t, n})
		}
	}
	sort.Slice(ts, func(i, j int) bool {
		if ts[i].n != ts[j].n {
			return ts[i].n > ts[j].n
		}
		return ts[i].t < ts[j].t
	})
	var out []string
	used := map[string]bool{}
	for _, x := range ts {
		// "arcane" and "arcane mage": keep the more specific one.
		dup := false
		for u := range used {
			if strings.Contains(u, x.t) || strings.Contains(x.t, u) {
				dup = true
			}
		}
		if dup {
			continue
		}
		used[x.t] = true
		out = append(out, x.t)
		if len(out) == 4 {
			break
		}
	}
	for _, g := range SearchSuggestions(b.Tags) {
		if len(out) >= 7 {
			break
		}
		if !used[g] {
			out = append(out, g)
		}
	}
	return out
}

// IsVideoStory: a video (YouTube or a video item), whatever its category.
func IsVideoStory(st Story) bool {
	if st.Category == sources.CatVideo {
		return true
	}
	u := strings.ToLower(st.URL)
	return strings.Contains(u, "youtube.com/") || strings.Contains(u, "youtu.be/")
}
