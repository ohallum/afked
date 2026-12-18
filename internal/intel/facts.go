package intel

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"afked/internal/sources"
)

var (
	reBuff = regexp.MustCompile(`(?i)\b(buff(ed|s)?|increased?|improved?|raised|boosted|stronger|now deals more|faster|extended)\b`)
	// reBuffNoun: "buff" as the name of an aura, not a change ("the NPC
	// will gain the Winter Veil Fright buff", "once the buff wears off":
	// WoW's Winter Veil post read as a class buff, QA v0.94.3).
	reBuffNoun = regexp.MustCompile(`(?i)\b(?:(?:gains?|gets?|grants?|receives?|has|have|the|a|an|this|that|its|their|your)\s+(?:[^\s,.;]+\s+){0,4}buff(?:s)?\b(?:\s+(?:wears off|expires|lasts|ends))?|buff(?:s)?\s+(?:wears off|expires|lasts|ends))`)
	reNerf     = regexp.MustCompile(`(?i)\b(nerf(ed|s)?|reduced?|decreased?|lowered|weaker|slower|shortened|removed)\b`)
	// Update classification (intelligence upgrade §14): visual, performance,
	// quality-of-life and new content are not gameplay buffs or nerfs.
	reFixLead      = regexp.MustCompile(`(?i)^\s*(fixed|fixes|fix|resolved|addressed)\b`)
	reVisual       = regexp.MustCompile(`(?i)\b(visual(s|ly)?|lighting|textures?|graphics?|animations?|shaders?|hdr|cosmetics?|skins?|models?|vfx|particle|appearance|looks?|voice ?lines?|voice-?overs?|vo lines?|lines from|dialogue|audio|sound effects?|sfx|music|emotes?|sprays?|player cards?)\b`)
	rePerf         = regexp.MustCompile(`(?i)\b(performance|fps|frame ?rates?|stutter(s|ing)?|memory usage|load(ing)? times?|cpu usage|gpu usage|optimi[sz](ed|ation))\b`)
	reQoL          = regexp.MustCompile(`(?i)\b(quality of life|qol|added an? option|new option|settings? menu|keybinds?|tooltips?|now (shows|displays)|ui (improvements?|changes?))\b`)
	reContent      = regexp.MustCompile(`(?i)\b(new (maps?|modes?|weapons?|heroes|hero|characters?|operators?|events?|seasons?|quests?|zones?|dungeons?|raids?|items?|cards?)|added (a|an|the|new) )`)
	reGameplayStat = regexp.MustCompile(`(?i)\b(damage|health|hp|armor|cooldown|recoil|fire rate|reload|range|speed|duration|ammo|spread|accuracy|dps|heal(ing)?|shield)\b`)
	reFix          = regexp.MustCompile(`(?i)\b(fix(ed|es)?|resolved|addressed|no longer)\b`)
	reReward       = regexp.MustCompile(`(?i)\b(free|rewards?|twitch drops|unlock|claim|bonus|double xp|2xp|cosmetic|skin|bundle|camo|mount|pet|transmog)\b`)
	reUntil        = regexp.MustCompile(`(?i)\b(?:until|through|thru|ends?(?: on)?|ending|before|by)\s+(jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.?\s+(\d{1,2})`)
	reNum          = regexp.MustCompile(`\d`)
	// Stats where less is better: reducing them is a buff.
	// Stats where less is better (tester P0, 2026-12-13, Elden Ring:
	// "Reduced the stamina consumption" is a buff; "Increased the time
	// before an attack can be performed" is a nerf).
	reBadStat = regexp.MustCompile(`(?i)\b(recoil|cooldowns?|spread|bloom|sway|costs?|prices?|cast time|reload( time)?|wind-?up|delay|respawn time|queue times?|downtime|loss|penalty|drop-?off|fall-?off|kick|flinch|debuff|vulnerability|damage taken|(stamina|mana|fp|focus|ammo|energy) (consumption|usage|drain|use)|consumption|recovery time|startup|time before|equip time|stagger taken|recharge( time)?|time (for|to|until) .{0,40}(recharge|refill|charge)|charge time)\b`)
	reLess    = regexp.MustCompile(`(?i)\b(reduced?|decreased?|lowered|shortened|nerf(ed|s)?|removed)\b`)
	reMore    = regexp.MustCompile(`(?i)\b(increased?|raised|extended|buff(ed|s)?|longer|higher)\b`)
)

var (
	reBothWorse  = regexp.MustCompile(`(?i)\b(damage|healing|health|duration|absorb\w*)\b[^.]*?\b(reduced|decreased|lowered)\b[^.]*?\b(cooldown|cost|cast time)\b[^.]*?\bincreased\b`)
	reBothBetter = regexp.MustCompile(`(?i)\b(damage|healing|health|duration|absorb\w*)\b[^.]*?\bincreased\b[^.]*?\b(cooldown|cost|cast time)\b[^.]*?\b(reduced|decreased|lowered)\b`)
)

var months = map[string]time.Month{"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6, "jul": 7, "aug": 8, "sep": 9, "sept": 9, "oct": 10, "nov": 11, "dec": 12}

// extractFacts picks concrete statements from the cluster's highlights
// (verbatim source text): balance changes first, then fixes and rewards.
func extractFacts(c []sources.Item) []Fact { return extractFactsN(c, 10) }

// ReportedSpeech: a press story's sentence that quotes or reports what
// someone said, or narrates ("Blizzard claims the WoW: Forever patch
// \"reduced…\"", "The Wild King, who was supposed to…", "Over on the
// MMO's forums, one sums the situation up"). It is never a fact AFKed
// states as its own (QA v0.94.6-RC2/RC3: GamesRadar+ on WoW Forever's
// catch-up, Patch Notes & Hotfixes and Raids).
func ReportedSpeech(text string) bool {
	if strings.ContainsAny(text, "\"“”") || reReported.MatchString(text) {
		return true
	}
	w := strings.Fields(text)
	if len(w) > 6 {
		w = w[:6]
	}
	return reNarration.MatchString(strings.Join(w, " "))
}

var (
	reReported  = regexp.MustCompile(`(?i)\b(claims?|claimed|says?|said|according to|reportedly|supposedly|apparently|exclaims?|sums? (it|the situation) up|forums?)\b`)
	reNarration = regexp.MustCompile(`(?i)\b(who|whom)\b|^(a|an) `)
)

func extractFactsN(c []sources.Item, max int) []Fact {
	var out []Fact
	seen := map[string]bool{}
	src := "" // the article being read
	add := func(kind, text string) {
		// The same change from two sources (or with/without a "Subject:"
		// prefix) differs only in case and punctuation.
		k := sources.NormTitle(text)
		if i := strings.Index(text, ": "); i > 0 && i < 40 {
			if seen[sources.NormTitle(text[i+2:])] {
				return
			}
		}
		if seen[k] || len(out) >= max {
			return
		}
		seen[k] = true
		out = append(out, Fact{Kind: kind, Text: StripSectionLabel(text), Src: src})
	}
	for _, it := range c {
		src = it.ID
		for _, h := range it.Highlights {
			if JunkLine(h) || (!it.Official && ReportedSpeech(h)) {
				continue
			}
			dir := arrowDirection(h)
			bad := reBadStat.MatchString(h)
			switch {
			case reBothWorse.MatchString(h):
				add("nerf", h) // "damage reduced …, and cooldown increased": worse twice
			case reBothBetter.MatchString(h):
				add("buff", h)
			case reFixLead.MatchString(h) || reSafetyFix.MatchString(h):
				add("fix", h) // "Fixed an issue where damage was reduced" is a fix, not a nerf
			case reVisual.MatchString(h) && !reGameplayStat.MatchString(h):
				add("visual", h) // never a gameplay buff
			case rePerf.MatchString(h) && !reGameplayStat.MatchString(h):
				add("performance", h)
			case reQoL.MatchString(h):
				add("qol", h)
			case reContent.MatchString(h) && dir == 0:
				add("content", h)
			case dir != 0 && !reBuff.MatchString(h) && !reNerf.MatchString(h):
				// "Tibbers Health: 1150 ⇒ 1275" (Riot style, no verb).
				if (dir > 0) != bad {
					add("buff", h)
				} else {
					add("nerf", h)
				}
			case reBadStat.MatchString(h) && reLess.MatchString(h) && !reMore.MatchString(h):
				add("buff", h) // less recoil / shorter cooldown
			case reBadStat.MatchString(h) && reMore.MatchString(h) && !reLess.MatchString(h):
				add("nerf", h)
			case reNerf.MatchString(h) && !reBuff.MatchString(h):
				add("nerf", h)
			case reBuff.MatchString(reBuffNoun.ReplaceAllString(h, "")) && !reNerf.MatchString(h):
				add("buff", h)
			case reFix.MatchString(h):
				add("fix", h)
			case reUntil.MatchString(h):
				add("deadline", h)
			case reReward.MatchString(h):
				add("reward", h)
			case reNum.MatchString(h):
				add("change", h)
			}
		}
	}
	return out
}

// endDate finds "until Dec 20" style deadlines in titles and highlights.
func endDate(c []sources.Item, now time.Time) time.Time {
	for _, it := range c {
		texts := append([]string{it.Title, it.Summary}, it.Highlights...)
		for _, t := range texts {
			m := reUntil.FindStringSubmatch(t)
			if m == nil {
				continue
			}
			mon := months[strings.ToLower(m[1])]
			d, _ := strconv.Atoi(m[2])
			if mon == 0 || d < 1 || d > 31 {
				continue
			}
			pub := it.Published
			if pub.IsZero() {
				pub = now
			}
			end := time.Date(pub.Year(), mon, d, 23, 59, 0, 0, now.Location())
			if end.Before(pub.AddDate(0, 0, -7)) {
				end = end.AddDate(1, 0, 0) // "until Jan 5" written in December
			}
			return end
		}
	}
	return time.Time{}
}

// EndsIn is "Ends today", "Ends in 3 days" or "".
func (st Story) EndsIn(now time.Time) string {
	if st.Ends.IsZero() {
		return ""
	}
	d := int(st.Ends.Sub(now).Hours() / 24)
	switch {
	case d <= 0:
		return "Ends today"
	case d == 1:
		return "Ends tomorrow"
	default:
		return "Ends in " + strconv.Itoa(d) + " days"
	}
}

var (
	reArrowSep = regexp.MustCompile(`⇒|→|->|=>`)
	reNumber   = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
)

// arrowSides reads "Subject : A … ⇒ B …": A is the first number after the
// colon (the base value, not a ratio in brackets), B the first after the arrow.
func arrowSides(h string) (subject string, a, b float64, ok bool) {
	loc := reArrowSep.FindStringIndex(h)
	if loc == nil {
		return "", 0, 0, false
	}
	left, right := h[:loc[0]], h[loc[1]:]
	if i := strings.LastIndex(left, ":"); i >= 0 {
		subject = strings.TrimSpace(left[:i])
		left = left[i+1:]
	}
	la, rb := reNumber.FindString(left), reNumber.FindString(right)
	if la == "" || rb == "" {
		return subject, 0, 0, false
	}
	return subject, num(la), num(rb), true
}

// arrowDirection: +1 when "A ⇒ B" increases, -1 when it decreases, 0 when
// there is no arrow change.
func arrowDirection(h string) int {
	loc := reArrowSep.FindStringIndex(h)
	if loc == nil {
		return 0
	}
	left, right := h[:loc[0]], h[loc[1]:]
	if i := strings.LastIndex(left, ":"); i >= 0 {
		left = left[i+1:]
	}
	// Per-rank values ("50 / 75 / 100"): compare rank by rank, ignoring
	// ratios in brackets; the first difference decides.
	cut := func(s string) string {
		if i := strings.Index(s, "("); i >= 0 {
			return s[:i]
		}
		return s
	}
	l, r := reNumber.FindAllString(cut(left), -1), reNumber.FindAllString(cut(right), -1)
	for i := 0; i < len(l) && i < len(r); i++ {
		switch a, b := num(l[i]), num(r[i]); {
		case b > a:
			return 1
		case b < a:
			return -1
		}
	}
	return 0
}

// EndDate is the stated end of an event/offer in an item ("until Dec 20").
func EndDate(it sources.Item, now time.Time) time.Time { return endDate([]sources.Item{it}, now) }

// reSectionLabel: a patch-notes section heading glued onto a change
// ("Hotfixes: Lacerate weapon damage…", "Developers' notes: …"): it names
// where the line was, not what changed (founder review 2026-12-12).
var reSectionLabel = regexp.MustCompile(`(?i)^(hotfix(es)?|bug ?fixes|fixes|general|developers?[’']? notes|dev notes|patch notes|notes|changes|updates?)\s*:\s+`)

// reCapsHeading: an all-caps heading, a comma, then the named change.
var reCapsHeading = regexp.MustCompile(`^[A-Z][A-Z&/ ]{2,}[A-Z],\s+([A-Z0-9][^:]*[a-z][^:]*:.+)$`)

// StripSectionLabel drops a generic section label from the start of a line.
func StripSectionLabel(s string) string {
	for i := 0; i < 3; i++ { // "Hotfixes: Developers' notes: …" has two
		t := reLeadIn.ReplaceAllString(stripSectionLabel(reSectionLabel.ReplaceAllString(s, "")), "")
		// A notes heading run into the line ("VANGUARD, Captain America:
		// Increase…", "PERKS, Hunter: Decreased…"; QA v0.94.5).
		if m := reCapsHeading.FindStringSubmatch(t); m != nil {
			t = m[1]
		}
		if t == s || len(t) < 12 {
			break
		}
		s = strings.ToUpper(t[:1]) + t[1:]
	}
	return s
}

// reJunkLine: lines that are page furniture, not information: a social
// post's byline glued to its text ("Kris ZierhutIt's for level 60s"), an
// editor's correction.
var (
	reGluedByline = regexp.MustCompile(`^\p{Lu}\p{Ll}+ \p{Lu}\p{Ll}+\p{Lu}\p{Ll}`)
	reEditorNote  = regexp.MustCompile(`(?i)^(this article|editor[’']?s note|update:|correction:|an update to .* has been released|the update will be applied|the (major )?changes include|security and stability improvements|patch notes for|we('|’)ve (just )?released an update)`)
)

// JunkLine reports a highlight that isn't information.
func JunkLine(s string) bool {
	s = strings.TrimSpace(s)
	// A change whose subject was lost ("→ Reduced the stamina…") is never a
	// fact: the summary would read "Buffed: →" (tester P0, 2026-12-13).
	return reGluedByline.MatchString(s) || reEditorNote.MatchString(s) || strings.HasPrefix(s, "→") || strings.HasPrefix(s, "->") || reBoilerplate.MatchString(s)
}

// reBoilerplate: lines every post carries, never a change or a summary
// (PQ-14, 2026-12-14: War Thunder's "Patch notes reflect only key
// changes", a download size, "Please continue leaving feedback", ARK's
// donation-vote rules).
var reBoilerplate = regexp.MustCompile(`(?i)^(report:\s*)?(the )?patch ?notes (reflect|include|list) only|\bdownload size\b|^(please )?(continue|keep) (leaving|sharing|sending) (your )?feedback|\bdonations? with #|\b\$\d+ donations?\b|^you can also discuss this update|^(the )?update (size|will be) (approximately|about|around) \d`)

// reLeadIn: a sentence lead-in before the change itself ("With hotfixes
// that are now live: Barrow Deeps…", "As of today: …").
var reLeadIn = regexp.MustCompile(`(?i)^(with|as of|following|after|in) [^:]{0,40}\b(live|today|now|update|patch|hotfix(es)?|reset|maintenance)\s*:\s+`)

// reSafetyFix: security, crash and stability work is a fix, never a buff
// (PQ-14, 2026-12-14: Civ VI's security hotfix read "1 buff").
var reSafetyFix = regexp.MustCompile(`(?i)\b(security|vulnerabilit(y|ies)|exploit(s|able)?|crash(es|ed|ing)?|stability|freez(e|es|ing)|hang(s|ing)?)\b`)
