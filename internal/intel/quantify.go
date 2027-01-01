package intel

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Change is a balance change with its size worked out from the patch text.
type Change struct {
	Kind     string  // buff | nerf | fix | change
	Subject  string  // "Sniper damage"
	From, To float64 // when the notes give both values
	Unit     string  // "%", "s", "m", ...
	Pct      float64 // relative change in percent (signed); 0 = unknown
	Numeric  bool    // From/To or Pct known
	UpTo     bool    // sized by rank: Pct is the largest ("up to +30%")
	Text     string  // the source line, verbatim
}

var (
	reFromTo  = regexp.MustCompile(`(?i)(?:from\s+)?(-?\d+(?:[.,]\d+)?)\s*(%|ms|s|sec|secs|seconds?|m|meters?|hp|x|pts?|points?)?\s*(?:\bto\b|→|->|=>|⇒)\s*(-?\d+(?:[.,]\d+)?)\s*(%|ms|s|sec|secs|seconds?|m|meters?|hp|x|pts?|points?)?`)
	reToWas   = regexp.MustCompile(`(?i)\bto\s+(\d+(?:[.,]\d+)?)\s*(%|s|sec|m|x)?(?:\s+[A-Za-z]+){0,3}\s*\(was\s+(\d+(?:[.,]\d+)?)\s*(%|s|sec|m|x)?\)`)
	reByPct   = regexp.MustCompile(`(?i)\bby\s+(\d+(?:[.,]\d+)?)\s*%`)
	reSubjCut = regexp.MustCompile(`(?i)\s*(?::|\b(?:has been|have been|is now|are now|was|were|now|will|can|from|by|increased?|decreased?|reduced?|raised|lowered|buff(?:ed|s)?|nerf(?:ed|s)?|adjusted|changed|fixed|fixes)\b|\b\d)`)
)

func num(s string) float64 {
	f, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return f
}

// Quantify works out how big a change is, from numbers in its text.
func Quantify(f Fact) Change {
	c := Change{Kind: f.Kind, Text: f.Text}
	// A section label ("MULTIPLAYER: Decreased Minimap zoom…") is not the
	// subject (founder 2026-12-09: the summary read "Multiplayer 3x→1.4x").
	t := StripSectionLabel(stripSectionLabel(f.Text))
	// "Power Word: Shield base points…": a two-part name, not a label
	// (founder review 2026-12-12: the reader said "Power Word (+30%)").
	t = reTwoPartName.ReplaceAllString(t, "$1\u2236 $2")
	// "Health granted by bandages, food, and healing potions (…) increased
	// by 25%": the "by" names the source, not the size (founder, 2026-12-12:
	// "what do 'Health granted (+25%)' refer to?"). Say "Health from …".
	if m := reGrantedBy.FindStringSubmatchIndex(t); m != nil {
		t = t[:m[2]] + " fromQ " + t[m[3]:] // restored below; "from" would end the subject
		t = reParenAside.ReplaceAllString(t, "")
	}
	// The subject ends at the verb ("Feng 82 damage | increased from…");
	// only without a verb does it end at the first number.
	if loc := verbAt(reSubjVerb, t); loc != nil && loc[0] > 2 {
		c.Subject = strings.TrimSpace(strings.Trim(t[:loc[0]], " -–•*:,"))
	} else if loc := verbAt(reSubjCut, t); loc != nil && loc[0] > 2 {
		c.Subject = strings.TrimSpace(strings.Trim(t[:loc[0]], " -–•*:,"))
	}
	// Verb-first lines ("Decreased Minimap zoom out for Birdseye Perk from
	// 3x to 1.4x"): the subject is what follows the verb, up to the values.
	if c.Subject == "" {
		if m := reVerbFirst.FindStringSubmatch(t); m != nil {
			c.Subject = strings.TrimSpace(strings.Trim(m[1], " -–•*:,"))
		}
	}
	c.Subject = strings.ReplaceAll(strings.ReplaceAll(c.Subject, "\u2236", ":"), " fromQ ", " from ")
	// "Fire Ward and Frost Ward base points of Ranks 1-3" → the ability.
	c.Subject = strings.TrimSpace(reRankTail.ReplaceAllString(c.Subject, ""))
	if reNotASubject.MatchString(c.Subject) {
		c.Subject = "" // "With hotfixes that…" is a sentence, not a name
	}
	// Blizzard's notes glue the section path on ("Dungeons and Raids Hyjal
	// Summit Anara Chillwind Singularity damage"): drop the generic label,
	// and when still long keep the end, where the thing that changed is.
	c.Subject = reBlizzPath.ReplaceAllString(c.Subject, "$2")
	if len(c.Subject) > 48 {
		c.Subject = strings.TrimSpace(reParenAside.ReplaceAllString(c.Subject, "")) // "(before spell power)"
	}
	if len(c.Subject) > 48 {
		w := strings.Fields(c.Subject)
		keep := []string{}
		n := 0
		for i := len(w) - 1; i >= 0; i-- {
			if n+len(w[i])+1 > 44 {
				break
			}
			keep = append([]string{w[i]}, keep...)
			n += len(w[i]) + 1
		}
		if len(keep) >= 2 {
			c.Subject = strings.Join(keep, " ")
		} else {
			c.Subject = strings.TrimSpace(c.Subject[:48]) + "…"
		}
	}
	if m := reSlashArrow.FindStringSubmatch(f.Text); m != nil {
		// Per-rank or per-star values ("Final Strike Damage: 200/300 →
		// 235/350"): the top rank's pair, never one side's last against the
		// other's first (content audit 2026-12-14 R3: TFT read "300 → 235
		// (−22%)" for a buff).
		l, r := strings.Split(m[1], "/"), strings.Split(m[3], "/")
		c.From, c.To = num(l[len(l)-1]), num(r[len(r)-1])
		c.Unit = strings.ToLower(firstNonEmpty(m[4], m[2]))
		if c.From != 0 && c.From != c.To {
			c.Pct = (c.To - c.From) / math.Abs(c.From) * 100
			c.Numeric = true
		}
	} else if subj, a, b, ok := arrowSides(f.Text); ok && strings.Contains(f.Text[strings.Index(f.Text, ":")+1:], "(") {
		// Riot style with ratios in brackets: use the base values.
		c.From, c.To = a, b
		if subj != "" {
			c.Subject = subj
		}
		if a != 0 && a != b {
			c.Pct = (b - a) / math.Abs(a) * 100
			c.Numeric = true
		}
	} else if m := reFromTo.FindStringSubmatch(f.Text); m != nil {
		c.From, c.To = num(m[1]), num(m[3])
		c.Unit = strings.ToLower(firstNonEmpty(m[4], m[2]))
		c.Unit = map[string]string{"sec": "s", "secs": "s", "second": "s", "seconds": "s", "meter": "m", "meters": "m", "pt": "pts", "point": "pts", "points": "pts"}[c.Unit] + keepUnit(c.Unit)
		if c.From != 0 && c.From != c.To {
			c.Pct = (c.To - c.From) / math.Abs(c.From) * 100
			c.Numeric = true
		}
	} else if m := reToWas.FindStringSubmatch(f.Text); m != nil && num(m[3]) != 0 && num(m[1]) != num(m[3]) && !byFirst(f.Text) {
		// "increased to 20% (was 10%)": Blizzard's style.
		c.From, c.To = num(m[3]), num(m[1])
		c.Unit = strings.ToLower(firstNonEmpty(m[2], m[4]))
		c.Pct = (c.To - c.From) / math.Abs(c.From) * 100
		c.Numeric = true
	} else if m := reByPct.FindStringSubmatch(f.Text); m != nil && !mixedByPct(f.Text) && !strings.Contains(f.Text, "→") {
		// One "by N%" per change: two going different ways ("Critical
		// Strike Chance is increased by 5%, but the amount of Skirmishers
		// you can Summon is reduced by 50%") are not one number (QA
		// v0.95.2-RC4: Diablo IV read "Necromancer: (−50%)").
		p := num(m[1])
		// Sized by rank ("Ranks 1-3 increased by 30% and Rank 4 by 15%"):
		// the largest, said as "up to" (founder, 2026-12-12: the catch-up
		// dropped every absorb but Ice Barrier).
		if all := rePctAny.FindAllStringSubmatch(f.Text, -1); len(all) > 1 && reRankWord.MatchString(f.Text) {
			for _, a := range all {
				if v := num(a[1]); v > p {
					p = v
				}
			}
			c.UpTo = true
		}
		if reLess.MatchString(f.Text) {
			p = -p
		}
		c.Pct, c.Numeric = p, p != 0
	}
	return c
}

var (
	reGrantedBy  = regexp.MustCompile(`(?i)\b\w+(\s+(?:granted|gained|restored|provided|received)\s+(?:by|from)\s+)\w`)
	reParenAside = regexp.MustCompile(`\s*\([^)]*\)`)
	rePctAny     = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*%`)
	reRankWord   = regexp.MustCompile(`(?i)\branks?\b`)
	reBlizzPath  = regexp.MustCompile(`^(Dungeons and Raids|Classes|Professions|Items|General|PvP|Quests|Rewards|Creatures and NPCs|World Events)\s+(\p{Lu})`)
)

var reSlashArrow = regexp.MustCompile(`(\d+(?:[.,]\d+)?(?:\s*/\s*\d+(?:[.,]\d+)?)+)\s*(%|s)?\s*(?:→|->|=>|⇒|\bto\b)\s*(\d+(?:[.,]\d+)?(?:\s*/\s*\d+(?:[.,]\d+)?)+)\s*(%|s)?`)

var reVerbFirst = regexp.MustCompile(`(?i)^\s*(?:increased|decreased|reduced|raised|lowered|improved|adjusted|buffed|nerfed|lengthened|shortened)\s+(?:the\s+)?(.{3,60}?)\s+(?:from|by|to)\b`)

func keepUnit(u string) string {
	switch u {
	case "sec", "secs", "second", "seconds", "meter", "meters", "pt", "point", "points":
		return ""
	}
	return u
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Values is "120 → 100" (with units) when both values are known.
func (c Change) Values() string {
	if c.From == 0 && c.To == 0 {
		return ""
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + c.Unit }
	return f(c.From) + " → " + f(c.To)
}

// PctLabel is "−17%" / "+25%" ("" when unknown).
func (c Change) PctLabel() string {
	if !c.Numeric || c.Pct == 0 {
		return ""
	}
	sign := "+"
	if c.Pct < 0 {
		sign = "−"
	}
	p := math.Abs(c.Pct)
	up := ""
	if c.UpTo {
		up = "up to "
	}
	if p >= 10 {
		return fmt.Sprintf("%s%s%.0f%%", up, sign, p)
	}
	return fmt.Sprintf("%s%s%.1f%%", up, sign, p)
}

// PatchSummary is "balance at a glance" for a patch.
type PatchSummary struct {
	Buffs, Nerfs, Fixes, Other int
	Biggest                    []Change // largest numeric buffs/nerfs first
}

// Summarize counts and sizes a patch's changes.
func Summarize(facts []Fact) PatchSummary {
	var s PatchSummary
	var num []Change
	for _, f := range facts {
		switch f.Kind {
		case "buff":
			s.Buffs++
		case "nerf":
			s.Nerfs++
		case "fix":
			s.Fixes++
		default:
			s.Other++
		}
		if f.Kind == "buff" || f.Kind == "nerf" {
			if c := Quantify(f); c.Numeric {
				num = append(num, c)
			}
		}
	}
	sort.SliceStable(num, func(i, j int) bool { return math.Abs(num[i].Pct) > math.Abs(num[j].Pct) })
	if len(num) > 4 {
		num = num[:4]
	}
	s.Biggest = num
	return s
}

// Compact is "Tibbers Health 1150 → 1275 (+11%)" when the change could be
// sized, else the source line.
func (c Change) Compact() string {
	if !c.Numeric || c.Subject == "" {
		return c.Text
	}
	out := c.Subject
	if v := c.Values(); v != "" {
		out += " " + v
	}
	return out + " (" + c.PctLabel() + ")"
}

var reSubjVerb = regexp.MustCompile(`(?i)\s*(?::|\b(?:has been|have been|has had|have had|has had|have had|is now|are now|was|were|now|will|can|from|by|increased?|decreased?|reduced?|raised|lowered|buff(?:ed|s)?|nerf(?:ed|s)?|adjusted|changed|fixed|fixes)\b)`)

// stripSectionLabel drops a leading all-caps label ("MULTIPLAYER: ",
// "ZOMBIES - ", "CONTESTED (PvP) ADJUSTMENTS: ") from a patch line.
func stripSectionLabel(s string) string {
	for _, sep := range []string{": ", " - ", " – "} {
		i := strings.Index(s, sep)
		if i < 3 || i > 40 {
			continue
		}
		label := s[:i]
		up, low := 0, 0
		for _, r := range label {
			switch {
			case r >= 'A' && r <= 'Z':
				up++
			case r >= 'a' && r <= 'z':
				low++
			}
		}
		if up >= 3 && low*5 <= up { // mostly capitals: a section heading
			return strings.TrimSpace(s[i+len(sep):])
		}
	}
	return s
}

// reChangeVerb: where a change line's subject ends ("Mage Ice Barrier
// shield | increased by 10%").
var reChangeVerb = regexp.MustCompile(`(?i)\s+(?:has been |have been |is |are |was |were |now )?(increased|decreased|reduced|raised|lowered|buffed|nerfed|changed|adjusted|improved|removed|no longer|now (deals?|does|has|grants?|lasts?)|from \d)`)

// ChangeSubject: what a balance line changes, in the line's own words
// ("Priest Power Word: Shield shield increased by 6.9%…" → "Priest Power
// Word: Shield"). "" when there's no clear, short subject.
func ChangeSubject(text string) string {
	loc := verbAt(reChangeVerb, text)
	if loc == nil || loc[0] == 0 {
		return ""
	}
	subj := strings.TrimSpace(strings.Trim(text[:loc[0]], " -–—:,."))
	w := strings.Fields(subj)
	if n := len(w); n >= 2 && strings.EqualFold(strings.TrimRight(w[n-1], "s:"), strings.TrimRight(w[n-2], "s:")) {
		w = w[:n-1] // "Power Word: Shield shield" → "Power Word: Shield"
	}
	subj = strings.Join(w, " ")
	if len(w) == 0 || len(w) > 7 || len(subj) > 48 {
		return "" // a sentence, not a name
	}
	if reNotASubject.MatchString(subj) {
		return "" // "This article originally mentioned that max rank" (founder review 2026-12-12)
	}
	return subj
}

// reNotASubject: words that start a sentence, never the name of what
// changed (an editor's correction note parsed as a change).
var reNotASubject = regexp.MustCompile(`(?i)^(this|that|these|those|it|its|we|they|you|our|their|he|she|there|here|note|editor|update|correction|edit|with|after|as|following|in|on|for|from|since|when|while|once|if)\b`)

var reGenericStat = regexp.MustCompile(`(?i)^(fire rate|rate of fire|damage|base damage|headshot damage|cooldown|health|hp|reload( speed| time)?|recoil|magazine( size)?|mag size|ammo|reserve ammo|duration|range|cost|spread|speed|movement speed|ads( speed| time)?|draw time|first draw( time)?|equip time|shield|armor|radius)$`)

// GenericStat: a subject that names a stat, not what it belongs to ("Fire
// rate 6.5 → 7": which gun? Valorant, founder review 2026-12-12).
func GenericStat(subject string) bool { return reGenericStat.MatchString(strings.TrimSpace(subject)) }

var (
	// reTwoPartName: "Power Word: Shield", "Blessing: Might" — a short
	// capitalised name, a colon, a capitalised word: one name. (A label is
	// generic or all caps and is stripped before this.)
	reTwoPartName = regexp.MustCompile(`^((?:[A-Z][a-z'’]+ ){0,2}[A-Z][a-z'’]+): ([A-Z][a-z'’]+)\b`)
	// reRankTail: "… base points of Ranks 1 and 2", "… of Ranks 1-4".
	reRankTail = regexp.MustCompile(`(?i)\s*(base points|points)?\s*(of|on|for)?\s*(all )?ranks?\s*[\d\s,–-]*(and\s*\d+)?\s*$|\s+base points$`)
)

// byFirst: a "by N%" comes before the line's "to X (was Y)" ("War Stomp
// damage reduced by 30%, … Cleave now chains to 3 targets (was 5)"): the
// size is the first clause's.
func byFirst(t string) bool {
	b, w := reByPct.FindStringIndex(t), reToWas.FindStringIndex(t)
	return b != nil && w != nil && b[0] < w[0]
}

// verbAt: the first match that is a word of its own: "stat-increase
// Elixirs" isn't the verb (founder, 2026-12-12: "Alchemy All stat").
func verbAt(re *regexp.Regexp, t string) []int {
	for _, loc := range re.FindAllStringIndex(t, -1) {
		if i := loc[0]; i > 0 && (t[i-1] == '-' || (t[i] == ' ' && i+1 < len(t) && i > 0 && t[i-1] == '-')) {
			continue
		}
		if j := strings.IndexFunc(t[loc[0]:loc[1]], func(r rune) bool { return r != ' ' }); j > 0 && loc[0]+j-1 >= 0 && t[loc[0]+j-1] == '-' {
			continue
		}
		return loc
	}
	return nil
}

// mixedByPct: "by N%" changes going different ways in one line.
func mixedByPct(t string) bool {
	// "You gain 20% Damage Reduction, but the amount of Cold Mages you can
	// Summon is reduced by 50%": a trade-off, a percent on each side.
	if i := strings.Index(t, " but "); i > 0 && rePctAny.MatchString(t[:i]) && rePctAny.MatchString(t[i:]) {
		return true
	}
	locs := reByPct.FindAllStringIndex(t, -1)
	if len(locs) < 2 {
		return false
	}
	up, down := false, false
	for _, l := range locs {
		from := l[0] - 30
		if from < 0 {
			from = 0
		}
		if reLess.MatchString(t[from:l[0]]) {
			down = true
		} else {
			up = true
		}
	}
	return up && down
}
