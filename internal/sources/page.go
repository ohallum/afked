package sources

import (
	"context"
	"encoding/json"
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
	reOGDesc   = regexp.MustCompile(`(?i)<meta[^>]+(?:property=["']og:description["']|name=["']description["'])[^>]+content=["']([^"']+)["']|<meta[^>]+content=["']([^"']+)["'][^>]+(?:property=["']og:description["']|name=["']description["'])`)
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
	if t := strings.TrimSpace(page); strings.HasPrefix(t, "[") || strings.HasPrefix(t, "{") {
		// Blizzard's own article list (hearthstone.blizzard.com/…/api/blog/
		// articleList): real publish times and the full post, no page to
		// open (content audit 2026-12-14 P0-1/P0-5: the news page has no
		// dates and stopped weeks back).
		if items := ParseBlizzardArticles([]byte(t), fd); len(items) > 0 {
			return items, nil
		}
		return nil, fmt.Errorf("%s: no articles in the list", fd.Name)
	}
	items := ParsePageLinks(page, fd)
	if fd.PostPath != "" {
		items = ParsePagePosts(page, fd)
	}
	if fd.TitlesOnly {
		if len(items) == 0 {
			return nil, fmt.Errorf("%s: no article links matched", fd.Name)
		}
		return items, nil // headlines, dates and links only
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("%s: no article links matched", fd.Name)
	}
	// Untitled cards: open them for their og:title (at most 8); one still
	// untitled is dropped.
	titled := items[:0:0]
	opened0, have := 0, 0
	for _, it := range items {
		if it.Title != "" {
			have++
		}
	}
	for _, it := range items {
		if it.Title == "" && have < 3 && opened0 < 8 {
			opened0++
			if art, err := f.get(ctx, it.URL, 4<<20); err == nil {
				it.Title = OGTitle(art)
				if it.Title != "" {
					EnrichFromArticle(&it, art)
					it.Category = Classify(it.Title, "", nil)
				}
			}
		}
		if it.Title != "" {
			titled = append(titled, it)
		}
	}
	if items = titled; len(items) == 0 {
		return nil, fmt.Errorf("%s: no article titles found", fd.Name)
	}
	// Open the newest two articles (changes, image, real publish date),
	// and up to four more that the list gives no date for: an undated item
	// is never shown as news (content audit 2026-12-14 P0-1).
	opened := 0
	for i := 0; i < len(items) && opened < 6; i++ {
		// Also an event's post, for its dates ("When: December 15 –
		// January 2": the WoW site's Winter Veil post, 4th on its page).
		if i >= 2 && !items[i].Undated && !reEventTitle.MatchString(items[i].Title) && !rePatchTitle.MatchString(items[i].Title) {
			continue
		}
		opened++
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
			// A card whose link wraps only a picture, its title beside it
			// (Blizzard's WoW site: QA v0.93.10 B135, "no article links
			// matched"): the title near the link, else the article's own
			// og:title when it is opened (fetchPage).
			title = nearTitle(cardBefore(page, m[0]), cardAfter(page, m[1]))
		}
		title = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(title), " .")) // a heading's own break ("v2.80 .")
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
				it.Published = dateOnly("2006-01-02", d[1][:10])
			}
		}
		if it.Published.IsZero() {
			// Ubisoft's cards: <span class="date__month">12</span>…
			if d := reSpanDate.FindStringSubmatch(inner + cardAfter(page, m[1])); d != nil {
				it.Published = dateOnly("2006-1-2", d[3]+"-"+d[1]+"-"+d[2])
			}
		}
		if it.Published.IsZero() {
			// Rocket League's list: "<span>Dec 14, 2026</span>" right before
			// the card's link.
			pre := page[max(0, m[0]-300):m[0]]
			if ds := reListDate.FindAllStringSubmatch(pre, -1); len(ds) > 0 {
				it.Published = dateOnly("Jan 2, 2006", ds[len(ds)-1][1])
			}
		}
		if it.Published.IsZero() {
			// Blizzard's cards: data-props="{&quot;iso8601&quot;:&quot;2026-12-15T18:00:00.000Z&quot;…}"
			if d := reISOProp.FindAllStringSubmatch(cardBefore(page, m[0])+cardAfter(page, m[1]), -1); len(d) > 0 {
				it.Published = parseDate(d[len(d)-1][1])
			}
		}
		if it.Published.IsZero() {
			if d := reURLDate.FindStringSubmatch(abs.Path); d != nil {
				day := d[3]
				if day == "" {
					day = "01"
				}
				it.Published = dateOnly("2006-01-02", d[1]+"-"+d[2]+"-"+day)
			}
		}
		if it.Published.IsZero() {
			it.Published = UpdatedPrefixDate(title)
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
	// Sites without the meta tag (Blizzard's news) put the date in their
	// structured data ("datePublished", or Blizzard's "publish").
	if it.Undated {
		if m := reLDDate.FindStringSubmatch(html); m != nil {
			if t := parseDate(m[1]); !t.IsZero() {
				it.Published, it.Undated = t, false
			}
		}
	}
	if it.Undated {
		if m := rePubDate.FindStringSubmatch(html); m != nil {
			if t, err := time.Parse("2006-01-02", m[1]); err == nil {
				it.Published, it.Undated = t.Add(12*time.Hour), false
			}
		}
	}
	if it.Undated {
		if m := reMsDate.FindStringSubmatch(html); m != nil {
			var ms int64
			fmt.Sscan(m[1], &ms)
			if t := time.UnixMilli(ms).UTC(); t.Year() >= 2015 && t.Before(time.Now().Add(48*time.Hour)) {
				it.Published, it.Undated = t, false
			}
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
	if it.Official || it.Kind == "official" || it.Role == "official" {
		it.Dated = ExtractDated(body)
	}
	if g := ExtractGroups(body); len(g) > 0 {
		it.Groups = g
	}
	if lo := ExtractLoadout(it.Title, body); lo != nil {
		it.Loadout, it.LoadoutName = lo, LoadoutName(it.Title)
	}
	// The article's own description beats the list page's link text
	// (Blizzard's list gave "Blizzard News Diablo III . Season 41 …", and
	// the start date in the description never reached Coming up: v0.93.4
	// QA B93).
	if m := reOGDesc.FindStringSubmatch(html); m != nil {
		d := CleanText(firstNonEmpty(m[1], m[2]))
		if len(d) >= 30 && (it.Summary == "" || strings.Contains(it.Summary, it.Title) || len(it.Summary) < len(d)) {
			it.Summary = Truncate(d, 260)
		}
	}
	if it.Summary == "" {
		it.Summary = Excerpt(CleanText(body))
	}
	it.Category = Classify(it.Title, CleanText(body), nil)
}

// reLDDate: a page's own publish date in its structured data.
var reLDDate = regexp.MustCompile(`"(?:datePublished|publish|publishedAt|published_at)"\s*:\s*"(20\d\d-\d\d-\d\dT[^"]+)"`)

var (
	reSpanDate = regexp.MustCompile(`date__month">(\d{1,2})<.{0,120}?date__day">(\d{1,2})<.{0,120}?date__year">(\d{4})<`)
	reListDate = regexp.MustCompile(`>((?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{1,2}, 20\d\d)<`)
	// rePubDate: a page's data "publicationDate","2026-12-14" (Rocket League).
	rePubDate = regexp.MustCompile(`publicationDate\W{1,8}(20\d\d-\d\d-\d\d)`)
	// reNuxtPost: one post in a Nuxt page's data (PUBG's news list).
	reNuxtPost = regexp.MustCompile(`createdAt:"([0-9: -]{19})"[^{}]{0,400}?postId:(\d+)[^{}]{0,600}?title:"((?:[^"\\]|\\.){4,200})"(?:[^{}]{0,200}?summary:"((?:[^"\\]|\\.){0,400})")?`)
)

// ParsePagePosts reads a news list kept in the page's data (PUBG): each
// post's id, title, date and summary; its article is PostPath+id.
func ParsePagePosts(page string, fd Feed) []Item {
	base, _ := url.Parse(fd.URL)
	seen := map[string]bool{}
	var out []Item
	for _, m := range reNuxtPost.FindAllStringSubmatch(page, -1) {
		if seen[m[2]] {
			continue
		}
		seen[m[2]] = true
		ref, _ := url.Parse(fd.PostPath + m[2])
		link := base.ResolveReference(ref).String()
		title := CleanText(strings.NewReplacer(`\u002F`, "/", `\"`, `"`).Replace(m[3]))
		it := Item{ID: fd.ID + ":" + m[2], Title: title, URL: link, Source: fd.Name, Publisher: fd.Name,
			Kind: fd.Kind, Role: fd.Role, Official: fd.Kind == "official",
			Summary: CleanText(strings.NewReplacer(`\u002F`, "/", `\"`, `"`).Replace(m[4]))}
		if t, err := time.Parse("2006-01-02 15:04:05", m[1]); err == nil {
			it.Published = t
		} else {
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

// reMsDate: Blizzard's page data gives the publish time in Unix ms.
var reMsDate = regexp.MustCompile(`"publish"\s*:\s*(1[6-9]\d{11})\b`)

// reUpdatedPrefix: "[Updated 9/29/2026] 36.6 Patch Notes".
var reUpdatedPrefix = regexp.MustCompile(`(?i)^\[updated (\d{1,2})/(\d{1,2})/(20\d\d)\]`)

// UpdatedPrefixDate: the date in an "[Updated M/D/YYYY]" headline prefix,
// or zero. A real date beats "first seen" (audit 2026-12-14 P0-1: a
// September Hearthstone patch was "Released 8h ago").
// dateOnly parses a date with no time of day as noon UTC, so it reads as
// the same calendar day from UTC-11 to UTC+11 (QA v0.94.3: Siege's Dec 15
// card, parsed as midnight UTC, showed Dec 14 in Central time).
func dateOnly(layout, s string) time.Time {
	t, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}
	}
	return t.Add(12 * time.Hour)
}

func UpdatedPrefixDate(title string) time.Time {
	m := reUpdatedPrefix.FindStringSubmatch(strings.TrimSpace(title))
	if m == nil {
		return time.Time{}
	}
	t, err := time.Parse("1/2/2006", m[1]+"/"+m[2]+"/"+m[3])
	if err != nil {
		return time.Time{}
	}
	return t.Add(12 * time.Hour)
}

// ParseBlizzardArticles reads a Blizzard site's article list (JSON): title,
// summary, publish time (Unix ms), image and the post's own text for its
// changes. Links go to the post on news.blizzard.com.
func ParseBlizzardArticles(b []byte, fd Feed) []Item {
	var list []struct {
		ID        json.Number `json:"id"`
		BlogID    json.Number `json:"blogId"`
		Title     string      `json:"title"`
		Slug      string      `json:"slug"`
		Summary   string      `json:"summary"`
		Content   string      `json:"content"`
		Publish   int64       `json:"publish"`
		URL       string      `json:"defaultUrl"`
		Thumbnail struct {
			URL string `json:"url"`
		} `json:"thumbnail"`
	}
	if json.Unmarshal(b, &list) != nil {
		return nil
	}
	max := fd.Max
	if max <= 0 {
		max = 10
	}
	var out []Item
	for _, a := range list {
		id := string(a.BlogID)
		if id == "" {
			id = string(a.ID)
		}
		title := CleanText(a.Title)
		if id == "" || len(title) < 4 || a.Publish <= 0 {
			continue
		}
		path := "/en-us/article/" + id
		if a.Slug != "" {
			path += "/" + a.Slug
		}
		it := Item{ID: fd.ID + ":" + path, Title: title, Summary: Truncate(CleanText(a.Summary), 260), URL: "https://news.blizzard.com" + path,
			Source: fd.Name, Publisher: fd.Name, Kind: fd.Kind, Role: fd.Role, Official: fd.Kind == "official",
			Published: time.UnixMilli(a.Publish).UTC(), Image: CleanImageURL(a.Thumbnail.URL)}
		if strings.HasPrefix(it.Image, "//") {
			it.Image = "https:" + it.Image
		}
		it.Category = Classify(it.Title, it.Summary, nil)
		if a.Content != "" {
			n := HighlightLimit(it.Category, it.Title)
			if it.Category == CatPatch {
				n = 12
			}
			it.Highlights = ExtractHighlights(a.Content, n)
			if g := ExtractGroups(a.Content); len(g) > 0 {
				it.Groups = g
			}
		}
		out = append(out, it)
		if len(out) == max {
			break
		}
	}
	return out
}

// reNearTitle: a card's title element beside its link (a heading, or an
// element whose class names a title).
var (
	reNearTitle = regexp.MustCompile(`(?is)<(h[1-4]|div|span|p)\b[^>]*(?:class="[^"]*(?:title|Title|heading|Heading)[^"]*")?[^>]*>\s*([^<]{8,200}?)\s*</`)
	reOGTitle   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']{4,300})["']|<meta[^>]+content=["']([^"']{4,300})["'][^>]+property=["']og:title["']`)
)

// nearTitle: the first title-like element after the link, else the last
// one before it ("" when none).
func nearTitle(before, after string) string {
	ms := reNearTitle.FindAllStringSubmatch(before, -1)
	for k := len(ms) - 1; k >= 0; k-- {
		m := ms[k]
		if strings.Contains(strings.ToLower(m[0]), "title") || strings.HasPrefix(strings.ToLower(m[1]), "h") {
			if t := CleanText(m[2]); len(t) >= 8 {
				return t
			}
		}
	}
	for _, m := range reNearTitle.FindAllStringSubmatch(after, 4) {
		if strings.Contains(strings.ToLower(m[0]), "title") || strings.HasPrefix(strings.ToLower(m[1]), "h") {
			if t := CleanText(m[2]); len(t) >= 8 {
				return t
			}
		}
	}
	return ""
}

// reISOProp: a date in a card's JSON props, HTML-escaped or not.
var reISOProp = regexp.MustCompile(`iso8601(?:&quot;|")\s*:\s*(?:&quot;|")([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?)`)

// cardBefore / cardAfter: the HTML of the card around a link: back to the
// card's start (its <article>, else the previous link) and on to its end,
// never into the next card (the WoW site's link closes its card).
func cardBefore(page string, at int) string {
	lo := max(0, at-2500)
	seg := page[lo:at]
	if i := strings.LastIndex(seg, "<article"); i >= 0 {
		return seg[i:]
	}
	if i := strings.LastIndex(seg, "</a>"); i >= 0 {
		return seg[i:]
	}
	return page[max(0, at-500):at]
}

func cardAfter(page string, at int) string {
	seg := page[at:min(len(page), at+900)]
	for _, end := range []string{"</article>", "<article", "<a "} {
		if i := strings.Index(seg, end); i >= 0 {
			seg = seg[:i]
		}
	}
	return seg
}

// OGTitle: an article page's og:title, without the site's suffix.
func OGTitle(html string) string {
	m := reOGTitle.FindStringSubmatch(html)
	if m == nil {
		return ""
	}
	t := CleanText(firstNonEmpty(m[1], m[2]))
	for _, sep := range []string{" - World of Warcraft", " | World of Warcraft", " — World of Warcraft", " - WoW"} {
		t = strings.TrimSuffix(t, sep)
	}
	return t
}

// rePatchTitle: patch notes, opened for their changes wherever they sit in
// the list (PUBG's "Patch Notes - Update 44.2" is 9th, under ban notices).
var rePatchTitle = regexp.MustCompile(`(?i)\b(patch notes|hotfix(es)?|update \d+(\.\d+)*|balanc(e|ing) (patch|changes|update))\b`)

// reEventTitle: a post about an event, holiday or season, opened for its
// dates.
var reEventTitle = regexp.MustCompile(`(?i)\b(feast|festival|holiday|event|season|begins?|has begun|now live|is live|returns?|celebrat\w*|winter veil|winterfest|anniversary)\b`)
