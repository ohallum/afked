package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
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
	return ParseRedditListing(l, gameKey, fd), nil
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
			ID: "reddit:" + p.ID, GameKey: gameKey, Title: CleanText(p.Title),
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
		if body != "" {
			it.Highlights = ExtractHighlights(p.Selftext, 3)
		}
		out = append(out, it)
	}
	max := fd.Max
	if max <= 0 {
		max = 15
	}
	if len(out) > max { // listing is already ordered by score
		out = out[:max]
	}
	return out
}
