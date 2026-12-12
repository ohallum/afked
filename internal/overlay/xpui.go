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
	xpGainMs      = 1800.0 // "+XP" float
	xpCelebrateMs = 350.0  // notice drop-down
	// The notice fades on its own (founder, 2026-12-12: no clicking out):
	// 5 s, 7 s when it offers "Equip now", then a 300 ms fade.
	xpShowMs       = 5000.0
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
