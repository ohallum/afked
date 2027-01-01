package sources

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Deterministic "what actually changed" extraction (no AI; master handoff
// §06). Patch notes are mostly lists; the useful lines are the concrete ones:
// numbers, buffs/nerfs, fixes, additions. Marketing lines are dropped.
// Founder feedback (2026-12-06): summaries read like PR; show real changes.

var (
	reListSplit  = regexp.MustCompile(`(?i)\[\*\]|<li[^>]*>|\[/?list\]|\[/?olist\]|</li>|<br\s*/?>|\n|\r|\[br\]|•`)
	reHeading    = regexp.MustCompile(`(?is)\[h[1-6]\](.*?)\[/h[1-6]\]|<h[1-6][^>]*>(.*?)</h[1-6]>|\[b\](.*?)\[/b\]|^\s*(?:</?[uo]l>\s*)*(?:<p[^>]*>)?\s*<(?:strong|b)>([^<]{2,40})</(?:strong|b)>\s*(?:</p>)?\s*(?:</?[uo]l>)?\s*$`)
	reNumber     = regexp.MustCompile(`\d+(\.\d+)?\s*(%|s\b|ms\b|hp\b|x\b|seconds?|sec\b)|\d+\s*(→|->|to)\s*\d+|\d+(\s*[A-Za-z%]{1,4})?\s*(→|->|⇒)\s*&?n?b?s?p?;?\s*[+-]?\d+|from\s+\d|\bby\s+\d`)
	reChange     = regexp.MustCompile(`(?i)\b(increas|decreas|reduc|buff|nerf|fix|resolv|add|remov|now |no longer|adjust|chang|rework|replac|disabl|enabl|lower|raise|improv|updat|new (map|mode|weapon|hero|agent|operator|perk|item|dungeon|raid|zone|season)|cooldown|damage|health|recoil|range|fire rate|duration)`)
	reMarketing  = regexp.MustCompile(`(?i)(celebrat|holiday chaos|exciting|don't miss|check out|bundle|store|purchase|buy now|pre-?order|available now in|tune in|watch the|stream|sweepstake|giveaway|thank you|stay tuned|see you|follow us|twitter|x\.com|discord\.gg|full intel|read more|learn more|click here)`)
	rePlayer     = regexp.MustCompile(`(?i)\b(you can|you'll|you will|players? (can|will|now|should)|available (until|from|now|through)|ends? on|starts?|live (now|until)|free|rewards?|unlock|drop rate|best|strongest|top pick|tier|meta|nerf|buff|loadout|build|class|weapon|perk|map|mode|season|ranked|event|patch|fix|bug|exploit|ban|double xp|xp)\b`)
	reDeadline   = regexp.MustCompile(`(?i)\b(until|through|ends?|starts?|before|by)\s+(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+\d{1,2}`)
	reFiller     = regexp.MustCompile(`(?i)^(in this (article|guide|post)|here's|here is|we('ve| have)? (take|took|rounded|put together)|if you('re| are) (looking|wondering)|read on|let's|so,|well,|as always|without further ado|it's (that|time))`)
	reSentence   = regexp.MustCompile(`([.!?])\s+([A-Z0-9"“(])`)
	reTooGeneric = regexp.MustCompile(`(?i)^(general|gameplay|weapons?|maps?|modes?|ui|ux|audio|bug fixes|stability|events?|misc(ellaneous)?|known issues|patch notes|overview|highlights)\s*:?\s*$`)
)

// reHTMLBlockBreak turns paragraph/heading ends into sentence breaks before
// sentence splitting, then strips remaining markup.
func reHTMLBlockBreak(s string) string { return CleanText(reBlockEnd.ReplaceAllString(s, ". ")) }

var reLeadBullet = regexp.MustCompile(`^[\s●•▪◦‣∙·*\-–—>→⇒➔\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]+`)

// unboldInline: bold inside a sentence is a name, not a heading (tester
// P0, 2026-12-13, Elden Ring: "has been released for . This patch aims to
// bring support the , …": "[b]ELDEN RING[/b]" and "[b]Tarnished Pack
// DLC[/b]" were cut as headings). Bold with text on either side on the same
// line becomes plain text; bold alone on its line stays a heading.
var reBoldPair = regexp.MustCompile(`(?is)\[b\](.{1,80}?)\[/b\]|<(strong|b)>([^<]{1,80})</(?:strong|b)>`)

func unboldInline(raw string) string {
	locs := reBoldPair.FindAllStringSubmatchIndex(raw, -1)
	if len(locs) == 0 {
		return raw
	}
	var out strings.Builder
	last := 0
	for _, l := range locs {
		inner := ""
		if l[2] >= 0 {
			inner = raw[l[2]:l[3]]
		} else {
			inner = raw[l[6]:l[7]]
		}
		before := strings.TrimRight(raw[last:l[0]], " \t")
		after := strings.TrimLeft(raw[l[1]:], " \t")
		textBefore := before != "" && !strings.HasSuffix(before, "]") && !strings.HasSuffix(before, ">") && !strings.HasSuffix(before, "\n")
		textAfter := after != "" && !strings.HasPrefix(after, "[") && !strings.HasPrefix(after, "<") && !strings.HasPrefix(after, "\n") && !strings.HasPrefix(after, ":")
		out.WriteString(raw[last:l[0]])
		if textBefore || textAfter {
			out.WriteString(inner) // part of a sentence
		} else {
			out.WriteString(raw[l[0]:l[1]]) // a heading of its own
		}
		last = l[1]
	}
	out.WriteString(raw[last:])
	return out.String()
}

// nestParents turns each list item that holds a list into a heading one
// level deeper than the list it sits in, so nested names form a path
// ("Illbeats" › "Gold Outputs" › "Gold Per Kill: Stage 4: 2 → 1").
func nestParents(raw string) string {
	if !strings.Contains(raw, "<li") {
		return raw
	}
	var b strings.Builder
	depth, i := 0, 0
	for i < len(raw) {
		j := strings.IndexByte(raw[i:], '<')
		if j < 0 {
			b.WriteString(raw[i:])
			break
		}
		b.WriteString(raw[i : i+j])
		i += j
		rest := raw[i:]
		switch {
		case reListOpen.MatchString(rest):
			depth++
		case reListClose.MatchString(rest):
			if depth > 0 {
				depth--
			}
		case strings.HasPrefix(strings.ToLower(rest), "<li"):
			if m := reNestedParent.FindStringSubmatchIndex(rest); m != nil && m[0] == 0 {
				lvl := min(6, 3+depth)
				b.WriteString(fmt.Sprintf("<h%d>%s</h%d>", lvl, rest[m[2]:m[3]], lvl))
				i += m[4] // the nested list's own tag is read next
				continue
			}
		}
		b.WriteByte('<')
		i++
	}
	return b.String()
}

var (
	reListOpen  = regexp.MustCompile(`(?i)^<(ul|ol)\b`)
	reListClose = regexp.MustCompile(`(?i)^</(ul|ol)>`)
)

// reNestedParent: a list item whose own text is followed by a nested list.
var reNestedParent = regexp.MustCompile(`(?is)<li[^>]*>\s*(?:<(?:strong|b|span|em|a)[^>]*>\s*)*([^<>]{2,60}?)\s*(?:</(?:strong|b|span|em|a)>\s*)*(<(?:ul|ol)[^>]*>)`)

// reAffiliate: shopping/affiliate/newsletter lines are never "changes".
var reAffiliate = regexp.MustCompile(`(?i)(\d+% off|\bdeals?\b|discount|buy now|save \$|sponsored|affiliate|subscribe|newsletter|sign up|amazon|best buy|walmart|coupon|price)`)

// ExtractHighlights returns up to max concrete change lines from raw post
// markup (BBCode/HTML), in their original order.
func ExtractHighlights(raw string, max int) []string {
	if raw == "" || max <= 0 {
		return nil
	}
	type cand struct {
		text  string
		score int
		pos   int
	}
	// Remember headings so lines under "Balance"/"Weapons" get context.
	var cands []cand
	seen := map[string]bool{}
	heading := ""
	subject := "" // a short, specific heading ("Annie", "Kar98k") for context
	// Lists and line breaks first; then prose paragraphs into sentences, so
	// articles (not just patch-note lists) can be skimmed too.
	raw = flattenTables(raw)
	raw = unboldInline(raw)
	// A list item that holds a list names what its items change ("<li>
	// Classical<ul><li>6-Piece Damage Amp: 35% → 38%"): it heads them
	// (QA v0.94.0 B121: TFT lines lost their trait and unit names).
	raw = nestParents(raw)
	var parts []string
	for _, p := range reListSplit.Split(raw, -1) {
		if len(p) > 120 && !reHeading.MatchString(p) {
			for _, sent := range SplitSentences(reHTMLBlockBreak(p)) {
				parts = append(parts, sent)
			}
			continue
		}
		parts = append(parts, p)
	}
	// The heading path: a champion's heading, then its ability's under it
	// ("Akshan" › "Q - Avengerang"), so a change line names both (v0.93.4
	// QA B17: "Akshan: Damage 8 → 12" lost the ability). Levels come from
	// h1–h6; a bold line is the deepest level.
	path := map[int]string{}
	for i, p := range parts {
		for _, m := range reHeading.FindAllStringSubmatch(p, -1) {
			lvl := 7
			if lm := reHeadingLevel.FindStringSubmatch(m[0]); lm != nil {
				lvl = int(lm[1][0] - '0')
			}
			for _, h := range m[1:] {
				if h != "" {
					heading = strings.ToLower(CleanText(h))
					// A sub-heading that's a category ("ADJUSTMENTS",
					// "Buffs") keeps the hero or weapon above it as the
					// subject (tester audit 2026-12-12: "Living Legend" with
					// no hero, "ADJUSTMENTS:" as a subject).
					sj := headingSubject(CleanText(h))
					if sj != "" || !reSubHeading.MatchString(strings.Trim(CleanText(h), " :")) {
						for l := range path {
							if l >= lvl {
								delete(path, l)
							}
						}
						if sj != "" {
							path[lvl] = sj
						}
						subject = headingPath(path)
					}
				}
			}
		}
		line := CleanText(reHeading.ReplaceAllString(p, " "))
		line = strings.Trim(reLeadBullet.ReplaceAllString(line, ""), " .:-–—")
		line = tidyLine(line)
		n := len([]rune(line))
		if n < 18 || n > 220 || reTooGeneric.MatchString(line) || reAffiliate.MatchString(line) || !changeLineOK(line) {
			continue
		}
		key := strings.ToLower(line)
		if seen[key] {
			continue
		}
		seen[key] = true
		s := 0
		if reNumber.MatchString(line) {
			s += 4
		}
		if reChange.MatchString(line) {
			s += 3
		}
		if rePlayer.MatchString(line) {
			s += 3
		}
		if reDeadline.MatchString(line) {
			s += 2 // "available until Dec 20": time-sensitive for the player
		}
		if reFiller.MatchString(line) {
			s -= 5
		}
		if strings.Contains(heading, "balance") || strings.Contains(heading, "weapon") || strings.Contains(heading, "hero") ||
			strings.Contains(heading, "class") || strings.Contains(heading, "gameplay") || strings.Contains(heading, "change") {
			s += 2
		}
		if reMarketing.MatchString(line) {
			s -= 6
		}
		if strings.Count(line, " ") < 3 {
			s -= 2 // headings and labels, not changes
		}
		if s >= 3 {
			if subject != "" && (reNumber.MatchString(line) || reChange.MatchString(line)) && !strings.Contains(strings.ToLower(line), strings.ToLower(subject)) {
				line = subject + ": " + line
			}
			cands = append(cands, cand{Truncate(line, 140), s, i})
		}
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	if len(cands) > max {
		cands = cands[:max]
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].pos < cands[b].pos })
	out := make([]string, len(cands))
	for i, c := range cands {
		out[i] = c.text
	}
	return out
}

// reAbilityHeading: an ability's heading in patch notes (LoL, VALORANT,
// Apex, Overwatch): a key or slot, a dash or colon, its name.
var reAbilityHeading = regexp.MustCompile(`^(Q|W|E|R|C|X|Passive|Innate|Ultimate|Tactical|Signature|Ability \d|Primary Fire|Secondary Fire)\s*[-–—:]\s*\S`)

// reCategoryTail: a heading that's a category by its last word ("WEAPONS
// UPDATES", "Class Changes", "Agent Adjustments"; QA v0.93.7: VALORANT's
// "WEAPONS UPDATES, Warden").
var reCategoryTail = regexp.MustCompile(`(?i)\b(updates?|changes?|adjustments?|notes?|fixes|tuning|balance|improvements?)$`)

// reHeadingLevel: an HTML or BBCode heading's level.
var reHeadingLevel = regexp.MustCompile(`(?i)(?:<h|\[h)([1-6])`)

// headingPath: the subjects above a line, outermost first ("Akshan, Q -
// Avengerang"). Two levels at most: the thing and its part.
func headingPath(path map[int]string) string {
	var lv []int
	for l := range path {
		lv = append(lv, l)
	}
	sort.Ints(lv)
	if len(lv) > 2 {
		// The outermost name and the most specific one ("Illbeats, Gold
		// Per Kill"; QA v0.94.0 B121).
		lv = []int{lv[0], lv[len(lv)-1]}
	}
	var out []string
	for _, l := range lv {
		if len(out) > 0 && strings.EqualFold(out[len(out)-1], path[l]) {
			continue // "Necromancer, Necromancer" (QA v0.93.7, Diablo IV)
		}
		out = append(out, path[l])
	}
	return strings.Join(out, ", ")
}

// reGenericHeading: section headings that are categories, not subjects.
// reSubHeading: a category under a subject's heading.
var reSubHeading = regexp.MustCompile(`(?i)^(adjustments?|buffs?|nerfs?|enhancements?|improvements?|changes?|bug ?fixes|fixes|team-?ups?|abilities|ability changes|stats?|general|other)$`)

var reGenericHeading = regexp.MustCompile(`(?i)^(adjustments?|buffs?|nerfs?|enhancements?|improvements?|team-?ups?|patch|notes?|champions?|items?|runes?|balance|bug ?fixes|fixes|general|gameplay|systems?|weapons?|heroes|classes|changes?|updates?|new|misc|miscellaneous|ui|quality of life|qol|arena|aram|ranked|skins?|cosmetics|maps?|modes?|known issues|upcoming|summary|tl;?dr|highlights|overview|agents?|operators?|abilities|talents?|dungeons?|raids?|pvp|pve|events?|store|shop|battle pass|season.*|patch.*|update.*|hotfix(es)?|developers?[’']? notes|dev notes|editor[’']?s? notes?|corrections?)$`)

// headingSubject keeps a heading that names one thing (1-3 words, starts
// with a capital, not a category).
func headingSubject(h string) string {
	h = strings.Trim(strings.TrimSpace(h), ":-–—#*")
	w := strings.Fields(h)
	if reAbilityHeading.MatchString(h) && len(w) <= 6 && len([]rune(h)) <= 40 {
		return h // "Q - Icathian Rain", "Passive - Dirty Fighting", "Tactical: Grapple"
	}
	if len(w) == 0 || len(w) > 3 || len([]rune(h)) > 28 || reGenericHeading.MatchString(h) || reCategoryTail.MatchString(h) {
		return ""
	}
	r := []rune(h)
	if r[0] < 'A' || r[0] > 'Z' {
		return ""
	}
	return h
}

// Patch notes often lose their line breaks, gluing a date and section
// headings onto the first change ("December 7, 2026 Characters Fixed an
// issue…", found on AFKed.ai's game pages 2026-12-08).
var (
	reLeadDate    = regexp.MustCompile(`^(?:(?:Mon|Tues|Wednes|Thurs|Fri|Satur|Sun)day,?\s+)?(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Sept|Oct|Nov|Dec)[a-z]*\.?\s+\d{1,2}(?:st|nd|rd|th)?,?\s+\d{4}\s+|^\d{1,2}[/.]\d{1,2}[/.]\d{2,4}\s+`)
	reGluedHeader = regexp.MustCompile(`^((?:(?:[A-Z][\w'’&-]*|and|of|the|&)\s+){1,7}?)(Fixed|Added|Removed|Increased|Reduced|Decreased|Updated|Changed|Adjusted|Resolved|Improved|Lowered|Raised|Disabled|Enabled|Reworked)\b`)
)

// tidyLine drops a glued leading date and turns glued headings into
// "Heading: change", matching AFKed's "Subject: change" style.
// reGluedSentence: "by 15.0 sec.Barkskin ability": two sentences from
// adjacent HTML elements with no space between them (founder screenshot,
// 2026-12-10). Decimals ("15.0") are untouched: a capital must follow.
var reGluedSentence = regexp.MustCompile(`([a-z0-9\)])\.([A-Z][a-z])`)

func tidyLine(line string) string {
	line = reGluedSentence.ReplaceAllString(line, "$1. $2")
	line = strings.TrimSpace(reLeadDate.ReplaceAllString(line, ""))
	if m := reGluedHeader.FindStringSubmatchIndex(line); m != nil {
		head := strings.TrimSpace(line[m[2]:m[3]])
		if head != "" && !strings.HasSuffix(head, ":") {
			line = head + ": " + line[m[4]:]
		}
	}
	return line
}

var (
	reGroupSep   = regexp.MustCompile(`^([A-Z][\p{L}'’\- ]{1,30}?)\s*(?::|–|—| - |\|)\s*(.+)$`)
	reGroupParen = regexp.MustCompile(`^([A-Z][\p{L}'’\- ]{1,30}?)\s*\((.+)\)\s*:?$`)
	reTagBreak   = regexp.MustCompile(`(?i)</?(li|br|p|tr|h[1-6]|div|ul|ol)\b[^>]*>`)
	reTagCell    = regexp.MustCompile(`(?i)</t[dh]>`)
	reAnyTag     = regexp.MustCompile(`<[^>]+>`)
	reItemSplit  = regexp.MustCompile(`\s*(?:,\s*and\s+|,|\band\b|/|\|)\s*`)
)

// ExtractGroups finds short "group" facts in an article: lines that name
// something and list what belongs to it ("Dreadful: Rogue, Mage,
// Warlock"; "Zenith (Warrior, Hunter, Druid)"; a two-column table). At
// least two such lines must appear together. Founder (2026-12-10, Wowhead
// "Tier Token Grouping"): when an article's useful content is this small,
// AFKed states it in the overlay (its own condensed facts, source kept)
// so players don't have to leave. Returns "Name: A, B, C" lines.
func ExtractGroups(raw string) []string {
	if raw == "" {
		return nil
	}
	s := reTagCell.ReplaceAllString(raw, " | ")
	s = reTagBreak.ReplaceAllString(s, "\n")
	s = html.UnescapeString(reAnyTag.ReplaceAllString(s, ""))
	var out []string
	seen := map[string]bool{}
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.Trim(strings.Join(strings.Fields(ln), " "), " |•*-")
		if ln == "" || len(ln) > 140 {
			continue
		}
		m := reGroupParen.FindStringSubmatch(ln)
		if m == nil {
			m = reGroupSep.FindStringSubmatch(ln)
		}
		if m == nil {
			continue
		}
		name := strings.TrimSpace(m[1])
		if len(strings.Fields(name)) > 4 {
			continue
		}
		var items []string
		ok := true
		for _, it := range reItemSplit.Split(strings.TrimSuffix(strings.TrimSpace(m[2]), "."), -1) {
			it = strings.TrimSpace(it)
			if it == "" {
				continue
			}
			w := strings.Fields(it)
			if len(w) > 3 || len(it) > 24 {
				ok = false
				break
			}
			for _, x := range w {
				if r := []rune(x)[0]; !unicode.IsUpper(r) && !unicode.IsDigit(r) {
					ok = false // "Fixed a crash" is a sentence, not a list
				}
			}
			items = append(items, it)
		}
		if !ok || len(items) < 2 || len(items) > 6 {
			continue
		}
		g := name + ": " + strings.Join(items, ", ")
		if !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	if len(out) < 2 {
		return nil
	}
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

var (
	reTable = regexp.MustCompile(`(?is)<table\b.*?</table>`)
	reRow   = regexp.MustCompile(`(?is)<tr\b.*?</tr>`)
	reCell  = regexp.MustCompile(`(?is)<t[dh]\b[^>]*>(.*?)</t[dh]>`)
)

// flattenTables turns each table row into one line, "Label: rest". A row
// with fewer cells than the table's widest (its label cell spans several
// rows, rowspan) carries the label from the row above, so "5 Set: …" under
// a spanned "Feral" cell stays "Feral: 5 Set: …" (founder, 2026-12-10).
func flattenTables(raw string) string {
	return reTable.ReplaceAllStringFunc(raw, func(tbl string) string {
		rows := reRow.FindAllString(tbl, -1)
		width := 0
		var cells [][]string
		for _, r := range rows {
			var cs []string
			for _, m := range reCell.FindAllStringSubmatch(r, -1) {
				cs = append(cs, strings.TrimSpace(CleanText(m[1])))
			}
			cells = append(cells, cs)
			if len(cs) > width {
				width = len(cs)
			}
		}
		var b strings.Builder
		label := ""
		for _, cs := range cells {
			if len(cs) == 0 {
				continue
			}
			if len(cs) == width && width > 1 {
				label = cs[0]
				cs = cs[1:]
			} else if label == "" || width < 2 {
				label = ""
			}
			line := strings.Join(nonEmpty(cs), " · ")
			if label != "" && line != "" {
				line = label + ": " + line
			}
			b.WriteString("<li>" + line + "</li>")
		}
		return b.String()
	})
}

func nonEmpty(xs []string) []string {
	var out []string
	for _, x := range xs {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

// The highlight side of briefing.ChangeLineOK (v0.93.4 QA B15–B18): no
// links to other articles, no tallies, no change whose numbers are equal.
var (
	reHLNoOp  = regexp.MustCompile(`(\d+(?:\.\d+)?%?)\s*(?:→|->|⇒)\s*(\d+(?:\.\d+)?%?)`)
	reHLTally = regexp.MustCompile(`(?i)^(over|more than|nearly|about|around)?\s*\d+\+?\s+(items?|changes?|buffs?|nerfs?|abilities|talents?|spells?|cards?)\s+(were\s+)?(buffed|nerfed|changed|adjusted)\b`)
	reHLTease = regexp.MustCompile(`(?i)^related articles?\b|\bcoming soon to\b`)
)

func changeLineOK(t string) bool {
	if reHLTease.MatchString(t) || reHLTally.MatchString(t) {
		return false
	}
	if ms := reHLNoOp.FindAllStringSubmatch(t, -1); len(ms) > 0 {
		for _, m := range ms {
			if m[1] != m[2] {
				return true
			}
		}
		return false
	}
	return true
}

// reAbbrev: a word with a full stop that doesn't end a sentence ("Dec. 17",
// "vs. Team", "No. 1"). QA v0.95.2-RC3: Polygon's "On Dec. 17, the highly
// anticipated patch dropped" became the highlight "17, the highly…".
var reAbbrev = regexp.MustCompile(`\b(Jan|Feb|Mar|Apr|Jun|Jul|Aug|Sep|Sept|Oct|Nov|Dec|Mon|Tue|Tues|Wed|Thu|Thur|Thurs|Fri|Sat|Sun|Mr|Mrs|Ms|Dr|St|Jr|Sr|vs|No|Vol|Ver|Ch|Pt|approx|est|Inc|Ltd|Co|Corp|Lt|Sgt|Capt|Gen|Prof|U\.S|U\.K|e\.g|i\.e|etc|a\.m|p\.m)\.`)

// SplitSentences: sentences of a paragraph, not broken at abbreviations.
func SplitSentences(p string) []string {
	p = reAbbrev.ReplaceAllStringFunc(p, func(m string) string { return strings.TrimSuffix(m, ".") + "\x01" })
	out := strings.Split(reSentence.ReplaceAllString(p, "$1\x00$2"), "\x00")
	for i := range out {
		out[i] = strings.ReplaceAll(out[i], "\x01", ".")
	}
	return out
}

var reEndsSentence = regexp.MustCompile(`[.!?"”’)\]…]\s*$`)
var reHasValueTail = regexp.MustCompile(`\d\s*%?\s*$`)

// reChangeLine: a patch change, not prose ("Necromancer: Now: …", "+7-10%",
// "140 → 120"): never trimmed as a sentence.
var reChangeLine = regexp.MustCompile(`→|%|^[^.:]{2,60}:\s`)

// EndCleanly: an excerpt that stops mid-sentence ends cleanly (QA
// v0.95.2-RC4/RC5, GTA V: "…while the event runs from December 30 to…"):
// at its last full sentence when it has one; otherwise cut back past any
// dangling little word ("to", "the", "and"…) and a trailing comma, then
// "…". A whole sentence a feed left without its full stop is not cut
// ("The Infinite Hours event on Jan. 2 will take place across two separate
// windows" stays as it is). A change line ("Damage 8 → 12") is whole.
func EndCleanly(h string) string {
	h = FixClock(h)
	t := strings.TrimSpace(h)
	cut := false
	for _, e := range []string{"…", "..."} {
		if strings.HasSuffix(t, e) {
			t, cut = strings.TrimSpace(strings.TrimSuffix(t, e)), true
			break
		}
	}
	if t == "" || reChangeLine.MatchString(t) || reHasValueTail.MatchString(t) && !cut {
		return strings.TrimSpace(h)
	}
	if !cut && reEndsSentence.MatchString(t) {
		return t
	}
	if reClockTail.MatchString(t) {
		return t + "." // "…end January 31 at 4 p.m": the splitter took its full stop (Diablo III)
	}
	dangling := reDangling.MatchString(t)
	if !cut && !dangling {
		return t // whole, no full stop
	}
	if ss := SplitSentences(t); len(ss) > 1 {
		return strings.TrimSpace(strings.Join(ss[:len(ss)-1], " "))
	}
	if len(strings.Fields(t)) < 6 {
		return strings.TrimSpace(h)
	}
	for reDangling.MatchString(t) {
		t = strings.TrimSpace(reDangling.ReplaceAllString(t, ""))
	}
	return strings.TrimRight(t, ",;:—– ") + "…"
}

// FixClock: a time typed with letter O's and loose spaces reads as a time
// (QA v0.95.2-RC4..RC6, Marvel Rivals: "02 : OO : OO (UTC)" → "02:00:00 (UTC)").
func FixClock(s string) string {
	return reLooseClock.ReplaceAllStringFunc(s, func(m string) string {
		p := reLooseClock.FindStringSubmatch(m)
		out := p[1] + ":" + strings.ReplaceAll(strings.ToUpper(p[2]), "O", "0")
		if p[3] != "" {
			out += ":" + strings.ReplaceAll(strings.ToUpper(p[3]), "O", "0")
		}
		return out
	})
}

var reLooseClock = regexp.MustCompile(`\b(\d{1,2})\s*:\s*([0-5Oo][0-9Oo])(?:\s*:\s*([0-5Oo][0-9Oo]))?\b`)

// TidyDots: "(UTC). ." → "(UTC)." (Marvel Rivals, QA v0.95.2-RC6).
func TidyDots(s string) string { return reDots.ReplaceAllString(s, ". ") }

// reClockTail: a time of day at the very end ("4 p.m").
var reClockTail = regexp.MustCompile(`(?i)\b\d{1,2}(:\d\d)?\s*[ap]\.m$`)

// reDangling: a last word that can't end an English sentence.
var reDangling = regexp.MustCompile(`(?i)[\s,;:—–-]+(to|from|the|a|an|and|or|but|of|in|on|at|for|with|by|as|while|than|that|which|who|its|their|his|her|our|your|this|these|those|into|onto|over|under|between|through|until|is|are|was|were|be|will|can|has|have|had|not|so|if|when|where|also|up|jan|feb|mar|apr|jun|jul|aug|sep|sept|oct|nov|dec)$`) // a month alone lost its day ("…goes live on Dec")
