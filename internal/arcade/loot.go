package arcade

// Loot Goblin (handoff §5): an inventory puzzle. Loot drops three at a
// time from the seed's sequence (the same drops for everyone on the day's
// challenge); fit what's worth most into a 7×5 bag before 60 seconds run
// out. Smaller items are worth more per square, big ones more in total,
// and drops get better the deeper you dig. Score: the value inside the
// bag when time runs out. Names and icons are AFKed's own.

// Bag size and run length.
const (
	BagW, BagH = 7, 5
	LootLength = 60.0
	LootOffers = 3
)

// Rarities, lowest to highest (handoff colours: gray, green, blue,
// purple, orange, red).
var Rarities = []string{"Common", "Uncommon", "Rare", "Epic", "Legendary", "Mythic"}

// RarityColors (RGB) for the board.
var RarityColors = []uint32{0x9D9D9D, 0x1EFF00, 0x0070DD, 0xA335EE, 0xFF8000, 0xE5323C}

// LootTiers: score thresholds for tiers 1..4 (4 = Certified Loot Goblin).
var LootTiers = []int{800, 1800, 3000, 4500}

// LootTierNames.
var LootTierNames = []string{"Pocket Lint", "Vendor Regular", "Bag Enjoyer", "Hoarder", "Certified Loot Goblin"}

// Item is one piece of loot.
type Item struct {
	N      int // position in the drop sequence
	Name   string
	Icon   string // icon family: blade, potion, gem, purse, scroll, ring, helm, boot, relic, shroom
	Rarity int
	W, H   int
	Value  int
}

// Placed is an item in the bag (its top-left cell; W and H as placed).
type Placed struct {
	Item
	CX, CY int
}

// LootRun is one run.
type LootRun struct {
	Seed   uint64
	Tick   int
	Offers []*Item // up to LootOffers; nil = an empty pile slot
	Bag    []Placed
	next   int
	Log    []LootMove
}

// LootMove is one logged action.
type LootMove struct {
	Tick int
	Op   string // take, move, drop, skip
	A    int    // offer index or bag index
	CX   int
	CY   int
	Rot  bool
}

// NewLoot starts a run.
func NewLoot(seed uint64) *LootRun {
	l := &LootRun{Seed: seed}
	for i := 0; i < LootOffers; i++ {
		l.Offers = append(l.Offers, l.drop())
	}
	return l
}

var lootShapes = [][2]int{{1, 1}, {1, 1}, {1, 2}, {2, 1}, {2, 2}, {1, 3}, {3, 1}, {2, 3}, {3, 2}}

var lootBase = []int{6, 14, 32, 75, 170, 400}

var lootNames = map[string][]string{
	"blade":  {"Butter Knife of Mild Peril", "Sword of Questionable Edge", "Blade of the Fallen Pug Leader", "Cleaver of Unreasonable Damage", "Edge of the Last Pull", "Oathbreaker of the Wipe"},
	"potion": {"Lukewarm Health Tonic", "Fizzy Mana Draught", "Elixir of Mostly Living", "Phial of Raid Night Courage", "Flask of Endless Respec", "Bottled Comeback"},
	"gem":    {"Cloudy Pebble", "Polished River Stone", "Sapphire of Overthinking", "Amethyst of the Meta", "Sunfire Opal", "Heart of the Final Boss"},
	"purse":  {"Purse of Loose Copper", "Coin Pouch of Small Wins", "Satchel of Daily Rewards", "Chest of Patch Notes Gold", "Hoard of the Hardcore Casual", "Vault Key of the Sweats"},
	"scroll": {"Soggy Map Fragment", "Scroll of Minor Recall", "Tome of Patch History", "Codex of the Tier List", "Manuscript of Perfect Rotation", "Scroll of Everyone's Cooldowns"},
	"ring":   {"Copper Band", "Ring of Slight Resolve", "Signet of the Main Tank", "Loop of the Parse", "Band of Unshared Loot", "Ring of Infinite Queue"},
	"helm":   {"Dented Pot Lid", "Cap of Fair Weather", "Helm of the Pull Timer", "Crown of the Off-Tank", "Visage of Seventeen Wipes", "Crown of the World First"},
	"boot":   {"Left Boot (Right Missing)", "Sandals of Light Jogging", "Treads of the Late Runback", "Greaves of Perfect Positioning", "Boots of Never Standing in Fire", "Stride of the Speedrunner"},
	"relic":  {"Mysterious Doodad", "Idol of Mild Interest", "Totem of Questionable Origin", "Relic of the Old Expansion", "Artifact of Lost Saves", "Shard of the AFK Gods"},
	"shroom": {"Suspicious Mushroom", "Glowcap of Bad Ideas", "Toadstool of Second Chances", "Truffle of Raid Buffs", "Mushroom of Infinite Respawn", "Fungus of the Ancients"},
}

var lootIcons = []string{"blade", "potion", "gem", "purse", "scroll", "ring", "helm", "boot", "relic", "shroom"}

// drop: the next item of the seed's sequence.
func (l *LootRun) drop() *Item {
	n := l.next
	l.next++
	r := NewRNG(l.Seed ^ (uint64(n+1) * 0xD1B54A32D192ED03))
	// Better odds the deeper the dig (handoff: "discover increasingly
	// valuable loot").
	depth := float64(n) / 40
	weights := []float64{52 - 30*min(depth, 1), 27, 13 + 6*min(depth, 1), 5.5 + 7*min(depth, 1), 2 + 5*min(depth, 1), 0.5 + 2.5*min(depth, 1)}
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	x := r.Float() * sum
	rar := 0
	for i, w := range weights {
		if x < w {
			rar = i
			break
		}
		x -= w
	}
	sh := lootShapes[r.Intn(len(lootShapes))]
	icon := lootIcons[r.Intn(len(lootIcons))]
	cells := sh[0] * sh[1]
	v := float64(lootBase[rar]) * (1 + 0.6*float64(cells-1)) * r.Range(0.85, 1.15)
	return &Item{N: n, Name: lootNames[icon][rar], Icon: icon, Rarity: rar, W: sh[0], H: sh[1], Value: int(v + 0.5)}
}

// T: seconds into the run.
func (l *LootRun) T() float64 { return float64(l.Tick) * Tick }

// Done: time's up.
func (l *LootRun) Done() bool { return l.T() >= LootLength }

// Step advances one tick.
func (l *LootRun) Step() {
	if !l.Done() {
		l.Tick++
	}
}

// grid: which bag item covers each cell (-1 empty), skipping one index.
func (l *LootRun) grid(skip int) [BagH][BagW]int {
	var g [BagH][BagW]int
	for y := range g {
		for x := range g[y] {
			g[y][x] = -1
		}
	}
	for i, p := range l.Bag {
		if i == skip {
			continue
		}
		for y := p.CY; y < p.CY+p.H; y++ {
			for x := p.CX; x < p.CX+p.W; x++ {
				g[y][x] = i
			}
		}
	}
	return g
}

// Fits: whether a w×h item fits at (cx, cy), ignoring bag item skip.
func (l *LootRun) Fits(w, h, cx, cy, skip int) bool {
	if cx < 0 || cy < 0 || cx+w > BagW || cy+h > BagH {
		return false
	}
	g := l.grid(skip)
	for y := cy; y < cy+h; y++ {
		for x := cx; x < cx+w; x++ {
			if g[y][x] >= 0 {
				return false
			}
		}
	}
	return true
}

// At: the bag item covering a cell (-1 none).
func (l *LootRun) At(cx, cy int) int {
	if cx < 0 || cy < 0 || cx >= BagW || cy >= BagH {
		return -1
	}
	return l.grid(-1)[cy][cx]
}

func dims(it Item, rot bool) (int, int) {
	if rot {
		return it.H, it.W
	}
	return it.W, it.H
}

// Take puts offer i into the bag at (cx, cy), rotated or not.
func (l *LootRun) Take(i, cx, cy int, rot bool) bool {
	if l.Done() || i < 0 || i >= len(l.Offers) || l.Offers[i] == nil {
		return false
	}
	it := *l.Offers[i]
	it.W, it.H = dims(it, rot)
	if !l.Fits(it.W, it.H, cx, cy, -1) {
		return false
	}
	l.Bag = append(l.Bag, Placed{it, cx, cy})
	l.Offers[i] = l.drop()
	l.Log = append(l.Log, LootMove{l.Tick, "take", i, cx, cy, rot})
	return true
}

// Move moves bag item j to (cx, cy), rotated from how it lies or not.
func (l *LootRun) Move(j, cx, cy int, rot bool) bool {
	if l.Done() || j < 0 || j >= len(l.Bag) {
		return false
	}
	it := l.Bag[j].Item
	it.W, it.H = dims(it, rot)
	if !l.Fits(it.W, it.H, cx, cy, j) {
		return false
	}
	l.Bag[j] = Placed{it, cx, cy}
	l.Log = append(l.Log, LootMove{l.Tick, "move", j, cx, cy, rot})
	return true
}

// Drop throws bag item j away (making room for better loot).
func (l *LootRun) Drop(j int) bool {
	if l.Done() || j < 0 || j >= len(l.Bag) {
		return false
	}
	l.Bag = append(l.Bag[:j], l.Bag[j+1:]...)
	l.Log = append(l.Log, LootMove{Tick: l.Tick, Op: "drop", A: j})
	return true
}

// Skip passes on offer i; the next drop takes its place.
func (l *LootRun) Skip(i int) bool {
	if l.Done() || i < 0 || i >= len(l.Offers) {
		return false
	}
	l.Offers[i] = l.drop()
	l.Log = append(l.Log, LootMove{Tick: l.Tick, Op: "skip", A: i})
	return true
}

// Value: what the bag holds now.
func (l *LootRun) Value() int {
	v := 0
	for _, p := range l.Bag {
		v += p.Value
	}
	return v
}

// LootTier for a score: 0..4.
func LootTier(score int) int {
	t := 0
	for i, th := range LootTiers {
		if score >= th {
			t = i + 1
		}
	}
	return t
}

// Result of a finished run.
func (l *LootRun) Result() Result {
	r := Result{Game: Loot, Score: l.Value(), Seconds: l.T(), Tier: LootTier(l.Value()), Rarities: map[string]int{}, ItemsHeld: len(l.Bag), Completed: l.Done()}
	for _, p := range l.Bag {
		r.Rarities[Rarities[p.Rarity]]++
	}
	return r
}

// ReplayLoot re-runs a logged run and returns its score.
func ReplayLoot(seed uint64, log []LootMove) int {
	l := NewLoot(seed)
	i := 0
	for !l.Done() {
		for i < len(log) && log[i].Tick <= l.Tick {
			m := log[i]
			switch m.Op {
			case "take":
				l.Take(m.A, m.CX, m.CY, m.Rot)
			case "move":
				l.Move(m.A, m.CX, m.CY, m.Rot)
			case "drop":
				l.Drop(m.A)
			case "skip":
				l.Skip(m.A)
			}
			i++
		}
		l.Step()
	}
	return l.Value()
}
