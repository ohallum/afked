package sources

import (
	"regexp"
	"strings"
)

// Slot is one line of an actual build: "Muzzle: VT-7 Spiritfire Suppressor".
type Slot struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Loadout slot names across shooters and class-based games. Only lines the
// source itself writes as "Slot: value" are taken; nothing is inferred.
var reSlot = regexp.MustCompile(`(?i)^\s*(muzzle|barrel|optic|sight|scope|underbarrel|magazine|mag|ammunition|ammo( type)?|rear grip|grip|stock|laser|fire mods?|comb|guard|trigger( action)?|bolt|perk ?[1-4]?|perks|perk package|lethal|tactical|field upgrade|wildcard|primary|secondary|melee|equipment|gear|attachments?|talents?|hero talents?|class talents?|spec talents?|trinkets?|stats? priority|weapon|offhand|rune(s)?|keystone|item build|starting items?|core items?|boots|skill order|abilities|augments?)\s*[:–-]\s*(.{2,90})$`)

// reLoadoutTitle: "Best Feng 82 loadout", "Kar98k class setup", "build".
var reLoadoutTitle = regexp.MustCompile(`(?i)\b(loadouts?|class setups?|builds?|attachments|talent builds?|setups?)\b`)

// ExtractLoadout returns the build slots written in an article (HTML or
// text), in order, when it reads like a loadout/build article.
func ExtractLoadout(title, content string) []Slot {
	if !reLoadoutTitle.MatchString(title) || content == "" {
		return nil
	}
	text := reBlockEnd.ReplaceAllString(content, "\n")
	text = reListSplit.ReplaceAllString(text, "\n")
	var out []Slot
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		line = CleanText(line)
		m := reSlot.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := strings.Title(strings.ToLower(strings.TrimSpace(m[1])))
		val := strings.TrimRight(strings.TrimSpace(m[len(m)-1]), ".;,")
		if len(val) < 2 {
			continue
		}
		if seen[name] {
			if len(out) >= 3 {
				break // a second build starts: never mix two builds
			}
			continue
		}
		seen[name] = true
		out = append(out, Slot{Name: name, Value: val})
		if len(out) == 10 {
			break
		}
	}
	if len(out) < 3 {
		return nil // not a real build: a stray "Weapon: ..." line
	}
	return out
}

// reWeaponInTitle: "Best Feng 82 loadout in Warzone" -> "Feng 82".
var reWeaponInTitle = regexp.MustCompile(`(?i)(?:best\s+)?(.{2,40}?)\s+(?:loadout|class setup|build|attachments)\b`)

// LoadoutName is the weapon/class the build is for, from the title.
func LoadoutName(title string) string {
	m := reWeaponInTitle.FindStringSubmatch(title)
	if m == nil {
		return ""
	}
	n := strings.TrimSpace(m[1])
	n = regexp.MustCompile(`(?i)^(the|new|meta|top|this|our|best)\s+`).ReplaceAllString(n, "")
	if len(n) < 2 {
		return ""
	}
	return n
}

// Chapter is one chapter of a video: start time (seconds) and title.
type Chapter struct {
	At    int    `json:"at"`
	Title string `json:"title"`
}

var reStamp = regexp.MustCompile(`(?:^|[\s(])(\d{1,2}):(\d{2})(?::(\d{2}))?\b\s*[-–—|:]?\s*`)

// ExtractChapters reads a video description's chapter list: each time
// stamp's title runs to the next stamp or the end of the line.
func ExtractChapters(desc string) []Chapter {
	desc = strings.ReplaceAll(desc, "<br>", "\n")
	desc = reHTMLTag.ReplaceAllString(desc, "\n")
	locs := reStamp.FindAllStringSubmatchIndex(desc, 60)
	var out []Chapter
	for k, l := range locs {
		end := len(desc)
		if k+1 < len(locs) {
			end = locs[k+1][0]
		}
		t := desc[l[1]:end]
		if nl := strings.IndexByte(t, '\n'); nl >= 0 {
			t = t[:nl]
		}
		t = strings.TrimSpace(CleanText(t))
		if r := []rune(t); len(r) > 80 {
			t = string(r[:80])
		}
		a, b := atoi(desc[l[2]:l[3]]), atoi(desc[l[4]:l[5]])
		at := a*60 + b
		if l[6] >= 0 {
			at = a*3600 + b*60 + atoi(desc[l[6]:l[7]])
		}
		if t != "" {
			out = append(out, Chapter{At: at, Title: t})
		}
	}
	if len(out) < 2 {
		return nil // a lone time stamp is not a chapter list
	}
	return out
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
}

var (
	reChapBuild = regexp.MustCompile(`(?i)^(?:#?\d{1,2}\s*[-–.:)]\s*)?(.{2,60}?)\s+(?:builds?|loadouts?|class(?:es)?(?: setups?)?|setups?)\b`)
	reChapRank  = regexp.MustCompile(`^#?(\d{1,2})\s*[-–.:)]\s*(.{2,32})$`)
	reNotWeapon = regexp.MustCompile(`(?i)\b(perks?|equipment|intro|outro|update|patch|news|settings|tier|gameplay|thoughts|conclusion|sponsor|announcement|tool|chart|ttk|stk|support|exciting|tips?|summary|recap|after|season|reloaded|data|spreadsheet|analysis|how|why|what|when|where|which|who|this|that|your|its|tablets?|waystones?|atlas|gear|items?|crafting|level(?:l)?ing|pob|links?|showcase|overview|guide|mapping|currency)\b`)
	reNameSplit = regexp.MustCompile(`\s*(?:&|,|\band\b|/|\+)\s*`)
	// Words around weapon names in chapter titles ("WARZONE Best X META").
	reChapNoise = regexp.MustCompile(`(?i)\b(warzone|wz|mw\d|bo\d|black ops \d|modern warfare \d|cod|best|new|meta|top|the|my|our|final|easy|resurgence|ranked|multiplayer|mp|dmz|br|long range|close range|mid range|sniper support|(no|zero|0|\d) forma|forma|upgraded|budget|starter|beginner|endgame|full|cheap|f2p|kit|explained)\b`)
)

// ChapterWeapons returns the weapons/classes a chapter is about
// ("WARZONE Best Mosin Nagant & M4 Hurricane META Loadout" -> [Mosin
// Nagant, M4 Hurricane]; "#3 - XM4" in a top-N video -> [XM4]).
func ChapterWeapons(title string, topList bool) []string {
	t := strings.TrimSpace(reParen.ReplaceAllString(title, ""))
	var raw string
	if m := reChapBuild.FindStringSubmatch(t); m != nil {
		raw = m[1]
	} else if topList {
		if m := reChapRank.FindStringSubmatch(t); m != nil {
			raw = m[2]
		}
	}
	if raw == "" || reNotWeapon.MatchString(raw) {
		return nil
	}

	var out []string
	for _, part := range reNameSplit.Split(raw, -1) {
		// "WZ.55 Striga", "MP-7": a noise word glued to a number is a name.
		part = reGluedName.ReplaceAllString(part, "${1}QXQ${2}") // a word joiner the noise words can't split
		n := strings.Join(strings.Fields(reChapNoise.ReplaceAllString(part, " ")), " ")
		n = strings.ReplaceAll(n, "QXQ", "")
		n = strings.Trim(n, " -–:!")
		if len([]rune(n)) >= 2 && len([]rune(n)) <= 28 && !reNotWeapon.MatchString(n) && !strings.EqualFold(n, "loadout") {
			out = append(out, n)
		}
	}
	return out
}

// ChapterWeapon is the first of ChapterWeapons ("" when none).
func ChapterWeapon(title string, topList bool) string {
	if w := ChapterWeapons(title, topList); len(w) > 0 {
		return w[0]
	}
	return ""
}

var reGluedName = regexp.MustCompile(`(?i)\b(wz|mp|bo|mw|br)([.\-]\d)`)

var reParen = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

// TalentCode is a game's talent import string with the publisher's label.
type TalentCode struct {
	Label string `json:"label"`
	Code  string `json:"code"`
}

// WoW talent loadout export strings: one long base64-like token (no
// spaces), as the in-game "Export" produces and "Import" accepts.
var reTalent = regexp.MustCompile(`(?:^|[\s:>(\[])([A-D][A-Za-z0-9+/]{70,160})(?:$|[\s<)\],.])`)

// TalentStrings returns the talent import strings in a text.
func TalentStrings(text string) []string {
	var out []string
	for _, t := range ExtractTalents(text) {
		out = append(out, t.Code)
	}
	return out
}

// ExtractTalents finds talent import strings with the label written just
// before each ("Raid build: …", "M+ (Frost): …").
func ExtractTalents(raw string) []TalentCode {
	if raw == "" {
		return nil
	}
	text := strings.ReplaceAll(raw, "<br>", "\n")
	text = reHTMLTag.ReplaceAllString(text, "\n")
	var out []TalentCode
	seen := map[string]bool{}
	for _, m := range reTalent.FindAllStringSubmatchIndex(text, 12) {
		code := text[m[2]:m[3]]
		if seen[code] || !looksEncoded(code) {
			continue
		}
		seen[code] = true
		start := strings.LastIndex(text[:m[2]], "\n") + 1
		label := strings.Trim(strings.TrimSpace(CleanText(text[start:m[2]])), " :-–—►▶•|")
		if r := []rune(label); len(r) > 48 {
			label = string(r[len(r)-48:])
		}
		out = append(out, TalentCode{Label: label, Code: code})
	}
	return out
}

// looksEncoded: mixed case and digits, like a real export string (not a
// long word or URL path).
func looksEncoded(s string) bool {
	var up, lo, dig int
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			up++
		case r >= 'a' && r <= 'z':
			lo++
		case r >= '0' && r <= '9':
			dig++
		}
	}
	return up > 10 && lo > 5 && (dig > 0 || up > 30)
}
