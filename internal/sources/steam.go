package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// SteamNews fetches official announcements via Valve's public
// ISteamNews/GetNewsForApp endpoint. No API key is needed for this method.
//
// Only official developer posts are kept (Steam's "Community Announcements"
// feed, feed_type 1). Third-party press articles that Steam aggregates are
// dropped: they are someone else's editorial content, and official posts are
// what players actually need. See docs/SOURCES.md.
type SteamNews struct {
	BaseURL string // default https://api.steampowered.com
	Client  *http.Client
	Count   int // items requested per game
	// NewsApp maps a game's Steam app to the app its news is posted under
	// (Black Ops 7 is a DLC of Call of Duty HQ, whose news covers it).
	NewsApp func(appID int) int

	mu        sync.Mutex
	validator map[int][2]string // appID -> {ETag, Last-Modified} for conditional GET
}

// NewSteamNews returns a client with conservative defaults.
func NewSteamNews() *SteamNews {
	return &SteamNews{
		BaseURL: "https://api.steampowered.com",
		Client:  PoliteClient(10 * time.Second),
		Count:   15,
	}
}

// Name implements Fetcher.
func (s *SteamNews) Name() string { return "Steam News" }

// Covers implements the coverage check: Steam games only.
func (s *SteamNews) Covers(_ string, appID int) bool { return appID != 0 }

type steamResp struct {
	AppNews struct {
		AppID     int `json:"appid"`
		NewsItems []struct {
			GID           string   `json:"gid"`
			Title         string   `json:"title"`
			URL           string   `json:"url"`
			IsExternalURL bool     `json:"is_external_url"`
			Author        string   `json:"author"`
			Contents      string   `json:"contents"`
			FeedLabel     string   `json:"feedlabel"`
			Date          int64    `json:"date"`
			FeedName      string   `json:"feedname"`
			FeedType      int      `json:"feed_type"`
			Tags          []string `json:"tags"`
		} `json:"newsitems"`
	} `json:"appnews"`
}

// Fetch implements Fetcher.
func (s *SteamNews) Fetch(ctx context.Context, gameKey string, appID int) (ret []Item, retErr error) {
	if appID == 0 {
		return nil, nil
	}
	if s.NewsApp != nil {
		if m := s.NewsApp(appID); m != 0 {
			appID = m
		}
	}
	// Automatic refresh: Steam news at most hourly (founder, 2026-12-11).
	key := "steam:" + strconv.Itoa(appID)
	if IsBackground(ctx) && !DefaultSchedule.Due(key, EveryNews, time.Now()) {
		return nil, ErrNotModified // the stored news is current enough
	}
	defer func() {
		if retErr == nil || retErr == ErrNotModified {
			DefaultSchedule.MarkContent(key, time.Now(), ItemsHash(ret), retErr == ErrNotModified)
		}
	}()
	q := url.Values{}
	q.Set("appid", strconv.Itoa(appID))
	q.Set("count", strconv.Itoa(s.Count))
	// Full text (maxlength=0): with a length limit Steam strips the markup
	// itself and glues headings to sentences ("WARZONEEVENTSWar on…", seen on
	// the founder's PC). We clean and shorten it ourselves.
	q.Set("maxlength", "0")
	q.Set("feeds", "steam_community_announcements")
	q.Set("format", "json")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/ISteamNews/GetNewsForApp/v2/?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AFKed/0.3 (+https://afked.ai; local desktop app)")
	s.mu.Lock()
	if v, ok := s.validator[appID]; ok {
		if v[0] != "" {
			req.Header.Set("If-None-Match", v[0])
		}
		if v[1] != "" {
			req.Header.Set("If-Modified-Since", v[1])
		}
	}
	s.mu.Unlock()
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, ErrNotModified
	}
	if et, lm := resp.Header.Get("ETag"), resp.Header.Get("Last-Modified"); et != "" || lm != "" {
		s.mu.Lock()
		if s.validator == nil {
			s.validator = map[int][2]string{}
		}
		s.validator[appID] = [2]string{et, lm}
		s.mu.Unlock()
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("steam news: HTTP %d", resp.StatusCode)
	}
	var r steamResp
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 8<<20)).Decode(&r); err != nil {
		return nil, fmt.Errorf("steam news: %w", err)
	}
	var out []Item
	for _, n := range r.AppNews.NewsItems {
		if n.FeedType != 1 && n.FeedName != "steam_community_announcements" {
			continue
		}
		body := CleanText(n.Contents)
		title := CleanText(n.Title)
		if title == "" {
			continue
		}
		out = append(out, Item{
			ID:         "steam:" + n.GID,
			GameKey:    gameKey,
			Title:      title,
			Summary:    Excerpt(body),
			URL:        n.URL,
			Source:     "Steam News",
			Publisher:  n.FeedLabel,
			Category:   Classify(title, body, n.Tags),
			Published:  time.Unix(n.Date, 0),
			Official:   true,
			Kind:       "official",
			Highlights: ExtractHighlights(n.Contents, 12), // patch notes: keep the full change list
			Image:      FirstImage(n.Contents),
			Discord:    DiscordInvites(n.Contents),
		})
	}
	return out, nil
}
