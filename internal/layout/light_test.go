package layout

import (
	"testing"

	"afked/internal/briefing"
)

// TestLightModeOptIn: dark is the default; light maps every colour and
// keeps text readable on light surfaces and on buttons.
func TestLightModeOptIn(t *testing.T) {
	b := briefing.Demo(catchNow)
	dark := Build(b, UIState{}, ApproxMeasurer{}, 760, 1600, catchNow)
	if dark.Light || dark.Panel[0].Fill != Theme.PanelBg {
		t.Fatal("dark must stay the default")
	}
	light := Build(b, UIState{Light: true}, ApproxMeasurer{}, 760, 1600, catchNow)
	// Light, but not glaring (founder, 2026-12-11: "light mode is still too
	// bright, give it more contrast behind"): a soft grey behind, and the
	// cards clearly lighter than it.
	if pl := luminance(light.Panel[0].Fill); !light.Light || pl < 0.6 || pl > 0.8 {
		t.Fatalf("light panel should be a soft light grey: %06X (luminance %.2f)", uint32(light.Panel[0].Fill), pl)
	}
	if card := lightColor(Theme.CardBg); (luminance(card)+0.05)/(luminance(light.Panel[0].Fill)+0.05) < 1.25 {
		t.Fatalf("cards %06X must stand out from the background %06X", uint32(card), uint32(light.Panel[0].Fill))
	}
	// Same layout, only colours change.
	if len(light.Content) != len(dark.Content) || light.ContentH != dark.ContentH {
		t.Fatal("light mode must not change the layout")
	}
	contrast := func(a, b Color) float64 {
		la, lb := luminance(a)+0.05, luminance(b)+0.05
		if la < lb {
			la, lb = lb, la
		}
		return la / lb
	}
	// Body text on the panel: WCAG AA (4.5:1).
	if c := contrast(lightColor(Theme.Text), light.Panel[0].Fill); c < 4.5 {
		t.Fatalf("text contrast %.1f", c)
	}
	if c := contrast(lightColor(Theme.Text2), light.Panel[0].Fill); c < 4.5 {
		t.Fatalf("secondary text contrast %.1f", c)
	}
	// Time to Play keeps white text on its purple button.
	found := false
	for _, op := range light.Footer {
		if op.Kind == OpText && op.Text == "Time to Play" {
			found = true
			if op.Color != 0xFFFFFF {
				t.Fatalf("Time to Play text should stay white, got %06X", uint32(op.Color))
			}
		}
	}
	if !found {
		t.Fatal("no Time to Play")
	}
}

// TestLightPanelEverywhere (founder, 2026-12-10: "light mode not working -
// still showing dark background"): the Windows renderer paints the window
// background from the layout's panel fill, so in light mode every page's
// panel must be light.
func TestLightPanelEverywhere(t *testing.T) {
	b := briefing.Demo(now)
	lum := func(c Color) float64 {
		r, g, bl := float64((c>>16)&0xFF), float64((c>>8)&0xFF), float64(c&0xFF)
		return 0.2126*r + 0.7152*g + 0.0722*bl
	}
	loading := b
	loading.State = briefing.StateLoading
	for name, st := range map[string]UIState{
		"catch up": {}, "watch": {Tab: TabWatch}, "toolkit": {Tab: TabToolkit}, "settings": {Page: PageSettings},
		"games": {Page: PageGames}, "discover": {Page: PageDiscover}, "about": {Page: PageAbout}, "feedback": {Page: PageFeedback},
	} {
		st.Light = true
		L := Build(b, st, ApproxMeasurer{}, 760, 900, now)
		if len(L.Panel) == 0 || lum(L.Panel[0].Fill) < 200 {
			t.Errorf("%s: light-mode panel is dark", name)
		}
	}
	L := Build(loading, UIState{Light: true}, ApproxMeasurer{}, 760, 700, now)
	if len(L.Panel) == 0 || lum(L.Panel[0].Fill) < 200 {
		t.Error("loading screen: light-mode panel is dark")
	}
}
