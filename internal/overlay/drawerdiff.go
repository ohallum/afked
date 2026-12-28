package overlay

// DrawerDiff: how a slide frame drawn from the cached page differs from
// the same frame drawn in full (QA v0.94.9-RC1: solid white boxes behind
// every drawer label mid-slide).
type DrawerDiff struct {
	Pixels   int // pixels whose colour differs by more than diffTol on a channel
	Total    int
	WhiteRun int // pure-white horizontal runs of whiteRunLen+ pixels in the frame
	RefWhite int // the same in the full frame
}

const (
	diffTol     = 24
	whiteRunLen = 10
)

// OK: the cached frame looks like the full one (at most 0.5% of pixels off,
// a rounding allowance for the blended dim) and has no white run the full
// frame doesn't.
func (d DrawerDiff) OK() bool {
	return d.Total > 0 && d.Pixels*200 <= d.Total && d.WhiteRun <= d.RefWhite
}

// CompareDrawerFrames compares two w×h frames of 4-byte pixels (BGRA).
func CompareDrawerFrames(px, ref []byte, w, h int) DrawerDiff {
	d := DrawerDiff{Total: w * h}
	if len(px) < w*h*4 || len(ref) < w*h*4 {
		d.Pixels = d.Total
		return d
	}
	for i := 0; i < w*h*4; i += 4 {
		for c := 0; c < 3; c++ {
			a, b := int(px[i+c]), int(ref[i+c])
			if a-b > diffTol || b-a > diffTol {
				d.Pixels++
				break
			}
		}
	}
	d.WhiteRun, d.RefWhite = whiteRuns(px, w, h), whiteRuns(ref, w, h)
	return d
}

// whiteRuns counts horizontal runs of whiteRunLen or more #FFFFFF pixels:
// an opaque text background, never a glyph at the drawer's sizes.
func whiteRuns(px []byte, w, h int) int {
	n := 0
	for y := 0; y < h; y++ {
		run := 0
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if px[i] == 0xFF && px[i+1] == 0xFF && px[i+2] == 0xFF {
				run++
				if run == whiteRunLen {
					n++
				}
			} else {
				run = 0
			}
		}
	}
	return n
}
