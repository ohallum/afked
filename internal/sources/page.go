package sources

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Official news pages without RSS (Riot, Epic, Blizzard, Activision patch
// notes): read the page's article links that match the source profile's
// pattern, then open the newest two to extract their changes and image.
// One page request + two article requests per refresh; kill switch per
// source ID in the catalog.

var (
	reAnchor   = regexp.MustCompile(`(?is)<a\b([^>]*)>(.*?)</a>`)
	reHref     = regexp.MustCompile(`(?i)\bhref\s*=\s*["']([^"']+)["']`)
	reAria     = regexp.MustCompile(`(?i)\b(?:aria-label|title)\s*=\s*["']([^"']{8,200})["']`)
	reDatetime = regexp.MustCompile(`(?i)datetime\s*=\s*["']([0-9]{4}-[0-9]{2}-[0-9]{2}[^"']*)["']`)
	reURLDate  = regexp.MustCompile(`/(20\d\d)/(\d\d)(?:/(\d\d))?/`)
	reOGImage  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']|<meta[^>]+content=["']([^"']+)["'][^>]+property=["']og:image["']`)
	reOGTime   = regexp.MustCompile(`(?i)<meta[^>]+property=["']article:published_time["'][^>]+content=["']([^"']+)["']`)
	reHeadTag  = regexp.MustCompile(`(?is)<h[1-4][^>]*>(.*?)</h[1-4]>|<[^>]+(?:data-testid|class)=["'][^"']*(?:title|headline)[^"']*["'][^>]*>([^<]{8,200})<`)
	reISO      = regexp.MustCompile(`\b(20\d\d-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z)\b`)
	reArticle  = regexp.MustCompile(`(?is)<(article|main)\b[^>]*>(.*)</(article|main)>`)
	reScripts  = regexp.MustCompile(`(?is)<(script|style|nav|header|footer|aside)\b.*?</(script|style|nav|header|footer|aside)>`)
)

func (f *FeedFetcher) get(ctx context.Context, u string, limit int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AFKed/0.10 (+https://afked.ai)")
	req.Header.Set("Accept-Language", "en-US,en;q=0.8")
	resp, err := f.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	return string(b), err
}

func (f *FeedFetcher) fetchPage(ctx context.Context, fd Feed) ([]Item, error) {
	page, err := f.get(ctx, fd.URL, 6<<20)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fd.Name, err)
	}
	items := ParsePageLinks(page, fd)
	if len(items) == 0 {
		return nil, fmt.Errorf("%s: no article links matched", fd.Name)
	}
	// Open the newest two articles: changes, image, real publish date.
	for i := 0; i < len(items) && i < 2; i++ {
		art, err := f.get(ctx, items[i].URL, 4<<20)
		if err != nil {
			continue
		}
		EnrichFromArticle(&items[i], art)
	}
	return items, nil
}

// ParsePageLinks extracts article links matching fd.LinkPattern, in page
// order (newest first on news pages). Exported for tests.
func ParsePageLinks(page string, fd Feed) []Item {
	pat, err := regexp.Compile(fd.LinkPattern)
	if err != nil {
		return nil
	}
	base, _ := url.Parse(fd.URL)
	seen := map[string]bool{}
	var out []Item
	for _, m := range reAnchor.FindAllStringSubmatchIndex(page, -1) {
		attrs := page[m[2]:m[3]]
		h := reHref.FindStringSubmatch(attrs)
		if h == nil {
			continue
		}
		ref, err := url.Parse(strings.TrimSpace(h[1]))
		if err != nil {
			continue
		}
		abs := base.ResolveReference(ref)
		abs.Fragment, abs.RawQuery = "", ""
		link := abs.String()
		if !pat.MatchString(abs.Path) || seen[link] {
			continue
		}
		inner := page[m[4]:m[5]]
		title := ""
		if h := reHeadTag.FindStringSubmatch(inner); h != nil {
			title = CleanText(firstNonEmpty(h[1], h[2]))
		}
		if len(title) < 8 {
			title = CleanText(reISO.ReplaceAllString(inner, " "))
		}
		if a := reAria.FindStringSubmatch(attrs); a != nil && (len(title) < 8 || len(title) > 120) {
			title = CleanText(a[1])
		}
		if len(title) < 8 {
			continue
		}
		if len(title) > 160 {
			title = Truncate(title, 160)
		}
		seen[link] = true
		it := Item{ID: fd.ID + ":" + abs.Path, Title: title, URL: link, Source: fd.Name, Publisher: fd.Name,
			Kind: fd.Kind, Role: fd.Role, Official: fd.Kind == "official"}
		// A date near the link, or in its URL; else "first seen" (Undated).
		tail := page[m[1]:min(len(page), m[1]+900)]
		if d := reISO.FindStringSubmatch(inner); d != nil {
			it.Published = parseDate(d[1])
		}
		if d := reDatetime.FindStringSubmatch(page[max(0, m[0]-600):m[0]] + tail); d != nil && it.Published.IsZero() {
			it.Published = parseDate(d[1])
			if it.Published.IsZero() {
				it.Published, _ = time.Parse("2006-01-02", d[1][:10])
			}
		}
		if it.Published.IsZero() {
			if d := reURLDate.FindStringSubmatch(abs.Path); d != nil {
				day := d[3]
				if day == "" {
					day = "01"
				}
				it.Published, _ = time.Parse("2006-01-02", d[1]+"-"+d[2]+"-"+day)
			}
		}
		if it.Published.IsZero() {
			it.Published, it.Undated = time.Now(), true
		}
		it.Category = Classify(it.Title, "", nil)
		out = append(out, it)
		if len(out) == 12 {
			break
		}
	}
	return out
}

// EnrichFromArticle adds the article's changes, image and publish date.
func EnrichFromArticle(it *Item, html string) {
	if d := DiscordInvites(html); len(d) > 0 {
		it.Discord = d
	}
	if m := reOGImage.FindStringSubmatch(html); m != nil {
		it.Image = CleanImageURL(firstNonEmpty(m[1], m[2]))
	}
	if m := reOGTime.FindStringSubmatch(html); m != nil {
		if t := parseDate(m[1]); !t.IsZero() {
			it.Published, it.Undated = t, false
		}
	}
	body := reScripts.ReplaceAllString(html, " ")
	if m := reArticle.FindStringSubmatch(body); m != nil {
		body = m[2]
	}
	n := HighlightLimit(it.Category, it.Title)
	if it.Category == CatPatch {
		n = 12
	}
	it.Highlights = ExtractHighlights(body, n)
	if g := ExtractGroups(body); len(g) > 0 {
		it.Groups = g
	}
	if lo := ExtractLoadout(it.Title, body); lo != nil {
		it.Loadout, it.LoadoutName = lo, LoadoutName(it.Title)
	}
	if it.Summary == "" {
		it.Summary = Excerpt(CleanText(body))
	}
	it.Category = Classify(it.Title, CleanText(body), nil)
}
