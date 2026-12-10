package briefing

import (
	"afked/internal/store"
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
)

// Creator is one entry on a game's Creators tab (founder, 2026-12-10:
// "top creators for each game" with their Twitch, YouTube, socials and
// Discord). Ranked by the views of their videos about this game in the
// last 30 days, from the creator feeds AFKed already reads. Link-out only.
type Creator struct {
	Key     string // stable identity (CreatorKey)
	URL     string // profile link
	Name    string
	Videos  int       // videos about this game in the last 30 days
	Views   int       // their total views
	Latest  time.Time // newest video
	Index   int       // a story index of their newest video (-1 none)
	Links   [][2]string
	Pending bool // only the YouTube link is verified so far

	fromSnap bool
}

const creatorWindow = 30 * 24 * time.Hour

// creators ranks this game's creators. Studios and official channels are
// not creators.
// creators: up to 25, ranked by views over the last 30 days; when that
// finds fewer than 10, the last 90 days (founder, 2026-12-10: "top 20 or
// something"; the layout says which window was used).
func creators(in Input, b Briefing) ([]Creator, int) {
	out := creatorsWithin(in, b, creatorWindow)
	if len(out) < 10 {
		if more := creatorsWithin(in, b, 3*creatorWindow); len(more) > len(out) {
			return more, 90
		}
	}
	return out, 30
}

func creatorsWithin(in Input, b Briefing, window time.Duration) []Creator {
	type agg struct {
		Creator
		handle, channel string
	}
	by := map[string]*agg{}
	var order []string
	// The CI snapshot (last 30 days, any creator) first, then what AFKed's
	// own creator feeds saw.
	for _, t := range catalog.TopCreatorsFor(in.GameKey) {
		k := strings.ToLower(t.Name)
		if by[k] != nil || t.Name == "" {
			continue
		}
		by[k] = &agg{Creator: Creator{Name: t.Name, Videos: t.Videos, Views: t.Views, Latest: t.Latest, Index: -1, fromSnap: true},
			channel: "https://www.youtube.com/channel/" + t.Channel}
		order = append(order, k)
	}
	for _, it := range in.Items {
		if it.Kind != "video" || it.Role != "creator" || it.Official || it.Source == "" {
			continue
		}
		if age := in.Now.Sub(it.Published); age > window || age < -24*time.Hour {
			continue
		}
		k := strings.ToLower(it.Source)
		a := by[k]
		if a == nil {
			a = &agg{Creator: Creator{Name: it.Source, Index: -1}}
			by[k] = a
			order = append(order, k)
		}
		if !a.fromSnap { // the snapshot already counts these views
			a.Videos++
			a.Views += it.Views
		}
		if it.Published.After(a.Latest) {
			a.Latest = it.Published
			a.channel = it.ChannelURL
		}
		if i := strings.Index(it.ChannelURL, "/@"); i >= 0 && a.handle == "" {
			a.handle = strings.Trim(it.ChannelURL[i+2:], "/")
		}
	}
	// The newest video's story, when it's in the briefing.
	for i, s := range b.Stories {
		if a := by[strings.ToLower(s.Source)]; a != nil && s.Kind == "video" && (a.Index < 0 || s.Published.After(b.Stories[a.Index].Published)) {
			a.Index = i
		}
	}
	var out []Creator
	for _, k := range order {
		a := by[k]
		p, ok := catalog.CreatorProfileFor(a.handle)
		if !ok {
			p, ok = catalog.CreatorProfileFor(a.Name)
		}
		if !ok {
			p = catalog.CreatorProfile{YouTube: a.handle, Name: a.Name}
			a.Pending = true
		}
		a.Links = p.Links()
		if a.channel != "" && (len(a.Links) == 0 || a.Links[0][0] != "YouTube") {
			a.Links = append([][2]string{{"YouTube", a.channel}}, a.Links...)
		}
		a.Key = CreatorKey(a.channel, a.Name)
		if a.handle != "" {
			a.Key = "youtube:@" + strings.ToLower(a.handle)
		}
		if len(a.Links) > 0 {
			a.URL = a.Links[0][1]
		}
		if len(a.Links) == 0 {
			continue
		}
		out = append(out, a.Creator)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Views != out[j].Views {
			return out[i].Views > out[j].Views
		}
		return out[i].Videos > out[j].Videos
	})
	if len(out) > 25 { // founder: "a scroll down of say the top 25"
		out = out[:25]
	}
	return out
}

// CreatorKey: a stable identity for a creator from their channel link
// ("youtube:@handle", "youtube:channel/ID"), falling back to the name.
func CreatorKey(channelURL, name string) string {
	u := strings.ToLower(channelURL)
	if i := strings.Index(u, "/@"); i >= 0 {
		h := strings.Trim(u[i+2:], "/")
		if j := strings.IndexAny(h, "/?"); j >= 0 {
			h = h[:j]
		}
		return "youtube:@" + h
	}
	if i := strings.Index(u, "/channel/"); i >= 0 {
		id := strings.Trim(channelURL[i+9:], "/")
		if j := strings.IndexAny(id, "/?"); j >= 0 {
			id = id[:j]
		}
		return "youtube:channel/" + id
	}
	return "youtube:name/" + strings.ToLower(strings.TrimSpace(name))
}

// FavoriteFor builds the stored favorite for a creator seen in game.
func FavoriteFor(c Creator, game string, now time.Time) store.FavCreator {
	return store.FavCreator{Key: c.Key, Platform: "youtube", Name: c.Name, URL: c.URL, Games: []string{game}, Added: now}
}

// FavoriteForStory: the creator of a video story (a video card's star
// favorites the creator, not the video).
func FavoriteForStory(s Story, game string, now time.Time) store.FavCreator {
	u := s.ChannelURL
	if u == "" {
		u = s.URL
	}
	return store.FavCreator{Key: CreatorKey(s.ChannelURL, s.Source), Platform: "youtube", Name: s.Source, URL: u, Games: []string{game}, Added: now,
		LatestTitle: s.Title, LatestURL: s.URL, LatestAt: s.Published, LatestGame: game}
}
