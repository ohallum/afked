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

// icoBMP builds a one-entry ICO with a bpp-bit bitmap (palette of red and
// blue for paletted depths), plus its transparency mask.
func icoBMP(w, bpp int) []byte {
	var dib bytes.Buffer
	le := func(b *bytes.Buffer, v any) { _ = binary.Write(b, binary.LittleEndian, v) }
	le(&dib, uint32(40))
	le(&dib, int32(w))
	le(&dib, int32(2*w))
	le(&dib, uint16(1))
	le(&dib, uint16(bpp))
	dib.Write(make([]byte, 24))
	if bpp <= 8 {
		dib.Write([]byte{0, 0, 0xFF, 0}) // index 0: red
		dib.Write([]byte{0xFF, 0, 0, 0}) // index 1: blue
		for i := 2; i < 1<<bpp; i++ {
			dib.Write([]byte{0, 0, 0, 0})
		}
	}
	stride := ((w*bpp + 31) / 32) * 4
	for y := 0; y < w; y++ {
		row := make([]byte, stride)
		if bpp == 24 {
			for x := 0; x < w; x++ {
				row[x*3], row[x*3+1], row[x*3+2] = 0x10, 0x20, 0x30
			}
		} // paletted: all index 0 (red)
		dib.Write(row)
	}
	dib.Write(make([]byte, ((w+31)/32)*4*w)) // mask: all opaque
	var b bytes.Buffer
	le(&b, uint16(0))
	le(&b, uint16(1))
	le(&b, uint16(1))
	b.Write([]byte{byte(w), byte(w), 0, 0})
	le(&b, uint16(1))
	le(&b, uint16(bpp))
	le(&b, uint32(dib.Len()))
	le(&b, uint32(22))
	b.Write(dib.Bytes())
	return b.Bytes()
}

// TestOlderIcons (founder, 2026-12-11: "missing favicon / logo on some"):
// 24-bit and paletted ICOs decode, and subdomains fall back to the main
// domain.
func TestOlderIcons(t *testing.T) {
	img, err := DecodeIcon(icoBMP(32, 24))
	if err != nil {
		t.Fatalf("24-bit ico: %v", err)
	}
	if r, g, b, a := img.At(2, 2).RGBA(); r>>8 != 0x30 || g>>8 != 0x20 || b>>8 != 0x10 || a>>8 != 0xFF {
		t.Fatalf("24-bit colours: %x %x %x %x", r>>8, g>>8, b>>8, a>>8)
	}
	for _, bpp := range []int{8, 4, 1} {
		img, err := DecodeIcon(icoBMP(16, bpp))
		if err != nil {
			t.Fatalf("%d-bit ico: %v", bpp, err)
		}
		if r, _, b, _ := img.At(3, 3).RGBA(); r>>8 != 0xFF || b>>8 != 0 {
			t.Fatalf("%d-bit palette colour wrong", bpp)
		}
	}
	got := strings.Join(IconSites("https://us.forums.blizzard.com"), " ")
	if got != "https://us.forums.blizzard.com https://www.blizzard.com https://blizzard.com" {
		t.Fatalf("IconSites: %s", got)
	}
	if got := strings.Join(IconSites("https://icy-veins.com"), " "); got != "https://icy-veins.com https://www.icy-veins.com" {
		t.Fatalf("IconSites bare domain: %s", got)
	}
}

// TestSteamNewerArtAddress: newer games' art lives under store_item_assets.
func TestSteamNewerArtAddress(t *testing.T) {
	if got := SteamAssetAlt("https://cdn.akamai.steamstatic.com/steam/apps/3606480/header.jpg"); got != "https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/3606480/header.jpg" {
		t.Fatalf("alt: %s", got)
	}
	if SteamAssetAlt("https://example.com/a.jpg") != "" {
		t.Fatal("only Steam art has an alternative")
	}
}

// TestIconFallbackAddress: only the host name goes to the fallback.
func TestIconFallbackAddress(t *testing.T) {
	if got := IconFallback("www.CurseForge.com"); got != "https://icons.duckduckgo.com/ip3/curseforge.com.ico" {
		t.Fatalf("fallback: %s", got)
	}
}

// TestOfficialPageArt (founder, 2026-12-11: Fortnite / Fall Guys showed
// letters): a game's official page's preview picture stands in for art.
func TestOfficialPageArt(t *testing.T) {
	page := []byte(`<head><meta name="twitter:image" content="https://cdn.example.com/tw.jpg"><meta property="og:image" content="/img/hero.jpg"><meta property="og:title" content="x"></head>`)
	got := strings.Join(PreviewImages("https://www.fortnite.com/news", page), " ")
	if got != "https://www.fortnite.com/img/hero.jpg https://cdn.example.com/tw.jpg" {
		t.Fatalf("preview images: %s", got)
	}
	if PageArtKey("http://insecure.example") != "" || PageArtKey("https://www.fortnite.com") != "page:https://www.fortnite.com" {
		t.Fatal("PageArtKey")
	}
}
