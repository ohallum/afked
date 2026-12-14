// Command creatorsnap builds each game's "top creators this month" list
// (Creators tab, founder 2026-12-10: "a scroll down of say the top 25")
// from the YouTube Data API's free quota, in CI only. Players' PCs never
// call the API: the result is committed to internal/catalog/top_creators.json
// and shipped with the app, like the verified Discord list.
//
//	YT_API_KEY=... go run ./cmd/creatorsnap
//
// Quota: one search.list (100 units) and one videos.list (1 unit) per game.
// Each run spends at most -budget units (default 2,500 of the free 10,000,
// per day) and continues where the last run stopped, so with two runs a
// week every game refreshes weekly. Off until the founder adds the key.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
)

type creator struct {
	Name    string    `json:"name"`
	Channel string    `json:"channel"` // YouTube channel ID
	Views   int       `json:"views"`
	Videos  int       `json:"videos"`
	Latest  time.Time `json:"latest"`
}

type file struct {
	Note    string               `json:"_note"`
	Updated string               `json:"updated"`
	Window  int                  `json:"windowDays"`
	Cursor  int                  `json:"cursor"` // next game index to refresh
	Games   map[string][]creator `json:"games"`
}

func main() {
	path := flag.String("out", "internal/catalog/top_creators.json", "output file")
	budget := flag.Int("budget", 2500, "quota units to spend this run (the daily 10,000 is shared with videosnap: see cmd/videosnap)")
	flag.Parse()
	key := os.Getenv("YT_API_KEY")
	if key == "" {
		fmt.Println("YT_API_KEY not set: nothing to do (off until the founder adds a free YouTube Data API key)")
		return
	}
	cat, err := catalog.Load()
	if err != nil {
		panic(err)
	}
	var f file
	if b, err := os.ReadFile(*path); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	if f.Games == nil {
		f.Games = map[string][]creator{}
	}
	f.Note = "Top YouTube creators per game over the last 30 days (views of their videos about the game). Written by cmd/creatorsnap in CI; do not edit by hand."
	f.Window = 30
	since := time.Now().AddDate(0, 0, -30).UTC().Format(time.RFC3339)
	spent, done := 0, 0
	n := len(cat.Games)
	for i := 0; i < n && spent+101 <= *budget; i++ {
		g := cat.Games[(f.Cursor+i)%n]
		cs, err := topCreators(key, cat, &g, since)
		spent += 101
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", g.Name, err)
			if strings.Contains(err.Error(), "403") {
				break // quota exhausted: stop, keep what we have
			}
			continue
		}
		f.Games[g.ID] = cs
		done++
		fmt.Printf("%s: %d creators\n", g.Name, len(cs))
	}
	f.Cursor = (f.Cursor + done) % n
	f.Updated = time.Now().UTC().Format("2006-01-02")
	b, _ := json.MarshalIndent(f, "", " ")
	if err := os.WriteFile(*path, append(b, '\n'), 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("%d games refreshed, ~%d quota units\n", done, spent)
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

func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func topCreators(key string, cat *catalog.Catalog, g *catalog.Game, since string) ([]creator, error) {
	q := url.Values{"part": {"snippet"}, "type": {"video"}, "order": {"viewCount"}, "maxResults": {"50"},
		"q": {g.Name}, "publishedAfter": {since}, "relevanceLanguage": {"en"}, "safeSearch": {"moderate"}, "key": {key}}
	var s struct {
		Items []struct {
			ID      struct{ VideoID string } `json:"id"`
			Snippet struct {
				Title, ChannelTitle, ChannelID string
				PublishedAt                    time.Time
			}
		}
	}
	if err := get("https://www.googleapis.com/youtube/v3/search?"+q.Encode(), &s); err != nil {
		return nil, err
	}
	base := strings.ToLower(strings.SplitN(g.Name, ":", 2)[0])
	official := map[string]bool{norm(g.Name): true}
	for _, y := range g.YouTube {
		official[norm(y)] = true
	}
	type vid struct {
		ch, title string
		at        time.Time
	}
	vids := map[string]vid{}
	var ids []string
	for _, it := range s.Items {
		t := it.Snippet.Title
		if !strings.Contains(strings.ToLower(t), base) || cat.OffTopic(g.ID, t) {
			continue // must be about this game
		}
		ct := norm(it.Snippet.ChannelTitle)
		if official[ct] || strings.Contains(ct, "official") {
			continue // studios and official channels aren't creators
		}
		vids[it.ID.VideoID] = vid{it.Snippet.ChannelID + "\x00" + it.Snippet.ChannelTitle, t, it.Snippet.PublishedAt}
		ids = append(ids, it.ID.VideoID)
	}
	views := map[string]int{}
	if len(ids) > 0 {
		var st struct {
			Items []struct {
				ID         string
				Statistics struct{ ViewCount string }
			}
		}
		if err := get("https://www.googleapis.com/youtube/v3/videos?part=statistics&id="+strings.Join(ids, ",")+"&key="+url.QueryEscape(key), &st); err == nil {
			for _, it := range st.Items {
				var n int
				fmt.Sscan(it.Statistics.ViewCount, &n)
				views[it.ID] = n
			}
		}
	}
	by := map[string]*creator{}
	for id, v := range vids {
		parts := strings.SplitN(v.ch, "\x00", 2)
		c := by[parts[0]]
		if c == nil {
			c = &creator{Name: parts[1], Channel: parts[0]}
			by[parts[0]] = c
		}
		c.Views += views[id]
		c.Videos++
		if v.at.After(c.Latest) {
			c.Latest = v.at
		}
	}
	var out []creator
	for _, c := range by {
		out = append(out, *c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Views != out[j].Views {
			return out[i].Views > out[j].Views
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > 25 {
		out = out[:25]
	}
	return out, nil
}
