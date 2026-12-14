package layout

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

// Soft Landing (approved 09E at 0.4x, founder 2026-12-11): handoff timing
// table and acceptance criteria 6 and 8 at the layout level.

func TestSoftLandingTimingTable(t *testing.T) {
	if LandEase(0) != 0 || LandEase(1) != 1 {
		t.Fatal("ease endpoints")
	}
	prev := 0.0
	for i := 1; i <= 100; i++ {
		v := LandEase(float64(i) / 100)
		if v < prev-1e-9 {
			t.Fatalf("ease not monotonic at %d", i)
		}
		prev = v
	}
	// cubic-bezier(.12,.8,.15,1) front-loads the motion: past 85% by mid-time.
	if v := LandEase(0.5); v < 0.85 || v > 0.99 {
		t.Fatalf("ease(0.5) = %v", v)
	}
	if !LandAt(0).Zero() {
		t.Fatal("t=0 must be the full controls")
	}
	if !LandAt(LandTotalMs).Standby() || LandAt(LandTotalMs-1).Standby() {
		t.Fatal("settles at exactly 1625 ms")
	}
	at := func(ms float64) MiniLand { return LandAt(ms) }
	if at(519.9).Tools >= 1 || at(520).Tools != 1 {
		t.Fatal("icons and badge: 0–520 ms")
	}
	if at(81.25).Logo != 0 || at(81.3).Logo <= 0 || at(1494.9).Logo >= 1 || at(1495).Logo != 1 {
		t.Fatal("logo: 81.25–1495 ms")
	}
	if at(650).Label != 0 || at(651).Label <= 0 || at(1625).Label != 1 {
		t.Fatal("label: 650–1625 ms")
	}
	if at(926.25).Suffix != 0 || at(927).Suffix <= 0 || at(1495).Suffix != 1 {
		t.Fatal("suffix: 926.25–1495 ms")
	}
}

func landBriefing() briefing.Briefing {
	return briefing.Demo(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
}

func logoOp(L Layout) Op {
	for _, o := range L.Header {
		if o.Kind == OpPath && o.Text == WordmarkAfk {
			return o
		}
	}
	return Op{}
}

// TestSoftLandingContainerAndMotion: same size every frame, everything
// drawn inside it, the wordmark glides without a jump, and the final
// lockup is centred with "powered by … ai" and no hidden controls.
func TestSoftLandingContainerAndMotion(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := landBriefing()
	for _, st := range []UIState{
		{Minimized: true, MiniSeen: b.NewsCount()},
		{Minimized: true, HasDiscord: true, MiniSeen: 0}, // with the count badge
	} {
		full := Build(b, st, ApproxMeasurer{}, 760, 900, now)
		prevX, prevW := logoOp(full).X, logoOp(full).W
		// The curve starts at 0.8/0.12 ≈ 6.7× linear speed: a frame's step
		// can't exceed that share of the glide (plus rounding).
		st.MiniLand = LandAt(LandTotalMs)
		dist := logoOp(Build(b, st, ApproxMeasurer{}, 760, 900, now)).X - prevX
		maxStep := dist*(0.8/0.12)*(1000.0/60)/1413.75*1.05 + 0.5
		for ms := 0.0; ms <= LandTotalMs+16; ms += 1000.0 / 60 {
			st.MiniLand = LandAt(ms)
			L := Build(b, st, ApproxMeasurer{}, 760, 900, now)
			if L.W != full.W || L.H != full.H {
				t.Fatalf("%v ms: container %vx%v, want %vx%v", ms, L.W, L.H, full.W, full.H)
			}
			for _, o := range L.Header {
				if o.Kind == OpRoundRect || o.Kind == OpText {
					if o.X < 0 || o.Y < 0 || o.X+o.W > L.W+0.5 || o.Y+o.H > L.H+0.5 {
						t.Fatalf("%v ms: %v drawn outside the icon: %+v", ms, o.Kind, o)
					}
				}
			}
			lg := logoOp(L)
			if lg.X < prevX-0.01 || lg.X-prevX > maxStep || lg.W > prevW+1e-9 {
				t.Fatalf("%v ms: wordmark jumped (x %v→%v, scale %v→%v)", ms, prevX, lg.X, prevW, lg.W)
			}
			prevX, prevW = lg.X, lg.W
		}
		st.MiniLand = LandAt(LandTotalMs)
		L := Build(b, st, ApproxMeasurer{}, 760, 900, now)
		txt := fmt.Sprint(L.Header)
		if !strings.Contains(txt, "powered by") || !strings.Contains(txt, " ai ") && !strings.Contains(txt, "{ai") && !strings.Contains(txt, "ai ") {
			t.Fatal("standby shows powered by … ai")
		}
		for _, o := range L.Header {
			if o.Kind == OpText && o.Text == fmt.Sprint(UnreadCount(b)) {
				t.Fatal("the badge fades away with the controls")
			}
		}
		// Centred: equal space either side of "powered by … ai".
		m := ApproxMeasurer{}
		pw, aiW := m.Width("powered by", FontSmall), m.Width("ai", FontSmallB)
		ww := WordmarkWidth * 13 / (WordmarkBottom - WordmarkTop)
		left := 0.0
		for _, o := range L.Header {
			if o.Kind == OpText && o.Text == "powered by" {
				left = o.X
			}
		}
		right := L.W - (left + pw + 6 + ww + aiW)
		if math.Abs(left-right) > 1 {
			t.Fatalf("lockup off-centre: %v left, %v right", left, right)
		}
		if len(L.Hits) != 1 || L.Hits[0].Action != ActMinimize || L.Hits[0].W != L.W {
			t.Fatalf("standby: only the whole icon (open AFKed) is clickable, got %+v", L.Hits)
		}
	}
}

// TestSoftLandingHitsAndWake: controls stay clickable while they're still
// showing (a click on Discord right after waking works: founder,
// 2026-12-11), hidden ones are not; a wake starts from the current pose;
// a teaser always shows awake.
func TestSoftLandingHitsAndWake(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := landBriefing()
	st := UIState{Minimized: true, HasDiscord: true, MiniSeen: b.NewsCount()}
	has := func(L Layout, a Action) bool {
		for _, h := range L.Hits {
			if h.Action == a {
				return true
			}
		}
		return false
	}
	st.MiniLand = LandAt(300) // icons half gone
	if !has(Build(b, st, ApproxMeasurer{}, 760, 900, now), ActOpenDiscord) {
		t.Fatal("visible Discord button must stay clickable")
	}
	st.MiniLand = LandAt(LandTotalMs)
	if has(Build(b, st, ApproxMeasurer{}, 760, 900, now), ActOpenDiscord) {
		t.Fatal("hidden Discord button must not be clickable")
	}
	// Waking reverses from the current pose: its first frame is that pose.
	mid := LandAt(800)
	if mid.Lerp(MiniLand{}, WakeEase(0)) != mid || !mid.Lerp(MiniLand{}, WakeEase(1)).Zero() {
		t.Fatal("wake must start where the landing was and end fully awake")
	}
	st.MiniLand = mid
	st.Teaser = 1
	L := Build(b, st, ApproxMeasurer{}, 760, 900, now)
	if L.H != MiniH+TeaserH || strings.Contains(fmt.Sprint(L.Header), "powered by") {
		t.Fatal("a teaser shows the icon awake")
	}
}

// Founder (2026-12-11): "refresh button on logo above catch up is
// refreshing in areas that aren't on the logo". The game logo's (or name's)
// click area is exactly what's drawn.
func TestGameLogoHitIsTheLogo(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := landBriefing()
	b.Logo = "https://example.com/logo.png"
	st := UIState{Expanded: map[int]bool{},
		HasImage:  func(u string) bool { return u == b.Logo },
		ImageSize: func(u string) (int, int, bool) { return 400, 100, u == b.Logo }}
	L := Build(b, st, ApproxMeasurer{}, 760, 900, now)
	var h Hit
	for _, x := range L.Hits {
		if x.Action == ActRefresh && x.Index == 1 && x.InContent == false && x.Y > 40 {
			h = x
		}
		if x.Action == ActRefresh && x.Index == 1 && x.InContent {
			h = x
		}
	}
	if h.W == 0 {
		t.Fatal("no logo refresh area")
	}
	// 400×100 fitted into at most 260×58 (or 44 high when narrow): never
	// wider than the drawn logo.
	if h.W > 232+0.5 || math.Abs(h.W/h.H-4) > 0.01 {
		t.Fatalf("logo hit %vx%v, want the drawn 4:1 logo", h.W, h.H)
	}
	if got, ok := L.HitTest(h.X+h.W+20, h.Y+h.H/2, 0); ok && got.Action == ActRefresh && got.Index == 1 {
		t.Fatal("right of the logo must not refresh")
	}
	if got, ok := L.HitTest(h.X+5, h.Y+h.H+6, 0); ok && got.Action == ActRefresh && got.Index == 1 {
		t.Fatal("below the logo must not refresh")
	}
	// No logo: the name's own width.
	b.Logo = ""
	L = Build(b, UIState{Expanded: map[int]bool{}}, ApproxMeasurer{}, 760, 900, now)
	for _, x := range L.Hits {
		if x.Action == ActRefresh && x.Index == 1 && x.W > 300 && x.Y > 40 {
			t.Fatalf("name hit %v wide, wider than the name", x.W)
		}
	}
}

// Founder (2026-12-11): the small icon's corners are softly squared, not a
// full pill, in every state.
func TestMiniIconCorners(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := landBriefing()
	for _, st := range []UIState{{Minimized: true}, {Minimized: true, MiniLand: LandAt(LandTotalMs)}, {Minimized: true, Teaser: 1}, {Minimized: true, Hover: HoverKey{Action: ActMinimize, Index: 1}}} {
		L := Build(b, st, ApproxMeasurer{}, 760, 900, now)
		if r := L.Panel[0].Radius; r != MiniRadius || r >= MiniH/2 {
			t.Fatalf("corner radius %v, want %v", r, MiniRadius)
		}
	}
}

// Founder (2026-12-11): "when I click the minimized update number of how
// many notifications, it should also maximize the app and take me into
// it". The count is its own button (opens on what's new), ahead of the
// icon's general "open" area.
func TestMiniCountOpensWhatsNew(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := landBriefing()
	if b.NewsCount() == 0 {
		t.Skip("demo has nothing new")
	}
	L := Build(b, UIState{Minimized: true, HasDiscord: true}, ApproxMeasurer{}, 760, 900, now)
	var badge Hit
	for _, h := range L.Hits {
		if h.Action == ActMinimize && h.Index == 2 {
			badge = h
		}
	}
	if badge.W == 0 {
		t.Fatal("the count must be a button")
	}
	if got, ok := L.HitTest(badge.X+badge.W/2, MiniH/2, 0); !ok || got.Index != 2 {
		t.Fatalf("clicking the count hits %+v", got)
	}
	nothing := b
	nothing.Stories, nothing.LatestPatch = nil, nil
	for _, h := range Build(nothing, UIState{Minimized: true}, ApproxMeasurer{}, 760, 900, now).Hits {
		if h.Action == ActMinimize && h.Index == 2 && UnreadCount(nothing) == 0 {
			t.Fatal("no count, no count button")
		}
	}
}

// TestMiniCountIsUnread (founder, 2026-12-14: "the totals for
// notifications on the minimize arent adding up to totals in that game"):
// the small icon counts unread stories, as the header does; read stories
// lose their NEW chip.
func TestMiniCountIsUnread(t *testing.T) {
	b := briefing.Demo(catchNow)
	b.Viewed = map[string]bool{}
	for _, id := range briefing.ViewIDs(b.Stories[0]) {
		b.Viewed[id] = true
	}
	want := UnreadCount(b)
	if want >= b.NewsCount() {
		t.Fatalf("demo: unread %d, all %d", want, b.NewsCount())
	}
	L := Build(b, UIState{Minimized: true}, ApproxMeasurer{}, 760, 900, catchNow)
	if !strings.Contains(allText(L), "\n"+fmt.Sprint(want)+"\n") && !hasOpText(L, fmt.Sprint(want)) {
		t.Fatalf("icon count isn't the unread %d: %q", want, allText(L))
	}
}

func hasOpText(L Layout, s string) bool {
	for _, op := range append(append([]Op{}, L.Header...), L.Content...) {
		if op.Text == s {
			return true
		}
	}
	return false
}
