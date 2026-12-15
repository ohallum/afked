package briefing

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Edge is The AFKed Edge (v3 §2): the single most valuable discovery for
// the game, shown only when one is strong enough. Every field comes from
// source evidence; numbers are only those the sources give.
type Edge struct {
	Index      int // story index (StoryAt)
	Story      Story
	Headline   string
	What       string // what was found
	Why        string // why it matters
	Do         string // what the player can do with it
	Confidence string // claim label + independent sources
	Timing     string // "Ends in 2 days" / "New since your last session"
	Version    string // patch/season it applies to, when known
	Stats      [][2]string
	Evidence   []intel.Evidence
}

// Opportunity is one Opportunity Radar entry (v3 §4).
type Opportunity struct {
	Kind, Text, Why, Source string // Kind: Claim | Try | Farm | Explore
	Ends                    time.Time
	Index                   int
}

// Warning is one Don't Waste Your Time entry (v3 §5).
type Warning struct {
	Text, Why, Source string
	Index             int
}

var reVersion = regexp.MustCompile(`(?i)\b(season \d+(?: reloaded)?|patch \d+(?:\.\d+){1,2}|chapter \d+(?:,? season \d+)?|v?\d+\.\d+(?:\.\d+)?)\s+(?:patch|update|notes)\b|\b(season \d+(?: reloaded)?|patch \d+(?:\.\d+){1,2}|chapter \d+(?:,? season \d+)?)\b`)

// VersionOf reads the game version/season from the latest patch title.
func VersionOf(b Briefing) string {
	if b.LatestPatch == nil {
		return ""
	}
	if m := reVersion.FindStringSubmatch(b.LatestPatch.Title); m != nil {
		for _, g := range m[1:] {
			if g != "" {
				if g[0] >= '0' && g[0] <= '9' || g[0] == 'v' {
					return "Patch " + strings.TrimPrefix(g, "v")
				}
				return strings.Title(strings.ToLower(g))
			}
		}
	}
	return ""
}

func families(ev []intel.Evidence) int {
	k := map[string]bool{}
	for _, e := range ev {
		if e.Kind != "limitation" && e.Kind != "contradiction" {
			k[e.Kind] = true
		}
	}
	return len(k)
}

// linkRelated adds videos and discussions about the same subject (shared
// key terms) as supporting evidence, so one card carries the whole picture.
func linkRelated(s *Story, all []sources.Item, game string) {
	ignore := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(game)) {
		ignore[w] = true
	}
	terms := intel.KeyTerms(s.Title+" "+s.LoadoutName, ignore)
	if len(terms) == 0 {
		return
	}
	have := map[string]bool{}
	for _, e := range s.Evidence {
		have[e.URL] = true
	}
	added := map[string]int{}
	for _, it := range all {
		if have[it.URL] || (it.Kind != "video" && it.Kind != "community") {
			continue
		}
		lt := strings.ToLower(it.Title)
		hit := false
		for _, t := range terms {
			if strings.Contains(lt, t) {
				hit = true
				break
			}
		}
		k := "discussion"
		votes := it.Engagement
		if it.Kind == "video" {
			k, votes = "video", it.Views
		}
		if hit && added[k] < 2 {
			added[k]++
			have[it.URL] = true
			s.Evidence = append(s.Evidence, intel.Evidence{Kind: k, Text: it.Title, Source: it.Source, URL: it.URL, Votes: votes})
		}
	}
}

// pickEdge chooses the AFKed Edge, or nil when nothing is strong enough
// ("do not force an Edge").
func pickEdge(b Briefing, now time.Time) *Edge {
	best, bestScore := -1, 0.0
	for i, s := range b.Stories {
		switch s.Section {
		case intel.Meta, intel.Discoveries, intel.Guides, intel.Events, intel.Updates:
		default:
			continue
		}
		if isVideo(s) {
			continue
		}
		if s.Claim == intel.ClaimSpeculation || s.Claim == intel.ClaimDisputed {
			continue
		}
		if isLatestPatch(b, s) {
			continue // already the Latest Patch card: never show it twice (founder, 2026-12-10)
		}
		if s.Section == intel.Updates && !hasKind(s.Facts, "buff") {
			continue // a patch is only an Edge when it creates an opportunity
		}
		sc := s.Score + 12*float64(families(s.Evidence))
		if len(s.Loadout) > 0 {
			sc += 20 // actionable
		}
		if !s.Ends.IsZero() && s.Ends.Sub(now) < 72*time.Hour {
			sc += 15
		}
		strong := s.Confidence >= intel.Confirmed || families(s.Evidence) >= 2 || s.Engagement >= 1000 || len(s.Loadout) > 0 ||
			(s.Section == intel.Events && !s.Ends.IsZero())
		if strong && sc > bestScore {
			best, bestScore = i, sc
		}
	}
	if best < 0 || bestScore < 100 {
		return nil
	}
	s := b.Stories[best]
	e := &Edge{Index: best, Story: s, Headline: s.Title, What: s.Line(), Evidence: s.Evidence, Version: VersionOf(b)}
	// Why it matters: the evidence, in plain words.
	var why []string
	if n := families(s.Evidence); n >= 2 {
		why = append(why, fmt.Sprintf("Backed by %d independent kinds of source", n))
	}
	for _, f := range s.Facts {
		if c := intel.Quantify(f); c.Numeric && (f.Kind == "buff" || f.Kind == "nerf") {
			why = append(why, strings.Title(f.Kind)+"ed: "+c.Compact())
			e.Stats = append(e.Stats, [2]string{c.PctLabel(), c.Subject})
			break
		}
	}
	if s.Engagement >= 500 {
		why = append(why, fmt.Sprintf("▲ %d on %s", s.Engagement, s.Source))
		e.Stats = append(e.Stats, [2]string{"▲ " + compactN(s.Engagement), s.Source})
	}
	if len(why) == 0 && len(s.Value) > 0 {
		why = append(why, s.Value[0])
	}
	e.Why = strings.Join(why, " · ")
	// What to do.
	switch {
	case len(s.Loadout) > 0:
		e.Do = "Use this " + firstNonEmptyS(s.LoadoutName, "build") + " build next time you play"
	case s.Section == intel.Events && !s.Ends.IsZero():
		e.Do = "Claim it before " + s.Ends.Format("Mon Jan 2")
	case s.Section == intel.Events:
		e.Do = "Check it out this session"
	case s.Section == intel.Discoveries:
		e.Do = "Go find it this session"
	case s.Section == intel.Guides:
		e.Do = "Follow the method in the source"
	case s.Section == intel.Updates:
		e.Do = "Test the buffed changes this session"
	default:
		e.Do = "Try it in your next session"
	}
	e.Confidence = s.Claim.Label()
	if s.Confidence == intel.Official {
		e.Confidence = "OFFICIAL"
	}
	if len(s.Sources) > 1 {
		e.Confidence += fmt.Sprintf(" · %d sources", len(s.Sources))
	}
	switch {
	case !s.Ends.IsZero():
		e.Timing = s.EndsIn(now)
	case now.Sub(s.Published) < 72*time.Hour:
		e.Timing = "New for you"
	}
	if s.Views > 0 {
		e.Stats = append(e.Stats, [2]string{compactN(s.Views), "views"})
	}
	if len(e.Stats) > 3 {
		e.Stats = e.Stats[:3]
	}
	return e
}

func hasKind(fs []intel.Fact, k string) bool {
	for _, f := range fs {
		if f.Kind == k {
			return true
		}
	}
	return false
}

func compactN(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 10_000:
		return fmt.Sprintf("%.0fk", float64(n)/1e3)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprintf("%d", n)
}

func firstNonEmptyS(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// opportunities: things to claim, try, farm or explore (v3 §4), ranked by
// benefit, time sensitivity, novelty and reliability.
func opportunities(b Briefing, now time.Time) []Opportunity {
	var out []Opportunity
	type cand struct {
		o  Opportunity
		sc float64
	}
	var cs []cand
	for i, s := range b.Stories {
		var o Opportunity
		if intel.IsBrokenTitle(s.Title) {
			continue // patched out / no longer works: a warning, not an opportunity
		}
		if reFuturePatch.MatchString(s.Title) || Importance(s) == ImportanceAside {
			continue // nothing to try before it's live; asides aren't moves (founder review 2026-12-12)
		}
		if reNewsHeadline.MatchString(s.Title) {
			continue // a report about the game, not something to do (B49, v0.90: "Join Fortnite Shatters Records…", Apex "Join … Trailer")
		}
		switch {
		case s.Section == intel.Events && !s.Official && s.Confidence < intel.Official && (s.Ends.IsZero() || reCodesPost.MatchString(s.Title)):
			// A press headline about an event isn't a move without its end
			// date, and a "codes" article isn't one either (PQ-04,
			// 2026-12-14: "Join Fortnite Shatters Records…", "Claim Dont Get
			// Tagged codes").
			continue
		case s.Section == intel.Events && (intel.IsClaimable(s.Title+" "+strings.Join(s.Highlights, " ")) || !s.Ends.IsZero()):
			// Only something a player can actually claim or join before a
			// deadline (founder, 2026-12-10: "why should this be my next move?").
			o = Opportunity{Kind: "Claim", Text: s.Title, Ends: s.Ends}
		case s.Section == intel.Meta && (len(s.Loadout) > 0 || intel.IsRising(s.Title)):
			o = Opportunity{Kind: "Try", Text: s.Line()}
		case (s.Section == intel.Guides || s.Section == intel.Discoveries) && intel.IsFarm(s.Title):
			o = Opportunity{Kind: "Farm", Text: s.Title}
		case s.Section == intel.Discoveries:
			o = Opportunity{Kind: "Explore", Text: s.Title}
		default:
			continue
		}
		o.Source, o.Index = attribution(s), i
		if len(s.Value) > 0 {
			o.Why = s.Value[0]
		}
		sc := s.Score + float64(s.Confidence)*4
		if !o.Ends.IsZero() && o.Ends.Sub(now) < 72*time.Hour {
			sc += 25
		}
		cs = append(cs, cand{o, sc})
	}
	// Buffs in the latest patch are opportunities too.
	if p := b.LatestPatch; p != nil {
		for _, c := range intel.Summarize(p.Facts).Biggest {
			if c.Kind == "buff" && c.Subject != "" && !intel.GenericStat(c.Subject) {
				cs = append(cs, cand{Opportunity{Kind: "Try", Text: "▲ " + c.Compact(), Why: "Changed in " + firstNonEmptyS(VersionOf(b), "the latest patch"), Source: p.Source, Index: -1}, 70})
			}
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].sc > cs[j].sc })
	for _, c := range cs {
		if len(out) == 5 {
			break
		}
		out = append(out, c.o)
	}
	return out
}

// warnings: Don't Waste Your Time (v3 §5) — nerfs, outdated guides,
// ended rewards, things reported broken, known issues.
func warnings(b Briefing, in Input, now time.Time) []Warning {
	var out []Warning
	add := func(w Warning) {
		if len(out) < 4 {
			out = append(out, w)
		}
	}
	ver := firstNonEmptyS(VersionOf(b), "the latest patch")
	var nerfed []string
	if p := b.LatestPatch; p != nil {
		n := 0
		for _, c := range intel.Summarize(p.Facts).Biggest {
			if c.Kind == "nerf" && c.Subject != "" && n < 2 {
				n++
				nerfed = append(nerfed, strings.ToLower(c.Subject))
				add(Warning{Text: "▼ " + c.Compact(), Why: "Builds that rely on it got weaker in " + ver, Source: p.Source, Index: -1})
			}
		}
		// Guides and builds written before the patch that mention what it nerfed.
		refs := append(append([]Story{}, b.Library[intel.Meta]...), b.Library[intel.Guides]...)
		base := len(b.Stories)
		for i, s := range b.Stories {
			if s.Earlier && (s.Section == intel.Meta || s.Section == intel.Guides) {
				refs = append(refs, s)
				_ = i
			}
		}
		for k, s := range refs {
			if !s.Published.Before(p.Published) {
				continue
			}
			lt := strings.ToLower(s.Title)
			for _, sub := range nerfed {
				for _, w := range strings.Fields(sub) {
					if len(w) >= 5 && strings.Contains(lt, w) {
						idx := base + k
						if k >= len(b.Library[intel.Meta])+len(b.Library[intel.Guides]) {
							idx = -2 // an Earlier story: shown in the briefing already
						}
						add(Warning{Text: "Possibly outdated: " + s.Title, Why: "Published before " + ver + ", which changed " + sub, Source: s.Source, Index: idx})
						goto next
					}
				}
			}
		next:
		}
	}
	brokenSeen := map[string]bool{}
	for i, s := range b.Stories {
		if intel.IsBrokenTitle(s.Title) && s.Section != intel.Viral {
			brokenSeen[s.Title] = true
			add(Warning{Text: s.Title, Why: "Reported as no longer working", Source: attribution(s), Index: i})
		}
	}
	for _, it := range recentItems(in, 14) {
		if intel.IsBrokenTitle(it.Title) && !brokenSeen[it.Title] && it.Kind != "video" {
			brokenSeen[it.Title] = true
			add(Warning{Text: it.Title, Why: "Reported as no longer working", Source: it.Source, Index: -2})
		}
	}
	for i, s := range b.Stories {
		if s.Section == intel.Health {
			add(Warning{Text: s.Title, Why: "Known issue right now", Source: attribution(s), Index: i})
		}
	}
	// Rewards that ended in the last two days: don't go looking for them.
	// Older ones are just gone (PQ-12, 2026-12-14: FH5's "Ended Dec 10"
	// still took a catch-up slot on Dec 14).
	seen := map[string]bool{}
	for _, it := range recentItems(in, 21) {
		if intel.Classify(it) != intel.Events || seen[strings.ToLower(it.Title)] {
			continue
		}
		if end := intel.EndDate(it, now); !end.IsZero() && end.Before(now) && now.Sub(end) < 48*time.Hour {
			seen[strings.ToLower(it.Title)] = true
			add(Warning{Text: "Ended " + DayLabel(end, now) + ": " + it.Title, Why: "No longer available: don't go looking for it", Source: it.Source, Index: -2})
		}
	}
	return out
}

func recentItems(in Input, days int) []sources.Item {
	var out []sources.Item
	for _, it := range in.Items {
		if it.Published.After(in.Now.AddDate(0, 0, -days)) {
			out = append(out, it)
		}
	}
	return out
}

// mergeRelated combines stories about the same subject (shared key term)
// within Meta, Get Ahead and Discoveries into one card (Collective
// Intelligence, v3 §3). The actionable report (a real loadout) leads; the
// others become evidence; nothing is dropped from the evidence trail.
func mergeRelated(stories []Story, game string) []Story {
	ignore := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(game)) {
		ignore[w] = true
	}
	mergeable := func(s Story) bool {
		return s.Section == intel.Meta || s.Section == intel.Guides || s.Section == intel.Discoveries
	}
	terms := make([][]string, len(stories))
	for i, s := range stories {
		terms[i] = intel.KeyTerms(s.Title+" "+s.LoadoutName, ignore)
	}
	gone := make([]bool, len(stories))
	for i := range stories {
		if gone[i] || !mergeable(stories[i]) {
			continue
		}
		for j := i + 1; j < len(stories); j++ {
			if gone[j] || !mergeable(stories[j]) || !shareTerm(terms[i], terms[j]) {
				continue
			}
			a, b := stories[i], stories[j]
			lead, other := a, b
			if len(b.Loadout) > 0 && len(a.Loadout) == 0 {
				lead, other = b, a
			}
			m := lead
			if other.Score > m.Score {
				m.Score = other.Score
			}
			if other.Engagement > m.Engagement {
				m.Engagement, m.Comments = other.Engagement, other.Comments
			}
			m.Evidence = append(append([]intel.Evidence{}, lead.Evidence...), other.Evidence...)
			m.MemberIDs = append(append([]string{}, lead.MemberIDs...), other.MemberIDs...)
			m.Sources = uniq(append(append([]string{}, lead.Sources...), other.Sources...))
			m.TLDR = append(append([]string{}, lead.TLDR...), other.TLDR...)
			if m.TLDRVotes < other.TLDRVotes {
				m.TLDRVotes = other.TLDRVotes
			}
			m.Facts = append(append([]intel.Fact{}, lead.Facts...), other.Facts...)
			if len(m.Sources) >= 2 && m.Confidence < intel.Confirmed {
				m.Confidence = intel.Confirmed
			}
			stories[i] = m
			terms[i] = append(terms[i], terms[j]...)
			gone[j] = true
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

func shareTerm(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// PatchTLDR: the big changes of a patch in a few lines (founder: patch
// notes always get a TL;DR). Built only from the patch's own lines.
func PatchTLDR(p *Story) []string {
	if p == nil {
		return nil
	}
	sum := intel.Summarize(p.Facts)
	var out []string
	var parts []string
	if sum.Buffs > 0 {
		parts = append(parts, fmt.Sprintf("%d buff%s", sum.Buffs, sfx(sum.Buffs)))
	}
	if sum.Nerfs > 0 {
		parts = append(parts, fmt.Sprintf("%d nerf%s", sum.Nerfs, sfx(sum.Nerfs)))
	}
	if n := sum.Other; n > 0 {
		parts = append(parts, fmt.Sprintf("%d other change%s", n, sfx(n)))
	}
	if sum.Fixes > 0 {
		parts = append(parts, fmt.Sprintf("%d fix%s", sum.Fixes, map[bool]string{true: "es", false: ""}[sum.Fixes != 1]))
	}
	if len(parts) > 0 {
		out = append(out, strings.Join(parts, " · "))
	}
	added := 0
	for _, c := range sum.Biggest {
		if added == 3 {
			break
		}
		if !GoodSubject(c.Subject) {
			continue // "Wall Damage 140 → 120": names nothing (audit P0-5)
		}
		mark := "▲"
		if c.Kind == "nerf" {
			mark = "▼"
		}
		out = append(out, mark+" "+c.Compact())
		added++
	}
	// No sized balance changes: the most consequential listed changes.
	for _, f := range p.Facts {
		if added == 3 {
			break
		}
		if f.Kind == "buff" || f.Kind == "nerf" || f.Kind == "change" {
			dup := false
			for _, o := range out {
				if strings.Contains(o, f.Text) {
					dup = true
				}
			}
			if !dup && len(sum.Biggest) == 0 && !weakLine(f.Text) {
				out = append(out, f.Text)
				added++
			}
		}
	}
	if added == 0 && sum.Fixes > 0 {
		for _, f := range p.Facts {
			if f.Kind == "fix" && !weakLine(f.Text) {
				out = append(out, "Mostly fixes, e.g. "+strings.TrimSuffix(f.Text, "."))
				break
			}
		}
	}
	if len(out) == 0 && p.Summary != "" && !weakLine(p.Summary) {
		out = append(out, p.Summary)
	}
	return out
}

func sfx(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// weakLine: boilerplate that says nothing about what changed ("Read the full
// announcement here.", "In addition, we've addressed the following
// issues"). Never shown as a patch takeaway (founder: no junk).
func weakLine(s string) bool {
	l := strings.ToLower(strings.TrimSpace(s))
	if len([]rune(l)) < 12 || strings.HasSuffix(l, ":") {
		return true
	}
	for _, p := range []string{"read the full", "click here", "full announcement", "read more", "the following", "in addition,", "we want to", "we wanted to", "or, if you", "here.", "check out", "stay tuned", "see you", "thank you", "thanks for"} {
		if strings.Contains(l, p) {
			return true
		}
	}
	return false
}

// isLatestPatch reports whether s is the patch the Latest Patch card shows,
// or an older patch it supersedes.
func isLatestPatch(b Briefing, s Story) bool {
	p := b.LatestPatch
	if p == nil {
		return false
	}
	if (s.URL != "" && s.URL == p.URL) || strings.EqualFold(strings.TrimSpace(s.Title), strings.TrimSpace(p.Title)) {
		return true
	}
	// An older patch's notes are superseded by the Latest Patch card.
	return s.Category == sources.CatPatch && s.Published.Before(p.Published)
}

// reCodesPost: a "codes" article (lists of redeem codes for experiences).
var reCodesPost = regexp.MustCompile(`(?i)\bcodes?\b`)

// reNewsHeadline: reporting, not an action ("Shatters Records", "Trailer",
// "Revealed", "Everything we know").
var reNewsHeadline = regexp.MustCompile(`(?i)\b(shatters?|breaks?|smashes|sets?) (\w+ )?records?\b|\b(trailer|teaser|cinematic|revealed|announced|leaks?|leaked|everything (we know|you need to know)|explained|reportedly|rumou?rs?|review|reacts?|players (are|react)|fans (are|react)|record-breaking)\b`)
