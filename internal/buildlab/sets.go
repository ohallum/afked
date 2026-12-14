package buildlab

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Gear sets and enchants on the character panel (founder, 2026-12-12: "I
// want to be able to add BIS gear and enchants, and compare to other sets
// and see what difference is + or minus … compare the talents the same way
// and together"). A set is what top players wear for a spec in one phase,
// enchants included, from AFKed's weekly Warcraft Logs job. Enchant stats
// come from the enchant's own name ("Spell Power +6 and Armor +40").

// GearSet: one spec's gear and enchants in one phase.
type GearSet struct {
	ID       string // "raid:Frost"
	Label    string // "BiS · Frost"
	Spec     string
	Phase    string
	Sample   int
	Gear     map[string]int    // paper-doll slot → item ID
	Names    map[string]string // paper-doll slot → item name (when the item file lacks it)
	Enchants map[string]string // paper-doll slot → enchant name
}

// setPhases: the blocks a set can come from, best first.
var setPhases = []struct{ id, label, block string }{
	{"raid", "BiS", ForeverKey + ":raid"},
	{"preraid", "Pre-raid BiS", ForeverKey + ":preraid"},
	{"dungeon", "Dungeon gear", ForeverKey},
}

// GearSets: the class's sets, best phase first.
func GearSets(class string) []GearSet {
	blocks := gearBlocks()
	var out []GearSet
	for _, ph := range setPhases {
		b, ok := blocks[ph.block]
		if !ok {
			continue
		}
		for _, sp := range b.Gear {
			if sp.Class != class || len(sp.Gear) == 0 {
				continue
			}
			gs := GearSet{ID: ph.id + ":" + sp.Spec, Label: ph.label + " · " + sp.Spec, Spec: sp.Spec, Phase: ph.id, Sample: sp.Sample,
				Gear: map[string]int{}, Names: map[string]string{}, Enchants: map[string]string{}}
			for _, g := range sp.Gear {
				sl := DollSlot(g.Slot)
				if g.ID > 0 {
					gs.Gear[sl] = g.ID
				}
				gs.Names[sl] = g.Name
			}
			// The same ring or trinket twice is almost always a unique-
			// equipped item (audit 2026-12-14 P1-2): the second slot stays
			// open rather than wearing a copy the game won't allow.
			for _, pair := range [][2]string{{"Finger 1", "Finger 2"}, {"Trinket 1", "Trinket 2"}} {
				a, b := pair[0], pair[1]
				if (gs.Gear[a] != 0 && gs.Gear[a] == gs.Gear[b]) || (gs.Names[a] != "" && strings.EqualFold(gs.Names[a], gs.Names[b])) {
					delete(gs.Gear, b)
					delete(gs.Names, b)
				}
			}
			for _, e := range sp.Enchant {
				gs.Enchants[DollSlot(e.Slot)] = e.Name
			}
			out = append(out, gs)
		}
	}
	return out
}

// DollSlot: the builds file's slot name as the paper doll's ("Ring 1" →
// "Finger 1", "Main hand" → "Main Hand").
func DollSlot(s string) string {
	switch strings.ToLower(s) {
	case "ring 1", "finger 1":
		return "Finger 1"
	case "ring 2", "finger 2":
		return "Finger 2"
	case "main hand":
		return "Main Hand"
	case "off hand":
		return "Off Hand"
	}
	return s
}

// EnchantsOf: a build's enchants ("e.<slot>").
func EnchantsOf(c Config) map[string]string {
	out := map[string]string{}
	for k, v := range c {
		if slot, ok := strings.CutPrefix(k, "e."); ok && strings.TrimSpace(v) != "" {
			out[slot] = v
		}
	}
	return out
}

// EnchantOptions: the enchants top players use on a slot, most used first.
func EnchantOptions(slot string) []string { return EnchantOptionsFor("", slot) }

// EnchantOptionsFor: the enchants this class's top players use on a slot
// (every class's when it has none recorded): a Mage isn't offered
// Strength or Attack Speed (audit 2026-12-14 P2).
func EnchantOptionsFor(class, slot string) []string {
	if !Enchantable(slot) {
		return nil // necks, rings and trinkets take no enchant (audit v0.86)
	}
	score := map[string]float64{}
	tally := func(only string) {
		for _, b := range gearBlocks() {
			for _, sp := range b.Gear {
				if only != "" && !strings.EqualFold(sp.Class, only) {
					continue
				}
				for _, e := range sp.Enchant {
					if DollSlot(e.Slot) == slot {
						score[e.Name] += e.Share * float64(max(sp.Sample, 1))
					}
				}
			}
		}
	}
	tally(class)
	if len(score) == 0 && class != "" {
		tally("")
		for n := range score {
			if !enchantFits(class, n) {
				delete(score, n)
			}
		}
	}
	var out []string
	for n := range score {
		out = append(out, n)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if score[out[i]] != score[out[j]] {
			return score[out[i]] > score[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}

// enchantFits: an enchant whose stats the class can use (the fallback
// when its own players' choices aren't recorded).
func enchantFits(class, name string) bool {
	caster := map[string]bool{"Mage": true, "Priest": true, "Warlock": true}[class]
	physical := map[string]bool{"Warrior": true, "Rogue": true}[class]
	l := strings.ToLower(name)
	switch {
	case caster && (strings.Contains(l, "strength") || strings.Contains(l, "agility") || strings.Contains(l, "attack") || strings.Contains(l, "haste") || strings.Contains(l, "crusader") || strings.Contains(l, "weapon damage")):
		return false
	case physical && (strings.Contains(l, "spell") || strings.Contains(l, "healing") || strings.Contains(l, "intellect") || strings.Contains(l, "mana")):
		return false
	}
	return true
}

var reEnchantPart = regexp.MustCompile(`(?:^|\band\s+|,\s*)([A-Za-z][A-Za-z '’-]*?)\s*\+(\d+)(%)?`)

// EnchantStats: what an enchant adds, read from its name: "Spell Power +6
// and Armor +40" → Spell Power 6, Armor 40; "Healing and Spell Damage +8"
// is one stat.
func EnchantStats(name string) []StatLine {
	var out []StatLine
	for _, m := range reEnchantPart.FindAllStringSubmatch(name, -1) {
		v, _ := strconv.ParseFloat(m[2], 64)
		label := strings.TrimSpace(m[1])
		if label == "" || v == 0 {
			continue
		}
		out = append(out, StatLine{Label: label, Value: v, Unit: m[3], From: []string{name}})
	}
	return out
}

// SetStats: what a build's gear and enchants add.
func SetStats(c Config) []StatLine {
	lines := Items().GearStats(GearOf(c))
	for _, e := range sortedValues(EnchantsOf(c)) {
		lines = append(lines, EnchantStats(e)...)
	}
	return MergeStats(lines)
}

// ItemName: an item's name from the item file, else from the top-player
// lists ("" for no item).
func ItemName(id int) string {
	if id <= 0 {
		return ""
	}
	if it, ok := Items().Item(id); ok {
		return it.Name
	}
	for _, b := range gearBlocks() {
		for _, sp := range b.Gear {
			for _, g := range sp.Gear {
				if g.ID == id {
					return g.Name
				}
			}
		}
	}
	return fmt.Sprintf("Item %d", id)
}

// canonStat: one name for one stat (founder, 2026-12-12 compare): Classic
// says spell power three ways ("Spell Power +6", "Healing and Spell Damage
// +8", "damage and healing done by magical spells and effects").
func canonStat(label string) string {
	l := strings.ToLower(strings.TrimSpace(label))
	switch {
	case strings.Contains(l, "magical spells and effects"), l == "spell power", l == "healing and spell damage", l == "spell damage and healing":
		return "Spell Damage and Healing"
	// Healing alone: "Healing done by spells and effects", "Healing
	// Spells", "Spell Healing" (founder's screenshot, 2026-12-13).
	case strings.Contains(l, "heal") && !strings.Contains(l, "damage"):
		return "Healing"
	case strings.Contains(l, "spell") && strings.Contains(l, "damage") && !strings.Contains(l, "heal") && !strings.Contains(l, "(") && !strings.Contains(l, "taken"):
		return "Spell Damage"
	case l == "all resistances", l == "all resistance":
		return "All Resistances"
	// Hit, said four ways (audit 2026-12-14 P2): "+1% Hit", "Hit chance",
	// "chance to hit", "hit chance (spells and attacks)".
	case l == "spell hit", l == "spell hit chance", l == "hit chance (spells)", l == "hit chance with spells", l == "spell hit rating":
		return "Spell hit chance"
	case l == "hit", l == "hit chance", l == "chance to hit", l == "hit rating", l == "hit chance (spells and attacks)", l == "hit chance (attacks)", l == "melee hit":
		return "Hit chance"
	// Crit, said three ways (audit 2026-12-14 v0.81.1: "Critical Strike
	// +70" and "Critical strike chance +6%" were two rows).
	case l == "critical strike", l == "critical strike chance", l == "critical strike rating", l == "crit", l == "crit chance", l == "chance to crit", l == "critical strike chance (attacks)":
		return "Critical strike chance"
	case l == "spell critical strike", l == "spell critical strike chance", l == "spell crit", l == "spell critical strike rating", l == "critical strike chance (spells)":
		return "Spell critical strike chance"
	case l == "spellpower", l == "spell damage and healing done":
		return "Spell Damage and Healing"
	}
	return label
}

// allStats: "+4 All Stats" counts toward each base stat (audit 2026-12-14
// P2: "All Stats" was a bucket of its own beside Strength…Spirit).
var allStats = []string{"Strength", "Agility", "Stamina", "Intellect", "Spirit"}

func isAllStats(label string) bool {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "all stats", "all attributes", "stats", "all stat":
		return true
	}
	return false
}

// MergeStats: lines with the same label and unit added together, sorted.
func MergeStats(parts ...[]StatLine) []StatLine {
	by := map[string]*StatLine{}
	var order []string
	var flat []StatLine
	for _, p := range parts {
		for _, l := range p {
			if isAllStats(l.Label) && l.Unit == "" {
				for _, st := range allStats {
					c := l
					c.Label = st
					flat = append(flat, c)
				}
				continue
			}
			flat = append(flat, l)
		}
	}
	for _, p := range [][]StatLine{flat} {
		for _, l := range p {
			l.Label = canonStat(l.Label)
			k := l.Label + "|" + l.Unit
			if e := by[k]; e != nil {
				e.Value += l.Value
				e.From = append(e.From, l.From...)
				continue
			}
			c := l
			c.From = append([]string{}, l.From...)
			by[k] = &c
			order = append(order, k)
		}
	}
	// One row per stat (audit 2026-12-14 v0.81.1: "Hit chance +30" beside
	// "Hit chance +4%"): the same stat in another unit joins its row. The
	// percent leads; no conversion is guessed.
	out := make([]StatLine, 0, len(order))
	row := map[string]int{}
	for _, k := range order {
		l := *by[k]
		if i, ok := row[l.Label]; ok {
			m := &out[i]
			if l.Unit == "%" && m.Unit != "%" {
				l.More, l.From, l.Detail = m.Text(), append(l.From, m.From...), firstNonEmpty(l.Detail, m.Detail)
				*m = l
			} else {
				m.More, m.From = joinMore(m.More, l.Text()), append(m.From, l.From...)
			}
			continue
		}
		row[l.Label] = len(out)
		out = append(out, l)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

func sortedValues(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}

// ApplySet: the build wearing a set (its gear and enchants replace the
// build's; talents untouched).
func ApplySet(c Config, s GearSet) Config {
	out := Config{}
	for k, v := range c {
		if !strings.HasPrefix(k, "g.") && !strings.HasPrefix(k, "e.") {
			out[k] = v
		}
	}
	for sl, id := range s.Gear {
		out["g."+sl] = strconv.Itoa(id)
	}
	for sl, e := range s.Enchants {
		out["e."+sl] = e
	}
	DedupePairs(out, "g.")
	return out
}

// SlotDiff: one slot that differs between two builds.
type SlotDiff struct {
	Slot            string
	A, B            string // item names ("" empty)
	EnchA, EnchB    string
	ItemA, ItemB    int
	QualityA, QualB string
}

// CompareGear: the slots whose item or enchant differ, in paper-doll order.
func CompareGear(a, b Config) []SlotDiff {
	ga, gb := GearOf(a), GearOf(b)
	ea, eb := EnchantsOf(a), EnchantsOf(b)
	items := Items()
	name := func(id int) (string, string) {
		if it, ok := items.Item(id); ok {
			return it.Name, it.Quality
		}
		return ItemName(id), ""
	}
	var out []SlotDiff
	for _, sl := range append(append(append([]string{}, PaperDoll.Left...), PaperDoll.Right...), PaperDoll.Bottom...) {
		if ga[sl] == gb[sl] && ea[sl] == eb[sl] {
			continue
		}
		na, qa := name(ga[sl])
		nb, qb := name(gb[sl])
		out = append(out, SlotDiff{Slot: sl, A: na, B: nb, EnchA: ea[sl], EnchB: eb[sl], ItemA: ga[sl], ItemB: gb[sl], QualityA: qa, QualB: qb})
	}
	return out
}

// TalentDiff: one talent whose rank differs between two builds.
type TalentDiff struct {
	Name string
	A, B int
	Max  int
}

// CompareTalents: the talents whose ranks differ (same class).
func (d *ClassicData) CompareTalents(a, b CAlloc) []TalentDiff {
	if d == nil {
		return nil
	}
	cl := d.Class(a.Class)
	if cl == nil {
		return nil
	}
	var out []TalentDiff
	for _, t := range cl.Trees {
		for _, id := range t.Nodes {
			ra, rb := a.Rank[id], b.Rank[id]
			if ra == rb {
				continue
			}
			n := d.Nodes[id]
			if n == nil || len(n.Opts) == 0 {
				continue
			}
			out = append(out, TalentDiff{Name: n.Opts[0].Name, A: ra, B: rb, Max: n.Max})
		}
	}
	return out
}

// PairedSlot: the other ring or trinket slot ("" for every other slot).
func PairedSlot(slot string) string {
	for _, p := range [][2]string{{"Finger 1", "Finger 2"}, {"Ring 1", "Ring 2"}, {"Trinket 1", "Trinket 2"}} {
		if strings.EqualFold(slot, p[0]) {
			return p[1]
		}
		if strings.EqualFold(slot, p[1]) {
			return p[0]
		}
	}
	return ""
}

// SameItem: whether two stored slot values ("Name|id", an id, or a name)
// are the same item.
func SameItem(a, b string) bool {
	key := func(v string) string {
		v = strings.TrimSpace(v)
		if i := strings.LastIndex(v, "|"); i >= 0 && strings.Trim(v[i+1:], "0") != "" {
			return v[i+1:]
		}
		return strings.ToLower(strings.TrimSuffix(v, "|0"))
	}
	return a != "" && b != "" && key(a) == key(b)
}

// DedupePairs: a ring or trinket pair never holds the same item twice
// (audit 2026-12-14 v0.81.1: Combat Rogue's Dungeon gear wore
// Blackhand's Breadth in both trinket slots). The second slot stays
// empty. Keys are prefix+slot ("slot." or "g.").
func DedupePairs(c Config, prefix string) {
	for _, second := range []string{"Finger 2", "Ring 2", "Trinket 2"} {
		if SameItem(c[prefix+PairedSlot(second)], c[prefix+second]) {
			delete(c, prefix+second)
		}
	}
}

func joinMore(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " · " + b
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
