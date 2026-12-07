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
	return b.State == briefing.StateLoading || b.State == briefing.StateRefreshing
}

// Signature animation timing (UI & Animation Handoff §2–§4). Nothing here is
// an artificial loading delay: phrases rotate only while sources are really
// being checked, and the completion sequence starts the moment the briefing
// is ready.
const (
	PhraseEvery  = 2.6  // s per loading phrase (handoff: 2–3 s)
	PhraseFade   = 0.38 // s text crossfade (handoff: 300–450 ms)
	CompleteDur  = 1.30 // s: rings collapse → pulse + ripple → Update Complete bar → reveal
	CompleteCalm = 0.55 // s: the same with reduced motion (no movement)
)

// LoadingDone reports whether the completion sequence has finished.
func LoadingDone(st UIState) bool {
	d := CompleteDur
	if st.ReduceMotion {
		d = CompleteCalm
	}
	return st.Ready && st.ReadyT >= d
}

func ease(u float64) float64 { // easeInOutCubic
	u = clamp01(u)
	if u < 0.5 {
		return 4 * u * u * u
	}
	return 1 - math.Pow(-2*u+2, 3)/2
}

func easeOut(u float64) float64 { u = clamp01(u); return 1 - (1-u)*(1-u)*(1-u) }

func clamp01(u float64) float64 { return math.Max(0, math.Min(1, u)) }

// span maps t into 0..1 over [a,b].
func span(t, a, b float64) float64 { return clamp01((t - a) / (b - a)) }

// buildLoading draws one frame of the orbital intelligence animation.
// st.AnimT is seconds since the loading screen appeared; st.ReadyT is
// seconds since the briefing became ready (st.Ready).
func buildLoading(b briefing.Briefing, st UIState, m Measurer, width float64, now time.Time) Layout {
	_ = now
	T := Theme
	bg := Color(TokCanvas) // midnight
	L := Layout{W: width}
	height := 270.0
	var H []Op
	t := st.AnimT
	ready := st.Ready
	rt := st.ReadyT
	motion := !st.ReduceMotion
	if !motion {
		t = 0
	}

	// Close (the overlay is always dismissible).
	cs := 30.0
	cx0 := width - 14 - cs
	H = append(H, Op{Kind: OpText, X: cx0 + (cs-m.Width("×", FontClose))/2, Y: 10 + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: Mix(T.Text2, bg, 0.7)})
	L.Hits = append(L.Hits, Hit{X: cx0, Y: 10, W: cs, H: cs, Action: ActClose})

	// Geometry: the wordmark is the stable centre of everything.
	wmH := 40.0
	sc := wmH / (WordmarkBottom - WordmarkTop)
	wmW := WordmarkWidth * sc
	cx, cy := width/2, 122.0

	// Completion phases.
	collapse, pulse, ripple, done := 0.0, 0.0, 0.0, 0.0
	if ready {
		if motion {
			collapse = ease(span(rt, 0, 0.40))
			pulse = span(rt, 0.30, 0.66)
			ripple = span(rt, 0.34, 0.96)
			done = span(rt, 0.46, 0.66)
		} else {
			collapse, done = 1, 1
		}
	}

	// Ambient light: soft purple pool behind the wordmark, slowly breathing.
	breathe := 1.0
	if motion {
		breathe = 1 + 0.06*math.Sin(2*math.Pi*t/3.2)
	}
	glowA := 0.022 * (1 + 0.6*math.Sin(math.Pi*pulse))
	for i := 0; i < 12; i++ {
		r := wmW * (0.16 + 0.042*float64(i)) * breathe
		H = append(H, Op{Kind: OpRoundRect, X: cx - r, Y: cy - r*0.8, W: 2 * r, H: 2 * r * 0.8, Radius: r * 0.8, Fill: TokBrandAfkPurple, Alpha: glowA})
	}

	// Orbits: two thin rings rotating in opposite directions; they speed up
	// and collapse into the wordmark when the briefing is ready.
	type ring struct {
		rx, ry, tilt float64
		color        Color
		alpha        float64
		phase, speed float64 // particles
		n            int
	}
	spin := t
	if ready && motion {
		// accelerate: integrate a speed that ramps to 4x over the collapse
		spin = t + 1.5*rt*rt
	}
	shrink := 1 - collapse
	rx := wmW * 0.74 * shrink
	rings := []ring{
		{rx: rx, ry: rx * 0.34, tilt: -0.28 + 0.22*spin, color: TokBrandAfkPurple, alpha: 0.30, phase: 0.4 + 1.25*spin, speed: 1, n: 2},
		{rx: rx * 1.08, ry: rx * 1.08 * 0.30, tilt: 0.30 - 0.17*spin, color: TokBrandElectricViolet, alpha: 0.24, phase: 2.2 - 1.0*spin, speed: -1, n: 2},
	}
	pt := func(r ring, a float64) (float64, float64) {
		x, y := r.rx*math.Cos(a), r.ry*math.Sin(a)
		c, s := math.Cos(r.tilt), math.Sin(r.tilt)
		return cx + x*c - y*s, cy + x*s + y*c
	}
	arc := func(r ring, a0, a1 float64, n int) []float64 {
		var p []float64
		for i := 0; i <= n; i++ {
			x, y := pt(r, a0+(a1-a0)*float64(i)/float64(n))
			p = append(p, x, y)
		}
		return p
	}
	fade := 1 - collapse
	type dot struct {
		x, y, a float64
		trail   []float64
		front   bool
	}
	var dots []dot
	if rx > 1 {
		for _, r := range rings {
			H = append(H, Op{Kind: OpStroke, Pts: arc(r, 0, 2*math.Pi, 96), Color: r.color, W: 1.2, Alpha: r.alpha * fade})
			for k := 0; k < r.n; k++ {
				a := r.phase + float64(k)*math.Pi
				x, y := pt(r, a)
				front := math.Sin(math.Mod(a, 2*math.Pi)) > 0
				depth := 0.55
				if front {
					depth = 1
				}
				tr := arc(r, a-0.55*r.speed, a, 12)
				dots = append(dots, dot{x: x, y: y, a: depth * fade, trail: tr, front: front})
			}
		}
	}
	drawDot := func(d dot) {
		H = append(H, Op{Kind: OpStroke, Pts: d.trail, Color: TokBrandAfkPurple, W: 1.6, Alpha: 0.45 * d.a})
		for _, g := range []struct{ r, a float64 }{{5.5, 0.16}, {2.4, 1}} {
			H = append(H, Op{Kind: OpRoundRect, X: d.x - g.r, Y: d.y - g.r, W: 2 * g.r, H: 2 * g.r, Radius: g.r, Fill: Mix(0xFFFFFF, TokBrandAfkPurple, 0.45), Alpha: math.Min(0.999, g.a*d.a)})
		}
	}
	for _, d := range dots {
		if !d.front {
			drawDot(d)
		}
	}

	// Wordmark: centred, gently illuminated, briefly expands on completion.
	s := sc
	if motion {
		s *= 1 + 0.10*math.Sin(math.Pi*easeOut(pulse))
	}
	glow := 0.0
	if motion {
		glow = 0.10 * (0.5 + 0.5*math.Sin(2*math.Pi*t/2.8))
	}
	glow += 0.25 * math.Sin(math.Pi*pulse)
	ox := cx - WordmarkWidth*s/2
	oy := cy + (-(WordmarkTop+WordmarkBottom)/2)*s
	H = append(H,
		Op{Kind: OpPath, X: ox, Y: oy, W: s, Text: WordmarkAfk, Fill: Mix(0xFFFFFF, TokBrandAfkPurple, glow)},
		Op{Kind: OpPath, X: ox, Y: oy, W: s, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: ox, Y: oy, W: s, Text: WordmarkDot, Fill: Mix(0xFFFFFF, TokBrandAfkPurple, glow)},
	)
	// Front half of the orbits passes over the wordmark.
	if rx > 1 {
		for _, r := range rings {
			a0 := 0.0
			H = append(H, Op{Kind: OpStroke, Pts: arc(r, a0, a0+math.Pi, 48), Color: r.color, W: 1.2, Alpha: r.alpha * 0.8 * fade})
		}
	}
	for _, d := range dots {
		if d.front {
			drawDot(d)
		}
	}
	// Achievement ripple.
	if ripple > 0 && ripple < 1 {
		rr := wmW*0.45 + wmW*0.75*easeOut(ripple)
		cr := ring{rx: rr, ry: rr * 0.62}
		H = append(H, Op{Kind: OpStroke, Pts: arc(cr, 0, 2*math.Pi, 96), Color: TokBrandAfkPurple, W: 2, Alpha: 0.55 * (1 - ripple)})
	}

	// One sentence at a time underneath.
	ty := 214.0
	textFont := Font{Size: 15, Line: 22, Weight: 400}
	if !ready || done < 1 {
		line, a, strong := phraseAt(b, t, st.AnimT, motion)
		if ready {
			a *= 1 - span(rt, 0, 0.22)
		}
		f := textFont
		col := Color(TokMuted)
		if strong {
			f.Weight = 600
			col = TokBrandCloudWhite
		}
		for i, ln := range Wrap(m, line, f, width-64, 2) {
			H = append(H, Op{Kind: OpText, X: (width - m.Width(ln, f)) / 2, Y: ty + float64(i)*lineH(f), Text: ln, Font: f, Color: Mix(col, bg, a)})
		}
	}

	// Update Complete: thin bar fills to 100% with a travelling shimmer.
	if ready && done > 0 {
		f := Font{Size: 15, Line: 22, Weight: 600}
		lbl := briefing.CompleteLabel
		H = append(H, Op{Kind: OpText, X: (width - m.Width(lbl, f)) / 2, Y: ty - 6, Text: lbl, Font: f, Color: Mix(TokBrandCloudWhite, bg, done)})
		fill, pct, shimmer := 1.0, 1.0, -1.0
		if motion {
			fill = easeOut(span(rt, 0.50, 0.90))
			pct = span(rt, 0.86, 0.96)
			shimmer = span(rt, 0.90, 1.26)
		}
		bw := math.Min(220, width*0.42)
		pw := m.Width("100%", FontSmall)
		bx := (width - bw - 10 - pw) / 2
		by := ty + 26.0
		H = append(H,
			Op{Kind: OpRoundRect, X: bx, Y: by, W: bw, H: 4, Radius: 2, Fill: Mix(TokBorder, bg, done)},
			Op{Kind: OpRoundRect, X: bx, Y: by, W: math.Max(4, bw*fill), H: 4, Radius: 2, Fill: Mix(TokBrandAfkPurple, bg, done)},
		)
		if shimmer > 0 && shimmer < 1 {
			sw := 36.0
			sx := bx - sw + (bw+sw)*shimmer
			x0, x1 := math.Max(bx, sx), math.Min(bx+bw, sx+sw)
			if x1 > x0 {
				H = append(H, Op{Kind: OpRoundRect, X: x0, Y: by, W: x1 - x0, H: 4, Radius: 2, Fill: 0xFFFFFF, Alpha: 0.45 * math.Sin(math.Pi*shimmer)})
			}
		}
		H = append(H, Op{Kind: OpText, X: bx + bw + 10, Y: by + 2 - lineH(FontSmall)/2, Text: "100%", Font: FontSmall, Color: Mix(TokBrandAfkPurple, bg, pct)})
	}

	L.Header = H
	L.H = height
	L.ViewY, L.ViewH = height, 0
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: height, Radius: T.Radius, Fill: bg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// phraseAt: the sentence showing at time t and its opacity. A new game
// opens with "New game unlocked: X." (strong); then one phrase every
// PhraseEvery seconds with a short crossfade. Reduced motion uses the real
// clock (wall) for rotation but no movement.
func phraseAt(b briefing.Briefing, t, wall float64, motion bool) (string, float64, bool) {
	if !motion {
		t = wall
	}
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
	a := 1.0
	if k > 0 && u < PhraseFade {
		a = u / PhraseFade
	}
	if k < len(lines)-1 && PhraseEvery-u < PhraseFade {
		a = (PhraseEvery - u) / PhraseFade
	}
	if k >= len(lines) {
		// Ran out (a very slow check): keep cycling the phrases.
		n := len(lines)
		if b.LoadingIntro != "" && n > 1 {
			k = 1 + (k-1)%(n-1)
		} else {
			k %= n
		}
		if PhraseEvery-u < PhraseFade {
			a = (PhraseEvery - u) / PhraseFade
		}
	}
	strong := b.LoadingIntro != "" && k == 0
	return lines[k], clamp01(a), strong
}
