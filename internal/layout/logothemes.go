package layout

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Animated seasonal logos (founder brief, 2026-12-14): the AFKed wordmark
// wears a theme in the main window's header and on the small icon (never
// in Standby's "powered by"). Every theme moves; each is drawn from a few
// fixed shapes placed by position and scale, the way AFKed Inferno is, so
// it costs a handful of shapes a frame and nothing to load.

// Logo theme IDs: the XP Locker's "logo" slot (xp.FreeLogos).
const (
	LogoSeasonal    = "logo:seasonal" // follows the calendar (the default)
	LogoOriginal    = "logo:original"
	LogoInferno     = "logo:inferno"
	LogoChristmas   = "logo:christmas"
	LogoFrostbite   = "logo:frostbite"
	LogoHaunted     = "logo:haunted"
	LogoLucky       = "logo:lucky"
	LogoFireworks   = "logo:fireworks"
	LogoCosmic      = "logo:cosmic"
	LogoOvercharged = "logo:overcharged"
	LogoAutumn      = "logo:autumn"
	LogoValentines  = "logo:valentines"
	LogoEaster      = "logo:easter"
	LogoSummer      = "logo:summer"
)

// SeasonalLogo: the theme for a local date (founder-approved calendar,
// 2026-12-14). Fireworks: Jan 1, Jul 1–4, Dec 31. Frostbite: January.
// Valentine's: Feb 7–14. Lucky: Mar 10–17. Easter: the two weeks before
// Easter Sunday, and the day. Summer: June–August. Autumn: Sep 1–Oct 20.
// Haunted: Oct 21–31. Christmas: Dec 1–30. Otherwise the standard logo.
// Where Easter's fortnight meets Lucky's week, Lucky keeps its days.
func SeasonalLogo(t time.Time) string {
	m, d := t.Month(), t.Day()
	if m == time.March && d >= 10 && d <= 17 {
		return LogoLucky // a fixed week: wins where Easter's fortnight overlaps it
	}
	if e := easterSunday(t.Year()); !t.Before(e.AddDate(0, 0, -14)) && t.Before(e.AddDate(0, 0, 1)) {
		return LogoEaster
	}
	switch {
	case m == time.January && d == 1, m == time.July && d <= 4, m == time.December && d == 31:
		return LogoFireworks
	case m == time.January:
		return LogoFrostbite
	case m == time.February && d >= 7 && d <= 14:
		return LogoValentines
	case m == time.March && d >= 10 && d <= 17:
		return LogoLucky
	case m >= time.June && m <= time.August:
		return LogoSummer
	case m == time.September, m == time.October && d <= 20:
		return LogoAutumn
	case m == time.October:
		return LogoHaunted
	case m == time.December:
		return LogoChristmas
	}
	return LogoOriginal
}

// easterSunday: Western Easter, local midnight (anonymous Gregorian
// algorithm).
func easterSunday(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return time.Date(y, time.Month(month), day, 0, 0, 0, 0, time.Local)
}

// ActiveLogo: the theme to draw now. The Locker's choice when XP is on
// (Automatic Seasonal unless the player picked one); the calendar when XP
// is off.
func ActiveLogo(st UIState, now time.Time) string {
	id := LogoSeasonal
	if st.XP != nil && st.XP.Enabled {
		id = st.XP.EquippedIn("logo")
	}
	if id == LogoSeasonal {
		return SeasonalLogo(now)
	}
	return id
}

// LogoAnimated: the theme moves (every theme but the standard logo).
func LogoAnimated(id string) bool {
	if id == LogoSeasonal {
		return true
	}
	return strings.HasPrefix(id, "logo:") && id != LogoOriginal && id != ""
}

// LogoFX draws a theme around a wordmark at x, y, w × h, at time t
// (seconds), kept inside the box bx, by, bw × bh. back goes under the
// wordmark, front over it (kept faint so the name always reads).
func LogoFX(id string, x, y, w, h, t, bx, by, bw, bh float64) (back, front []Op) {
	f := fxCtx{x: x, y: y, w: w, h: h, t: t, bx: bx, by: by, bw: bw, bh: bh}
	switch id {
	case LogoInferno:
		return InfernoOps(x, y, w, h, t), nil
	case LogoChristmas:
		f.christmas()
	case LogoFrostbite:
		f.frostbite()
	case LogoHaunted:
		f.haunted()
	case LogoLucky:
		f.lucky()
	case LogoFireworks:
		f.fireworks()
	case LogoCosmic:
		f.cosmic()
	case LogoOvercharged:
		f.overcharged()
	case LogoAutumn:
		f.autumn()
	case LogoValentines:
		f.valentines()
	case LogoEaster:
		f.easter()
	case LogoSummer:
		f.summer()
	}
	return f.back, f.front
}

type fxCtx struct {
	x, y, w, h, t  float64 // wordmark box and time
	bx, by, bw, bh float64 // drawing box
	back, front    []Op
}

// rnd: a fixed pseudo-random fraction per particle (same every frame).
func rnd(i, k int) float64 {
	v := math.Sin(float64(i*127+k*311+17)*12.9898) * 43758.5453
	return v - math.Floor(v)
}

// inside: a point well within the drawing box.
func (f *fxCtx) inside(px, py, m float64) bool {
	return px >= f.bx+m && px <= f.bx+f.bw-m && py >= f.by+m && py <= f.by+f.bh-m
}

// dot: a soft round particle.
func (f *fxCtx) dot(front bool, cx, cy, r float64, c Color, a float64) {
	if a <= 0.02 || !f.inside(cx, cy, r*0.5) {
		return
	}
	op := Op{Kind: OpRoundRect, X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r, Radius: r, Fill: c, Alpha: math.Min(a, 0.999)}
	if front {
		f.front = append(f.front, op)
	} else {
		f.back = append(f.back, op)
	}
}

// shape: a unit path (0–100) centred at cx, cy, s across.
func (f *fxCtx) shape(front bool, d string, cx, cy, s float64, c Color, a float64) {
	if a <= 0.02 || !f.inside(cx, cy, s*0.3) {
		return
	}
	op := Op{Kind: OpPath, X: cx - s/2, Y: cy - s/2, W: s / 100, Text: d, Fill: c, Alpha: math.Min(a, 0.999)}
	if front {
		f.front = append(f.front, op)
	} else {
		f.back = append(f.back, op)
	}
}

// line: a stroke through points (x, y pairs, absolute).
func (f *fxCtx) line(front bool, pts []float64, width float64, c Color, a float64) {
	if a <= 0.02 || len(pts) < 4 {
		return
	}
	for i := 0; i+1 < len(pts); i += 2 {
		pts[i] = math.Max(f.bx, math.Min(f.bx+f.bw, pts[i]))
		pts[i+1] = math.Max(f.by, math.Min(f.by+f.bh, pts[i+1]))
	}
	op := Op{Kind: OpStroke, Pts: pts, W: width, Color: c, Alpha: math.Min(a, 0.999)}
	if front {
		f.front = append(f.front, op)
	} else {
		f.back = append(f.back, op)
	}
}

// fall: particle i falling (dir 1) or rising (dir -1) through the box,
// with a gentle sideways sway; returns its position and a fade for the
// box's edges.
func (f *fxCtx) fall(i int, speed, sway, dir float64) (float64, float64, float64) {
	span := f.bh + 12
	p := math.Mod(f.t*speed*(0.7+0.6*rnd(i, 1))+rnd(i, 2)*span, span)
	py := f.by - 6 + p
	if dir < 0 {
		py = f.by + f.bh + 6 - p
	}
	px := f.bx + 4 + rnd(i, 3)*(f.bw-8) + sway*math.Sin(f.t*(0.8+rnd(i, 4))+rnd(i, 5)*6.3)
	edge := clamp01(math.Min(p, span-p) / 8)
	return px, py, edge
}

// Unit shapes (0–100), and rotated copies for the ones that spin: a fixed
// set of strings, so the renderer's path cache stays small.
var (
	shapeHeart   = "M50 90 C20 68 4 50 4 31 C4 15 16 5 30 5 C40 5 47 11 50 19 C53 11 60 5 70 5 C84 5 96 15 96 31 C96 50 80 68 50 90 Z"
	shapeStar    = "M50 0 C54 36 64 46 100 50 C64 54 54 64 50 100 C46 64 36 54 0 50 C36 46 46 36 50 0 Z"
	shapeEgg     = "M50 4 C74 4 92 44 92 66 C92 86 72 98 50 98 C28 98 8 86 8 66 C8 44 26 4 50 4 Z"
	shapeEggBand = "M12 54 L30 48 L50 56 L70 48 L88 54 L90 64 L70 58 L50 66 L30 58 L10 64 Z"
	shapeBatUp   = "M50 42 C46 34 38 30 28 33 C22 25 12 22 2 27 C10 32 14 40 16 48 C22 43 30 43 36 50 C40 46 46 46 50 54 C54 46 60 46 64 50 C70 43 78 43 84 48 C86 40 90 32 98 27 C88 22 78 25 72 33 C62 30 54 34 50 42 Z"
	shapeBatDown = "M50 42 C46 36 40 36 32 40 C24 44 12 52 4 64 C14 60 22 60 28 64 C32 58 40 56 44 60 C46 56 48 54 50 56 C52 54 54 56 56 60 C60 56 68 58 72 64 C78 60 86 60 96 64 C88 52 76 44 68 40 C60 36 54 36 50 42 Z"
	shapePumpkin = "M50 24 C64 18 74 22 80 28 C94 32 98 48 96 62 C94 80 80 94 62 92 C58 96 42 96 38 92 C20 94 6 80 4 62 C2 48 6 32 20 28 C26 22 36 18 50 24 Z"
	shapeStem    = "M45 26 L47 8 C52 4 58 4 60 8 L55 10 L54 26 Z"
	shapeFace    = "M24 50 L38 40 L42 56 Z M76 50 L62 40 L58 56 Z M24 66 C36 82 64 82 76 66 L68 72 L62 66 L56 74 L50 68 L44 74 L38 66 L32 72 Z"
	shapeBolt    = "M58 0 L22 56 L46 56 L36 100 L80 38 L54 38 L70 0 Z"
	shapeBand    = "M40 0 L64 0 L24 100 L0 100 Z" // ice shimmer: a slanted band
	leafRot      = rotations("M50 4 C68 18 84 36 80 58 C77 76 64 88 50 96 C36 88 23 76 20 58 C16 36 32 18 50 4 Z M49 20 L51 20 L52 92 L48 92 Z", 16)
	flakeRot     = rotations(flake(), 12)
	shamrockRot  = rotations(shamrock(), 16)
)

// rotations: copies of a unit path turned around its centre.
func rotations(d string, n int) []string {
	segs := ParsePath(d)
	out := make([]string, n)
	for k := 0; k < n; k++ {
		a := 2 * math.Pi * float64(k) / float64(n)
		sn, cs := math.Sin(a), math.Cos(a)
		var b strings.Builder
		for _, s := range segs {
			b.WriteByte(s.Cmd)
			for _, p := range s.Pts {
				x, y := p[0]-50, p[1]-50
				fmt.Fprintf(&b, " %.1f %.1f", 50+x*cs-y*sn, 50+x*sn+y*cs)
			}
			b.WriteByte(' ')
		}
		out[k] = strings.TrimSpace(b.String())
	}
	return out
}

func turn(set []string, angle float64) string {
	n := float64(len(set))
	k := int(math.Mod(math.Mod(angle/(2*math.Pi)*n, n)+n, n))
	return set[k]
}

// flake: a six-armed snowflake with side branches.
func flake() string {
	var b strings.Builder
	for k := 0; k < 6; k++ {
		a := float64(k) * math.Pi / 3
		arm := func(pts ...[2]float64) {
			for i, p := range pts {
				x := 50 + p[0]*math.Cos(a) - p[1]*math.Sin(a)
				y := 50 + p[0]*math.Sin(a) + p[1]*math.Cos(a)
				if i == 0 {
					fmt.Fprintf(&b, "M%.1f %.1f ", x, y)
				} else {
					fmt.Fprintf(&b, "L%.1f %.1f ", x, y)
				}
			}
			b.WriteString("Z ")
		}
		arm([2]float64{0, -3}, [2]float64{48, -3}, [2]float64{48, 3}, [2]float64{0, 3})
		arm([2]float64{26, -2}, [2]float64{38, -14}, [2]float64{41, -11}, [2]float64{30, 1})
		arm([2]float64{26, 2}, [2]float64{38, 14}, [2]float64{41, 11}, [2]float64{30, -1})
	}
	return strings.TrimSpace(b.String())
}

// shamrock: three heart leaves and a stem.
func shamrock() string {
	segs := ParsePath(shapeHeart)
	var b strings.Builder
	for k := 0; k < 3; k++ {
		a := float64(k)*2*math.Pi/3 + math.Pi
		for _, s := range segs {
			b.WriteByte(s.Cmd)
			for _, p := range s.Pts {
				// Each leaf half size, its point at the centre, turned out.
				x, y := (p[0]-50)*0.5, (p[1]-90)*0.5
				fmt.Fprintf(&b, " %.1f %.1f", 50+x*math.Cos(a)-y*math.Sin(a), 50+x*math.Sin(a)+y*math.Cos(a))
			}
			b.WriteByte(' ')
		}
	}
	b.WriteString("M49 50 C52 64 56 80 64 96 L60 97 C52 82 48 66 47 50 Z")
	return b.String()
}

// Christmas: a garland of independently flickering lights over the name,
// their glow reflected on it, and falling snow.
func (f *fxCtx) christmas() {
	cols := []Color{0xEF4444, 0x22C55E, 0xFBBF24, 0x3B82F6, 0xF472B6, 0xFFFFFF}
	n := int(f.w/9) + 3
	x0, x1 := f.x-3, f.x+f.w+3
	wireY := func(u float64) float64 { return f.y - 1 + f.h*0.22*math.Pow(math.Sin(u*math.Pi*2), 2) }
	var wire []float64
	for k := 0; k <= 24; k++ {
		u := float64(k) / 24
		wire = append(wire, x0+(x1-x0)*u, wireY(u))
	}
	f.line(false, wire, 1, 0x166534, 0.9)
	for i := 0; i < n; i++ {
		u := (float64(i) + 0.5) / float64(n)
		cx, cy := x0+(x1-x0)*u, wireY(u)+2.2
		// Each bulb on its own rhythm, with a quick twinkle now and then.
		b := 0.55 + 0.45*math.Sin(f.t*(2.1+rnd(i, 1)*2.7)+rnd(i, 2)*6.3)
		if math.Mod(f.t*0.9+rnd(i, 3)*5, 5) < 0.12 {
			b = 0.15
		}
		c := cols[i%len(cols)]
		f.dot(false, cx, cy, 4.6, c, 0.28*b)
		f.dot(false, cx, cy, 1.9, Mix(c, 0xFFFFFF, 0.35+0.4*b), 0.6+0.4*b)
		f.dot(true, cx, cy+f.h*0.38, 2.6, c, 0.10*b) // the glow on the letters
	}
	for i := 0; i < 14; i++ {
		px, py, e := f.fall(i, 9, 3, 1)
		f.dot(true, px, py, 0.7+0.8*rnd(i, 6), 0xFFFFFF, 0.75*e)
	}
}

// Frostbite: turning snowflakes drifting down, ice shimmer sweeping the
// name and frost drifting along its foot.
func (f *fxCtx) frostbite() {
	for i := 0; i < 7; i++ {
		px, py, e := f.fall(i, 6, 5, 1)
		s := 4 + 4*rnd(i, 6)
		f.shape(i%3 == 0, turn(flakeRot, f.t*(0.4+rnd(i, 7))+rnd(i, 8)*6), px, py, s, 0xE0F2FE, 0.8*e)
	}
	for i := 0; i < 10; i++ {
		px, py, e := f.fall(i+20, 4, 2, 1)
		f.dot(true, px, py, 0.6+0.5*rnd(i, 6), 0xFFFFFF, 0.6*e)
	}
	// A slanted band of light crossing the letters every 3.2 s.
	p := math.Mod(f.t, 3.2) / 3.2
	sx := f.x - f.h + (f.w+2*f.h)*p
	f.shape(true, shapeBand, sx, f.y+f.h/2, f.h*1.1, 0xFFFFFF, 0.38*math.Sin(p*math.Pi))
	for i := 0; i < 8; i++ { // frost drifting sideways along the foot
		d := math.Mod(f.t*4*(0.6+rnd(i, 1))+rnd(i, 2)*f.w, f.w)
		f.dot(true, f.x+d, f.y+f.h*(0.88+0.1*rnd(i, 3)), 0.9, 0xE0F2FE, 0.55*math.Sin(d/f.w*math.Pi))
	}
	for i := 0; i < 5; i++ { // frost glints at the foot
		g := 0.5 + 0.5*math.Sin(f.t*3+rnd(i, 3)*6.3)
		f.shape(true, shapeStar, f.x+rnd(i, 4)*f.w, f.y+f.h*(0.85+0.1*rnd(i, 5)), 3.5, 0xFFFFFF, 0.7*g*g)
	}
}

// Haunted: a flickering jack-o'-lantern, fog rolling past and bats.
func (f *fxCtx) haunted() {
	// The jack-o'-lantern takes the period's place, inside the name's
	// own width (nothing crowds the buttons beside it).
	ps := f.h * 0.6
	px, py := f.x+f.w-ps*0.42, f.y+f.h-ps*0.46
	fl := 0.6 + 0.25*math.Sin(f.t*9) + 0.15*math.Sin(f.t*23+1)
	f.shape(true, shapePumpkin, px, py, ps, 0xEA580C, 0.99)
	f.shape(true, shapeStem, px, py, ps, 0x65A30D, 0.99)
	f.shape(true, shapeFace, px, py, ps, Mix(0xFDE68A, 0x7C2D12, 0.35*(1-fl)), 0.97)
	for i := 0; i < 3; i++ { // bats on looping paths, wings beating
		ph := f.t*(0.35+0.1*float64(i)) + float64(i)*0.37
		u := ph - math.Floor(ph)
		bx := f.bx - 6 + (f.bw+12)*u
		by := f.by + f.bh*(0.18+0.12*float64(i)) + 3*math.Sin(f.t*2.4+float64(i))
		d := shapeBatUp
		if math.Sin(f.t*14+float64(i)*2) < 0 {
			d = shapeBatDown
		}
		f.shape(false, d, bx, by, 9+2*rnd(i, 1), 0x9D8BC4, 0.9)
	}
	for i := 0; i < 5; i++ { // fog banks drifting along the foot, within the name
		span := f.w + 20
		d := math.Mod(f.t*(3+2*rnd(i, 1))+rnd(i, 2)*span, span) - 10
		w := f.w * (0.25 + 0.2*rnd(i, 3))
		cx := f.x + d
		if cx+w/2 > f.x+f.w-f.h*0.6 || cx-w/2 < f.x-4 {
			continue
		}
		fy := f.y + f.h*(0.7+0.25*rnd(i, 4))
		if f.inside(cx, fy, 0) {
			f.front = append(f.front, Op{Kind: OpRoundRect, X: cx - w/2, Y: fy - 3, W: w, H: 6, Radius: 3, Fill: 0xDDD6FE, Alpha: 0.13})
		}
	}
}

// Lucky: shamrocks floating up and ribbons of green energy.
func (f *fxCtx) lucky() {
	for k := 0; k < 2; k++ {
		var pts []float64
		for s := 0; s <= 20; s++ {
			u := float64(s) / 20
			px := f.x - 4 + (f.w+8)*u
			py := f.y + f.h*(0.55+0.3*math.Sin(u*7+f.t*3+float64(k)*2.2))
			pts = append(pts, px, py)
		}
		f.line(false, pts, 2.2, 0x22C55E, 0.35+0.15*math.Sin(f.t*2+float64(k)))
		f.line(false, append([]float64(nil), pts...), 0.8, 0xBBF7D0, 0.6)
	}
	for i := 0; i < 6; i++ {
		px, py, e := f.fall(i, 6, 4, -1)
		s := 5 + 3*rnd(i, 6)
		f.shape(i%2 == 0, turn(shamrockRot, 0.5*math.Sin(f.t*1.3+rnd(i, 7)*6)), px, py, s, 0x16A34A, 0.85*e)
	}
	for i := 0; i < 6; i++ {
		g := 0.5 + 0.5*math.Sin(f.t*4+rnd(i, 3)*6.3)
		f.shape(true, shapeStar, f.x+rnd(i, 4)*f.w, f.y+rnd(i, 5)*f.h, 3.2, 0xFDE047, 0.75*g*g)
	}
}

// Fireworks: bursts over the name and sparks falling from them.
func (f *fxCtx) fireworks() {
	cols := []Color{0xF472B6, 0xFDE047, 0x60A5FA, 0x34D399, 0xC084FC, 0xFB923C}
	const period = 1.8
	for s := 0; s < 3; s++ {
		tt := f.t + float64(s)*period/3
		n := int(tt / period)
		u := (tt - float64(n)*period) / period // 0..1 through this burst
		cx := f.bx + 8 + (f.bw-16)*rnd(n*3+s, 1)
		cy := f.by + 4 + (f.bh*0.5)*rnd(n*3+s, 2)
		c := cols[(n+s)%len(cols)]
		r := (f.h * 0.9) * math.Sqrt(u)
		fade := 1 - u
		if u < 0.06 {
			f.dot(false, cx, cy, 2.5, 0xFFFFFF, 0.9)
		}
		for k := 0; k < 10; k++ {
			a := float64(k)*2*math.Pi/10 + rnd(n, 9)
			px := cx + r*math.Cos(a)
			py := cy + r*math.Sin(a) + 6*u*u // gravity
			f.line(false, []float64{cx + r*0.7*math.Cos(a), cy + r*0.7*math.Sin(a) + 6*u*u, px, py}, 1.1, c, 0.85*fade)
			f.dot(false, px, py, 1.1, Mix(c, 0xFFFFFF, 0.4), fade)
		}
	}
	for i := 0; i < 10; i++ {
		px, py, e := f.fall(i, 12, 1.5, 1)
		tw := 0.5 + 0.5*math.Sin(f.t*12+float64(i))
		f.dot(true, px, py, 0.8, 0xFDE68A, 0.8*e*tw)
	}
}

// Cosmic: a turning ring of energy, particles orbiting the name (passing
// behind and in front of it) and twinkling stars.
func (f *fxCtx) cosmic() {
	cx, cy := f.x+f.w/2, f.y+f.h/2
	rx, ry := f.w/2+4, f.h/2+2
	tilt := 0.18 * math.Sin(f.t*0.6)
	for i := 0; i < 12; i++ {
		g := 0.5 + 0.5*math.Sin(f.t*(2+rnd(i, 1)*3)+rnd(i, 2)*6.3)
		f.dot(false, f.bx+rnd(i, 3)*f.bw, f.by+rnd(i, 4)*f.bh, 0.6+0.5*rnd(i, 5), 0xE0E7FF, 0.7*g)
	}
	pt := func(a float64) (float64, float64) {
		x, y := rx*math.Cos(a), ry*math.Sin(a)
		return cx + x*math.Cos(tilt) - y*math.Sin(tilt), cy + x*math.Sin(tilt) + y*math.Cos(tilt)
	}
	// The ring: a bright arc chasing around a faint one.
	var ring, arc []float64
	for k := 0; k <= 40; k++ {
		a := float64(k) / 40 * 2 * math.Pi
		px, py := pt(a)
		ring = append(ring, px, py)
	}
	head := f.t * 1.6
	for k := 0; k <= 12; k++ {
		px, py := pt(head - float64(k)*0.09)
		arc = append(arc, px, py)
	}
	f.line(false, ring, 1, 0x818CF8, 0.35)
	f.line(false, arc, 2, 0xC4B5FD, 0.8)
	for i := 0; i < 5; i++ {
		a := f.t*(0.9+0.25*float64(i)) + float64(i)*1.26
		px, py := pt(a)
		front := math.Sin(a) > 0 // the near half of the orbit passes in front
		f.dot(front, px, py, 3, 0xA78BFA, 0.25)
		f.dot(front, px, py, 1.3, 0xFFFFFF, 0.95)
	}
}

// Overcharged: purple arcs crackling over the name and a lightning bolt
// now and then.
func (f *fxCtx) overcharged() {
	step := int(f.t / 0.11) // a new arc shape every 0.11 s
	for k := 0; k < 4; k++ {
		seed := step*7 + k*101
		if rnd(seed, 1) < 0.3 {
			continue // flicker: some frames have fewer arcs
		}
		ax := f.x + rnd(seed, 2)*f.w
		bx := ax + (rnd(seed, 3)-0.5)*f.w*0.8
		ay, by := f.y+rnd(seed, 4)*f.h, f.y+rnd(seed, 5)*f.h
		var pts []float64
		for s := 0; s <= 6; s++ {
			u := float64(s) / 6
			j := 0.0
			if s > 0 && s < 6 {
				j = (rnd(seed, 10+s) - 0.5) * f.h * 0.5
			}
			pts = append(pts, ax+(bx-ax)*u, ay+(by-ay)*u+j)
		}
		f.line(false, pts, 3.6, 0xA855F7, 0.5)
		f.line(true, append([]float64(nil), pts...), 1.2, 0xF5F3FF, 0.95)
	}
	n := int(f.t / 2.3)
	if u := f.t - float64(n)*2.3; u < 0.25 {
		bx := f.bx + 6 + (f.bw-12)*rnd(n, 7)
		f.dot(false, bx, f.y+f.h/2, f.h, 0xA855F7, 0.16*(1-u/0.25))
		f.shape(false, shapeBolt, bx, f.y+f.h/2, f.h*1.2, 0xC084FC, 0.95*(1-u/0.25))
	}
	for i := 0; i < 6; i++ { // charge sparks along the letters
		seed := step*13 + i
		if rnd(seed, 1) < 0.5 {
			f.dot(true, f.x+rnd(seed, 2)*f.w, f.y+rnd(seed, 3)*f.h, 1.1, 0xF5F3FF, 0.9)
		}
	}
}

// Autumn: leaves tumbling down and golden motes.
func (f *fxCtx) autumn() {
	cols := []Color{0xEA580C, 0xDC2626, 0xD97706, 0xCA8A04, 0xB45309}
	for i := 0; i < 9; i++ {
		px, py, e := f.fall(i, 7, 6, 1)
		s := 6 + 4*rnd(i, 6)
		f.shape(i%3 == 1, turn(leafRot, f.t*(1+rnd(i, 7)*1.5)*(1-2*float64(i%2))+rnd(i, 8)*6), px, py, s, cols[i%len(cols)], 0.9*e)
	}
	for i := 0; i < 9; i++ {
		px, py, e := f.fall(i+30, 3, 4, -1)
		g := 0.5 + 0.5*math.Sin(f.t*3+float64(i))
		f.dot(true, px, py, 0.8, 0xFCD34D, 0.7*e*g)
	}
}

// Valentine's: hearts floating up and a pink glow pulsing behind the name.
func (f *fxCtx) valentines() {
	p := 0.5 + 0.5*math.Sin(f.t*2.4)
	var glow []float64 // pink energy pulsing along the foot of the name
	for s := 0; s <= 16; s++ {
		u := float64(s) / 16
		glow = append(glow, f.x+f.w*u, f.y+f.h+1+0.8*math.Sin(u*9+f.t*2))
	}
	f.line(false, glow, 2.4, 0xEC4899, 0.25+0.3*p)
	f.line(false, append([]float64(nil), glow...), 0.9, 0xFBCFE8, 0.4+0.4*p)
	for i := 0; i < 5; i++ {
		g := 0.5 + 0.5*math.Sin(f.t*3.5+rnd(i, 3)*6.3)
		f.shape(true, shapeStar, f.x+rnd(i, 4)*f.w, f.y+rnd(i, 5)*f.h, 3.2, 0xFBCFE8, 0.8*g*g)
	}
	cols := []Color{0xF472B6, 0xEC4899, 0xFDA4AF, 0xE11D48}
	for i := 0; i < 7; i++ {
		px, py, e := f.fall(i, 6, 3, -1)
		beat := 1 + 0.12*math.Sin(f.t*6+float64(i))
		f.shape(i%3 == 0, shapeHeart, px, py, (5.5+3.5*rnd(i, 6))*beat, cols[i%len(cols)], 0.9*e)
	}
}

// Easter: pastel motes and painted eggs bouncing along the name's foot.
func (f *fxCtx) easter() {
	pastels := []Color{0xF9A8D4, 0xA5F3FC, 0xFDE68A, 0xC4B5FD, 0xBBF7D0}
	for i := 0; i < 12; i++ {
		px, py, e := f.fall(i, 4, 4, -1)
		f.dot(true, px, py, 0.9+0.6*rnd(i, 6), pastels[i%len(pastels)], 0.7*e)
	}
	n := 3
	for i := 0; i < n; i++ {
		s := f.h * 0.42
		u := math.Mod(f.t*0.12+float64(i)/float64(n), 1)
		ex := f.bx + 4 + (f.bw-8)*u
		hop := math.Abs(math.Sin(f.t*3.2 + float64(i)*1.7))
		ey := f.by + f.bh - s/2 - 1 - hop*f.h*0.35
		c := pastels[(i*2)%len(pastels)]
		f.shape(false, shapeEgg, ex, ey, s, c, 0.95)
		f.shape(false, shapeEggBand, ex, ey, s, Mix(c, 0x6944CC, 0.45), 0.9)
	}
}

// Summer: a sun's glow with turning rays, glints of light crossing the
// name and heat haze rising.
func (f *fxCtx) summer() {
	// The sun peeks over the top-right of the name.
	sx, sy := f.x+f.w-f.h*0.25, f.by+f.h*0.3
	p := 0.5 + 0.5*math.Sin(f.t*1.7)
	f.dot(false, sx, sy, f.h*0.62, 0xFDE047, 0.10+0.07*p)
	f.dot(false, sx, sy, f.h*0.24, 0xFACC15, 0.85)
	for k := 0; k < 8; k++ {
		a := f.t*0.5 + float64(k)*math.Pi/4
		r0, r1 := f.h*0.32, f.h*(0.46+0.07*math.Sin(f.t*3+float64(k)))
		f.line(false, []float64{sx + r0*math.Cos(a), sy + r0*math.Sin(a), sx + r1*math.Cos(a), sy + r1*math.Sin(a)}, 1.2, 0xFDE047, 0.7)
	}
	for i := 0; i < 3; i++ { // glints sliding across the letters
		u := math.Mod(f.t*0.35+float64(i)/3, 1)
		g := math.Sin(u * math.Pi)
		f.shape(true, shapeStar, f.x+f.w*u, f.y+f.h*(0.3+0.3*rnd(i, 1)), 4, 0xFFFBEB, 0.8*g*g)
	}
	for k := 0; k < 2; k++ { // heat haze rising off the letters
		var pts []float64
		rise := math.Mod(f.t*3+float64(k)*2, 5)
		base := f.y + f.h*0.15 - rise
		for s := 0; s <= 14; s++ {
			u := float64(s) / 14
			pts = append(pts, sx-f.h*1.6+f.h*1.2*u, base+0.8*math.Sin(u*10+f.t*5+float64(k)))
		}
		f.line(false, pts, 0.7, 0xFEF3C7, 0.55*math.Sin(rise/5*math.Pi))
	}
}

// logoOf: the theme to draw (settled by the overlay, else worked out now).
func logoOf(st UIState) string {
	if st.Logo != "" {
		return st.Logo
	}
	return ActiveLogo(st, time.Now())
}

// LogoSlot: a laid-out logo theme: its wordmark box, drawing box and where
// its shapes sit in the Header (NBack, the 3 wordmark outlines, NFront).
type LogoSlot struct {
	Theme                      string
	At, NBack, NFront          int
	X, Y, W, H, BX, BY, BW, BH float64
}

func (s *LogoSlot) fx(t float64) ([]Op, []Op) {
	return LogoFX(s.Theme, s.X, s.Y, s.W, s.H, t, s.BX, s.BY, s.BW, s.BH)
}

// Box: the area a logo frame can change (to repaint only that).
func (s *LogoSlot) Box() (x, y, w, h float64) { return s.BX - 2, s.BY - 2, s.BW + 4, s.BH + 4 }

// AnimateLogo moves a laid-out logo theme to time t: only its shapes are
// replaced (a frame costs a few dozen shapes, not a page layout: founder
// brief 2026-12-14, "lightweight"). False when the layout has no logo.
func AnimateLogo(L *Layout, t float64) bool {
	if L.Logo == nil {
		return false
	}
	s := *L.Logo // its own copy: a layout kept for a crossfade is untouched
	h := L.Header
	wm := func(i int) bool {
		return i >= 0 && i+2 < len(h) && h[i].Text == WordmarkAfk && h[i+1].Text == WordmarkEd
	}
	if !wm(s.At + s.NBack) {
		found := false // ops were added ahead of the logo: find it again
		for i := range h {
			if wm(i) && i-s.NBack >= 0 {
				s.At, found = i-s.NBack, true
				break
			}
		}
		if !found {
			return false
		}
	}
	if s.At+s.NBack+3+s.NFront > len(h) {
		return false
	}
	back, front := s.fx(t)
	out := make([]Op, 0, len(h)-s.NBack-s.NFront+len(back)+len(front))
	out = append(out, h[:s.At]...)
	out = append(out, back...)
	out = append(out, h[s.At+s.NBack:s.At+s.NBack+3]...) // the wordmark
	out = append(out, front...)
	out = append(out, h[s.At+s.NBack+3+s.NFront:]...)
	L.Header = out
	s.NBack, s.NFront = len(back), len(front)
	L.Logo = &s
	return true
}

// LogoFXAt draws a theme around a wordmark of any size: the theme is
// drawn at the header's size (h0 = 20 px tall) and scaled up, so its
// snow, sparks and leaves keep their proportions (the loading screen's
// 86 px wordmark: founder, 2026-12-14, "do the loading screens too").
func LogoFXAt(id string, x, y, w, h, t, bx, by, bw, bh float64) (back, front []Op) {
	const h0 = 20.0
	k := h / h0
	if k <= 0 {
		return nil, nil
	}
	b, f := LogoFX(id, 0, 0, w/k, h0, t, (bx-x)/k, (by-y)/k, bw/k, bh/k)
	return scaleFX(b, x, y, k), scaleFX(f, x, y, k)
}

// scaleFX: ops drawn around (0,0) moved to (x,y) and scaled by k.
func scaleFX(ops []Op, x, y, k float64) []Op {
	out := make([]Op, len(ops))
	for i, o := range ops {
		switch o.Kind {
		case OpStroke:
			pts := make([]float64, len(o.Pts))
			for j := range o.Pts {
				if j%2 == 0 {
					pts[j] = x + o.Pts[j]*k
				} else {
					pts[j] = y + o.Pts[j]*k
				}
			}
			o.Pts = pts
			o.X, o.Y = o.X*k, o.Y*k
			o.W *= k
		case OpPath:
			o.X, o.Y, o.W = x+o.X*k, y+o.Y*k, o.W*k
		default:
			o.X, o.Y, o.W, o.H, o.Radius = x+o.X*k, y+o.Y*k, o.W*k, o.H*k, o.Radius*k
		}
		out[i] = o
	}
	return out
}
