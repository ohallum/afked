package briefing

import (
	"regexp"
	"sort"
	"strings"

	"afked/internal/intel"
)

// Say it once (founder, 2026-12-12: "for the mage shields, it needs to
// make sure it doesnt say things multiple times on the same articles,
// checking if it's being repetitive across all the platform"). Blizzard's
// Dec 11 hotfixes, Wowhead's hotfix roundup and Wowhead's "Mage and Priest
// Shields Buffed" listed the same shield changes; all three showed.
//
// foldRepeats compares what stories changed (their buff / nerf / change
// lines), not their headlines:
//   - a story whose changes another story already covers (≥ 80%) is the
//     same news: from another outlet it joins that story as a source; from
//     the same outlet it is dropped (one article is one story, INTEL-RULES 1,
//     and the same outlet never needs to say it twice);
//   - a story that also adds changes keeps only what it adds (Wowhead's
//     roundup keeps Anara Chillwind, drops the shields).
//
// The lead is the most trusted telling: official first, then the one
// with more changes, then the higher score. The latest patch counts as
// already said (its card lists its changes).
func foldRepeats(stories []Story, latest *Story, game string) []Story {
	ign := nameWords(game)
	type told struct {
		keys [][]string
	}
	order := make([]int, len(stories))
	for i := range order {
		order[i] = i
	}
	trust := func(s Story) int {
		switch {
		case s.Official || s.Confidence >= intel.Official:
			return 2
		case s.Confidence >= intel.Confirmed:
			return 1
		}
		return 0
	}
	sort.SliceStable(order, func(a, b int) bool {
		x, y := stories[order[a]], stories[order[b]]
		if tx, ty := trust(x), trust(y); tx != ty {
			return tx > ty
		}
		if nx, ny := len(changeKeys(x.Facts, ign)), len(changeKeys(y.Facts, ign)); nx != ny {
			return nx > ny
		}
		return x.Score > y.Score
	})
	gone := make([]bool, len(stories))
	var leads []int
	var latestKeys [][]string
	if latest != nil {
		latestKeys = changeKeys(latest.Facts, ign)
	}
	for _, i := range order {
		s := stories[i]
		keys := changeKeys(s.Facts, ign)
		if len(keys) == 0 || s.Sponsored {
			leads = append(leads, i)
			continue
		}
		covered := make([]bool, len(keys))
		lead := -1
		for _, j := range leads {
			lk := changeKeys(stories[j].Facts, ign)
			hit := false
			for k, key := range keys {
				if !covered[k] && matchesAny(key, lk) {
					covered[k], hit = true, true
				}
			}
			if hit && lead < 0 {
				lead = j
			}
		}
		if latest != nil && !isLatestPatchStory(*latest, s) {
			for k, key := range keys {
				if !covered[k] && matchesAny(key, latestKeys) {
					covered[k] = true
				}
			}
		}
		n := 0
		for _, c := range covered {
			if c {
				n++
			}
		}
		switch {
		case n == 0:
			leads = append(leads, i)
		case float64(n) >= 0.8*float64(len(keys)):
			// The same news. Another outlet's telling joins the lead as a
			// source; the outlet's own repeat is simply not said again.
			if lead >= 0 && stories[lead].Source != s.Source {
				m := &stories[lead]
				m.Sources = uniq(append(m.Sources, s.Sources...))
				m.MemberIDs = append(m.MemberIDs, s.MemberIDs...)
				if len(m.Sources) >= 2 && m.Confidence < intel.Confirmed {
					m.Confidence = intel.Confirmed
				}
			}
			gone[i] = true
		default:
			// Adds something: keep only what's new.
			var facts []intel.Fact
			k := 0
			for _, f := range s.Facts {
				if isChangeFact(f) {
					// The headline's own news stays on its card even when
					// another story said it too (founder, 2026-12-12: "25%
					// Melee Damage" showed only the leftovers).
					if covered[k] {
						if headlineFact(s.Title, f.Text, ign) {
							stories[i].Echo = append(stories[i].Echo, f)
						}
						k++
						continue
					}
					k++
				}
				facts = append(facts, f)
			}
			stories[i].Facts = facts
			leads = append(leads, i)
		}
	}
	var out []Story
	for i, s := range stories {
		if !gone[i] {
			out = append(out, s)
		}
	}
	return out
}

func isLatestPatchStory(p, s Story) bool {
	return (s.URL != "" && s.URL == p.URL) || (s.ID != "" && s.ID == p.ID)
}

func isChangeFact(f intel.Fact) bool {
	return f.Kind == "buff" || f.Kind == "nerf" || f.Kind == "change"
}

// changeKeys: what each change line is about, as a few telling words
// ("Ice Barrier base points of Ranks 1 and 2 increased by 20%" → ice,
// barrier), one per change line in order.
func changeKeys(facts []intel.Fact, ignore map[string]bool) [][]string {
	var out [][]string
	for _, f := range facts {
		if !isChangeFact(f) {
			continue
		}
		out = append(out, changeKey(f.Text, ignore))
	}
	return out
}

var (
	reChangeVerbAt = regexp.MustCompile(`(?i)\b(increased?|decreased?|reduced|raised|lowered|buffed|nerfed|changed|adjusted|now|no longer|removed|added|fixed|will)\b`)
	reKeyWord      = regexp.MustCompile(`[\p{L}][\p{L}'’-]+`)
	keyStop        = map[string]bool{"base": true, "points": true, "point": true, "rank": true, "ranks": true, "of": true, "the": true, "and": true, "to": true, "by": true, "for": true,
		"at": true, "lower": true, "max": true, "all": true, "on": true, "in": true, "a": true, "an": true, "with": true, "is": true, "are": true, "its": true, "their": true, "has": true, "have": true, "been": true}
)

// nameWords: the game's own name, never evidence of the same change
// (INTEL-RULES 2: two posts both naming "Baldur's Gate" aren't one change).
func nameWords(game string) map[string]bool {
	m := map[string]bool{}
	for _, w := range reKeyWord.FindAllString(strings.ToLower(game), -1) {
		m[strings.TrimSuffix(strings.Trim(w, "'’-"), "s")] = true
	}
	return m
}

func changeKey(text string, ignore map[string]bool) []string {
	// "Hunter's" and "Hunter’s" are one word (founder, 2026-12-12: Rend
	// Flesh said twice, once per apostrophe).
	text = strings.NewReplacer("’", "'", "‘", "'").Replace(StripLabel(text))
	if loc := reChangeVerbAt.FindStringIndex(text); loc != nil && loc[0] > 0 {
		text = text[:loc[0]]
	}
	var out []string
	seen := map[string]bool{}
	for _, w := range reKeyWord.FindAllString(strings.ToLower(text), -1) {
		w = strings.TrimSuffix(strings.Trim(w, "'’-"), "s")
		if len(w) < 2 || keyStop[w] || ignore[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

// StripLabel drops a generic section label ("Hotfixes: …").
func StripLabel(s string) string { return intel.StripSectionLabel(s) }

// matchesAny: the change is about the same thing as one already told
// (the smaller key's words, at least two of them, all in the other).
func matchesAny(key []string, told [][]string) bool {
	for _, t := range told {
		if sameChange(key, t) {
			return true
		}
	}
	return false
}

func sameChange(a, b []string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(a) < 2 {
		return false
	}
	in := map[string]bool{}
	for _, w := range b {
		in[w] = true
	}
	for _, w := range a {
		if !in[w] {
			return false
		}
	}
	return true
}

// headlineFact: the change is what the headline is about: it names one of
// the headline's two-word phrases ("Barrow Deeps", "Melee Damage",
// "Anara Chillwind").
func headlineFact(title, text string, ignore map[string]bool) bool {
	norm := func(x string) []string {
		x = strings.NewReplacer("’", "'", "‘", "'").Replace(strings.ToLower(x))
		var w []string
		for _, t := range reKeyWord.FindAllString(x, -1) {
			t = strings.Trim(t, "'-")
			if t != "" && !keyStop[t] && !ignore[strings.TrimSuffix(t, "s")] && !headStop[t] {
				w = append(w, t)
			}
		}
		return w
	}
	tw := norm(title)
	body := " " + strings.Join(norm(text), " ") + " "
	for i := 0; i+1 < len(tw); i++ {
		if strings.Contains(body, " "+tw[i]+" "+tw[i+1]+" ") {
			return true
		}
	}
	return false
}

// headStop: headline words that never make a phrase of their own.
var headStop = map[string]bool{"massive": true, "huge": true, "major": true, "big": true, "new": true, "latest": true, "upcoming": true, "incoming": true, "coming": true, "next": true, "week": true,
	"hotfix": true, "hotfixes": true, "patch": true, "notes": true, "nerf": true, "nerfs": true, "buff": true, "buffs": true, "changes": true, "change": true, "more": true, "across": true, "board": true, "now": true, "live": true}
