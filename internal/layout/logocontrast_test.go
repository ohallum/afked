package layout

import (
	"image"
	"image/color"
	"testing"

	"afked/internal/briefing"
	"afked/internal/images"
)

// QA v0.95.2-RC8: Counter-Strike 2's dark gray wordmark sat on the dark
// header at about 2.9:1, barely readable, after the fade had settled. A
// dark logo gets a light plate behind it (the logo itself unaltered, as
// brand rules require); readable logos (Apex 16:1, Dota 2 8.9:1, Call of
// Duty 9.9:1, Overwatch 2 3.4:1) get none.
func TestDarkLogosGetALightPlate(t *testing.T) {
	logo := func(c color.RGBA) *image.RGBA {
		m := image.NewRGBA(image.Rect(0, 0, 320, 120))
		for y := 30; y < 90; y++ {
			for x := 10; x < 300; x++ {
				m.SetRGBA(x, y, c)
			}
		}
		return m
	}
	cases := map[string]struct {
		img   *image.RGBA
		plate bool
	}{
		"cs2-like dark gray": {logo(color.RGBA{58, 60, 64, 255}), true},
		"apex-like white":    {logo(color.RGBA{255, 255, 255, 255}), false},
		"dota-like red":      {logo(color.RGBA{210, 60, 40, 255}), false},
		"ow2-like orange":    {logo(color.RGBA{240, 150, 40, 255}), false},
		"cod-like light":     {logo(color.RGBA{220, 220, 220, 255}), false},
	}
	for name, c := range cases {
		l, ok := images.VisibleLuma(c.img)
		if !ok {
			t.Fatalf("%s: no luma", name)
		}
		b := briefing.Demo(now)
		b.Logo = "https://example.com/" + name + ".png"
		st := UIState{
			HasImage:  func(u string) bool { return u == b.Logo },
			ImageSize: func(string) (int, int, bool) { return 320, 120, true },
			ImageLuma: func(string) (float64, bool) { return l, true },
		}
		L := Build(b, st, ApproxMeasurer{}, 560, 900, now)
		var img *Op
		plate := false
		for i, op := range L.Header {
			if op.Kind == OpImage && op.Text == b.Logo {
				img = &L.Header[i]
				if i > 0 {
					p := L.Header[i-1]
					plate = p.Kind == OpRoundRect && p.Fill == Theme.Text && p.Alpha > 0.5
				}
			}
		}
		if img == nil {
			t.Fatalf("%s: logo not drawn", name)
		}
		if plate != c.plate {
			t.Errorf("%s (contrast %.1f:1): plate=%v, want %v", name, LogoContrast(l), plate, c.plate)
		}
	}
}
