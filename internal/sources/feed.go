package sources

import (
	"afked/internal/safe"
	"bufio"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Feed is one publicly offered RSS/Atom feed mapped to a game in the catalog.
// Founder decision (2026-12-06): publicly published feeds may be used the way
// feed readers use them — headline, short excerpt (≤3 sentences), link and visible
// attribution — honouring takedown requests via the kill switch.
type Feed struct {
	ID   string `json:"id"`   // registry/kill-switch ID, e.g. "wowhead-news"
	Name string `json:"name"` // attribution shown on cards, e.g. "Wowhead"
	URL  string `json:"url"`
	Kind string `json:"kind"` // "official" | "community" | "press" | "video"
	// Keywords, when set, keep only items whose title mentions one of them
	// (general news sites cover every game).
	Keywords []string `json:"-"`
	// Relevant / OffTopic (creator videos, UI handoff §22): keep a video only
	// when its title, or its description without naming another game,
	// mentions the game; a creator's video about another game is dropped.
	Relevant []string `json:"-"`
	OffTopic []string `json:"-"`
	Max      int      `json:"-"`              // newest items kept per feed (default 10)
	Role     string   `json:"role,omitempty"` // ecosystem role (see catalog.FeedSource)
	// Reddit: subreddit name; fetched as JSON (score, flair, dev posts,
	// clips) with the RSS URL as fallback.
	Subreddit string `json:"-"`
	// YouTube creator handle ("@JGOD"): resolved once to a channel feed.
	Handle string `json:"-"`
	// LinkPattern: an official news page without RSS; article links whose
	// path matches this regexp are read (see page.go).
	LinkPattern string `json:"-"`
	TitlesOnly  bool   `json:"-"` // never open the articles (see catalog.FeedSource)
	PostPath    string `json:"-"` // a list in the page's data (see catalog.FeedSource)
	// Exclude: items mentioning any of these belong to another edition.
	Exclude []string `json:"-"`
	// Require: additionally the item must mention one of these (edition
	// terms on general sites that are already filtered by game keywords).
	Require []string `json:"-"`
}

// FeedFetcher reads the feeds the catalog maps to a game.
type FeedFetcher struct {
	Client   *http.Client
	FeedsFor func(gameKey string) []Feed
	Disabled func(id string) bool
	// OnError: one feed failed (the others still count), for the log
	// (founder, 2026-12-14: Fortnite's official news page gave nothing
	// and the log never said why).
	OnError func(gameKey string, fd Feed, err error)
	// LoadBudget: how long a player's briefing waits for slow sources
	// before showing what it has (0 waits for all). OnLate: the sources
	// still loading then have arrived, with news; redraw the briefing.
	LoadBudget time.Duration
	OnLate     func(gameKey string)

	mu        sync.Mutex
	validator map[string][2]string // URL -> {ETag, Last-Modified}
	raw       map[string]rawFeed   // URL -> last parsed items (shared by all games)
	handles   map[string]string    // YouTube @handle -> channel feed URL
}

// DefaultLoadBudget keeps a cold briefing under the 2.5 s target.
const DefaultLoadBudget = 2 * time.Second

// NewFeedFetcher returns a fetcher with conservative defaults.
func NewFeedFetcher(feedsFor func(string) []Feed) *FeedFetcher {
	return &FeedFetcher{Client: PoliteClient(10 * time.Second), FeedsFor: feedsFor, LoadBudget: DefaultLoadBudget}
}

// Name implements Fetcher.
func (f *FeedFetcher) Name() string { return "Game feeds" }

// Covers reports whether this fetcher has any feed for the game.
func (f *FeedFetcher) Covers(gameKey string, _ int) bool {
	return f.FeedsFor != nil && len(f.FeedsFor(gameKey)) > 0
}

type rssDoc struct {
	Channel struct {
		Items []struct {
			Title    string   `xml:"title"`
			Link     string   `xml:"link"`
			GUID     string   `xml:"guid"`
			PubDate  string   `xml:"pubDate"`
			Desc     string   `xml:"description"`
			Content  string   `xml:"http://purl.org/rss/1.0/modules/content/ encoded"` // full article (WordPress, Wowhead)
			Category []string `xml:"category"`
			Thumbs   []struct {
				URL string `xml:"url,attr"`
			} `xml:"http://search.yahoo.com/mrss/ thumbnail"`
			MediaContent []struct {
				URL    string `xml:"url,attr"`
				Medium string `xml:"medium,attr"`
				Type   string `xml:"type,attr"`
			} `xml:"http://search.yahoo.com/mrss/ content"`
			Enclosure []struct {
				URL  string `xml:"url,attr"`
				Type string `xml:"type,attr"`
			} `xml:"enclosure"`
		} `xml:"item"`
	} `xml:"channel"`
	// Atom
	Entries []struct {
		Title   string `xml:"title"`
		ID      string `xml:"id"`
		Updated string `xml:"updated"`
		Publish string `xml:"published"`
		Summary string `xml:"summary"`
		Content string `xml:"content"` // full post (Reddit self-text, Atom sites)
		Author  struct {
			Name string `xml:"name"`
			URI  string `xml:"uri"`
		} `xml:"author"`
		Group struct {
			Desc   string `xml:"description"`
			Thumbs []struct {
				URL string `xml:"url,attr"`
			} `xml:"thumbnail"`
			Community struct {
				Stats struct {
					Views int `xml:"views,attr"`
				} `xml:"statistics"`
			} `xml:"community"`
		} `xml:"group"`
		Thumbs []struct {
			URL string `xml:"url,attr"`
		} `xml:"http://search.yahoo.com/mrss/ thumbnail"`
		Links []struct {
			Href string `xml:"href,attr"`
			Rel  string `xml:"rel,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

var dateLayouts = []string{time.RFC1123Z, time.RFC1123, time.RFC3339, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2006-01-02T15:04:05Z07:00"}

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range dateLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// Fetch implements Fetcher: every non-disabled feed for the game, merged.
// One failing feed doesn't fail the others.
func (f *FeedFetcher) Fetch(ctx context.Context, gameKey string, _ int) ([]Item, error) {
	feeds := f.FeedsFor(gameKey)
	if len(feeds) == 0 {
		return nil, nil
	}
	var active []Feed
	for _, fd := range feeds {
		if f.Disabled == nil || !f.Disabled(fd.ID) {
			active = append(active, fd)
		}
	}
	// Six at a time: a game's sources are checked in parallel, so the
	// launch briefing completes quickly; each one advances the loading bar.
	prog := ProgressFrom(ctx)
	prog.Add(len(active))
	type res struct {
		items []Item
		err   error
	}
	type done struct {
		i int
		res
	}
	ch := make(chan done, len(active))
	sem := make(chan struct{}, 6)
	for i, fd := range active {
		safe.Go("feed "+fd.Name, func() {
			r := done{i: i}
			defer func() { ch <- r }() // sent even after a recovered panic
			sem <- struct{}{}
			defer func() { <-sem }()
			r.items, r.err = f.fetchOne(ctx, gameKey, fd)
			if r.err != nil && r.err != ErrNotModified && ctx.Err() == nil && f.OnError != nil {
				f.OnError(gameKey, fd, r.err)
			}
			prog.Step()
		})
	}
	// Load budget (class 7, 2026-12-15: WoW Classic took 7.4 s to open
	// because one slow site held every other source back). A player's
	// briefing shows what has arrived once LoadBudget passes; the rest
	// keep loading into the shared feed cache and OnLate redraws the
	// briefing when they're in. Background refreshes wait for everything.
	results := make([]res, len(active))
	got := make([]bool, len(active))
	n := 0
	var budget <-chan time.Time
	if !IsBackground(ctx) && f.LoadBudget > 0 {
		t := time.NewTimer(f.LoadBudget)
		defer t.Stop()
		budget = t.C
	}
wait:
	for n < len(active) {
		select {
		case d := <-ch:
			results[d.i], got[d.i] = d.res, true
			n++
		case <-budget:
			if n == 0 {
				budget = nil // nothing yet: keep waiting for the first source
				continue
			}
			break wait
		}
	}
	if late := len(active) - n; late > 0 {
		safe.Go("late feeds", func() {
			fresh := false
			for range late {
				d := <-ch
				fresh = fresh || (d.err == nil && len(d.items) > 0)
			}
			if fresh && ctx.Err() == nil && f.OnLate != nil {
				f.OnLate(gameKey)
			}
		})
	}
	var out []Item
	var lastErr error
	ok := 0
	for i, r := range results { // feed order preserved
		switch {
		case !got[i]:
			continue // still loading (load budget)
		case r.err == ErrNotModified:
			ok++
		case r.err != nil:
			lastErr = r.err
		default:
			ok++
			out = append(out, r.items...)
		}
	}
	if ok == 0 && lastErr != nil {
		return nil, lastErr
	}
	if ok > 0 && len(out) == 0 && lastErr == nil {
		return nil, ErrNotModified
	}
	return out, nil
}

// FetchFeed fetches a single feed (diagnostics / self-test).
func (f *FeedFetcher) FetchFeed(ctx context.Context, gameKey string, fd Feed) ([]Item, error) {
	return f.fetchOne(ctx, gameKey, fd)
}

// FetchRaw returns everything a feed publishes, without the per-game
// filter (source health checks: is the feed itself alive?). Reddit feeds
// are never fetched here.
func (f *FeedFetcher) FetchRaw(ctx context.Context, fd Feed) ([]Item, error) {
	if fd.Subreddit != "" {
		return nil, fmt.Errorf("reddit: link-out only")
	}
	if fd.Handle != "" {
		u, err := f.resolveHandle(ctx, fd.Handle)
		if err != nil {
			return nil, err
		}
		fd.URL = u
	}
	if fd.LinkPattern != "" {
		return f.fetchPage(ctx, fd)
	}
	return f.fetchAll(ctx, fd)
}

// reuseCached: whether a refresh reuses a feed already read instead of
// asking the site again.
//   - Always while the site asked AFKed to wait (rate limit / Retry-After).
//   - Background checks: within the 15-minute share window, or while the
//     site says its copy is still fresh.
//   - A launch or the refresh button (founder, 2026-12-11: "hitting refresh
//     should scan… or any time you launch it, the times it auto scans are
//     different"): only within the same moment (one refresh reading a feed
//     shared by several sources). Otherwise it asks the site again, with
//     If-None-Match / If-Modified-Since, so an unchanged feed costs a 304.
func reuseCached(background bool, age time.Duration, siteSaysFresh, cooling bool) bool {
	switch {
	case cooling:
		return true
	case background:
		return age < sharedTTL || siteSaysFresh
	}
	return age < playerDedupe
}

// playerDedupe: a feed read moments ago in the same player refresh.
const playerDedupe = 30 * time.Second

// sharedTTL: a feed fetched for one game is reused for others within this
// window (general sites cover every game: one request, filtered per game).
const sharedTTL = 15 * time.Minute

type rawFeed struct {
	at    time.Time
	items []Item // unfiltered, all items in the feed
}

func (f *FeedFetcher) fetchOne(ctx context.Context, gameKey string, fd Feed) ([]Item, error) {
	safe.Did("fetch " + fd.Name + " for " + gameKey)
	if fd.Handle != "" {
		u, err := f.resolveHandle(ctx, fd.Handle)
		if err != nil {
			return nil, err
		}
		fd.URL = u
	}
	if fd.Subreddit != "" {
		if items, err := f.fetchReddit(ctx, gameKey, fd); err == nil {
			return items, nil
		}
		// fall back to the subreddit's RSS feed below
	}
	f.mu.Lock()
	raw, cached := f.raw[fd.URL]
	f.mu.Unlock()
	now := time.Now()
	key := "feed:" + fd.URL
	if IsBackground(ctx) && (!DefaultSchedule.Due(key, AutoEvery(fd), now) || DefaultSchedule.Denied(hostOf(fd.URL), now)) {
		// Automatic refresh: not due yet (or the site refused automated
		// access): reuse what's cached; the briefing keeps its stored items.
		if cached {
			return f.filter(gameKey, fd, raw.items), nil
		}
		return nil, nil
	}
	if cached && reuseCached(IsBackground(ctx), now.Sub(raw.at), now.Before(DefaultPolite.FreshUntil(fd.URL)), DefaultPolite.Cooling(fd.URL)) {
		return f.filter(gameKey, fd, raw.items), nil
	}
	var all []Item
	var err error
	if fd.LinkPattern != "" {
		all, err = f.fetchPage(ctx, fd)
	} else {
		all, err = f.fetchAll(ctx, fd)
	}
	if err == nil || err == ErrNotModified {
		DefaultSchedule.MarkContent(key, now, ItemsHash(all), err == ErrNotModified)
	}
	if err == ErrNotModified && cached {
		// Not modified since the last read: the cached items are current
		// for every game (fixes: only the first game got a shared site's news).
		f.mu.Lock()
		f.raw[fd.URL] = rawFeed{at: now, items: raw.items}
		f.mu.Unlock()
		return f.filter(gameKey, fd, raw.items), nil
	}
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	if f.raw == nil {
		f.raw = map[string]rawFeed{}
	}
	f.raw[fd.URL] = rawFeed{at: now, items: all}
	f.mu.Unlock()
	return f.filter(gameKey, fd, all), nil
}

// filter keeps a game's items from a feed: keyword match (title, or the
// game's full name early in the summary) for general sites, newest first.
func (f *FeedFetcher) filter(gameKey string, fd Feed, all []Item) []Item {
	var items []Item
	for _, it := range all {
		if len(fd.Exclude) > 0 && (MentionsAny(it.Title, fd.Exclude) || MentionsAny(Truncate(it.Summary, 200), fd.Exclude)) {
			continue // another edition of the game (e.g. Retail for WoW Forever)
		}
		if len(fd.Require) > 0 && !MentionsAny(it.Title, fd.Require) && !MentionsAny(Truncate(it.Summary, 200), fd.Require) {
			continue
		}
		if len(fd.Relevant) > 0 && !RelevantTo(it, fd.Relevant, fd.OffTopic) {
			continue
		}
		if len(fd.Keywords) > 0 && !MentionsAny(it.Title, fd.Keywords) &&
			!(len(fd.Keywords[0]) >= 6 && MentionsAny(Truncate(it.Summary, 200), fd.Keywords[:1])) {
			continue
		}
		it.GameKey = gameKey
		items = append(items, it)
	}
	max := fd.Max
	if max <= 0 {
		max = 10
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Published.After(items[j].Published) })
	if len(items) > max {
		items = items[:max]
	}
	return items
}

func (f *FeedFetcher) fetchAll(ctx context.Context, fd Feed) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fd.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AFKed/0.5 (+https://afked.ai; feed reader)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml;q=0.9, */*;q=0.5")
	f.mu.Lock()
	if v, ok := f.validator[fd.URL]; ok {
		if v[0] != "" {
			req.Header.Set("If-None-Match", v[0])
		}
		if v[1] != "" {
			req.Header.Set("If-Modified-Since", v[1])
		}
	}
	f.mu.Unlock()
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, ErrNotModified
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", fd.Name, resp.StatusCode)
	}
	if et, lm := resp.Header.Get("ETag"), resp.Header.Get("Last-Modified"); et != "" || lm != "" {
		f.mu.Lock()
		if f.validator == nil {
			f.validator = map[string][2]string{}
		}
		f.validator[fd.URL] = [2]string{et, lm}
		f.mu.Unlock()
	}
	doc, err := decodeFeed(resp.Body, feedCap)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fd.Name, err)
	}
	return ParseFeedItems(doc, "", fd), nil
}

// ErrNotAFeed: the site answered with a web page, not its feed.
var ErrNotAFeed = errors.New("site answered with a web page, not its feed (often a bot check)")

var reHTMLPage = regexp.MustCompile(`(?is)^\s*(\xef\xbb\xbf)?\s*(<!doctype\s+html|<html[\s>]|<head[\s>]|<body[\s>])`)

// feedCap: the most of one feed AFKed reads (a memory bound, not a
// freshness one).
const feedCap = 4 << 20

// decodeFeed reads a feed's items one at a time, up to limit bytes. A feed
// longer than the cap keeps every complete item before it, newest first in
// every feed AFKed reads: PC Gamer's RSS carries each article's full text
// and passed 4 MB, so every check failed with "request body too large" and
// its news reached no game (109 of 109 in QA's log, v0.95.0). Only a feed
// with no complete item is an error.
func decodeFeed(body io.Reader, limit int64) (rssDoc, error) {
	var doc rssDoc
	// A web page where the feed should be (a bot check or an error page:
	// Minecraft.net to CI's Windows runner, v0.95.2-RC3) says so, instead
	// of an XML syntax error.
	br := bufio.NewReader(io.LimitReader(body, limit))
	if head, _ := br.Peek(512); reHTMLPage.Match(head) {
		return doc, ErrNotAFeed
	}
	dec := xml.NewDecoder(br)
	dec.Strict = false
	dec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	for {
		tok, err := dec.Token()
		if err != nil {
			if err == io.EOF || len(doc.Channel.Items)+len(doc.Entries) > 0 {
				return doc, nil // the end, or the cap after whole items
			}
			return doc, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		var derr error
		ni, ne := len(doc.Channel.Items), len(doc.Entries)
		switch se.Name.Local {
		case "item":
			derr = dec.DecodeElement(&doc.Channel.Items, &se) // appends one
		case "entry":
			derr = dec.DecodeElement(&doc.Entries, &se)
		default:
			continue
		}
		if derr != nil {
			// The cap fell inside this item: drop it, keep the ones before.
			doc.Channel.Items, doc.Entries = doc.Channel.Items[:ni], doc.Entries[:ne]
			if len(doc.Channel.Items)+len(doc.Entries) > 0 {
				return doc, nil
			}
			return doc, derr
		}
	}
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// MentionsAny reports whether text mentions any keyword as whole words
// (case-insensitive): "Overwatch 2 patch" mentions "Overwatch 2"; "Rusty"
// does not mention "Rust".
// RelevantTo: the item's title names the game, or its description does and
// its title doesn't name another game.
func RelevantTo(it Item, terms, other []string) bool {
	if len(other) > 0 && MentionsAny(it.Title, other) {
		return false // about (or also about) another game: excluded
	}
	if MentionsAny(it.Title, terms) {
		return true
	}
	return MentionsAny(Truncate(it.Summary, 600), terms)
}

func MentionsAny(text string, keywords []string) bool {
	t := " " + normWords(text) + " "
	for _, k := range keywords {
		if k = normWords(k); k != "" && strings.Contains(t, " "+k+" ") {
			return true
		}
		// A hashtag runs a name's words together (#escapefromtarkov).
		if c := strings.ReplaceAll(k, " ", ""); c != k && len(c) >= 8 && strings.Contains(t, " "+c+" ") {
			return true
		}
	}
	return false
}

func normWords(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// ParseFeedItems converts a parsed feed to items (exported for tests).
func ParseFeedItems(doc rssDoc, gameKey string, fd Feed) []Item {
	var out []Item
	add := func(id, title, link, desc, full, img string, pub time.Time, cats []string) {
		title = CleanText(title)
		link = strings.TrimSpace(link)
		if title == "" || !strings.HasPrefix(link, "http") {
			return
		}
		if id == "" {
			id = link
		}
		body := CleanText(strings.ReplaceAll(desc, "Continue reading »", ""))
		cat := Classify(title, body, cats)
		if fd.Kind == "video" {
			cat = CatVideo
		}
		out = append(out, Item{
			ID: fd.ID + ":" + id, GameKey: gameKey, Title: title, Summary: Excerpt(body),
			URL: link, Source: fd.Name, Publisher: fd.Name, Category: cat, Published: pub,
			Official:   fd.Kind == "official",
			Kind:       fd.Kind,
			Role:       fd.Role,
			Highlights: ExtractHighlights(firstNonEmpty(full, desc), HighlightLimit(cat, title)),
			Dated: func() []string {
				if fd.Kind == "official" || fd.Role == "official" {
					return ExtractDated(firstNonEmpty(full, desc))
				}
				return nil
			}(),
			Groups:  ExtractGroups(firstNonEmpty(full, desc)),
			Image:   firstNonEmpty(img, FirstImage(full+" "+desc)),
			Loadout: ExtractLoadout(title, firstNonEmpty(full, desc)),
			Talents: ExtractTalents(firstNonEmpty(full, desc)),
			Chapters: func() []Chapter {
				if fd.Kind == "video" {
					return ExtractChapters(firstNonEmpty(desc, full))
				}
				return nil
			}(),
			Discord: DiscordInvites(full + " " + desc),
			LoadoutName: func() string {
				if ExtractLoadout(title, firstNonEmpty(full, desc)) != nil {
					return LoadoutName(title)
				}
				return ""
			}(),
		})
	}
	for _, it := range doc.Channel.Items {
		img := ""
		for _, t := range it.Thumbs {
			if img = CleanImageURL(t.URL); img != "" {
				break
			}
		}
		for _, mc := range it.MediaContent {
			if img != "" {
				break
			}
			if mc.Medium == "image" || strings.HasPrefix(mc.Type, "image/") || (mc.Medium == "" && mc.Type == "") {
				img = CleanImageURL(mc.URL)
			}
		}
		for _, e := range it.Enclosure {
			if img == "" && strings.HasPrefix(e.Type, "image/") {
				img = CleanImageURL(e.URL)
			}
		}
		add(strings.TrimSpace(it.GUID), it.Title, it.Link, it.Desc, it.Content, img, parseDate(it.PubDate), it.Category)
	}
	for _, e := range doc.Entries {
		link := ""
		for _, l := range e.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				link = l.Href
				break
			}
		}
		pub := parseDate(e.Publish)
		if pub.IsZero() {
			pub = parseDate(e.Updated)
		}
		desc := e.Summary
		if desc == "" {
			desc = e.Group.Desc
		}
		img := ""
		for _, t := range append(e.Group.Thumbs, e.Thumbs...) {
			if img = CleanImageURL(t.URL); img != "" {
				break
			}
		}
		n0 := len(out)
		add(e.ID, e.Title, link, desc, e.Content, img, pub, nil)
		if len(out) > n0 && (strings.Contains(link, "youtube.com/") || e.Group.Community.Stats.Views > 0) {
			v := &out[len(out)-1]
			v.Views = e.Group.Community.Stats.Views
			v.Channel = strings.TrimSpace(e.Author.Name)
			if strings.HasPrefix(e.Author.URI, "https://www.youtube.com/") {
				v.ChannelURL = e.Author.URI
			}
			v.Kind, v.Category = "video", CatVideo
			if v.Channel != "" {
				v.Source = v.Channel
				v.Publisher = "YouTube · " + v.Channel
			}
		}
	}
	return out
}

var reChannelID = regexp.MustCompile(`(?:"channelId":"|youtube\.com/channel/)(UC[A-Za-z0-9_-]{22})`)

// resolveHandle turns a creator handle into the channel's public video
// feed. The handle page is read once per run (an identifier lookup, not
// content); the result is kept in memory.
func (f *FeedFetcher) resolveHandle(ctx context.Context, handle string) (string, error) {
	handle = "@" + strings.TrimPrefix(handle, "@")
	f.mu.Lock()
	if u, ok := f.handles[handle]; ok {
		f.mu.Unlock()
		return u, nil
	}
	f.mu.Unlock()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.youtube.com/"+handle, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AFKed/0.10")
	req.Header.Set("Accept-Language", "en-US,en;q=0.8")
	req.AddCookie(&http.Cookie{Name: "CONSENT", Value: "YES+1"})
	resp, err := f.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("YouTube %s: HTTP %d", handle, resp.StatusCode)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	m := reChannelID.FindSubmatch(body)
	if m == nil {
		return "", fmt.Errorf("YouTube %s: channel not found", handle)
	}
	u := "https://www.youtube.com/feeds/videos.xml?channel_id=" + string(m[1])
	f.mu.Lock()
	if f.handles == nil {
		f.handles = map[string]string{}
	}
	f.handles[handle] = u
	f.mu.Unlock()
	return u, nil
}

func hostOf(u string) string {
	if pu, err := url.Parse(u); err == nil {
		return strings.ToLower(pu.Hostname())
	}
	return ""
}

// reChangeList: a headline announcing a list of changes (hotfixes,
// buffs and nerfs, balance or tuning changes), whatever its category.
var reChangeList = regexp.MustCompile(`(?i)\b(hotfix(es)?|patch notes?|buffs?|buffed|nerfs?|nerfed|balance (changes?|update)|changes|adjustments|tuning|reworks?|reworked)\b`)

// HighlightLimit: how many lines to keep from an article. A list of
// changes keeps up to 10 like patch notes, so no change is cut off
// (founder, 2026-12-11: "Mage and Priest Shields Buffed in Latest
// Hotfixes" lost Warlock Drain Life at the 4-line limit for news).
func HighlightLimit(cat Category, title string) int {
	if cat == CatPatch || reChangeList.MatchString(title) {
		return 10
	}
	return 4
}
