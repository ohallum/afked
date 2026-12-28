package overlay

import "testing"

// darkFrame: a w×h dark frame (BGRA).
func darkFrame(w, h int) []byte {
	px := make([]byte, w*h*4)
	for i := 0; i < len(px); i += 4 {
		px[i], px[i+1], px[i+2], px[i+3] = 0x20, 0x18, 0x18, 0xFF
	}
	return px
}

// QA v0.94.9-RC1: every drawer label sat in a solid white box mid-slide.
// The self-test's frame check must fail such a frame and pass a clean one.
func TestDrawerFrameCheckCatchesWhiteBoxes(t *testing.T) {
	w, h := 200, 100
	ref := darkFrame(w, h)
	same := darkFrame(w, h)
	if d := CompareDrawerFrames(same, ref, w, h); !d.OK() {
		t.Fatalf("identical frames failed: %+v", d)
	}
	box := darkFrame(w, h)
	for y := 20; y < 34; y++ { // a label's box, 60×14 px
		for x := 10; x < 70; x++ {
			i := (y*w + x) * 4
			box[i], box[i+1], box[i+2] = 0xFF, 0xFF, 0xFF
		}
	}
	d := CompareDrawerFrames(box, ref, w, h)
	if d.OK() || d.WhiteRun == 0 {
		t.Fatalf("a white label box passed: %+v", d)
	}
	// A frame that is merely dimmer by rounding passes.
	dim := darkFrame(w, h)
	for i := 0; i < len(dim); i += 4 {
		dim[i]--
	}
	if d := CompareDrawerFrames(dim, ref, w, h); !d.OK() {
		t.Fatalf("a rounding difference failed: %+v", d)
	}
}
