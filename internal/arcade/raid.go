package arcade

import (
	"fmt"
	"math"
)

// Don't Stand in the Fire: Endless Raid (founder spec "Endless Raid",
// 2026-12-13). 20 encounters per raid tier, in the same order every tier,
// then the next tier: harder, and each encounter unlocks more of its own
// abilities. One health bar (100 HP), no healers, potions on the floor.
//
// Everything runs from a seed in fixed 60 Hz ticks, so a ranked run is the
// same raid for everyone and a logged run replays to the same result.
// Encounters are data (the table at the bottom): a primary mechanic and a
// pool of additional abilities with the tier each unlocks at, all built
// from the same few systems (ground effects, beams, projectiles, enemies,
// pickups, player debuffs). A new encounter is a new entry, not new engine.
//
// The encounters are inspired by classic raid mechanics; their names here
// are AFKed's own, with no third-party boss names or art (spec §29).

// Raid constants (configurable in one place, spec §8).
const (
	RaidEncounters   = 20
	RaidEncounterDur = 10.0 // seconds of fighting per encounter
	RaidFinalDur     = 18.0 // Everything Is on Fire
	RaidAnnounce     = 2.5  // the raid warning before each encounter
	RaidCamp         = 3.0  // the safe camp after encounter 20
	RaidMaxHP        = 100.0
	RaidPlayerR      = 0.022
	RaidSpeed        = 0.42
	raidMaxZones     = 48
	raidMaxShots     = 60
	raidMaxEnemies   = 40
)

// TierNames (spec §5); past the table, "Endless Prestige N".
var TierNames = map[int]string{1: "Raid Finder", 2: "Normal", 3: "Heroic", 4: "Mythic", 5: "Nightmare", 6: "Legendary", 7: "Certified Sweat",
	10: "No-Lifer", 15: "Raid God", 25: "Ascended", 50: "Immortal", 100: "Endless Prestige"}

// TierName: the name a tier goes by.
func TierName(t int) string {
	best := 1
	for k := range TierNames {
		if k <= t && k > best {
			best = k
		}
	}
	if t >= 100 {
		return fmt.Sprintf("Endless Prestige %d", t-99)
	}
	return TierNames[best]
}

// Tier scaling with soft caps (spec §5: targets, never uncapped).
func tierSpeed(t int) float64  { return softCap(math.Pow(1.15, float64(t-1)), 2.2) }
func tierDamage(t int) float64 { return softCap(math.Pow(1.15, float64(t-1)), 4.0) }

// TierDamage: how hard this tier hits, against tier 1 (the HUD shows it).
func TierDamage(t int) float64 { return tierDamage(t) }
func tierPotion(t int) float64 { return math.Max(0.40, math.Pow(0.95, float64(t-1))) }

// Tiers are faster, not shorter (founder, 2026-12-14): warnings and
// countdowns keep their tier-1 length so they stay readable; mechanics
// come more often and move faster, and they hit harder.
func tierWarn(t int) float64 { return 2.4 }
func tierDensity(t int) float64 {
	return 1 + 0.12*math.Max(0, float64(t-1))
}

// softCap: grows freely below the cap, then ever more slowly toward 2×cap.
func softCap(v, c float64) float64 {
	if v <= c {
		return v
	}
	return c + c*(1-math.Exp(-(v-c)/c))
}

// extrasAt: how many additional abilities an encounter has at a tier
// (spec §6: 1–2 primary only; 3–4 one; 5–7 two; 8–10 three; 11+ all).
func extrasAt(t int) int {
	switch {
	case t <= 2:
		return 0
	case t <= 4:
		return 1
	case t <= 7:
		return 2
	case t <= 10:
		return 3
	}
	return 99
}

// Zone is a ground effect: it warns, then hurts while active.
type Zone struct {
	Shape      string // circle, rect, ring (inner R0, outer R), outside (outside a safe circle), quad (all but quadrant Q)
	X, Y, R    float64
	R0         float64
	W, H       float64
	Q          int
	Safe2      bool // quad: a second safe quadrant, Q2 (the next one, while it glows)
	Q2         int
	VX, VY, VR float64 // drift and growth per second
	Start      float64 // run time the warning starts
	Warn, Life float64
	Burst      bool // hits once when it goes off (else burns while you stand in it)
	Dmg        float64
	Kind       string // fire, poison, frost, shadow, sand, nature, arcane (colours)
	Label      string // a symbol drawn on it ("+", "−")
	Hit        bool   // a burst that already hit
}

// Beam rotates about a pivot.
type Beam struct {
	X, Y, A, AV, W float64
	Start, Warn    float64
	Life           float64
	Dmg            float64
}

// Shot is a projectile.
type Shot struct {
	X, Y, VX, VY, R, Dmg float64
	Kind                 string
	Born                 float64
}

// Enemy chases, orbits or wanders; touching one hurts.
type Enemy struct {
	Kind    string // whelp, elemental, zombie, panther, scarab, slime, tentacle, guard, spinner, swarm, son
	X, Y, R float64
	Speed   float64
	Mode    string // chase, wander, orbit, still
	VX, VY  float64
	Ready   float64 // run time it becomes active (spawn warning before)
	End     float64 // run time it leaves (0 = stays for the encounter)
	Dmg     float64
	A       float64 // orbit angle
}

// Pickup lies on the floor.
type Pickup struct {
	Kind      string // potion, greater, poison (protective buff), spore
	X, Y      float64
	Born, End float64
}

// Block stops a frost blast or flame buffet (line of sight).
type Block struct{ X, Y, W, H float64 }

// RaidRun is one run.
type RaidRun struct {
	Seed     uint64
	Tick     int
	X, Y     float64
	HP       float64
	Dead     bool
	Cause    string
	Ranked   bool
	Practice int // encounter repeated in practice (0 = the raid)
	Strikes  int // practice: times a mechanic hit you; PracticeStrikes ends it

	// The boss (founder, 2026-12-14: "hit space bar while you are avoiding
	// and that is what DPS's the boss and you see boss health at the
	// top"): an encounter ends when its boss reaches 0 HP. Holding Space
	// channels damage, slows you and drains mana; mana potions refill it.
	BossHP, BossMax float64
	Mana, MaxMana   float64
	Channeling      bool
	ManaPots        int

	Completed int     // encounters survived
	Phase     string  // announce, fight, camp
	FightT    float64 // seconds spent fighting (the clock the player sees)
	PhaseT    float64 // seconds into the phase
	Enc       int     // 0..19
	Tier      int

	Zones   []*Zone
	Beams   []*Beam
	Shots   []*Shot
	Enemies []*Enemy
	Pickups []*Pickup
	Blocks  []Block
	Origin  [2]float64 // where a blast or buffet comes from

	// Player debuffs and buffs.
	Bomb, Inject, Doom    float64 // countdowns (0 = none)
	Polarity              int     // +1 / −1 (0 = none)
	PolarityCheck         float64 // countdown to the next check
	Marks                 [4]float64
	Stacks                float64 // flame buffet
	HealBlock             bool
	PoisonBuff, SporeBuff float64 // seconds left
	Haste                 float64 // movement × while > 0 (Burning Adrenaline)
	Inv                   float64 // brief immunity after a hit
	tickAcc               float64

	// The run's story (results, achievements).
	DamageTaken, Healed float64
	Potions             int
	Flawless            int // encounters without damage
	encHurt, tierHurt   bool
	struck              bool // practice: a strike this round
	tierHealed          bool
	ClearedNoHeal       bool     // a tier cleared without healing
	ClearedNoDamage     bool     // a tier cleared without damage
	DancedClean         bool     // Safety Dance without damage
	WhelpsSurvived      bool     // Deep Breath with whelps (tier 3+)
	New                 []string // abilities announced for this encounter
	Flash               float64  // red flash on damage (seconds)
	Glow                float64  // green glow on healing

	// Endless Adventure (nil in Ranked and practice: standardized).
	Hero      *Hero
	MaxHP     float64
	Shield    float64            // absorbs damage first (Last Stand, Last Light)
	CD        map[string]float64 // ability and legendary cooldowns (seconds left)
	Imm       map[string]float64 // damage kinds you're immune to (seconds left)
	SlowT     float64            // Hourglass: enemies and projectiles at half speed
	SprintT   float64            // Sprint: faster for a moment
	Drops     []*LootDrop        // loot on the floor (shown in safe moments)
	Toast     string             // "Loot: …", "Level up!", "Cheat Death!"
	ToastT    float64            // seconds the toast shows
	ToastCol  uint32             // its colour (a rarity's)
	CampWait  bool               // Adventure camp: waits for Continue
	XPGained  int                // character XP this run
	Levels    int                // character levels this run
	Looted    []*Gear            // what dropped this run (results)
	Day       string             // today, for the legendary collection
	Saved     bool               // set when the hero changed (the app saves)
	usedLast  bool
	usedCheat bool
	actPrev   bool

	rng   *RNG
	in    FireInput
	Log   []FireInput
	clock map[string]float64 // per-encounter timers
}

// FireInput: held directions or a mouse target, from a tick on.
type FireInput struct {
	Tick   int
	Dir    uint8
	Act    bool // Shift: Blink / Shadowstep (Adventure)
	Attack bool // Space held: channel damage into the boss (founder, 2026-12-14)
	Mouse  bool
	MX, MY float64
}

// Directions.
const (
	DirUp uint8 = 1 << iota
	DirDown
	DirLeft
	DirRight
)

// NewRaid starts a raid. practice > 0 repeats that encounter (1..20) at
// the given tier.
func NewRaid(seed uint64, ranked bool, practice, tier int) *RaidRun {
	if tier < 1 {
		tier = 1
	}
	r := &RaidRun{Seed: seed, X: 0.5, Y: 0.62, HP: RaidMaxHP, MaxHP: RaidMaxHP, Ranked: ranked, Practice: practice, Tier: tier, rng: NewRNG(seed), clock: map[string]float64{}}
	if practice > 0 {
		r.Enc = practice - 1
	}
	r.startEncounter()
	return r
}

// LootDrop is gear lying on the floor (it's already in the bag: picking it
// up is for the eyes, and it never needs to be fetched mid-fight).
type LootDrop struct {
	Gear      *Gear
	X, Y      float64
	Born, End float64
}

// NewAdventure starts an Adventure run at the character's checkpoint.
func NewAdventure(h *Hero, day string) *RaidRun {
	h.norm()
	r := NewRaid(h.Seed^uint64(h.Tier)*0x9E3779B97F4A7C15^uint64(h.Wipes+1)*0x2545F4914F6CDD1D, false, 0, h.Tier)
	r.Hero, r.Day = h, day
	r.MaxHP = h.MaxHP()
	r.HP = r.MaxHP
	r.CD, r.Imm = map[string]float64{}, map[string]float64{}
	return r
}

// Adventure: whether this is an Adventure run.
func (r *RaidRun) Adventure() bool { return r.Hero != nil }

// cool: a cooldown, shortened by cooldown reduction.
func (r *RaidRun) cool(name string, secs float64) {
	r.CD[name] = secs * (1 - r.Hero.Stat(StCDR))
}

// Ready: whether an ability's cooldown is over.
func (r *RaidRun) Ready(name string) bool { return r.CD[name] <= 0 }

// BlinkCD: Blink's (or Shadowstep's) cooldown, 0 when it can't be used.
func (r *RaidRun) BlinkCD() float64 {
	if r.Hero == nil {
		return 0
	}
	switch {
	case r.Hero.Rank("blink") > 0:
		return 12 - 2*float64(r.Hero.Rank("blink"))
	case r.Hero.Has("shadowstep"):
		return 8
	}
	return 0
}

func (r *RaidRun) toast(t string, col uint32) {
	r.Toast, r.ToastT, r.ToastCol = t, 3, col
}

// damageKind: which resistance a cause meets ("" = none, only armour).
func damageKind(cause string) string {
	switch cause {
	case "fire", "living bomb", "adrenaline", "flame buffet", "elemental", "whelp":
		return StFire
	case "frost", "frost blast":
		return StFrost
	case "shadow", "void", "beam", "doom", "marks":
		return StShadow
	case "poison", "blood siphon", "slime", "blood":
		return StPoison
	}
	return ""
}

// T: seconds survived.
func (r *RaidRun) T() float64 { return float64(r.Tick) * Tick }

// Dur: the current encounter's length.
func (r *RaidRun) Dur() float64 {
	if r.Enc == RaidEncounters-1 {
		return RaidFinalDur
	}
	return RaidEncounterDur
}

// Encounter: the one on now.
func (r *RaidRun) Encounter() *Encounter { return &Encounters[r.Enc] }

// Progress: 0..1 through the current encounter's fight.
func (r *RaidRun) Progress() float64 {
	if r.Phase != "fight" {
		return 0
	}
	if r.BossMax <= 0 {
		return 0
	}
	return math.Min(1, 1-r.BossHP/r.BossMax) // the boss's health taken
}

// Score ranks runs (spec §19): encounters completed, then progress through
// the current one, then health left.
func (r *RaidRun) Score() int {
	return r.Completed*1000 + int(r.Progress()*900) + int(math.Max(0, r.HP)*0.99)
}

// RaidScore reads a score back: tier, encounter (1..20) reached.
func RaidScore(score int) (tier, enc int) {
	c := score / 1000
	return c/RaidEncounters + 1, c%RaidEncounters + 1
}

// SetInput changes what the player holds (logged when it changes).
func (r *RaidRun) SetInput(in FireInput) {
	in.Tick = r.Tick
	if in.Dir == r.in.Dir && in.Mouse == r.in.Mouse && in.Attack == r.in.Attack && in.Act == r.in.Act && (!in.Mouse || (math.Abs(in.MX-r.in.MX) < 0.004 && math.Abs(in.MY-r.in.MY) < 0.004)) {
		return
	}
	r.in = in
	r.Log = append(r.Log, in)
}

func (r *RaidRun) startEncounter() {
	r.Phase, r.PhaseT = "announce", 0
	r.Zones, r.Beams, r.Shots, r.Enemies, r.Blocks = nil, nil, nil, nil, nil
	r.Bomb, r.Inject, r.Doom, r.Polarity, r.Stacks = 0, 0, 0, 0, 0
	r.Marks = [4]float64{}
	r.HealBlock, r.Haste = false, 0
	r.clock = map[string]float64{}
	r.encHurt, r.struck = false, false
	r.BossMax = RaidBossBase * bossScale(r.Tier)
	if r.Enc == RaidEncounters-1 {
		r.BossMax *= 1.8 // the finale
	}
	r.BossHP, r.MaxMana, r.Mana, r.Channeling = r.BossMax, RaidManaMax, RaidManaMax, false
	e := r.Encounter()
	r.New = nil
	n := r.extras()
	for i, a := range e.Extras {
		if i < n && a.Tier == r.Tier {
			r.New = append(r.New, a.Announce)
		}
	}
	if e.Setup != nil {
		e.Setup(r)
	}
}

// extras: how many of this encounter's abilities are on.
func (r *RaidRun) extras() int { return min(extrasAt(r.Tier), len(r.Encounter().Extras)) }

// On: whether the encounter's ability i (0-based) is unlocked.
func (r *RaidRun) On(i int) bool { return i < r.extras() }

// Boss fights.
const (
	RaidBossBase    = 110.0 // a tier-1 boss's health
	RaidAttackDPS   = 14.0  // damage per second while channeling
	RaidManaMax     = 100.0
	RaidManaCost    = 18.0 // mana per second channeling
	RaidManaRegen   = 5.0  // mana per second not channeling
	RaidChannelSlow = 0.55 // movement while channeling
	RaidManaPotion  = 45.0
)

// bossScale: bosses grow tougher with the tier, so fights last longer as
// the mechanics speed up.
func bossScale(t int) float64 { return softCap(math.Pow(1.10, float64(t-1)), 4.0) }

// PracticeStrikes: practice ends, failed, on the third time a mechanic
// hits you (audit 2026-12-14 v0.81.1 P0-3: rounds refilled HP, so
// standing still through Living Bomb could never fail).
const PracticeStrikes = 3

// Step advances one tick.
func (r *RaidRun) Step() {
	if r.Dead {
		return
	}
	if r.CampWait {
		return // the Adventure camp waits for Continue
	}
	r.Tick++
	dt := Tick
	r.PhaseT += dt
	r.ToastT = math.Max(0, r.ToastT-dt)
	if r.Hero != nil {
		r.adventureTick(dt)
	}
	r.Inv = math.Max(0, r.Inv-dt)
	r.Flash = math.Max(0, r.Flash-dt)
	r.Glow = math.Max(0, r.Glow-dt)
	r.PoisonBuff = math.Max(0, r.PoisonBuff-dt)
	r.Channeling = r.Phase == "fight" && r.in.Attack && r.Mana > 0 // casting slows this tick's step
	r.move()
	switch r.Phase {
	case "announce":
		if r.PhaseT >= RaidAnnounce {
			r.Phase, r.PhaseT = "fight", 0
		}
		r.collect()
		return
	case "camp":
		if r.Hero != nil {
			r.CampWait = true
			return
		}
		if r.PhaseT >= RaidCamp {
			r.Tier++
			r.Enc = 0
			r.startEncounter()
		}
		return
	}
	// Fighting.
	r.FightT += dt // the HUD clock: never during the intro or camp (audit 2026-12-14 P2)
	e := r.Encounter()
	e.Tick(r)
	for i, a := range e.Extras {
		if r.On(i) && a.Tick != nil {
			a.Tick(r)
		}
	}
	if r.Tier >= 16 && r.Enc != RaidEncounters-1 {
		// Procedural combinations past tier 15: a borrowed mechanic.
		borrowed := (r.Enc*7 + r.Tier) % (RaidEncounters - 1)
		if borrowed != r.Enc {
			r.borrow(borrowed)
		}
	}
	r.potions()
	r.world(dt)
	r.collect()
	r.channel(dt)
	r.debuffs(dt)
	if r.HP <= 0 {
		r.HP, r.Dead = 0, true
		return
	}
	if r.BossHP <= 0 {
		r.BossHP = 0
		r.endEncounter()
	}
}

// borrow runs another encounter's primary mechanic at a lighter rate.
func (r *RaidRun) borrow(i int) {
	if b := Encounters[i].Borrow; b != nil {
		b(r)
	}
}

func (r *RaidRun) endEncounter() {
	if r.Hero != nil {
		r.adventureClear()
	}
	if r.Practice == 0 || !r.struck {
		r.Completed++ // practice counts clean rounds only
	}
	if !r.encHurt {
		r.Flawless++
	}
	if r.Enc == 1 && !r.encHurt {
		r.DancedClean = true
	}
	if r.Enc == 2 && r.Tier >= 3 {
		r.WhelpsSurvived = true
	}
	if r.Practice > 0 {
		// Practice repeats it, from full health: each round is a fresh try
		// at the mechanic (audit 2026-12-14 P2: Living Bomb's second round
		// started at 4 HP after the first cost 96).
		r.HP = r.MaxHP
		r.startEncounter()
		return
	}
	if r.Enc == RaidEncounters-1 {
		// Raid cleared: the camp, a guaranteed potion's healing.
		if !r.tierHealed {
			r.ClearedNoHeal = true
		}
		if !r.tierHurt {
			r.ClearedNoDamage = true
		}
		r.tierHealed, r.tierHurt = false, false
		r.heal(25)
		if r.Hero != nil {
			r.adventureTier()
		}
		r.Phase, r.PhaseT = "camp", 0
		r.Zones, r.Beams, r.Shots, r.Enemies, r.Pickups, r.Blocks = nil, nil, nil, nil, nil, nil
		r.Bomb, r.Inject, r.Doom, r.Polarity = 0, 0, 0, 0
		return
	}
	r.Enc++
	r.startEncounter()
}

func (r *RaidRun) move() {
	speed := RaidSpeed
	if r.Haste > 0 {
		speed *= 1.4
	}
	slow := 0.6
	if r.Hero != nil {
		speed *= 1 + r.Hero.Stat(StSpeed)
		if r.SprintT > 0 {
			speed *= 1.4
		}
		if r.Hero.Has("stormforged") {
			slow = 0.8
		}
	}
	if r.Channeling {
		speed *= RaidChannelSlow // casting: greed against safety
	}
	for _, z := range r.Zones { // sand slows
		if z.Kind == "sand" && !z.Burst && r.active(z) && r.inZone(z, r.X, r.Y) {
			speed *= slow
			break
		}
	}
	if r.in.Mouse {
		ex, ey := r.in.MX-r.X, r.in.MY-r.Y
		if d := math.Hypot(ex, ey); d > 0.004 {
			step := math.Min(d, speed*Tick)
			r.X += ex / d * step
			r.Y += ey / d * step
		}
	} else {
		dx, dy := 0.0, 0.0
		if r.in.Dir&DirUp != 0 {
			dy--
		}
		if r.in.Dir&DirDown != 0 {
			dy++
		}
		if r.in.Dir&DirLeft != 0 {
			dx--
		}
		if r.in.Dir&DirRight != 0 {
			dx++
		}
		if d := math.Hypot(dx, dy); d > 0 {
			r.X += dx / d * speed * Tick
			r.Y += dy / d * speed * Tick
		}
	}
	r.X = math.Max(RaidPlayerR, math.Min(1-RaidPlayerR, r.X))
	r.Y = math.Max(RaidPlayerR, math.Min(1-RaidPlayerR, r.Y))
	// Blocks are solid.
	for _, b := range r.Blocks {
		if r.X > b.X-RaidPlayerR && r.X < b.X+b.W+RaidPlayerR && r.Y > b.Y-RaidPlayerR && r.Y < b.Y+b.H+RaidPlayerR {
			// Push out along the shallowest side.
			l, rr, t, bb := r.X-(b.X-RaidPlayerR), b.X+b.W+RaidPlayerR-r.X, r.Y-(b.Y-RaidPlayerR), b.Y+b.H+RaidPlayerR-r.Y
			switch math.Min(math.Min(l, rr), math.Min(t, bb)) {
			case l:
				r.X = b.X - RaidPlayerR
			case rr:
				r.X = b.X + b.W + RaidPlayerR
			case t:
				r.Y = b.Y - RaidPlayerR
			default:
				r.Y = b.Y + b.H + RaidPlayerR
			}
		}
	}
}

// --- damage and healing ---

// hurt: a hit (brief immunity after), scaled by the tier.
func (r *RaidRun) hurt(base float64, cause string) {
	if r.Inv > 0 || r.Dead || r.Phase != "fight" {
		return
	}
	if r.Hero != nil && r.Hero.Has("aegis") && r.Ready("aegis") {
		r.cool("aegis", 15) // Frozen Aegis takes the whole hit
		r.Inv = 0.7
		r.toast("Frozen Aegis absorbed it", 0x6EC8FF)
		return
	}
	before := r.HP
	r.take(base*tierDamage(r.Tier), cause)
	r.Inv = 0.7
	if r.Practice > 0 && !r.Dead && r.HP < before {
		r.Strikes++
		r.struck = true
		if r.Strikes >= PracticeStrikes {
			r.HP, r.Dead, r.Cause = 0, true, cause
			return
		}
		r.toast(fmt.Sprintf("Failed! Strike %d of %d", r.Strikes, PracticeStrikes), 0xEF4444)
	}
	if h := r.Hero; h != nil && !r.Dead {
		if before-r.HP >= 25 && h.Rank("divine") > 0 && r.Ready("divine") {
			r.Inv = 1.5
			r.cool("divine", 48-8*float64(h.Rank("divine")))
			r.toast("Divine Protection", 0xFDE68A)
		}
		if h.Rank("sprint") > 0 && r.Ready("sprint") {
			r.SprintT = 1.5
			r.cool("sprint", 8)
		}
	}
}

// burn: damage over time (no immunity), per second.
func (r *RaidRun) burn(perSec float64, cause string) {
	r.take(perSec*tierDamage(r.Tier)*Tick, cause)
}

func (r *RaidRun) take(d float64, cause string) {
	if d <= 0 || r.Phase != "fight" {
		return
	}
	if h := r.Hero; h != nil && cause != "decimate" {
		k := damageKind(cause)
		if r.Imm[k] > 0 {
			return
		}
		if k == StFire && h.Has("flamewalker") && r.Ready("flamewalker") {
			r.Imm[k] = 3
			r.cool("flamewalker", 20)
			r.toast("Flamewalker: immune to fire", 0xFF8000)
			return
		}
		if k == StPoison && h.Has("plaguewarden") && r.Ready("plaguewarden") {
			r.Imm[k] = 4
			r.cool("plaguewarden", 15)
			r.toast("Plaguewarden: poison neutralized", 0x7BD34A)
			return
		}
		d *= 1 - h.Stat(StDR)
		if k != "" {
			d *= 1 - h.Stat(k)
		}
		if r.Shield > 0 {
			a := math.Min(r.Shield, d)
			r.Shield -= a
			d -= a
			if d <= 0 {
				return
			}
		}
	}
	r.HP -= d
	r.DamageTaken += d
	r.Flash = 0.25
	r.encHurt, r.tierHurt = true, true
	if h := r.Hero; h != nil {
		switch {
		case r.HP <= 0 && h.Has("phoenix") && (h.Phoenix == 0 || r.Tier >= h.Phoenix+5):
			h.Phoenix, r.HP, r.Inv, r.Saved = r.Tier, math.Min(30, r.MaxHP), 2, true
			r.toast("Heart of the Phoenix: back from the ashes!", 0xFF8000)
		case r.HP <= 0 && h.Rank("cheatdeath") > 0 && !r.usedCheat:
			r.usedCheat, r.HP, r.Inv = true, 1, 1.5
			r.toast("Cheat Death!", 0xFDE68A)
		}
		if r.HP > 0 && r.HP < r.MaxHP*0.25 && h.Rank("laststand") > 0 && !r.usedLast {
			r.usedLast = true
			r.Shield += 15 * float64(h.Rank("laststand"))
			r.toast("Last Stand", 0xFDE68A)
		}
		if r.HP > 0 && r.HP < r.MaxHP*0.2 && h.Has("lastlight") && r.Ready("lastlight") {
			r.Shield += 30
			r.cool("lastlight", 45)
			r.toast("Last Light of the Fallen", 0xFF8000)
		}
	}
	if r.HP <= 0 {
		r.Cause = cause
	}
}

func (r *RaidRun) heal(n float64) {
	if r.HealBlock || r.Dead {
		return
	}
	got := math.Min(n, r.MaxHP-r.HP)
	if got <= 0 {
		return
	}
	r.HP += got
	r.Healed += got
	r.tierHealed = true
	r.Glow = 0.4
}

// --- the world ---

func (r *RaidRun) active(z *Zone) bool {
	t := r.T()
	return t >= z.Start+z.Warn && t < z.Start+z.Warn+z.Life
}

// ZonePhase: 0 not yet, 1 warning, 2 active, 3 over (drawing).
func (r *RaidRun) ZonePhase(z *Zone) int {
	t := r.T()
	switch {
	case t < z.Start:
		return 0
	case t < z.Start+z.Warn:
		return 1
	case t < z.Start+z.Warn+z.Life:
		return 2
	}
	return 3
}

// ZoneAt: a zone's centre and radius now (drift and growth).
func (r *RaidRun) ZoneAt(z *Zone) (x, y, rad float64) {
	s := math.Max(0, r.T()-z.Start-z.Warn)
	return z.X + z.VX*s, z.Y + z.VY*s, math.Max(0.01, z.R+z.VR*s)
}

func (r *RaidRun) inZone(z *Zone, px, py float64) bool {
	x, y, rad := r.ZoneAt(z)
	pr := RaidPlayerR * 0.6
	switch z.Shape {
	case "circle":
		return math.Hypot(px-x, py-y) < rad+pr
	case "ring":
		d := math.Hypot(px-x, py-y)
		return d > z.R0-pr && d < rad+pr
	case "outside":
		return math.Hypot(px-x, py-y) > rad-pr
	case "rect":
		return px > x-pr && px < x+z.W+pr && py > y-pr && py < y+z.H+pr
	case "quad":
		q := 0
		if px >= 0.5 {
			q |= 1
		}
		if py >= 0.5 {
			q |= 2
		}
		return q != z.Q && !(z.Safe2 && q == z.Q2)
	case "half": // Q 0 top, 1 right, 2 bottom, 3 left
		switch z.Q {
		case 0:
			return py < 0.5
		case 1:
			return px > 0.5
		case 2:
			return py > 0.5
		}
		return px < 0.5
	case "strip": // vertical quarter Q (Safety Dance)
		return int(px*4) == z.Q
	}
	return false
}

// world moves and applies every hazard.
func (r *RaidRun) world(dt float64) {
	t := r.T()
	keep := r.Zones[:0]
	for _, z := range r.Zones {
		if t >= z.Start+z.Warn+z.Life {
			continue
		}
		keep = append(keep, z)
		if !r.active(z) || !r.inZone(z, r.X, r.Y) {
			continue
		}
		if z.Burst {
			if !z.Hit {
				z.Hit = true
				r.hurt(z.Dmg, z.Kind)
			}
		} else if !(z.Kind == "poison" && r.PoisonBuff > 0) {
			r.burn(z.Dmg, z.Kind)
		}
	}
	r.Zones = keep
	bk := r.Beams[:0]
	for _, b := range r.Beams {
		if t >= b.Start+b.Warn+b.Life {
			continue
		}
		bk = append(bk, b)
		if t < b.Start+b.Warn {
			continue
		}
		a := r.BeamAngle(b)
		dx, dy := math.Cos(a), math.Sin(a)
		along := (r.X-b.X)*dx + (r.Y-b.Y)*dy
		if along >= 0 && math.Abs((r.X-b.X)*dy-(r.Y-b.Y)*dx) < b.W+RaidPlayerR*0.6 {
			r.hurt(b.Dmg, "beam")
		}
	}
	r.Beams = bk
	sk := r.Shots[:0]
	sp := tierSpeed(r.Tier)
	if r.SlowT > 0 {
		sp *= 0.5 // Hourglass of Eternity
	}
	for _, s := range r.Shots {
		s.X += s.VX * sp * dt
		s.Y += s.VY * sp * dt
		if s.X < -0.1 || s.X > 1.1 || s.Y < -0.1 || s.Y > 1.1 {
			continue
		}
		if math.Hypot(r.X-s.X, r.Y-s.Y) < s.R+RaidPlayerR*0.7 {
			r.hurt(s.Dmg, s.Kind)
			continue
		}
		sk = append(sk, s)
	}
	r.Shots = sk
	ek := r.Enemies[:0]
	for _, e := range r.Enemies {
		if e.End > 0 && t >= e.End {
			continue
		}
		ek = append(ek, e)
		if t < e.Ready {
			continue
		}
		v := e.Speed * math.Min(sp, 1.6) * dt
		switch e.Mode {
		case "chase":
			dx, dy := r.X-e.X, r.Y-e.Y
			if d := math.Hypot(dx, dy); d > 0.001 {
				e.X += dx / d * v
				e.Y += dy / d * v
			}
		case "wander":
			e.X += e.VX * v
			e.Y += e.VY * v
			if e.X < e.R || e.X > 1-e.R {
				e.VX = -e.VX
			}
			if e.Y < e.R || e.Y > 1-e.R {
				e.VY = -e.VY
			}
		case "orbit":
			e.A += v * 3
			e.X, e.Y = 0.5+0.3*math.Cos(e.A), 0.5+0.3*math.Sin(e.A)
		}
		if math.Hypot(r.X-e.X, r.Y-e.Y) < e.R+RaidPlayerR*0.7 {
			r.hurt(e.Dmg, e.Kind)
		}
	}
	r.Enemies = ek
}

// collect picks up what the player touches.
func (r *RaidRun) collect() {
	t := r.T()
	keep := r.Pickups[:0]
	for _, p := range r.Pickups {
		if t > p.End {
			continue
		}
		reach, eff := 0.04, 1.0
		if r.Hero != nil {
			reach *= 1 + r.Hero.Stat(StPickup)
			eff += r.Hero.Stat(StPotion)
			if r.Hero.Has("chalice") && r.rng.Float() < 0.25 {
				eff *= 2
			}
		}
		if math.Hypot(r.X-p.X, r.Y-p.Y) < reach {
			switch p.Kind {
			case "potion":
				r.Potions++
				r.heal(25 * eff)
			case "greater":
				r.Potions++
				r.heal(50 * eff)
			case "mana":
				r.ManaPots++
				r.Mana = math.Min(r.MaxMana, r.Mana+RaidManaPotion*eff)
			case "poison":
				r.PoisonBuff = 5
			case "spore":
				r.SporeBuff = 1
			}
			continue
		}
		keep = append(keep, p)
	}
	r.Pickups = keep
}

// potions fall on the floor now and then (fewer at higher tiers).
func (r *RaidRun) potions() {
	if r.every("potion", 4.2/tierPotion(r.Tier)) {
		k := "potion"
		switch f := r.rng.Float(); {
		case f < 0.15:
			k = "greater"
		case f < 0.5:
			k = "mana" // refills what attacking drains
		}
		x, y := r.free(0.08)
		life := math.Max(3, 6*math.Pow(0.97, float64(r.Tier-1)))
		r.Pickups = append(r.Pickups, &Pickup{Kind: k, X: x, Y: y, Born: r.T(), End: r.T() + life})
	}
}

// debuffs: the player's own countdowns.
func (r *RaidRun) debuffs(dt float64) {
	if r.Haste > 0 {
		r.Haste -= dt
		r.burn(3.5, "adrenaline")
	}
	if r.Bomb > 0 {
		r.Bomb -= dt
		if r.Bomb <= 0 {
			r.Bomb = 0
			safe := false
			for _, z := range r.Zones {
				if z.Label == "safe" && r.inZone(z, r.X, r.Y) {
					safe = true
				}
			}
			if !safe {
				r.Inv = 0
				r.hurt(40, "living bomb")
			}
		}
	}
	if r.Inject > 0 {
		r.Inject -= dt
		if r.Inject <= 0 {
			r.Inject = 0
			rad := 0.09
			if r.On(1) {
				rad = 0.13
			}
			r.Zones = append(r.Zones, &Zone{Shape: "circle", X: r.X, Y: r.Y, R: rad, Start: r.T(), Warn: 0.8, Life: 6, Dmg: 22, Kind: "poison"})
		}
	}
	if r.Doom > 0 {
		r.Doom -= dt
		if r.Doom <= 0 {
			r.Doom = 0
			if r.SporeBuff > 0 {
				r.SporeBuff = 0
			} else {
				r.Inv = 0
				r.hurt(11, "doom")
			}
		}
	}
	// Polarity is checked by its own zones (Polarity Shift).
}

// --- helpers for encounters ---

// every: true once per period (per named timer), after the first period.
func (r *RaidRun) every(name string, period float64) bool {
	period = math.Max(0.15, period/tierDensity(r.Tier))
	next, ok := r.clock[name]
	if !ok {
		r.clock[name] = r.PhaseT + period*r.rng.Range(0.3, 0.8)
		return false
	}
	if r.PhaseT >= next {
		r.clock[name] = next + period
		return true
	}
	return false
}

// once: true the first time it's asked after a moment in the fight.
func (r *RaidRun) once(name string, at float64) bool {
	if _, done := r.clock["once:"+name]; done || r.PhaseT < at {
		return false
	}
	r.clock["once:"+name] = 1
	return true
}

// free: a random point at least d from the player (never on top of them).
func (r *RaidRun) free(d float64) (float64, float64) {
	for i := 0; i < 12; i++ {
		x, y := r.rng.Range(0.08, 0.92), r.rng.Range(0.08, 0.92)
		if math.Hypot(x-r.X, y-r.Y) >= d {
			return x, y
		}
	}
	return 1 - r.X, 1 - r.Y
}

// edge: a point on a random edge.
func (r *RaidRun) edge() (float64, float64) {
	p := r.rng.Range(0.05, 0.95)
	switch r.rng.Intn(4) {
	case 0:
		return p, 0.02
	case 1:
		return 0.98, p
	case 2:
		return p, 0.98
	}
	return 0.02, p
}

func (r *RaidRun) zone(z Zone) {
	if len(r.Zones) >= raidMaxZones {
		return
	}
	z.Start = r.T()
	if z.Warn == 0 {
		z.Warn = tierWarn(r.Tier)
	}
	r.Zones = append(r.Zones, &z)
}

func (r *RaidRun) pool(kind string, x, y, rad, life, dps float64) {
	r.zone(Zone{Shape: "circle", X: x, Y: y, R: rad, Life: life, Dmg: dps, Kind: kind})
}

func (r *RaidRun) blast(kind string, x, y, rad, dmg float64) {
	r.zone(Zone{Shape: "circle", X: x, Y: y, R: rad, Life: 0.3, Burst: true, Dmg: dmg, Kind: kind})
}

// shot fires a projectile from an edge toward the player (or at random).
func (r *RaidRun) shot(kind string, aimed bool, speed, dmg float64) {
	if len(r.Shots) >= raidMaxShots {
		return
	}
	x, y := r.edge()
	tx, ty := r.rng.Range(0.1, 0.9), r.rng.Range(0.1, 0.9)
	if aimed {
		tx, ty = r.X, r.Y
	}
	d := math.Max(0.001, math.Hypot(tx-x, ty-y))
	r.Shots = append(r.Shots, &Shot{X: x, Y: y, VX: (tx - x) / d * speed, VY: (ty - y) / d * speed, R: 0.017, Dmg: dmg, Kind: kind, Born: r.T()})
}

// spawn adds an enemy with a visible warning, never on the player.
func (r *RaidRun) spawn(kind, mode string, rad, speed, dmg float64, fromEdge bool) {
	if len(r.Enemies) >= raidMaxEnemies {
		return
	}
	var x, y float64
	if fromEdge {
		x, y = r.edge()
		if math.Hypot(x-r.X, y-r.Y) < 0.25 {
			x, y = 1-x, 1-y
		}
	} else {
		x, y = r.free(0.3)
	}
	a := r.rng.Range(0, 2*math.Pi)
	e := &Enemy{Kind: kind, X: x, Y: y, R: rad, Speed: speed, Mode: mode, VX: math.Cos(a), VY: math.Sin(a), Ready: r.T() + 0.9, Dmg: dmg, A: a}
	if mode == "chase" && rad < 0.05 {
		e.End = e.Ready + 7 // adds give up after a while (no endless pile-up)
	}
	r.Enemies = append(r.Enemies, e)
}

// BeamAngle: a beam's angle now.
func (r *RaidRun) BeamAngle(b *Beam) float64 {
	return b.A + b.AV*math.Max(0, r.T()-b.Start-b.Warn)*math.Min(tierSpeed(r.Tier), 1.8)
}

// exposed: whether the player is in line of sight of the origin.
func (r *RaidRun) exposed() bool { return r.ExposedAt(r.X, r.Y) }

// ExposedAt: whether a point is in line of sight of the origin.
func (r *RaidRun) ExposedAt(x, y float64) bool {
	ox, oy := r.Origin[0], r.Origin[1]
	for _, b := range r.Blocks {
		if segRect(ox, oy, x, y, b) {
			return false
		}
	}
	return true
}

// segRect: whether a segment crosses a rectangle (Liang–Barsky).
func segRect(x0, y0, x1, y1 float64, b Block) bool {
	t0, t1 := 0.0, 1.0
	dx, dy := x1-x0, y1-y0
	p := []float64{-dx, dx, -dy, dy}
	q := []float64{x0 - b.X, b.X + b.W - x0, y0 - b.Y, b.Y + b.H - y0}
	for i := 0; i < 4; i++ {
		if p[i] == 0 {
			if q[i] < 0 {
				return false
			}
			continue
		}
		t := q[i] / p[i]
		if p[i] < 0 {
			t0 = math.Max(t0, t)
		} else {
			t1 = math.Min(t1, t)
		}
		if t0 > t1 {
			return false
		}
	}
	return true
}

// Result of a finished run.
func (r *RaidRun) Result() Result {
	res := Result{Game: Fire, Score: r.Score(), Seconds: r.T(), Hurt: r.DamageTaken > 0, Completed: r.Dead,
		Hits: r.Completed, Streak: r.Flawless, Tier: r.Tier, Practice: r.Practice > 0,
		Raid: &RaidFacts{Tier: r.Tier, Enc: r.Enc + 1, Cleared: r.Completed, Strikes: r.Strikes, Potions: r.Potions, Flawless: r.Flawless, Damage: r.DamageTaken, Healed: r.Healed,
			Cause: r.Cause, NoHeal: r.ClearedNoHeal, NoDamage: r.ClearedNoDamage, Dance: r.DancedClean, Whelps: r.WhelpsSurvived}}
	if h := r.Hero; h != nil {
		res.Raid.Adventure, res.Raid.Level, res.Raid.XP, res.Raid.Loot, res.Raid.Legendary = true, h.Level, r.XPGained, r.Looted, len(h.Found)
	}
	return res
}

// ReplayFire re-runs a logged ranked run and returns its score; a
// validator (or a test) compares it with the claimed one.
func ReplayFire(seed uint64, log []FireInput, maxTicks int) int {
	f := NewRaid(seed, true, 0, 1)
	i := 0
	for !f.Dead && f.Tick < maxTicks {
		for i < len(log) && log[i].Tick <= f.Tick {
			f.in = log[i]
			i++
		}
		f.Step()
	}
	return f.Score()
}

// DeathLines: "YOU WIPED." (spec §24).
var DeathLines = []string{"Your healer has left the group.", "That's a 50 DKP minus.", "You had one job.", "The floor is not a healing mechanic.", "Repair bill incoming.",
	"The raid leader is typing...", "Have you considered fishing?", "Imagine reading the raid guide.", "Congratulations, Floor Tank.", "Skill issue detected.",
	"The whelps send their regards.", "Maybe try a different talent build.", "You stood in the fire. Again."}

// --- Endless Adventure ---

func (r *RaidRun) adventureTick(dt float64) {
	for k, v := range r.CD {
		r.CD[k] = v - dt
	}
	for k, v := range r.Imm {
		r.Imm[k] = math.Max(0, v-dt)
	}
	r.SlowT = math.Max(0, r.SlowT-dt)
	r.SprintT = math.Max(0, r.SprintT-dt)
	if r.Phase != "fight" {
		return
	}
	h := r.Hero
	if reg := h.Stat(StRegen); reg > 0 && !r.HealBlock && r.HP < r.MaxHP {
		got := math.Min(reg*dt, r.MaxHP-r.HP)
		r.HP += got
		r.Healed += got
	}
	if h.Has("hourglass") && r.Ready("hourglass") {
		r.SlowT = 3
		r.cool("hourglass", 20)
	}
	// Blink / Shadowstep on Space (on press, not hold).
	act := r.in.Act
	if act && !r.actPrev && r.BlinkCD() > 0 && r.Ready("blink") {
		dx, dy := 0.0, 0.0
		if r.in.Mouse {
			dx, dy = r.in.MX-r.X, r.in.MY-r.Y
		} else {
			if r.in.Dir&DirUp != 0 {
				dy--
			}
			if r.in.Dir&DirDown != 0 {
				dy++
			}
			if r.in.Dir&DirLeft != 0 {
				dx--
			}
			if r.in.Dir&DirRight != 0 {
				dx++
			}
		}
		if d := math.Hypot(dx, dy); d > 0.001 {
			step := math.Min(0.16, d)
			if !r.in.Mouse {
				step = 0.16
			}
			r.X = math.Max(RaidPlayerR, math.Min(1-RaidPlayerR, r.X+dx/d*step))
			r.Y = math.Max(RaidPlayerR, math.Min(1-RaidPlayerR, r.Y+dy/d*step))
			r.cool("blink", r.BlinkCD())
			r.Inv = math.Max(r.Inv, 0.2)
		}
	}
	r.actPrev = act
	// Loot on the floor: picked up by touch, or when the fight starts.
	keep := r.Drops[:0]
	for _, d := range r.Drops {
		// It lies there through the next boss's whole intro (founder,
		// 2026-12-14: "not seeing the bosses dropping any loot": it was
		// gone 0.6 s after it fell).
		if math.Hypot(r.X-d.X, r.Y-d.Y) > 0.05 && (r.Phase == "announce" || r.Phase == "camp" || r.CampWait) {
			keep = append(keep, d)
		}
	}
	r.Drops = keep
}

// gainXP: character XP (and its level-ups) during a run.
func (r *RaidRun) gainXP(n int) {
	if lv := r.Hero.GainXP(n); lv > 0 {
		r.Levels += lv
		r.toast(fmt.Sprintf("Level %d!", r.Hero.Level), 0xFDE68A)
		nmax := r.Hero.MaxHP()
		r.HP += math.Max(0, nmax-r.MaxHP)
		r.MaxHP = nmax
	}
	r.XPGained += n
	r.Saved = true
}

// drop gives a piece of gear: into the bag now (saved), on the floor to see.
func (r *RaidRun) drop(g *Gear) {
	r.Hero.AddLoot(g, r.Day)
	r.Looted = append(r.Looted, g)
	x, y := r.free(0.15)
	r.Drops = append(r.Drops, &LootDrop{Gear: g, X: x, Y: y, Born: r.T()})
	if g.Rarity == Legendary {
		r.toast("LEGENDARY: "+g.Name, GearColors[Legendary])
	} else {
		r.toast("Loot: "+g.Name, GearColors[g.Rarity])
	}
	r.Saved = true
}

// adventureClear: an encounter survived in Adventure: XP, maybe loot.
func (r *RaidRun) adventureClear() {
	h := r.Hero
	xp := 10 + 3*r.Tier
	if !r.encHurt {
		xp += 5 + 2*r.Tier
		if h.Has("ancients") {
			r.heal(20)
		}
	}
	if n := h.Rank("secondwind"); n > 0 {
		r.heal(10 * float64(n))
	}
	r.usedLast = false
	r.gainXP(xp)
	key := fmt.Sprintf("%d:%d", r.Tier, r.Enc+1)
	if !h.Looted[key] {
		h.Looted[key] = true // rolled once, ever: reloading never rerolls
		g := NewRNG(h.Seed ^ uint64(r.Tier)*0x9E3779B97F4A7C15 ^ uint64(r.Enc+1)*0xBF58476D1CE4E5B9)
		if g.Float() < 0.3 {
			r.drop(MakeGear(g, r.Tier, r.Enc+1, Poor))
		}
	}
}

// adventureTier: a raid tier cleared in Adventure: a guaranteed reward,
// XP, and the next tier becomes the checkpoint.
func (r *RaidRun) adventureTier() {
	h := r.Hero
	key := fmt.Sprintf("%d:clear", r.Tier)
	if !h.Looted[key] {
		h.Looted[key] = true
		g := NewRNG(h.Seed ^ uint64(r.Tier)*0x94D049BB133111EB ^ 0xC1EA2)
		r.drop(MakeGear(g, r.Tier, RaidEncounters, Uncommon))
	}
	r.gainXP(50 * r.Tier)
	h.Tier = r.Tier + 1
	h.BestTier = max(h.BestTier, h.Tier)
	r.usedCheat = false
	r.Saved = true
}

// Continue leaves the Adventure camp for the next tier (gear and upgrades
// chosen at camp count from here).
func (r *RaidRun) Continue() {
	if !r.CampWait {
		return
	}
	r.CampWait = false
	nmax := r.Hero.MaxHP()
	r.HP = math.Min(nmax, r.HP+math.Max(0, nmax-r.MaxHP))
	r.MaxHP = nmax
	r.Tier++
	r.Enc = 0
	r.Drops = nil
	r.startEncounter()
}

// DPS: damage per second while channeling. In Adventure your level and
// Spell power raise it, so loot matters.
func (r *RaidRun) DPS() float64 {
	d := RaidAttackDPS
	if h := r.Hero; h != nil {
		d *= 1 + 0.05*float64(h.Level-1) + h.Stat(StPower)
	}
	return d
}

// channel: Space held spends mana to damage the boss; letting go
// regenerates it.
func (r *RaidRun) channel(dt float64) {
	r.Channeling = r.in.Attack && r.Mana > 0
	if r.Channeling {
		r.Mana = math.Max(0, r.Mana-RaidManaCost*dt)
		r.BossHP -= r.DPS() * dt
		return
	}
	r.Mana = math.Min(r.MaxMana, r.Mana+RaidManaRegen*dt)
}
