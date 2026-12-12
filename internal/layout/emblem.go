package layout

import (
	"fmt"
	"math"
	"strings"

	"afked/internal/xp"
)

// AFKed XP artwork (ADR-0022): original vector emblems, frames, cards and
// bars, drawn with the layout's own path ops so they render the same in
// the Win32 overlay and in SVG. Nothing is copied from any game: shapes
// are built from polygons, stars and arcs in a 0..100 design space.

type pt struct{ x, y float64 }

func pathOf(ps []pt) string {
	var b strings.Builder
	for i, p := range ps {
		c := "L"
		if i == 0 {
			c = "M"
		}
		fmt.Fprintf(&b, "%s%.1f %.1f ", c, p.x, p.y)
	}
	b.WriteString("Z")
	return b.String()
}

// poly: a regular polygon (n sides) or a star (inner > 0) around (cx, cy).
func poly(cx, cy, r float64, n int, rot float64, inner float64) []pt {
	var out []pt
	steps := n
	if inner > 0 {
		steps = n * 2
	}
	for i := 0; i < steps; i++ {
		a := rot + float64(i)*2*math.Pi/float64(steps) - math.Pi/2
		rr := r
		if inner > 0 && i%2 == 1 {
			rr = inner
		}
		out = append(out, pt{cx + rr*math.Cos(a), cy + rr*math.Sin(a)})
	}
	return out
}

func scalePts(ps []pt, cx, cy, k float64) []pt {
	out := make([]pt, len(ps))
	for i, p := range ps {
		out[i] = pt{cx + (p.x-cx)*k, cy + (p.y-cy)*k}
	}
	return out
}

func mirror(ps []pt) []pt {
	out := make([]pt, len(ps))
	for i, p := range ps {
		out[len(ps)-1-i] = pt{100 - p.x, p.y}
	}
	return out
}

// shield: a heraldic shield outline.
func shield() []pt {
	var ps []pt
	ps = append(ps, pt{18, 14}, pt{50, 6}, pt{82, 14}, pt{82, 46})
	for i := 0; i <= 10; i++ { // curved base
		t := float64(i) / 10
		ps = append(ps, pt{82 - 32*t, 46 + 46*math.Sin(t*math.Pi/2)})
	}
	for i := 1; i <= 10; i++ {
		t := float64(i) / 10
		ps = append(ps, pt{50 - 32*t, 92 - 46*math.Sin(t*math.Pi/2)})
	}
	return ps
}

// wing: a swept wing on the left side (mirror for the right).
func wing(y float64, span float64) []pt {
	return []pt{{30, y}, {30 - span*0.55, y - 14}, {30 - span, y - 10}, {30 - span*0.82, y - 2}, {30 - span*0.95, y + 4}, {30 - span*0.7, y + 8}, {30 - span*0.8, y + 14}, {30 - span*0.45, y + 14}, {26, y + 16}}
}

// Metals per emblem tier (body, shade, highlight), original palette.
var tierMetal = [][3]Color{
	{0x8B8FA3, 0x4B4E5C, 0xCDD0DB}, // Fresh Spawn: graphite
	{0x9A9DB0, 0x50536A, 0xE1E3EC}, // Rookie: steel
	{0xB8743A, 0x6A3D18, 0xF0B983}, // Player One: bronze
	{0xC27D3E, 0x6E3F17, 0xF6C48E}, // Side Quest Enjoyer
	{0xA9B3BF, 0x55606D, 0xF1F5F9}, // Hardcore Casual: silver
	{0xB7C2CE, 0x5B6774, 0xFFFFFF}, // Adventurer
	{0xE0AA2E, 0x7A5410, 0xFFE9A3}, // Grinder: gold
	{0xE9B949, 0x80590F, 0xFFF0BA}, // Veteran
	{0x5ED1E8, 0x1F6B7E, 0xD8F7FF}, // Elite: platinum
	{0x6FD8F0, 0x1D6577, 0xE6FBFF}, // Certified Sweat
	{0x9B7BFF, 0x4A2DA8, 0xE2D8FF}, // Mastermind: amethyst
	{0xA88BFA, 0x4C2BB0, 0xEFE9FF}, // Grandmaster
	{0xEC5FD0, 0x7A1E69, 0xFFD6F5}, // Mythic: mythic rose
	{0xFFD76A, 0x9C6B0B, 0xFFFBEA}, // Legend: sun gold
}

// EmblemOps: the rank emblem for a level and prestige, size px, top-left
// at (x, y). Higher ranks gain shape, wings, gems, then a crown and halo;
// a prestige adds its insignia ring.
func EmblemOps(x, y, size float64, level, prestige int) []Op {
	tier := xp.RankAt(level).Tier
	if prestige > 0 && level < 5 {
		tier = max(tier, 1)
	}
	m := tierMetal[tier]
	k := size / 100
	var ops []Op
	add := func(ps []pt, c Color) {
		ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: k, Text: pathOf(ps), Fill: c})
	}
	// Prestige: a laurel-like ring of leaves behind the emblem.
	if prestige > 0 {
		pc := Color(0xF5B83D)
		if prestige > xp.PrestigeMax {
			pc = 0xFFF1C2
		}
		n := 8 + prestige*2
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi - math.Pi/2
			cx, cy := 50+46*math.Cos(a), 50+46*math.Sin(a)
			add(poly(cx, cy, 7.5, 4, a, 3.2), pc)
		}
	}
	// Wings from Grandmaster up; small wings from Adventurer.
	switch {
	case tier >= 11:
		add(wing(44, 46), m[1])
		add(mirror(wing(44, 46)), m[1])
		add(scalePts(wing(44, 46), 30, 44, 0.78), m[2])
		add(mirror(scalePts(wing(44, 46), 30, 44, 0.78)), m[2])
	case tier >= 5:
		add(wing(50, 34), m[1])
		add(mirror(wing(50, 34)), m[1])
		add(scalePts(wing(50, 34), 30, 50, 0.7), m[0])
		add(mirror(scalePts(wing(50, 34), 30, 50, 0.7)), m[0])
	}
	// Halo for Legend.
	if tier == 13 {
		add(poly(50, 50, 49, 40, 0, 0), Mix(m[2], 0x000000, 0.45))
		add(poly(50, 50, 45, 40, 0, 0), 0x0B0B12)
	}
	// Body by tier.
	var body []pt
	switch tier {
	case 0:
		body = poly(50, 50, 34, 24, 0, 0)
	case 1:
		body = poly(50, 50, 36, 6, 0, 0)
	case 2, 3:
		body = scalePts(shield(), 50, 50, 0.82)
	case 4, 5:
		body = poly(50, 50, 40, 4, 0, 0)
	case 6, 7:
		body = poly(50, 50, 40, 8, math.Pi/8, 0)
	case 8, 9:
		body = poly(50, 50, 42, 6, 0, 28)
	case 10, 11:
		body = poly(50, 50, 43, 8, 0, 30)
	default:
		body = poly(50, 50, 42, 10, 0, 31)
	}
	// Outline (shade), body, then a lit facet for depth.
	add(scalePts(body, 50, 50, 1.08), m[1])
	add(body, m[0])
	// Lit facet: the upper-left quarter, inset, for a struck-metal look.
	var lit []pt
	for _, p := range scalePts(body, 50, 50, 0.93) {
		if p.x <= 50 && p.y <= 50 {
			lit = append(lit, p)
		}
	}
	if len(lit) > 1 {
		lit = append(lit, pt{50, 50})
		add(lit, Mix(m[2], m[0], 0.45))
	}
	// Odd tiers (the second rank of each metal) gain four studs.
	if tier%2 == 1 && tier < 12 {
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 - math.Pi/4
			add(poly(50+44*math.Cos(a), 50+44*math.Sin(a), 5, 4, 0, 0), m[2])
		}
	}
	// Inner field and gem.
	inner := scalePts(body, 50, 50, 0.58)
	add(inner, Mix(m[1], 0x0B0B12, 0.35))
	gemR := 9.0 + float64(tier)*0.6
	gem := poly(50, 50, gemR, 4, 0, 0)
	gc := Color(0x8B5CF6)
	if tier >= 12 {
		gc = 0xF472B6
	}
	if tier == 13 {
		gc = 0xFFF3C4
	}
	add(gem, gc)
	add([]pt{{50, 50 - gemR}, {50 - gemR, 50}, {50, 50}}, Mix(0xFFFFFF, gc, 0.55))
	// Chevrons: one per 5 levels inside the rank band (0..2), below the gem.
	rk := xp.RankAt(level)
	nx, ok := xp.NextRank(level)
	if ok && tier >= 2 {
		span := nx.Level - rk.Level
		n := 0
		if span > 0 {
			n = (level - rk.Level) * 3 / span
		}
		for i := 0; i < n; i++ {
			cy := 72 + float64(i)*5.5
			add([]pt{{40, cy}, {50, cy + 4}, {60, cy}, {60, cy + 2.4}, {50, cy + 6.4}, {40, cy + 2.4}}, m[2])
		}
	}
	// Crown for Mythic and Legend.
	if tier >= 12 {
		cr := []pt{{36, 20}, {38, 8}, {44, 15}, {50, 4}, {56, 15}, {62, 8}, {64, 20}}
		add(cr, m[2])
		add([]pt{{36, 20}, {64, 20}, {63, 23}, {37, 23}}, m[1])
	}
	return ops
}

// InsigniaOps: a prestige insignia (I–IX, Master): a star with as many
// points as the prestige, original to AFKed.
func InsigniaOps(x, y, size float64, prestige int) []Op {
	k := size / 100
	n := prestige + 4
	if prestige > xp.PrestigeMax {
		n = 12
	}
	c := Color(0xF5B83D)
	var ops []Op
	add := func(ps []pt, col Color) {
		ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: k, Text: pathOf(ps), Fill: col})
	}
	add(poly(50, 50, 48, 32, 0, 0), Mix(c, 0x000000, 0.55))
	add(poly(50, 50, 44, n, 0, 22), c)
	add(poly(50, 50, 18, 6, 0, 0), 0x1C1306)
	add(poly(50, 50, 10, 4, 0, 0), 0xFFF7D6)
	return ops
}

// FrameOps: a portrait frame around a circle of diameter d at (x, y).
// Each collection has its own silhouette.
func FrameOps(x, y, d float64, id string) []Op {
	r, _ := xp.RewardByID(id)
	if r.ID == "" {
		r, _ = xp.RewardByID("frame:original")
	}
	c := r.Colors
	k := d / 100
	var ops []Op
	add := func(ps []pt, col Color) {
		ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: k, Text: pathOf(ps), Fill: Color(col)})
	}
	ring := func(rOut, rIn float64, col uint32) { // a ring as two polygons
		add(poly(50, 50, rOut, 48, 0, 0), Color(col))
		add(poly(50, 50, rIn, 48, 0, 0), 0x0B0B12)
	}
	switch r.Collection {
	case "operator":
		add(poly(50, 50, 56, 8, math.Pi/8, 0), Color(c[0]))
		add(poly(50, 50, 51, 8, math.Pi/8, 0), Color(c[1]))
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			add(poly(50+54*math.Cos(a), 50+54*math.Sin(a), 5, 4, a, 0), Color(c[2]))
		}
	case "mythic":
		add(wing(56, 26), Color(c[0]))
		add(mirror(wing(56, 26)), Color(c[0]))
		ring(55, 49, c[0])
		add(poly(50, 2, 7, 4, 0, 0), Color(c[2]))
	case "pixel":
		for i := -6; i <= 6; i++ {
			for j := -6; j <= 6; j++ {
				dd := math.Hypot(float64(i), float64(j))
				if dd >= 5.2 && dd < 6.3 {
					col := c[0]
					if (i+j)%2 == 0 {
						col = c[2]
					}
					add([]pt{{50 + float64(i)*9 - 4, 50 + float64(j)*9 - 4}, {50 + float64(i)*9 + 4, 50 + float64(j)*9 - 4}, {50 + float64(i)*9 + 4, 50 + float64(j)*9 + 4}, {50 + float64(i)*9 - 4, 50 + float64(j)*9 + 4}}, Color(col))
				}
			}
		}
	case "cyber":
		add(poly(50, 50, 57, 6, 0, 0), Color(c[0]))
		add(poly(50, 50, 52, 6, 0, 0), Color(c[1]))
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			add(poly(50+55*math.Cos(a-math.Pi/2), 50+55*math.Sin(a-math.Pi/2), 3.5, 12, 0, 0), Color(c[2]))
		}
	case "velocity":
		ring(55, 49, c[0])
		for i := 0; i < 5; i++ {
			yy := 30 + float64(i)*10
			add([]pt{{-6, yy}, {8 - float64(i), yy}, {6 - float64(i), yy + 3}, {-8, yy + 3}}, Color(c[2]))
		}
	case "evergreen":
		ring(54, 49, c[0])
		for i := 0; i < 9; i++ {
			a := float64(i)/9*2*math.Pi - math.Pi/2
			add(poly(50+54*math.Cos(a), 50+54*math.Sin(a), 7, 2, a+math.Pi/2, 3), Color(c[2-i%2*2]))
		}
	case "survivor":
		add(poly(50, 50, 57, 6, math.Pi/6, 0), Color(c[0]))
		add(poly(50, 50, 51, 6, math.Pi/6, 0), Color(c[1]))
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			add(poly(50+53*math.Cos(a-math.Pi/2), 50+53*math.Sin(a-math.Pi/2), 3, 8, 0, 0), Color(c[2]))
		}
	case "ascendant", "prestige":
		ring(56, 50, c[0])
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 - math.Pi/2
			add(poly(50+56*math.Cos(a), 50+56*math.Sin(a), 8, 4, 0, 3), Color(c[2]))
		}
		if r.Collection == "prestige" {
			// One star per prestige (I–IX), arced over the top.
			n := 0
			fmt.Sscanf(r.ID, "frame:prestige-%d", &n)
			for i := 0; i < n; i++ {
				a := -math.Pi/2 + (float64(i)-float64(n-1)/2)*0.32
				add(poly(50+57*math.Cos(a), 50+57*math.Sin(a), 6, 5, 0, 2.6), Color(c[2]))
			}
		} else if r.ID == "frame:legend" {
			add(poly(50, -4, 9, 5, 0, 4), Color(c[2]))
		}
	case "legacy":
		ring(55, 49, c[0])
		add(poly(50, 100, 8, 4, 0, 0), Color(c[2]))
	default:
		ring(54, 49, c[0])
	}
	return ops
}

// CardOps: a calling card banner (w×h at x, y) with the card's pattern
// and name.
func CardOps(m Measurer, x, y, w, h float64, id string) []Op {
	r, ok := xp.RewardByID(id)
	if !ok {
		r, _ = xp.RewardByID("card:original")
	}
	c := r.Colors
	ops := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 10, Fill: Color(c[1])}}
	k := 1.0
	add := func(ps []pt, col uint32, a float64) {
		op := Op{Kind: OpPath, X: x, Y: y, W: k, Text: pathOf(ps), Fill: Color(col)}
		ops = append(ops, op)
	}
	switch r.Collection {
	case "pixel":
		for i := 0; float64(i)*12 < w; i++ {
			hh := 8 + float64((i*7)%5)*6
			add([]pt{{float64(i) * 12, h - hh}, {float64(i)*12 + 10, h - hh}, {float64(i)*12 + 10, h - 4}, {float64(i) * 12, h - 4}}, c[0], 1)
		}
	case "cyber":
		for i := 0; i < 6; i++ {
			yy := 10 + float64(i)*h/7
			add([]pt{{w * 0.5, yy}, {w - 10, yy}, {w - 10, yy + 1.5}, {w * 0.5, yy + 1.5}}, c[0], 1)
			add(poly(w-10, yy+0.75, 2.5, 8, 0, 0), c[2], 1)
		}
	case "velocity":
		for i := 0; i < 7; i++ {
			xx := w*0.45 + float64(i)*w/14
			add([]pt{{xx, 0}, {xx + 14, 0}, {xx - 10, h}, {xx - 24, h}}, c[0], 1)
		}
	case "evergreen":
		for i := 0; i < 6; i++ {
			add(poly(w*0.55+float64(i)*w/14, h*0.5+math.Sin(float64(i))*h*0.2, h*0.28, 2, float64(i), h*0.1), c[0], 1)
		}
	case "survivor":
		for i := 0; i < 4; i++ {
			add(poly(w*0.6+float64(i)*w/10, h*0.5, h*0.3, 6, 0, 0), c[0], 1)
			add(poly(w*0.6+float64(i)*w/10, h*0.5, h*0.12, 6, 0, 0), c[1], 1)
		}
	case "mythic", "ascendant", "legacy", "prestige":
		add(poly(w*0.78, h*0.5, h*0.46, 8, 0, h*0.2), c[0], 1)
		add(poly(w*0.78, h*0.5, h*0.18, 4, 0, 0), c[2], 1)
	case "operator":
		add([]pt{{w * 0.55, 0}, {w, 0}, {w, h}, {w * 0.7, h}}, c[0], 1)
		add([]pt{{w * 0.62, 0}, {w * 0.66, 0}, {w * 0.8, h}, {w * 0.76, h}}, c[2], 1)
	default:
		add([]pt{{w * 0.6, 0}, {w, 0}, {w, h}, {w * 0.45, h}}, c[0], 1)
	}
	f := Font{Size: 15, Line: 20, Weight: 800}
	ops = append(ops, Op{Kind: OpText, X: x + 14, Y: y + h - 30, Text: r.Name, Font: f, Color: 0xFFFFFF})
	return ops
}

// BarOps: an XP bar of the equipped style, fraction p (0..1).
func BarOps(x, y, w, h, p float64, id string) []Op {
	r, ok := xp.RewardByID(id)
	if !ok {
		r, _ = xp.RewardByID("bar:original")
	}
	c := r.Colors
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	T := Theme
	ops := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: h / 2, Fill: Mix(T.Text2, T.PanelBg, 0.22)}}
	fw := w * p
	if fw <= 0 {
		return ops
	}
	switch r.Collection {
	case "pixel":
		seg := h + 2
		for xx := 0.0; xx+seg-2 <= fw; xx += seg {
			ops = append(ops, Op{Kind: OpRoundRect, X: x + xx, Y: y, W: seg - 2, H: h, Fill: Color(c[0])})
		}
	default:
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: math.Max(fw, h), H: h, Radius: h / 2, Fill: Color(c[0])})
		if h >= 6 {
			ops = append(ops, Op{Kind: OpRoundRect, X: x + 2, Y: y + 1, W: math.Max(fw-4, 1), H: h * 0.35, Radius: h / 4, Fill: Mix(Color(c[2]), Color(c[0]), 0.5)})
		}
	}
	// Each bar's own mark over the fill (so no two bars look alike).
	dot := func(cx, d float64, col Color) {
		ops = append(ops, Op{Kind: OpRoundRect, X: cx - d/2, Y: y + h/2 - d/2, W: d, H: d, Radius: d / 2, Fill: col})
	}
	switch r.ID {
	case "bar:spark": // sparks riding the fill
		for xx := h; xx < fw-h/2; xx += h * 3 {
			dot(x+xx, math.Max(h*0.45, 2), Color(c[2]))
		}
		dot(x+fw-h/2, math.Max(h*0.8, 3), 0xFFFFFF) // the leading spark
	case "bar:operator": // tactical ticks
		for xx := w / 10; xx < w; xx += w / 10 {
			ops = append(ops, Op{Kind: OpRoundRect, X: x + xx, Y: y, W: 1, H: h, Fill: Mix(Color(c[1]), Color(c[0]), 0.6)})
		}
	case "bar:velocity": // redline: the last fifth glows
		ops = append(ops, Op{Kind: OpRoundRect, X: x + w*0.8, Y: y - 1, W: w * 0.2, H: h + 2, Radius: (h + 2) / 2, Fill: Mix(Color(c[0]), T.PanelBg, 0.35)})
	case "bar:evergreen": // vine leaves
		for xx := h * 2; xx < fw-h; xx += h * 4 {
			ops = append(ops, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: pathOf(poly(x+xx, y+h/2, math.Max(h*0.6, 2.5), 4, 0.6, 0)), Fill: Color(c[2])})
		}
	case "bar:animated": // living current: diagonal stripes
		for xx := 0.0; xx < fw-h; xx += h * 1.6 {
			ops = append(ops, Op{Kind: OpStroke, X: 0, Y: 0, W: math.Max(h*0.3, 1.2), Color: Color(c[2]), Alpha: 0.7, Pts: []float64{x + xx, y + h, x + xx + h*0.8, y}})
		}
	case "bar:ascendant": // starlight
		for xx := h; xx < fw-h/2; xx += h * 2.5 {
			ops = append(ops, Op{Kind: OpPath, X: 0, Y: 0, W: 1, Text: pathOf(poly(x+xx, y+h/2, math.Max(h*0.5, 2.5), 4, 0, math.Max(h*0.18, 1))), Fill: Color(c[2])})
		}
	}
	return ops
}
