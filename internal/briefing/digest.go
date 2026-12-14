package briefing

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Digest is the in-app reading experience for one story (In-App Content
// Consumption Mandate, 2026-12-07): the intelligence itself, condensed by
// AFKed, so the player understands it without leaving. Text rule: AFKed's
// own condensation is unlimited; verbatim source text is at most
// MaxQuotesPerSource sentences of at most MaxQuoteChars each, attributed.
type Digest struct {
	Headline  string        // states the finding
	Section   intel.Section // where it belongs
	Kind      string        // article | patch | video | discussion
	Claim     intel.Claim
	Published time.Time
	KeyPoints []DigestPoint // AFKed's condensation (facts, numbers, timing)
	Quotes    []Quote       // short verbatim lines, attributed
	Why       string        // why it matters
	Do        string        // what the player can do with it
	Disputed  []string      // disagreements between sources
	Sources   []Attribution // every source that reported it, most trusted first
	ReadMins  int           // estimated reading time of this digest
	Limited   bool          // only a headline/excerpt was available
	LimitNote string
	Video     *VideoInfo // for videos: creator, views, length of watch
	Original  Attribution
}

// DigestPoint is one condensed point; Kind is a fact kind (buff, nerf,
// fix, visual, deadline...) or "point".
type DigestPoint struct {
	Kind string
	Text string
}

// Quote is a short verbatim line from a source.
type Quote struct {
	Text   string
	Source string
}

// Attribution names a source and links to it.
type Attribution struct {
	Name string
	URL  string
	Role string // official | press | video | community
	When time.Time
}

// VideoInfo describes a video without leaving AFKed.
type VideoInfo struct {
	Creator    string
	ChannelURL string
	Views      int
}

const (
	MaxQuotesPerSource = 3
	MaxQuoteChars      = 200
)

var reSentence = regexp.MustCompile(`[^.!?]+[.!?]+`)

// sentences splits a summary without breaking "Vol. 24", "1. 0" (a
// version split by the feed) or "vs." (founder review 2026-12-12: the
// reader quoted "Guangguang and Zhiyong are back for Dev Vision Vol.").
func sentences(s string) []string {
	parts := reSentence.FindAllString(s, -1)
	var out []string
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		for i+1 < len(parts) && joinsNext(p, parts[i+1]) {
			i++
			p += parts[i]
		}
		out = append(out, p)
	}
	return out
}

var (
	reAbbrevEnd = regexp.MustCompile(`(?i)\b(vol|no|vs|v|mr|mrs|ms|dr|st|ft|pt|ch|ep|lvl|approx|e\.g|i\.e|etc)\.$`)
	reDigitEnd  = regexp.MustCompile(`\d\.$`)
	reDigitHead = regexp.MustCompile(`^\s*\d`)
)

func joinsNext(p, next string) bool {
	if next != "" && next[0] != ' ' && next[0] != '\n' {
		return true // "Battle.net", "v1.2": a dot inside a word
	}
	p = strings.TrimSpace(p)
	return reAbbrevEnd.MatchString(p) || reInitialEnd.MatchString(p) || (reDigitEnd.MatchString(p) && reDigitHead.MatchString(next))
}

// reGreeting: a greeting or a slogan, not a point.
var reGreeting = regexp.MustCompile(`(?i)^((hello|hi|hey|greetings|dear|good (morning|evening|afternoon))\b|welcome (to|back)\b[^.!?]{0,30}[.!?]$)`)

// reInitialEnd: a lone capital initial ("E. Honda", "J. Allen Brack") is
// a name, not a sentence end (audit 2026-12-14: "New Outfits for Ed, Lily,
// and E.").
var reInitialEnd = regexp.MustCompile(`(^|[\s(])[A-Z]\.$`)

// keyPointOK: a reader line must say something on its own (rule 29: the
// catch-up's rules apply to every surface).
func keyPointOK(text string) bool {
	t := strings.TrimSpace(text)
	return len([]rune(t)) >= 8 && !intel.JunkLine(t) && !reLinkTitle.MatchString(t) && !reBrokenText.MatchString(t) && !reReaderFiller.MatchString(t)
}

// reReaderFiller: an article's signposting, not information.
var reReaderFiller = regexp.MustCompile(`(?i)^((first|now|so),? )?let[’']s\b|^here[’']s (how|what|everything|a look)\b|^read on\b|^we look forward\b|^without further ado\b|^(check out|take a look at) (the|our) (full|complete) list\b`)

// quoteOK: a verbatim line is quoted whole and isn't the headline again.
func quoteOK(text, headline string) bool {
	if strings.HasSuffix(text, "…") || strings.HasSuffix(text, "...") {
		return false // never a cut-off quote: verbatim means the whole sentence
	}
	h := strings.ToLower(strings.TrimSpace(headline))
	t := strings.ToLower(strings.Trim(strings.TrimSpace(text), ".!"))
	return h == "" || (!strings.Contains(t, h) && !strings.Contains(h, t))
}

var (
	// reLinkTitle: a bare title of another post ("VALORANT Patch Notes
	// 13.11") lifted from a page's link list, not a change.
	reLinkTitle = regexp.MustCompile(`(?i)^[\w:'’ ]{0,30}\b(patch notes|hotfix(es)?|update notes|game updates?)\b[\s\d.:T-]*$`)
	// reBrokenText: extraction debris ("PoE 2 [. ]").
	reBrokenText = regexp.MustCompile(`\[\s*[.…]?\s*\]|\(\s*\)`)
)

// olderKeys: the changes earlier stories in this briefing already said,
// so a cumulative hotfix post doesn't repeat the previous days (founder
// 2026-12-12: "doesnt say things multiple times… across all the platform").
func olderKeys(b Briefing, s Story, ign map[string]bool) [][]string {
	var out [][]string
	official := s.Official || s.Confidence >= intel.Official
	for _, o := range b.Stories {
		if o.URL == s.URL || !o.Published.Before(s.Published) {
			continue
		}
		// An official patch or hotfix says its own changes even when a
		// preview reported them first (founder, 2026-12-12: the Dec 11
		// hotfixes card lost Lacerate to an earlier article).
		if official && !(o.Official || o.Confidence >= intel.Official) {
			continue
		}
		for _, f := range o.Facts {
			if isChangeFact(f) {
				out = append(out, changeKey(f.Text, ign))
			}
		}
		for _, h := range o.Highlights {
			out = append(out, changeKey(h, ign))
		}
	}
	return out
}

// DigestFor builds the reader for a story. It works from what AFKed has
// already fetched and cached, so it is instant and works offline.
func DigestFor(b Briefing, s Story, now time.Time) Digest {
	d := Digest{Headline: s.Title, Section: s.Section, Claim: s.Claim, Published: s.Published, Kind: "article"}
	switch {
	case s.Category == sources.CatVideo || s.Kind == "video":
		d.Kind = "video"
	case s.Category == sources.CatPatch || len(s.Facts) >= 3:
		d.Kind = "patch"
	case s.Kind == "community":
		d.Kind = "discussion"
	}
	if e := b.Edge; e != nil && e.Story.ID == s.ID {
		if e.Headline != "" {
			d.Headline = e.Headline
		}
		// Only concrete reasons (a sized change, real engagement); never
		// AFKed's internal ranking labels ("You'd have searched for this").
		internal := map[string]bool{}
		for _, v := range s.Value {
			internal[v] = true
		}
		var parts []string
		for _, p := range strings.Split(e.Why, " · ") {
			if p != "" && !internal[p] && !strings.HasPrefix(p, "Backed by") {
				parts = append(parts, p)
			}
		}
		d.Why = strings.Join(parts, " · ")
		if specificDo(e.Do) {
			d.Do = e.Do
		}
	}

	// AFKed's condensation: concrete changes first, with their sizes.
	var factKeysOlder [][]string
	// The headline's own changes lead its reader, even when said elsewhere.
	s.Facts = append(append([]intel.Fact{}, s.Echo...), s.Facts...)
	if len(s.Facts) > 0 {
		sum := intel.Summarize(s.Facts)
		// Counts only for patch notes: "2 fixes" on an article that lists
		// none read as noise (founder review 2026-12-12).
		if c := countsLine(sum); c != "" && s.Category == sources.CatPatch && len(s.Facts) >= 3 {
			d.KeyPoints = append(d.KeyPoints, DigestPoint{"point", c})
		}
		seen := map[string]bool{}
		ign := nameWords(b.GameName)
		older := olderKeys(b, s, ign)
		// Drop what an earlier story already said, unless that would
		// leave this story with nothing of its own.
		said := func(text string) bool {
			if headlineFact(s.Title, text, ign) {
				return false // the headline's own news always stays on its card
			}
			k := changeKey(text, ign)
			return len(k) >= 2 && matchesAny(k, older)
		}
		fresh := 0
		for _, f := range s.Facts {
			if isChangeFact(f) && !said(f.Text) {
				fresh++
			}
		}
		skip := func(f intel.Fact) bool { return fresh > 0 && isChangeFact(f) && said(f.Text) }
		add := func(kind, text string) {
			text = intel.StripSectionLabel(strings.TrimSpace(text))
			if t, ok := Sanitize(text); ok {
				text = t
			} else {
				return
			}
			if keyPointOK(text) && !seen[strings.ToLower(text)] {
				seen[strings.ToLower(text)] = true
				d.KeyPoints = append(d.KeyPoints, DigestPoint{kind, text})
			}
		}
		for _, c := range sum.Biggest {
			if skip(intel.Fact{Kind: c.Kind, Text: c.Text}) {
				seen[c.Text] = true
				continue
			}
			add(c.Kind, c.Compact())
			seen[c.Text] = true
		}
		for _, f := range s.Facts {
			if seen[f.Text] || f.Kind == "fix" || skip(f) {
				seen[f.Text] = true
				continue
			}
			add(f.Kind, intel.Quantify(f).Compact())
			seen[f.Text] = true
		}
		factKeysOlder = older
	}
	// What the headline is about leads (founder, 2026-12-12: a card's lines
	// must be about its headline, not another patch's changes).
	if len(d.KeyPoints) > 1 {
		ign := nameWords(b.GameName)
		var head, rest []DigestPoint
		for _, k := range d.KeyPoints {
			if k.Kind != "point" && headlineFact(s.Title, k.Text, ign) {
				head = append(head, k)
			} else {
				rest = append(rest, k)
			}
		}
		if len(head) > 0 {
			var pts []DigestPoint
			for _, k := range rest {
				if k.Kind == "point" {
					pts = append(pts, k)
				}
			}
			for _, k := range rest {
				if k.Kind != "point" {
					head = append(head, k)
				}
			}
			d.KeyPoints = append(pts, head...)
		}
	}
	if !s.Ends.IsZero() && s.Ends.After(now) {
		d.KeyPoints = append(d.KeyPoints, DigestPoint{"deadline", s.EndsIn(now) + " (" + s.Ends.Format("Jan 2") + ")"})
	}
	if n := len(s.Sources); n > 1 {
		d.KeyPoints = append(d.KeyPoints, DigestPoint{"point", fmt.Sprintf("Reported by %d sources: %s", n, strings.Join(s.Sources, ", "))})
	}

	// Short verbatim lines, attributed, capped per source.
	perSource := map[string]int{}
	norm := func(x string) string { return strings.ToLower(strings.Trim(strings.TrimSpace(x), ".!")) }
	factText := map[string]bool{}
	for _, f := range s.Facts {
		factText[norm(f.Text)] = true
	}
	ign := nameWords(b.GameName)
	if factKeysOlder == nil {
		factKeysOlder = olderKeys(b, s, ign)
	}
	var factKeys [][]string
	for _, f := range s.Facts {
		if isChangeFact(f) {
			factKeys = append(factKeys, changeKey(f.Text, ign))
		}
	}
	addQuote := func(text, src string) {
		text = strings.TrimSpace(intel.StripSectionLabel(text))
		if t, ok := Sanitize(text); ok {
			text = t
		} else {
			return
		}
		if factText[norm(text)] || intel.JunkLine(text) {
			return // already a key point (or page furniture): nothing repeats
		}
		if k := changeKey(text, ign); len(k) >= 2 && (matchesAny(k, factKeys) || matchesAny(k, factKeysOlder)) {
			return // the same change as a key point or an earlier story
		}
		if !keyPointOK(text) || reISODate.MatchString(text) || !quoteOK(text, s.Title) {
			return
		}
		if text == "" || perSource[src] >= MaxQuotesPerSource || len([]rune(text)) > MaxQuoteChars || len([]rune(text)) < 25 {
			return
		}
		for _, q := range d.Quotes {
			if strings.EqualFold(q.Text, text) {
				return
			}
		}
		perSource[src]++
		d.Quotes = append(d.Quotes, Quote{text, src})
	}
	for _, h := range s.Highlights {
		addQuote(h, s.Source)
	}
	for _, t := range s.TLDR {
		addQuote(t, s.Source)
	}
	if len(d.Quotes) == 0 && s.Summary != "" {
		for _, m := range sentences(s.Summary) {
			addQuote(m, s.Source)
		}
	}
	for _, ev := range s.Evidence {
		switch ev.Kind {
		case "contradiction":
			d.Disputed = append(d.Disputed, ev.Source+": "+ev.Text)
		case "limitation":
			addQuote(ev.Text, ev.Source)
		}
	}

	// Attribution: the lead first, then every other report.
	d.Original = Attribution{Name: s.Source, URL: s.URL, Role: s.Kind, When: s.Published}
	d.Sources = append(d.Sources, d.Original)
	seenSrc := map[string]bool{s.URL: true, "name:" + s.Source: true}
	for _, ev := range s.Evidence {
		if ev.URL == "" || seenSrc[ev.URL] || seenSrc["name:"+ev.Source] {
			continue // one link per source name: no "Call of Duty" ×3
		}
		seenSrc[ev.URL], seenSrc["name:"+ev.Source] = true, true
		d.Sources = append(d.Sources, Attribution{Name: ev.Source, URL: ev.URL, Role: ev.Kind})
	}

	if d.Kind == "video" {
		d.Video = &VideoInfo{Creator: s.Source, ChannelURL: s.ChannelURL, Views: s.Views}
		d.Claim = "" // a video is not a "FACT"
		d.Why, d.Do = "", ""
	}

	// Honesty: say when AFKed only had a headline and a short excerpt.
	if len(s.Facts) == 0 && len(s.Highlights) == 0 && len(s.TLDR) == 0 {
		d.Limited = true
		switch d.Kind {
		case "video":
			if len(d.Quotes) > 0 {
				d.LimitNote = "AFKed can't watch videos for you: above is what the creator says it covers."
			} else {
				d.LimitNote = "AFKed can't watch videos for you, so there's no summary of what's said in it."
			}
		default:
			d.LimitNote = "Only the headline and a short excerpt were available from " + s.Source + ". Open the original for the full story."
		}
	}

	words := len(strings.Fields(d.Headline + " " + d.Why + " " + d.Do))
	for _, p := range d.KeyPoints {
		words += len(strings.Fields(p.Text))
	}
	for _, q := range d.Quotes {
		words += len(strings.Fields(q.Text))
	}
	d.ReadMins = (words + 199) / 200
	if d.ReadMins < 1 {
		d.ReadMins = 1
	}
	return d
}

func countsLine(sum intel.PatchSummary) string {
	var parts []string
	add := func(n int, one, many string) {
		if n == 1 {
			parts = append(parts, "1 "+one)
		} else if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", n, many))
		}
	}
	add(sum.Buffs, "buff", "buffs")
	add(sum.Nerfs, "nerf", "nerfs")
	add(sum.Fixes, "fix", "fixes")
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

// specificDo keeps "what to do" only when it tells the player something
// concrete (a build to use, a deadline), not a generic nudge.
func specificDo(do string) bool {
	switch do {
	case "", "Check it out this session", "Go find it this session", "Try it in your next session", "Follow the method in the source", "Test the buffed changes this session":
		return false
	}
	return true
}

// reISODate: a machine timestamp is not a sentence ("Game Updates
// 2026-12-11T04:00:00.").
var reISODate = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d`)

// CardPoints: a story's condensed lines for its card on any tab (founder,
// 2026-12-12: condense the other tabs the way the 30-second catch-up
// does). The reader's key points: AFKed's own words, sized, labels and
// junk removed, each change said once across the briefing. Source counts
// and "Reported by" lines are the reader's, not the card's.
func CardPoints(b Briefing, s Story, now time.Time) []DigestPoint {
	var out []DigestPoint
	game := gamePrefixes(b.GameName)
	for _, k := range DigestFor(b, s, now).KeyPoints {
		if k.Kind == "point" {
			continue
		}
		k.Text = strings.TrimSpace(reCardLabel.ReplaceAllString(reDateLead.ReplaceAllString(k.Text, ""), "$2: "))
		t, ok := Sanitize(k.Text)
		if !ok || !cardLineOK(t, game) || genericSized(t) {
			continue
		}
		k.Text = t
		out = append(out, k)
	}
	if len(out) == 0 && s.Kind != "video" {
		if t := CardTakeaway(s); t != "" && cardLineOK(t, game) {
			out = append(out, DigestPoint{Kind: "", Text: t})
		}
	}
	return out
}

var (
	// reCardLabel: a patch note's section path glued to its line
	// ("Classes Paladin Holy Shock…", "Professions Alchemy All…").
	reCardLabel = regexp.MustCompile(`^(Classes|Professions|Talents|Items|Dungeons and Raids|Raids|Dungeons|PvP)\s+((?:Death Knight|Demon Hunter|[A-Z][a-z]+))\s+`)
	// reNarrative: an article's storytelling, not a point.
	reNarrative = regexp.MustCompile(`(?i)^(according to|in (the|a|this) (video|post|article|interview)|with (the changes above|three|over|more than|new|recent)|while |find out|over the (first|past|last)|compared to|here's|here are|if you're|whether you|as (we|you) |now,? |listen to|watch (the|our)|check out|get a (first )?look|we('re| are) (thrilled|excited|happy)|join (us|the fight)|don't miss|stay tuned|click |for comparison|read the full|read more|today's update to|learn more)`)
	reExclaimOK = regexp.MustCompile(`(?i)\d|\b(added|removed|now (live|available)|launch(es|ed)?|live|increased|reduced|fixed|returns?|ends?|starts?)\b`)
	reDateLead  = regexp.MustCompile(`^(January|February|March|April|May|June|July|August|September|October|November|December) \d{1,2}, \d{4}\s+(Classes\s+|General\s+|Items\s+)?`)
	reWord      = regexp.MustCompile(`[A-Za-z]{2,}`)
	reGlued     = regexp.MustCompile(`[a-z]\.[A-Z][a-z]`) // "…by 15.0 sec.Barkskin": two lines run together
)

// cardLineOK: a card line says one thing on its own, in a few words.
func cardLineOK(t string, game []string) bool {
	r := []rune(t)
	sized := strings.HasSuffix(t, "%)") || strings.Contains(t, " → ")
	switch {
	case len(r) < 8, reNarrative.MatchString(t), reGlued.MatchString(t):
		return false
	case reGreeting.MatchString(t):
		return false // "Hello, PUBG Esports fans.", "Welcome to the Club." (audit 2026-12-14 P1-14)
	case strings.HasSuffix(t, "?"), strings.HasSuffix(t, "\""), strings.HasSuffix(t, "”"):
		return false // a question or a pull-quote, not a point
	case strings.HasSuffix(t, "!") && !reExclaimOK.MatchString(t):
		return false // flavour copy ("Winter has officially arrived!")
	case len(reWord.FindAllString(t, -1)) < 4 && !sized:
		return false // "Main Event - Wave 1": a heading
	case strings.HasSuffix(t, "…") && !sized:
		return false // a sentence cut off is not a point
	case len(r) > 120 && !sized:
		return false
	case strings.Contains(t, "…") && sized && strings.Index(t, "…") < strings.Index(t, "("):
		return false // "Holy Shock base healing (before… (+100%)": the subject is cut
	}
	// "World of Warcraft: Forever has plenty of ways…": about the game,
	// not a change in it.
	lt := strings.ToLower(strings.ReplaceAll(strings.Trim(t, "\"'“”"), ":", ""))
	for _, g := range game {
		if g != "" && strings.HasPrefix(lt, g+" ") {
			return false
		}
	}
	return true
}

// gamePrefixes: how articles start a sentence about the game itself
// ("World of Warcraft: Forever has…", "WoW: Forever is now…").
func gamePrefixes(name string) []string {
	n := strings.ToLower(strings.ReplaceAll(name, ":", ""))
	out := []string{n}
	if strings.HasPrefix(n, "wow ") {
		out = append(out, "world of warcraft "+strings.TrimPrefix(n, "wow "))
	}
	return out
}

// CardTakeaway: one line for a story with no stated changes: its own
// catch-up line when that says more than the headline, else the first
// sentence of its summary (the text rule's first sentence), else "".
func CardTakeaway(s Story) string {
	if l := CatchLine(s); l != "" && !strings.EqualFold(strings.TrimSpace(l), strings.TrimSpace(s.Title)) {
		return l
	}
	for _, m := range sentences(s.Summary) {
		m = strings.TrimSpace(intel.StripSectionLabel(m))
		if keyPointOK(m) && quoteOK(m, s.Title) && len([]rune(m)) >= 30 {
			return m
		}
	}
	return ""
}

// genericSized: a sized balance line that doesn't say what it's about
// ("Fire rate 6.5 → 7 (+7.7%)", "Wall penetration Medium → High"; tester
// audit rule 3): a number needs its weapon, hero or ability.
func genericSized(t string) bool {
	if !strings.HasSuffix(t, "%)") && !strings.Contains(t, " → ") {
		return false
	}
	subj := strings.TrimSpace(reSizedTail.ReplaceAllString(t, ""))
	return subj == "" || intel.GenericStat(subj) || reGenericStatLocal.MatchString(subj)
}

var (
	reSizedTail        = regexp.MustCompile(`\s*(\S+\s*→.*|\(([+−-][^)]*)\)\s*)$`)
	reGenericStatLocal = regexp.MustCompile(`(?i)^(wall |bullet )?(penetration|fire rate|rate of fire|damage|range|reload( speed| time)?|ads( speed| time)?|recoil|spread|mobility|movement speed|health|armor|cooldown|duration|magazine( size)?|ammo|headshot multiplier)$`)
)
