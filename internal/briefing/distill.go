package briefing

import (
	"fmt"
	"regexp"
	"strings"

	"afked/internal/intel"
)

// Distill (founder, 2026-12-12): the 30-second catch-up sums up what
// changed, it doesn't shorten it. "Mage and Priest absorbs, Warlock Drain
// Life buffed", not "Mage Ice Barrier buffed" (the first line of five).
// Changes are grouped by who they're for (a class, consumables, a raid's
// enemies), each group named by what its changes have in common. The
// sizes and every change stay further down (the patch section and cards).
//
// The result reads "Buffed: Mage and Priest absorbs, Warlock Drain Life ·
// Nerfed: Shaman Stormstrike · Easier: Hyjal Summit". "" when the story
// has fewer than two balance changes.
func Distill(facts []intel.Fact, pins ...string) string { return distill(facts, true, "", pins...) }

// distill: wow turns on classes and raid encounters (WoW's notes are laid
// out by class and by raid); place is the headline's raid or dungeon.
func distill(facts []intel.Fact, wow bool, place0 string, pins ...string) string {
	type group struct {
		key, class, place string
		consum, enemy     bool
		abilities         []string
		themes            map[string]int
		n                 int
	}
	var buffs, nerfs, easier, harder, encounters []*group
	find := func(list *[]*group, key string) *group {
		for _, g := range *list {
			if g.key == key {
				return g
			}
		}
		g := &group{key: key, themes: map[string]int{}}
		*list = append(*list, g)
		return g
	}
	lastClass, lastPlace := "", place0
	inEncounter := place0 != ""
	total := 0
	for _, f := range facts {
		if f.Kind != "buff" && f.Kind != "nerf" {
			continue
		}
		subj := summarySubject(f)
		if subj == "" {
			continue
		}
		total++
		text := f.Text
		class, place := "", ""
		if wow {
			class = classIn(subj)
			if class == "" {
				class = classIn(text)
			}
			place = placeIn(text)
		}
		switch {
		case class != "":
			lastClass, inEncounter = class, false
		case wow && (place != "" || reEnemy.MatchString(text) || reDungeonPath.MatchString(text) || (lastPlace != "" && reNPCAbility.MatchString(text))):
			inEncounter = true
			lastClass = ""
		}
		if place != "" {
			lastPlace = place
		}
		th := themeOf(subj + " " + text)
		switch {
		case inEncounter:
			// A raid's or dungeon's enemies: less damage or health, or a
			// longer cooldown, makes it easier for players, whatever the
			// notes call it.
			pl := firstNonEmptyS(lastPlace, "enemies")
			g := find(&encounters, "enc:"+pl)
			g.place, g.enemy = pl, true
			g.n++
			low, high := reLowered.MatchString(text), reRaised.MatchString(text)
			if reCDWord.MatchString(text) {
				low, high = high, low
			}
			switch {
			case low && !high:
				g.themes["easier"]++
			case high && !low:
				g.themes["harder"]++
			}
		case reConsumable.MatchString(subj):
			list := &buffs
			if f.Kind == "nerf" {
				list = &nerfs
			}
			g := find(list, "consumables")
			g.consum = true
			g.n++
			g.themes[strings.ToLower(firstWord(subj))]++
		default:
			if class == "" && wow {
				class = lastClass
			}
			list := &buffs
			if f.Kind == "nerf" {
				list = &nerfs
			}
			key := "cls:" + class
			if class == "" {
				key = "one:" + strings.ToLower(subj)
				if th == "pets" {
					key = "theme:pets"
				}
			}
			g := find(list, key)
			g.class = class
			g.n++
			g.themes[th]++
			if key == "theme:pets" {
				if t := themeOf(regexp.MustCompile(`(?i)\bpets?\b`).ReplaceAllString(subj+" "+text, "")); t != "" && !contains(g.abilities, t) {
					g.abilities = append(g.abilities, t)
				}
			} else if class == "" {
				g.abilities = append(g.abilities, plainName(subj))
			} else {
				g.abilities = append(g.abilities, abilityName(subj, class))
			}
		}
	}
	if total < 2 {
		return ""
	}
	tuned := []*group{}
	for _, g := range encounters {
		switch e, h := g.themes["easier"], g.themes["harder"]; {
		case e > h:
			easier = append(easier, g)
		case h > e:
			harder = append(harder, g)
		default:
			tuned = append(tuned, g)
		}
	}
	theme := func(g *group) string {
		if len(g.themes) == 1 {
			for t := range g.themes {
				return t
			}
		}
		return ""
	}
	phrase := func(list []*group) []string {
		var out []string
		used := map[*group]bool{}
		for _, g := range list {
			if used[g] {
				continue
			}
			used[g] = true
			switch {
			case g.enemy:
				out = append(out, g.place)
			case g.consum:
				var ts []string
				for _, t := range []string{"health", "mana", "duration", "cost"} {
					if g.themes[t] > 0 {
						ts = append(ts, t)
					}
				}
				if len(ts) == 0 {
					out = append(out, "consumables")
				} else {
					out = append(out, "consumable "+joinAnd(ts))
				}
			case g.key == "theme:pets":
				if len(g.abilities) > 0 {
					out = append(out, "pet "+joinAnd(g.abilities))
				} else {
					out = append(out, "pets")
				}
			case g.class == "":
				out = append(out, g.abilities[0])
			default:
				t := theme(g)
				// Classes whose changes share a theme read as one ("Mage and
				// Priest absorbs") when one of them changed several things.
				if t != "" && t != "damage" {
					classes := []string{g.class}
					several := len(g.abilities) > 1
					for _, h := range list {
						if !used[h] && h.class != "" && !h.enemy && !h.consum && theme(h) == t {
							used[h] = true
							classes = append(classes, h.class)
							several = several || len(h.abilities) > 1
						}
					}
					if several || len(classes) > 1 {
						out = append(out, joinAnd(classes)+" "+t)
						continue
					}
				}
				switch {
				case len(g.abilities) == 1:
					out = append(out, g.class+" "+g.abilities[0])
				case len(g.abilities) == 2:
					out = append(out, g.class+" "+g.abilities[0]+" and "+g.abilities[1])
				default:
					out = append(out, fmt.Sprintf("%s (%d changes)", g.class, len(g.abilities)))
				}
			}
		}
		out = pinnedFirst(out, pins) // a pinned class first (nothing dropped)
		if len(out) > 4 {
			out = append(out[:3], fmt.Sprintf("%d more", len(out)-3))
		}
		return out
	}
	var parts []string
	add := func(label string, list []*group) {
		if p := phrase(list); len(p) > 0 {
			parts = append(parts, label+": "+strings.Join(p, ", "))
		}
	}
	add("Buffed", buffs)
	add("Nerfed", nerfs)
	add("Easier", easier)
	add("Harder", harder)
	add("Retuned", tuned)
	return strings.Join(parts, " · ")
}

// DistillStory: Distill for a story, its headline's changes first.
func DistillStory(s Story, pins ...string) string {
	s = withKinds(s)
	// WoW's notes: by the game, or by lines that start with a class.
	wow := strings.Contains(strings.ToLower(s.GameKey), "wow")
	if s.GameKey == "" { // a story without its game (tests, imports): read the lines
		for _, f := range s.Facts {
			wow = wow || classIn(f.Text) != ""
		}
	}
	pl := ""
	if wow && reRaidWord.MatchString(s.Title) {
		pl = placeIn(s.Title) // "Raid Nerfs to Barrow Deeps and Hyjal Summit"
	}
	// The notes' own order: a line without a class belongs to the heading
	// above it (moving the headline's line first filed Anara Chillwind's
	// Lunar Fire under Warlock).
	return distill(s.Facts, wow, pl, pins...)
}

// plainName: a change's subject without its trailing stat words, when a
// name is left ("Sentinel Strike shield throw damage" → "Sentinel Strike
// shield throw"; "The vehicle's Secondary Weapon (Stun Grenade) damage"
// keeps "Weapon").
func plainName(subj string) string {
	a := strings.Join(strings.Fields(regexp.MustCompile(`\s*\([^)]*\)`).ReplaceAllString(subj, "")), " ")
	a = strings.TrimSpace(reAbilityLead.ReplaceAllString(a, ""))
	if b := strings.TrimSpace(reDamageTail.ReplaceAllString(a, "")); len(strings.Fields(b)) >= 2 {
		return b
	}
	return a
}

// summarySubject: what a change is to, as the summary names it.
func summarySubject(f intel.Fact) string {
	subj := intel.ChangeSubject(f.Text)
	q := intel.Quantify(f)
	if subj == "" || (q.Subject != "" && len(q.Subject) < len(subj) && strings.HasPrefix(strings.ToLower(subj), strings.ToLower(q.Subject))) || reGrantedFrom.MatchString(f.Text) {
		subj = firstNonEmptyS(q.Subject, subj)
	}
	if i := strings.LastIndexAny(subj, "○●•◦"); i >= 0 {
		subj = subj[i:]
	}
	subj = strings.TrimSpace(strings.TrimLeft(subj, "○●•◦-–*· "))
	subj = strings.TrimSpace(strings.TrimRight(reVerbLead.ReplaceAllString(subj, ""), ":"))
	subj = strings.Join(strings.Fields(subj), " ")
	if subj == "" || reHeadingSubj.MatchString(subj) || genericSubject(subj) || reNotName.MatchString(subj) || reNotSubjectD.MatchString(subj) {
		return ""
	}
	if r := []rune(subj)[0]; r >= 'a' && r <= 'z' && (len(strings.Fields(subj)) > 3 || len(strings.Fields(subj)) == 1) {
		return "" // "against ballistic shield Operators is": a sentence's middle
	}
	// "Clash: Slowdown strength when running away": the operator or hero.
	if i := strings.Index(subj, ": "); i > 0 && len(strings.Fields(subj[:i])) <= 2 && len(strings.Fields(subj[i+2:])) >= 2 && classIn(subj) == "" {
		subj = subj[:i]
	}
	return subj
}

var (
	wowClasses    = []string{"Death Knight", "Demon Hunter", "Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock", "Monk", "Druid", "Evoker"}
	reEnemy       = regexp.MustCompile(`(?i)\b(enem(y|ies)|boss(es)?)\b`)
	reNPCAbility  = regexp.MustCompile(`\w[’']s\s+[A-Z]`) // "Deepscar Hunter's Rend Flesh", inside a raid only
	reCDWord      = regexp.MustCompile(`(?i)\b(cooldown|cast time|interval)\b`)
	reDungeonPath = regexp.MustCompile(`^(Dungeons and Raids|Raids|Dungeons)\b`)
	rePlace       = regexp.MustCompile(`\b((?:[A-Z][a-z’']+ ){0,2}(?:Deeps|Summit|Lair|Hold|Keep|Spire|Depths|Sanctum|Citadel|Temple|Caverns?|Peak|Halls?|Molten Core|Vault|Crypts?|Barrows?|Raid))\b`)
	reNotSubjectD = regexp.MustCompile(`(?i)^(reminder|unlock|note|tip)\b|\b(is|are|was|were)$|\bpatch\b|\bexpansion$|\bwhich\b|\d+\.\d+\s*ptr`)
	reRaidWord    = regexp.MustCompile(`(?i)\b(raids?|dungeons?)\b`)
	reDamageTail  = regexp.MustCompile(`(?i)\s+(damage|healing|value|amount)$`)
	reLowered     = regexp.MustCompile(`(?i)\b(reduced|decreased|lowered|less)\b`)
	reRaised      = regexp.MustCompile(`(?i)\b(increased|raised|more)\b`)
	reConsumable  = regexp.MustCompile(`(?i)\b(potions?|food|drinks?|bandages?|elixirs?|flasks?|consumables?|scrolls?)\b`)
	reStatTail    = regexp.MustCompile(`(?i)(\s+(base|points?|weapon|damage|healing|per|stack|cooldown|duration|cost|health|mana|bonus|chance|initial|hit|amount|value|scaling))+$`)
	reAbilityLead = regexp.MustCompile(`(?i)^(damage|healing|cost|cooldown)\s+(on|of|for)\s+(all\s+ranks\s+of\s+)?`)
	themeWords    = []struct {
		re    *regexp.Regexp
		theme string
	}{
		{regexp.MustCompile(`(?i)\b(barrier|shield|ward|absorb\w*)\b`), "absorbs"},
		{regexp.MustCompile(`(?i)\bpets?\b`), "pets"},
		{regexp.MustCompile(`(?i)\b(heal|heals|healing|healed|mend|renew|rejuvenation)\b`), "healing"},
		{regexp.MustCompile(`(?i)\bcooldowns?\b`), "cooldowns"},
		{regexp.MustCompile(`(?i)\bhealth\b`), "health"},
		{regexp.MustCompile(`(?i)\bdamage\b`), "damage"},
	}
)

// classIn: the class a line is for: its first word(s) ("Mage Ice
// Barrier", "Druid: Lacerate", "Classes Priest …") or "(Shaman quest
// reward)". Never an NPC's name ("Deepscar Hunter's Rend Flesh").
func classIn(t string) string {
	t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "Classes "))
	lt := strings.ToLower(t)
	for _, c := range wowClasses {
		lc := strings.ToLower(c)
		if strings.HasPrefix(lt, lc+" ") || strings.HasPrefix(lt, lc+":") || strings.HasPrefix(lt, lc+"s ") || strings.Contains(lt, "("+lc+" ") {
			rest := t[len(c):]
			if strings.HasPrefix(rest, "’s") || strings.HasPrefix(rest, "'s") {
				continue
			}
			return c
		}
	}
	return ""
}

// placeIn: the raids or dungeons a line or headline names ("Barrow Deeps
// and Hyjal Summit"); never the word "Raid" itself ("Forever Raid").
func placeIn(t string) string {
	var out []string
	for _, m := range rePlace.FindAllString(t, -1) {
		m = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(m, "Raids "), "Dungeons "))
		if strings.HasSuffix(m, "Raid") || m == "" {
			continue
		}
		out = append(out, m)
	}
	return joinAnd(out)
}

func themeOf(t string) string {
	for _, w := range themeWords {
		if w.re.MatchString(t) {
			return w.theme
		}
	}
	return ""
}

// abilityName: "Druid: Lacerate weapon damage per stack" → "Lacerate".
func abilityName(subj, class string) string {
	a := subj
	if class != "" {
		a = regexp.MustCompile(`(?i)\b`+class+`s?\b:?`).ReplaceAllString(a, "")
	}
	a = strings.TrimSpace(regexp.MustCompile(`\s*\([^)]*\)`).ReplaceAllString(a, ""))
	a = strings.TrimSpace(reAbilityLead.ReplaceAllString(strings.ReplaceAll(a, "Classes ", ""), ""))
	a = strings.Join(strings.Fields(a), " ")
	if b := strings.TrimSpace(reStatTail.ReplaceAllString(a, "")); b != "" {
		a = b
	}
	return strings.Trim(a, " :")
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

func joinAnd(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
