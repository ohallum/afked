package images

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
)

// IconPrefix marks a site-icon key: "icon:https://www.wowhead.com". The
// cache finds the site's own icon (founder, 2026-12-11: "find the favicon
// for the favorites… in the toolkit also"). Only the site itself is asked;
// no third-party icon service.
const IconPrefix = "icon:"

// IconKey is the cache key of a site's icon ("" for a non-web link).
func IconKey(site string) string {
	u, err := url.Parse(site)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	h := strings.ToLower(u.Host)
	if h == "reddit.com" || strings.HasSuffix(h, ".reddit.com") || h == "redd.it" || strings.HasSuffix(h, ".redd.it") {
		return "" // Reddit is link-out only: no requests at all (CLAUDE.md)
	}
	return IconPrefix + "https://" + h
}

var reIconLink = regexp.MustCompile(`(?is)<link\b[^>]*>`)
var reAttr = regexp.MustCompile(`(?is)\b(rel|href|sizes)\s*=\s*["']([^"']*)["']`)

// IconCandidates: icon links declared in the page (largest PNG first),
// then the usual locations.
func IconCandidates(base string, page []byte) []string {
	b, _ := url.Parse(base)
	type c struct {
		u     string
		score int
	}
	var found []c
	for _, tag := range reIconLink.FindAll(page, 40) {
		var rel, href, sizes string
		for _, m := range reAttr.FindAllSubmatch(tag, -1) {
			switch strings.ToLower(string(m[1])) {
			case "rel":
				rel = strings.ToLower(string(m[2]))
			case "href":
				href = string(m[2])
			case "sizes":
				sizes = string(m[2])
			}
		}
		if !strings.Contains(rel, "icon") || href == "" || strings.HasSuffix(strings.ToLower(href), ".svg") {
			continue
		}
		h, err := url.Parse(strings.TrimSpace(href))
		if err != nil || b == nil {
			continue
		}
		abs := b.ResolveReference(h).String()
		if !strings.HasPrefix(abs, "https://") && !strings.HasPrefix(abs, base+"/") {
			continue
		}
		s := 1
		var n int
		if _, err := fmt.Sscanf(sizes, "%dx", &n); err == nil {
			s = n
		}
		if strings.Contains(rel, "apple-touch") && s == 1 {
			s = 180
		}
		found = append(found, c{abs, s})
	}
	// biggest first, keeping page order for ties
	for i := 1; i < len(found); i++ {
		for j := i; j > 0 && found[j].score > found[j-1].score; j-- {
			found[j], found[j-1] = found[j-1], found[j]
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, f := range append(found, c{base + "/apple-touch-icon.png", 0}, c{base + "/favicon.ico", 0}) {
		if !seen[f.u] {
			seen[f.u] = true
			out = append(out, f.u)
		}
	}
	return out
}

func (c *Cache) get(ctx context.Context, u string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AFKed/0.9 (+https://afked.ai; site icon)")
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// fetchIcon finds and stores a site's icon.
func (c *Cache) fetchIcon(ctx context.Context, key string) error {
	base := strings.TrimPrefix(key, IconPrefix)
	page, _ := c.get(ctx, base+"/", 256<<10) // only the head matters
	for _, u := range IconCandidates(base, page) {
		data, err := c.get(ctx, u, 512<<10)
		if err != nil {
			continue
		}
		if img, err := DecodeIcon(data); err == nil {
			return c.storeImage(key, img)
		}
	}
	return fmt.Errorf("no usable icon for %s", base)
}

// DecodeIcon reads a PNG, JPEG, GIF or ICO (PNG or 32-bit entries, the
// largest) of at least 16 px.
func DecodeIcon(data []byte) (image.Image, error) {
	if len(data) >= 6 && binary.LittleEndian.Uint16(data[0:]) == 0 && binary.LittleEndian.Uint16(data[2:]) == 1 {
		return decodeICO(data)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if b := img.Bounds(); b.Dx() < 16 || b.Dy() < 16 {
		return nil, fmt.Errorf("icon too small")
	}
	return img, nil
}

func decodeICO(data []byte) (image.Image, error) {
	n := int(binary.LittleEndian.Uint16(data[4:]))
	best, bestW := -1, 0
	for i := 0; i < n && 6+16*(i+1) <= len(data); i++ {
		e := data[6+16*i:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		if w > bestW {
			best, bestW = i, w
		}
	}
	if best < 0 {
		return nil, fmt.Errorf("empty ico")
	}
	e := data[6+16*best:]
	size := int(binary.LittleEndian.Uint32(e[8:]))
	off := int(binary.LittleEndian.Uint32(e[12:]))
	if off < 0 || size <= 0 || off+size > len(data) {
		return nil, fmt.Errorf("bad ico entry")
	}
	body := data[off : off+size]
	if bytes.HasPrefix(body, []byte("\x89PNG")) {
		return png.Decode(bytes.NewReader(body))
	}
	// BITMAPINFOHEADER, 32 bits per pixel, bottom-up BGRA (height doubled).
	if len(body) < 40 || binary.LittleEndian.Uint16(body[14:]) != 32 {
		return nil, fmt.Errorf("unsupported ico bitmap")
	}
	hdr := int(binary.LittleEndian.Uint32(body[0:]))
	w := int(int32(binary.LittleEndian.Uint32(body[4:])))
	h := int(int32(binary.LittleEndian.Uint32(body[8:]))) / 2
	if w < 16 || h < 16 || w > 256 || h > 256 || hdr+w*h*4 > len(body) {
		return nil, fmt.Errorf("bad ico bitmap")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	px := body[hdr:]
	for y := 0; y < h; y++ {
		row := px[(h-1-y)*w*4:]
		for x := 0; x < w; x++ {
			p := row[x*4:]
			img.SetNRGBA(x, y, color.NRGBA{R: p[2], G: p[1], B: p[0], A: p[3]})
		}
	}
	return img, nil
}

// storeImage saves a decoded image under key (no minimum size).
func (c *Cache) storeImage(key string, src image.Image) error {
	out := Shrink(toRGBA(src), 128)
	tmp := c.file(key) + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, out); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	return os.Rename(tmp, c.file(key))
}
