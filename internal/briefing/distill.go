package briefing

import (
	"fmt"
	"regexp"
	"sort"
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
	lastSrc := ""
	for _, f := range facts {
		if f.Kind != "buff" && f.Kind != "nerf" {
			continue
		}
		// A new article starts with no class or place of its own: a
		// section heading in one report never labels another report's
		// lines (BACKLOG P0-1: "Druid Arcane Shot").
		if f.Src != "" && lastSrc != "" && f.Src != lastSrc {
			lastClass, lastPlace, inEncounter = "", place0, place0 != ""
		}
		if f.Src != "" {
			lastSrc = f.Src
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
			// The ability's own class beats the line above's (BACKLOG P0-1:
			// "Druid Arcane Shot"), but never on a boss's line: a Brute's
			// Cleave or a boss's Blizzard isn't a player class.
			if class == "" && !inEncounter && !reNPCAbility.MatchString(text) && placeIn(text) == "" && !reEnemy.MatchString(text) {
				class = AbilityClass(subj + " " + text)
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
					// Name what changed, not a tally (v0.93.4 QA B15:
					// "▲ Paladin (3 changes)" said nothing).
					out = append(out, fmt.Sprintf("%s %s, %s and %d more", g.class, g.abilities[0], g.abilities[1], len(g.abilities)-2))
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
			sep := ": "
			if label == "▲" || label == "▼" {
				sep = " " // an arrow, never the word (audit 2026-12-14 P0-5)
			}
			parts = append(parts, label+sep+strings.Join(p, ", "))
		}
	}
	// A short patch: every change with its numbers, as What's New has them
	// (audit 2026-12-14 P0-5: "Catch Up reuses numbers already extracted").
	if q := sizedChanges(facts); q != "" && !wow {
		return q // WoW's notes group by class and raid instead
	}
	add("▲", buffs)
	add("▼", nerfs)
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

// sizedChanges: outside WoW (whose notes group by class and raid), each
// change that names something, with its numbers when the source gives
// them, three a side and "N more" ("▲ Akshan: Damage 8 → 12 (+50%) · ▼
// Kai'Sa: Damage 40 → 35 (−12%)"; audit 2026-12-14 P0-5). "" for fewer
// than two.
func sizedChanges(facts []intel.Fact) string {
	var up, down []string
	seen := map[string]bool{}
	for _, f := range facts {
		if f.Kind != "buff" && f.Kind != "nerf" {
			continue
		}
		q := intel.Quantify(f)
		subj := summarySubject(f)
		if subj == "" {
			continue // names nothing: dropped (audit P0-5)
		}
		subj = stripRoleLabel(subj)
		line := subj
		if q.Numeric {
			// With numbers, say what the numbers are ("Groot: Thorned
			// Spores damage 10 → 12", not "Groot 10 → 12").
			full := strings.TrimRight(stripRoleLabel(strings.Join(strings.Fields(q.Subject), " ")), ": ")
			if full != "" && len(full) > len(subj) && strings.HasPrefix(strings.ToLower(full), strings.ToLower(subj)) && len([]rune(full)) <= 48 {
				line = full
			} else if what := changedWhat(f.Text); what != "" {
				// "Hero: Increase Sentinel Strike shield throw damage from
				// 45 to 50": the hero and what changed (QA v0.94.5: Marvel
				// Rivals' lines said only "VANGUARD, Captain America").
				line = strings.TrimRight(subj, ": ") + ": " + what
			}
			line = strings.TrimRight(line, ": ")
			if v := q.Values(); v != "" {
				line += " " + v
			}
			if pl := q.PctLabel(); pl != "" {
				line += " (" + pl + ")"
			}
		}
		k := strings.ToLower(line)
		if seen[k] {
			continue
		}
		seen[k] = true
		if f.Kind == "buff" {
			up = append(up, line)
		} else {
			down = append(down, line)
		}
	}
	// A bare name beside a sized change to the same thing says nothing
	// more (Slay the Spire 2: "▼ Fool" over "▼ Fool 20 → 16").
	bare := func(xs []string) []string {
		var out []string
		for _, x := range xs {
			dup := false
			for _, o := range append(append([]string{}, up...), down...) {
				dup = dup || (o != x && strings.HasPrefix(o, x+" ") && reAnyDigit.MatchString(o))
			}
			if !dup {
				out = append(out, x)
			}
		}
		return out
	}
	up, down = bare(up), bare(down)
	// Sized changes first: the three shown carry their numbers.
	sized := func(xs []string) []string {
		sort.SliceStable(xs, func(i, j int) bool { return reAnyDigit.MatchString(xs[i]) && !reAnyDigit.MatchString(xs[j]) })
		return xs
	}
	up, down = sized(up), sized(down)
	if len(up)+len(down) < 2 {
		return ""
	}
	// One change a line, each with its arrow (QA v0.94.5: "one line each").
	var parts []string
	list := func(mark string, xs []string) {
		for k, x := range xs {
			if k == 3 {
				parts[len(parts)-1] += fmt.Sprintf(" (+%d more)", len(xs)-3)
				return
			}
			parts = append(parts, mark+" "+x)
		}
	}
	list("▲", up)
	list("▼", down)
	return strings.Join(parts, " · ")
}

// reRoleLabel: a notes section's all-caps label run into the subject
// ("VANGUARD, Captain America", "DUELIST, Black Cat").
var reRoleLabel = regexp.MustCompile(`^[A-Z][A-Z&/ ]{2,}[A-Z],\s+([A-Z0-9][^,]*[a-z].*)$`)

func stripRoleLabel(s string) string {
	if m := reRoleLabel.FindStringSubmatch(strings.TrimSpace(s)); m != nil {
		return m[1]
	}
	return s
}

// reChangedWhat: "…: Increase Sentinel Strike shield throw damage from 45
// to 50" → "Sentinel Strike shield throw damage".
var reChangedWhat = regexp.MustCompile(`(?i):\s*(?:[^:,]{0,60},\s*)?(?:increase[sd]?|reduce[sd]?|decrease[sd]?|raise[sd]?|lower(?:s|ed)?|adjust(?:s|ed)?|change[sd]?|buff(?:s|ed)?|nerf(?:s|ed)?)\s+(?:the\s+)?(.+?)\s+(?:from|to)\s+[-+]?\d`)

// changedWhat: what a "Verb X from a to b" change changes, in at most six
// words; "" when the line isn't worded that way.
func changedWhat(text string) string {
	m := reChangedWhat.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	w := strings.Fields(m[1])
	if len(w) > 6 {
		return strings.Join(w[:6], " ") + "…"
	}
	return strings.Join(w, " ")
}

// GoodSubject: a change's subject a line can lead with (audit 2026-12-14
// P0-5, one check for every summary): it names something, isn't a
// sentence's middle ("that the resource costs…", "Bike Horn: We’ve"), and
// isn't a bare label ("Buffed").
func GoodSubject(subj string) bool {
	s := strings.TrimSpace(subj)
	if s == "" || reFragment.MatchString(s) || reKindWord.MatchString(s) || strings.Contains(s, " and and ") || reNotASubjectPQ.MatchString(s) {
		return false
	}
	if r := []rune(s)[0]; r >= 'a' && r <= 'z' && len(strings.Fields(s)) > 2 {
		return false // lower-case and long: the middle of a sentence
	}
	if strings.HasSuffix(strings.ToLower(s), " is") || strings.HasSuffix(strings.ToLower(s), " are") || strings.HasSuffix(s, " and") {
		return false
	}
	if reProseSubject.MatchString(s) {
		return false
	}
	return NamesSomething(s)
}

// reProseSubject: a press story's sentence, not a change's subject (QA
// v0.94.6-RC2: GamesRadar+ quotes became "▼ Blizzard claims the WoW",
// "The Wild King, who", "A hard-hitting boss that").
var reProseSubject = regexp.MustCompile(`(?i)\b(claims?|says?|said|who|whom|which|according|reportedly|supposedly|apparently|forums?|posted|sums?)\b|^(a|an) |\b(that|the|of|to)$`)

var reKindWord = regexp.MustCompile(`(?i)^(buffed|nerfed|buffs|nerfs|changes|fixes|adjusted|also)$|we[’']ve|we[’']re|\bwe\b`)

// NamesSomething: a change's subject names a thing (a hero, a weapon, an
// ability), not only generic stat words (audit 2026-12-14 P0-5: "Wall
// Damage", "Maximum Damage", "fog density", "The vehicle's Secondary
// Weapon", "Even further back, we had also" named nothing).
func NamesSomething(subj string) bool {
	for _, w := range strings.FieldsFunc(strings.ToLower(subj), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '\'' || r == '-' || r > 127)
	}) {
		w = strings.TrimSuffix(strings.TrimSuffix(w, "'s"), "’s")
		if len(w) >= 2 && !genericWords[w] {
			return true
		}
	}
	return false
}

var genericWords = map[string]bool{}

var (
	reFragment    = regexp.MustCompile(`(?i)\b(you|your|we|our|us|they|their|has|have|had|applied|includes?|including|which|video|channel|youtube|stream|article|post|announced|mentioned|ptr)\b|^(that|this|these|those|there|here|it|in|on|at|for|with|as|if|when|while|after|before)\b`)
	reHeadingLead = regexp.MustCompile(`^(Classes|Class Changes|General|Items|Systems|Gameplay|Balance|Heroes|Agents|Champions|Legends|Weapons)\s+`)
)

func init() {
	for _, w := range strings.Fields(`the a an of to and or for in on at by with from into this that its it we had also even further back
		damage dmg maximum max minimum min base bonus total wall time times duration cooldown cd range speed rate fire firing health hp armor armour
		reload recoil spread accuracy ads sprint movement move mobility handling stability magazine mag size ammo capacity radius area aoe effect effects
		vehicle vehicles vehicle's secondary primary weapon weapons gun guns ability abilities item items
		fog density brightness first draw pick-up pickup deploy deployment enter exit initialization state disabled enabled general overall
		value values amount number scaling ratio multiplier falloff headshot body limb critical crit chance per stack stacks level levels rank ranks
		cost costs price resource tick ticks interval delay window threshold cap caps limit limits new old now
		taken dealt received healing heal shield shields hits hit required`) {
		genericWords[w] = true
	}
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
	subj = strings.TrimSpace(reHeadingLead.ReplaceAllString(subj, ""))
	if !GoodSubject(subj) {
		return "" // a sentence, not a name (audit 2026-12-14: "Blizzard has applied", "video on Dave on Dev's YouTube channel")
	}
	if subj == "" || reHeadingSubj.MatchString(subj) || genericSubject(subj) || reNotName.MatchString(subj) || reNotSubjectD.MatchString(subj) || !NamesSomething(subj) {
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

// reNotASubjectPQ: a patch name or a technical limit is never "the biggest
// buff" (PQ-14, 2026-12-14: Space Marine 2 "Hotfix 16.1 (+10%)",
// Factorio "Modding 32 → 255 (+697%)").
var reNotASubjectPQ = regexp.MustCompile(`(?i)^(hotfix|patch|update|version|build|season|v)\s*\d|\bmod(s|ding)?\b|\blimits?\b|\bmax(imum)? players\b|\bconvars?\b|\bserver\b`)
