package tray

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

// The working app icon (brand/icons/app, a candidate per Brand Identity
// Amendment v1.1 §7), copied here by scripts/brand/build_brand.py.
//
//go:embed icons/*.png
var iconFS embed.FS

var iconSizes = []int{16, 20, 24, 32, 40, 48}

// IconPixels returns straight-alpha RGBA pixels of the app icon at the
// closest available size to n (n×n).
func IconPixels(n int) ([]byte, int) {
	best := iconSizes[0]
	for _, s := range iconSizes {
		if s <= n {
			best = s
		}
	}
	b, err := iconFS.ReadFile(fmt.Sprintf("icons/afked-%d.png", best))
	if err != nil {
		return nil, 0
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, 0
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, best, best))
	draw.Draw(nrgba, nrgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return nrgba.Pix, best
}
