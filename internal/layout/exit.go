package layout

import (
	"math"
	"time"

	"afked/internal/briefing"
)

// Orbital Collapse: the approved signature dismissal (founder, 2026-12-07;
// docs/spec/orbital-collapse-exit.md). Time to Play scales and fades the
// dashboard out while the loading animation's own visual language (comet
// ring, counter-ring, 15 particles, afked. wordmark) reappears, accelerates
// and collapses into one purple-white point that vanishes. 720 ms. A pure
// function of UIState.ExitT, like the loading animation, so the Windows
// overlay and the SVG previews draw the same frames.

// ExitDur is the Orbital Collapse duration in seconds.
const ExitDur = 0.72

// ExitDone reports whether the dismissal animation has finished.
func ExitDone(st UIState) bool { return st.ExitT >= ExitDur }

// kf interpolates a keyframe track: pairs of (progress, value), linear
// between stops (each stop's easing is applied by the caller).
func kf(u float64, stops ...float64) float64 {
	if u <= stops[0] {
		return stops[1]
	}
	for i := 2; i < len(stops); i += 2 {
		if u <= stops[i] {
			a, b := stops[i-2], stops[i]
			return stops[i-1] + (stops[i+1]-stops[i-1])*clamp01((u-a)/(b-a))
		}
	}
	return stops[len(stops)-1]
}

// bezierEase approximates cubic-bezier(x1,0,x2,1) timing.
func bezierEase(u, x1, x2 float64) float64 {
	u = clamp01(u)
	lo, hi := 0.0, 1.0
	for k := 0; k < 24; k++ { // solve x(t)=u
		t := (lo + hi) / 2
		x := 3*(1-t)*(1-t)*t*x1 + 3*(1-t)*t*t*x2 + t*t*t
		if x < u {
			lo = t
		} else {
			hi = t
		}
	}
	t := (lo + hi) / 2
	return 3*(1-t)*t*t + t*t*t // y with y1=0, y2=1
}

func easeInQuad(u float64) float64 { u = clamp01(u); return u * u }
func easeInOut(u float64) float64 {
	u = clamp01(u)
	return u * u * (3 - 2*u)
}

func buildExit(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	t := st.ExitT
	base := st
	base.Exiting, base.ExitT = false, 0
	L := build(b, base, m, width, maxH, now)
	L.Hits = nil // nothing is clickable mid-dismissal (no double triggers)
	u := clamp01(t / ExitDur)

	// Phase 1: dashboard departure (0-216 ms): scale 100% -> 95%, fade.
	dash := easeInQuad(clamp01(u / 0.30))
	scaleLayout(&L, 1-0.05*dash, width/2, L.H/2, st.Scroll)
	bg := Color(TokCanvas)
	var O []Op
	// Fade layer (Alpha 0 means opaque to the renderers, so skip it at 0).
	switch {
	case dash >= 0.999:
		O = append(O, Op{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: L.H, Radius: Theme.Radius, Fill: bg})
	case dash > 0.004:
		O = append(O, Op{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: L.H, Radius: Theme.Radius, Fill: bg, Alpha: dash})
	}

	cx, cy := width/2, L.H/2
	deg := math.Pi / 180

	// Outer ring: cubic-bezier(.4,0,.8,1); opacity 0→1 (25%) →1 (55%) →0.
	uo := bezierEase(u, 0.4, 0.8)
	outerA := kf(uo, 0, 0, 0.25, 1, 0.55, 1, 1, 0)
	outerS := kf(uo, 0, 1.1, 0.55, 1, 1, 0.01)
	outerR := kf(uo, 0, 0, 0.55, 100, 1, 440) * deg
	// Inner ring: ease-in; starts 180° opposite, counter-rotates.
	ui := easeInQuad(u)
	innerA := kf(ui, 0, 0, 0.25, 0.9, 0.55, 1, 1, 0)
	innerS := kf(ui, 0, 1.1, 0.55, 1, 1, 0.01)
	innerR := kf(ui, 0, 180, 0.55, 80, 1, -300) * deg
	// Particles: spiral inward.
	partA := kf(ui, 0, 0, 0.25, 1, 0.55, 0.8, 1, 0)
	partS := kf(ui, 0, 1, 0.55, 0.95, 1, 0.01)
	partR := kf(ui, 0, 0, 0.55, 90, 1, 360) * deg
	// Wordmark: ease-in-out.
	uw := easeInOut(u)
	wmA := kf(uw, 0, 0, 0.25, 1, 0.70, 1, 0.94, 0, 1, 0)
	wmS := kf(uw, 0, 0.94, 0.25, 1, 0.50, 1, 0.70, 0.85, 0.94, 0.01, 1, 0.01)
	// Core: linear; appears at 76%, peaks at 84%, gone at 100%.
	coreA := kf(u, 0, 0, 0.76, 0, 0.84, 1, 1, 0)
	coreS := kf(u, 0, 0, 0.76, 0, 0.84, 1, 1, 0)

	arc := func(r, rot, a0, a1 float64, n int) []float64 {
		var p []float64
		for k := 0; k <= n; k++ {
			a := rot + a0 + (a1-a0)*float64(k)/float64(n)
			p = append(p, cx+r*math.Cos(a), cy+r*math.Sin(a))
		}
		return p
	}
	top := -math.Pi / 2
	// Comet ring trail (approved prototype): conic gradient transparent
	// 0–43%, #6944CC at 13% alpha by 65%, #A78BFA at 95%, #F5EEFF at 98%,
	// transparent at 100%. The inner ring is the same trail 180° opposite.
	comet := func(r, rot, alpha float64) {
		for k := 43; k < 100; k += 2 {
			f := float64(k) / 100
			var c Color
			var a float64
			switch {
			case f < 0.65:
				c, a = TokBrandActionPurple, 0.13*span(f, 0.43, 0.65)
			case f < 0.95:
				q := span(f, 0.65, 0.95)
				c, a = lerpC(TokBrandActionPurple, TokBrandAfkPurple, q), 0.13+0.87*q*q
			case f < 0.98:
				c, a = lerpC(TokBrandAfkPurple, highlight, span(f, 0.95, 0.98)), 1
			default:
				c, a = highlight, 1-span(f, 0.98, 1)
			}
			a0 := top + 2*math.Pi*f
			O = append(O, Op{Kind: OpStroke, Pts: arc(r, rot, a0, a0+2*math.Pi*0.0205, 3), Color: c, W: 2, Alpha: math.Max(0.004, math.Min(0.999, a*alpha))})
		}
	}
	if outerA > 0.01 && outerS > 0.02 {
		comet(108*outerS, outerR, outerA) // 216 px
	}
	if innerA > 0.01 && innerS > 0.02 {
		comet(95*innerS, innerR, innerA) // 190 px
	}
	// 15 particles (2–4 px, radius 109–121 px, 35–95% opacity) spiralling in.
	if partA > 0.01 {
		for i := 0; i < 15; i++ {
			a := float64(i)*2*math.Pi/15 + partR
			// Prototype: radius 109 + (i%4)·4, size 2 + i%3, opacity .35 + (i%5)·.15.
			r := (109 + float64(i%4)*4) * partS
			size := 2 + float64(i%3)
			op := (0.35 + float64(i%5)*0.15) * partA
			x, y := cx+r*math.Cos(a), cy+r*math.Sin(a)
			g := size/2 + 4*partS // soft purple glow
			O = append(O,
				Op{Kind: OpRoundRect, X: x - g, Y: y - g, W: 2 * g, H: 2 * g, Radius: g, Fill: TokBrandAfkPurple, Alpha: math.Min(0.999, 0.18*op)},
				Op{Kind: OpRoundRect, X: x - size/2, Y: y - size/2, W: size, H: size, Radius: size / 2, Fill: lilac, Alpha: math.Max(0.004, math.Min(0.999, op))})
		}
	}
	// Wordmark contracts with the rings.
	if wmA > 0.01 && wmS > 0.02 {
		sc := 0.86 * wmS
		ox := cx - WordmarkWidth*sc/2
		oy := cy - (WordmarkTop+WordmarkBottom)/2*sc
		// The season's logo theme rides the wordmark into the collapse
		// (founder, 2026-12-15: "time to play … the animation doesn't show
		// seasonal logo"), fading with it.
		wmW := WordmarkWidth * sc
		wh := (WordmarkBottom - WordmarkTop) * sc
		fxBack, fxFront := LogoFXAt(logoOf(st), ox, oy+WordmarkTop*sc, wmW, wh, 0.6+t, cx-118*wmS, cy-82*wmS, 236*wmS, 164*wmS)
		O = append(O, fadeOps(fxBack, bg, wmA)...)
		O = append(O,
			Op{Kind: OpPath, X: ox, Y: oy, W: sc, Text: WordmarkAfk, Fill: Mix(TokBrandAfkPurple, bg, wmA)},
			Op{Kind: OpPath, X: ox, Y: oy, W: sc, Text: WordmarkEd, Fill: Mix(TokBrandCloudWhite, bg, wmA)},
			Op{Kind: OpPath, X: ox, Y: oy, W: sc, Text: WordmarkDot, Fill: Mix(TokBrandAfkPurple, bg, wmA)})
		O = append(O, fadeOps(fxFront, bg, wmA)...)
	}
	// Presenting partner: "AFKed × <partner> / Time to play." vanish with
	// the wordmark (same opacity track; no added time).
	O = append(O, presenterClosing(b, st, m, width, cy, wmA)...)
	// Final point: 8 px purple-white core, restrained glow, then gone.
	if coreA > 0.01 && coreS > 0.01 {
		d := 8 * coreS
		gl := d * 2.6
		O = append(O,
			Op{Kind: OpRoundRect, X: cx - gl/2, Y: cy - gl/2, W: gl, H: gl, Radius: gl / 2, Fill: TokBrandAfkPurple, Alpha: math.Min(0.999, 0.22*coreA)},
			Op{Kind: OpRoundRect, X: cx - d/2, Y: cy - d/2, W: d, H: d, Radius: d / 2, Fill: highlight, Alpha: math.Max(0.004, math.Min(0.999, coreA))})
	}
	L.Top = append(L.Top, O...)
	return L
}

// highlight is the approved core / trail highlight (#F5EEFF).
const highlight Color = 0xF5EEFF

// scaleLayout shrinks every layer about (cx, cy) by s, keeping the scrolled
// content where it is on screen (the renderers offset content by
// ViewY - scroll).
func scaleLayout(L *Layout, s, cx, cy, scroll float64) {
	if s >= 0.9999 {
		return
	}
	one := func(op Op, dy float64) Op {
		y := op.Y + dy
		op.X = cx + (op.X-cx)*s
		op.Y = cy + (y-cy)*s
		op.W *= s
		if op.Kind != OpPath {
			op.H *= s
		}
		op.Radius *= s
		if op.Kind == OpText {
			op.Font.Size *= s
			op.Font.Line *= s
		}
		if len(op.Pts) > 0 {
			pts := make([]float64, len(op.Pts))
			for i := 0; i+1 < len(op.Pts); i += 2 {
				pts[i] = op.Pts[i] * s
				pts[i+1] = op.Pts[i+1] * s
			}
			op.Pts = pts
		}
		return op
	}
	layer := func(ops []Op) []Op {
		out := make([]Op, len(ops))
		for i, op := range ops {
			out[i] = one(op, 0)
		}
		return out
	}
	L.Panel, L.Header, L.Footer, L.Top = layer(L.Panel), layer(L.Header), layer(L.Footer), layer(L.Top)
	viewY := cy + (L.ViewY-cy)*s
	content := make([]Op, len(L.Content))
	for i, op := range L.Content {
		// Screen position = ViewY - scroll + y; scaled, then expressed back
		// in content space for the new ViewY with the same scroll.
		o := one(op, L.ViewY-scroll)
		o.Y = o.Y - viewY + scroll
		content[i] = o
	}
	L.Content = content
	L.ViewY, L.ViewH = viewY, L.ViewH*s
	L.BarH = 0
}

// fadeOps fades shapes toward the background by a (1: as drawn, 0: gone).
func fadeOps(ops []Op, bg Color, a float64) []Op {
	out := make([]Op, len(ops))
	for i, o := range ops {
		o.Fill = Mix(o.Fill, bg, a)
		if o.HasBorder {
			o.Border = Mix(o.Border, bg, a)
		}
		if o.Alpha > 0 {
			o.Alpha = math.Max(0.004, o.Alpha*a)
		}
		out[i] = o
	}
	return out
}
