package briefing

import (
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
	Name    string
	Videos  int       // videos about this game in the last 30 days
	Views   int       // their total views
	Latest  time.Time // newest video
	Index   int       // a story index of their newest video (-1 none)
	Links   [][2]string
	Pending bool // only the YouTube link is verified so far
}

const creatorWindow = 30 * 24 * time.Hour

// creators ranks this game's creators. Studios and official channels are
// not creators.
func creators(in Input, b Briefing) []Creator {
	type agg struct {
		Creator
		handle, channel string
	}
	by := map[string]*agg{}
	var order []string
	for _, it := range in.Items {
		if it.Kind != "video" || it.Role != "creator" || it.Official || it.Source == "" {
			continue
		}
		if age := in.Now.Sub(it.Published); age > creatorWindow || age < -24*time.Hour {
			continue
		}
		k := strings.ToLower(it.Source)
		a := by[k]
		if a == nil {
			a = &agg{Creator: Creator{Name: it.Source, Index: -1}}
			by[k] = a
			order = append(order, k)
		}
		a.Videos++
		a.Views += it.Views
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
		if len(a.Links) == 0 && a.channel != "" {
			a.Links = [][2]string{{"YouTube", a.channel}}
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
	if len(out) > 12 {
		out = out[:12]
	}
	return out
}
