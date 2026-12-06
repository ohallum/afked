package images

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strings"
)

// SamplePrefix marks the fictional demo's images (generated, never fetched).
const SamplePrefix = "https://afked.ai/sample/img/"

// Sample draws an abstract, clearly synthetic picture for the fictional demo
// and design previews: a gradient sky, a horizon and glowing shapes.
func Sample(seed string, w, h int) []byte {
	var hsh uint32 = 2166136261
	for _, c := range seed {
		hsh = (hsh ^ uint32(c)) * 16777619
	}
	hue := float64(hsh%360) / 360
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(hsh%uint32(w)), float64(h)*0.38
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(y) / float64(h)
			r, g, b := hsv(hue+0.08*t, 0.55, 0.25+0.45*(1-t))
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / float64(w)
			glow := math.Max(0, 0.35-d) * 2.2
			if float64(y) > float64(h)*(0.68+0.06*math.Sin(float64(x)/37+float64(hsh%7))) {
				r, g, b = r*0.35, g*0.35, b*0.4 // hills
			}
			img.Set(x, y, color.RGBA{clamp8(r + glow), clamp8(g + glow*0.85), clamp8(b + glow*0.6), 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}

// SeedSamples stores sample images for every sample URL given.
func (c *Cache) SeedSamples(urls []string) {
	for _, u := range urls {
		if strings.HasPrefix(u, SamplePrefix) && !c.Has(u) {
			_ = c.Store(u, Sample(u, 640, 360))
		}
	}
}

func hsv(h, s, v float64) (float64, float64, float64) {
	h = math.Mod(h, 1) * 6
	i := math.Floor(h)
	f := h - i
	p, q, t := v*(1-s), v*(1-s*f), v*(1-s*(1-f))
	switch int(i) {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	}
	return v, p, q
}

func clamp8(f float64) uint8 {
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 255
	}
	return uint8(f * 255)
}
