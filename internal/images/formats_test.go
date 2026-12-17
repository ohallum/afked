package images

import (
	"bytes"
	"image"
	"image/color"
	"image/color/palette"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
)

// B136 founder lead (2026-12-16): BF6's Steam art is flat gray 1-channel
// JPEGs and a gray+alpha PNG. Every source format must come out as a tightly
// packed RGBA buffer of exactly w*h*4 bytes (what the overlay hands to
// GDI+), and flat placeholder art must not be stored as a logo.
func formatImages(w, h int, flat bool) map[string]image.Image {
	px := func(x, y int) uint8 {
		if flat {
			return 0x80
		}
		return uint8((x*7 + y*13) % 256)
	}
	gray := image.NewGray(image.Rect(0, 0, w, h))
	gray16 := image.NewGray16(image.Rect(0, 0, w, h))
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	rgba64 := image.NewRGBA64(image.Rect(0, 0, w, h))
	pal := image.NewPaletted(image.Rect(0, 0, w, h), palette.Plan9)
	sub := image.NewRGBA(image.Rect(0, 0, w+10, h+10))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := px(x, y)
			gray.SetGray(x, y, color.Gray{v})
			gray16.SetGray16(x, y, color.Gray16{uint16(v) << 8})
			nrgba.SetNRGBA(x, y, color.NRGBA{v, v, v, 200}) // gray+alpha PNGs decode to NRGBA
			rgba64.SetRGBA64(x, y, color.RGBA64{uint16(v) << 8, 0, 0xffff, 0xffff})
			pal.Set(x, y, color.Gray{v})
			sub.Set(x+5, y+5, color.RGBA{v, v, v, 255})
		}
	}
	return map[string]image.Image{
		"gray": gray, "gray16": gray16, "grayalpha": nrgba, "rgba64": rgba64,
		"paletted": pal, "rgba-subimage": sub.SubImage(image.Rect(5, 5, w+5, h+5)),
	}
}

func TestToRGBAEveryFormatIsPacked(t *testing.T) {
	for name, img := range formatImages(61, 37, false) {
		r := toRGBA(img)
		if r.Rect.Min != (image.Point{}) || r.Stride != 4*61 || len(r.Pix) != 61*37*4 {
			t.Errorf("%s: rect %v stride %d len %d, want packed 61x37", name, r.Rect, r.Stride, len(r.Pix))
		}
		s := Shrink(r, 30)
		if s.Stride != 4*s.Rect.Dx() || len(s.Pix) != s.Rect.Dx()*s.Rect.Dy()*4 {
			t.Errorf("%s: shrink not packed", name)
		}
	}
}

func TestStoreEveryEncodedFormatRoundTrips(t *testing.T) {
	c := New(t.TempDir())
	enc := map[string]func(image.Image) []byte{
		"jpeg": func(i image.Image) []byte { var b bytes.Buffer; jpeg.Encode(&b, i, nil); return b.Bytes() },
		"png":  func(i image.Image) []byte { var b bytes.Buffer; png.Encode(&b, i); return b.Bytes() },
	}
	for name, img := range formatImages(300, 140, false) {
		for en, f := range enc {
			url := "https://x/" + name + "." + en
			if err := c.Store(url, f(img)); err != nil {
				t.Fatalf("%s/%s: %v", name, en, err)
			}
			got, ok := c.Get(url)
			if !ok || got.Stride != 4*got.Rect.Dx() || len(got.Pix) != got.Rect.Dx()*got.Rect.Dy()*4 {
				t.Errorf("%s/%s: not a packed RGBA image after Get", name, en)
			}
		}
	}
}

func TestFlatPlaceholderArtIsNotStored(t *testing.T) {
	c := New(t.TempDir())
	for name, img := range formatImages(460, 215, true) {
		var b bytes.Buffer
		jpeg.Encode(&b, img, nil)
		url := "https://x/flat-" + name
		if err := c.Store(url, b.Bytes()); err == nil || c.Has(url) {
			t.Errorf("%s: flat placeholder stored as artwork", name)
		}
	}
}

// bf6Logo: Steam's Battlefield 6 logo.png as measured in the founder's
// browser (QA v0.94.4): 640x360, 99.9% RGB 74,74,74 opaque, the rest
// 70-80 with alpha 245-255 (a soft edge). The old range test passed it.
func bf6Logo() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 640, 360))
	for y := 0; y < 360; y++ {
		for x := 0; x < 640; x++ {
			c := color.NRGBA{74, 74, 74, 255}
			if y == 0 || y == 359 {
				c.A = 248 // 1,280 edge pixels
			}
			if x < 4 && y < 5 {
				c = color.NRGBA{70 + uint8(x+y), 73, 80, 245}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func TestFlatCatchesBF6sGrayLogo(t *testing.T) {
	if !Flat(toRGBA(bf6Logo())) {
		t.Fatal("BF6's gray Steam logo passed as artwork")
	}
	c := New(t.TempDir())
	var b bytes.Buffer
	png.Encode(&b, bf6Logo())
	if err := c.Store("https://cdn.akamai.steamstatic.com/steam/apps/2807960/logo.png", b.Bytes()); err == nil {
		t.Fatal("stored")
	}
}

// A real logo on a transparent background is not flat, even when the
// lettering covers only a few percent of it.
func TestFlatKeepsThinLogos(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 640, 200))
	for y := 90; y < 110; y++ {
		for x := 100; x < 540; x++ { // ~6.9% drawn
			img.SetNRGBA(x, y, color.NRGBA{240, 240, 240, 255})
		}
	}
	if Flat(toRGBA(img)) {
		t.Error("thin logo treated as a placeholder")
	}
	photo := formatImages(300, 140, false)["gray"]
	if Flat(toRGBA(photo)) {
		t.Error("gradient treated as a placeholder")
	}
}

// A placeholder cached by an older build is dropped when read.
func TestFlatCachedFileIsDroppedOnRead(t *testing.T) {
	dir := t.TempDir()
	c := New(dir)
	url := "https://cdn.akamai.steamstatic.com/steam/apps/2807960/logo.png"
	var b bytes.Buffer
	png.Encode(&b, bf6Logo())
	os.WriteFile(c.file(url), b.Bytes(), 0o644)
	if _, ok := c.Get(url); ok || c.Has(url) {
		t.Error("cached placeholder still served")
	}
}
