// Command videosnap builds the daily "top videos this week" snapshot for
// every catalog game from the YouTube Data API (any creator, ranked by
// views), so the desktop app needs no API key and makes no API calls.
//
//	YT_API_KEY=... go run ./cmd/videosnap -out snapshot/
//
// Quota: one search and one videos.list per game. YouTube allows 100
// searches a day, so each run refreshes half the catalog (every game is at
// most two days old) and stops at 95. Runs once a day in CI
// (.github/workflows/videos.yml), publishing site/public/data/top-videos.json
// on afked.ai; the app reads that file (sources.TopVideos).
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
	"afked/internal/sources"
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
	out := flag.String("out", "site/public/data/top-videos.json", "the published file (all games)")
	only := flag.String("game", "", "one catalog game ID (testing)")
	flag.Parse()
	key := os.Getenv("YT_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "YT_API_KEY not set: nothing to do")
		return
	}
	cat, err := catalog.Load()
	if err != nil {
		panic(err)
	}
	// Keep what earlier days found: each run refreshes half the catalog
	// (YouTube allows 100 searches a day; the catalog has more games), so
	// every game is at most two days old.
	file := sources.TopVideoFile{}
	if b, err := os.ReadFile(*out); err == nil {
		json.Unmarshal(b, &file)
	}
	now := time.Now().UTC()
	since := now.AddDate(0, 0, -7).Format(time.RFC3339)
	half := now.YearDay() % 2
	searches := 0
	for i, g := range cat.Games {
		if *only != "" && g.ID != *only {
			continue
		}
		if *only == "" && i%2 != half {
			continue
		}
		if searches >= 95 {
			fmt.Fprintln(os.Stderr, "95 searches today: the rest wait for tomorrow")
			break
		}
		searches++
		vids, err := top(key, g.Name, matchTerms(g.Name, g.Aliases), since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", g.Name, err)
			if strings.Contains(err.Error(), "HTTP 403") {
				break // quota or key problem: stop, keep what we have
			}
			continue
		}
		set := sources.TopVideoSet{Updated: now}
		for _, v := range vids {
			set.Videos = append(set.Videos, sources.TopVideo{ID: v.ID, Title: v.Title, Channel: v.Channel, Views: v.Views, Published: v.Published, Thumb: v.Thumb})
		}
		file[g.ID] = set
		fmt.Printf("%s: %d videos\n", g.Name, len(vids))
	}
	// YouTube's terms: nothing older than 30 days is kept.
	for k, set := range file {
		if now.Sub(set.Updated) > 30*24*time.Hour {
			delete(file, k)
		}
	}
	os.MkdirAll(filepath.Dir(*out), 0o755)
	b, _ := json.Marshal(file)
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("%d games in %s (%d searches)\n", len(file), *out, searches)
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

func top(key, game string, terms []string, since string) ([]Video, error) {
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
		if !titleNames(it.Snippet.Title, terms) {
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

// matchTerms: the names a video title may use for the game. Creators write
// "CS2", "FFXIV" or "Rainbow Six Siege", not the store name, so the
// catalog's aliases count, as do the name without its brand prefix or
// edition suffix and with roman numerals as digits.
func matchTerms(name string, aliases []string) []string {
	var out []string
	add := func(s string) {
		s = strings.ToLower(strings.TrimSpace(s))
		if len(s) >= 3 {
			out = append(out, s)
		}
	}
	base := strings.SplitN(name, ":", 2)[0]
	for _, n := range append([]string{name, base}, aliases...) {
		add(n)
		t := n
		for _, p := range []string{"Tom Clancy's ", "Marvel's ", "Sid Meier's "} {
			t = strings.TrimPrefix(t, p)
		}
		for _, sfx := range []string{" DIRECTOR'S CUT", " Online", " Remastered"} {
			t = strings.TrimSuffix(t, sfx)
		}
		add(t)
		f := strings.Fields(t)
		if len(f) > 1 {
			if d, ok := roman[strings.ToUpper(f[len(f)-1])]; ok {
				add(strings.Join(f[:len(f)-1], " ") + " " + d)
			}
		}
	}
	return out
}

var roman = map[string]string{"II": "2", "III": "3", "IV": "4", "V": "5", "VI": "6", "VII": "7", "VIII": "8", "IX": "9", "X": "10", "XI": "11", "XII": "12", "XIV": "14", "XVI": "16"}

// titleNames: the title names the game as a whole word or phrase.
func titleNames(title string, terms []string) bool {
	t := " " + strings.ToLower(title) + " "
	for _, w := range terms {
		i := strings.Index(t, w)
		for i >= 0 {
			before, after := t[i-1], t[i+len(w)]
			if !isWordByte(before) && !isWordByte(after) {
				return true
			}
			j := strings.Index(t[i+1:], w)
			if j < 0 {
				break
			}
			i += 1 + j
		}
	}
	return false
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}
