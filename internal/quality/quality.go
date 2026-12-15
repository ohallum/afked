// Package quality is AFKed's briefing quality gate (founder, 2026-12-15:
// "build a system that writes good briefings for any game, any patch, any
// day"). Each rule is one of docs/LEARNED_RULES.md's general rules, checked
// on every game's real briefing, not only the games a tester reported.
// cmd/qualitygate runs it on every catalog game before a release.
package quality

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/layout"
	"afked/internal/sources"
)

// Rule IDs match docs/LEARNED_RULES.md.
const (
	RCardGameplay = "R1.card-gameplay" // card rows are balance/content only
	RMoveGameplay = "R1.move-gameplay" // Next Move cites a gameplay item
	RMoveVerb     = "R1.move-verb"     // Next Move starts with an action verb
	RMetaEmpty    = "R2.meta-coverage" // Meta has items or a labelled fallback
	RCardNumber   = "R3.card-unit-number"
	RHeading      = "R3.heading-as-change"
	RCountRows    = "R4.count-without-rows"
	RExpired      = "R4.expired-event"
	RLatestPatch  = "R4.latest-patch"
	RWrongGame    = "R5.wrong-game"
	RCardCopies   = "R6.card-copies-tab"
	RDupSentence  = "R6.duplicate-sentence"
)

// Rules lists every rule with what it means (report headings).
var Rules = []struct{ ID, What string }{
	{RCardGameplay, "30-second card rows are gameplay (balance or content), never trailers, store, events, esports, videos or news"},
	{RMoveGameplay, "every Next Move comes from a gameplay item"},
	{RMoveVerb, "every Next Move starts with an action verb"},
	{RMetaEmpty, "the game has a Meta tab, or says why not"},
	{RCardNumber, "every card row about a change names it with a number"},
	{RHeading, "no section heading (Old/New, Dev Comment, Table of contents) is shown as a change"},
	{RCountRows, `a header that says "N new" has Catch Up rows`},
	{RExpired, "no event that has already happened is shown as upcoming"},
	{RLatestPatch, "the latest patch is the newest patch-typed story"},
	{RWrongGame, "no story is about a sibling game or another edition"},
	{RCardCopies, "the card never repeats a line from another tab word for word"},
	{RDupSentence, "no sentence appears twice on one screen"},
}

// Finding is one rule broken on one game.
type Finding struct {
	Rule   string `json:"rule"`
	Game   string `json:"game"`
	Detail string `json:"detail"`
}

// Result is one game's check.
type Result struct {
	Key      string    `json:"key"`
	Name     string    `json:"name"`
	Stories  int       `json:"stories"`
	Card     []string  `json:"card"`
	Moves    []string  `json:"moves"`
	Tabs     []string  `json:"tabs"`
	Findings []Finding `json:"findings"`
}

// Check runs every rule on one game's briefing.
func Check(cat *catalog.Catalog, key string, b briefing.Briefing, now time.Time) Result {
	r := Result{Key: key, Name: b.GameName, Stories: len(b.Stories)}
	add := func(rule, f string, a ...any) {
		r.Findings = append(r.Findings, Finding{Rule: rule, Game: key, Detail: fmt.Sprintf(f, a...)})
	}
	story := func(i int) (briefing.Story, bool) {
		if i == briefing.PatchIndex {
			if b.LatestPatch != nil {
				return *b.LatestPatch, true
			}
			return briefing.Story{}, false
		}
		if i >= 0 && i < len(b.Stories) {
			return b.Stories[i], true
		}
		return briefing.Story{}, false
	}
	plan := briefing.Compose(b, now)

	// R1, R3, R4 on the card.
	for _, row := range plan.CatchUp {
		line := strings.TrimSpace(row.Text)
		r.Card = append(r.Card, line)
		s, ok := story(row.Index)
		if !ok {
			continue // a row AFKed wrote from data (a module), not from a story
		}
		if !briefing.Gameplay(s) { // the app's own rule, not a stricter copy
			add(RCardGameplay, "%s row from a %s item: %q", row.Kind, intel.TypeOf(s.Item), clip(s.Title))
		}
		if intel.TypeOf(s.Item) == intel.TypeBalance && !reNumber.MatchString(line+" "+strings.Join(row.Detail, " ")) {
			add(RCardNumber, "%q", clip(line))
		}
	}
	for _, mv := range plan.NextMove {
		text := strings.TrimSpace(strings.TrimSpace(mv.Verb + " " + mv.Text))
		r.Moves = append(r.Moves, text)
		if !reVerb.MatchString(text) {
			add(RMoveVerb, "%q", clip(text))
		}
		if s, ok := story(mv.Index); ok {
			if !briefing.Gameplay(s) {
				add(RMoveGameplay, "from a %s item: %q", intel.TypeOf(s.Item), clip(s.Title))
			}
		}
	}

	// R4: the latest patch is the newest balance-typed story.
	if b.LatestPatch != nil {
		for _, s := range b.Stories {
			if intel.TypeOf(s.Item) == intel.TypeBalance && s.Published.Sub(b.LatestPatch.Published) > 36*time.Hour {
				add(RLatestPatch, "latest is %q (%s) but %q (%s) is newer", clip(b.LatestPatch.Title), day(b.LatestPatch.Published), clip(s.Title), day(s.Published))
				break
			}
		}
	}

	// R5: stories about a sibling or another edition: the first game a
	// headline names is its subject; a headline that names no game is
	// about what its body (summary start + highlights) names.
	if g := cat.LookupKey(cat.Canonical(key)); g != nil {
		own, other := sources.GameTermsForKey(cat, g, key)
		var sib, mine []string
		for _, o := range other {
			switch {
			case strings.HasPrefix(o, sources.SiblingMark):
				sib = append(sib, strings.TrimPrefix(o, sources.SiblingMark))
			case strings.HasPrefix(o, sources.OwnMark):
				mine = append(mine, strings.TrimPrefix(o, sources.OwnMark))
			}
		}
		mine = append(mine, own...)
		for _, s := range b.Stories {
			if n := leadSibling(s.Title, sib, mine); n != "" {
				add(RWrongGame, "%q is about %q", clip(s.Title), n)
				continue
			}
			if leadSibling(s.Title, mine, nil) == "" { // the headline names no game of ours
				body := first(s.Summary, 300) + " " + strings.Join(s.Highlights, " ")
				if n := namedSibling(body, sib, mine); n != "" {
					add(RWrongGame, "%q: its text is about %q", clip(s.Title), n)
				}
			}
		}
	}

	// Screens: tabs, header counts, Meta, duplicates.
	screens := layout.Render(b, now)
	var shown strings.Builder // everything on every screen
	for _, sc := range screens {
		shown.WriteString(strings.Join(sc.Content, " ") + "\n")
		for _, l := range sc.Content {
			if reHeading.MatchString(l) {
				add(RHeading, "%s: %q", sc.Tab.Label, clip(l))
			}
		}
	}
	all := strings.ToLower(strings.Join(strings.Fields(shown.String()), " "))
	for _, s := range b.Stories {
		if briefing.EventPassed(s, now) && len(s.Title) > 12 && strings.Contains(all, strings.ToLower(strings.Join(strings.Fields(first(s.Title, 40)), " "))) {
			add(RExpired, "shown: %q (%s)", clip(s.Title), day(s.Published))
		}
	}
	hasMeta := false
	var tabLines []string // lines of the tabs other than Catch Up
	for _, sc := range screens {
		r.Tabs = append(r.Tabs, sc.Tab.Label)
		if sc.Tab.Label == "Meta" {
			hasMeta = !reMetaEmpty.MatchString(strings.Join(sc.Content, " "))
		}
		if sc.Tab.ID != 0 {
			tabLines = append(tabLines, sc.Content...)
		}
		for _, d := range dupSentences(sc.Content) {
			add(RDupSentence, "%s: %q", sc.Tab.Label, clip(d))
		}
		if sc.Tab.ID == 0 {
			for _, h := range sc.Header {
				if m := reNewCount.FindStringSubmatch(h); m != nil && m[1] != "0" && len(plan.CatchUp) == 0 && !strings.Contains(strings.Join(sc.Content, " "), layout.NoGameplayLine) {
					add(RCountRows, "header %q, no Catch Up rows", h)
				}
			}
		}
	}
	if !hasMeta && len(b.Stories) > 0 {
		add(RMetaEmpty, "Meta is empty (%d stories)", len(b.Stories))
	}
	for _, c := range r.Card {
		for _, l := range tabLines {
			if overlap(c, l) > 0.8 && len(tokens(c)) >= 5 {
				add(RCardCopies, "%q ≈ %q", clip(c), clip(l))
				break
			}
		}
	}
	sort.SliceStable(r.Findings, func(i, j int) bool { return r.Findings[i].Rule < r.Findings[j].Rule })
	return r
}

// leadSibling returns the sibling a headline names first, before (or
// without) this game ("" if it names this game first, or none).
func leadSibling(title string, sib, own []string) string {
	// Mark the siblings in place (longest first), then compare positions in
	// the same text.
	marked := title
	ps := append([]string(nil), sib...)
	sort.SliceStable(ps, func(i, j int) bool { return len(ps[i]) > len(ps[j]) })
	first, name := -1, ""
	for _, x := range ps {
		if i := wordAt(title, x); i >= 0 && (first < 0 || i < first) {
			name = x
			first = i
		}
		marked = replaceWithMark(marked, x)
	}
	if name == "" {
		return ""
	}
	sibAt := strings.Index(marked, "\x00")
	for _, o := range own {
		if i := wordAt(marked, o); i >= 0 && i < sibAt {
			return ""
		}
	}
	return name
}

func replaceWithMark(text, w string) string {
	if w == "" {
		return text
	}
	re, err := regexp.Compile(`(?i)` + regexp.QuoteMeta(w))
	if err != nil {
		return text
	}
	return re.ReplaceAllString(text, " \x00 ")
}

func wordAt(text, w string) int {
	if w == "" {
		return -1
	}
	re, err := regexp.Compile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(w) + `($|[^\pL\pN])`)
	if err != nil {
		return -1
	}
	if m := re.FindStringIndex(text); m != nil {
		return m[0]
	}
	return -1
}

// namedSibling returns the sibling the text names when it doesn't name this
// game too ("" otherwise).
func namedSibling(text string, sib, own []string) string {
	stripped := text
	for _, s := range sib { // "Slay the Spire 2" contains "Slay the Spire"
		stripped = replaceWord(stripped, s)
	}
	for _, s := range sib {
		if s == "" || !hasWord(text, s) {
			continue
		}
		for _, o := range own {
			if o != "" && hasWord(stripped, o) {
				return ""
			}
		}
		return s
	}
	return ""
}

func hasWord(text, w string) bool {
	re, err := regexp.Compile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(w) + `($|[^\pL\pN])`)
	return err == nil && re.MatchString(text)
}

func replaceWord(text, w string) string {
	if w == "" {
		return text
	}
	re, err := regexp.Compile(`(?i)` + regexp.QuoteMeta(w))
	if err != nil {
		return text
	}
	return re.ReplaceAllString(text, " ")
}

// dupSentences: sentences of 6+ words that appear twice on one screen.
func dupSentences(lines []string) []string {
	seen := map[string]int{}
	var out []string
	for _, s := range reSentence.Split(strings.Join(lines, " "), -1) {
		s = strings.TrimSpace(s)
		k := strings.ToLower(strings.Join(tokens(s), " "))
		if len(tokens(s)) < 6 {
			continue
		}
		seen[k]++
		if seen[k] == 2 {
			out = append(out, s)
		}
	}
	return out
}

func tokens(s string) []string { return reToken.FindAllString(strings.ToLower(s), -1) }

// overlap: share of a's tokens found, in order-free fashion, in b.
func overlap(a, b string) float64 {
	ta, tb := tokens(a), tokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	in := map[string]int{}
	for _, t := range tb {
		in[t]++
	}
	n := 0
	for _, t := range ta {
		if in[t] > 0 {
			in[t]--
			n++
		}
	}
	return float64(n) / float64(len(ta))
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 90 {
		return string(r[:89]) + "…"
	}
	return s
}

func first(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func day(t time.Time) string { return t.Format("Jan 2") }

var (
	reNumber    = regexp.MustCompile(`\d`)
	reVerb      = regexp.MustCompile(`(?i)^(play|try|claim|grab|farm|run|queue|test|build|pick|switch|swap|craft|level|unlock|complete|finish|redeem|use|equip|learn|practice|check|update|reroll|respec|join|spend|save|buy|collect|watch|read|plan|prepare|push|climb|hunt|explore|clear|ban|counter|abuse|avoid|skip|stack|level|re-?run|go|get|take|start|open|visit|attempt|beat|catch)\b`)
	reHeading   = regexp.MustCompile(`(?i)(^|[:▲▼•·◇+,]\s*)(dev(eloper)? comments?|designer'?s? notes?)\s*:|\b(minion|card|hero|battlegrounds|weapon|agent|champion|legend) updates:\s*(old|new|dev comment)\b|\bremoved:\s*dev comment\b|\btable of contents\b|\bread the full (announcement|patch notes) here\b|^(buff|nerf|change)s?:\s*(table of contents|read the full)`)
	reMetaEmpty = regexp.MustCompile(`(?i)\bno meta content\b`)
	reNewCount  = regexp.MustCompile(`(?i)\b(\d+) new (stor(y|ies)|updates?|things?)\b`)
	reSentence  = regexp.MustCompile(`[.!?]\s+|\n`)
	reToken     = regexp.MustCompile(`[\pL\pN]+`)
)
