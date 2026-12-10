package catalog

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

//go:embed creators.json
var creatorsJSON []byte

// CreatorProfile: a creator's verified links (Creators tab). Link-out only.
type CreatorProfile struct {
	YouTube   string `json:"youtube"` // @handle
	Name      string `json:"name"`
	Twitch    string `json:"twitch,omitempty"`
	X         string `json:"x,omitempty"`
	TikTok    string `json:"tiktok,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	Discord   string `json:"discord,omitempty"` // full invite URL
	Checked   string `json:"checked,omitempty"` // where and when the links were verified
}

var (
	creatorsOnce sync.Once
	creatorsBy   map[string]CreatorProfile
)

func creatorKey(s string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s), "@"))
}

// CreatorProfileFor finds a creator's verified links by YouTube handle or
// name.
func CreatorProfileFor(handleOrName string) (CreatorProfile, bool) {
	creatorsOnce.Do(func() {
		var f struct{ Creators []CreatorProfile }
		_ = json.Unmarshal(creatorsJSON, &f)
		creatorsBy = map[string]CreatorProfile{}
		for _, c := range f.Creators {
			creatorsBy[creatorKey(c.YouTube)] = c
			creatorsBy[creatorKey(c.Name)] = c
		}
	})
	c, ok := creatorsBy[creatorKey(handleOrName)]
	return c, ok
}

// Links: platform label -> URL, in display order, for what is known.
func (c CreatorProfile) Links() [][2]string {
	var out [][2]string
	add := func(label, url string) {
		if url != "" {
			out = append(out, [2]string{label, url})
		}
	}
	if c.YouTube != "" {
		add("YouTube", "https://www.youtube.com/@"+strings.TrimPrefix(c.YouTube, "@"))
	}
	if c.Twitch != "" {
		add("Twitch", "https://www.twitch.tv/"+c.Twitch)
	}
	if c.X != "" {
		add("X", "https://x.com/"+c.X)
	}
	if c.TikTok != "" {
		add("TikTok", "https://www.tiktok.com/@"+c.TikTok)
	}
	if c.Instagram != "" {
		add("Instagram", "https://www.instagram.com/"+c.Instagram)
	}
	add("Discord", c.Discord)
	return out
}

//go:embed top_creators.json
var topCreatorsJSON []byte

// TopCreator: one entry of a game's monthly top-creators snapshot.
type TopCreator struct {
	Name    string    `json:"name"`
	Channel string    `json:"channel"` // YouTube channel ID
	Views   int       `json:"views"`
	Videos  int       `json:"videos"`
	Latest  time.Time `json:"latest"`
}

var (
	topOnce sync.Once
	topBy   map[string][]TopCreator
)

// TopCreatorsFor: the game's snapshot (CI, last 30 days), most views first.
func TopCreatorsFor(key string) []TopCreator {
	topOnce.Do(func() {
		var f struct{ Games map[string][]TopCreator }
		_ = json.Unmarshal(topCreatorsJSON, &f)
		topBy = f.Games
	})
	base, _ := SplitKey(key)
	return topBy[base]
}
