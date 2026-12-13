package briefing

import (
	"fmt"
	"strings"
	"time"

	"afked/internal/intel"
)

// Audit checks a finished briefing against the intelligence rules
// (docs/INTEL-RULES.md) as a whole page: the catch-up, the game's first
// module and Your Next Move. Founder, 2026-12-12: "when we fix things on
// specific stories, the rule needs to carry forward for everything". The
// unit tests replay the stories that exposed each rule; Audit applies all
// of them to every briefing (cmd/afked-audit on a cache folder, and the
// CI validation on every flagship game's live sources).

// Violation is one rule broken on the page.
type Violation struct {
	Rule  string // INTEL-RULES number and short name
	Where string // "catch-up", "module", "next move", "latest patch"
	Text  string
}

func (v Violation) String() string { return fmt.Sprintf("[%s] %s: %s", v.Rule, v.Where, v.Text) }

// ModuleRows: rows the game's first intelligence module shows (as the
// overlay draws it: up to four, nothing already above).
const ModuleRows = 4

type shownLine struct {
	where string
	text  string
	story *Story // nil for the patch row
	idx   int
}

// Audit returns every rule the page breaks (empty: clean).
func Audit(b Briefing, now time.Time) []Violation {
	var out []Violation
	add := func(rule, where, text string) {
		out = append(out, Violation{Rule: rule, Where: where, Text: text})
	}
	p := Compose(b, now)
	var shown []shownLine
	for _, r := range p.CatchUp {
		var s *Story
		if r.Index >= 0 && r.Index < len(b.Stories) {
			s = &b.Stories[r.Index]
		}
		shown = append(shown, shownLine{"catch-up", r.Text, s, r.Index})
	}
	skip := map[int]bool{}
	for i := range p.Used {
		skip[i] = true
	}
	if ts := b.IntelTopics(skip, b.IntelPrefs.Mode, now); len(ts) > 0 {
		for k, r := range ts[0].Rows {
			if k == ModuleRows {
				break
			}
			if r.Story != nil && !r.Established {
				shown = append(shown, shownLine{"module", r.Story.Line(), r.Story, r.Index})
			}
		}
	}
	for _, a := range p.NextMove {
		var s *Story
		if a.Index >= 0 && a.Index < len(b.Stories) {
			s = &b.Stories[a.Index]
		}
		shown = append(shown, shownLine{"next move", a.Text, s, a.Index})
	}

	// 25: only a patch is the latest patch.
	if lp := b.LatestPatch; lp != nil && (reFuturePatch.MatchString(lp.Title) || reNotAPatch.MatchString(lp.Title)) {
		add("25 latest patch is a patch", "latest patch", lp.Title)
	}
	skel := map[string]string{}
	for _, l := range shown {
		s := l.story
		if s == nil {
			continue
		}
		// 18: asides never lead; 27: moves are live and actionable.
		if Importance(*s) == ImportanceAside {
			add("18 asides never lead", l.where, s.Title)
		}
		if l.where == "next move" && reFuturePatch.MatchString(s.Title) {
			add("27 a move is something you can do now", l.where, s.Title)
		}
		// 26: past dates, tags, spoilers, repeats.
		if staleByDate(s.Title, now) {
			add("26 past dates stay out", l.where, s.Title)
		}
		if l.where != "next move" && (tagTitle(s.Title) || s.Spoiler) {
			add("26 tags and spoilers stay out", l.where, s.Title)
		}
		// Posts that differ only by a number and carry no changes of their
		// own (a dated hotfix post has its own changes: rule 23 covers it).
		if k := skeleton(s.Title); skel[k] != "" && skel[k] != s.Title && len(changeKeys(s.Facts, nameWords(b.GameName))) == 0 {
			add("26 repeated posts said once", l.where, s.Title+" (after: "+skel[k]+")")
		} else {
			skel[k] = s.Title
		}
		// 22: a numbered sibling game isn't this game.
		if otherInSeries(b.GameName, s.Title) {
			add("22 sibling game", l.where, s.Title)
		}
		// 19/24: the line is the headline or the article's own changes.
		if l.where != "next move" && !lineIsOwn(*s, l.text) {
			add("19 headline or own changes", l.where, l.text)
		}
		// 24: no junk lines.
		if intel.JunkLine(l.text) {
			add("24 junk line", l.where, l.text)
		}
	}
	// 23: the same change is said once across the page.
	said := map[string]string{} // change key → where it was said first
	for _, l := range shown {
		if l.story == nil {
			continue
		}
		ign := nameWords(b.GameName)
		older := olderKeys(b, *l.story, ign)
		for _, k := range changeKeys(l.story.Facts, ign) {
			if len(k) < 2 || matchesAny(k, older) {
				continue // an earlier story's change: its reader leaves it out (38)
			}
			id := strings.Join(k, " ")
			for prev, where := range said {
				if sameChange(k, strings.Fields(prev)) && where != l.story.Title {
					add("23 said once", l.where, fmt.Sprintf("%q again (first in %q)", id, where))
					break
				}
			}
			if _, ok := said[id]; !ok {
				said[id] = l.story.Title
			}
		}
	}
	// 27: a move names what it's about ("the buffed Fire rate": which gun?).
	for _, ti := range b.TryToday {
		if strings.HasPrefix(ti.Text, "the buffed ") && intel.GenericStat(strings.TrimSpace(strings.SplitN(strings.TrimPrefix(ti.Text, "the buffed "), " (", 2)[0])) {
			add("27 a move names its subject", "next move", ti.Text)
		}
	}
	// 36–38: the reader of every story shown on the page.
	for _, l := range shown {
		if l.story == nil {
			continue
		}
		d := DigestFor(b, *l.story, now)
		for _, k := range d.KeyPoints {
			if k.Kind != "point" && k.Kind != "deadline" && !keyPointOK(k.Text) {
				add("36 reader lines say something", "reader", k.Text)
			}
			if intel.StripSectionLabel(k.Text) != k.Text {
				add("36 reader lines say something", "reader", "label left in: "+k.Text)
			}
		}
		per := map[string]int{}
		for _, q := range d.Quotes {
			per[q.Source]++
			if per[q.Source] > MaxQuotesPerSource || len([]rune(q.Text)) > MaxQuoteChars {
				add("37 verbatim cap", "reader", q.Source+": "+q.Text)
			}
			if !quoteOK(q.Text, l.story.Title) {
				add("37 verbatim cap", "reader", "cut-off or headline quote: "+q.Text)
			}
		}
		ign := nameWords(b.GameName)
		older := olderKeys(b, *l.story, ign)
		for _, q := range d.Quotes {
			if k := changeKey(q.Text, ign); len(k) >= 2 && matchesAny(k, older) {
				add("38 the reader says each change once", "reader", q.Text)
			}
		}
	}
	return out
}

// lineIsOwn: the text is the story's headline (trimmed or wrapped), or
// made from its own stated changes.
func lineIsOwn(s Story, text string) bool {
	t := strings.TrimSpace(strings.TrimSuffix(text, "…"))
	if t == "" {
		return true
	}
	if strings.Contains(s.Title, t) || strings.Contains(t, strings.TrimSpace(s.Title)) {
		return true
	}
	if sum := ChangeSummary(s.Facts); sum != "" && strings.Contains(sum, t) {
		return true
	}
	// AFKed's distillation of the story's own changes (built from them).
	for _, sum := range []string{DistillStory(s), StorySummary(s)} {
		if sum != "" && (strings.Contains(sum, t) || strings.HasSuffix(t, sum)) {
			return true
		}
	}
	for _, f := range s.Facts {
		if strings.Contains(f.Text, t) || strings.Contains(t, f.Text) {
			return true
		}
		if c := intel.Quantify(f); c.Numeric && strings.Contains(c.Compact(), t) {
			return true
		}
	}
	// Event rows lead with their deadline ("Ends in 2 days: …").
	if i := strings.Index(t, ": "); i > 0 && i < 30 && strings.Contains(s.Title, t[i+2:]) {
		return true
	}
	return false
}
