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
	"afked/internal/briefing"
	"afked/internal/layout"
	"afked/internal/store"
	"afked/internal/validate"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/sources"
)

var (
	key string
	// keys: YT_API_KEY, then YT_API_KEY_2 (founder, 2026-12-18), each from
	// its own Google Cloud project with no billing account, so each has its
	// own 10,000 free daily units and none can be charged. When one is out
	// of quota, get moves on to the next.
	keys   []string
	spent  int
	budget int
)

func main() {
	out := flag.String("out", "site/public/data/top-videos.json", "the published file (all games)")
	chFile := flag.String("channels", "data/yt-channels.json", "handle → channel cache")
	only := flag.String("game", "", "one catalog game ID (testing)")
	searchN := flag.Int("search", 0, "games that may fall back to search this run (100 units each)")
	flag.IntVar(&budget, "budget", 6000, "quota units this run may spend")
	prune := flag.String("prune", "", "only drop games not out on PC from this file and exit (test kits; no API key)")
	flag.Parse()
	if *prune != "" {
		cat, err := catalog.Load()
		if err != nil {
			panic(err)
		}
		f := sources.TopVideoFile{}
		b, err := os.ReadFile(*prune)
		if err != nil || json.Unmarshal(b, &f) != nil {
			panic(fmt.Sprintf("prune: can't read %s", *prune))
		}
		dropNotOnPC(cat, f)
		dropUnsafe(f)
		dropOtherEditions(cat, f)
		b, _ = json.Marshal(f)
		if err := os.WriteFile(*prune, b, 0o644); err != nil {
			panic(err)
		}
		return
	}
	keys = keysFrom(os.Getenv("YT_API_KEY"), os.Getenv("YT_API_KEY_2"))
	if len(keys) == 0 {
		fmt.Fprintln(os.Stderr, "YT_API_KEY not set: nothing to do")
		return
	}
	key = keys[0]
	checkKeys()
	cat, err := catalog.Load()
	if err != nil {
		panic(err)
	}
	file := sources.TopVideoFile{}
	if b, err := os.ReadFile(*out); err == nil {
		json.Unmarshal(b, &file)
	}
	dropNotOnPC(cat, file)
	dropUnsafe(file)
	dropOtherEditions(cat, file)
	chans := map[string]channel{}
	if b, err := os.ReadFile(*chFile); err == nil {
		json.Unmarshal(b, &chans)
	}
	now := time.Now().UTC()
	since := now.AddDate(0, 0, -14)

	// Games most in need of search first: no creators, then the oldest.
	type need struct {
		g       *catalog.Game
		v       view
		indep   int
		listed  int // what the app's Watch lists now
		updated time.Time
	}
	var needs []need
	for i := range cat.Games {
		g := &cat.Games[i]
		if (*only != "" && g.ID != *only) || !g.OnPC() {
			continue // R27: no Watch tab for a game not out on PC
		}
		terms := matchTerms(g.Name, append(append([]string{}, g.Aliases...), g.Search...))
		// A creator's video names the game by any of its words, as the app
		// reads it (keywords, modes, its own vocabulary): Call of Duty's
		// "Modern Warfare 4", "Warzone" and "DMZ" (replay v0.94.8: a
		// creator who also posted GTA 6 lost his MW4 videos).
		cterms := creatorTerms(cat, g, terms)
		var vids []sources.TopVideo
		// The developer's own channel (catalog "youtube"), read the same
		// way as creators' (QA v0.94.7-RC6: official channel feeds). A
		// channel shared by several games (@Warcraft, @Halo) names the
		// game; the app keeps one official video a game at most.
		for _, h := range g.YouTube {
			if spent+3 > budget {
				break
			}
			hk := strings.ToLower(strings.TrimPrefix(h, "@"))
			ch, ok := chans[hk]
			if !ok {
				ch = resolve(h)
				chans[hk] = ch
			}
			if ch.Uploads == "" {
				continue
			}
			only := officialFor(cat, h) == 1
			for _, v := range uploads(ch, now.AddDate(0, 0, -30)) {
				if !only && !titleNames(v.Title+" "+v.desc, terms) {
					continue
				}
				if aboutOther(cat, g, v.Title, terms) {
					continue // @Diablo is listed for Diablo III but posts Diablo IV
				}
				v.Official, v.Via = true, "official"
				vids = append(vids, v.TopVideo)
			}
		}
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
			// A creator's videos stay 30 days, the most the app shows and
			// YouTube's terms allow (QA v0.94.7: MrGM's Dec 1 Trading Post
			// video left WoW's Watch on Dec 15, at 14 days).
			ups := uploads(ch, now.AddDate(0, 0, -30))
			shifted := postsOtherGames(cat, g, ups, cterms)
			stock := repeatedDescs(ups)
			dedicated := ch.Dedicated(g.ID, cat) && !shifted && !movedOn(cat, g, ups, cterms)
			for _, v := range ups {
				if shifted && stock[v.desc] {
					// The channel's stock description ("Bosses Of Tarkov
					// … #tarkov #eft") says nothing about this video, once
					// the channel posts other games: its title decides, as
					// in the app.
					v.desc = ""
				}
				// A creator who covers several games: the video must name
				// this one (title or the start of its description). A
				// channel that only covers this game may leave it out,
				// unless the video names another game, or the channel has
				// moved on (QA v0.94.6: Pestily's Path of Exile 2 builds
				// on Escape from Tarkov's Watch).
				names := titleNames(v.Title+" "+v.desc, cterms)
				if !names && (!dedicated || otherGame(cat, g, v.Title, v.desc) != "") {
					continue
				}
				if aboutOther(cat, g, v.Title, cterms) {
					continue // the title names another game, not this one ("Diablo 4 Season 16" on Diablo III, "GTA 6 Mission #88" on GTA V)
				}
				v.Official = isOfficial(h, ch.Title, g.Name)
				v.Via = "creator"
				vids = append(vids, v.TopVideo)
			}
		}
		// Videos an earlier run's search found stay while current: the
		// 4-hourly creators pass used to replace them with creators' videos
		// only, so a game searched at 09:00 was thin again by 13:00 (QA
		// v0.94.3: GTA V, Battlefield 6, Diablo III, Rust at 0).
		creatorVids := vids
		for _, v := range views(cat, g) {
			if v.pins != nil {
				continue // a title choice reads the game's own set
			}
			set := file[v.key]
			// Videos an earlier search found are judged again by today's
			// rules: the title naming another game (R19) as a new search
			// would; the language (R23) in finishN.
			var still []sources.TopVideo
			for _, s := range searchedStill(set, now.AddDate(0, 0, -30)) {
				if !aboutOther(cat, g, s.Title, terms) {
					still = append(still, s)
				}
			}
			vs := finishN(append(append([]sources.TopVideo{}, creatorVids...), still...), keepFor(cat, g, v.key))
			if len(vs) > 0 || set.Updated.IsZero() {
				set = sources.TopVideoSet{Updated: now, Videos: vs}
			}
			file[v.key] = set
		}
		vids = file[g.ID].Videos
		for _, v := range views(cat, g) {
			needs = append(needs, need{g, v, independent(vids), shown(cat, v, file[v.key].Videos, now), file[v.key].Updated})
		}
		fmt.Printf("%s: %d videos from %d creators\n", g.Name, len(vids), independent(vids))
	}
	// Search fallback for thin games.
	// The games the content audit scores first (content plan 2026-12-14),
	// then the fewest creators, then the longest since a search.
	// The thinnest Watch pages first (QA v0.94.7-RC6: 8 games still thin):
	// a game the app lists 0 videos for searches before one at 6. Then the
	// audited games, the fewest creators, the longest since a search.
	// QA, 2026-12-19: QA's Top-30 thin games first, starting with the six
	// QA named, then thinnest first for the rest.
	sort.SliceStable(needs, func(i, j int) bool {
		if a, b := qaRank(needs[i].g.ID), qaRank(needs[j].g.ID); a != b {
			return a < b
		}
		if needs[i].listed != needs[j].listed {
			return needs[i].listed < needs[j].listed
		}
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
		// Search where Watch would list fewer than eight videos (founder,
		// QA v0.94.3: "every game's Watch page full with 8+ relevant,
		// current, credible, English, non-duplicate videos"), counted the
		// way the app counts them (QA v0.94.4: the job counted 16 "worth
		// watching" for retail WoW, the app listed 2: they were WoW
		// Forever's): each edition and each title choice on its own.
		vids := file[n.v.key].Videos
		if shown(cat, n.v, vids, now) >= WatchMin {
			continue
		}
		terms := matchTerms(n.g.Name, append(append([]string{}, n.g.Aliases...), n.g.Search...))
		qs := viewQueries(cat, n.g, n.v)
		for qi, q := range qs {
			if searched >= *searchN || spent+101 > budget || shown(cat, n.v, vids, now) >= WatchMin {
				break
			}
			searched++
			q.Q += negatives(cat, n.g, n.v.key)
			from := since
			if qi == len(qs)-1 {
				// The last search reaches back 30 days: the app widens
				// Watch to 30 days when 14 hold fewer than 8 (founder,
				// 2026-12-17).
				from = now.AddDate(0, 0, -30)
			}
			found, err := search(q, n.g.Name, terms, from)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s search: %v\n", n.v.name, err)
				if strings.Contains(err.Error(), "HTTP 403") || strings.Contains(err.Error(), "HTTP 429") {
					searched = *searchN // quota or rate limit: stop searching this run
				}
				break
			}
			vids = keepVisible(cat, n.g, n.v, append(vids, found...), now)
			fmt.Printf("%s: +search %q → %d videos, Watch lists %d\n", n.v.name, q.Q, len(vids), shown(cat, n.v, vids, now))
		}
		file[n.v.key] = sources.TopVideoSet{Updated: now, Videos: vids}
	}
	// YouTube's terms: nothing older than 30 days is kept.
	for k, set := range file {
		if now.Sub(set.Updated) > 30*24*time.Hour {
			delete(file, k)
		}
	}
	dropOtherEditions(cat, file) // new search results too (R33)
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

// otherGame: the catalog game a video names, when it names one other than
// g (and not g's own family): its full name, or an alias with a digit or in
// capitals (PoE2, BG3, EFT), in the title or the start of the description.
// A one-word name counts only in the title, and only from 7 letters
// (Fortnite, Minecraft; not Rust, Squad, Control). "" when none.
func otherGame(cat *catalog.Catalog, g *catalog.Game, title, desc string) string {
	own := matchTerms(g.Name, append(append([]string{}, g.Aliases...), g.Search...))
	for i := range cat.Games {
		o := &cat.Games[i]
		if o.ID == g.ID || sameFamily(o.ID, g.ID, cat) || strings.HasPrefix(g.Name, o.Name) || strings.HasPrefix(o.Name, g.Name) {
			continue
		}
		var full, short []string
		for _, n := range matchTerms(o.Name, nil) {
			if strings.Contains(n, " ") {
				full = append(full, n)
			} else {
				short = append(short, n)
			}
		}
		for _, a := range o.Aliases {
			if len(a) >= 3 && (strings.ToUpper(a) == a || strings.ContainsAny(a, "0123456789")) {
				full = append(full, strings.ToLower(a))
			}
		}
		full, short = notOwn(full, own), notOwn(short, own)
		var long []string
		for _, n := range short {
			if len(n) >= 7 { // "Squad", "Rust", "Control" are ordinary words
				long = append(long, n)
			}
		}
		if titleNames(title+" "+desc, full) || titleNames(title, long) {
			return o.Name
		}
	}
	return ""
}

// titleAbout: what a title is about, by its longest names: whether it
// names this game, and which other catalog game it names when it names
// one and not this game. "GTA 6 Mission #88" on Grand Theft Auto V is
// about Grand Theft Auto VI ("gta 6" outranks "gta"); "GTA 6 TRAIN VS GTA
// 5" names GTA V too; "Path of Exile 2 league start" on Path of Exile is
// about Path of Exile 2, and on Path of Exile 2 about itself (QA
// v0.94.8-RC3: a channel posting GTA 6 walkthroughs filled GTA V's kept
// videos). One-word names of other games count from 7 letters.
func titleAbout(cat *catalog.Catalog, g *catalog.Game, title string, own []string) (names bool, other string) {
	t := " " + strings.ToLower(title) + " "
	type match struct {
		at, end int
		game    string // "" for this game
	}
	var ms []match
	find := func(terms []string, game string) {
		for _, w := range terms {
			if w == "" {
				continue
			}
			for i := strings.Index(t, w); i >= 0; {
				if !isWordByte(t[i-1]) && !isWordByte(t[i+len(w)]) {
					ms = append(ms, match{i, i + len(w), game})
				}
				j := strings.Index(t[i+1:], w)
				if j < 0 {
					break
				}
				i += 1 + j
			}
		}
	}
	find(own, "")
	for i := range cat.Games {
		o := &cat.Games[i]
		if o.ID == g.ID || sameFamily(o.ID, g.ID, cat) {
			continue
		}
		var ts []string
		for _, n := range matchTerms(o.Name, nil) {
			if strings.Contains(n, " ") || strings.ContainsAny(n, "0123456789") || len(n) >= 7 {
				ts = append(ts, n)
			}
		}
		for _, a := range o.Aliases {
			if len(a) >= 3 && (strings.ToUpper(a) == a || strings.ContainsAny(a, "0123456789")) {
				ts = append(ts, strings.ToLower(a))
			}
		}
		find(ts, o.Name)
	}
	// Longest first; a shorter name inside a longer one doesn't count.
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].end-ms[i].at > ms[j].end-ms[j].at })
	var kept []match
	for _, m := range ms {
		inside := false
		for _, k := range kept {
			if m.at < k.end && k.at < m.end {
				inside = true
				break
			}
		}
		if !inside {
			kept = append(kept, m)
		}
	}
	for _, k := range kept {
		if k.game == "" {
			return true, ""
		}
	}
	for _, k := range kept {
		return false, k.game
	}
	return false, ""
}

// aboutOther: the title names another game and not this one.
func aboutOther(cat *catalog.Catalog, g *catalog.Game, title string, own []string) bool {
	names, other := titleAbout(cat, g, title, own)
	return !names && other != ""
}

// notOwn: the terms that aren't also one of the game's own (Path of Exile
// and Path of Exile 2 share "path of exile").
func notOwn(ts, own []string) []string {
	var out []string
	for _, t := range ts {
		if !titleNames(t, own) {
			out = append(out, t)
		}
	}
	return out
}

// creatorTerms: the game's search terms plus the words the app reads as
// naming it (catalog keywords, its vocabulary), 3+ letters, lowercased.
func creatorTerms(cat *catalog.Catalog, g *catalog.Game, terms []string) []string {
	out := append([]string{}, terms...)
	all := g.Keywords // not franchise words or the profile's vocabulary: "meta" names no game
	for _, t := range all {
		if t = strings.ToLower(strings.TrimSpace(t)); len(t) >= 3 && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// postsOtherGames: a title among the channel's uploads names another game
// and not this one ("…PLAYED POE2" from a channel listed for Tarkov).
func postsOtherGames(cat *catalog.Catalog, g *catalog.Game, ups []upload, terms []string) bool {
	for _, u := range ups {
		if aboutOther(cat, g, u.Title, terms) {
			return true
		}
	}
	return false
}

// repeatedDescs: descriptions the channel puts on two or more uploads.
func repeatedDescs(ups []upload) map[string]bool {
	n := map[string]int{}
	for _, u := range ups {
		if strings.TrimSpace(u.desc) != "" {
			n[u.desc]++
		}
	}
	out := map[string]bool{}
	for d, c := range n {
		if c >= 2 {
			out[d] = true
		}
	}
	return out
}

// movedOn: a channel that covers only this game but whose recent uploads
// are mostly about another game (half or more of them name one, and not
// this game). Its videos then have to name the game like anyone else's.
func movedOn(cat *catalog.Catalog, g *catalog.Game, ups []upload, terms []string) bool {
	other := 0
	for _, u := range ups {
		if !titleNames(u.Title+" "+u.desc, terms) && otherGame(cat, g, u.Title, u.desc) != "" {
			other++
		}
	}
	return other >= 2 && other*2 >= len(ups)
}

// officialFor: how many catalog games list this official channel.
func officialFor(cat *catalog.Catalog, h string) int {
	n := 0
	for _, g := range cat.Games {
		for _, y := range g.YouTube {
			if strings.EqualFold(strings.TrimPrefix(y, "@"), strings.TrimPrefix(h, "@")) {
				n++
			}
		}
	}
	return n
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
	waits := 0
	for {
		resp, err := http.Get(u)
		if err != nil {
			return err
		}
		if resp.StatusCode == 200 {
			defer resp.Body.Close()
			return json.NewDecoder(resp.Body).Decode(v)
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		next, ok := nextKey(u, resp.StatusCode, string(body))
		if !ok && resp.StatusCode == 429 && waits < 2 {
			// Too many requests a minute, not the day's quota (runs
			// 50419831583 and 50421116436 both stopped on a 429 with
			// units left): wait and try once or twice more.
			waits++
			time.Sleep(30 * time.Second)
			continue
		}
		if !ok {
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		u = next
	}
}

// keysFrom: the keys that are set, in order, without repeats.
func keysFrom(ks ...string) []string {
	var out []string
	for _, k := range ks {
		if k = strings.TrimSpace(k); k != "" && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// nextKey: when YouTube says the current key is out of quota and another
// key is left, the same request with the next key. Anything else (a bad
// request, a key that is wrong) is not retried.
func nextKey(u string, status int, body string) (string, bool) {
	// Quota comes back as 403 quotaExceeded, and sometimes as 429 (run
	// 50419831583 stopped at 71 searches on a 429 with key 2 unused).
	quota := strings.Contains(body, "quotaExceeded") || strings.Contains(body, "dailyLimitExceeded") || strings.Contains(body, "rateLimitExceeded")
	if !(status == 403 && quota || status == 429) {
		if status != 200 {
			fmt.Fprintf(os.Stderr, "HTTP %d: %.200s\n", status, strings.Join(strings.Fields(body), " "))
		}
		return "", false
	}
	i := slices.Index(keys, key)
	if i < 0 || i+1 >= len(keys) {
		return "", false
	}
	old := url.QueryEscape(key)
	key = keys[i+1]
	fmt.Fprintf(os.Stderr, "key %d is out of quota for today; using key %d\n", i+1, i+2)
	return strings.Replace(u, "key="+old, "key="+url.QueryEscape(key), 1), true
}

// checkKeys: one 1-unit call per key, so the run log says which keys work
// (founder adds a key: the next run shows "key 2 ok").
func checkKeys() {
	for i, k := range keys {
		resp, err := http.Get("https://www.googleapis.com/youtube/v3/videos?part=id&id=dQw4w9WgXcQ&key=" + url.QueryEscape(k))
		spent++
		switch {
		case err != nil:
			fmt.Printf("key %d: %v\n", i+1, err)
		case resp.StatusCode == 200:
			fmt.Printf("key %d ok\n", i+1)
		default:
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			why := "HTTP " + strconv.Itoa(resp.StatusCode)
			for _, r := range []string{"quotaExceeded", "API_KEY_INVALID", "accessNotConfigured", "SERVICE_DISABLED", "API_KEY_SERVICE_BLOCKED"} {
				if strings.Contains(string(b), r) {
					why += " " + r
				}
			}
			fmt.Printf("key %d not working: %s\n", i+1, why)
		}
		if resp != nil {
			resp.Body.Close()
		}
	}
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

// view: one way a player sees a game's Watch page: the game, one of its
// editions (WoW Forever / Classic / retail), or one title choice (Call of
// Duty: Black Ops 7 only). key: the file entry it reads.
type view struct {
	key, name string
	pins      []string
}

func views(cat *catalog.Catalog, g *catalog.Game) []view {
	out := []view{{key: g.ID, name: g.Name}}
	for _, ed := range g.Editions {
		out = append(out, view{key: g.ID + "@" + ed.ID, name: ed.Name})
	}
	if p := cat.ProfileForKey(g.ID); p != nil && p.Pins != nil && p.Pins.Filter {
		for _, v := range p.Pins.Values {
			out = append(out, view{key: g.ID, name: v, pins: []string{v}})
		}
	}
	return out
}

// keepFor: a set read by several title choices keeps WatchKeep for each.
func keepFor(cat *catalog.Catalog, g *catalog.Game, key string) int {
	n := 1
	for _, v := range views(cat, g) {
		if v.key == key && v.pins != nil {
			n++
		}
	}
	return WatchKeep * n
}

// shown: how many videos the app's Watch page lists for this view, by the
// app's own code (relevance, edition scope, title choice, curation).
func shown(cat *catalog.Catalog, v view, vids []sources.TopVideo, now time.Time) int {
	b, _ := json.Marshal(sources.TopVideoFile{v.key: {Updated: now, Videos: vids}})
	items := sources.TopVideoItems(b, v.key, now)
	g := cat.LookupKey(cat.Canonical(v.key))
	var gs *store.GameState
	if v.pins != nil {
		gs = &store.GameState{Intel: store.IntelPrefs{Pins: v.pins}}
	}
	br := validate.BuildForState(cat, g, v.key, cat.NameFor(v.key), items, now, gs)
	// The 14-day count, the bar QA measures (v0.94.9-RC2: GTA V listed 8,
	// one of them 17 days old, and the job stopped searching). The page
	// widens to 30 days when short; the job keeps searching until 8 are
	// fresh, within the same daily budget and order.
	return layout.WatchFreshCount(br, now)
}

// visibleIDs: the YouTube IDs this view's Watch page lists.
func visibleIDs(cat *catalog.Catalog, v view, vids []sources.TopVideo, now time.Time) map[string]bool {
	b, _ := json.Marshal(sources.TopVideoFile{v.key: {Updated: now, Videos: vids}})
	items := sources.TopVideoItems(b, v.key, now)
	g := cat.LookupKey(cat.Canonical(v.key))
	var gs *store.GameState
	if v.pins != nil {
		gs = &store.GameState{Intel: store.IntelPrefs{Pins: v.pins}}
	}
	br := validate.BuildForState(cat, g, v.key, cat.NameFor(v.key), items, now, gs)
	out := map[string]bool{}
	for _, u := range layout.WatchURLs(br, now) {
		out[strings.TrimPrefix(u, "https://www.youtube.com/watch?v=")] = true
	}
	return out
}

// viewQueries: an edition or title is searched by its own name first.
func viewQueries(cat *catalog.Catalog, g *catalog.Game, v view) []query {
	if v.key == g.ID && v.pins == nil {
		return queries(cat, g)
	}
	return []query{
		{Q: v.name + " guide|tips|build|meta|tier list|patch|update|season|loadout", Order: "viewCount", Duration: "any"},
		{Q: v.name, Order: "relevance", Duration: "any"},
	}
}

// negatives: words that steer a search off the game's siblings (QA
// v0.94.4 job run: "World of Warcraft" returned 16 WoW Forever videos and
// "pubg" 16 PUBG Mobile ones, all rightly dropped by the app). From the
// app's own lists: the other editions' anchors ("!sib:WoW Forever" →
// -forever) and the profile's exclude terms (PUBG: mobile, bgmi).
func negatives(cat *catalog.Catalog, g *catalog.Game, key string) string {
	terms, others := sources.GameTermsForKey(cat, g, key)
	own := map[string]bool{}
	for _, t := range terms {
		for _, w := range strings.Fields(strings.ToLower(t)) {
			own[strings.Trim(w, "®™:")] = true
		}
	}
	seen := map[string]bool{}
	var out []string
	add := func(w string) {
		w = strings.Trim(strings.ToLower(w), "®™:")
		if len(out) == 6 || own[w] || len(w) < 3 || seen[w] || negStop[w] || strings.ContainsAny(w, "\"' ") {
			return
		}
		seen[w] = true
		out = append(out, "-"+w)
	}
	for _, o := range others {
		if sib, ok := strings.CutPrefix(o, "!sib:"); ok {
			for _, w := range strings.Fields(sib) {
				add(w)
			}
		}
	}
	if p := cat.ProfileForKey(key); p != nil {
		for _, r := range p.Exclude {
			if len(r.Unless) == 0 {
				for _, t := range r.Terms {
					if !strings.Contains(t, " ") {
						add(t)
					}
				}
			}
		}
	}
	if len(out) == 0 {
		return ""
	}
	return " " + strings.Join(out, " ")
}

// negStop: words too common to exclude ("The War Within" must not turn a
// Classic search into -the -war).
var negStop = map[string]bool{"the": true, "and": true, "for": true, "war": true, "within": true, "season": true, "new": true,
	"update": true, "patch": true, "edition": true, "game": true, "online": true, "world": true, "legends": true, "remastered": true}

// keepVisible: the set after a search, the videos this view's Watch page
// lists first (a set capped at 16 kept the sibling's videos and dropped
// the game's own), then the job's usual order.
func keepVisible(cat *catalog.Catalog, g *catalog.Game, v view, vids []sources.TopVideo, now time.Time) []sources.TopVideo {
	all := finishN(vids, len(vids)+1)
	vis := visibleIDs(cat, v, all, now)
	sort.SliceStable(all, func(i, j int) bool { return vis[all[i].ID] && !vis[all[j].ID] })
	if n := keepFor(cat, g, v.key); len(all) > n {
		all = all[:n]
	}
	return all
}

// searchedStill: the videos an earlier search found that are still current.
func searchedStill(set sources.TopVideoSet, since time.Time) []sources.TopVideo {
	var out []sources.TopVideo
	for _, v := range set.Videos {
		if v.Via == "search" && !v.Published.Before(since) {
			out = append(out, v)
		}
	}
	return out
}

// WatchMin: the videos every game's Watch page lists (founder, QA v0.94.3).
const WatchMin = 8

// WatchKeep: how many a game keeps, so the app's own curation (current,
// informative, English, no duplicates) still leaves WatchMin.
const WatchKeep = 16

// query: one YouTube search for a game.
type query struct {
	Q        string
	Order    string // viewCount | relevance
	Duration string // medium (4-20 min) | any
}

// queries: a game's searches, sharpest first (founder, QA v0.94.3: "the
// current patch or season name, meta, best loadout, tier list, guide,
// official channels; separate CoD queries for BO7, MW4 and Warzone; a
// fallback that widens until the page is full"). A hub with titles
// (Call of Duty) searches each title; every game ends on its plain name
// by relevance, any length.
func queries(cat *catalog.Catalog, g *catalog.Game) []query {
	name := searchName(g)
	topic := "guide|tips|build|meta|tier list|patch|update|season"
	out := []query{{Q: name + " " + topic, Order: "viewCount", Duration: "medium"}}
	// Then the game's own words (QA v0.94.5: "GTA 5" found kids' cartoons
	// and "Rust" found programming; "GTA$", "Cayo", "wipe" find players).
	if p := cat.ProfileForKey(cat.KeyOf(g)); p != nil && len(p.Terms) > 0 {
		var ts []string
		for _, t := range p.Terms {
			if len(ts) < 6 && len(t) >= 3 {
				ts = append(ts, t)
			}
		}
		if len(ts) > 0 {
			out = append(out, query{Q: name + " " + strings.Join(ts, "|"), Order: "viewCount", Duration: "any"})
		}
	}
	// The catalog's other names players search by ("gta online" for GTA V:
	// QA v0.94.9-RC2, four "gta 5" searches found nothing new while GTA
	// Online's fresh English guides went unsearched). Words already in the
	// first name ("gta v" after "gta 5") add nothing.
	extra := 0
	for _, s := range g.Search {
		if extra < 2 && !strings.EqualFold(s, name) && !sameWords(s, name) {
			out = append(out, query{Q: s + " " + topic, Order: "viewCount", Duration: "any"})
			extra++
		}
	}
	if p := cat.ProfileForKey(cat.KeyOf(g)); p != nil && p.Pins != nil && p.Pins.Filter {
		for _, v := range p.Pins.Values {
			out = append(out, query{Q: v + " loadout|meta|guide|patch|season|tips", Order: "viewCount", Duration: "any"})
		}
	}
	out = append(out,
		query{Q: name + " best|loadout|tier list|explained|beginner|news", Order: "relevance", Duration: "any"},
		query{Q: name, Order: "relevance", Duration: "any"})
	return out
}

// searchName: the name players search by: the catalog's first search name
// ("gta online" for GTA V), else the store name without its edition.
func searchName(g *catalog.Game) string {
	if len(g.Search) > 0 {
		return g.Search[0]
	}
	return strings.TrimSpace(strings.SplitN(g.Name, ":", 2)[0])
}

// search: videos naming the game since a time (one call, 100 units, up to
// 50 results), kept only when the title names it.
func search(qq query, game string, terms []string, since time.Time) ([]sources.TopVideo, error) {
	q := url.Values{"part": {"snippet"}, "type": {"video"}, "order": {qq.Order}, "maxResults": {"50"},
		"q": {qq.Q}, "publishedAfter": {since.Format(time.RFC3339)}, "relevanceLanguage": {"en"}, "safeSearch": {"moderate"},
		"key": {key}}
	if qq.Duration != "" && qq.Duration != "any" {
		q.Set("videoDuration", qq.Duration)
	}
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
// most, newest duplicates dropped, worth watching first, then by views,
// WatchKeep kept.
func finish(vids []sources.TopVideo) []sources.TopVideo { return finishN(vids, WatchKeep) }

// finishN: as finish, keeping n.
func finishN(vids []sources.TopVideo, n int) []sources.TopVideo {
	seen := map[string]bool{}
	uniq := vids[:0]
	for _, v := range vids {
		if !seen[v.ID] && intel.Unsafe(v.Title, v.Channel) == "" { // R29/R30: never a cheat or adult video
			seen[v.ID] = true
			uniq = append(uniq, v)
		}
	}
	vids = oneEpisodeEach(uniq)
	byID := map[string]*sources.TopVideo{}
	for i := range vids {
		byID[vids[i].ID] = &vids[i]
	}
	foreign := map[string]bool{}
	for i := 0; key != "" && i < len(vids); i += 50 {
		var ids []string
		for _, v := range vids[i:min(i+50, len(vids))] {
			ids = append(ids, v.ID)
		}
		var st struct {
			Items []struct {
				ID      string
				Snippet struct {
					DefaultLanguage, DefaultAudioLanguage, Description string
					Tags                                               []string
				}
				Statistics     struct{ ViewCount string }
				ContentDetails struct{ Duration string }
			}
		}
		// snippet costs no more quota than statistics alone (one unit per
		// call): it carries the video's declared language, description and tags.
		u := "https://www.googleapis.com/youtube/v3/videos?part=snippet,statistics,contentDetails&id=" + strings.Join(ids, ",") + "&key=" + url.QueryEscape(key)
		if get(u, &st, 1) != nil {
			continue
		}
		for _, it := range st.Items {
			if v := byID[it.ID]; v != nil {
				v.Views, _ = strconv.Atoi(it.Statistics.ViewCount)
				v.Seconds = isoSeconds(it.ContentDetails.Duration)
				s := it.Snippet
				if foreignVideo(s.DefaultAudioLanguage, s.DefaultLanguage, s.Description, s.Tags) || layout.OtherLanguageTitle(v.Title) {
					foreign[v.ID] = true
					fmt.Fprintf(os.Stderr, "other language, left out: %s · %s (audio %q, lang %q)\n", v.Channel, v.Title, s.DefaultAudioLanguage, s.DefaultLanguage)
				}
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
		if v.Seconds > 0 && v.Seconds < 61 || reDoom.MatchString(v.Title) || foreign[v.ID] {
			continue
		}
		if v.Official {
			if official {
				continue
			}
			official = true
		}
		out = append(out, v)
		if len(out) == n {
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

// qaTop30: the games QA scores every build (handoff, 2026-12-19); the
// first six were still thin on RC2.
var qaTop30 = []string{"steam-578080", "riot-lol", "steam-271590", "steam-381210", "steam-1422450", "steam-230410",
	"epic-fortnite", "roblox", "mojang-minecraft", "steam-730", "riot-valorant", "steam-1938090", "steam-1808500", "steam-2807960",
	"steam-1172470", "steam-2767030", "bnet-wow", "ggg-poe2", "bnet-diablo4", "riot-tft", "bnet-diablo3", "rockstar-gta6", "steam-570",
	"bnet-overwatch2", "steam-3932890", "steam-359550", "steam-252490", "steam-252950", "steam-2623190"}

// qaRank: 0 for the six QA named, 1 for the rest of QA's Top-30, 2 else.
func qaRank(id string) int {
	switch i := slices.Index(qaTop30, id); {
	case i < 0:
		return 2
	case i < 6:
		return 0
	}
	return 1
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
	"steam-2399830": true,
	// The founder's 30-game QA set (v0.94.3) that the audit above lacks.
	"bnet-diablo3": true, "steam-2807960": true, "steam-2623190": true, "rockstar-gta6": true}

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

// foreignVideo: a video for another language's audience, by what the
// uploader declared and wrote, not its title (QA v0.94.9-RC1: GTA V Watch
// led with Hindi and Bangla roleplay videos whose titles are English words:
// "SHERU BHAI BOUGHT A NEW LUXURY MANSION IN GTA 5"). The audio language
// decides when it is set; then the metadata language; then a description
// or tags written in another script, or naming another language.
func foreignVideo(audio, lang, desc string, tags []string) bool {
	primary := func(l string) string {
		l = strings.ToLower(strings.TrimSpace(l))
		if i := strings.IndexAny(l, "-_"); i > 0 {
			l = l[:i]
		}
		return l
	}
	for _, l := range []string{audio, lang} {
		switch p := primary(l); p {
		case "":
			continue
		case "en":
			return false
		case "zxx", "und", "mul":
			// no language, undetermined, several: look at the words
		default:
			return true
		}
		break
	}
	text := desc
	if r := []rune(text); len(r) > 500 {
		text = string(r[:500])
	}
	text += " " + strings.Join(tags, " ")
	other := 0
	for _, r := range text {
		if unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
			other++
		}
	}
	return other >= 12 || layout.NamesOtherLanguage(text)
}

// oneEpisodeEach: a channel's recurring series once, its newest episode,
// as the app shows it (R26; QA v0.94.9-RC2: BG Fox Gaming's daily GTA
// Online locations video twice). The file's count then matches Watch, so
// a game short of 8 is searched.
func oneEpisodeEach(vids []sources.TopVideo) []sources.TopVideo {
	key := func(v sources.TopVideo) string {
		s := briefing.SeriesStem(v.Title)
		if s == "" || v.Channel == "" {
			return ""
		}
		return strings.ToLower(v.Channel) + "\x00" + s
	}
	newest := map[string]int{}
	for i, v := range vids {
		if k := key(v); k != "" {
			if j, ok := newest[k]; !ok || v.Published.After(vids[j].Published) {
				newest[k] = i
			}
		}
	}
	out := vids[:0:0]
	for i, v := range vids {
		if k := key(v); k != "" && newest[k] != i {
			continue
		}
		out = append(out, v)
	}
	return out
}

// sameWords: two search names that differ only by a roman or arabic
// numeral ("gta 5", "gta v") find the same videos.
func sameWords(a, b string) bool {
	norm := func(s string) string {
		r := strings.NewReplacer(" v", " 5", " iv", " 4", " vi", " 6", " iii", " 3", " ii", " 2")
		return r.Replace(strings.ToLower(" " + strings.TrimSpace(s) + " "))
	}
	return norm(a) == norm(b)
}

// dropNotOnPC: the published file keeps no videos for a game that isn't
// out on PC (R27; QA v0.95.0-RC1: the job stopped searching GTA VI, but its
// old entry stayed in top-videos.json for up to 30 days).
func dropNotOnPC(cat *catalog.Catalog, file sources.TopVideoFile) {
	for k := range file {
		id, _, _ := strings.Cut(k, "@")
		if g := cat.LookupKey(id); g != nil && !g.OnPC() {
			delete(file, k)
		}
	}
}

// dropCheats: the published file keeps no video that promotes cheats,
// hacks or cheat devices (R29; QA v0.95.1-RC1: "Black Ops 7 Cheats | ...
// Full Setup Guide", Rust cheat videos, a Cronus Zen script for Rainbow
// Six Siege). Old entries go too, not only new searches.
// dropOtherEditions: the published file keeps no videos about another
// edition of a game (QA v0.95.2-RC5: the kit still shipped Apex Legends
// Mobile, Rust Console and BGMI videos that only the app hid; R33).
func dropOtherEditions(cat *catalog.Catalog, file sources.TopVideoFile) {
	for k, set := range file {
		g := cat.LookupKey(k)
		if g == nil {
			continue
		}
		kept := set.Videos[:0]
		for _, v := range set.Videos {
			it := sources.Item{Title: html.UnescapeString(v.Title), Kind: "video", URL: "https://www.youtube.com/watch?v=" + v.ID}
			if !briefing.OtherEdition(it, g.Name) {
				kept = append(kept, v)
			}
		}
		set.Videos = kept
		file[k] = set
	}
}

func dropUnsafe(file sources.TopVideoFile) {
	for k, set := range file {
		kept := set.Videos[:0]
		for _, v := range set.Videos {
			if intel.Unsafe(v.Title, v.Channel) == "" {
				kept = append(kept, v)
			}
		}
		set.Videos = kept
		file[k] = set
	}
}
