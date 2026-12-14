package sources

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// TopVideos reads AFKed's daily top-videos file (built in CI from the
// YouTube Data API by cmd/videosnap; one file for every game) and gives a
// game's videos as items for Watch: the most-viewed this week from any
// creator, ranked with the rest. No key and no YouTube call on the
// player's PC.
type TopVideos struct {
	File *DataFile
}

// TopVideoFile is the published file: game key → its snapshot.
type TopVideoFile map[string]TopVideoSet

// TopVideoSet is one game's snapshot.
type TopVideoSet struct {
	Updated time.Time  `json:"updated"`
	Videos  []TopVideo `json:"videos"`
}

// TopVideo is one video, as YouTube gives it (unaltered).
type TopVideo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Channel   string    `json:"channel"`
	Views     int       `json:"views"`
	Published time.Time `json:"published"`
	Thumb     string    `json:"thumb"`
}

// Name implements Fetcher.
func (t *TopVideos) Name() string { return "Top videos" }

// Covers: every game the file has.
func (t *TopVideos) Covers(gameKey string, _ int) bool { return t != nil && t.File != nil }

// Fetch implements Fetcher.
func (t *TopVideos) Fetch(_ context.Context, gameKey string, _ int) ([]Item, error) {
	if t == nil || t.File == nil {
		return nil, nil
	}
	return TopVideoItems(t.File.Bytes(), gameKey, time.Now()), nil
}

// TopVideoItems: a game's videos from the file (the plain game for an
// edition key when the edition has none). YouTube's terms: nothing older
// than 30 days is shown.
func TopVideoItems(b []byte, gameKey string, now time.Time) []Item {
	if len(b) == 0 {
		return nil
	}
	var f TopVideoFile
	if json.Unmarshal(b, &f) != nil {
		return nil
	}
	set, ok := f[gameKey]
	if !ok {
		base, _, _ := strings.Cut(gameKey, "@")
		set, ok = f[base]
	}
	if !ok || now.Sub(set.Updated) > 30*24*time.Hour {
		return nil
	}
	var out []Item
	for _, v := range set.Videos {
		if v.ID == "" || v.Title == "" {
			continue
		}
		out = append(out, Item{
			ID: "yt:" + v.ID, GameKey: gameKey, Title: v.Title, URL: "https://www.youtube.com/watch?v=" + v.ID,
			Source: v.Channel, Publisher: "YouTube", Category: CatVideo, Kind: "video", Role: "creator",
			Views: v.Views, Published: v.Published, Image: v.Thumb,
		})
	}
	return out
}
