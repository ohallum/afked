package buildlab

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WoW Forever items for the character panel (founder, 2026-12-12: "the
// gear adder exactly like in the game"): the items top players use, with
// their stats and icons from Blizzard's Game Data API (afked.ai/data/
// wow-items-forever.json, refreshed with the talents; kept ≤30 days).

// ItemFile is the published file.
type ItemFile struct {
	Source  string          `json:"source"`
	Fetched string          `json:"fetched"`
	Items   map[string]Item `json:"items"`
}

// Item is one item as the game's tooltip shows it.
type Item struct {
	ID       int        `json:"id"`
	Name     string     `json:"name"`
	Quality  string     `json:"quality"`
	Slot     string     `json:"slot"`
	Level    int        `json:"level"`
	ReqLevel int        `json:"reqLevel"`
	Armor    int        `json:"armor,omitempty"`
	Stats    []ItemStat `json:"stats,omitempty"`
	Equips   []string   `json:"equips,omitempty"`
	Set      string     `json:"set,omitempty"`
	Icon     string     `json:"icon,omitempty"`
	Source   string     `json:"source,omitempty"` // "Onyxia · Onyxia's Lair" (adventure journal)
	Data     string     `json:"data,omitempty"`   // the namespace when not WoW Forever's own ("static-classic1x-us")
	Kind     string     `json:"kind,omitempty"`   // armor or weapon type: "Cloth", "Plate", "Staff"
}

// armorBySlot: slots where armor type matters (a cloak is cloth for all).
var armorBySlot = map[string]bool{"Head": true, "Shoulder": true, "Chest": true, "Wrist": true, "Hands": true, "Waist": true, "Legs": true, "Feet": true}

// classArmor: the heaviest armor each Classic class can wear (from level
// 40 for mail and plate, which the picker doesn't model).
var classArmor = map[string]int{"Mage": 1, "Priest": 1, "Warlock": 1, "Druid": 2, "Rogue": 2, "Hunter": 3, "Shaman": 3, "Warrior": 4, "Paladin": 4}

var weaponSlot = map[string]bool{"Main Hand": true, "Off Hand": true, "Ranged": true}

// weaponSkills: what each class can wield in WoW Forever (the original
// game's rules; audit 2026-12-14 P0-4: a Mage's main hand listed
// two-handed maces and axes). "1H"/"2H" for weapons that come in both.
var weaponSkills = map[string][]string{
	"Warrior": {"1H Axe", "2H Axe", "1H Mace", "2H Mace", "1H Sword", "2H Sword", "Dagger", "Fist Weapon", "Polearm", "Staff", "Bow", "Crossbow", "Gun", "Thrown", "Shield"},
	"Paladin": {"1H Axe", "2H Axe", "1H Mace", "2H Mace", "1H Sword", "2H Sword", "Polearm", "Shield", "Libram"},
	"Hunter":  {"1H Axe", "2H Axe", "1H Sword", "2H Sword", "Dagger", "Fist Weapon", "Polearm", "Staff", "Bow", "Crossbow", "Gun", "Thrown"},
	"Rogue":   {"Dagger", "Fist Weapon", "1H Mace", "1H Sword", "Bow", "Crossbow", "Gun", "Thrown"},
	"Priest":  {"1H Mace", "Dagger", "Staff", "Wand"},
	"Shaman":  {"1H Axe", "2H Axe", "1H Mace", "2H Mace", "Dagger", "Fist Weapon", "Staff", "Shield", "Totem"},
	"Mage":    {"Dagger", "1H Sword", "Staff", "Wand"},
	"Warlock": {"Dagger", "1H Sword", "Staff", "Wand"},
	"Druid":   {"Dagger", "Fist Weapon", "1H Mace", "2H Mace", "Staff", "Idol"},
}

// dualWield: classes that can hold a weapon in the off hand.
var dualWield = map[string]bool{"Warrior": true, "Rogue": true, "Hunter": true}

// CanWield: whether a class can use a weapon (or shield, relic, off-hand
// item) in a slot. Unknown types stay listed.
func CanWield(className, slot string, it Item) bool {
	skills, ok := weaponSkills[className]
	if !ok {
		return true
	}
	k := strings.TrimSpace(it.Kind)
	switch strings.ToLower(k) {
	case "miscellaneous", "held in off-hand", "":
		return true // caster off-hand items: everyone
	case "fist", "fist weapons":
		k = "Fist Weapon"
	case "polearms":
		k = "Polearm"
	case "staves":
		k = "Staff"
	}
	two := strings.EqualFold(it.Slot, "Two-Hand")
	switch k {
	case "Axe", "Mace", "Sword":
		if two {
			k = "2H " + k
		} else {
			k = "1H " + k
		}
	}
	known := false
	for _, list := range weaponSkills {
		for _, w := range list {
			known = known || w == k
		}
	}
	if !known {
		return true // a type the table doesn't cover (fishing poles…)
	}
	can := false
	for _, w := range skills {
		can = can || w == k
	}
	if !can {
		return false
	}
	// A weapon in the off hand needs dual wield; two-handers never go there.
	if slot == "Off Hand" && k != "Shield" && k != "Libram" && k != "Idol" && k != "Totem" {
		return !two && dualWield[className]
	}
	return true
}

var armorRank = map[string]int{"cloth": 1, "leather": 2, "mail": 3, "plate": 4}

// CanWear: whether a class can wear an item in a slot (tester, 2026-12-13:
// the Mage head list offered Lionheart Helm and Black Dragonscale). Items
// whose type isn't known yet stay listed.
func CanWear(className, slot string, it Item) bool {
	if weaponSlot[slot] && it.Kind != "" {
		return CanWield(className, slot, it)
	}
	if !armorBySlot[slot] || it.Kind == "" {
		return true
	}
	r, ok := armorRank[strings.ToLower(it.Kind)]
	if !ok {
		return true // "Miscellaneous" (shirts, held items)
	}
	limit, ok := classArmor[className]
	return !ok || r <= limit
}

// WowheadItem: the item's Wowhead Forever page (where it drops, quests,
// vendors), for items the journal doesn't place.
func WowheadItem(id int) string { return "https://www.wowhead.com/forever/item=" + strconv.Itoa(id) }

// ItemStat: "Intellect" +10.
type ItemStat struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// PaperDoll: the character panel's slots, in the game's order: left
// column, right column, weapons along the bottom.
var PaperDoll = struct{ Left, Right, Bottom []string }{
	Left:   []string{"Head", "Neck", "Shoulder", "Back", "Chest", "Wrist"},
	Right:  []string{"Hands", "Waist", "Legs", "Feet", "Finger 1", "Finger 2", "Trinket 1", "Trinket 2"},
	Bottom: []string{"Main Hand", "Off Hand", "Ranged"},
}

// SlotAccepts: whether an item (by the API's inventory type) goes in a
// panel slot.
func SlotAccepts(slot, invType string) bool {
	s, t := strings.ToLower(strings.TrimRight(slot, " 12")), strings.ToLower(invType)
	switch s {
	case "finger":
		return t == "finger"
	case "trinket":
		return t == "trinket"
	case "back":
		return t == "back" || t == "cloak"
	case "chest":
		return t == "chest" || t == "robe"
	case "main hand":
		return t == "one-hand" || t == "main hand" || t == "two-hand"
	case "off hand":
		return t == "off hand" || t == "held in off-hand" || t == "shield" || t == "one-hand"
	case "ranged":
		return t == "ranged" || t == "ranged right" || t == "thrown" || t == "relic" || t == "libram" || t == "idol" || t == "totem" || t == "wand"
	}
	return s == t
}

var (
	itemsMu   sync.RWMutex
	itemsDat  *ItemFile
	itemsSrc  func() []byte
	itemsSeen []byte
)

// SetItemSource installs the loader (the app's daily data file).
func SetItemSource(src func() []byte) {
	itemsMu.Lock()
	itemsSrc, itemsSeen, itemsDat = src, nil, nil
	itemsMu.Unlock()
}

// SetItems installs data directly (tests).
func SetItems(f *ItemFile) {
	itemsMu.Lock()
	itemsDat = f
	itemsMu.Unlock()
}

// Items: the current item data, if fresh (≤30 days).
func Items() *ItemFile {
	itemsMu.RLock()
	src, seen := itemsSrc, itemsSeen
	itemsMu.RUnlock()
	if src != nil {
		if b := src(); len(b) > 0 && (len(b) != len(seen) || &b[0] != &seen[0]) {
			var f ItemFile
			if json.Unmarshal(b, &f) == nil && len(f.Items) > 0 {
				itemsMu.Lock()
				itemsSeen, itemsDat = b, &f
				itemsMu.Unlock()
			}
		}
	}
	itemsMu.RLock()
	defer itemsMu.RUnlock()
	if itemsDat == nil {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, itemsDat.Fetched); err != nil || retailNow().Sub(t) > RetailMaxAge {
		return nil
	}
	return itemsDat
}

// Item by ID.
func (f *ItemFile) Item(id int) (Item, bool) {
	if f == nil {
		return Item{}, false
	}
	it, ok := f.Items[strconv.Itoa(id)]
	return it, ok
}

// ForSlot: items that fit a panel slot, best first (item level, then name).
func (f *ItemFile) ForSlot(slot string) []Item {
	if f == nil {
		return nil
	}
	var out []Item
	for _, it := range f.Items {
		if SlotAccepts(slot, it.Slot) {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level > out[j].Level
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// GearOf reads the equipped items from a build ("g.Head" = item ID).
func GearOf(c Config) map[string]int {
	out := map[string]int{}
	for k, v := range c {
		if slot, ok := strings.CutPrefix(k, "g."); ok {
			if id, err := strconv.Atoi(v); err == nil && id > 0 {
				out[slot] = id
			}
		}
	}
	return out
}

// GearStats: what the equipped items add (attributes, armor, and their
// equip effects as written), as stat lines for the build stats panel.
func (f *ItemFile) GearStats(gear map[string]int) []StatLine {
	by := map[string]*StatLine{}
	var order []string
	add := func(label string, v float64, unit, from string) {
		if e := by[label]; e != nil {
			e.Value += v
			e.From = append(e.From, from)
			return
		}
		by[label] = &StatLine{Label: label, Value: v, Unit: unit, From: []string{from}}
		order = append(order, label)
	}
	for _, slot := range append(append(append([]string{}, PaperDoll.Left...), PaperDoll.Right...), PaperDoll.Bottom...) {
		it, ok := f.Item(gear[slot])
		if !ok {
			continue
		}
		for _, s := range it.Stats {
			add(s.Name, float64(s.Value), "", it.Name)
		}
		if it.Armor > 0 {
			add("Armor", float64(it.Armor), "", it.Name)
		}
		for _, e := range it.Equips {
			for _, l := range talentStats(it.Name, strings.TrimPrefix(e, "Equip: "), 1, 1) {
				add(l.Label, l.Value, l.Unit, it.Name)
			}
			if m := reUpTo.FindStringSubmatch(e); m != nil {
				v, _ := strconv.ParseFloat(m[2], 64)
				add(strings.ToUpper(m[1][:1])+m[1][1:], v, "", it.Name)
			}
		}
	}
	out := make([]StatLine, 0, len(order))
	for _, k := range order {
		l := *by[k]
		for i := range l.From {
			l.From[i] = strings.TrimSuffix(l.From[i], " 1/1")
		}
		out = append(out, l)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// reUpTo: classic equip text "Increases damage and healing done by magical
// spells and effects by up to 12." → "damage and healing done by magical
// spells and effects" +12.
var reUpTo = regexp.MustCompile(`(?i)increases (.+?) by up to (\d+)`)
