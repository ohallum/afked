package images

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func ico32(w int) []byte {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	le(uint16(0))
	le(uint16(1))
	le(uint16(1))
	bmp := 40 + w*w*4 + w*w/8
	b.Write([]byte{byte(w), byte(w), 0, 0})
	le(uint16(1))
	le(uint16(32))
	le(uint32(bmp))
	le(uint32(22))
	le(uint32(40))
	le(int32(w))
	le(int32(2 * w))
	le(uint16(1))
	le(uint16(32))
	b.Write(make([]byte, 24))
	for i := 0; i < w*w; i++ {
		b.Write([]byte{0x20, 0x80, 0xF0, 0xFF}) // BGRA: orange
	}
	b.Write(make([]byte, w*w/8))
	return b.Bytes()
}

// TestSiteIcons: the page's declared icon wins (biggest first), then the
// usual spots; 32-bit and PNG ICOs decode; the cache stores small icons.
func TestSiteIcons(t *testing.T) {
	page := []byte(`<head><link rel="icon" href="/fav-16.png" sizes="16x16"><link rel="apple-touch-icon" href="https://cdn.example.com/touch.png"><link rel="icon" href="/x.svg"><link rel="stylesheet" href="/a.css"></head>`)
	got := strings.Join(IconCandidates("https://www.example.com", page), " ")
	want := "https://cdn.example.com/touch.png https://www.example.com/fav-16.png https://www.example.com/apple-touch-icon.png https://www.example.com/favicon.ico"
	if got != want {
		t.Fatalf("candidates:\n got %s\nwant %s", got, want)
	}
	img, err := DecodeIcon(ico32(32))
	if err != nil || img.Bounds().Dx() != 32 {
		t.Fatalf("32-bit ico: %v", err)
	}
	if r, g, bb, _ := img.At(3, 3).RGBA(); r>>8 != 0xF0 || g>>8 != 0x80 || bb>>8 != 0x20 {
		t.Fatalf("ico colours wrong: %x %x %x", r>>8, g>>8, bb>>8)
	}
	if IconKey("https://WWW.Wowhead.com/classic/guides") != "icon:https://www.wowhead.com" || IconKey("discord://x") != "" || IconKey("https://www.reddit.com/r/wow") != "" {
		t.Fatal("IconKey")
	}

	var pngIcon bytes.Buffer
	pi := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	pi.Set(1, 1, color.White)
	_ = png.Encode(&pngIcon, pi)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Write([]byte(`<link rel="shortcut icon" href="/static/i.png">`))
		case "/static/i.png":
			w.Write(pngIcon.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New(t.TempDir())
	c.Client = srv.Client()
	key := IconPrefix + srv.URL // test server is http; real keys are https
	if err := c.fetchIcon(context.Background(), key); err != nil {
		t.Fatalf("fetchIcon: %v", err)
	}
	if !c.Has(key) {
		t.Fatal("24 px icon should be cached")
	}
}
