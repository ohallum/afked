package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Reddit's public listing JSON carries what RSS lacks: score, comment
// count, flair, developer flair and whether a post is a clip or image.
// Founder decision 2026-12-06: public community info is in scope; see
// docs/SOURCES.md for the terms note and kill switch ("reddit").

var reDevAuthor = regexp.MustCompile(`(?i)\b(riot|blizzard|bungie|valve|developer|dev|activision|treyarch|infinity ward|raven|respawn|epic games|ggg|grinding gear|community manager|cm|official|mojang|bethesda|ubisoft|ea|dice|hoyoverse|capcom|digital extremes|arrowhead)\b`)
var reMediaDomain = regexp.MustCompile(`(?i)(v\.redd\.it|i\.redd\.it|youtube\.com|youtu\.be|streamable\.com|clips\.twitch\.tv|twitch\.tv|medal\.tv|imgur\.com|gfycat)`)

type RedditListing struct {
	Data struct {
		Children []struct {
			Data struct {
				ID          string  `json:"id"`
				Title       string  `json:"title"`
				Permalink   string  `json:"permalink"`
				Created     float64 `json:"created_utc"`
				Score       int     `json:"score"`
				Comments    int     `json:"num_comments"`
				Flair       string  `json:"link_flair_text"`
				AuthorFlair string  `json:"author_flair_text"`
				Distinguish string  `json:"distinguished"`
				IsVideo     bool    `json:"is_video"`
				Hint        string  `json:"post_hint"`
				Domain      string  `json:"domain"`
				Selftext    string  `json:"selftext"`
				Over18      bool    `json:"over_18"`
				Stickied    bool    `json:"stickied"`
				Sub         string  `json:"subreddit"`
				Thumbnail   string  `json:"thumbnail"`
				Preview     struct {
					Images []struct {
						Source      redditImg   `json:"source"`
						Resolutions []redditImg `json:"resolutions"`
					} `json:"images"`
				} `json:"preview"`
			} `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

func (f *FeedFetcher) fetchReddit(ctx context.Context, gameKey string, fd Feed) ([]Item, error) {
	u := fmt.Sprintf("https://www.reddit.com/r/%s/top.json?t=week&limit=40&raw_json=1", fd.Subreddit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "windows:ai.afked.desktop:0.8 (by AFKed; local feed reader)")
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", fd.Name, resp.StatusCode)
	}
	var l RedditListing
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 6<<20)).Decode(&l); err != nil {
		return nil, fmt.Errorf("%s: %w", fd.Name, err)
	}
	items := ParseRedditListing(l, gameKey, fd)
	if !IsBackground(ctx) { // comment TL;DRs only when someone is looking
		f.addTLDRs(ctx, fd.Subreddit, items)
	}
	return items, nil
}

// addTLDRs reads the top comments of the most discussed text posts (at most
// three per subreddit per refresh) and keeps the most useful upvoted lines.
func (f *FeedFetcher) addTLDRs(ctx context.Context, sub string, items []Item) {
	idx := []int{}
	for i, it := range items {
		if it.Comments >= 25 && !it.Media {
			idx = append(idx, i)
		}
	}
	sort.SliceStable(idx, func(a, b int) bool { return items[idx[a]].Comments > items[idx[b]].Comments })
	if len(idx) > 3 {
		idx = idx[:3]
	}
	for _, i := range idx {
		u := fmt.Sprintf("https://www.reddit.com/r/%s/comments/%s.json?sort=top&limit=12&depth=1&raw_json=1", sub, items[i].PostID)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "windows:ai.afked.desktop:0.10 (by AFKed; local feed reader)")
		resp, err := f.Client.Do(req)
		if err != nil {
			continue
		}
		var thread []struct {
			Data struct {
				Children []struct {
					Kind string `json:"kind"`
					Data struct {
						Body     string `json:"body"`
						Score    int    `json:"score"`
						Author   string `json:"author"`
						Stickied bool   `json:"stickied"`
					} `json:"data"`
				} `json:"children"`
			} `json:"data"`
		}
		if resp.StatusCode == http.StatusOK {
			_ = json.NewDecoder(io.LimitReader(resp.Body, 3<<20)).Decode(&thread)
		}
		resp.Body.Close()
		if len(thread) < 2 {
			continue
		}
		var cs []RedditComment
		for _, c := range thread[1].Data.Children {
			if c.Kind == "t1" {
				cs = append(cs, RedditComment{Body: c.Data.Body, Score: c.Data.Score, Author: c.Data.Author, Stickied: c.Data.Stickied})
			}
		}
		items[i].TLDR, items[i].TLDRVotes = CommentTLDR(cs, items[i].Engagement)
	}
}

// RedditComment is one top-level comment.
type RedditComment struct {
	Body     string
	Score    int
	Author   string
	Stickied bool
}

// CommentTLDR picks up to three useful lines from well-upvoted comments
// (at least 20 points and 3% of the post's score), best comments first.
// Lines are verbatim; nothing is paraphrased or invented.
func CommentTLDR(cs []RedditComment, postScore int) ([]string, int) {
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Score > cs[j].Score })
	floor := postScore * 3 / 100
	if floor < 20 {
		floor = 20
	}
	var out []string
	top := 0
	seen := map[string]bool{}
	for _, c := range cs {
		if c.Stickied || c.Score < floor || strings.EqualFold(c.Author, "AutoModerator") || c.Body == "[deleted]" || c.Body == "[removed]" {
			continue
		}
		lines := ExtractHighlights(c.Body, 1)
		if len(lines) == 0 {
			lines = firstSentence(c.Body)
		}
		for _, h := range lines {
			k := strings.ToLower(h)
			if len(out) < 3 && !seen[k] && len(h) >= 25 {
				seen[k] = true
				out = append(out, h)
				if top == 0 {
					top = c.Score
				}
			}
		}
	}
	return out, top
}

// ParseRedditListing converts a listing to items (exported for tests).
func ParseRedditListing(l RedditListing, gameKey string, fd Feed) []Item {
	var out []Item
	for _, c := range l.Data.Children {
		p := c.Data
		if p.Over18 || p.Title == "" || p.Permalink == "" {
			continue
		}
		body := CleanText(p.Selftext)
		it := Item{
			ID: "reddit:" + p.ID, GameKey: gameKey, PostID: p.ID, Title: CleanText(p.Title),
			Summary: Truncate(body, 260), URL: "https://www.reddit.com" + p.Permalink,
			Source: "r/" + p.Sub, Publisher: "r/" + p.Sub, Published: time.Unix(int64(p.Created), 0),
			Kind: "community", Role: "community", Engagement: p.Score, Comments: p.Comments,
			Flair:   strings.TrimSpace(p.Flair),
			DevPost: p.Distinguish == "admin" || (p.AuthorFlair != "" && reDevAuthor.MatchString(p.AuthorFlair)),
			Media:   p.IsVideo || strings.HasPrefix(p.Hint, "image") || strings.Contains(p.Hint, "video") || reMediaDomain.MatchString(p.Domain),
		}
		if it.Source == "r/" {
			it.Source, it.Publisher = fd.Name, fd.Name
		}
		it.Category = Classify(it.Title, body, nil)
		if len(p.Preview.Images) > 0 {
			im := p.Preview.Images[0]
			pick := im.Source
			for _, r := range im.Resolutions { // smallest that is still sharp
				if r.Width >= 320 {
					pick = r
					break
				}
			}
			it.Image = CleanImageURL(pick.URL)
		}
		if it.Image == "" {
			it.Image = CleanImageURL(p.Thumbnail) // "self"/"default" are rejected
		}
		if body != "" {
			it.Highlights = ExtractHighlights(p.Selftext, 3)
		}
		out = append(out, it)
	}
	// Keep what the community actually lifted: at least 5% of the week's
	// top score (and 20 points), so a busy sub's noise stays out.
	top := 0
	for _, it := range out {
		if it.Engagement > top {
			top = it.Engagement
		}
	}
	floor := top / 20
	if floor < 20 {
		floor = 20
	}
	kept := out[:0]
	for _, it := range out {
		if it.Engagement >= floor || it.DevPost {
			kept = append(kept, it)
		}
	}
	out = kept
	max := fd.Max
	if max <= 0 {
		max = 15
	}
	if len(out) > max { // listing is already ordered by score
		out = out[:max]
	}
	return out
}

type redditImg struct {
	URL   string `json:"url"`
	Width int    `json:"width"`
}

var reSentEnd = regexp.MustCompile(`([.!?])\s+`)

// firstSentence: a comment's opening sentence when it carries substance.
func firstSentence(body string) []string {
	t := CleanText(body)
	if loc := reSentEnd.FindStringIndex(t); loc != nil {
		t = t[:loc[0]+1]
	}
	t = strings.TrimSpace(t)
	if len(t) < 25 || len(t) > 240 {
		return nil
	}
	return []string{t}
}
