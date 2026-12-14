package arcade

import (
	"fmt"
	"math"
	"sort"
)

// Endless Adventure (Endless Raid spec §3, §11–18): a raid character who
// keeps their level, gear and upgrades between runs and gets stronger,
// while the raid keeps getting harder. Ranked and the Practice Arena never
// see any of it (standardized, spec §3).
//
// Loot is earned only by play (no purchases, spec §13), is generated from
// the character's seed and the encounter, and each encounter of each tier
// drops at most once, so reloading never rerolls it (spec §18).

// Equipment slots (spec §12).
const (
	SlotHead = iota
	SlotChest
	SlotGloves
	SlotBoots
	SlotRing
	SlotTrinket
	Slots
)

// SlotNames, in order.
var SlotNames = [Slots]string{"Head", "Chest", "Gloves", "Boots", "Ring", "Trinket"}

// Rarities (spec §13). Legendary is the top, forever.
const (
	Poor = iota
	Common
	Uncommon
	Rare
	Epic
	Legendary
)

// GearRarity and GearColors (the traditional hierarchy, spec §13).
var (
	GearRarity = [6]string{"Poor", "Common", "Uncommon", "Rare", "Epic", "Legendary"}
	GearColors = [6]uint32{0x9D9D9D, 0xFFFFFF, 0x1EFF00, 0x0070DD, 0xA335EE, 0xFF8000}
	// rarityOdds: per drop, in thousandths (10 / 35 / 30 / 18 / 6.8 / 0.2 %).
	rarityOdds = [6]int{100, 350, 300, 180, 68, 2}
	rarityMult = [6]float64{0.5, 1, 1.25, 1.55, 1.9, 2.3}
	rarityStat = [6]int{1, 1, 2, 2, 3, 3}
)

// Stat kinds (spec §12) and what one point of item budget is worth.
const (
	StHP     = "hp"     // maximum health
	StSpeed  = "speed"  // movement speed
	StDR     = "dr"     // damage reduction
	StFire   = "fire"   // fire resistance
	StFrost  = "frost"  // frost resistance
	StShadow = "shadow" // shadow resistance
	StPoison = "poison" // poison resistance
	StPotion = "potion" // potion effectiveness
	StRegen  = "regen"  // health regeneration (HP/s)
	StCDR    = "cdr"    // ability cooldown reduction
	StPickup = "pickup" // pickup radius
	StPower  = "power"  // spell power: damage dealt to bosses
)

var statScale = map[string]float64{StHP: 0.5, StSpeed: 0.0015, StDR: 0.0018, StFire: 0.004, StFrost: 0.004, StShadow: 0.004, StPoison: 0.004,
	StPotion: 0.006, StRegen: 0.008, StCDR: 0.004, StPickup: 0.008, StPower: 0.005}

// statCap: every stat has a soft cap (spec §11: limits and diminishing
// returns; spec §14: never permanent invulnerability).
var statCap = map[string]float64{StSpeed: 0.4, StDR: 0.6, StFire: 0.75, StFrost: 0.75, StShadow: 0.75, StPoison: 0.75, StPotion: 1.5, StRegen: 3, StCDR: 0.5, StPickup: 1.5, StPower: 1.5}

// StatOrder: how stats are listed.
var StatOrder = []string{StHP, StPower, StSpeed, StDR, StFire, StFrost, StShadow, StPoison, StPotion, StRegen, StCDR, StPickup}

// StatNames: what a stat reads as.
var StatNames = map[string]string{StHP: "Max health", StSpeed: "Movement speed", StDR: "Damage reduction", StFire: "Fire resistance", StFrost: "Frost resistance",
	StShadow: "Shadow resistance", StPoison: "Poison resistance", StPotion: "Potion effectiveness", StRegen: "Health regeneration", StCDR: "Cooldown reduction", StPickup: "Pickup radius", StPower: "Spell power"}

// FormatStat: "+12 Max health", "+8% Fire resistance", "+0.4 HP/s".
func FormatStat(k string, v float64) string {
	switch k {
	case StHP:
		return fmt.Sprintf("%+.0f %s", v, StatNames[k])
	case StRegen:
		return fmt.Sprintf("%+.1f HP/s regeneration", v)
	}
	return fmt.Sprintf("%+.0f%% %s", v*100, StatNames[k])
}

// Stat is one line on an item.
type Stat struct {
	K string  `json:"k"`
	V float64 `json:"v"`
}

// Gear is one piece of Adventure equipment (Loot Goblin has its own Item).
type Gear struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slot      int    `json:"slot"`
	Rarity    int    `json:"rarity"`
	ILvl      int    `json:"ilvl"`
	Stats     []Stat `json:"stats"`
	Legendary string `json:"legendary,omitempty"` // its unique effect
	Fav       bool   `json:"fav,omitempty"`
	New       bool   `json:"new,omitempty"`
	Tier      int    `json:"tier"` // where it dropped
	Enc       int    `json:"enc"`
}

// Score: how good an item is, for the quick-equip recommendation.
func (it *Gear) Score() float64 {
	if it == nil {
		return 0
	}
	s := 0.0
	for _, st := range it.Stats {
		s += st.V / statScale[st.K]
	}
	if it.Legendary != "" {
		s += 60
	}
	return s
}

// Stat reads one of an item's stats.
func (it *Gear) Stat(k string) float64 {
	if it == nil {
		return 0
	}
	v := 0.0
	for _, st := range it.Stats {
		if st.K == k {
			v += st.V
		}
	}
	return v
}

// LegendaryInfo is one of the ten (spec §14). Names are the spec's own
// (original, not from any game).
type LegendaryInfo struct {
	ID, Name, Effect string
	Slot             int
	Stats            []string
}

// Legendaries (spec §14).
var Legendaries = []LegendaryInfo{
	{"phoenix", "Heart of the Phoenix", "Survive a fatal hit once every five raid tiers.", SlotTrinket, []string{StHP, StRegen}},
	{"flamewalker", "Boots of the Flamewalker", "When fire hits you, become immune to fire for 3 seconds (every 20 seconds).", SlotBoots, []string{StSpeed, StFire}},
	{"chalice", "Endless Chalice", "Healing potions have a 25% chance to heal twice as much.", SlotTrinket, []string{StPotion, StPickup}},
	{"aegis", "Frozen Aegis", "Absorbs one incoming attack every 15 seconds.", SlotChest, []string{StHP, StDR}},
	{"hourglass", "Hourglass of Eternity", "Every 20 seconds, enemies and projectiles slow to half speed for 3 seconds.", SlotTrinket, []string{StCDR, StSpeed}},
	{"shadowstep", "Shadowstep Ring", "Unlocks Shadowstep: press Shift to teleport a short way (every 8 seconds).", SlotRing, []string{StShadow, StSpeed}},
	{"ancients", "Blood of the Ancients", "Recover 20 health after every flawless encounter.", SlotRing, []string{StHP, StRegen}},
	{"plaguewarden", "Plaguewarden's Emblem", "When poison hits you, neutralize poison damage for 4 seconds (every 15 seconds).", SlotTrinket, []string{StPoison, StDR}},
	{"stormforged", "Stormforged Gauntlets", "Movement impairments (sand, slows) affect you half as much.", SlotGloves, []string{StCDR, StDR}},
	{"lastlight", "Last Light of the Fallen", "Below 20% health, gain a 30-point shield (every 45 seconds).", SlotHead, []string{StHP, StShadow}},
}

// LegendaryByID finds one.
func LegendaryByID(id string) *LegendaryInfo {
	for i := range Legendaries {
		if Legendaries[i].ID == id {
			return &Legendaries[i]
		}
	}
	return nil
}

var (
	slotBases = [Slots][]string{{"Helm", "Hood", "Crown", "Visor", "Circlet"}, {"Breastplate", "Robe", "Vest", "Hauberk", "Tunic"},
		{"Gauntlets", "Gloves", "Grips", "Handwraps"}, {"Boots", "Sabatons", "Treads", "Striders"}, {"Ring", "Band", "Signet", "Loop"},
		{"Charm", "Idol", "Talisman", "Totem", "Relic"}}
	slotPrimary = [Slots][]string{{StHP, StShadow, StFrost}, {StHP, StDR}, {StCDR, StPotion, StDR, StPower}, {StSpeed, StFire, StPoison}, {StFire, StFrost, StShadow, StPoison, StRegen, StPower}, {StPickup, StPotion, StRegen, StCDR, StPower}}
	statPrefix  = map[string]string{StHP: "Stalwart", StSpeed: "Swift", StDR: "Ironbound", StFire: "Emberward", StFrost: "Frostlined", StShadow: "Duskwoven",
		StPoison: "Venomproof", StPotion: "Alchemist's", StRegen: "Mending", StCDR: "Quickened", StPickup: "Magnetic", StPower: "Arcane"}
	poorPrefix = []string{"Cracked", "Frayed", "Rusty", "Moth-Eaten", "Singed"}
	suffixes   = []string{"of the Raid Floor", "of Second Chances", "of the Unwiped", "of Standing Elsewhere", "of the Safe Spot", "of Bad Pulls",
		"of the Last Pull", "of One More Try", "of the Repair Bill", "of the Pug Leader", "of Reading the Guide", "of the Clean Kill"}
)

// ILvlFor: item level by where it dropped (no maximum, spec §12).
func ILvlFor(tier, enc int) int { return 5 + tier*8 + enc/3 }

// MakeGear generates the item a drop gives. minRarity raises the floor
// (a tier clear gives Uncommon or better). Deterministic from the RNG.
func MakeGear(g *RNG, tier, enc, minRarity int) *Gear {
	roll := g.Intn(1000)
	rar := Poor
	for i, o := range rarityOdds {
		if roll < o {
			rar = i
			break
		}
		roll -= o
	}
	rar = max(rar, minRarity)
	it := &Gear{Rarity: rar, ILvl: ILvlFor(tier, enc), Tier: tier, Enc: enc, New: true}
	it.ID = fmt.Sprintf("t%de%d-%x", tier, enc, g.Next()&0xFFFFFF)
	var keys []string
	if rar == Legendary {
		l := Legendaries[g.Intn(len(Legendaries))]
		it.Slot, it.Name, it.Legendary, keys = l.Slot, l.Name, l.ID, append(keys, l.Stats...)
	} else {
		it.Slot = g.Intn(Slots)
		p := slotPrimary[it.Slot]
		keys = append(keys, p[g.Intn(len(p))])
		for len(keys) < rarityStat[rar] {
			k := StatOrder[g.Intn(len(StatOrder))]
			dup := false
			for _, e := range keys {
				dup = dup || e == k
			}
			if !dup {
				keys = append(keys, k)
			}
		}
	}
	for _, k := range keys {
		v := float64(it.ILvl) * rarityMult[rar] * statScale[k] * g.Range(0.85, 1.15)
		if k == StHP {
			v = math.Round(v)
		} else if k == StRegen {
			v = math.Round(v*10) / 10
		} else {
			v = math.Round(v*1000) / 1000
		}
		it.Stats = append(it.Stats, Stat{k, v})
	}
	if it.Name == "" {
		base := slotBases[it.Slot][g.Intn(len(slotBases[it.Slot]))]
		switch {
		case rar == Poor:
			it.Name = poorPrefix[g.Intn(len(poorPrefix))] + " " + base
		case rar >= Rare:
			it.Name = statPrefix[keys[0]] + " " + base + " " + suffixes[g.Intn(len(suffixes))]
		default:
			it.Name = statPrefix[keys[0]] + " " + base
		}
	}
	return it
}

// Upgrades (spec §11): the level-up choices, each with a rank limit.
type UpgradeInfo struct {
	ID, Name, Desc string
	Max            int
}

// Upgrades (spec §11's pool).
var Upgrades = []UpgradeInfo{
	{"vitality", "Vitality", "+12 maximum health per rank.", 5},
	{"swiftness", "Swiftness", "+5% movement speed per rank.", 4},
	{"ironskin", "Iron Skin", "+5% damage reduction per rank.", 4},
	{"fireres", "Fire Resistance", "+10% fire resistance per rank.", 4},
	{"frostres", "Frost Resistance", "+10% frost resistance per rank.", 4},
	{"shadowres", "Shadow Resistance", "+10% shadow resistance per rank.", 4},
	{"poisonres", "Poison Resistance", "+10% poison resistance per rank.", 4},
	{"alchemist", "Alchemist", "Potions heal 20% more per rank.", 4},
	{"magnet", "Potion Magnet", "+40% pickup radius per rank.", 3},
	{"regen", "Regeneration", "+0.4 health per second per rank.", 4},
	{"blink", "Blink", "Press Shift to teleport a short way (every 10 seconds, 2 seconds faster per rank).", 3},
	{"sprint", "Sprint", "When you're hit, run 40% faster for 1.5 seconds (every 8 seconds).", 1},
	{"divine", "Divine Protection", "A hit of 25 or more makes you immune for 1.5 seconds (every 40 seconds, faster per rank).", 3},
	{"laststand", "Last Stand", "Below 25% health, gain a 15-point shield per rank (once per encounter).", 3},
	{"secondwind", "Second Wind", "Recover 10 health per rank after each encounter.", 3},
	{"cheatdeath", "Cheat Death", "Survive a fatal hit with 1 health, once per raid tier.", 1},
}

// UpgradeByID finds one.
func UpgradeByID(id string) *UpgradeInfo {
	for i := range Upgrades {
		if Upgrades[i].ID == id {
			return &Upgrades[i]
		}
	}
	return nil
}

// Hero is the Adventure character (saved locally, spec §18).
type Hero struct {
	Name     string            `json:"name"`
	Level    int               `json:"level"`
	XP       int               `json:"xp"`
	Equip    [Slots]*Gear      `json:"equip"`
	Bag      []*Gear           `json:"bag"`
	Upgrades map[string]int    `json:"upgrades"`
	Pending  int               `json:"pending"` // upgrade choices owed
	Offer    []string          `json:"offer,omitempty"`
	Seed     uint64            `json:"seed"`
	Tier     int               `json:"tier"` // the checkpoint: the tier the next run starts at
	BestTier int               `json:"best_tier"`
	Looted   map[string]bool   `json:"looted"` // "tier:enc" that already dropped (no rerolls)
	Found    map[string]string `json:"found"`  // legendary collection: id -> date found
	NoTips   bool              `json:"no_tips,omitempty"`
	Drops    int               `json:"drops"`
	Wipes    int               `json:"wipes"`
	Salvaged int               `json:"salvaged"`
	Phoenix  int               `json:"phoenix"` // tier Heart of the Phoenix last saved you
}

// BagMax: the bag's size; past it the weakest unfavourited item salvages.
const BagMax = 30

// NewHero starts a level 1 character.
func NewHero(seed uint64) *Hero {
	return &Hero{Name: "Raider", Level: 1, Seed: seed | 1, Tier: 1, BestTier: 1, Upgrades: map[string]int{}, Looted: map[string]bool{}, Found: map[string]string{}}
}

func (h *Hero) norm() {
	if h.Upgrades == nil {
		h.Upgrades = map[string]int{}
	}
	if h.Looted == nil {
		h.Looted = map[string]bool{}
	}
	if h.Found == nil {
		h.Found = map[string]string{}
	}
	h.Level, h.Tier, h.BestTier = max(1, h.Level), max(1, h.Tier), max(1, h.BestTier)
}

// XPNeed: character XP from a level to the next (infinite, spec §11).
func XPNeed(level int) int { return 80 + 40*level }

// GainXP adds character XP; every second level owes an upgrade choice.
// Returns levels gained.
func (h *Hero) GainXP(n int) int {
	h.norm()
	h.XP += n
	got := 0
	for h.XP >= XPNeed(h.Level) {
		h.XP -= XPNeed(h.Level)
		h.Level++
		got++
		if h.Level%2 == 0 {
			h.Pending++
		}
	}
	if h.Pending > 0 && len(h.Offer) == 0 {
		h.Offer = h.offer()
	}
	return got
}

// offer: three different upgrades that aren't maxed (seeded: reloading
// doesn't reroll).
func (h *Hero) offer() []string {
	g := NewRNG(h.Seed ^ uint64(h.Level)*0x9E3779B97F4A7C15 ^ uint64(len(h.Upgrades))*977)
	var open []string
	for _, u := range Upgrades {
		if h.Upgrades[u.ID] < u.Max {
			open = append(open, u.ID)
		}
	}
	var out []string
	for len(out) < 3 && len(open) > 0 {
		i := g.Intn(len(open))
		out = append(out, open[i])
		open = append(open[:i], open[i+1:]...)
	}
	return out
}

// Choose takes one of the offered upgrades.
func (h *Hero) Choose(id string) bool {
	h.norm()
	ok := false
	for _, o := range h.Offer {
		ok = ok || o == id
	}
	if !ok || h.Pending <= 0 {
		return false
	}
	h.Upgrades[id]++
	h.Pending--
	h.Offer = nil
	if h.Pending > 0 {
		h.Offer = h.offer()
	}
	return true
}

// Rank of an upgrade.
func (h *Hero) Rank(id string) int { return h.Upgrades[id] }

// Has: a legendary effect equipped.
func (h *Hero) Has(leg string) bool {
	for _, it := range h.Equip {
		if it != nil && it.Legendary == leg {
			return true
		}
	}
	return false
}

// Raw: a stat summed from gear and upgrades, before the soft caps.
func (h *Hero) Raw(k string) float64 {
	v := 0.0
	for _, it := range h.Equip {
		v += it.Stat(k)
	}
	u := h.Upgrades
	switch k {
	case StHP:
		v += 12 * float64(u["vitality"])
	case StSpeed:
		v += 0.05 * float64(u["swiftness"])
	case StDR:
		v += 0.05 * float64(u["ironskin"])
	case StFire:
		v += 0.1 * float64(u["fireres"])
	case StFrost:
		v += 0.1 * float64(u["frostres"])
	case StShadow:
		v += 0.1 * float64(u["shadowres"])
	case StPoison:
		v += 0.1 * float64(u["poisonres"])
	case StPotion:
		v += 0.2 * float64(u["alchemist"])
	case StPickup:
		v += 0.4 * float64(u["magnet"])
	case StRegen:
		v += 0.4 * float64(u["regen"])
	}
	return v
}

// Stat: a stat after its soft cap (diminishing returns toward the cap).
func (h *Hero) Stat(k string) float64 {
	v := h.Raw(k)
	if c, ok := statCap[k]; ok && v > 0 {
		return c * (1 - math.Exp(-v/c))
	}
	return v
}

// MaxHP: 100 plus gear and Vitality.
func (h *Hero) MaxHP() float64 { return RaidMaxHP + math.Max(0, h.Stat(StHP)) }

// ItemLevel: the average item level worn (empty slots count 0).
func (h *Hero) ItemLevel() int {
	t := 0
	for _, it := range h.Equip {
		if it != nil {
			t += it.ILvl
		}
	}
	return t / Slots
}

// Better: whether an item would be an upgrade over what's worn.
func (h *Hero) Better(it *Gear) bool { return it != nil && it.Score() > h.Equip[it.Slot].Score()+0.5 }

// AddLoot puts a drop in the bag (and the collection, for a legendary).
// A full bag salvages its weakest unfavourited item.
func (h *Hero) AddLoot(it *Gear, day string) {
	h.norm()
	h.Drops++
	if it.Legendary != "" {
		if _, ok := h.Found[it.Legendary]; !ok {
			h.Found[it.Legendary] = day
		}
	}
	h.Bag = append([]*Gear{it}, h.Bag...)
	for len(h.Bag) > BagMax {
		worst := -1
		for i, b := range h.Bag {
			if !b.Fav && b.Legendary == "" && (worst < 0 || b.Score() < h.Bag[worst].Score()) {
				worst = i
			}
		}
		if worst < 0 {
			break
		}
		h.Salvage(h.Bag[worst].ID)
	}
}

// Find an item in the bag.
func (h *Hero) Find(id string) (int, *Gear) {
	for i, it := range h.Bag {
		if it.ID == id {
			return i, it
		}
	}
	return -1, nil
}

// EquipItem wears a bag item; what was worn goes to the bag.
func (h *Hero) EquipItem(id string) bool {
	i, it := h.Find(id)
	if it == nil {
		return false
	}
	it.New = false
	old := h.Equip[it.Slot]
	h.Equip[it.Slot] = it
	h.Bag = append(h.Bag[:i], h.Bag[i+1:]...)
	if old != nil {
		h.Bag = append([]*Gear{old}, h.Bag...)
	}
	return true
}

// SalvageXP: what salvaging an item gives (character XP).
func SalvageXP(it *Gear) int { return max(1, it.ILvl*(it.Rarity+1)/4) }

// Salvage breaks a bag item down into character XP. Favourites are kept.
func (h *Hero) Salvage(id string) int {
	i, it := h.Find(id)
	if it == nil || it.Fav {
		return 0
	}
	h.Bag = append(h.Bag[:i], h.Bag[i+1:]...)
	h.Salvaged++
	n := SalvageXP(it)
	h.GainXP(n)
	return n
}

// Favorite toggles an item's star.
func (h *Hero) Favorite(id string) {
	if _, it := h.Find(id); it != nil {
		it.Fav = !it.Fav
	}
}

// QuickEquip wears every recommended upgrade; returns how many.
func (h *Hero) QuickEquip() int {
	n := 0
	for {
		best := -1
		for i, it := range h.Bag {
			if h.Better(it) && (best < 0 || it.Score()-h.Equip[it.Slot].Score() > h.Bag[best].Score()-h.Equip[h.Bag[best].Slot].Score()) {
				best = i
			}
		}
		if best < 0 {
			return n
		}
		h.EquipItem(h.Bag[best].ID)
		n++
	}
}

// SeenAll marks the bag's items as seen.
func (h *Hero) SeenAll() {
	for _, it := range h.Bag {
		it.New = false
	}
}

// NewCount: unseen items in the bag.
func (h *Hero) NewCount() int {
	n := 0
	for _, it := range h.Bag {
		if it.New {
			n++
		}
	}
	return n
}

// SortedBag: recommended upgrades first, then newest.
func (h *Hero) SortedBag() []*Gear {
	out := append([]*Gear(nil), h.Bag...)
	sort.SliceStable(out, func(i, j int) bool {
		bi, bj := h.Better(out[i]) && !h.NoTips, h.Better(out[j]) && !h.NoTips
		return bi && !bj
	})
	return out
}

// Copy: a deep copy (the overlay keeps one per window).
func (h *Hero) Copy() *Hero {
	if h == nil {
		return nil
	}
	c := *h
	c.Bag = make([]*Gear, len(h.Bag))
	for i, it := range h.Bag {
		x := *it
		x.Stats = append([]Stat(nil), it.Stats...)
		c.Bag[i] = &x
	}
	for i, it := range h.Equip {
		if it != nil {
			x := *it
			x.Stats = append([]Stat(nil), it.Stats...)
			c.Equip[i] = &x
		}
	}
	c.Upgrades, c.Looted, c.Found = map[string]int{}, map[string]bool{}, map[string]string{}
	for k, v := range h.Upgrades {
		c.Upgrades[k] = v
	}
	for k, v := range h.Looted {
		c.Looted[k] = v
	}
	for k, v := range h.Found {
		c.Found[k] = v
	}
	c.Offer = append([]string(nil), h.Offer...)
	return &c
}
