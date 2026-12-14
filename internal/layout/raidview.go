package layout

import (
	"fmt"
	"math"
	"strings"

	"afked/internal/arcade"
)

// The Endless Raid on screen (Don't Stand in the Fire, spec §9, §20, §21):
// the arena (themed by encounter), the health portrait and bar, the raid
// warnings, the Practice Arena list and "YOU WIPED.". All original shapes.

var arenaBg = map[string]Color{"molten": 0x1A0E0B, "dragon": 0x170C12, "jungle": 0x0B150F, "desert": 0x18130B, "necropolis": 0x100D17, "frozen": 0x0B1219, "void": 0x130B1C}

var kindCol = map[string]Color{"fire": arcFire, "poison": 0x7BD34A, "frost": 0x6EC8FF, "shadow": 0x8B5CF6, "sand": 0xD9B26F, "nature": 0x4ADE80, "arcane": 0xE879F9,
	"blood": 0xE11D48, "void": 0xA855F7, "holy": 0xFDE68A, "polarity": 0xF43F5E, "marks": 0x8B5CF6}

var enemyCol = map[string]Color{"whelp": 0xF97316, "elemental": 0xFF6B35, "zombie": 0x9CA3AF, "skeleton": 0xD6D3D1, "panther": 0x334155, "scarab": 0xA16207,
	"slime": 0x84CC16, "son": 0xB91C1C, "guard": 0x64748B, "spinner": 0xCBD5E1, "swarm": 0x57534E, "tentacle": 0x7C3AED}

func kcol(k string) Color {
	if c, ok := kindCol[k]; ok {
		return c
	}
	return arcFire
}

// HPColor (spec §9): green above 50%, yellow to 25%, red below.
func HPColor(hp float64) Color {
	switch {
	case hp > 50:
		return 0x22C55E
	case hp >= 25:
		return 0xEAB308
	}
	return 0xEF4444
}

// raidHUD: the portrait, the health bar and the raid line; returns height.
func raidHUD(m Measurer, s *ArcadeState, x, y, w float64, reduce bool) ([]Op, float64) {
	T := Theme
	f := s.Fire
	var O []Op
	y0 := y
	// The boss (founder, 2026-12-14): its health across the top.
	if f.BossMax > 0 && (f.Phase == "fight" || f.Phase == "announce") {
		bh := f.BossHP / f.BossMax
		lbl := "BOSS · " + f.Encounter().Name
		pct := fmt.Sprintf("%.0f%%", math.Ceil(100*bh))
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: line1(m, lbl, FontSmallB, w-60), Font: FontSmallB, Color: 0xFCA5A5},
			Op{Kind: OpText, X: x + w - m.Width(pct, FontSmallB), Y: y, Text: pct, Font: FontSmallB, Color: T.Text})
		y += lineH(FontSmallB) + 3
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: 12, Radius: 4, Fill: 0x1E1B29, Border: 0x3F1D1D, HasBorder: true})
		if bh > 0 {
			O = append(O, Op{Kind: OpRoundRect, X: x + 1, Y: y + 1, W: math.Max(3, (w-2)*bh), H: 10, Radius: 3, Fill: 0xB91C1C})
		}
		y += 20
	}
	r := 21.0
	cx, cy := x+r, y+r
	ring := Mix(TokBrandAfkPurple, 0x0D0B14, 0.7)
	if h := f.Hero; h != nil {
		best := -1
		for _, it := range h.Equip {
			if it != nil && it.Rarity > best {
				best = it.Rarity
			}
		}
		if best >= 0 {
			ring = gearCol(best) // framed by your best gear
		}
	}
	if f.Flash > 0 {
		ring = 0xEF4444
	} else if f.Glow > 0 {
		ring = 0x22C55E
	}
	// An original hooded adventurer, in silhouette.
	O = append(O, disc(cx, cy, r+2, ring, 0), disc(cx, cy, r, 0x1B1726, 0),
		Op{Kind: OpRoundRect, X: cx - r*0.62, Y: cy + r*0.18, W: r * 1.24, H: r * 0.78, Radius: r * 0.5, Fill: 0x6D5BA8},
		disc(cx, cy-r*0.18, r*0.4, 0x6D5BA8, 0), disc(cx, cy-r*0.12, r*0.24, 0x1B1726, 0),
		disc(cx-r*0.09, cy-r*0.12, 1.6, 0xFDE68A, 0), disc(cx+r*0.09, cy-r*0.12, 1.6, 0xFDE68A, 0))
	if f.HP < 10 && !f.Dead && !reduce {
		beat := 0.35 + 0.35*math.Abs(math.Sin(f.T()*5))
		O = append(O, disc(cx, cy, r+5, 0xEF4444, beat*0.6))
		O[len(O)-1], O[0] = O[0], O[len(O)-1]
	}
	bx := x + 2*r + 12
	bw := w - (bx - x)
	hp := math.Max(0, f.HP)
	O = append(O, Op{Kind: OpRoundRect, X: bx, Y: y + 4, W: bw, H: 16, Radius: 5, Fill: 0x1E1B29, Border: 0x2E2A3D, HasBorder: true})
	if hp > 0 {
		O = append(O, Op{Kind: OpRoundRect, X: bx + 1, Y: y + 5, W: math.Max(4, (bw-2)*hp/f.MaxHP), H: 14, Radius: 4, Fill: HPColor(100 * hp / f.MaxHP)})
	}
	if f.Shield > 0 {
		O = append(O, Op{Kind: OpRoundRect, X: bx + 1, Y: y + 5, W: math.Max(4, (bw-2)*math.Min(1, f.Shield/f.MaxHP)), H: 5, Radius: 2, Fill: 0xE5E7EB})
	}
	ht := fmt.Sprintf("%.0f / %.0f HP", math.Ceil(hp), f.MaxHP)
	if f.Shield > 0 {
		ht += fmt.Sprintf("  +%.0f shield", f.Shield)
	}
	O = append(O, Op{Kind: OpText, X: bx + (bw-m.Width(ht, FontSmallB))/2, Y: y + 4, Text: ht, Font: FontSmallB, Color: 0xFFFFFF})
	// Mana: attacking drains it, mana potions refill it.
	if f.MaxMana > 0 {
		O = append(O, Op{Kind: OpRoundRect, X: bx, Y: y + 21, W: bw, H: 6, Radius: 3, Fill: 0x1E1B29})
		if f.Mana > 0 {
			O = append(O, Op{Kind: OpRoundRect, X: bx, Y: y + 21, W: math.Max(3, bw*f.Mana/f.MaxMana), H: 6, Radius: 3, Fill: 0x3B82F6})
		}
	}
	enc := f.Enc + 1
	line := fmt.Sprintf("Tier %d %s  ·  Encounter %02d/20  ·  %d:%02d", f.Tier, arcade.TierName(f.Tier), enc, int(f.FightT)/60, int(f.FightT)%60)
	if h := f.Hero; h != nil {
		line = fmt.Sprintf("Adventure  ·  Level %d  ·  Tier %d %s  ·  Encounter %02d/20", h.Level, f.Tier, arcade.TierName(f.Tier), enc)
	} else if f.Practice > 0 {
		line = fmt.Sprintf("Practice  ·  %s  ·  Tier %d  ·  %d cleared  ·  Strikes %d/%d", f.Encounter().Name, f.Tier, f.Completed, f.Strikes, arcade.PracticeStrikes)
	} else if best := s.Rec.Rec(arcade.Fire).Best; best > 0 && s.Rec.Rec(arcade.Fire).Rules == arcade.RulesFor(arcade.Fire) {
		line += "  ·  Best " + arcade.Pretty(arcade.Fire, best)
	}
	if f.Tier > 1 {
		line += fmt.Sprintf("  ·  Damage ×%.1f", arcade.TierDamage(f.Tier)) // tiers hit harder (founder, 2026-12-14)
	}
	O = append(O, Op{Kind: OpText, X: bx, Y: y + 29, Text: line1(m, line, FontSmall, bw), Font: FontSmall, Color: T.Text2})
	// Buffs and debuffs.
	var chips []struct {
		t string
		c Color
	}
	add := func(t string, c Color) {
		chips = append(chips, struct {
			t string
			c Color
		}{t, c})
	}
	if f.Phase == "fight" {
		switch {
		case f.Channeling:
			add("Attacking", 0x93C5FD)
		case f.Mana <= 0.5:
			add("Out of mana: grab a blue potion", 0x60A5FA)
		default:
			add("Hold Space: attack", 0xC4B5FD)
		}
	}
	if f.Bomb > 0 {
		add(fmt.Sprintf("Bomb %.1f", f.Bomb), arcFire)
	}
	if f.Inject > 0 {
		add(fmt.Sprintf("Injection %.1f", f.Inject), 0x7BD34A)
	}
	if f.Doom > 0 {
		add(fmt.Sprintf("Doom %.1f", f.Doom), 0x8B5CF6)
	}
	if f.Polarity > 0 && f.Enc == 14 {
		add("Your charge: +  (stand on the + side)", 0xE879F9)
	} else if f.Polarity < 0 && f.Enc == 14 {
		add("Your charge: −  (stand on the − side)", 0x6EC8FF)
	}
	if f.Stacks >= 1 {
		add(fmt.Sprintf("Buffet ×%d", int(f.Stacks)), arcFire)
	}
	if f.Haste > 0 {
		add("Adrenaline", 0xF97316)
	}
	if f.PoisonBuff > 0 {
		add(fmt.Sprintf("Poisoned %.0f", math.Ceil(f.PoisonBuff)), 0x7BD34A)
	}
	if f.SporeBuff > 0 {
		add("Spore", 0x2DD4BF)
	}
	if f.HealBlock {
		add("No healing", 0xEF4444)
	}
	if cd := f.BlinkCD(); cd > 0 {
		if f.Ready("blink") {
			add("Shift: Blink ready", 0xC4B5FD)
		} else {
			add(fmt.Sprintf("Blink %.0f", math.Ceil(f.CD["blink"])), 0x8B8BA3)
		}
	}
	if f.Imm[arcade.StFire] > 0 {
		add("Fire immune", 0xFF8000)
	}
	if f.Imm[arcade.StPoison] > 0 {
		add("Poison immune", 0xFF8000)
	}
	if f.SlowT > 0 {
		add("Time slowed", 0xFDE68A)
	}
	h := 2*r + 4
	if len(chips) > 0 {
		cx := x
		cy := y + h + 2
		for _, c := range chips {
			cw := m.Width(c.t, FontSmallB) + 14
			if cx+cw > x+w {
				break
			}
			O = append(O, Op{Kind: OpRoundRect, X: cx, Y: cy, W: cw, H: 20, Radius: 10, Fill: Mix(c.c, 0x0D0B14, 0.22), Border: Mix(c.c, 0x0D0B14, 0.7), HasBorder: true},
				Op{Kind: OpText, X: cx + 7, Y: cy + 1, Text: c.t, Font: FontSmallB, Color: Mix(c.c, 0xFFFFFF, 0.6)})
			cx += cw + 6
		}
	}
	return O, h + 24 + (y - y0)
}

func raidView(m Measurer, s *ArcadeState, a [4]float64, reduce bool) []Op {
	f := s.Fire
	t := f.T()
	S := a[2]
	px := func(x float64) float64 { return a[0] + x*S }
	py := func(y float64) float64 { return a[1] + y*S }
	e := f.Encounter()
	bg := arenaBg[e.Arena]
	if f.Phase == "camp" {
		bg = 0x0E1410
	}
	O := []Op{{Kind: OpRoundRect, X: a[0], Y: a[1], W: S, H: S, Radius: 10, Fill: bg, Border: Mix(TokBrandAfkPurple, Theme.CardBg, 0.4), HasBorder: true}}
	grid := Mix(bg, 0xFFFFFF, 0.05)
	for i := 1; i < 8; i++ {
		g := float64(i) / 8
		O = append(O, Op{Kind: OpRoundRect, X: a[0], Y: py(g), W: S, H: 1, Fill: grid}, Op{Kind: OpRoundRect, X: px(g), Y: a[1], W: 1, H: S, Fill: grid})
	}
	// The Four Marks: a rider in each corner (original shapes).
	if f.Enc == 15 {
		riders := []Color{0xE5E7EB, 0xEF4444, 0x8B5CF6, 0x22C55E}
		for q := 0; q < 4; q++ {
			cx, cy := 0.06+0.88*float64(q&1), 0.06+0.88*float64(q>>1)
			O = append(O, disc(px(cx), py(cy), 13, 0x0D0B14, 0), ring(px(cx), py(cy), 13, riders[q], 2.5, 0), disc(px(cx), py(cy)-3, 5, riders[q], 0),
				Op{Kind: OpRoundRect, X: px(cx) - 7, Y: py(cy) + 3, W: 14, H: 6, Radius: 3, Fill: riders[q]})
		}
	}
	for _, z := range f.Zones {
		ph := f.ZonePhase(z)
		if ph == 0 || ph == 3 {
			continue
		}
		c := kcol(z.Kind)
		prog := 1.0
		if ph == 1 && z.Warn > 0 {
			prog = (t - z.Start) / z.Warn
		}
		if z.Label != "" {
			// Markers, not hazards: the bomb's safe ring, polarity sides.
			switch z.Label {
			case "safe":
				x, y, rad := f.ZoneAt(z)
				O = append(O, disc(px(x), py(y), rad*S, 0x34D399, 0.18), ring(px(x), py(y), rad*S, 0x34D399, 2.5, 0.9))
				O = append(O, Op{Kind: OpText, X: px(x) - m.Width("SAFE", FontSmallB)/2, Y: py(y) - 9, Text: "SAFE", Font: FontSmallB, Color: 0x34D399})
			default:
				O = append(O, Op{Kind: OpRoundRect, X: px(z.X), Y: py(z.Y), W: z.W * S, H: z.H * S, Fill: c, Alpha: 0.07})
				big := Font{Size: 48, Line: 54, Weight: 800}
				O = append(O, Op{Kind: OpText, X: px(z.X+z.W/2) - m.Width(z.Label, big)/2, Y: py(0.5) - 27, Text: z.Label, Font: big, Color: Mix(c, 0x0D0B14, 0.6)})
				side := z.Label + " side"
				O = append(O, Op{Kind: OpText, X: px(z.X+z.W/2) - m.Width(side, FontSmallB)/2, Y: py(0.5) + 30, Text: side, Font: FontSmallB, Color: Mix(c, 0x0D0B14, 0.6)})
			}
			continue
		}
		warn := ph == 1
		al := 0.72
		if warn {
			al = 0.12 + 0.28*prog // warnings deepen as they near
		}
		fill := c
		if warn {
			fill = Mix(c, 0xFFFFFF, 0.25)
		}
		x, y, rad := f.ZoneAt(z)
		switch z.Shape {
		case "circle":
			O = append(O, disc(px(x), py(y), rad*S, fill, al))
			if warn {
				O = append(O, ring(px(x), py(y), rad*S, fill, 2, 0.8))
				if z.Burst {
					O = append(O, disc(px(x), py(y), rad*S*prog, fill, 0.35))
				}
			} else if z.Kind == "fire" {
				O = append(O, disc(px(x), py(y), rad*S*0.55, 0xFFC857, 0.5))
			}
		case "ring":
			mid := (z.R0 + rad) / 2
			O = append(O, ring(px(x), py(y), mid*S, fill, (rad-z.R0)*S, al))
		case "outside":
			mid := (rad + 0.75) / 2
			O = append(O, ring(px(x), py(y), mid*S, fill, math.Max(2, (0.75-rad)*S), al))
		case "rect":
			rx, ry := math.Max(0, x), math.Max(0, y)
			rw, rh := math.Min(x+z.W, 1)-rx, math.Min(y+z.H, 1)-ry
			if rw > 0 && rh > 0 {
				O = append(O, Op{Kind: OpRoundRect, X: px(rx), Y: py(ry), W: rw * S, H: rh * S, Radius: 4, Fill: fill, Alpha: al})
			}
		case "strip":
			O = append(O, Op{Kind: OpRoundRect, X: px(float64(z.Q) * 0.25), Y: a[1], W: S / 4, H: S, Fill: fill, Alpha: al})
		case "quad":
			for q := 0; q < 4; q++ {
				if q != z.Q && !warn && !(z.Safe2 && q == z.Q2) {
					O = append(O, Op{Kind: OpRoundRect, X: px(float64(q&1) * 0.5), Y: py(float64(q>>1) * 0.5), W: S / 2, H: S / 2, Fill: fill, Alpha: al})
				}
			}
			// The safe corner, said plainly: SAFE now, NEXT while it warns.
			qx, qy := px(float64(z.Q&1)*0.5), py(float64(z.Q>>1)*0.5)
			lbl, lc, la := "SAFE", Color(0x34D399), 0.16
			if warn {
				lbl, lc, la = "NEXT", 0xFDE68A, 0.08+0.14*prog
			}
			O = append(O, Op{Kind: OpRoundRect, X: qx + 3, Y: qy + 3, W: S/2 - 6, H: S/2 - 6, Radius: 8, Fill: lc, Alpha: la, Border: lc, HasBorder: true})
			bf := Font{Size: 22, Line: 26, Weight: 800}
			O = append(O, Op{Kind: OpText, X: qx + (S/2-m.Width(lbl, bf))/2, Y: qy + S/4 - 13, Text: lbl, Font: bf, Color: lc})
		case "half":
			hx, hy, hw, hh := 0.0, 0.0, 1.0, 1.0
			switch z.Q {
			case 0:
				hh = 0.5
			case 1:
				hx, hw = 0.5, 0.5
			case 2:
				hy, hh = 0.5, 0.5
			default:
				hw = 0.5
			}
			O = append(O, Op{Kind: OpRoundRect, X: px(hx), Y: py(hy), W: hw * S, H: hh * S, Fill: fill, Alpha: al})
		}
	}
	// Pillars and ice blocks, and where the blast comes from.
	if len(f.Blocks) > 0 {
		bc := Color(0x3A3346)
		if e.Arena == "frozen" {
			bc = 0x9BD7F5
		}
		for _, b := range f.Blocks {
			O = append(O, Op{Kind: OpRoundRect, X: px(b.X), Y: py(b.Y), W: b.W * S, H: b.H * S, Radius: 4, Fill: bc, Border: Mix(bc, 0xFFFFFF, 0.4), HasBorder: true})
		}
		oc := arcFire
		if e.Arena == "frozen" {
			oc = 0x6EC8FF
		}
		ox, oy := f.Origin[0], f.Origin[1]
		O = append(O, disc(px(ox), py(oy), 12, oc, 0.3), disc(px(ox), py(oy), 6, oc, 0))
		if f.Phase == "fight" && f.ExposedAt(f.X, f.Y) {
			O = append(O, Op{Kind: OpStroke, Pts: []float64{px(ox), py(oy), px(f.X), py(f.Y)}, Color: oc, W: 1.5, Alpha: 0.6})
		}
	}
	for _, b := range f.Beams {
		if t < b.Start {
			continue
		}
		ang := f.BeamAngle(b)
		dx, dy := math.Cos(ang)*1.5, math.Sin(ang)*1.5
		pts := []float64{px(b.X), py(b.Y), px(b.X + dx), py(b.Y + dy)}
		if t < b.Start+b.Warn {
			O = append(O, Op{Kind: OpStroke, Pts: pts, Color: 0xC084FC, W: 2, Alpha: 0.5})
		} else {
			O = append(O, Op{Kind: OpStroke, Pts: pts, Color: 0xA855F7, W: b.W * 2 * S, Alpha: 0.85}, Op{Kind: OpStroke, Pts: pts, Color: 0xF5D0FE, W: 2})
		}
		O = append(O, disc(px(b.X), py(b.Y), 10, 0x7C3AED, 0), disc(px(b.X), py(b.Y), 4, 0xF5D0FE, 0))
	}
	for _, p := range f.Pickups {
		left := p.End - t
		if left < 1.2 && !reduce && int(left*8)%2 == 0 {
			continue // about to vanish
		}
		x, y := px(p.X), py(p.Y)
		switch p.Kind {
		case "potion", "greater":
			r := 8.0
			if p.Kind == "greater" {
				r = 11
				O = append(O, ring(x, y, r+3, 0xFDE68A, 2, 0))
			}
			O = append(O, disc(x, y, r, 0xDC2626, 0), Op{Kind: OpRoundRect, X: x - r*0.55, Y: y - 1.5, W: r * 1.1, H: 3, Fill: 0xFFFFFF}, Op{Kind: OpRoundRect, X: x - 1.5, Y: y - r*0.55, W: 3, H: r * 1.1, Fill: 0xFFFFFF})
		case "mana": // a blue flask: refills mana
			O = append(O, disc(x, y+2, 8, 0x2563EB, 0), Op{Kind: OpRoundRect, X: x - 3, Y: y - 9, W: 6, H: 7, Radius: 2, Fill: 0x93C5FD},
				disc(x-2.5, y, 2.2, 0xBFDBFE, 0))
		case "poison":
			O = append(O, Op{Kind: OpRoundRect, X: x - 6, Y: y - 9, W: 12, H: 18, Radius: 5, Fill: 0x65A30D, Border: 0xD9F99D, HasBorder: true})
		case "spore":
			O = append(O, disc(x, y, 9, 0x2DD4BF, 0.2), disc(x, y, 5, 0x99F6E4, 0))
		}
	}
	for _, s := range f.Shots {
		c := kcol(s.Kind)
		O = append(O, Op{Kind: OpStroke, Pts: []float64{px(s.X - s.VX*0.1), py(s.Y - s.VY*0.1), px(s.X), py(s.Y)}, Color: c, W: s.R * S, Alpha: 0.5},
			disc(px(s.X), py(s.Y), s.R*S, Mix(c, 0xFFFFFF, 0.4), 0))
	}
	for _, en := range f.Enemies {
		c, ok := enemyCol[en.Kind]
		if !ok {
			c = 0x9CA3AF
		}
		x, y, r := px(en.X), py(en.Y), en.R*S
		if t < en.Ready { // where it's about to appear
			O = append(O, ring(x, y, r+3, arcWarn, 2, 0.2+0.5*(en.Ready-t)), disc(x, y, r, arcWarn, 0.15))
			continue
		}
		switch en.Kind {
		case "swarm":
			for i := 0; i < 26; i++ {
				ang := float64(i)*2.4 + t*1.7*float64(1+i%3)
				d := r * (0.25 + 0.75*math.Mod(float64(i)*0.618, 1))
				O = append(O, disc(x+d*math.Cos(ang), y+d*math.Sin(ang), 2.2, c, 0))
			}
			O = append(O, ring(x, y, r, c, 1, 0.7))
		case "spinner":
			O = append(O, disc(x, y, r*0.55, c, 0))
			for i := 0; i < 3; i++ {
				ang := t*9 + float64(i)*2.094
				O = append(O, Op{Kind: OpStroke, Pts: []float64{x, y, x + r*math.Cos(ang), y + r*math.Sin(ang)}, Color: 0xE2E8F0, W: 3})
			}
		default:
			O = append(O, disc(x, y, r, c, 0), disc(x-r*0.35, y-r*0.2, math.Max(1.2, r*0.18), 0xFDE047, 0), disc(x+r*0.35, y-r*0.2, math.Max(1.2, r*0.18), 0xFDE047, 0))
		}
		if en.End > 0 && en.End-t < 1 {
			O = append(O, disc(x, y, r+1, bg, 1-(en.End-t))) // fading out
		}
	}
	// The player, with what's on them.
	pr := arcade.RaidPlayerR * S
	x, y := px(f.X), py(f.Y)
	if f.Dead {
		O = append(O, disc(x, y, pr*1.6, arcFire, 0.4))
	}
	O = append(O, disc(x, y, pr+2, 0xFFFFFF, 0), disc(x, y, pr, arcPlayer, 0))
	if f.Bomb > 0 {
		O = append(O, ring(x, y, pr+7, arcFire, 3, 0.9), Op{Kind: OpText, X: x + pr + 6, Y: y - pr - 18, Text: fmt.Sprintf("%.1f", f.Bomb), Font: FontSmallB, Color: arcFire})
	}
	if f.Inject > 0 {
		O = append(O, ring(x, y, pr+7, 0x7BD34A, 3, 0.9), Op{Kind: OpText, X: x + pr + 6, Y: y - pr - 18, Text: fmt.Sprintf("%.1f", f.Inject), Font: FontSmallB, Color: 0x7BD34A})
	}
	if f.Doom > 0 {
		O = append(O, ring(x, y, pr+9, 0x8B5CF6, 3, 0.9), Op{Kind: OpText, X: x - pr - 30, Y: y - pr - 18, Text: fmt.Sprintf("%.1f", f.Doom), Font: FontSmallB, Color: 0xC4B5FD})
	}
	if f.Polarity != 0 {
		g := "+"
		if f.Polarity < 0 {
			g = "−"
		}
		O = append(O, Op{Kind: OpText, X: x - m.Width(g, FontSmallB)/2, Y: y - 9, Text: g, Font: FontSmallB, Color: 0x0D0B14})
	}
	if !reduce && !f.Dead {
		O = append(O, ring(x, y, pr+5+2*math.Sin(t*6), arcPlayer, 1.5, 0.5))
	}
	if f.Flash > 0 && !reduce {
		O = append(O, Op{Kind: OpRoundRect, X: a[0], Y: a[1], W: S, H: S, Radius: 10, Fill: 0xEF4444, Alpha: f.Flash * 0.6})
	}
	if f.HP < 10 && !f.Dead {
		beat := 0.75
		if !reduce {
			beat = 0.6 + 0.3*math.Abs(math.Sin(t*5))
		}
		O = append(O, Op{Kind: OpRoundRect, X: a[0], Y: a[1], W: S, H: S, Radius: 10, Fill: 0xEF4444, Alpha: beat * 0.15, Border: 0xEF4444, HasBorder: true},
			Op{Kind: OpRoundRect, X: a[0] + 2, Y: a[1] + 2, W: S - 4, H: S - 4, Radius: 9, Fill: 0xEF4444, Alpha: 0.01, Border: 0xEF4444, HasBorder: true})
	}
	O = append(O, raidBanner(m, f, a)...)
	return O
}

// raidBanner (spec §20): the raid warning before each encounter, new
// abilities as they arrive, and the camp. It sits at the top of the
// arena, where nothing is active during the warning.
func raidBanner(m Measurer, f *arcade.RaidRun, a [4]float64) []Op {
	S := a[2]
	big := Font{Size: 22, Line: 28, Weight: 800}
	var lines []struct {
		t string
		f Font
		c Color
	}
	add := func(t string, fo Font, c Color) {
		lines = append(lines, struct {
			t string
			f Font
			c Color
		}{t, fo, c})
	}
	e := f.Encounter()
	switch {
	case f.Phase == "announce":
		if f.Practice > 0 {
			add(fmt.Sprintf("PRACTICE · RAID TIER %02d", f.Tier), FontSmallB, 0xC4B5FD)
		} else {
			add(fmt.Sprintf("RAID TIER %02d · ENCOUNTER %02d/20", f.Tier, f.Enc+1), FontSmallB, 0xC4B5FD)
		}
		add(strings.ToUpper(e.Name), FontHeadline, 0xFFFFFF)
		add(e.Announce, big, arcWarn)
		for _, n := range f.New {
			add("New: "+n, FontSmallB, 0xFDE68A)
		}
		if f.Practice > 0 || f.Tier == 1 && f.Completed < RaidHintsFor {
			add(e.Hint, FontSmall, 0xE5E5F0)
		}
		if f.Practice > 0 || f.Completed < 2 {
			add("Hold Space to attack: it falls at 0 HP. Attacking slows you and uses mana.", FontSmallB, 0x93C5FD)
		}
		left := arcade.RaidAnnounce - f.PhaseT
		if left < 1.8 {
			add(fmt.Sprintf("%d…", int(math.Ceil(left/0.6))), big, 0xFFFFFF)
		}
	case f.Phase == "camp":
		add(fmt.Sprintf("RAID TIER %d CLEARED", f.Tier), big, 0x34D399)
		add("Raid camp: +25 HP. Catch your breath.", FontSmallB, 0xFFFFFF)
		add(fmt.Sprintf("Next: Tier %d, %s", f.Tier+1, arcade.TierName(f.Tier+1)), FontSmall, 0xE5E5F0)
	case f.Phase == "fight" && f.PhaseT < 1.4 && len(f.New) > 0:
		for _, n := range f.New {
			add(n, FontSmallB, 0xFDE68A)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	h := 12.0
	for _, l := range lines {
		h += lineH(l.f) + 2
	}
	h = math.Min(h, S*0.62)
	O := []Op{{Kind: OpRoundRect, X: a[0] + 8, Y: a[1] + 8, W: S - 16, H: h, Radius: 8, Fill: 0x000000, Alpha: 0.62}}
	y := a[1] + 14
	for _, l := range lines {
		for _, ln := range Wrap(m, l.t, l.f, S-36, 2) {
			if y+lineH(l.f) > a[1]+8+h {
				break
			}
			O = append(O, Op{Kind: OpText, X: a[0] + (S-m.Width(ln, l.f))/2, Y: y, Text: ln, Font: l.f, Color: l.c})
			y += lineH(l.f)
		}
		y += 2
	}
	return O
}

// RaidHintsFor: the first raids show each encounter's hint in the warning.
const RaidHintsFor = 20

// raidPick: the Practice Arena (spec §3): encounters you've reached, at a
// tier you've reached, with each one's practice record.
func raidPick(m Measurer, s *ArcadeState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	tier := max(1, s.PickTier)
	reachT, reachE := s.Rec.RaidReached()
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("Tier %d · %s", tier, arcade.TierName(tier)), Font: FontHeadline, Color: T.Text})
	bx := pad + w - 92
	arcBtn(&O, &H, m, st, bx, y-4, "−", "picktier:-1", "An easier tier", false)
	arcBtn(&O, &H, m, st, bx+46, y-4, "+", "picktier:1", "A harder tier (up to the one you've reached)", false)
	y += 30
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, fmt.Sprintf("Unlimited retries; nothing here counts for rankings. You've reached tier %d, encounter %d.", reachT, reachE), FontSmall, w), Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 10
	for i, e := range arcade.Encounters {
		enc := i + 1
		open := s.Rec.RaidUnlocked(enc, tier)
		rowH := 44.0
		arcCard(&O, pad, y, w, rowH-6, false)
		col := T.Text
		if !open {
			col = T.Text3
		}
		O = append(O, Op{Kind: OpText, X: pad + 12, Y: y + 4, Text: fmt.Sprintf("%02d  %s", enc, e.Name), Font: FontSmallB, Color: col})
		sub := e.Hint
		if !open {
			sub = "Reach it in a ranked raid to practise it."
		} else if rec := s.Rec.Practice[fmt.Sprintf("%d:%d", enc, tier)]; rec > 0 {
			sub = fmt.Sprintf("Your best here: %d in a row. %s", rec, e.Hint)
		}
		O = append(O, Op{Kind: OpText, X: pad + 12, Y: y + 20, Text: line1(m, sub, FontSmall, w-110), Font: FontSmall, Color: T.Text2})
		if open {
			arcBtn(&O, &H, m, st, pad+w-82, y+6, "Practice", fmt.Sprintf("raid:%d:%d", enc, tier), e.Hint, i == 0)
		}
		y += rowH
	}
	y += 6
	th := arcade.ThemeByID(s.Theme)
	arcBtn(&O, &H, m, st, pad, y, "Back to "+th.Name, "home", th.Name, false)
	return O, H, y + 44
}

// CauseName: what a cause of death reads as.
func CauseName(c string) string {
	if n, ok := map[string]string{"fire": "Stood in the fire", "nature": "Missed a step in the Safety Dance", "poison": "Poison", "frost": "Frost",
		"shadow": "A shadow fissure", "sand": "A sand trap", "arcane": "Arcane charge", "blood": "Blood bolts", "void": "The void", "holy": "Holy bolts",
		"beam": "Caught in the glare", "living bomb": "Went off outside the safe zone", "adrenaline": "Burned out on adrenaline", "flame buffet": "Flame buffet (break line of sight!)",
		"blood siphon": "Blood siphon without the poison", "decimate": "Decimate", "polarity": "On the wrong side for your charge", "marks": "Outside the safe corner",
		"doom": "Inevitable doom", "frost blast": "Frost blast (hide behind the ice)", "whelp": "Whelps", "panther": "Panthers", "zombie": "The dead",
		"skeleton": "The dead", "spinner": "A whirlwind", "swarm": "The swarm", "scarab": "Scarabs", "slime": "Slimes", "son": "The sons", "guard": "A crypt guard",
		"elemental": "A fire elemental"}[c]; ok {
		return n
	}
	if c == "" {
		return "Unknown"
	}
	return strings.ToUpper(c[:1]) + c[1:]
}
