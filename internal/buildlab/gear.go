package buildlab

import (
	"encoding/json"
	"net/url"
	"sort"
	"regexp"
	"strings"
	"sync"
)

// WoW Forever gear progression (founder, 2026-12-12: "preraid BIS, BIS,
// and PVP BIS on there, links if you can"). Data: AFKed's weekly Warcraft
// Logs job (afked.ai/data/wow-builds.json), what top players actually
// wear, per spec, with the player count:
//   - Pre-raid BiS: level-60 dungeon logs before raids opened (frozen).
//   - BiS: raid logs (Barrow Deeps, Hyjal Summit, Onyxia's Lair).
//   - PvP BiS: Warcraft Logs records no PvP, so no list is invented; the
//     tool links to Wowhead's Forever PvP gear instead.
// Every item links to its Wowhead Forever page.

// GearToolID: the gear-progression tool.
const GearToolID = "wow-gear"

// ForeverKey: the catalog key of WoW Forever.
const ForeverKey = "bnet-wow@forever"

// Gear phases and the file blocks they read.
var GearPhases = []struct{ ID, Label, Block string }{
	{"preraid", "Pre-raid BiS", ForeverKey + ":preraid"},
	{"raid", "BiS", ForeverKey + ":raid"},
	{"dungeon", "Dungeon gear", ForeverKey}, // audit 2026-12-14 P1-3: Rogue's lists were only here
	{"pvp", "PvP BiS", ""},
}

// GearSlot is the most-worn item in a slot.
type GearSlot struct {
	Slot  string  `json:"slot"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
	ID    int     `json:"id,omitempty"`
}

// GearSpec is one spec's list.
type GearSpec struct {
	Class   string     `json:"class"`
	Spec    string     `json:"spec"`
	Role    string     `json:"role"`
	Sample  int        `json:"sample"`
	Gear    []GearSlot `json:"gear"`
	Enchant []GearSlot `json:"enchants,omitempty"`
}

// GearBlock is one phase's block of the builds file.
type GearBlock struct {
	Window    string     `json:"window"`
	Generated string     `json:"generated"`
	SourceURL string     `json:"sourceUrl"`
	Gear      []GearSpec `json:"gear"`
}

var (
	gearMu   sync.Mutex
	gearSrc  func() []byte
	gearSeen []byte
	gearData map[string]GearBlock
)

// SetGearSource installs the builds file loader (the app's data file).
func SetGearSource(src func() []byte) {
	gearMu.Lock()
	gearSrc, gearSeen, gearData = src, nil, nil
	gearMu.Unlock()
}

// SetGearData installs parsed data directly (tests, previews).
func SetGearData(m map[string]GearBlock) {
	gearMu.Lock()
	gearSrc, gearSeen, gearData = nil, nil, m
	gearMu.Unlock()
}

// gearBlocks: every block of the builds file, reloaded when it changes.
func gearBlocks() map[string]GearBlock {
	gearMu.Lock()
	defer gearMu.Unlock()
	refreshGear()
	return gearData
}

// Gear: the phase's block (nil = none yet).
func Gear(phase string) *GearBlock {
	gearMu.Lock()
	defer gearMu.Unlock()
	refreshGear()
	for _, p := range GearPhases {
		if p.ID == phase && p.Block != "" {
			if g, ok := gearData[p.Block]; ok && len(g.Gear) > 0 {
				return &g
			}
		}
	}
	return nil
}

func refreshGear() {
	if gearSrc != nil {
		if b := gearSrc(); len(b) > 0 && (len(b) != len(gearSeen) || &b[0] != &gearSeen[0]) {
			var m map[string]GearBlock
			if json.Unmarshal(b, &m) == nil {
				for k, blk := range m {
					for i := range blk.Gear {
						CleanGearSpec(&blk.Gear[i])
					}
					m[k] = blk
				}
				gearData = m
			}
			gearSeen = b
		}
	}
}

// ForeverSpecs: every WoW Forever class and its specs, as Warcraft Logs
// names them. Gear Progression lists them all, saying so honestly where a
// spec has no list yet (audit 2026-12-14 P1-3: Rogue was missing).
var ForeverSpecs = map[string][]string{
	"Druid":   {"Balance", "Feral", "Restoration"},
	"Hunter":  {"BeastMastery", "Marksmanship", "Survival"},
	"Mage":    {"Arcane", "Fire", "Frost"},
	"Paladin": {"Holy", "Protection", "Retribution"},
	"Priest":  {"Discipline", "Holy", "Shadow"},
	"Rogue":   {"Assassination", "Combat", "Subtlety"},
	"Shaman":  {"Elemental", "Enhancement", "Restoration"},
	"Warlock": {"Affliction", "Demonology", "Destruction"},
	"Warrior": {"Arms", "Fury", "Protection"},
}

// GearClasses: every class, sorted (lists or not).
func GearClasses() []string {
	seen := map[string]bool{}
	for c := range ForeverSpecs {
		seen[c] = true
	}
	for _, p := range GearPhases {
		if g := Gear(p.ID); g != nil {
			for _, s := range g.Gear {
				seen[s.Class] = true
			}
		}
	}
	var out []string
	for c := range seen {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// GearSpecs: a class's specs, those with a list in any phase first.
func GearSpecs(class string) []string {
	has := map[string]bool{}
	for _, p := range GearPhases {
		if g := Gear(p.ID); g != nil {
			for _, s := range g.Gear {
				if s.Class == class {
					has[s.Spec] = true
				}
			}
		}
	}
	var out []string
	for s := range has {
		out = append(out, s)
	}
	sort.Strings(out)
	for _, s := range ForeverSpecs[class] {
		if !has[s] {
			out = append(out, s)
		}
	}
	return out
}

// GearHas: whether a spec has a list in any phase.
func GearHas(class, spec string) bool {
	for _, p := range GearPhases {
		if GearFor(p.ID, class, spec) != nil {
			return true
		}
	}
	return false
}

// GearFor: one spec's list in a phase.
func GearFor(phase, class, spec string) *GearSpec {
	g := Gear(phase)
	if g == nil {
		return nil
	}
	for i := range g.Gear {
		if g.Gear[i].Class == class && g.Gear[i].Spec == spec {
			return &g.Gear[i]
		}
	}
	return nil
}

// ItemURL: the item's Wowhead Forever page.
func ItemURL(id int) string {
	return "https://www.wowhead.com/forever/item=" + itoa(id)
}

// PvPSearchURL: Wowhead's Forever search for a spec's PvP gear.
func PvPSearchURL(class, spec string) string {
	return "https://www.wowhead.com/forever/search?q=" + url.QueryEscape(strings.TrimSpace(SpecName(spec)+" "+class+" pvp gear"))
}

// SpecName: Warcraft Logs' spec spelling to a reader's ("BeastMastery" →
// "Beast Mastery").
func SpecName(s string) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}

// Config keys: class, spec, phase, slot.<Slot>=name|id (saved builds).

// WriteGear stores a phase's list in a build's config (what My Builds
// keeps and shares).
func WriteGear(c Config, phase, class, spec string) {
	for k := range c {
		if strings.HasPrefix(k, "slot.") {
			delete(c, k)
		}
	}
	c["class"], c["spec"], c["phase"] = class, spec, phase
	if g := GearFor(phase, class, spec); g != nil {
		for _, s := range g.Gear {
			c["slot."+s.Slot] = s.Name + "|" + itoa(s.ID)
		}
	}
	DedupePairs(c, "slot.")
}

func init() {
	register(&Tool{
		ID: GearToolID, Name: "Gear Progression", Icon: "gear",
		Desc:       "Pre-raid BiS, BiS and PvP BiS for every class and spec: what top WoW Forever players actually wear, slot by slot, each item linked to Wowhead.",
		Provenance: "What top players wear, from Warcraft Logs (AFKed's weekly job). Item pages: Wowhead.",
		Applies:    func(g string, tags, kinds []string) bool { return g == ForeverKey },
		Fields:     func(string, Config) []Field { return nil },
		Validate: func(g string, c Config) (string, []string) {
			if c["class"] == "" || c["spec"] == "" {
				return Incomplete, []string{"Pick your class and spec."}
			}
			n := 0
			for k := range c {
				if strings.HasPrefix(k, "slot.") {
					n++
				}
			}
			if n == 0 {
				return Incomplete, []string{"No list for this spec in this phase yet."}
			}
			return Valid, nil
		},
		Results: func(g string, c Config) []Result {
			if c["class"] == "" {
				return nil
			}
			r := []Result{{Label: "Spec", Value: SpecName(c["spec"]) + " " + c["class"], Emph: true}}
			for _, p := range GearPhases {
				if p.ID == c["phase"] {
					r = append(r, Result{Label: "List", Value: p.Label})
				}
			}
			if gs := GearFor(c["phase"], c["class"], c["spec"]); gs != nil {
				r = append(r, Result{Label: "Based on", Value: itoa(gs.Sample) + " top players"})
			}
			return r
		},
	})
}

// CleanGearSpec makes a published list wearable, whatever data produced it
// (audit v0.86 P0-2, rule 9: Combat Rogue's Dungeon gear wore Blackhand's
// Breadth in both trinkets; 14 such pairs in the Dec 12 data):
//   - a ring or trinket pair never holds the same item twice (the second
//     slot is left out: the list has no other pick for it);
//   - no enchant on a slot WoW Forever can't enchant (neck, rings,
//     trinkets, waist, shirt, tabard);
//   - enchants read one way: "Agility +9", not "+9 Agility".
func CleanGearSpec(s *GearSpec) {
	slots := map[string]GearSlot{}
	for _, g := range s.Gear {
		slots[strings.ToLower(g.Slot)] = g
	}
	var gear []GearSlot
	for _, g := range s.Gear {
		if p := PairedSlot(g.Slot); p != "" && strings.HasSuffix(g.Slot, "2") {
			if o, ok := slots[strings.ToLower(p)]; ok && sameGear(o, g) {
				continue
			}
		}
		gear = append(gear, g)
	}
	s.Gear = gear
	var ench []GearSlot
	for _, e := range s.Enchant {
		if !Enchantable(e.Slot) {
			continue
		}
		e.Name = EnchantName(e.Name)
		ench = append(ench, e)
	}
	s.Enchant = ench
}

func sameGear(a, b GearSlot) bool {
	if a.ID != 0 && b.ID != 0 {
		return a.ID == b.ID
	}
	return strings.EqualFold(strings.TrimSpace(a.Name), strings.TrimSpace(b.Name))
}

// Enchantable: whether WoW Forever lets a slot be enchanted.
func Enchantable(slot string) bool {
	switch strings.ToLower(strings.TrimSpace(slot)) {
	case "neck", "ring 1", "ring 2", "finger 1", "finger 2", "trinket 1", "trinket 2", "waist", "shirt", "tabard":
		return false
	}
	return true
}

var reEnchPlus = regexp.MustCompile(`^\+(\d+(?:\.\d+)?%?)\s+(.+)$`)

// EnchantName: "+9 Agility" → "Agility +9" (the way most enchants read).
func EnchantName(n string) string {
	n = strings.TrimSpace(n)
	if m := reEnchPlus.FindStringSubmatch(n); m != nil && !strings.Contains(m[2], ",") {
		return m[2] + " +" + m[1]
	}
	return n
}
