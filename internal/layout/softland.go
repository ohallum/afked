package layout

import "math"

// Soft Landing (approved animation 09E at 0.4x, founder 2026-12-11): after
// six seconds without interaction the small icon's controls fade away, the
// wordmark glides into the centre and "powered by … .ai" is revealed around
// it, in 1,625 ms. Any interaction wakes it again within 250 ms, reversing
// from wherever it is. Same container, same place, no sound, no focus.

// MiniLand is how far each part of the small icon has landed: 0 = the full
// controls (expanded), 1 = the resting "powered by afked.ai" lockup.
type MiniLand struct {
	Tools  float64 // utility buttons and the count badge fading away
	Logo   float64 // the wordmark gliding and shrinking to the centre
	Label  float64 // "powered by" revealed right to left
	Suffix float64 // ".ai"
}

// Standby: fully landed (only the whole icon is clickable: it opens AFKed).
func (l MiniLand) Standby() bool { return l.Tools >= 1 && l.Logo >= 1 && l.Label >= 1 && l.Suffix >= 1 }

// Zero: the full controls, nothing landed.
func (l MiniLand) Zero() bool { return l == MiniLand{} }

// Lerp: from l toward m by t (0..1).
func (l MiniLand) Lerp(m MiniLand, t float64) MiniLand {
	f := func(a, b float64) float64 { return a + (b-a)*t }
	return MiniLand{f(l.Tools, m.Tools), f(l.Logo, m.Logo), f(l.Label, m.Label), f(l.Suffix, m.Suffix)}
}

// The approved choreography (handoff table), in milliseconds.
const (
	LandTotalMs                 = 1625.0
	landToolsAt, landToolsDur   = 0.0, 520.0
	landLogoAt, landLogoDur     = 81.25, 1413.75
	landLabelAt, landLabelDur   = 650.0, 975.0
	landSuffixAt, landSuffixDur = 926.25, 568.75
)

// LandAt: each part's eased progress ms into the collapse, all on the
// approved curve cubic-bezier(.12,.8,.15,1).
func LandAt(ms float64) MiniLand {
	part := func(at, dur float64) float64 { return LandEase(Clamp((ms-at)/dur, 0, 1)) }
	return MiniLand{
		Tools:  part(landToolsAt, landToolsDur),
		Logo:   part(landLogoAt, landLogoDur),
		Label:  part(landLabelAt, landLabelDur),
		Suffix: part(landSuffixAt, landSuffixDur),
	}
}

// LandEase is CSS cubic-bezier(.12,.8,.15,1): x(s) solved for s by Newton
// steps (bisection fallback), then y(s).
func LandEase(x float64) float64 {
	return cubicBezier(0.12, 0.8, 0.15, 1, x)
}

// WakeEase: the 250 ms wake's ease-out.
func WakeEase(t float64) float64 { return cubicBezier(0, 0, 0.58, 1, Clamp(t, 0, 1)) }

func cubicBezier(x1, y1, x2, y2, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	bez := func(a, b, s float64) float64 { // 1-D cubic with P0=0, P3=1
		return 3*a*s*(1-s)*(1-s) + 3*b*s*s*(1-s) + s*s*s
	}
	d := func(a, b, s float64) float64 {
		return 3*a*(1-s)*(1-s) + 6*(b-a)*s*(1-s) + 3*(1-b)*s*s
	}
	s := x
	for i := 0; i < 8; i++ {
		dx := d(x1, x2, s)
		if math.Abs(dx) < 1e-6 {
			break
		}
		s -= (bez(x1, x2, s) - x) / dx
	}
	if s < 0 || s > 1 || math.Abs(bez(x1, x2, s)-x) > 1e-5 {
		lo, hi := 0.0, 1.0
		for i := 0; i < 40; i++ {
			s = (lo + hi) / 2
			if bez(x1, x2, s) < x {
				lo = s
			} else {
				hi = s
			}
		}
	}
	return bez(y1, y2, s)
}

// scaleOps moves a group of ops: scaled by s about (cx, cy), then shifted
// dx. Text keeps its font size (GDI fonts are whole pixels) and moves with
// the group.
func scaleOps(ops []Op, cx, cy, s, dx float64) {
	for i := range ops {
		o := &ops[i]
		o.X = cx + (o.X-cx)*s + dx
		o.Y = cy + (o.Y-cy)*s
		switch o.Kind {
		case OpPath:
			o.W *= s // a path's W is its scale
		case OpText:
		case OpStroke:
			for k := range o.Pts {
				o.Pts[k] *= s
			}
		default:
			o.W *= s
			o.H *= s
			o.Radius *= s
		}
	}
}
