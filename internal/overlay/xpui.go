package overlay

import (
	"math"
	"time"

	"afked/internal/xp"
)

// AFKed XP in the overlay (ADR-0022): celebrations queue until AFKed is in
// front (never over a game, never stealing focus) and show one at a time;
// a gain floats "+XP" in the header for a moment. Platform-neutral.

const (
	xpGainMs      = 1400.0 // "+25 XP" in the XP bar (handoff: 1.2–1.5 s)
	xpCelebrateMs = 350.0  // notice drop-down
	// The notice fades on its own (founder, 2026-12-12: no clicking out):
	// 3.5 s (v0.71 P0.6 toast lane), 7 s when it offers "Equip now" (time
	// to click), then a 300 ms fade. One at a time; the rest queue.
	xpShowMs       = 3500.0
	xpShowRewardMs = 7000.0
	xpFadeMs       = 300.0
)

type xpUI struct {
	queue   []xp.Celebration
	showing *xp.Celebration
	shownAt time.Time
	reduce  bool // reduced motion: no entrance animation
}

// push adds celebrations; plain level-ups in one batch show as the last.
func (u *xpUI) push(cs []xp.Celebration) {
	for _, c := range cs {
		if n := len(u.queue); n > 0 && c.Kind == "level" && u.queue[n-1].Kind == "level" {
			u.queue[n-1] = c
			continue
		}
		u.queue = append(u.queue, c)
	}
}

// next shows the next queued celebration (when nothing is showing).
func (u *xpUI) next(now time.Time) bool {
	if u.showing != nil || len(u.queue) == 0 {
		return false
	}
	c := u.queue[0]
	u.queue = u.queue[1:]
	u.showing, u.shownAt = &c, now
	return true
}

// close the current celebration.
func (u *xpUI) close() { u.showing = nil }

// celebrateT: 0..1 entrance progress (1 when done or reduced motion).
func (u *xpUI) celebrateT(now time.Time) float64 {
	if u.showing == nil || u.reduce {
		return 1
	}
	t := float64(now.Sub(u.shownAt)) / float64(time.Millisecond) / xpCelebrateMs
	if t > 1 {
		t = 1
	}
	return t
}

// outT: 0..1 fade-out once the notice's time is up.
func (u *xpUI) outT(now time.Time) float64 {
	if u.showing == nil {
		return 0
	}
	life := xpShowMs
	if len(u.showing.Reward) > 0 {
		life = xpShowRewardMs
	}
	t := (float64(now.Sub(u.shownAt))/float64(time.Millisecond) - life) / xpFadeMs
	return math.Max(0, math.Min(t, 1))
}

// expire closes a notice whose fade has finished and shows the next.
// Reports whether anything changed.
func (u *xpUI) expire(now time.Time) bool {
	if u.showing == nil || u.outT(now) < 1 {
		return false
	}
	u.close()
	u.next(now)
	return true
}

// gainT: 1 → 0 over the float's life (0 = gone).
func gainT(at, now time.Time) float64 {
	if at.IsZero() {
		return 0
	}
	t := 1 - float64(now.Sub(at))/float64(time.Millisecond)/xpGainMs
	if t < 0 {
		return 0
	}
	return t
}

// XP bar animation (XP bar handoff, 2026-12-12): when XP lands the bar
// slides to its new value (520 ms); on a level-up it fills to the end
// first, then carries the overflow into the new level, while the
// component glows and the emblem pulses (900 ms). Reduced motion: none.
const (
	xpBarMs  = 520.0
	xpGlowMs = 900.0
)

type barAnim struct {
	fromLevel, toLevel int
	fromFrac, toFrac   float64
	start              time.Time
	set                bool // a resting value has been seen
	reduce             bool
}

// observe records the bar's real value; a change while one was known
// starts an animation from the drawn value.
func (b *barAnim) observe(level int, frac float64, now time.Time) {
	if !b.set {
		b.fromLevel, b.toLevel, b.fromFrac, b.toFrac, b.set = level, level, frac, frac, true
		return
	}
	if level == b.toLevel && math.Abs(frac-b.toFrac) < 1e-9 {
		return
	}
	if b.reduce || level < b.toLevel { // prestige resets, or no motion: jump
		b.fromLevel, b.toLevel, b.fromFrac, b.toFrac, b.start = level, level, frac, frac, time.Time{}
		return
	}
	cl, cf, _, _, _ := b.frame(now)
	b.fromLevel, b.fromFrac = cl, cf
	b.toLevel, b.toFrac, b.start = level, frac, now
}

// frame: what to draw now. active = still moving.
func (b *barAnim) frame(now time.Time) (level int, frac, glow, edge float64, active bool) {
	if b.start.IsZero() {
		return b.toLevel, b.toFrac, 0, 0, false
	}
	ms := float64(now.Sub(b.start)) / float64(time.Millisecond)
	t := math.Min(ms/xpBarMs, 1)
	e := 1 - math.Pow(1-t, 3)
	edge = 1 - math.Min(ms/(xpBarMs+400), 1)
	if b.toLevel > b.fromLevel {
		glow = math.Max(0, 1-ms/xpGlowMs)
		// First half: fill to the end; second half: overflow in the new level
		// (each half eased on its own).
		ease := func(x float64) float64 { return 1 - math.Pow(1-x, 3) }
		if t < 0.5 {
			level, frac = b.fromLevel, b.fromFrac+(1-b.fromFrac)*ease(t/0.5)
		} else {
			level, frac = b.toLevel, b.toFrac*ease((t-0.5)/0.5)
		}
	} else {
		level, frac = b.toLevel, b.fromFrac+(b.toFrac-b.fromFrac)*e
	}
	active = ms < math.Max(xpBarMs+400, map[bool]float64{true: xpGlowMs}[b.toLevel > b.fromLevel])
	if !active {
		b.start = time.Time{}
		return b.toLevel, b.toFrac, 0, 0, false
	}
	return
}
