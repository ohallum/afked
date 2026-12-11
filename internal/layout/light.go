package layout

import "math"

// Light mode (Settings › Appearance; dark is the default). The layout is
// built as always, then every colour is mapped once:
//   - design-token colours use their designed light values (tokens.json
//     "light", generated into lightPalette: the logo becomes the brand's
//     light lockup, action purple and midnight);
//   - anything else (tints and blends of the dark palette) has its
//     lightness inverted, keeping hue and saturation;
//   - text keeps a light colour where it sits on a dark or saturated fill
//     (buttons, filled chips), so contrast holds.
// Images are never changed.

// LightColor maps one colour to light mode (for chrome drawn outside the
// layout, such as the window border).
func LightColor(c Color) Color { return lightColor(c) }

// lightColor maps one colour to light mode.
func lightColor(c Color) Color {
	if l, ok := lightPalette[c]; ok {
		return l
	}
	r, g, b := c.RGB()
	h, s, l := rgbToHSL(float64(r)/255, float64(g)/255, float64(b)/255)
	l = 1 - l
	// Keep light tints from washing out: soft floor/ceiling.
	l = math.Max(0.06, math.Min(0.985, l))
	return hslColor(h, s, l)
}

func luminance(c Color) float64 {
	r, g, b := c.RGB()
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// Lighten returns L drawn for light mode.
func Lighten(L Layout) Layout {
	L.Light = true
	L.Panel = lightOps(L.Panel, nil)
	L.Header = lightOps(L.Header, L.Panel)
	L.Content = lightOps(L.Content, nil)
	L.Footer = lightOps(L.Footer, L.Panel)
	L.Top = lightOps(L.Top, nil)
	return L
}

func lightOps(in []Op, under []Op) []Op {
	out := make([]Op, len(in))
	for i, op := range in {
		orig := op
		switch op.Kind {
		case OpImage:
			// unchanged
		case OpText, OpCheck, OpStroke:
			op.Color = lightColor(op.Color)
			if op.Kind == OpText || op.Kind == OpCheck {
				// On a dark or saturated fill, keep light text.
				if bg, ok := fillUnder(out[:i], under, op); ok && luminance(bg) < 0.22 && luminance(orig.Color) > 0.5 {
					op.Color = 0xFFFFFF
				} else if ok && luminance(bg) > 0.5 && luminance(op.Color) > 0.7 {
					// White text that landed on a light (pastel) fill: a deep
					// shade of the fill's own colour instead, so it reads.
					r, g, bl := bg.RGB()
					h, sat, _ := rgbToHSL(float64(r)/255, float64(g)/255, float64(bl)/255)
					op.Color = hslColor(h, math.Max(sat, 0.45), 0.24)
				}
			}
		default:
			op.Fill = lightFill(op.Fill)
			op.Color = lightColor(op.Color)
			if op.HasBorder {
				op.Border = lightColor(op.Border)
			}
		}
		out[i] = op
	}
	return out
}

// fillUnder: the colour of the topmost opaque-ish filled shape under the
// text's first line, among ops already drawn (then the panel).
func fillUnder(drawn, under []Op, t Op) (Color, bool) {
	x, y := t.X+2, t.Y+lineH(t.Font)/2
	for _, list := range [][]Op{drawn, under} {
		for k := len(list) - 1; k >= 0; k-- {
			o := list[k]
			if o.Kind != OpRoundRect || o.W < 8 || o.H < 8 || (o.Alpha > 0 && o.Alpha < 0.5) {
				continue
			}
			if x >= o.X && x <= o.X+o.W && y >= o.Y && y <= o.Y+o.H {
				return o.Fill, true
			}
		}
	}
	return 0, false
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

func hslColor(h, s, l float64) Color {
	if s == 0 {
		v := uint32(math.Round(l * 255))
		return Color(v<<16 | v<<8 | v)
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	f := func(t float64) uint32 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		var v float64
		switch {
		case t < 1.0/6:
			v = p + (q-p)*6*t
		case t < 0.5:
			v = q
		case t < 2.0/3:
			v = p + (q-p)*(2.0/3-t)*6
		default:
			v = p
		}
		return uint32(math.Round(v * 255))
	}
	return Color(f(h+1.0/3)<<16 | f(h)<<8 | f(h-1.0/3))
}

// lightFill maps a fill (cards, pills, chips, banners) to light mode
// (founder, 2026-12-11: "too bright… pills / buttons and contrast isn't
// good"). Token colours use their designed values. A dark tint of a colour
// (a Heads-up banner, a "Confirmed" pill) becomes a clean pastel of that
// colour instead of an inverted grey-brown: high lightness, its own hue,
// a little more saturation, so pills read against white cards.
func lightFill(c Color) Color {
	if l, ok := lightPalette[c]; ok {
		return l
	}
	r, g, b := c.RGB()
	h, s, l := rgbToHSL(float64(r)/255, float64(g)/255, float64(b)/255)
	if s < 0.08 {
		// Neutral greys (hover and raised surfaces): a soft grey step
		// below white, never pure white.
		return hslColor(h, s, math.Max(0.82, math.Min(0.95, 0.97-l*0.35)))
	}
	if s > 0.4 && l > 0.3 && l < 0.7 {
		// A solid colour (an avatar, a badge, a button): stays strong so
		// its white text keeps its contrast.
		return hslColor(h, s, math.Max(0.42, math.Min(0.52, l)))
	}
	l2 := math.Max(0.80, math.Min(0.93, 0.95-l*0.30))
	s2 := math.Min(1, math.Max(s*1.2, 0.35))
	return hslColor(h, s2, l2)
}
