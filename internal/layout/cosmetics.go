package layout

import (
	"fmt"
	"math"
	"strings"

	"afked/internal/xp"
)

// Cosmetics that had no renderer (founder, 2026-12-12: "make sure all the
// items are working"): profile backgrounds, level-up effects and the level
// 100 logo effect. Every equipped item now changes what you see
// (TestEveryItemShows).

// BackgroundOps: the equipped profile background, inside a card (x, y,
// w, h), drawn under its content. Each background has its own pattern in
// its own colors.
func BackgroundOps(x, y, w, h float64, id string) []Op {
	r, ok := xp.RewardByID(id)
	if !ok || r.Slot != "background" {
		r, _ = xp.RewardByID("background:original")
	}
	c0, c1, c2 := Color(r.Colors[0]), Color(r.Colors[1]), Color(r.Colors[2])
	var O []Op
	line := func(x1, y1, x2, y2, wd float64, col Color) {
		O = append(O, Op{Kind: OpStroke, X: 0, Y: 0, W: wd, Color: col, Pts: []float64{x1, y1, x2, y2}})
	}
	style := strings.TrimPrefix(r.ID, "background:")
	switch style {
	case "grid": // lobby grid
		for gx := x + 16; gx < x+w-4; gx += 22 {
			line(gx, y+6, gx, y+h-6, 1, Mix(c0, c1, 0.18))
		}
		for gy := y + 14; gy < y+h-4; gy += 22 {
			line(x+6, gy, x+w-6, gy, 1, Mix(c0, c1, 0.18))
		}
	case "dusk": // horizon bands
		for i := 0; i < 5; i++ {
			f := float64(i) / 5
			O = append(O, Op{Kind: OpRoundRect, X: x + 2, Y: y + h*(0.45+f*0.11), W: w - 4, H: h * 0.11, Radius: 0, Fill: Mix(c0, c1, 0.12+0.1*f)})
		}
		O = append(O, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: pathOf(poly(x+w*0.78, y+h*0.45, h*0.16, 32, 0, 0)), Fill: Mix(c2, c1, 0.35)})
	case "adventurer": // map room: routes and a compass
		for i := 0; i < 4; i++ {
			yy := y + h*(0.25+0.17*float64(i))
			for xx := x + 20; xx < x+w-20; xx += 14 {
				line(xx, yy+6*math.Sin(xx/40+float64(i)), xx+6, yy+6*math.Sin((xx+6)/40+float64(i)), 1.5, Mix(c0, c1, 0.25))
			}
		}
		O = append(O, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: pathOf(poly(x+w-46, y+h-40, 24, 4, 0, 8)), Fill: Mix(c2, c1, 0.4)})
	case "circuit":
		for i := 0; i < 7; i++ {
			yy := y + 20 + float64(i)*(h-40)/6
			x1 := x + w*0.45 + float64(i%3)*30
			line(x1, yy, x+w-14, yy, 1.5, Mix(c0, c1, 0.3))
			line(x1, yy, x1-18, yy+12, 1.5, Mix(c0, c1, 0.3))
			O = append(O, Op{Kind: OpRoundRect, X: x1 - 21, Y: yy + 10, W: 6, H: 6, Radius: 3, Fill: Mix(c2, c1, 0.5)})
		}
	case "speedlines":
		for i := 0; i < 12; i++ {
			yy := y + 12 + float64(i)*(h-24)/11
			l := w * (0.2 + 0.25*math.Mod(float64(i)*0.37, 1))
			line(x+w-14-l, yy, x+w-14, yy-l*0.12, 2, Mix(c0, c1, 0.3))
		}
	case "forge": // embers
		for i := 0; i < 26; i++ {
			fx := x + 10 + math.Mod(float64(i)*73.3, w-20)
			fy := y + 10 + math.Mod(float64(i)*41.7, h-20)
			s := 2 + math.Mod(float64(i)*1.7, 3)
			O = append(O, Op{Kind: OpRoundRect, X: fx, Y: fy, W: s, H: s, Radius: s / 2, Fill: Mix(c0, c1, 0.45)})
		}
	case "exotic": // aurora
		for i := 0; i < 3; i++ {
			var b strings.Builder
			base := y + h*(0.3+0.18*float64(i))
			fmt.Fprintf(&b, "M%.1f %.1f", x+4, base)
			for xx := x + 4; xx <= x+w-4; xx += 24 {
				fmt.Fprintf(&b, " L%.1f %.1f", xx, base+10*math.Sin(xx/55+float64(i)*1.3))
			}
			fmt.Fprintf(&b, " L%.1f %.1f L%.1f %.1f Z", x+w-4, base+16, x+4, base+16)
			O = append(O, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: b.String(), Fill: Mix([]Color{c0, c2, c0}[i], c1, 0.22)})
		}
	default: // midnight: a soft glow in the corner
		O = append(O, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: pathOf(poly(x+w-60, y+40, 44, 32, 0, 0)), Fill: Mix(c0, c1, 0.12)})
	}
	return O
}

// EffectOps: the equipped level-up effect around a notice's icon
// (center cx, cy; radius r; t 0..1 entrance).
func EffectOps(cx, cy, r float64, id string, t float64) []Op {
	e, ok := xp.RewardByID(id)
	if !ok || e.Slot != "effect" {
		e, _ = xp.RewardByID("effect:original")
	}
	c0, c2 := Color(e.Colors[0]), Color(e.Colors[2])
	ease := 1 - math.Pow(1-math.Max(t, 0.001), 3)
	var O []Op
	ray := func(a, r1, r2, wd float64, col Color) {
		O = append(O, Op{Kind: OpStroke, X: cx, Y: cy, W: wd, Color: col, Pts: []float64{r1 * math.Cos(a), r1 * math.Sin(a), r2 * math.Cos(a), r2 * math.Sin(a)}, Alpha: 0.9})
	}
	switch strings.TrimPrefix(e.ID, "effect:") {
	case "spark": // spark burst
		for i := 0; i < 10; i++ {
			a := float64(i) * 2 * math.Pi / 10
			ray(a, r*0.9, r*(0.9+0.45*ease), 2, []Color{c0, c2}[i%2])
		}
	case "cyber": // glitch cascade
		for i := 0; i < 6; i++ {
			gy := cy - r + float64(i)*r/3
			gw := r * (0.6 + 0.5*math.Mod(float64(i)*0.61, 1)) * ease
			O = append(O, Op{Kind: OpRoundRect, X: cx + r*0.95 - gw/2 + float64(i%2)*6, Y: gy, W: gw, H: 3, Fill: []Color{c0, c2}[i%2], Alpha: 0.8})
		}
	case "velocity": // nitro streaks
		for i := 0; i < 5; i++ {
			yy := cy - r*0.6 + float64(i)*r*0.3
			O = append(O, Op{Kind: OpStroke, X: 0, Y: 0, W: 2, Color: []Color{c0, c2}[i%2], Alpha: 0.85, Pts: []float64{cx - r*1.05 - r*0.6*ease, yy, cx - r*1.05, yy}})
		}
	case "celestial": // supernova
		for i := 0; i < 16; i++ {
			a := float64(i)*2*math.Pi/16 + 0.2
			l := 0.35
			if i%2 == 0 {
				l = 0.6
			}
			ray(a, r*0.95, r*(0.95+l*ease), 1.5, []Color{c2, c0}[i%2])
		}
	default: // pulse: a ring
		rr := r * (1 + 0.18*ease)
		O = append(O, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: ringPath(cx, cy, rr, rr-2), Fill: Mix(c0, 0x000000, 0.9)})
	}
	return O
}

// ringPath: an annulus (outer then inner, opposite winding).
func ringPath(cx, cy, ro, ri float64) string {
	var b strings.Builder
	n := 40
	for i := 0; i <= n; i++ {
		a := float64(i) * 2 * math.Pi / float64(n)
		c := "L"
		if i == 0 {
			c = "M"
		}
		fmt.Fprintf(&b, "%s%.1f %.1f ", c, cx+ro*math.Cos(a), cy+ro*math.Sin(a))
	}
	for i := n; i >= 0; i-- {
		a := float64(i) * 2 * math.Pi / float64(n)
		fmt.Fprintf(&b, "L%.1f %.1f ", cx+ri*math.Cos(a), cy+ri*math.Sin(a))
	}
	b.WriteString("Z")
	return b.String()
}

// InfernoOps: the level 100 logo effect: flames licking up around the
// AFKed wordmark (x, y, w, h = the wordmark's box), drawn behind it.
// t is a clock in seconds; reduced motion passes a fixed t.
func InfernoOps(x, y, w, h, t float64) []Op {
	var O []Op
	flame := func(fx, base, fw, fh float64, col Color) {
		d := fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f Z",
			fx-fw, base,
			fx-fw, base-fh*0.55, fx-fw*0.15, base-fh*0.7, fx, base-fh,
			fx+fw*0.15, base-fh*0.7, fx+fw, base-fh*0.55, fx+fw, base)
		O = append(O, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: d, Fill: col})
	}
	n := int(w/9) + 2
	base := y + h + 3
	layers := []struct {
		col   Color
		scale float64
	}{{0x9F1239, 1.0}, {0xEA580C, 0.78}, {0xF59E0B, 0.55}, {0xFDE68A, 0.3}}
	for li, L := range layers {
		for i := 0; i < n; i++ {
			fx := x - 4 + float64(i)*(w+8)/float64(n-1)
			ph := t*7 + float64(i)*1.9 + float64(li)*0.7
			edge := 1 - math.Abs(float64(i)/float64(n-1)*2-1)*0.35
			fh := (h*0.9 + h*0.45*math.Sin(ph)*0.5 + h*0.25*math.Sin(ph*1.7)) * L.scale * edge
			fw := (5.5 + 1.5*math.Sin(ph*0.9)) * (0.6 + 0.4*L.scale)
			flame(fx+1.5*math.Sin(ph*1.3), base, fw, math.Max(fh, 4), L.col)
		}
	}
	return O
}

// flameIcon: a small flame (streaks), centered at cx, cy, height h.
func flameIcon(cx, cy, h float64) []Op {
	shape := func(k float64, col Color) Op {
		hh, w := h*k, h*0.36*k
		base := cy + h/2
		d := fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f Z",
			cx, base,
			cx-w*1.3, base, cx-w*1.1, base-hh*0.55, cx-w*0.2, base-hh,
			cx+w*0.2, base-hh*0.62, cx+w*0.9, base-hh*0.7, cx+w*0.75, base-hh*0.38,
			cx+w*1.35, base-hh*0.25, cx+w*1.1, base, cx, base)
		return Op{Kind: OpPath, W: 1, Text: d, Fill: col}
	}
	return []Op{shape(1, 0xEA580C), shape(0.62, 0xFBBF24)}
}
