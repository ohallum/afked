package arcade

import "math"

// Don't Stand in the Fire (handoff §3): top-down survival in a 1×1 arena.
// Hazards come from the seed and the clock only, never from where the
// player stands, so a daily run is the same fight for everyone. Every
// hazard shows a warning (at least 0.6 s) before it can hurt. One touch
// ends the run; the score is the time survived in milliseconds.

// Hazard kinds.
const (
	HzCircle     = "circle"     // expanding fire circle
	HzLaser      = "laser"      // rotating beam
	HzProjectile = "projectile" // incoming bolt
	HzMeteor     = "meteor"     // falling meteor
	HzZone       = "zone"       // moving danger zone
	HzShrink     = "shrink"     // shrinking safe area
	HzBoss       = "boss"       // randomized boss mechanic
)

// Hazard is one mechanic. Times are seconds since the run began.
type Hazard struct {
	Kind          string
	Start         float64 // the warning appears
	Warn, Active  float64
	X, Y, R       float64 // centre / pivot, radius (circle, meteor, shrink: the safe radius it shrinks to)
	A0, AV        float64 // laser: starting angle, radians per second
	VX, VY        float64 // projectile, zone: velocity
	W, H          float64 // zone size
	Pattern, Side int     // boss: 0 half room, 1 donut, 2 quadrant; which side / quadrant
}

// Phase: 0 not yet, 1 warning, 2 active, 3 over.
func (h *Hazard) Phase(t float64) int {
	switch {
	case t < h.Start:
		return 0
	case t < h.Start+h.Warn:
		return 1
	case t < h.Start+h.Warn+h.Active:
		return 2
	}
	return 3
}

// Since: seconds into the active phase (negative while warning).
func (h *Hazard) Since(t float64) float64 { return t - h.Start - h.Warn }

// Fire is one run.
type FireRun struct {
	Seed     uint64
	Tick     int
	X, Y     float64
	Dead     bool
	Hazards  []*Hazard
	KilledBy string
	rng      *RNG
	next     float64 // next spawn time
	nextBoss float64
	// Input log (compact: one entry per change) for replays and, later,
	// server-side validation (handoff §9).
	Log []FireInput
	in  FireInput
}

// FireInput: held directions or a mouse target, from a tick on.
type FireInput struct {
	Tick   int
	Dir    uint8 // DirUp|DirDown|DirLeft|DirRight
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

// Arena constants.
const (
	FirePlayerR = 0.022
	FireSpeed   = 0.42 // arena widths per second
)

// NewFire starts a run.
func NewFire(seed uint64) *FireRun {
	return &FireRun{Seed: seed, X: 0.5, Y: 0.5, rng: NewRNG(seed), next: 1.2, nextBoss: 92}
}

// T: seconds survived.
func (f *FireRun) T() float64 { return float64(f.Tick) * Tick }

// Score: milliseconds survived.
func (f *FireRun) Score() int { return f.Tick * 1000 / 60 }

// Stage: 0 Easy, 1 Moderate, 2 Difficult, 3 Sweaty, 4 Final Boss.
func FireStage(t float64) int {
	switch {
	case t < 15:
		return 0
	case t < 30:
		return 1
	case t < 60:
		return 2
	case t < 90:
		return 3
	}
	return 4
}

// StageNames, as the HUD shows them.
var StageNames = []string{"Easy", "Moderate", "Difficult", "Sweaty", "Final Boss"}

// SetInput changes what the player holds (logged when it changes).
func (f *FireRun) SetInput(in FireInput) {
	in.Tick = f.Tick
	if in.Dir == f.in.Dir && in.Mouse == f.in.Mouse && (!in.Mouse || (math.Abs(in.MX-f.in.MX) < 0.004 && math.Abs(in.MY-f.in.MY) < 0.004)) {
		return
	}
	f.in = in
	f.Log = append(f.Log, in)
}

// Step advances one tick.
func (f *FireRun) Step() {
	if f.Dead {
		return
	}
	f.Tick++
	t := f.T()
	f.move()
	for t >= f.next {
		f.spawn(f.next)
		f.next += fireInterval(f.next)
	}
	if t >= f.nextBoss {
		f.spawnBoss(f.nextBoss)
		f.nextBoss += math.Max(7, 12-(f.nextBoss-90)*0.03)
	}
	live := f.Hazards[:0]
	for _, h := range f.Hazards {
		if h.Phase(t) == 3 {
			continue
		}
		live = append(live, h)
		if h.Phase(t) == 2 && f.hits(h, t) {
			f.Dead, f.KilledBy = true, h.Kind
		}
	}
	f.Hazards = live
}

func (f *FireRun) move() {
	dx, dy := 0.0, 0.0
	if f.in.Mouse {
		ex, ey := f.in.MX-f.X, f.in.MY-f.Y
		if d := math.Hypot(ex, ey); d > 0.004 {
			step := math.Min(d, FireSpeed*Tick)
			f.X += ex / d * step
			f.Y += ey / d * step
		}
	} else {
		if f.in.Dir&DirUp != 0 {
			dy--
		}
		if f.in.Dir&DirDown != 0 {
			dy++
		}
		if f.in.Dir&DirLeft != 0 {
			dx--
		}
		if f.in.Dir&DirRight != 0 {
			dx++
		}
		if d := math.Hypot(dx, dy); d > 0 {
			f.X += dx / d * FireSpeed * Tick
			f.Y += dy / d * FireSpeed * Tick
		}
	}
	f.X = math.Max(FirePlayerR, math.Min(1-FirePlayerR, f.X))
	f.Y = math.Max(FirePlayerR, math.Min(1-FirePlayerR, f.Y))
}

// fireInterval: seconds to the next hazard; keeps shrinking past 90 s.
func fireInterval(t float64) float64 {
	switch FireStage(t) {
	case 0:
		return 1.6
	case 1:
		return 1.2
	case 2:
		return 0.95
	case 3:
		return 0.75
	}
	return math.Max(0.38, 0.75-(t-90)*0.004)
}

// warnFor: the warning shrinks with difficulty but never below 0.6 s.
func warnFor(t, base float64) float64 {
	return math.Max(0.6, base-0.1*float64(FireStage(t))-math.Max(0, t-90)*0.002)
}

func (f *FireRun) spawn(t float64) {
	r := f.rng
	kinds := []string{HzCircle, HzMeteor}
	st := FireStage(t)
	if st >= 1 {
		kinds = append(kinds, HzProjectile, HzProjectile)
	}
	if st >= 2 {
		kinds = append(kinds, HzLaser, HzZone)
	}
	if st >= 3 {
		kinds = append(kinds, HzShrink)
	}
	k := kinds[r.Intn(len(kinds))]
	// Only one shrinking circle or laser at a time (readable, fair).
	for _, h := range f.Hazards {
		if (k == HzShrink || k == HzLaser) && h.Kind == k {
			k = HzCircle
		}
	}
	speed := 1 + 0.01*math.Max(0, t-30) // later hazards move faster
	h := &Hazard{Kind: k, Start: t}
	switch k {
	case HzCircle:
		h.X, h.Y, h.R = r.Range(0.1, 0.9), r.Range(0.1, 0.9), r.Range(0.08, 0.15+0.03*float64(st))
		h.Warn, h.Active = warnFor(t, 1.1), 1.6
	case HzMeteor:
		h.X, h.Y, h.R = r.Range(0.08, 0.92), r.Range(0.08, 0.92), r.Range(0.07, 0.11)
		h.Warn, h.Active = warnFor(t, 1.3), 0.35
	case HzProjectile:
		// From an edge, across the arena.
		side := r.Intn(4)
		p := r.Range(0.1, 0.9)
		v := r.Range(0.45, 0.6) * speed
		switch side {
		case 0:
			h.X, h.Y, h.VX, h.VY = p, -0.03, 0, v
		case 1:
			h.X, h.Y, h.VX, h.VY = 1.03, p, -v, 0
		case 2:
			h.X, h.Y, h.VX, h.VY = p, 1.03, 0, -v
		default:
			h.X, h.Y, h.VX, h.VY = -0.03, p, v, 0
		}
		h.R = 0.02
		h.Warn, h.Active = warnFor(t, 1.0), 1.1/v
	case HzLaser:
		h.X, h.Y = r.Range(0.3, 0.7), r.Range(0.3, 0.7)
		h.A0 = r.Range(0, 2*math.Pi)
		h.AV = r.Range(0.5, 0.8) * speed
		if r.Intn(2) == 0 {
			h.AV = -h.AV
		}
		h.W = 0.012
		h.Warn, h.Active = warnFor(t, 1.2), 3.2
	case HzZone:
		h.W, h.H = r.Range(0.2, 0.35), r.Range(0.2, 0.35)
		v := r.Range(0.18, 0.26) * speed
		if r.Intn(2) == 0 { // left to right or top to bottom
			h.X, h.Y, h.VX = -h.W, r.Range(0, 1-h.H), v
		} else {
			h.X, h.Y, h.VY = r.Range(0, 1-h.W), -h.H, v
		}
		h.Warn, h.Active = warnFor(t, 1.2), (1+math.Max(h.W, h.H))/v
	case HzShrink:
		h.X, h.Y, h.R = 0.5, 0.5, r.Range(0.26, 0.34)
		h.Warn, h.Active = warnFor(t, 1.5), 6
	}
	f.Hazards = append(f.Hazards, h)
}

func (f *FireRun) spawnBoss(t float64) {
	r := f.rng
	h := &Hazard{Kind: HzBoss, Start: t, Pattern: r.Intn(3), Side: r.Intn(4), Warn: warnFor(t, 1.6) + 0.3, Active: 1.0}
	f.Hazards = append(f.Hazards, h)
}

// ShrinkR: the shrinking safe circle's radius at t (1 = whole arena).
func (h *Hazard) ShrinkR(t float64) float64 {
	s := h.Since(t)
	full := 0.75
	switch {
	case s < 3:
		return full + (h.R-full)*s/3
	case s < 5:
		return h.R
	}
	return h.R + (full-h.R)*math.Min(1, (s-5)/1)
}

// LaserAngle at t.
func (h *Hazard) LaserAngle(t float64) float64 { return h.A0 + h.AV*math.Max(0, h.Since(t)) }

// Pos: a projectile's or zone's top-left / centre at t.
func (h *Hazard) Pos(t float64) (float64, float64) {
	s := math.Max(0, h.Since(t))
	return h.X + h.VX*s, h.Y + h.VY*s
}

// CircleR: an expanding circle grows over its first 0.3 s.
func (h *Hazard) CircleR(t float64) float64 { return h.R * math.Min(1, math.Max(0, h.Since(t))/0.3) }

// BossBurns: whether a point burns under a boss pattern.
func (h *Hazard) BossBurns(x, y float64) bool {
	switch h.Pattern {
	case 0: // half the room
		switch h.Side {
		case 0:
			return y < 0.5
		case 1:
			return x > 0.5
		case 2:
			return y > 0.5
		}
		return x < 0.5
	case 1: // donut: safe ring
		d := math.Hypot(x-0.5, y-0.5)
		return d < 0.16 || d > 0.34
	}
	// Quadrant: one quadrant is safe.
	q := 0
	if x >= 0.5 {
		q |= 1
	}
	if y >= 0.5 {
		q |= 2
	}
	return q != h.Side
}

func (f *FireRun) hits(h *Hazard, t float64) bool {
	px, py, pr := f.X, f.Y, FirePlayerR
	switch h.Kind {
	case HzCircle:
		return math.Hypot(px-h.X, py-h.Y) < h.CircleR(t)+pr*0.6
	case HzMeteor:
		return math.Hypot(px-h.X, py-h.Y) < h.R+pr*0.6
	case HzProjectile:
		x, y := h.Pos(t)
		return math.Hypot(px-x, py-y) < h.R+pr*0.8
	case HzLaser:
		a := h.LaserAngle(t)
		dx, dy := math.Cos(a), math.Sin(a)
		// Distance from the player to the beam's line through the pivot.
		d := math.Abs((px-h.X)*dy - (py-h.Y)*dx)
		return d < h.W+pr*0.6
	case HzZone:
		x, y := h.Pos(t)
		return px+pr*0.6 > x && px-pr*0.6 < x+h.W && py+pr*0.6 > y && py-pr*0.6 < y+h.H
	case HzShrink:
		return math.Hypot(px-h.X, py-h.Y) > h.ShrinkR(t)-pr*0.6
	case HzBoss:
		return h.BossBurns(px, py)
	}
	return false
}

// ReplayFire re-runs a logged run and returns its score; a validator (or
// a test) compares it with the claimed one.
func ReplayFire(seed uint64, log []FireInput, maxTicks int) int {
	f := NewFire(seed)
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

// Result of a finished run.
func (f *FireRun) Result() Result {
	return Result{Game: Fire, Score: f.Score(), Seconds: f.T(), Hurt: f.Dead, Completed: f.Dead}
}
