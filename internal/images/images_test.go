package images

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func jpg(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	var b bytes.Buffer
	jpeg.Encode(&b, img, nil)
	return b.Bytes()
}

func TestPrefetchShrinksAndCaches(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/big.jpg":
			w.Write(jpg(1280, 720))
		case "/pixel.jpg":
			w.Write(jpg(1, 1))
		default:
			w.Write([]byte("RIFF....WEBP")) // undecodable
		}
	}))
	defer srv.Close()
	c := New(t.TempDir())
	n := c.Prefetch(context.Background(), []string{srv.URL + "/big.jpg", srv.URL + "/pixel.jpg", srv.URL + "/x.webp", srv.URL + "/big.jpg"})
	if n != 1 || !c.Has(srv.URL+"/big.jpg") || c.Has(srv.URL+"/pixel.jpg") || c.Has(srv.URL+"/x.webp") {
		t.Fatalf("n=%d", n)
	}
	img, ok := c.Get(srv.URL + "/big.jpg")
	if !ok || img.Bounds().Dx() != MaxW || img.Bounds().Dy() != 360 {
		t.Fatalf("shrunk to %v", img.Bounds())
	}
	before := hits.Load()
	c.Prefetch(context.Background(), []string{srv.URL + "/big.jpg", srv.URL + "/x.webp"})
	if hits.Load() != before {
		t.Fatal("cached and failed images are not refetched")
	}
}

// Blizzard talent icons are kept no longer than 30 days (terms 2.18).
func TestBlizzardIconsExpire(t *testing.T) {
	now := time.Now()
	u := "https://render.worldofwarcraft.com/us/icons/56/spell_frost_frostbolt02.jpg"
	if expired(u, now.Add(-29*24*time.Hour), now) || !expired(u, now.Add(-31*24*time.Hour), now) {
		t.Fatal("30-day limit")
	}
	if expired("https://cdn.cloudflare.steamstatic.com/x.jpg", now.Add(-365*24*time.Hour), now) {
		t.Fatal("other images keep the size-based pruning")
	}
	dir := t.TempDir()
	c := New(dir)
	os.WriteFile(c.file(u), []byte("x"), 0o644)
	old := now.Add(-40 * 24 * time.Hour)
	os.Chtimes(c.file(u), old, old)
	if c.Has(u) {
		t.Fatal("a stale icon isn't served")
	}
	if _, err := os.Stat(c.file(u)); err == nil {
		t.Fatal("a stale icon is deleted")
	}
}
