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
	if !light.Light || luminance(light.Panel[0].Fill) < 0.85 {
		t.Fatalf("light panel should be light: %06X", uint32(light.Panel[0].Fill))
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
