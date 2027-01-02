// Package images downloads, decodes, shrinks and caches thumbnails (story
// images, game art) on the player's PC. Stdlib decoders only (JPEG, PNG,
// GIF first frame); anything else is skipped. Disk use is capped.
package images

import (
	"afked/internal/art"
	"afked/internal/safe"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	MaxW         = 640     // stored width cap (keeps 2x DPI sharp at 320 px)
	maxDownload  = 4 << 20 // bytes per image
	maxDiskBytes = 80 << 20
)

// Cache is safe for concurrent use.
type Cache struct {
	Dir    string
	Client *http.Client

	mu     sync.Mutex
	mem    map[string]*image.RGBA // url -> decoded (small LRU-ish; cleared when large)
	memB   int                    // bytes decoded in mem (QA v0.93.7 B110: memory grew to 295 MB)
	failed map[string]time.Time   // url -> last failure (retry after a day)
}

// New creates a cache in dir.
func New(dir string) *Cache {
	_ = os.MkdirAll(dir, 0o755)
	return &Cache{Dir: dir, Client: &http.Client{Timeout: 15 * time.Second},
		mem: map[string]*image.RGBA{}, failed: map[string]time.Time{}}
}

func (c *Cache) file(url string) string {
	h := sha1.Sum([]byte(url))
	return filepath.Join(c.Dir, hex.EncodeToString(h[:12])+".png")
}

// Has reports whether url is cached and decodable (cheap: stat only).
func (c *Cache) Has(url string) bool {
	if c == nil || url == "" {
		return false
	}
	c.mu.Lock()
	_, ok := c.mem[url]
	c.mu.Unlock()
	if ok || art.Bytes(url) != nil {
		return true
	}
	info, err := os.Stat(c.file(url))
	if err == nil && expired(url, info.ModTime(), time.Now()) {
		_ = os.Remove(c.file(url)) // re-fetched from the source when next needed
		return false
	}
	return err == nil
}

// BlizzardMaxAge: Blizzard API data (talent icons served by Blizzard's
// image server) is kept no longer than 30 days (Developer API Terms 2.18).
const BlizzardMaxAge = 30 * 24 * time.Hour

// expired: a cached image past its source's limit.
func expired(url string, mod, now time.Time) bool {
	return strings.HasPrefix(url, "https://render.worldofwarcraft.com/") && now.Sub(mod) > BlizzardMaxAge
}

// Size: a cached image's pixel size (decoding it once, as drawing would).
func (c *Cache) Size(url string) (w, h int, ok bool) {
	img, ok := c.Get(url)
	if !ok || img == nil {
		return 0, 0, false
	}
	return img.Bounds().Dx(), img.Bounds().Dy(), true
}

// Luma: the relative luminance (0 black … 1 white, WCAG) of an image's
// visible pixels, for logos drawn on the dark header (QA v0.95.2-RC8:
// Counter-Strike 2's dark gray wordmark read at about 2.9:1).
func (c *Cache) Luma(url string) (float64, bool) {
	img, ok := c.Get(url)
	if !ok || img == nil {
		return 0, false
	}
	return VisibleLuma(img)
}

// VisibleLuma: mean WCAG relative luminance of the pixels that are mostly
// opaque; false when almost nothing is visible.
func VisibleLuma(img *image.RGBA) (float64, bool) {
	lin := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	sum, n := 0.0, 0
	b := img.Bounds()
	step := 1
	if b.Dx()*b.Dy() > 200000 {
		step = 2
	}
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			c := img.RGBAAt(x, y)
			if c.A < 160 {
				continue
			}
			// Un-premultiply (image.RGBA is alpha-premultiplied).
			r, g, bl := c.R, c.G, c.B
			if c.A < 255 {
				r, g, bl = uint8(uint32(r)*255/uint32(c.A)), uint8(uint32(g)*255/uint32(c.A)), uint8(uint32(bl)*255/uint32(c.A))
			}
			sum += 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(bl)
			n++
		}
	}
	if n < 50 {
		return 0, false
	}
	return sum / float64(n), true
}

// Get returns the cached image (decoding from disk once).
// memBudget: the most decoded picture bytes kept in memory (a briefing's
// pictures fit; a 19-game session doesn't pile up).
const memBudget = 24 << 20

// Trim drops the decoded pictures (the overlay is hidden; they're decoded
// again from disk when shown).
func (c *Cache) Trim() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.mem, c.memB = map[string]*image.RGBA{}, 0
	c.mu.Unlock()
}

func (c *Cache) Get(url string) (*image.RGBA, bool) {
	if c == nil || url == "" {
		return nil, false
	}
	c.mu.Lock()
	img, ok := c.mem[url]
	c.mu.Unlock()
	if ok {
		return img, true
	}
	if b := art.Bytes(url); b != nil {
		// AFKed's own bundled artwork: decoded once, kept in memory.
		dec, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, false
		}
		rgba := toRGBA(dec)
		c.mu.Lock()
		c.mem[url] = rgba
		c.mu.Unlock()
		return rgba, true
	}
	f, err := os.Open(c.file(url))
	if err != nil {
		return nil, false
	}
	dec, err := png.Decode(f)
	f.Close() // before any Remove: Windows can't delete an open file (CI caught it)
	if err != nil {
		return nil, false
	}
	rgba := toRGBA(dec)
	if Flat(rgba) {
		// Cached before the placeholder rule caught it (BF6's gray logo
		// stayed on disk): dropped, so the header shows the game's name.
		_ = os.Remove(c.file(url))
		c.mu.Lock()
		c.failed[url] = time.Now()
		c.mu.Unlock()
		return nil, false
	}
	c.mu.Lock()
	if len(c.mem) > 96 || c.memB+len(rgba.Pix) > memBudget {
		c.mem, c.memB = map[string]*image.RGBA{}, 0
	}
	c.mem[url] = rgba
	c.memB += len(rgba.Pix)
	c.mu.Unlock()
	return rgba, true
}

// Prefetch downloads urls not yet cached (4 at a time). It returns how many
// new images were stored.
func (c *Cache) Prefetch(ctx context.Context, urls []string) int {
	if c == nil {
		return 0
	}
	var todo []string
	seen := map[string]bool{}
	for _, u := range urls {
		if u == "" || seen[u] || c.Has(u) {
			continue
		}
		seen[u] = true
		c.mu.Lock()
		t, bad := c.failed[u]
		c.mu.Unlock()
		if bad && time.Since(t) < 24*time.Hour {
			continue
		}
		todo = append(todo, u)
	}
	if len(todo) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	sem := make(chan struct{}, 4)
	for _, u := range todo {
		wg.Add(1)
		sem <- struct{}{}
		safe.Go("image fetch", func() {
			defer wg.Done()
			defer func() { <-sem }()
			if err := c.fetch(ctx, u); err != nil {
				c.mu.Lock()
				c.failed[u] = time.Now()
				c.mu.Unlock()
				return
			}
			mu.Lock()
			n++
			mu.Unlock()
		})
	}
	wg.Wait()
	c.prune()
	return n
}

func (c *Cache) fetch(ctx context.Context, url string) error {
	if strings.HasPrefix(url, IconPrefix) {
		return c.fetchIcon(ctx, url)
	}
	if strings.HasPrefix(url, PagePrefix) {
		return c.fetchPageArt(ctx, url)
	}
	if strings.HasPrefix(url, "file:///") {
		// Local picture (the player's Steam avatar): read, never uploaded.
		data, err := os.ReadFile(strings.TrimPrefix(url, "file:///"))
		if err != nil {
			return err
		}
		return c.Store(url, data)
	}
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return fmt.Errorf("not http")
	}
	// Steam serves newer games' art from store_item_assets; the legacy
	// address returns nothing for them (founder, 2026-12-11: letters
	// instead of Black Ops 7's art). Same picture, cached under the
	// original URL.
	err := c.fetchURL(ctx, url, url)
	if err != nil {
		if alt := SteamAssetAlt(url); alt != "" {
			if c.fetchURL(ctx, url, alt) == nil {
				return nil
			}
			// Newest apps only serve hashed addresses: ask the store for it.
			if id := steamHeaderApp(url); id != "" {
				if h := c.steamHeaderImage(ctx, id); h != "" && c.fetchURL(ctx, url, h) == nil {
					return nil
				}
			}
		}
	}
	return err
}

// steamHeaderApp: the app ID of a legacy Steam header.jpg address.
func steamHeaderApp(u string) string {
	for _, legacy := range []string{"https://cdn.akamai.steamstatic.com/steam/apps/", "https://cdn.cloudflare.steamstatic.com/steam/apps/"} {
		if rest := strings.TrimPrefix(u, legacy); rest != u && strings.HasSuffix(rest, "/header.jpg") {
			return strings.TrimSuffix(rest, "/header.jpg")
		}
	}
	return ""
}

// steamHeaderImage asks Steam's store for an app's current header image
// address (store app details, the same store used for game identity).
func (c *Cache) steamHeaderImage(ctx context.Context, id string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://store.steampowered.com/api/appdetails?filters=basic&appids="+id, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "AFKed/0.9 (+https://afked.ai; game art)")
	resp, err := c.Client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var out map[string]struct {
		Success bool `json:"success"`
		Data    struct {
			Header string `json:"header_image"`
		} `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out) != nil {
		return ""
	}
	if d := out[id]; d.Success && strings.HasPrefix(d.Data.Header, "https://") && strings.Contains(d.Data.Header, "steamstatic.com/") {
		return d.Data.Header
	}
	return ""
}

// SteamAssetAlt: the store_item_assets address of a legacy Steam art URL
// ("" for anything else).
func SteamAssetAlt(u string) string {
	for _, legacy := range []string{"https://cdn.akamai.steamstatic.com/steam/apps/", "https://cdn.cloudflare.steamstatic.com/steam/apps/", "https://steamcdn-a.akamaihd.net/steam/apps/"} {
		if strings.HasPrefix(u, legacy) {
			return "https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/" + strings.TrimPrefix(u, legacy)
		}
	}
	return ""
}

// fetchURL downloads from and stores under key.
func (c *Cache) fetchURL(ctx context.Context, key, from string) error {
	url := from
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "AFKed/0.9 (+https://afked.ai; thumbnails)")
	req.Header.Set("Accept", "image/jpeg,image/png,image/gif;q=0.9,*/*;q=0.1")
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return err
	}
	if len(data) > maxDownload {
		return fmt.Errorf("too large")
	}
	return c.Store(key, data)
}

// Store decodes, shrinks and saves image bytes for url.
func (c *Cache) Store(url string, data []byte) error {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err // WebP/AVIF etc.: skipped
	}
	b := src.Bounds()
	if b.Dx() < 48 || b.Dy() < 32 {
		return fmt.Errorf("too small") // tracking pixels, icons
	}
	out := Shrink(toRGBA(src), MaxW)
	if Flat(out) {
		// Placeholder art (BF6's Steam assets are flat gray 1-channel JPEGs):
		// not stored, so the layout falls back to the game name.
		return fmt.Errorf("flat placeholder")
	}
	tmp := c.file(url) + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, out); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	return os.Rename(tmp, c.file(url))
}

// Flat reports whether img is placeholder art: one colour fills nearly all
// of it. Battlefield 6's Steam logo.png (founder QA v0.94.4, measured in
// the browser) is 640x360 with 9 colours, 99.9% of pixels RGB 74,74,74,
// values 70-80 and alpha 245-255: a min/max range test let it through.
// Rule: the most common colour (each channel within flatTol) covers at
// least flatShare of the pixels. A mostly transparent logo is flat only
// when almost nothing is drawn on it.
func Flat(img *image.RGBA) bool {
	n := len(img.Pix) / 4
	if n == 0 {
		return true
	}
	// The most common colour, on a coarse 16-level grid.
	counts := map[uint32]int{}
	for i := 0; i+3 < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4 : i+4]
		counts[uint32(p[0]>>4)<<12|uint32(p[1]>>4)<<8|uint32(p[2]>>4)<<4|uint32(p[3]>>4)]++
	}
	var dom uint32
	best := -1
	for k, v := range counts {
		if v > best {
			dom, best = k, v
		}
	}
	// Its exact centre: the mean of the pixels in that cell.
	var sum [4]int
	for i := 0; i+3 < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4 : i+4]
		if uint32(p[0]>>4)<<12|uint32(p[1]>>4)<<8|uint32(p[2]>>4)<<4|uint32(p[3]>>4) == dom {
			for c := 0; c < 4; c++ {
				sum[c] += int(p[c])
			}
		}
	}
	var mean [4]int
	for c := 0; c < 4; c++ {
		mean[c] = sum[c] / best
	}
	near := 0
	for i := 0; i+3 < len(img.Pix); i += 4 {
		ok := true
		for c := 0; c < 4; c++ {
			d := int(img.Pix[i+c]) - mean[c]
			if d < -flatTol || d > flatTol {
				ok = false
				break
			}
		}
		if ok {
			near++
		}
	}
	share := float64(near) / float64(n)
	if mean[3] < 16 { // transparent background: flat only if nearly empty
		return share >= 0.999
	}
	return share >= flatShare
}

const (
	flatTol   = 12
	flatShare = 0.99
)

// toRGBA always returns a tightly packed, zero-origin 8-bit RGBA image
// (Stride == 4*width): the overlay hands Pix straight to GDI+ as BGRA rows,
// so gray, gray+alpha, paletted, CMYK, YCbCr and 16-bit sources are all
// converted here, and RGBA sub-images are copied rather than passed through.
func toRGBA(src image.Image) *image.RGBA {
	if r, ok := src.(*image.RGBA); ok && r.Rect.Min == (image.Point{}) && r.Stride == 4*r.Rect.Dx() {
		return r
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// Shrink box-filters src down to at most maxW wide (never enlarges).
func Shrink(src *image.RGBA, maxW int) *image.RGBA {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	if sw <= maxW {
		return src
	}
	dw := maxW
	dh := sh * dw / sw
	if dh < 1 {
		dh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		y0, y1 := y*sh/dh, (y+1)*sh/dh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < dw; x++ {
			x0, x1 := x*sw/dw, (x+1)*sw/dw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, b, a, n int
			for yy := y0; yy < y1; yy++ {
				i := src.PixOffset(x0, yy)
				for xx := x0; xx < x1; xx++ {
					r += int(src.Pix[i])
					g += int(src.Pix[i+1])
					b += int(src.Pix[i+2])
					a += int(src.Pix[i+3])
					i += 4
					n++
				}
			}
			o := dst.PixOffset(x, y)
			dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = uint8(r/n), uint8(g/n), uint8(b/n), uint8(a/n)
		}
	}
	return dst
}

// prune keeps the cache under maxDiskBytes, oldest files first.
func (c *Cache) prune() {
	ents, err := os.ReadDir(c.Dir)
	if err != nil {
		return
	}
	type fi struct {
		p string
		t time.Time
		n int64
	}
	var all []fi
	var total int64
	for _, e := range ents {
		if info, err := e.Info(); err == nil && !e.IsDir() {
			all = append(all, fi{filepath.Join(c.Dir, e.Name()), info.ModTime(), info.Size()})
			total += info.Size()
		}
	}
	if total <= maxDiskBytes {
		return
	}
	sort.Slice(all, func(i, j int) bool { return all[i].t.Before(all[j].t) })
	for _, f := range all {
		if total <= maxDiskBytes*8/10 {
			break
		}
		os.Remove(f.p)
		total -= f.n
	}
}
