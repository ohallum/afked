package sitecheck

// SEO regression tests (founder, 2026-12-07: permanent SEO strategy). They
// run on the generated site, so every deployment — and every new catalog
// game page — is checked before it can go live.

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"regexp"
	"strings"
	"testing"

	"afked/internal/siteexport"
)

var (
	reTitleT  = regexp.MustCompile(`(?s)<title>(.*?)</title>`)
	reDescT   = regexp.MustCompile(`<meta name="description" content="([^"]*)">`)
	reCanon   = regexp.MustCompile(`<link rel="canonical" href="([^"]*)">`)
	reOGImg   = regexp.MustCompile(`<meta property="og:image" content="https://afked\.ai(/[^"]*)">`)
	reH1      = regexp.MustCompile(`<h1[\s>]`)
	reLD      = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	reImgTag  = regexp.MustCompile(`<img\b[^>]*>`)
	reNoindex = regexp.MustCompile(`<meta name="robots" content="noindex">`)
)

func site(t *testing.T) map[string][]byte {
	t.Helper()
	out, err := siteexport.Build("../..")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func pages(out map[string][]byte) map[string]string {
	p := map[string]string{}
	for k, v := range out {
		if strings.HasSuffix(k, ".html") {
			p[k] = string(v)
		}
	}
	return p
}

// utilityPages: pages that are deliberately not indexed. The 404, and
// /build/ (2026-12-12), an empty shell that shows a build shared in its
// link's fragment: indexing it would only add a thin page.
var utilityPages = map[string]bool{"404.html": true, "build/index.html": true}

func TestSEOMetadata(t *testing.T) {
	out := site(t)
	titles, descs := map[string]string{}, map[string]string{}
	for p, h := range pages(out) {
		if !strings.Contains(h, `<html lang="en">`) {
			t.Errorf("%s: missing lang", p)
		}
		tm := reTitleT.FindAllStringSubmatch(h, -1)
		if len(tm) != 1 {
			t.Errorf("%s: %d <title> tags", p, len(tm))
			continue
		}
		title := tm[0][1]
		if n := len(title); n < 10 || n > 70 {
			t.Errorf("%s: title length %d (10-70): %q", p, n, title)
		}
		dm := reDescT.FindStringSubmatch(h)
		if dm == nil {
			t.Errorf("%s: no meta description", p)
			continue
		}
		if n := len(dm[1]); n < 50 || n > 165 {
			t.Errorf("%s: description length %d (50-165): %q", p, n, dm[1])
		}
		if c := strings.Count(h, "<h1"); !reH1.MatchString(h) || c != 1 {
			t.Errorf("%s: %d <h1> (want exactly 1)", p, c)
		}
		if m := reOGImg.FindStringSubmatch(h); m == nil {
			t.Errorf("%s: no absolute og:image", p)
		} else if _, err := os.Stat("../../site/public" + m[1]); err != nil {
			t.Errorf("%s: og:image %s missing", p, m[1])
		}
		if !strings.Contains(h, `twitter:card" content="summary_large_image"`) {
			t.Errorf("%s: twitter card", p)
		}
		noindex := reNoindex.MatchString(h)
		if noindex {
			if !utilityPages[p] {
				t.Errorf("%s: noindex on a public page", p)
			}
			continue
		}
		want := "https://afked.ai/" + strings.TrimSuffix(p, "index.html")
		if c := reCanon.FindStringSubmatch(h); c == nil || c[1] != want {
			t.Errorf("%s: canonical %v, want %s", p, c, want)
		}
		if o, dup := titles[title]; dup {
			t.Errorf("duplicate title %q on %s and %s", title, o, p)
		}
		titles[title] = p
		if o, dup := descs[dm[1]]; dup {
			t.Errorf("duplicate description on %s and %s", o, p)
		}
		descs[dm[1]] = p
		if len(h) > 160_000 {
			t.Errorf("%s: %d bytes of HTML (budget 160 KB)", p, len(h))
		}
	}
}

func TestSEOStructuredData(t *testing.T) {
	for p, h := range pages(site(t)) {
		lds := reLD.FindAllStringSubmatch(h, -1)
		if !utilityPages[p] && len(lds) == 0 {
			t.Errorf("%s: no JSON-LD", p)
		}
		for _, m := range lds {
			var v map[string]any
			if err := json.Unmarshal([]byte(m[1]), &v); err != nil {
				t.Errorf("%s: invalid JSON-LD: %v", p, err)
				continue
			}
			if v["@context"] != "https://schema.org" || v["@type"] == nil {
				t.Errorf("%s: JSON-LD without @context/@type", p)
			}
			// Never claim the app can be downloaded before a signed build ships.
			if v["@type"] == "SoftwareApplication" {
				if o, _ := v["offers"].(map[string]any); o == nil || o["availability"] != "https://schema.org/PreOrder" {
					t.Errorf("%s: SoftwareApplication offer must stay PreOrder until a signed download is live", p)
				}
			}
		}
	}
}

func TestSEOImages(t *testing.T) {
	for p, h := range pages(site(t)) {
		for _, tag := range reImgTag.FindAllString(h, -1) {
			if !strings.Contains(tag, " alt=") {
				t.Errorf("%s: <img> without alt: %s", p, tag)
			}
			if strings.Contains(tag, `src="/img/`) && !strings.Contains(tag, " width=") {
				t.Errorf("%s: <img> without intrinsic size: %s", p, tag)
			}
			if strings.Contains(tag, ".png\"") && strings.Contains(tag, `src="/img/afked-`) {
				t.Errorf("%s: screenshot served as PNG (run scripts/site-graphics.py for WebP): %s", p, tag)
			}
		}
	}
}

func TestSEOSitemapAndRobots(t *testing.T) {
	out := site(t)
	var sm struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(out["sitemap.xml"], &sm); err != nil {
		t.Fatal(err)
	}
	inMap := map[string]bool{}
	for _, u := range sm.URLs {
		inMap[u.Loc] = true
		p := strings.TrimPrefix(u.Loc, "https://afked.ai/")
		if p == "" || strings.HasSuffix(p, "/") {
			p += "index.html"
		}
		if _, ok := out[p]; !ok {
			t.Errorf("sitemap lists %s, which is not generated", u.Loc)
		}
	}
	for p, h := range pages(out) {
		if reNoindex.MatchString(h) {
			continue
		}
		u := "https://afked.ai/" + strings.TrimSuffix(p, "index.html")
		if !inMap[u] {
			t.Errorf("%s is indexable but missing from sitemap.xml", u)
		}
	}
	r := string(out["robots.txt"])
	if !strings.Contains(r, "Sitemap: https://afked.ai/sitemap.xml") || strings.Contains(r, "Disallow: /\n") {
		t.Errorf("robots.txt: %q", r)
	}
	if string(out["CNAME"]) != "afked.ai\n" {
		t.Error("CNAME must stay afked.ai")
	}
}

// Every catalogued game has a page, so the site grows with the app.
func TestSEOGamePagesCoverCatalog(t *testing.T) {
	out := site(t)
	b, err := os.ReadFile("../../internal/catalog/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Games []struct {
			Name string `json:"name"`
			PC   string `json:"pc"`
		} `json:"games"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	hub := string(out["games/index.html"])
	for _, g := range c.Games {
		s := siteexport.Slug(g.Name)
		p := "games/" + s + "/index.html"
		if g.PC == "unreleased" { // R27: not out on PC, no page
			if _, ok := out[p]; ok {
				t.Errorf("page for %s, which isn't out on PC", g.Name)
			}
			continue
		}
		if _, ok := out[p]; !ok {
			t.Errorf("no page for %s (%s)", g.Name, p)
		}
		if !strings.Contains(hub, `href="/games/`+s+`/"`) {
			t.Errorf("games hub does not link %s", g.Name)
		}
	}
	if !strings.Contains(string(out["index.html"]), `href="/games/"`) {
		t.Error("home page does not link the games hub")
	}
}

// SEO tracker #17: no third-party font requests; the self-hosted fonts and
// their licences are present.
func TestSEOSelfHostedFonts(t *testing.T) {
	out := site(t)
	for name, html := range pages(out) {
		if strings.Contains(html, "fonts.googleapis.com") || strings.Contains(html, "fonts.gstatic.com") {
			t.Errorf("%s loads fonts from Google", name)
		}
	}
	for _, f := range []string{"inter", "space-grotesk", "jetbrains-mono", "archivo"} {
		for _, p := range []string{"../../site/public/fonts/" + f + ".woff2", "../../site/public/fonts/" + f + "-OFL.txt"} {
			if _, err := os.Stat(p); err != nil {
				t.Errorf("missing %s", p)
			}
		}
	}
}

// SEO tracker #13: every game page shares with its own card.
func TestSEOGameShareCards(t *testing.T) {
	out := site(t)
	n := 0
	for name, html := range pages(out) {
		if !strings.HasPrefix(name, "games/") || name == "games/index.html" {
			continue
		}
		n++
		i := strings.Index(html, `og:image" content="https://afked.ai/img/og/`)
		if i < 0 {
			t.Errorf("%s: no game share card", name)
			continue
		}
		p := html[i+len(`og:image" content="https://afked.ai`):]
		p = p[:strings.Index(p, `"`)]
		if _, err := os.Stat("../../site/public" + p); err != nil {
			t.Errorf("%s: card %s missing", name, p)
		}
	}
	if n < 100 {
		t.Fatalf("only %d game pages", n)
	}
}
