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
func tierDamage(t int) float64 { return softCap(math.Pow(1.10, float64(t-1)), 3.2) }
func tierPotion(t int) float64 { return math.Max(0.40, math.Pow(0.95, float64(t-1))) }
func tierWarn(t int) float64   { return math.Max(0.75, 2.4*math.Pow(0.93, float64(t-1))) }
func tierDensity(t int) float64 {
	// Past the speed cap, pressure grows through more of everything.
	return 1 + 0.08*math.Max(0, float64(t-1))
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

	Completed int     // encounters survived
	Phase     string  // announce, fight, camp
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
	tierHealed          bool
	ClearedNoHeal       bool     // a tier cleared without healing
	ClearedNoDamage     bool     // a tier cleared without damage
	DancedClean         bool     // Safety Dance without damage
	WhelpsSurvived      bool     // Deep Breath with whelps (tier 3+)
	New                 []string // abilities announced for this encounter
	Flash               float64  // red flash on damage (seconds)
	Glow                float64  // green glow on healing

	rng   *RNG
	in    FireInput
	Log   []FireInput
	clock map[string]float64 // per-encounter timers
}

// FireInput: held directions or a mouse target, from a tick on.
type FireInput struct {
	Tick   int
	Dir    uint8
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
	r := &RaidRun{Seed: seed, X: 0.5, Y: 0.62, HP: RaidMaxHP, Ranked: ranked, Practice: practice, Tier: tier, rng: NewRNG(seed), clock: map[string]float64{}}
	if practice > 0 {
		r.Enc = practice - 1
	}
	r.startEncounter()
	return r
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
	return math.Min(1, r.PhaseT/r.Dur())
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
	if in.Dir == r.in.Dir && in.Mouse == r.in.Mouse && (!in.Mouse || (math.Abs(in.MX-r.in.MX) < 0.004 && math.Abs(in.MY-r.in.MY) < 0.004)) {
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
	r.encHurt = false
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

// Step advances one tick.
func (r *RaidRun) Step() {
	if r.Dead {
		return
	}
	r.Tick++
	dt := Tick
	r.PhaseT += dt
	r.Inv = math.Max(0, r.Inv-dt)
	r.Flash = math.Max(0, r.Flash-dt)
	r.Glow = math.Max(0, r.Glow-dt)
	r.PoisonBuff = math.Max(0, r.PoisonBuff-dt)
	r.move()
	switch r.Phase {
	case "announce":
		if r.PhaseT >= RaidAnnounce {
			r.Phase, r.PhaseT = "fight", 0
		}
		r.collect()
		return
	case "camp":
		if r.PhaseT >= RaidCamp {
			r.Tier++
			r.Enc = 0
			r.startEncounter()
		}
		return
	}
	// Fighting.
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
	r.debuffs(dt)
	if r.HP <= 0 {
		r.HP, r.Dead = 0, true
		return
	}
	if r.PhaseT >= r.Dur() {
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
	r.Completed++
	if !r.encHurt {
		r.Flawless++
	}
	if r.Enc == 1 && !r.encHurt {
		r.DancedClean = true
	}
	if r.Enc == 2 && r.Tier >= 3 {
		r.WhelpsSurvived = true
	}
	r.encHurt = r.encHurt || false
	if r.Practice > 0 {
		r.startEncounter() // practice repeats it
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
	for _, z := range r.Zones { // sand slows
		if z.Kind == "sand" && !z.Burst && r.active(z) && r.inZone(z, r.X, r.Y) {
			speed *= 0.6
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
	if r.Inv > 0 || r.Dead {
		return
	}
	r.take(base*tierDamage(r.Tier), cause)
	r.Inv = 0.7
}

// burn: damage over time (no immunity), per second.
func (r *RaidRun) burn(perSec float64, cause string) {
	r.take(perSec*tierDamage(r.Tier)*Tick, cause)
}

func (r *RaidRun) take(d float64, cause string) {
	if d <= 0 || r.Phase != "fight" {
		return
	}
	r.HP -= d
	r.DamageTaken += d
	r.Flash = 0.25
	r.encHurt, r.tierHurt = true, true
	if r.HP <= 0 {
		r.Cause = cause
	}
}

func (r *RaidRun) heal(n float64) {
	if r.HealBlock || r.Dead {
		return
	}
	got := math.Min(n, RaidMaxHP-r.HP)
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
		return q != z.Q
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
		if math.Hypot(r.X-p.X, r.Y-p.Y) < 0.04 {
			switch p.Kind {
			case "potion":
				r.Potions++
				r.heal(25)
			case "greater":
				r.Potions++
				r.heal(50)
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
		if r.rng.Float() < 0.15 {
			k = "greater"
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
	if r.Polarity != 0 {
		r.PolarityCheck -= dt
		if r.PolarityCheck <= 0 {
			// + on the left, − on the right (also marked with symbols).
			ok := (r.Polarity > 0) == (r.X < 0.5)
			if !ok {
				r.Inv = 0
				r.hurt(28, "polarity")
			}
			r.PolarityCheck = math.Max(2.5, 5-0.2*float64(r.Tier))
			if r.rng.Intn(2) == 0 {
				r.Polarity = -r.Polarity
			}
		}
	}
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
	return Result{Game: Fire, Score: r.Score(), Seconds: r.T(), Hurt: r.DamageTaken > 0, Completed: r.Dead,
		Hits: r.Completed, Streak: r.Flawless, Tier: r.Tier, Practice: r.Practice > 0,
		Raid: &RaidFacts{Tier: r.Tier, Enc: r.Enc + 1, Cleared: r.Completed, Potions: r.Potions, Flawless: r.Flawless, Damage: r.DamageTaken, Healed: r.Healed,
			Cause: r.Cause, NoHeal: r.ClearedNoHeal, NoDamage: r.ClearedNoDamage, Dance: r.DancedClean, Whelps: r.WhelpsSurvived}}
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
