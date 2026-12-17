// Command videosnap builds each game's Watch list from the YouTube Data
// API, in CI only, so the desktop app needs no key and makes no API calls
// (it reads site/public/data/top-videos.json on afked.ai).
//
//	YT_API_KEY=... go run ./cmd/videosnap [-search 30] [-budget 1500]
//
// Content plan 2026-12-14 (S2): creators first, search second.
//   - Each game's creators (catalog "creators", YouTube handles) are read
//     through their uploads playlist: channels.list once per handle
//     (cached in data/yt-channels.json), playlistItems.list per run and
//     one batched videos.list. About 1 quota unit each.
//   - A game with fewer than 3 independent creators with a video in the
//     last 14 days falls back to search.list (100 units), at most -search
//     games a run, oldest-searched first.
//   - Ranked by views; no Shorts (under 61 s), no doom or clickbait titles,
//     at most one video from the game's own channel.
//
// Quota (10,000 units a day, shared with cmd/creatorsnap): the registry
// pass costs about 400 units, so runs every 4 hours stay near 2,400; the
// daily run with -search 30 adds up to 3,000.
package main

import (
	"afked/internal/layout"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

var (
	key    string
	spent  int
	budget int
)

func main() {
	out := flag.String("out", "site/public/data/top-videos.json", "the published file (all games)")
	chFile := flag.String("channels", "data/yt-channels.json", "handle → channel cache")
	only := flag.String("game", "", "one catalog game ID (testing)")
	searchN := flag.Int("search", 0, "games that may fall back to search this run (100 units each)")
	flag.IntVar(&budget, "budget", 6000, "quota units this run may spend")
	flag.Parse()
	key = os.Getenv("YT_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "YT_API_KEY not set: nothing to do")
		return
	}
	cat, err := catalog.Load()
	if err != nil {
		panic(err)
	}
	file := sources.TopVideoFile{}
	if b, err := os.ReadFile(*out); err == nil {
		json.Unmarshal(b, &file)
	}
	chans := map[string]channel{}
	if b, err := os.ReadFile(*chFile); err == nil {
		json.Unmarshal(b, &chans)
	}
	now := time.Now().UTC()
	since := now.AddDate(0, 0, -14)

	// Games most in need of search first: no creators, then the oldest.
	type need struct {
		g       *catalog.Game
		vids    []sources.TopVideo
		indep   int
		updated time.Time
	}
	var needs []need
	for i := range cat.Games {
		g := &cat.Games[i]
		if *only != "" && g.ID != *only {
			continue
		}
		terms := matchTerms(g.Name, append(append([]string{}, g.Aliases...), g.Search...))
		var vids []sources.TopVideo
		for _, h := range g.Creators {
			if spent+3 > budget {
				break
			}
			ch, ok := chans[strings.ToLower(strings.TrimPrefix(h, "@"))]
			if !ok {
				ch = resolve(h)
				chans[strings.ToLower(strings.TrimPrefix(h, "@"))] = ch
			}
			if ch.Uploads == "" {
				continue
			}
			for _, v := range uploads(ch, since) {
				// A creator who covers several games: the video must name
				// this one (title or the start of its description).
				if !titleNames(v.Title+" "+v.desc, terms) && !ch.Dedicated(g.ID, cat) {
					continue
				}
				v.Official = isOfficial(h, ch.Title, g.Name)
				v.Via = "creator"
				vids = append(vids, v.TopVideo)
			}
		}
		vids = finish(vids)
		set := file[g.ID]
		if len(vids) > 0 || set.Updated.IsZero() {
			set = sources.TopVideoSet{Updated: now, Videos: vids}
		}
		file[g.ID] = set
		needs = append(needs, need{g, vids, independent(vids), set.Updated})
		fmt.Printf("%s: %d videos from %d creators\n", g.Name, len(vids), independent(vids))
	}
	// Search fallback for thin games.
	// The games the content audit scores first (content plan 2026-12-14),
	// then the fewest creators, then the longest since a search.
	sort.SliceStable(needs, func(i, j int) bool {
		if a, b := audited[needs[i].g.ID], audited[needs[j].g.ID]; a != b {
			return a
		}
		if needs[i].indep != needs[j].indep {
			return needs[i].indep < needs[j].indep
		}
		return needs[i].updated.Before(needs[j].updated)
	})
	searched := 0
	for _, n := range needs {
		if searched >= *searchN || spent+101 > budget {
			break
		}
		// Search where Watch would list fewer than five videos (founder,
		// 2026-12-16, QA v0.94.0: 1-3 per game), not only where creators
		// are few: their titles are often hooks, not guides.
		if n.indep >= 3 && worthy(n.vids, now) >= 5 {
			continue
		}
		searched++
		found, err := search(n.g.Name, matchTerms(n.g.Name, append(append([]string{}, n.g.Aliases...), n.g.Search...)), since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s search: %v\n", n.g.Name, err)
			if strings.Contains(err.Error(), "HTTP 403") {
				break
			}
			continue
		}
		vids := finish(append(n.vids, found...))
		file[n.g.ID] = sources.TopVideoSet{Updated: now, Videos: vids}
		fmt.Printf("%s: +search → %d videos from %d creators\n", n.g.Name, len(vids), independent(vids))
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
	os.MkdirAll(filepath.Dir(*chFile), 0o755)
	cb, _ := json.MarshalIndent(chans, "", " ")
	os.WriteFile(*chFile, cb, 0o644)
	fmt.Printf("%d games in %s; %d searches; about %d quota units\n", len(file), *out, searched, spent)
}

// channel: a creator's YouTube channel.
type channel struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Uploads string `json:"uploads"`
	Handle  string `json:"handle"`
}

// Dedicated: a creator listed for this game only (a DbD channel talks
// about DbD without naming it every time).
func (c channel) Dedicated(gameID string, cat *catalog.Catalog) bool {
	n := 0
	for _, g := range cat.Games {
		for _, h := range g.Creators {
			if strings.EqualFold(strings.TrimPrefix(h, "@"), c.Handle) {
				n++
				if g.ID != gameID && !sameFamily(g.ID, gameID, cat) {
					return false
				}
			}
		}
	}
	return n > 0
}

// sameFamily: Call of Duty's entries share creators.
func sameFamily(a, b string, cat *catalog.Catalog) bool {
	ga, gb := cat.LookupKey(a), cat.LookupKey(b)
	return ga != nil && gb != nil && strings.HasPrefix(ga.Name, "Call of Duty") && strings.HasPrefix(gb.Name, "Call of Duty")
}

type upload struct {
	sources.TopVideo
	desc string
}

func get(u string, v any, cost int) error {
	spent += cost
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

func resolve(handle string) channel {
	h := strings.TrimPrefix(handle, "@")
	c := channel{Handle: strings.ToLower(h)}
	var r struct {
		Items []struct {
			ID             string
			Snippet        struct{ Title string }
			ContentDetails struct {
				RelatedPlaylists struct{ Uploads string }
			}
		}
	}
	q := url.Values{"part": {"snippet,contentDetails"}, "forHandle": {"@" + h}, "key": {key}}
	if err := get("https://www.googleapis.com/youtube/v3/channels?"+q.Encode(), &r, 1); err != nil || len(r.Items) == 0 {
		fmt.Fprintf(os.Stderr, "handle @%s: not found\n", h)
		return c
	}
	it := r.Items[0]
	c.ID, c.Title, c.Uploads = it.ID, it.Snippet.Title, it.ContentDetails.RelatedPlaylists.Uploads
	return c
}

// uploads: a channel's videos since a time, with views and length.
func uploads(c channel, since time.Time) []upload {
	var r struct {
		Items []struct {
			Snippet struct {
				Title, Description string
				PublishedAt        time.Time
				ResourceID         struct{ VideoID string } `json:"resourceId"`
				Thumbnails         map[string]struct{ URL string }
			}
		}
	}
	q := url.Values{"part": {"snippet"}, "playlistId": {c.Uploads}, "maxResults": {"15"}, "key": {key}}
	if err := get("https://www.googleapis.com/youtube/v3/playlistItems?"+q.Encode(), &r, 1); err != nil {
		return nil
	}
	var out []upload
	for _, it := range r.Items {
		s := it.Snippet
		if s.PublishedAt.Before(since) || s.ResourceID.VideoID == "" {
			continue
		}
		th := s.Thumbnails["high"].URL
		if th == "" {
			th = s.Thumbnails["medium"].URL
		}
		d := s.Description
		if len(d) > 300 {
			d = d[:300]
		}
		out = append(out, upload{TopVideo: sources.TopVideo{ID: s.ResourceID.VideoID, Title: s.Title, Channel: c.Title, Published: s.PublishedAt, Thumb: th}, desc: d})
	}
	return out
}

// search: the most-viewed videos naming the game since a time, asked for
// guides, patches, seasons, builds and tips (founder, 2026-12-16, QA
// v0.93.9 §4: the game's name alone brought drama and clickbait). Same
// one call per game: no change to the API quota.
func search(game string, terms []string, since time.Time) ([]sources.TopVideo, error) {
	q := url.Values{"part": {"snippet"}, "type": {"video"}, "order": {"viewCount"}, "maxResults": {"25"},
		"q": {game + " guide|patch|update|season|build|tier list|tips"}, "publishedAfter": {since.Format(time.RFC3339)}, "relevanceLanguage": {"en"}, "safeSearch": {"moderate"},
		"videoDuration": {"medium"}, "key": {key}}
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
	if err := get("https://www.googleapis.com/youtube/v3/search?"+q.Encode(), &s, 100); err != nil {
		return nil, err
	}
	var out []sources.TopVideo
	for _, it := range s.Items {
		if !titleNames(it.Snippet.Title, terms) {
			continue
		}
		th := it.Snippet.Thumbnails["high"].URL
		if th == "" {
			th = it.Snippet.Thumbnails["medium"].URL
		}
		out = append(out, sources.TopVideo{ID: it.ID.VideoID, Title: it.Snippet.Title, Channel: it.Snippet.ChannelTitle,
			Published: it.Snippet.PublishedAt, Thumb: th, Via: "search", Official: isOfficial("", it.Snippet.ChannelTitle, game)})
	}
	return out, nil
}

// finish: views and length for every video (one batched call per 50),
// then the rules: no Shorts, no doom or clickbait, one official video at
// most, newest duplicates dropped, ranked by views, 10 kept.
func finish(vids []sources.TopVideo) []sources.TopVideo {
	seen := map[string]bool{}
	uniq := vids[:0]
	for _, v := range vids {
		if !seen[v.ID] {
			seen[v.ID] = true
			uniq = append(uniq, v)
		}
	}
	vids = uniq
	byID := map[string]*sources.TopVideo{}
	for i := range vids {
		byID[vids[i].ID] = &vids[i]
	}
	for i := 0; key != "" && i < len(vids); i += 50 {
		var ids []string
		for _, v := range vids[i:min(i+50, len(vids))] {
			ids = append(ids, v.ID)
		}
		var st struct {
			Items []struct {
				ID             string
				Statistics     struct{ ViewCount string }
				ContentDetails struct{ Duration string }
			}
		}
		u := "https://www.googleapis.com/youtube/v3/videos?part=statistics,contentDetails&id=" + strings.Join(ids, ",") + "&key=" + url.QueryEscape(key)
		if get(u, &st, 1) != nil {
			continue
		}
		for _, it := range st.Items {
			if v := byID[it.ID]; v != nil {
				v.Views, _ = strconv.Atoi(it.Statistics.ViewCount)
				v.Seconds = isoSeconds(it.ContentDetails.Duration)
			}
		}
	}
	var out []sources.TopVideo
	official := false
	// Watch-worthy videos first (current, informative, no drama), then by
	// views (founder, 2026-12-16: 5+ worthy videos a game; ten slots full
	// of hooks left Watch with 1-3).
	now := time.Now()
	sort.SliceStable(vids, func(i, j int) bool {
		wi := layout.WatchWorthy(vids[i].Title, vids[i].Channel, vids[i].Official, vids[i].Published, now)
		wj := layout.WatchWorthy(vids[j].Title, vids[j].Channel, vids[j].Official, vids[j].Published, now)
		if wi != wj {
			return wi
		}
		return vids[i].Views > vids[j].Views
	})
	for _, v := range vids {
		if v.Seconds > 0 && v.Seconds < 61 || reDoom.MatchString(v.Title) {
			continue
		}
		if v.Official {
			if official {
				continue
			}
			official = true
		}
		out = append(out, v)
		if len(out) == 10 {
			break
		}
	}
	return out
}

// reDoom: filler that teaches nothing (content plan S2: "Is CS2 Dying?").
var reDoom = regexp.MustCompile(`(?i)\b(is ([\w'.-]+ ){0,3}(dead|dying)\b|is dying|died|ruined|worst (update|patch|game)|why i quit|i quit|it'?s over|rip \w+|quitting|uninstall(ed|ing)?|exposed|scam(med)?|clickbait)\b`)

var reISO = regexp.MustCompile(`^PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$`)

func isoSeconds(d string) int {
	m := reISO.FindStringSubmatch(d)
	if m == nil {
		return 0
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	s, _ := strconv.Atoi(m[3])
	return h*3600 + mi*60 + s
}

// officialHandles: studios' and publishers' own channels in the catalog.
var officialHandles = map[string]bool{"rockstargames": true, "bethesda": true, "easportsfc": true, "larianstudios": true, "valve": true, "battlefield": true,
	"halo": true, "pocketpair": true, "arrowheadgamestudios": true, "supergiantgames": true, "concernedape": true, "footballmanager": true,
	"insomniacgames": true, "ubisoft": true, "assassinscreed": true, "residentevil": true, "playstation": true, "warcraft": true, "lolesports": true,
	"zeekerssrblx": true, "deadbydaylight": true, "battlestategames": true, "streetfighter": true, "hearthstone": true, "fortnite": true}

func isOfficial(handle, channelTitle, game string) bool {
	if officialHandles[strings.ToLower(strings.TrimPrefix(handle, "@"))] {
		return true
	}
	ct := strings.ToLower(channelTitle)
	g := strings.ToLower(strings.SplitN(game, ":", 2)[0])
	return ct != "" && (ct == g || strings.HasPrefix(g, ct) && len(ct) >= 4)
}

// independent: distinct non-official channels.
func independent(vids []sources.TopVideo) int {
	ch := map[string]bool{}
	for _, v := range vids {
		if !v.Official {
			ch[v.Channel] = true
		}
	}
	return len(ch)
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

// audited: the 43 games of the content-value audit (content plan
// 2026-12-14), searched first when they're thin.
var audited = map[string]bool{"epic-fortnite": true, "riot-lol": true, "steam-730": true, "steam-570": true, "riot-valorant": true,
	"mojang-minecraft": true, "ggg-poe2": true, "bnet-wow": true, "roblox": true, "steam-578080": true, "riot-tft": true,
	"steam-271590": true, "steam-1938090": true, "bnet-overwatch2": true, "steam-1172470": true, "steam-1422450": true,
	"steam-252490": true, "mihoyo-genshin": true, "steam-381210": true, "bnet-hearthstone": true, "jagex-osrs": true,
	"steam-230410": true, "steam-2767030": true, "steam-359550": true, "steam-4080220": true, "bnet-diablo4": true,
	"steam-2507950": true, "steam-1808500": true, "bnet-wowclassic": true, "mihoyo-hsr": true, "steam-1245620": true,
	"steam-3932890": true, "steam-252950": true, "steam-221100": true, "steam-1364780": true, "steam-440": true,
	"steam-1091500": true, "steam-413150": true, "steam-2246340": true, "steam-1086940": true, "steam-1085660": true,
	"steam-2399830": true}

// worthy: how many of a game's videos Watch would list.
func worthy(vs []sources.TopVideo, now time.Time) int {
	n := 0
	for _, v := range vs {
		if layout.WatchWorthy(v.Title, v.Channel, v.Official, v.Published, now) {
			n++
		}
	}
	return n
}
