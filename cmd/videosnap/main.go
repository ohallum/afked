// Command videosnap builds the daily "top videos this week" snapshot for
// every catalog game from the YouTube Data API (any creator, ranked by
// views), so the desktop app needs no API key and makes no API calls.
//
//	YT_API_KEY=... go run ./cmd/videosnap -out snapshot/
//
// Quota: search.list (100 units) + videos.list (1 unit) per game: ~7,500 of
// the free 10,000 units/day for 74 games. Runs once a day in CI (see
// .github/workflows/videos.yml); OFF until the founder approves the key and
// the public host for the JSON (docs/proposals/top-videos.md).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
)

// Video is one entry in a game's snapshot (the app reads this format).
type Video struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Channel   string    `json:"channel"`
	Views     int       `json:"views"`
	Published time.Time `json:"published"`
	Thumb     string    `json:"thumb"`
}

func main() {
	out := flag.String("out", "snapshot", "output folder")
	only := flag.String("game", "", "one catalog game ID (testing)")
	flag.Parse()
	key := os.Getenv("YT_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "YT_API_KEY not set: nothing to do (feature off until the founder approves a key)")
		return
	}
	cat, err := catalog.Load()
	if err != nil {
		panic(err)
	}
	os.MkdirAll(*out, 0o755)
	since := time.Now().AddDate(0, 0, -7).UTC().Format(time.RFC3339)
	for _, g := range cat.Games {
		if *only != "" && g.ID != *only {
			continue
		}
		vids, err := top(key, g.Name, since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", g.Name, err)
			continue
		}
		b, _ := json.MarshalIndent(vids, "", " ")
		os.WriteFile(filepath.Join(*out, g.ID+".json"), b, 0o644)
		fmt.Printf("%s: %d videos\n", g.Name, len(vids))
	}
}

func get(u string, v any) error {
	resp, err := http.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func top(key, game, since string) ([]Video, error) {
	q := url.Values{"part": {"snippet"}, "type": {"video"}, "order": {"viewCount"}, "maxResults": {"15"},
		"q": {game}, "publishedAfter": {since}, "relevanceLanguage": {"en"}, "safeSearch": {"moderate"}, "key": {key}}
	var s struct {
		Items []struct {
			ID      struct{ VideoID string } `json:"id"`
			Snippet struct {
				Title, ChannelTitle string
				PublishedAt         time.Time
				Thumbnails          map[string]struct{ URL string }
			}
		}
	}
	if err := get("https://www.googleapis.com/youtube/v3/search?"+q.Encode(), &s); err != nil {
		return nil, err
	}
	var ids []string
	byID := map[string]*Video{}
	var out []Video
	for _, it := range s.Items {
		// The game must be in the title: search also returns loosely related videos.
		if !strings.Contains(strings.ToLower(it.Snippet.Title), strings.ToLower(strings.SplitN(game, ":", 2)[0])) {
			continue
		}
		th := it.Snippet.Thumbnails["high"].URL
		if th == "" {
			th = it.Snippet.Thumbnails["medium"].URL
		}
		out = append(out, Video{ID: it.ID.VideoID, Title: it.Snippet.Title, Channel: it.Snippet.ChannelTitle, Published: it.Snippet.PublishedAt, Thumb: th})
		ids = append(ids, it.ID.VideoID)
	}
	for i := range out {
		byID[out[i].ID] = &out[i]
	}
	if len(ids) > 0 {
		var st struct {
			Items []struct {
				ID         string
				Statistics struct{ ViewCount string }
			}
		}
		u := "https://www.googleapis.com/youtube/v3/videos?part=statistics&id=" + strings.Join(ids, ",") + "&key=" + url.QueryEscape(key)
		if err := get(u, &st); err == nil {
			for _, it := range st.Items {
				if v := byID[it.ID]; v != nil {
					fmt.Sscan(it.Statistics.ViewCount, &v.Views)
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Views > out[j].Views })
	if len(out) > 10 {
		out = out[:10]
	}
	return out, nil
}
