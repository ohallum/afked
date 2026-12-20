package overlay

import (
	"afked/internal/winapi"
)

// drawerFrame: while the navigation drawer slides, everything under it (the
// panel, header, content, footer, drawn once at the slide's start into a
// bitmap) is copied, the dim is blended over it, and only the drawer is
// drawn (founder, 2026-12-19: "the sidebar slider is still choppy when it
// slides out"; self-test: a full frame took ~42 ms, ~16 ms with the page
// cached, so the rest of the page is cached too).
type drawerFrame struct {
	dc, bmp, old    uintptr // the page under the drawer
	bdc, bbmp, bold uintptr // a black layer for the dim
	w, h            int32
}

func (f *drawerFrame) free() {
	if f.dc != 0 {
		winapi.SelectObject(f.dc, f.old)
		winapi.DeleteObject(f.bmp)
		winapi.DeleteDC(f.dc)
	}
	if f.bdc != 0 {
		winapi.SelectObject(f.bdc, f.bold)
		winapi.DeleteObject(f.bbmp)
		winapi.DeleteDC(f.bdc)
	}
	*f = drawerFrame{}
}

// paintDrawerFrame paints a slide frame from the cached page; false when it
// can't (not sliding, or the bitmaps couldn't be made), and the caller
// draws the frame in full.
func (o *Overlay) paintDrawerFrame(mem uintptr, w, h int32) bool {
	if o.drawerBase == nil || o.inDrawerFrame {
		return false
	}
	if !o.warmDrawerFrame(mem, w, h) {
		return false
	}
	f := &o.dframe
	n := len(o.drawerBase.Top)
	if len(o.L.Top) <= n {
		return false
	}
	drawer := o.L.Top[n:]
	// Only a frame WithDrawer made (the page's ops, then the dim, a
	// full-panel black at 0.45×t, then the drawer); a hover rebuild mid-slide
	// is drawn in full.
	d := drawer[0]
	if d.Fill != 0 || d.Alpha <= 0 || d.X != 0 || d.Y != 0 || d.W != o.L.W || o.L.W != o.drawerBase.W || o.L.H != o.drawerBase.H {
		return false
	}
	winapi.BitBlt(mem, 0, 0, w, h, f.dc)
	winapi.AlphaBlend(mem, w, h, f.bdc, uint8(d.Alpha*255))
	drawer = drawer[1:]
	g := winapi.NewGraphics(mem)
	if g == nil {
		return false
	}
	defer g.Close()
	o.drawOps(mem, g, drawer, 0)
	return true
}

// warmDrawerFrame draws the page under the drawer into the frame bitmap if
// it isn't there yet. setDrawer calls it before the slide's clock starts,
// so the first frame isn't the slow one (self-test: 21 ms to fill, 4.4 ms
// a frame after).
func (o *Overlay) warmDrawerFrame(mem uintptr, w, h int32) bool {
	if o.drawerBase == nil {
		return false
	}
	f := &o.dframe
	if f.dc != 0 && f.w == w && f.h == h {
		return true
	}
	f.free()
	f.dc = winapi.CreateCompatibleDC(mem)
	f.bmp = winapi.CreateCompatibleBitmap(mem, w, h)
	f.bdc = winapi.CreateCompatibleDC(mem)
	f.bbmp = winapi.CreateCompatibleBitmap(mem, w, h)
	if f.dc == 0 || f.bmp == 0 || f.bdc == 0 || f.bbmp == 0 {
		f.free()
		return false
	}
	f.old = winapi.SelectObject(f.dc, f.bmp)
	f.bold = winapi.SelectObject(f.bdc, f.bbmp)
	f.w, f.h = w, h
	if g := winapi.NewGraphics(f.bdc); g != nil {
		g.FillRect(0, 0, float64(w), float64(h), 0xFF000000)
		g.Close()
	}
	cur := o.L
	o.L = *o.drawerBase
	o.inDrawerFrame = true
	o.paintTo(f.dc, w, h)
	o.inDrawerFrame = false
	o.L = cur
	return true
}
