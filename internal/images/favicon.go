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
	req.Header.Set("Accept", "text/html,image/png,image/x-icon,image/*;q=0.9,*/*;q=0.5")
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
	// The site itself, then its main domain (us.forums.blizzard.com →
	// blizzard.com): subdomains often have no icon of their own.
	for _, site := range IconSites(base) {
		page, _ := c.get(ctx, site+"/", 256<<10) // only the head matters
		for _, u := range IconCandidates(site, page) {
			data, err := c.get(ctx, u, 512<<10)
			if err != nil {
				continue
			}
			if img, err := DecodeIcon(data); err == nil {
				return c.storeImage(key, img)
			}
		}
	}
	// Last resort, for sites that block automated requests (CurseForge):
	// DuckDuckGo's public icon service, asked only for the host name.
	if u, err := url.Parse(base); err == nil && u.Hostname() != "" {
		if data, err := c.get(ctx, IconFallback(u.Hostname()), 256<<10); err == nil {
			if img, err := DecodeIcon(data); err == nil {
				return c.storeImage(key, img)
			}
		}
	}
	return fmt.Errorf("no usable icon for %s", base)
}

// IconFallback: the public icon service used when a site refuses (free,
// no key; only the host name is sent). docs/SOURCES.md "Site icons".
func IconFallback(host string) string {
	return "https://icons.duckduckgo.com/ip3/" + url.PathEscape(strings.TrimPrefix(strings.ToLower(host), "www.")) + ".ico"
}

// IconSites: where to look for a site's icon, most specific first.
func IconSites(base string) []string {
	out := []string{base}
	u, err := url.Parse(base)
	if err != nil {
		return out
	}
	host := u.Hostname()
	parts := strings.Split(host, ".")
	if len(parts) > 2 {
		root := strings.Join(parts[len(parts)-2:], ".")
		if len(parts[len(parts)-1]) == 2 && len(parts[len(parts)-2]) <= 3 && len(parts) > 3 { // example.co.uk
			root = strings.Join(parts[len(parts)-3:], ".")
		}
		for _, h := range []string{"www." + root, root} {
			if h != host {
				out = append(out, u.Scheme+"://"+h)
			}
		}
	} else {
		out = append(out, u.Scheme+"://www."+host)
	}
	return out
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
	type entry struct{ w, bpp, size, off int }
	var es []entry
	for i := 0; i < n && 6+16*(i+1) <= len(data); i++ {
		e := data[6+16*i:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		es = append(es, entry{w, int(binary.LittleEndian.Uint16(e[6:])), int(binary.LittleEndian.Uint32(e[8:])), int(binary.LittleEndian.Uint32(e[12:]))})
	}
	// Largest first; at equal size, more colours first.
	for i := 1; i < len(es); i++ {
		for j := i; j > 0 && (es[j].w > es[j-1].w || es[j].w == es[j-1].w && es[j].bpp > es[j-1].bpp); j-- {
			es[j], es[j-1] = es[j-1], es[j]
		}
	}
	for _, e := range es {
		if e.off < 0 || e.size <= 0 || e.off+e.size > len(data) {
			continue
		}
		body := data[e.off : e.off+e.size]
		if bytes.HasPrefix(body, []byte("\x89PNG")) {
			if img, err := png.Decode(bytes.NewReader(body)); err == nil {
				return img, nil
			}
			continue
		}
		if img, err := decodeDIB(body); err == nil && img.Bounds().Dx() >= 16 {
			return img, nil
		}
	}
	return nil, fmt.Errorf("no usable ico entry")
}

// decodeDIB reads an ICO bitmap entry: BITMAPINFOHEADER, bottom-up, height
// doubled (colour rows, then a 1-bit transparency mask). 32-bit BGRA,
// 24-bit BGR and 8/4/1-bit palettes.
func decodeDIB(body []byte) (image.Image, error) {
	if len(body) < 40 {
		return nil, fmt.Errorf("short bitmap")
	}
	hdr := int(binary.LittleEndian.Uint32(body[0:]))
	w := int(int32(binary.LittleEndian.Uint32(body[4:])))
	h := int(int32(binary.LittleEndian.Uint32(body[8:]))) / 2
	bpp := int(binary.LittleEndian.Uint16(body[14:]))
	if w < 1 || h < 1 || w > 256 || h > 256 || hdr < 40 || hdr > len(body) {
		return nil, fmt.Errorf("bad bitmap")
	}
	var pal []color.NRGBA
	off := hdr
	if bpp <= 8 {
		nc := int(binary.LittleEndian.Uint32(body[32:]))
		if nc == 0 {
			nc = 1 << bpp
		}
		if off+nc*4 > len(body) {
			return nil, fmt.Errorf("bad palette")
		}
		for i := 0; i < nc; i++ {
			p := body[off+i*4:]
			pal = append(pal, color.NRGBA{R: p[2], G: p[1], B: p[0], A: 255})
		}
		off += nc * 4
	}
	stride := ((w*bpp + 31) / 32) * 4
	maskStride := ((w + 31) / 32) * 4
	if off+stride*h > len(body) {
		return nil, fmt.Errorf("short pixels")
	}
	hasMask := off+stride*h+maskStride*h <= len(body)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	anyAlpha := false
	for y := 0; y < h; y++ {
		row := body[off+(h-1-y)*stride:]
		for x := 0; x < w; x++ {
			var c color.NRGBA
			switch bpp {
			case 32:
				p := row[x*4:]
				c = color.NRGBA{R: p[2], G: p[1], B: p[0], A: p[3]}
				anyAlpha = anyAlpha || p[3] != 0
			case 24:
				p := row[x*3:]
				c = color.NRGBA{R: p[2], G: p[1], B: p[0], A: 255}
			case 8, 4, 1:
				bit := x * bpp
				v := int(row[bit/8]>>(8-bpp-bit%8)) & (1<<bpp - 1)
				if v >= len(pal) {
					return nil, fmt.Errorf("bad index")
				}
				c = pal[v]
			default:
				return nil, fmt.Errorf("unsupported %d-bit bitmap", bpp)
			}
			img.SetNRGBA(x, y, c)
		}
	}
	// The AND mask makes pixels transparent (32-bit icons with real alpha
	// already carry it).
	if hasMask && !(bpp == 32 && anyAlpha) {
		m := body[off+stride*h:]
		for y := 0; y < h; y++ {
			row := m[(h-1-y)*maskStride:]
			for x := 0; x < w; x++ {
				if row[x/8]&(0x80>>(x%8)) != 0 {
					c := img.NRGBAAt(x, y)
					c.A = 0
					img.SetNRGBA(x, y, c)
				}
			}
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

// PagePrefix marks a game's official page whose preview picture (Open
// Graph / Twitter card image) stands in for game art when Steam has none
// (Fortnite, Epic-only games).
const PagePrefix = "page:"

// PageArtKey is the cache key for a page's preview picture.
func PageArtKey(page string) string {
	if !strings.HasPrefix(page, "https://") {
		return ""
	}
	return PagePrefix + page
}

var reMeta = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
var reMetaAttr = regexp.MustCompile(`(?is)\b(property|name|content)\s*=\s*["']([^"']*)["']`)

// PreviewImages: the page's og:image / twitter:image addresses, in order.
func PreviewImages(base string, page []byte) []string {
	b, _ := url.Parse(base)
	var og, tw []string
	for _, tag := range reMeta.FindAll(page, 200) {
		var key, content string
		for _, m := range reMetaAttr.FindAllSubmatch(tag, -1) {
			switch strings.ToLower(string(m[1])) {
			case "property", "name":
				key = strings.ToLower(string(m[2]))
			case "content":
				content = strings.TrimSpace(string(m[2]))
			}
		}
		if content == "" || b == nil {
			continue
		}
		u, err := url.Parse(content)
		if err != nil {
			continue
		}
		abs := b.ResolveReference(u).String()
		if !strings.HasPrefix(abs, "https://") {
			continue
		}
		switch key {
		case "og:image", "og:image:url", "og:image:secure_url":
			og = append(og, abs)
		case "twitter:image", "twitter:image:src":
			tw = append(tw, abs)
		}
	}
	return append(og, tw...)
}

// fetchPageArt stores a page's first decodable preview picture under key.
func (c *Cache) fetchPageArt(ctx context.Context, key string) error {
	page := strings.TrimPrefix(key, PagePrefix)
	body, err := c.get(ctx, page, 512<<10)
	if err != nil {
		return err
	}
	for _, u := range PreviewImages(page, body) {
		if c.fetchURL(ctx, key, u) == nil {
			return nil
		}
	}
	return fmt.Errorf("no usable preview picture on %s", page)
}
