package arcade

import "math"

// Skill Issue (handoff §4): a 30-second aim and reaction trainer. Targets
// come in a fixed order from the seed (the same sequence for everyone on
// the day's challenge), getting smaller, faster and shorter-lived. 100 per
// hit plus a capped streak bonus, −25 per missed click, never below zero.

// AimLength: the ranked challenge's length in seconds.
const AimLength = 30.0

// Scoring (configurable in one place).
const (
	AimHit       = 100
	AimMissClick = 25
	AimBonusStep = 10 // per consecutive hit
	AimBonusCap  = 100
)

// AimTiers: score thresholds for tiers 1..4 (4 = Built Different).
var AimTiers = []int{2500, 5000, 8000, 11000}

// AimTierNames.
var AimTierNames = []string{"Warming Up", "Decent", "Cracked", "Locked In", "Built Different"}

// Target is one target on screen.
type Target struct {
	N            int // position in the sequence
	X, Y, R      float64
	VX, VY       float64
	Born, Expire float64
}

// At: where it is at t (bouncing inside the area).
func (g *Target) At(t float64) (float64, float64) {
	s := t - g.Born
	return bounce(g.X+g.VX*s, g.R), bounce(g.Y+g.VY*s, g.R)
}

func bounce(v, r float64) float64 {
	lo, hi := r, 1-r
	span := hi - lo
	if span <= 0 {
		return 0.5
	}
	p := math.Mod(v-lo, 2*span)
	if p < 0 {
		p += 2 * span
	}
	if p > span {
		p = 2*span - p
	}
	return lo + p
}

// AimRun is one run.
type AimRun struct {
	Seed                  uint64
	Tick                  int
	Score                 int
	Hits, Clicks, Expired int
	Streak, BestStreak    int
	ReactSum, ReactBest   float64 // seconds
	Targets               []*Target
	nextN                 int
	pending               []float64 // spawn times queued
	Log                   []AimClick
	// LastHit / LastMiss: for the hit and miss flashes (positions, time).
	FlashX, FlashY, FlashT float64
	FlashHit               bool
}

// AimClick is one logged click.
type AimClick struct {
	Tick int
	X, Y float64
}

// NewAim starts a run.
func NewAim(seed uint64) *AimRun {
	return &AimRun{Seed: seed, pending: []float64{0.4}, FlashT: -1}
}

// T: seconds into the run.
func (a *AimRun) T() float64 { return float64(a.Tick) * Tick }

// Done: the 30 seconds are over.
func (a *AimRun) Done() bool { return a.T() >= AimLength }

// target: the n-th target of the seed's sequence (independent of play).
func aimTarget(seed uint64, n int, born float64) *Target {
	r := NewRNG(seed ^ (uint64(n+1) * 0x9E3779B97F4A7C15))
	p := math.Min(1, born/AimLength)
	g := &Target{N: n, Born: born}
	g.R = 0.075 - 0.045*p
	g.X, g.Y = r.Range(g.R, 1-g.R), r.Range(g.R, 1-g.R)
	if born > 8 {
		sp := 0.06 + 0.26*p
		ang := r.Range(0, 2*math.Pi)
		g.VX, g.VY = sp*math.Cos(ang), sp*math.Sin(ang)
	}
	// Unpredictable late: some targets jink at a sharper speed.
	if born > 20 && r.Intn(3) == 0 {
		g.VX, g.VY = g.VX*1.8, g.VY*1.8
	}
	g.Expire = born + 2.2 - 1.0*p
	return g
}

// concurrent: targets on screen at once.
func aimConcurrent(t float64) int {
	if t < 10 {
		return 1
	}
	return 2
}

// Step advances one tick.
func (a *AimRun) Step() {
	if a.Done() {
		return
	}
	a.Tick++
	t := a.T()
	live := a.Targets[:0]
	for _, g := range a.Targets {
		if t >= g.Expire {
			a.Expired++
			a.Streak = 0
			a.pending = append(a.pending, t+0.15)
			continue
		}
		live = append(live, g)
	}
	a.Targets = live
	for len(a.Targets)+len(a.pending) < aimConcurrent(t) {
		a.pending = append(a.pending, t+0.15)
	}
	rest := a.pending[:0]
	for _, at := range a.pending {
		if t >= at {
			a.Targets = append(a.Targets, aimTarget(a.Seed, a.nextN, t))
			a.nextN++
			continue
		}
		rest = append(rest, at)
	}
	a.pending = rest
}

// Click at (x, y) in the area: a hit or a miss.
func (a *AimRun) Click(x, y float64) bool {
	if a.Done() {
		return false
	}
	t := a.T()
	a.Log = append(a.Log, AimClick{a.Tick, x, y})
	a.Clicks++
	best, bd := -1, math.MaxFloat64
	for i, g := range a.Targets {
		gx, gy := g.At(t)
		if d := math.Hypot(x-gx, y-gy); d <= g.R && d < bd {
			best, bd = i, d
		}
	}
	a.FlashX, a.FlashY, a.FlashT = x, y, t
	if best < 0 {
		a.Score = max(a.Score-AimMissClick, 0)
		a.Streak = 0
		a.FlashHit = false
		return false
	}
	g := a.Targets[best]
	a.Targets = append(a.Targets[:best], a.Targets[best+1:]...)
	a.pending = append(a.pending, t+0.15)
	react := t - g.Born
	a.ReactSum += react
	if a.ReactBest == 0 || react < a.ReactBest {
		a.ReactBest = react
	}
	a.Score += AimHit + min(a.Streak*AimBonusStep, AimBonusCap)
	a.Hits++
	a.Streak++
	a.BestStreak = max(a.BestStreak, a.Streak)
	a.FlashHit = true
	return true
}

// Misses: clicks that hit nothing.
func (a *AimRun) Misses() int { return a.Clicks - a.Hits }

// Accuracy: hits per click, 0..100.
func (a *AimRun) Accuracy() float64 {
	if a.Clicks == 0 {
		return 0
	}
	return 100 * float64(a.Hits) / float64(a.Clicks)
}

// AimTier for a score: 0..4.
func AimTier(score int) int {
	t := 0
	for i, th := range AimTiers {
		if score >= th {
			t = i + 1
		}
	}
	return t
}

// Result of a finished run.
func (a *AimRun) Result() Result {
	r := Result{Game: Aim, Score: max(a.Score, 0), Seconds: math.Min(a.T(), AimLength), Hits: a.Hits, Misses: a.Misses(),
		Clicks: a.Clicks, Streak: a.BestStreak, Accuracy: a.Accuracy(), Tier: AimTier(a.Score), Completed: a.Done()}
	if a.Hits > 0 {
		r.ReactAvg = int(a.ReactSum / float64(a.Hits) * 1000)
		r.ReactBest = int(a.ReactBest * 1000)
	}
	r.Rarities = map[string]int{"expired": a.Expired}
	return r
}

// ReplayAim re-runs a logged run and returns its score.
func ReplayAim(seed uint64, log []AimClick) int {
	a := NewAim(seed)
	i := 0
	for !a.Done() {
		for i < len(log) && log[i].Tick <= a.Tick {
			a.Click(log[i].X, log[i].Y)
			i++
		}
		a.Step()
	}
	return a.Score
}
