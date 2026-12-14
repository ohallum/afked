package layout

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

// TestEscIsAStack (v0.71 P0.6): with Settings open, the 1st Esc closes
// Settings and the 2nd collapses; the same for the popover, the drawer,
// My Games, an expanded card and search text.
func TestEscIsAStack(t *testing.T) {
	press := func(st UIState, drawer bool) (UIState, bool, EscLayer) {
		l := EscStep(st, drawer)
		switch l {
		case EscSearch:
			if st.Query != "" {
				st.Query = ""
			} else {
				st.Page = ""
			}
		case EscMenu:
			st.ProfileOpen, st.PinOpen = false, false
		case EscReader:
			st.Reader = 0
		case EscExpanded:
			st.Expanded = map[int]bool{}
		case EscPopover:
			st.XPPanel = false
		case EscDrawer:
			drawer = false
		case EscPage:
			st.Page = ""
		case EscTab:
			st.Tab = 0
		}
		return st, drawer, l
	}
	cases := []struct {
		name    string
		st      UIState
		drawer  bool
		presses int
	}{
		{"settings", UIState{Page: PageSettings}, false, 1},
		{"my games", UIState{Page: PageGames}, false, 1},
		{"popover", UIState{XPPanel: true}, false, 1},
		{"drawer", UIState{}, true, 1},
		{"expanded card", UIState{Expanded: map[int]bool{2: true}}, false, 1},
		{"search text", UIState{Page: PageSearch, Query: "mage"}, false, 2},
		{"settings over a story", UIState{Page: PageSettings, Reader: 3, XPPanel: true}, true, 4},
		{"another tab", UIState{Tab: 3}, false, 1},
	}
	for _, c := range cases {
		st, d := c.st, c.drawer
		for i := 0; i < c.presses; i++ {
			var l EscLayer
			st, d, l = press(st, d)
			if l == EscCollapse || l == EscNone {
				t.Fatalf("%s: press %d collapsed early", c.name, i+1)
			}
		}
		// Back on the briefing's home: Esc does nothing (audit v0.86).
		if l := EscStep(st, d); l != EscNone {
			t.Errorf("%s: after %d presses got %v, want nothing", c.name, c.presses, l)
		}
	}
}

// I1 (v0.71 P0.6): Time to Play collapses in 650–750 ms.
func TestCollapseDuration(t *testing.T) {
	if ExitDur < 0.65 || ExitDur > 0.75 {
		t.Fatalf("collapse %v s", ExitDur)
	}
}

// TestTimeToPlayStaysPut (v0.71 P0.6): the Time to Play box is identical
// on every tab and page, at 1080p 100%, 1440p 150% and 4K 150%.
func TestTimeToPlayStaysPut(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	for _, screen := range []float64{1040, 1400 / 1.5, 2120 / 1.5} {
		maxH := SessionHeight(screen, 90, 16)
		if maxH < 560-1 && screen-32 >= 560 || maxH > 960 {
			t.Fatalf("session height %v for %v", maxH, screen)
		}
		var want *Hit
		for _, st := range []UIState{{Tab: 0}, {Tab: 1}, {Tab: 2}, {Tab: 3}, {Tab: 4}, {Tab: 5}, {Tab: 6}, {Page: PageSettings}, {Page: PageGames}} {
			st.FixedH = true
			L := Build(b, st, ApproxMeasurer{}, 760, maxH, now)
			var got *Hit
			for i := range L.Hits {
				if h := L.Hits[i]; h.Action == ActDismiss && !h.InContent {
					got = &L.Hits[i]
				}
			}
			if L.H != maxH {
				t.Errorf("screen %v %+v: height %v, want %v", screen, st.Tab, L.H, maxH)
			}
			if got == nil {
				continue // a page without Time to Play
			}
			if want == nil {
				want = got
				continue
			}
			if math.Abs(got.X-want.X) > 1 || math.Abs(got.Y-want.Y) > 1 || math.Abs(got.W-want.W) > 1 || math.Abs(got.H-want.H) > 1 {
				t.Errorf("screen %v tab %d page %q: Time to Play %v, want %v", screen, st.Tab, st.Page, *got, *want)
			}
		}
	}
}

// TestNoCopyTypos (v0.71 P0.6: a tooltip read "since you lest played").
func TestNoCopyTypos(t *testing.T) {
	files, _ := filepath.Glob("../*/*.go")
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, bad := range []string{"lest played", "since you lest", " teh ", "recieve", "seperate"} {
			if strings.Contains(string(b), bad) && !strings.HasSuffix(f, "esc_test.go") {
				t.Errorf("%s: %q", f, bad)
			}
		}
	}
}

// v0.71 P0.9: the privacy copy matches the sponsor setting (no "no ads"
// while sponsored picks exist).
func TestPrivacyCopyMatchesSponsorSetting(t *testing.T) {
	b, _ := os.ReadFile("about.go")
	if strings.Contains(strings.ToLower(string(b)), "no ads") || !strings.Contains(string(b), "Sponsored picks are always labeled") {
		t.Fatal("About copy must say sponsored picks are labeled and can be turned off")
	}
}
