package buildlab

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Talent stats (founder, 2026-12-12: "a stat thing on the side when I make
// a build on how much it increases these stats, and compare it to other
// builds"). Read from Blizzard's own talent text at the rank you hold:
// "Increases the critical strike chance of your Arcane spells by 6%"
// becomes "Arcane spells: critical strike chance +6%". Only the effects
// the text states as a number; nothing is estimated. Abilities, procs and
// temporary effects are not stats and aren't counted.

// StatLine is one stat a build changes.
type StatLine struct {
	Label  string   // "Critical strike chance (Arcane spells)"
	Value  float64  // signed
	Unit   string   // "%", "s", "yd", "" (points)
	From   []string // "Arcane Impact 3/3"
	Detail string   // a condition the text states ("while a shield is equipped")
	More   string   // the same stat in another unit ("+70" beside "+6%")
}

// Text: "+6%", "−0.5 s", "+20".
func (l StatLine) Text() string { return joinMore(FormatStat(l.Value, l.Unit), l.More) }

// FormatStat signs and units a value.
func FormatStat(v float64, unit string) string {
	sign := "+"
	if v < 0 {
		sign = "−"
	}
	n := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	switch unit {
	case "%":
		return sign + n + "%"
	case "":
		return sign + n
	}
	return sign + n + " " + unit
}

var (
	reStatClause = regexp.MustCompile(`(?i)^(increases|improves|reduces|decreases|lowers)\s+(.+?)\s+by\s+(\d+(?:\.\d+)?)\s*(%|sec|seconds?|min|yards?|yds?)?(.*)$`)
	reAndNext    = regexp.MustCompile(`(?i)\s+and\s+((?:increases|improves|reduces|decreases)\s+)?((?:your|the|all|its)\b[^,.]*?\s+by\s+\d+(?:\.\d+)?\s*(?:%|sec|min|yards?)?.*)$`)
	reNotStat    = regexp.MustCompile(`(?i)\b(for (the next )?\d+ sec|when activated|your next|after (being|dealing|any)|lasts \d|chance to (stun|freeze|immobilize|silence|daze))\b`)
	reCondition  = regexp.MustCompile(`(?i)\b(while [^,.]+|against [^,.]+|when [^,.]+|in [A-Z][a-z]+ (stance|form))`)
)

// talentStats reads one talent's text at a rank.
func talentStats(name, text string, rank, max int) []StatLine {
	from := fmt.Sprintf("%s %d/%d", name, rank, max)
	var out []StatLine
	text = strings.ReplaceAll(text, " by of ", " of ") // Blizzard's own typo (Booming Voice)
	for _, sent := range strings.Split(strings.ReplaceAll(text, "\n", " "), ". ") {
		sent = strings.TrimSpace(strings.TrimSuffix(sent, "."))
		if sent == "" || reNotStat.MatchString(sent) {
			continue
		}
		verb, prevScope := "", ""
		for _, part := range splitAnd(sent) {
			if !reStatClause.MatchString(part) {
				if verb == "" {
					continue
				}
				part = verb + " " + part
			}
			m := reStatClause.FindStringSubmatch(part)
			if m == nil {
				continue
			}
			verb = m[1]
			v, _ := strconv.ParseFloat(m[3], 64)
			if neg := strings.ToLower(m[1]); neg == "reduces" || neg == "decreases" || neg == "lowers" {
				v = -v
			}
			unit := strings.ToLower(m[4])
			switch {
			case strings.HasPrefix(unit, "sec"):
				unit = "s"
			case unit == "min":
				unit = "min"
			case strings.HasPrefix(unit, "y"):
				unit = "yd"
			}
			label := statLabel(m[2])
			if label == "" {
				continue
			}
			// "…cooldown of your Fire Blast spell by 2 sec and increases its
			// range by 15 yards": "its" is the first clause's subject.
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(m[2])), "its ") && prevScope != "" && !strings.Contains(label, "(") {
				label += " (" + prevScope + ")"
			}
			if i := strings.Index(label, " ("); i > 0 {
				prevScope = strings.TrimSuffix(label[i+2:], ")")
			}
			label = strings.Replace(label, "Damage you deal", "Damage", 1)
			l := StatLine{Label: label, Value: v, Unit: unit, From: []string{from}}
			tail := m[5]
			if i := strings.Index(strings.ToLower(tail), " and "); i >= 0 {
				tail = tail[:i] // the condition of this clause only
			}
			if c := reCondition.FindString(tail); c != "" {
				l.Detail = strings.TrimSpace(c)
			}
			out = append(out, l)
		}
	}
	return out
}

// splitAnd: "Increases X by 3% and your Y by 3%" → two clauses.
func splitAnd(s string) []string {
	if loc := reAndNext.FindStringSubmatchIndex(s); loc != nil {
		second := s[loc[4]:loc[5]]
		if loc[2] >= 0 {
			second = s[loc[2]:loc[3]] + second // its own verb
		}
		return []string{s[:loc[0]], second}
	}
	return []string{s}
}

var (
	reScope   = regexp.MustCompile(`(?i)^(.+?)\s+(?:of|with|for|from|granted by)\s+(?:your\s+|all\s+your\s+|all\s+)?(.+)$`)
	reScopeBy = regexp.MustCompile(`(?i)^(.+?)\s+(?:done|dealt|generated|caused|granted|absorbed)\s+by\s+(?:your\s+)?(.+)$`)
)

// statLabel: "the critical strike chance of your Arcane spells" →
// "Critical strike chance (Arcane spells)"; "your Intellect" → "Intellect".
func statLabel(what string) string {
	w := strings.TrimSpace(what)
	for _, p := range []string{"the ", "your ", "all your ", "all ", "its "} {
		w = strings.TrimPrefix(w, p)
		w = strings.TrimPrefix(w, strings.Title(p))
	}
	w = strings.ReplaceAll(w, "chance to get a critical strike", "critical strike chance")
	w = strings.ReplaceAll(w, "chance to hit", "hit chance")
	if strings.HasPrefix(strings.ToLower(w), "target's") || len(w) > 70 {
		return "" // effects on others, or a sentence we can't name cleanly
	}
	stat, scope := w, ""
	if m := reScopeBy.FindStringSubmatch(w); m != nil {
		stat, scope = m[1], m[2] // "damage done by your Fire spells", "Cone of Cold" kept whole
	} else if m := reScope.FindStringSubmatch(w); m != nil {
		stat, scope = m[1], m[2]
	}
	if strings.HasPrefix(strings.ToLower(stat), "the ") {
		stat = stat[4:]
	}
	stat = strings.TrimSpace(strings.TrimPrefix(stat, "done"))
	stat = strings.TrimSuffix(stat, " done")
	if stat == "" {
		return ""
	}
	out := strings.ToUpper(stat[:1]) + stat[1:]
	if scope != "" {
		out += " (" + scope + ")"
	}
	return out
}

// TalentStats: every stat a Forever build changes, added up by stat.
func (d *ClassicData) TalentStats(a CAlloc) []StatLine {
	c := d.Class(a.Class)
	if c == nil {
		return nil
	}
	byKey := map[string]*StatLine{}
	var order []string
	for _, t := range c.Trees {
		for _, id := range t.Nodes {
			r := a.Rank[id]
			n := d.Nodes[id]
			if r <= 0 || n == nil || len(n.Opts) == 0 {
				continue
			}
			op := n.Opts[0]
			if r > len(op.Desc) {
				continue
			}
			for _, l := range talentStats(op.Name, op.Desc[r-1], r, n.Max) {
				k := l.Label + "|" + l.Unit + "|" + l.Detail
				if e := byKey[k]; e != nil {
					e.Value += l.Value
					e.From = append(e.From, l.From...)
					continue
				}
				l := l
				byKey[k] = &l
				order = append(order, k)
			}
		}
	}
	out := make([]StatLine, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// StatDiff is one row of a comparison.
type StatDiff struct {
	Label, Unit, Detail string
	A, B                float64
	TA, TB              string // each side as it reads ("+6% · +70"; "" for none)
	Mixed               bool   // the sides aren't one number in one unit: no difference
}

// CompareStats lines up two builds' stats (missing = 0), one row per stat
// whatever its units (audit 2026-12-14 v0.81.1).
func CompareStats(a, b []StatLine) []StatDiff {
	idx := map[string]int{}
	var out []StatDiff
	key := func(l StatLine) string { return l.Label + "|" + l.Detail }
	for _, l := range a {
		idx[key(l)] = len(out)
		out = append(out, StatDiff{Label: l.Label, Unit: l.Unit, Detail: l.Detail, A: l.Value, TA: l.Text(), Mixed: l.More != ""})
	}
	for _, l := range b {
		if i, ok := idx[key(l)]; ok {
			d := &out[i]
			d.TB = l.Text()
			if l.Unit != d.Unit || l.More != "" || d.Mixed {
				d.Mixed = true
			} else {
				d.B = l.Value
			}
			continue
		}
		out = append(out, StatDiff{Label: l.Label, Unit: l.Unit, Detail: l.Detail, B: l.Value, TB: l.Text(), Mixed: l.More != ""})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// AllocFromTalents: a top-player build (talent IDs and ranks, as the
// weekly Warcraft Logs job publishes them) as a Forever allocation.
func (d *ClassicData) AllocFromTalents(className string, talents map[int]int) (CAlloc, bool) {
	c := d.ClassByName(className)
	if c == nil {
		return CAlloc{}, false
	}
	a := CAlloc{Class: c.ID, Rank: map[int]int{}}
	for _, t := range c.Trees {
		for _, id := range t.Nodes {
			n := d.Nodes[id]
			if n == nil {
				continue
			}
			for _, op := range n.Opts {
				if r := talents[op.Talent]; r > 0 {
					a.Rank[id] = min(r, n.Max)
				}
			}
		}
	}
	return a, len(a.Rank) > 0
}
