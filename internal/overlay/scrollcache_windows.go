package overlay

import (
	"hash/fnv"
	"image"
	"math"
	"time"

	"afked/internal/briefing"

	"afked/internal/layout"
	"afked/internal/winapi"
)

// contentCache: the page's scrolling content drawn once into a bitmap a
// few screens tall, so a scroll frame is a copy, not a redraw of every
// line of text (founder, 2026-12-15: "scrolling is still super choppy …
// only on pages with lots of text like WoW Forever Catch Up").
type contentCache struct {
	dc, bmp, old uintptr
	w, h         int32   // bitmap size, device pixels
	top          float64 // content y (DIPs) at the bitmap's first row
	rows         float64 // content height the bitmap holds (DIPs)
	key          uint64  // what was drawn (content, width, scale, images)
}

// cacheScreens: how many screens the cache holds (one above, one below):
// a few MB, not the whole page (memory target, B51).
const cacheScreens = 3

// paintContentCached draws the visible content from the cache, rebuilding
// it when the content changed or the view left it. false: not cached
// (no content, or a bitmap couldn't be made); the caller draws directly.
func (o *Overlay) paintContentCached(mem uintptr, g *winapi.Graphics, w, vy, vh int32) bool {
	S := o.scale
	if len(o.L.Content) == 0 || vh <= 0 || S <= 0 || o.fading {
		return false
	}
	contentH := o.L.MaxScroll + o.L.ViewH
	scroll := math.Max(0, math.Min(o.st.Scroll, o.L.MaxScroll))
	key := o.contentKey(w)
	c := &o.cache
	inside := scroll >= c.top && scroll+o.L.ViewH <= c.top+c.rows+0.5
	valid := c.dc != 0 && c.key == key && c.w == w && inside
	if !valid && !o.scrolling {
		return false // not scrolling: draw directly (a hover change mustn't redraw three screens)
	}
	if !valid {
		rows := math.Min(contentH, cacheScreens*o.L.ViewH)
		top := math.Max(0, math.Min(scroll-o.L.ViewH, contentH-rows))
		bh := int32(math.Ceil(rows * S))
		if bh <= 0 {
			return false
		}
		if c.dc == 0 || c.w != w || c.h != bh {
			o.freeCache()
			c.dc = winapi.CreateCompatibleDC(mem)
			c.bmp = winapi.CreateCompatibleBitmap(mem, w, bh)
			if c.dc == 0 || c.bmp == 0 {
				o.freeCache()
				return false
			}
			c.old = winapi.SelectObject(c.dc, c.bmp)
			c.w, c.h = w, bh
		}
		c.top, c.rows, c.key = top, rows, key
		winapi.SetBkTransparent(c.dc)
		cg := winapi.NewGraphics(c.dc)
		if cg == nil {
			o.freeCache()
			return false
		}
		cg.FillRect(0, 0, float64(w), float64(bh), o.panelColor())
		pt, pb := o.paintTop, o.paintBottom
		o.paintTop, o.paintBottom = 0, float64(bh) // only what the bitmap holds
		o.drawOps(c.dc, cg, nonFloat(o.L.Content), -top)
		o.paintTop, o.paintBottom = pt, pb
		cg.Close()
	}
	x0 := int32(0)
	if !o.dwmRound {
		x0 = 1 // the panel's own 1 px border stays as drawn
	}
	winapi.BitBltFrom(mem, x0, vy, w-2*x0, vh, c.dc, x0, int32(math.Round((scroll-c.top)*S)))
	if fl := floats(o.L.Content); len(fl) > 0 {
		o.drawOps(mem, g, fl, o.L.ViewY-o.st.Scroll) // hover cards, live
	}
	return true
}

func (o *Overlay) freeCache() {
	c := &o.cache
	if c.dc != 0 {
		if c.old != 0 {
			winapi.SelectObject(c.dc, c.old)
		}
		winapi.DeleteDC(c.dc)
	}
	if c.bmp != 0 {
		winapi.DeleteObject(c.bmp)
	}
	*c = contentCache{}
}

// panelColor: the background the content sits on.
func (o *Overlay) panelColor() uint32 {
	for _, op := range o.L.Panel {
		if op.Fill != 0 {
			return uint32(op.Fill)
		}
	}
	return uint32(layout.Theme.PanelBg)
}

// contentKey fingerprints what the cache would draw: every content op,
// the width, the scale, and which pictures have arrived.
func (o *Overlay) contentKey(w int32) uint64 {
	h := fnv.New64a()
	var b [8]byte
	f := func(v float64) {
		u := math.Float64bits(v)
		for i := 0; i < 8; i++ {
			b[i] = byte(u >> (8 * i))
		}
		h.Write(b[:])
	}
	f(float64(w))
	f(o.scale)
	f(float64(o.panelColor()))
	for _, op := range o.L.Content {
		if op.Float != 0 {
			continue
		}
		f(float64(op.Kind))
		f(op.X)
		f(op.Y)
		f(op.W)
		f(op.H)
		f(op.Radius)
		f(op.Alpha)
		f(float64(op.Fill))
		f(float64(op.Color))
		f(float64(op.Border))
		f(op.Font.Size)
		f(float64(op.Font.Weight))
		h.Write([]byte(op.Text))
		for _, p := range op.Pts {
			f(p)
		}
		if op.Kind == layout.OpImage && o.Images != nil && o.Images.Has(op.Text) {
			f(1) // a picture that arrived since is drawn
		}
	}
	return h.Sum64()
}

func nonFloat(ops []layout.Op) []layout.Op {
	out := make([]layout.Op, 0, len(ops))
	for _, op := range ops {
		if op.Float == 0 {
			out = append(out, op)
		}
	}
	return out
}

func floats(ops []layout.Op) []layout.Op {
	var out []layout.Op
	for _, op := range ops {
		if op.Float != 0 {
			out = append(out, op)
		}
	}
	return out
}

// ScrollBench paints a briefing frame by frame while scrolling down it,
// once drawing directly (the old way) and once from the content cache, and
// returns each frame's paint time (self-test; founder, 2026-12-15:
// "0 long tasks > 50 ms and 0 dropped frames").
func (o *Overlay) ScrollBench(b briefing.Briefing, st layout.UIState, width, height, scale float64, frames int) (direct, cached []time.Duration) {
	if o.m == nil {
		winapi.GdiplusInit()
		o.m = newMeasurer()
	}
	o.scale, o.m.scale = scale, scale
	if st.Expanded == nil {
		st.Expanded = map[int]bool{}
	}
	o.b, o.st = b, st
	o.L = layout.Build(b, st, o.m, width, height, time.Now())
	w, h := int32(math.Ceil(o.L.W*scale)), int32(math.Ceil(o.L.H*scale))
	o.size = [2]int32{w, h}
	screen := winapi.GetDC(0)
	defer winapi.ReleaseDC(0, screen)
	mem := winapi.CreateCompatibleDC(screen)
	bmp := winapi.CreateCompatibleBitmap(screen, w, h)
	old := winapi.SelectObject(mem, bmp)
	defer func() {
		winapi.SelectObject(mem, old)
		winapi.DeleteObject(bmp)
		winapi.DeleteDC(mem)
		o.freeCache()
		o.scrolling = false
	}()
	step := layout.WheelStep / 4 // a glide moves a quarter notch a frame
	run := func(useCache bool) []time.Duration {
		o.scrolling = useCache
		o.freeCache()
		var out []time.Duration
		for k := 0; k < frames; k++ {
			o.st.Scroll = math.Min(float64(k)*step, o.L.MaxScroll)
			t0 := time.Now()
			o.paintTo(mem, w, h)
			out = append(out, time.Since(t0))
		}
		return out
	}
	return run(false), run(true)
}

// DrawerBench slides the navigation drawer open frame by frame over a
// page, once the old way (a full page build and a direct draw per frame)
// and once the new way (the drawer over the page built once, the page
// drawn from the cached frame), and returns each frame's build+paint time,
// the new way's frames at the given drawer positions, and for each of
// those the pixels that differ from the same position drawn the old way
// (self-test; founder, 2026-12-19: "the sidebar slider is still choppy").
//
// Every frame is painted into a fresh DC, as WM_PAINT does (QA
// v0.94.9-RC1: white boxes behind the drawer labels mid-slide on the
// running app; this bench reused one DC that a full paint had already set
// to transparent text backgrounds, so its filmstrip looked clean).
func (o *Overlay) DrawerBench(b briefing.Briefing, st layout.UIState, width, height, scale float64, frames int, shots []float64) (old, fast []time.Duration, imgs []*image.RGBA, diffs []DrawerDiff) {
	if o.m == nil {
		winapi.GdiplusInit()
		o.m = newMeasurer()
	}
	o.scale, o.m.scale = scale, scale
	if st.Expanded == nil {
		st.Expanded = map[int]bool{}
	}
	o.b, o.st = b, st
	o.st.DrawerT = 0
	base := layout.Build(b, o.st, o.m, width, height, time.Now())
	o.L = base
	w, h := int32(math.Ceil(base.W*scale)), int32(math.Ceil(base.H*scale))
	o.size = [2]int32{w, h}
	screen := winapi.GetDC(0)
	defer winapi.ReleaseDC(0, screen)
	// paint: one frame the way WM_PAINT draws it, into a new DC; with grab
	// its pixels (BGRA) are returned.
	paint := func(grab bool) []byte {
		mem := winapi.CreateCompatibleDC(screen)
		bmp := winapi.CreateCompatibleBitmap(screen, w, h)
		old0 := winapi.SelectObject(mem, bmp)
		defer func() {
			winapi.SelectObject(mem, old0)
			winapi.DeleteObject(bmp)
			winapi.DeleteDC(mem)
		}()
		o.paintTo(mem, w, h)
		if grab {
			return winapi.BitmapPixels(mem, bmp, w, h)
		}
		return nil
	}
	warm := func() {
		mem := winapi.CreateCompatibleDC(screen)
		bmp := winapi.CreateCompatibleBitmap(screen, w, h)
		old0 := winapi.SelectObject(mem, bmp)
		o.warmDrawerFrame(mem, w, h) // as setDrawer does, before the slide's clock
		winapi.SelectObject(mem, old0)
		winapi.DeleteObject(bmp)
		winapi.DeleteDC(mem)
	}
	defer func() {
		o.freeCache()
		o.scrolling = false
		o.drawerBase = nil
		o.dframe.free()
	}()
	run := func(newWay bool) []time.Duration {
		o.scrolling = newWay
		o.freeCache()
		o.dframe.free()
		o.drawerBase = nil
		if newWay {
			o.drawerBase = &base
			warm()
		}
		var out []time.Duration
		for k := 1; k <= frames; k++ {
			o.st.DrawerT = float64(k) / float64(frames)
			t0 := time.Now()
			if newWay {
				o.L = layout.WithDrawer(base, b, o.st, o.m)
			} else {
				o.L = layout.Build(b, o.st, o.m, width, height, time.Now())
			}
			paint(false)
			out = append(out, time.Since(t0))
		}
		return out
	}
	old = run(false)
	fast = run(true)
	for _, d := range shots {
		o.st.DrawerT = d
		// The new way, from the cached page.
		o.scrolling = true
		o.drawerBase = &base
		warm()
		o.L = layout.WithDrawer(base, b, o.st, o.m)
		px := paint(true)
		// The same position drawn in full: what the frame must look like.
		o.drawerBase = nil
		o.dframe.free()
		o.scrolling = false
		o.freeCache()
		o.L = layout.Build(b, o.st, o.m, width, height, time.Now())
		ref := paint(true)
		img := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
		for i := 0; i+3 < len(px) && i+3 < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = px[i+2], px[i+1], px[i], 255
		}
		imgs = append(imgs, img)
		diffs = append(diffs, CompareDrawerFrames(px, ref, int(w), int(h)))
	}
	return old, fast, imgs, diffs
}
