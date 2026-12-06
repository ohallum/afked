package tray

import "testing"

func TestIconPixels(t *testing.T) {
	for _, want := range []struct{ ask, got int }{{16, 16}, {18, 16}, {24, 24}, {36, 32}, {96, 48}, {8, 16}} {
		px, s := IconPixels(want.ask)
		if s != want.got || len(px) != s*s*4 {
			t.Fatalf("IconPixels(%d) = size %d, %d bytes", want.ask, s, len(px))
		}
		opaque := 0
		for i := 3; i < len(px); i += 4 {
			if px[i] > 200 {
				opaque++
			}
		}
		if opaque < s*s/2 {
			t.Fatalf("icon %d looks empty", s)
		}
	}
}
