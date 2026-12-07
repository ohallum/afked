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
