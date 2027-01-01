package layout

import (
	"math"
	"time"

	"afked/internal/briefing"
)

// IsLoading: the briefing is being gathered; the overlay shows the orbital
// loading animation until it's ready, then plays the completion sequence
// and reveals the briefing.
func IsLoading(b briefing.Briefing) bool {
	return b.State == briefing.StateLoading || (b.State == briefing.StateRefreshing && b.Animate)
}

// Signature animation (founder-approved "AFKed Intelligence Sync" HTML,
// 2026-12-07): a circular comet ring (1.8 s/turn), an inner counter-ring
// (2.8 s), 15 particles (5 s), a pulsing wordmark and one phrase at a time.
// Nothing here is an artificial loading delay: phrases rotate only while
// sources are really being checked; the completion starts the moment the
// briefing is ready.
const (
	PhraseEvery = 2.4  // s per loading phrase (approved animation)
	PhraseFade  = 0.45 // s phrase reveal (fade + 5 px rise)
	// Completion, from readiness: rings accelerate, collapse into the
	// wordmark, lock + ripple + Update Complete, bar fills, shine.
	tAccel    = 0.35
	tCollapse = 0.55
	tLock     = tAccel + tCollapse // 0.90
	// The briefing comes in the moment the bar reads 100% (QA v0.95.2-RC5:
	// "Update Complete. 100%" held 1.1 s, then faded over the briefing).
	CompleteDur  = tLock + 0.60 // 1.5 s, then the briefing fades in
	CompleteCalm = 0.60         // reduced motion: no movement
)

// LoadingDone reports whether the completion sequence has finished.
func LoadingDone(st UIState) bool {
	d := CompleteDur
	if st.ReduceMotion {
		d = CompleteCalm
	}
	if st.TransitionTo != "" {
		d = TransitionEnd
		if st.ReduceMotion {
			d = tLock + 0.25
		}
	}
	return st.Ready && st.ReadyT >= d
}

// TransitionEnd: switching games plays only the end of the signature
// animation (lock + ripple, with the next game's name), from tLock.
const (
	TransitionStart = tLock
	TransitionEnd   = tLock + 0.65
)

func easeOut(u float64) float64 { u = clamp01(u); return 1 - (1-u)*(1-u)*(1-u) }
func easeIn(u float64) float64  { u = clamp01(u); return u * u * u }

func clamp01(u float64) float64 { return math.Max(0, math.Min(1, u)) }

// span maps t into 0..1 over [a,b].
func span(t, a, b float64) float64 { return clamp01((t - a) / (b - a)) }

const (
	lilac   Color = 0xC4B5FD
	frost   Color = 0xF5EEFF
	plum    Color = 0x32204B
	msgGrey Color = 0xD4CFE0
	trackBg Color = 0x282533
)

// lerpC blends two colours (a at 0, b at 1).
func lerpC(a, b Color, u float64) Color { return Mix(b, a, clamp01(u)) }

// buildLoading draws one frame. st.AnimT: seconds since the loading screen
// appeared; st.ReadyT: seconds since the briefing became ready (st.Ready).
func buildLoading(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	_ = now
	T := Theme
	bg := Color(TokCanvas)
	L := Layout{W: width}
	// Full window size from the first frame (founder: start big, never
	// grow): the same size the briefing will occupy.
	// Founder: the loading screen is the size of the app window from the
	// first frame (never small, never growing); the animation is centred.
	height := 380.0
	if maxH > height {
		height = maxH
	}
	var H []Op
	t := st.AnimT
	ready, rt := st.Ready, st.ReadyT
	motion := !st.ReduceMotion

	cs := 30.0
	cx0 := width - 14 - cs
	H = append(H, Op{Kind: OpText, X: cx0 + (cs-m.Width("×", FontClose))/2, Y: 10 + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: Mix(T.Text2, bg, 0.7)})
	L.Hits = append(L.Hits, Hit{X: cx0, Y: 10, W: cs, H: cs, Action: ActClose})
	// Minimize beside × (founder, 2026-12-11): the check carries on and
	// the small icon lights up when it's done.
	if b.GameKey != "" {
		mx := cx0 - cs - 4
		H = append(H, minimizeIcon(mx+cs/2, 10+cs/2, Mix(T.Text2, bg, 0.7))...)
		L.Hits = append(L.Hits, Hit{X: mx, Y: 10, W: cs, H: cs, Action: ActMinimize, Index: 0, Tip: "Minimize"})
	}

	// The animation block (rings to progress bar, ~330 px) sits centred.
	cx, cy := width/2, (height-330)/2+125

	// Phases.
	collapse, lock, ripple := 0.0, 0.0, 0.0
	if ready && motion {
		collapse = easeIn(span(rt, tAccel, tLock))
		lock = span(rt, tLock, tLock+0.7)
		ripple = span(rt, tLock, tLock+1.0)
	} else if ready {
		collapse, lock = 1, 1
	}
	// Angles: integrate speeds so acceleration never jumps.
	turn := func(period, fast float64) float64 {
		if !motion {
			return 0
		}
		w0, w1 := 2*math.Pi/period, 2*math.Pi/fast
		if !ready {
			return w0 * t
		}
		tr := t - rt // when the briefing became ready
		a := w0 * tr
		if rt < tAccel { // speed ramps linearly from w0 to w1
			return a + w0*rt + (w1-w0)*rt*rt/(2*tAccel)
		}
		return a + w0*tAccel + (w1-w0)*tAccel/2 + w1*(rt-tAccel)
	}
	ringA, innerA, partA := turn(1.8, 0.6), -turn(2.8, 1.0), turn(5, 0.9)
	sysScale := 1 - 0.95*collapse
	sysRot := 140 * math.Pi / 180 * collapse
	sysAlpha := 1 - collapse
	pt := func(r, a float64) (float64, float64) { // a: radians clockwise from +x
		r *= sysScale
		a += sysRot
		return cx + r*math.Cos(a), cy + r*math.Sin(a)
	}
	arc := func(r, a0, a1 float64, n int) []float64 {
		var p []float64
		for k := 0; k <= n; k++ {
			x, y := pt(r, a0+(a1-a0)*float64(k)/float64(n))
			p = append(p, x, y)
		}
		return p
	}
	if sysAlpha > 0.01 {
		// Faint system circle.
		H = append(H, Op{Kind: OpStroke, Pts: arc(108, 0, 2*math.Pi, 96), Color: TokBrandAfkPurple, W: 1, Alpha: 0.13 * sysAlpha})
		// Comet ring: conic gradient from the top, clockwise (45%→100%).
		top := -math.Pi / 2
		for k := 45; k < 100; k += 2 {
			f := float64(k) / 100
			var c Color
			var a float64
			switch {
			case f < 0.65:
				c, a = TokBrandActionPurple, 0.13*span(f, 0.45, 0.65)
			case f < 0.96:
				u := span(f, 0.65, 0.96)
				c, a = lerpC(TokBrandActionPurple, TokBrandAfkPurple, u), 0.13+0.87*u*u
			case f < 0.98:
				c, a = lerpC(TokBrandAfkPurple, frost, span(f, 0.96, 0.98)), 1
			default:
				c, a = frost, 1-span(f, 0.98, 1)
			}
			a0 := top + ringA + 2*math.Pi*f
			H = append(H, Op{Kind: OpStroke, Pts: arc(107, a0, a0+2*math.Pi*0.0205, 3), Color: c, W: 2, Alpha: math.Max(0.004, math.Min(0.999, a*sysAlpha))})
		}
		// Inner counter-ring: a bright lower quarter, a faint left quarter.
		H = append(H,
			Op{Kind: OpStroke, Pts: arc(96, innerA+math.Pi*0.25, innerA+math.Pi*0.75, 32), Color: lilac, W: 1, Alpha: 0.95 * sysAlpha},
			Op{Kind: OpStroke, Pts: arc(96, innerA+math.Pi*0.75, innerA+math.Pi*1.25, 32), Color: TokBrandAfkPurple, W: 1, Alpha: 0.2 * sysAlpha})
		// Particles.
		for i := 0; i < 15; i++ {
			a := float64(i)*2*math.Pi/15 + partA
			r := 109 + float64(i%3)*6
			size := 2.0
			if i%4 == 0 {
				size = 4
			}
			op := (0.35 + float64(i%4)*0.2) * sysAlpha
			x, y := pt(r, a)
			g := size/2 + 4*sysScale
			H = append(H,
				Op{Kind: OpRoundRect, X: x - g, Y: y - g, W: 2 * g, H: 2 * g, Radius: g, Fill: TokBrandAfkPurple, Alpha: math.Min(0.999, 0.18*op)},
				Op{Kind: OpRoundRect, X: x - size/2*sysScale, Y: y - size/2*sysScale, W: size * sysScale, H: size * sysScale, Radius: size / 2 * sysScale, Fill: lilac, Alpha: math.Min(0.999, op)})
		}
	}

	// Ripple.
	if ripple > 0 && ripple < 1 {
		r := 85 * (0.4 + 2.4*easeOut(ripple))
		var c []float64
		for k := 0; k <= 96; k++ {
			a := 2 * math.Pi * float64(k) / 96
			c = append(c, cx+r*math.Cos(a), cy+r*math.Sin(a))
		}
		H = append(H, Op{Kind: OpStroke, Pts: c, Color: TokBrandAfkPurple, W: 1, Alpha: 0.7 * (1 - ripple)})
	}

	// Wordmark: 86 px, pulsing (opacity .7 + glow at mid-cycle); on lock it
	// swells to 1.065× with a lilac glow and settles.
	pulse := 0.0
	if motion && !ready {
		pulse = 0.5 - 0.5*math.Cos(2*math.Pi*t/2)
	}
	swell := 1.0
	glow := 0.45 * pulse
	if lock > 0 && motion {
		k := math.Sin(math.Pi * math.Min(1, lock/0.9))
		swell = 1 + 0.065*k
		glow = 0.9 * k
	}
	sc := 0.86 * swell
	wmW := WordmarkWidth * sc
	ox := cx - wmW/2
	oy := cy - (WordmarkTop+WordmarkBottom)/2*sc
	_ = glow // no glow shape: the wordmark pulses by opacity only (founder)
	op := 1 - 0.3*pulse
	// The season's logo theme around the big wordmark too (founder,
	// 2026-12-14: "can you do the loading screens too for the seasonal?"):
	// the same theme as the header, on the loading screen's own clock.
	ft := t
	if !motion {
		ft = 0.6
	}
	wh := (WordmarkBottom - WordmarkTop) * sc
	fxBack, fxFront := LogoFXAt(logoOf(st), ox, oy+WordmarkTop*sc, wmW, wh, ft, cx-118, cy-82, 236, 164)
	H = append(H, fxBack...)
	H = append(H,
		Op{Kind: OpPath, X: ox, Y: oy, W: sc, Text: WordmarkAfk, Fill: Mix(TokBrandAfkPurple, bg, op)},
		Op{Kind: OpPath, X: ox, Y: oy, W: sc, Text: WordmarkEd, Fill: Mix(TokBrandCloudWhite, bg, op)},
		Op{Kind: OpPath, X: ox, Y: oy, W: sc, Text: WordmarkDot, Fill: Mix(TokBrandAfkPurple, bg, op)},
	)
	H = append(H, fxFront...)

	// One sentence at a time (reveal: fade in while rising 5 px).
	ty := cy + 150 // under the rings, whatever the window height
	f := Font{Size: 15, Line: 22, Weight: 400}
	if st.TransitionTo != "" {
		// Switching games: the next game's name rises in under the wordmark.
		rv := span(rt, tLock, tLock+PhraseFade)
		if !motion {
			rv = 1
		}
		gf := Font{Size: 16, Line: 22, Weight: 600}
		for i, ln := range Wrap(m, st.TransitionTo, gf, width-40, 2) {
			H = append(H, Op{Kind: OpText, X: (width - m.Width(ln, gf)) / 2, Y: ty + 5*(1-easeOut(rv)) + float64(i)*lineH(gf), Text: ln, Font: gf, Color: Mix(TokBrandCloudWhite, bg, rv)})
		}
	} else if !ready || lock == 0 {
		line, a, rise, strong := phraseAt(b, t, motion)
		if ready {
			a *= 1 - span(rt, 0, tLock*0.6)
		}
		ff, col := f, msgGrey
		if strong {
			ff.Weight, col = 600, TokBrandCloudWhite
		}
		for i, ln := range Wrap(m, line, ff, width-40, 2) {
			H = append(H, Op{Kind: OpText, X: (width - m.Width(ln, ff)) / 2, Y: ty + rise + float64(i)*lineH(ff), Text: ln, Font: ff, Color: Mix(col, bg, a)})
		}
	} else {
		// Update Complete. + gradient bar filling to 100% + shine.
		rv := 1.0
		rise := 0.0
		fill, shine := 1.0, -1.0
		if motion {
			rv = span(rt, tLock, tLock+PhraseFade)
			rise = 5 * (1 - easeOut(rv))
			fill = easeOut(span(rt, tLock, tLock+0.6))
			shine = span(rt, tLock+0.6, tLock+1.1)
		}
		lbl := briefing.CompleteLabel
		H = append(H, Op{Kind: OpText, X: (width - m.Width(lbl, f)) / 2, Y: ty + rise, Text: lbl, Font: f, Color: Mix(msgGrey, bg, rv)})
		pf := Font{Size: 11, Line: 14, Weight: 400}
		bw := 160.0
		pw := m.Width("100%", pf)
		bx := (width - bw - 10 - pw) / 2
		by := ty + lineH(f) + 17 + 5
		H = append(H, Op{Kind: OpRoundRect, X: bx, Y: by, W: bw, H: 4, Radius: 2, Fill: Mix(trackBg, bg, rv)})
		n := 24
		for k := 0; k < n; k++ { // gradient #6944CC → #C4B5FD
			x0 := bx + bw*float64(k)/float64(n)
			if x0 >= bx+bw*fill {
				break
			}
			w := math.Min(bw/float64(n)+1.5, bx+bw*fill-x0) // overlap: no seams
			c := lerpC(TokBrandActionPurple, lilac, float64(k)/float64(n-1))
			r := 0.0
			if k == 0 || x0+w >= bx+bw*fill-0.01 {
				r = math.Min(2, w/2)
			}
			H = append(H, Op{Kind: OpRoundRect, X: x0, Y: by, W: w, H: 4, Radius: r, Fill: Mix(c, bg, rv)})
		}
		if shine > 0 && shine < 1 {
			sx := bx - 50 + 270*shine
			for k := 0; k < 8; k++ {
				x := sx + float64(k)*5
				if x < bx || x+5 > bx+bw*fill {
					continue
				}
				a := 0.67 * math.Sin(math.Pi*(float64(k)+0.5)/8)
				H = append(H, Op{Kind: OpRoundRect, X: x, Y: by, W: 5, H: 4, Fill: 0xFFFFFF, Alpha: a})
			}
		}
		H = append(H, Op{Kind: OpText, X: bx + bw + 10, Y: by + 2 - lineH(pf)/2, Text: "100%", Font: pf, Color: Mix(lilac, bg, rv)})
	}

	// Presenting partner: fades in over the animation's first second (no
	// added time) and leaves with the collapse.
	pa := 1.0
	if motion {
		pa = span(t, 0.3, 1.1)
		if ready {
			pa *= 1 - collapse
		}
	}
	H = append(H, presenterLoading(b, st, m, width, height, pa)...)

	L.Header = H
	L.H = height
	L.ViewY, L.ViewH = height, 0
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: height, Radius: T.Radius, Fill: bg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// phraseAt: the sentence showing at time t, its opacity and its rise
// offset (reveal). A new game opens with "New game unlocked: X." (strong).
// Reduced motion: phrases still change, without the rise.
func phraseAt(b briefing.Briefing, t float64, motion bool) (string, float64, float64, bool) {
	var lines []string
	if b.LoadingIntro != "" {
		lines = append(lines, b.LoadingIntro)
	}
	lines = append(lines, b.LoadingPhrases...)
	if len(lines) == 0 {
		lines = []string{"Reading patch notes so you don't have to."}
	}
	k := int(t / PhraseEvery)
	u := t - float64(k)*PhraseEvery
	if k >= len(lines) { // a very slow check: keep cycling
		n := len(lines)
		if b.LoadingIntro != "" && n > 1 {
			k = 1 + (k-1)%(n-1)
		} else {
			k %= n
		}
	}
	rv := easeOut(u / PhraseFade)
	rise := 0.0
	if motion {
		rise = 5 * (1 - rv)
	}
	return lines[k], rv, rise, b.LoadingIntro != "" && k == 0
}

// LoadingFor is the loading screen for a refresh of b's game, shown at
// once so the old briefing never flashes before it (founder, 2026-12-11:
// "it opens the screen, shows it for a second, then goes the loading
// screen").
func LoadingFor(b briefing.Briefing) briefing.Briefing {
	l := briefing.Briefing{GameKey: b.GameKey, GameName: b.GameName, State: briefing.StateLoading, Animate: true, MyGames: b.MyGames, Resources: b.Resources}
	return l
}

// EmptyPanel: the loading screen's panel with nothing on it, for the fade
// into the briefing (QA v0.95.2-RC4/RC5/RC6: the fade drew the logo,
// "Update Complete." and the 100% bar over the briefing on Call of Duty,
// Counter-Strike 2 and Apex Legends). Only the panel's own fill
// and border are drawn; the briefing fades in on an empty panel.
func EmptyPanel(L Layout) Layout {
	T := Theme
	return Layout{W: L.W, H: L.H, ViewY: L.ViewY, ViewH: L.ViewH,
		Panel: []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: L.W, H: L.H, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}}
}
