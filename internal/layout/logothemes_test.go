package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/xp"
)

// TestSeasonalLogos (founder brief, 2026-12-14, calendar approved the same
// day): the date picks the theme; Automatic Seasonal is the default.
func TestSeasonalLogos(t *testing.T) {
	d := func(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 12, 0, 0, 0, time.Local) }
	for _, c := range []struct {
		t    time.Time
		want string
	}{
		{d(2027, 1, 1), LogoFireworks}, {d(2027, 1, 15), LogoFrostbite}, {d(2027, 2, 6), LogoOriginal},
		{d(2027, 2, 7), LogoValentines}, {d(2027, 2, 14), LogoValentines}, {d(2027, 3, 10), LogoLucky},
		{d(2027, 3, 17), LogoLucky}, {d(2027, 3, 28), LogoEaster}, {d(2027, 3, 14), LogoLucky}, {d(2027, 3, 18), LogoEaster}, // Easter 2027: Mar 28; Lucky keeps its week
		{d(2027, 3, 13), LogoLucky}, {d(2027, 3, 29), LogoOriginal}, {d(2026, 4, 5), LogoEaster}, // Easter 2026: Apr 5
		{d(2027, 6, 1), LogoSummer}, {d(2027, 7, 4), LogoFireworks}, {d(2027, 7, 5), LogoSummer},
		{d(2027, 9, 1), LogoAutumn}, {d(2027, 10, 20), LogoAutumn}, {d(2027, 10, 21), LogoHaunted},
		{d(2027, 10, 31), LogoHaunted}, {d(2027, 11, 15), LogoOriginal}, {d(2026, 12, 14), LogoChristmas},
		{d(2026, 12, 30), LogoChristmas}, {d(2026, 12, 31), LogoFireworks},
	} {
		if got := SeasonalLogo(c.t); got != c.want {
			t.Errorf("%s: %s, want %s", c.t.Format("Jan 2 2006"), got, c.want)
		}
	}
	// Default: seasonal, with XP on (nothing picked) or off.
	s := xp.New(catchNow)
	dec := d(2026, 12, 14)
	if ActiveLogo(UIState{XP: &s}, dec) != LogoChristmas || ActiveLogo(UIState{}, dec) != LogoChristmas {
		t.Fatal("Automatic Seasonal isn't the default")
	}
	// A manual pick is kept all year.
	if err := s.Equip(LogoCosmic); err != nil {
		t.Fatalf("free theme locked: %v", err)
	}
	if ActiveLogo(UIState{XP: &s}, dec) != LogoCosmic {
		t.Fatal("the player's pick was replaced by the season")
	}
	// AFKed Inferno stays the level 100 reward.
	if err := s.Equip(LogoInferno); err == nil {
		t.Fatal("AFKed Inferno equipped below level 100")
	}
}

// TestLogoThemesMove: every theme but the standard logo draws, moves from
// frame to frame and stays inside its box; the standard logo draws nothing
// extra.
func TestLogoThemesMove(t *testing.T) {
	for _, id := range []string{LogoChristmas, LogoFrostbite, LogoHaunted, LogoLucky, LogoFireworks, LogoCosmic, LogoOvercharged, LogoAutumn, LogoValentines, LogoEaster, LogoSummer, LogoInferno} {
		if !LogoAnimated(id) {
			t.Errorf("%s isn't animated", id)
		}
		sig := func(ft float64) (string, int) {
			b, f := LogoFX(id, 50, 18, 70, 20, ft, 44, 2, 82, 52)
			var sb strings.Builder
			for _, o := range append(b, f...) {
				sb.WriteString(o.Text)
				sb.WriteString(strings.Repeat("|", int(o.X*10)%7))
				if id != LogoInferno && (o.Kind == OpRoundRect || o.Kind == OpPath) {
					if cx, cy := o.X+o.W/2, o.Y+o.H/2; o.Kind == OpRoundRect && (cx < 43 || cx > 127 || cy < 1 || cy > 55) {
						t.Errorf("%s draws outside its box at %.0f,%.0f", id, cx, cy)
					}
				}
			}
			return sb.String(), len(b) + len(f)
		}
		a, n := sig(0.4)
		c, _ := sig(1.3)
		if n < 4 {
			t.Errorf("%s draws %d shapes", id, n)
		}
		if a == c {
			t.Errorf("%s doesn't move", id)
		}
		if n > 160 {
			t.Errorf("%s draws %d shapes a frame: too heavy", id, n)
		}
	}
	if b, f := LogoFX(LogoOriginal, 50, 18, 70, 20, 1, 44, 2, 82, 52); len(b)+len(f) != 0 || LogoAnimated(LogoOriginal) {
		t.Fatal("the standard logo changed")
	}
	// Spinning shapes come from a fixed set of outlines (the Windows
	// renderer caches outlines by their text).
	seen := map[string]bool{}
	for i := 0; i < 2000; i++ {
		b, f := LogoFX(LogoAutumn, 50, 18, 70, 20, float64(i)*0.083, 44, 2, 82, 52)
		for _, o := range append(b, f...) {
			if o.Kind == OpPath {
				seen[o.Text] = true
			}
		}
	}
	if len(seen) > 40 {
		t.Fatalf("Autumn made %d different outlines over 166 s", len(seen))
	}
}

// TestLogoOnSmallIconUntilStandby: the theme shows on the small icon while
// it's awake and never once Soft Landing starts ("powered by" unchanged).
func TestLogoOnSmallIconUntilStandby(t *testing.T) {
	b := briefing.Demo(catchNow)
	count := func(st UIState) int {
		L := Build(b, st, ApproxMeasurer{}, 420, 700, catchNow)
		n := 0
		for _, o := range L.Header {
			if o.Kind == OpRoundRect && o.Alpha > 0 || o.Kind == OpStroke && o.Alpha > 0 {
				n++
			}
		}
		return n
	}
	awake := count(UIState{Minimized: true, Logo: LogoChristmas, FireT: 1})
	plain := count(UIState{Minimized: true, Logo: LogoOriginal, FireT: 1})
	if awake <= plain {
		t.Fatalf("no theme on the awake small icon (%d vs %d)", awake, plain)
	}
	standby := Build(b, UIState{Minimized: true, Logo: LogoChristmas, FireT: 1, MiniLand: MiniLand{Logo: 1, Label: 1, Suffix: 1, Tools: 1}}, ApproxMeasurer{}, 420, 700, catchNow)
	plainSB := Build(b, UIState{Minimized: true, Logo: LogoOriginal, FireT: 1, MiniLand: MiniLand{Logo: 1, Label: 1, Suffix: 1, Tools: 1}}, ApproxMeasurer{}, 420, 700, catchNow)
	if standby.SVG(0) != plainSB.SVG(0) {
		t.Fatal("the theme changed Standby's powered by")
	}
}

// TestAnimateLogoMatchesBuild: a frame swaps only the logo's shapes and
// gives exactly what laying out the page at that moment gives (the
// lightweight path: founder brief 2026-12-14), in the window and on the
// small icon.
func TestAnimateLogoMatchesBuild(t *testing.T) {
	b := briefing.Demo(catchNow)
	for _, st := range []UIState{{Expanded: map[int]bool{}, Logo: LogoChristmas}, {Minimized: true, Logo: LogoFireworks}} {
		st.FireT = 0.4
		L := Build(b, st, ApproxMeasurer{}, 420, 900, catchNow)
		keep := L.SVG(0)
		for _, ft := range []float64{0.9, 1.7, 3.1} {
			if !AnimateLogo(&L, ft) {
				t.Fatal("no logo slot")
			}
			st.FireT = ft
			want := Build(b, st, ApproxMeasurer{}, 420, 900, catchNow)
			if L.SVG(0) != want.SVG(0) {
				t.Fatalf("minimized=%v t=%.1f: the frame differs from a full layout", st.Minimized, ft)
			}
		}
		if keep == L.SVG(0) {
			t.Fatal("the logo didn't move")
		}
	}
}

// BenchmarkLogoFrame: one animation frame (the logo's shapes only).
func BenchmarkLogoFrame(b *testing.B) {
	br := briefing.Demo(catchNow)
	L := Build(br, UIState{Expanded: map[int]bool{}, Logo: LogoChristmas}, ApproxMeasurer{}, 420, 900, catchNow)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AnimateLogo(&L, float64(i)*0.083)
	}
}

// TestLoadingScreenWearsTheme (founder, 2026-12-14: "can you do the
// loading screens too for the seasonal?"): the loading screen's wordmark
// wears the same theme, moving on the loading clock; the standard logo's
// loading screen is unchanged.
func TestLoadingScreenWearsTheme(t *testing.T) {
	b := LoadingFor(briefing.Demo(catchNow))
	svg := func(id string, at float64) string {
		return Build(b, UIState{Logo: id, AnimT: at}, ApproxMeasurer{}, 420, 520, catchNow).SVG(0)
	}
	plain := svg(LogoOriginal, 1.3)
	for _, id := range []string{LogoChristmas, LogoHaunted, LogoSummer} {
		a := svg(id, 1.3)
		if a == plain {
			t.Errorf("%s: the loading screen has no theme", id)
		}
		if a == svg(id, 1.9) {
			t.Errorf("%s: the loading theme doesn't move", id)
		}
	}
}
