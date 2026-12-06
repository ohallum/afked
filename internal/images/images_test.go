package images

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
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
