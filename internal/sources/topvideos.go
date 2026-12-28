package sources

import (
	"context"
	"encoding/json"
	"html"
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
	// Official: the game's own channel (one at most is shown). Via: how it
	// was found: "creator" (a followed channel) or "search".
	Official bool   `json:"official,omitempty"`
	Via      string `json:"via,omitempty"`
	Seconds  int    `json:"seconds,omitempty"`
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
		id, role := "yt:", "creator"
		if v.Via == "search" {
			id = "yts:" // found by search: labelled so in Watch
		}
		if v.Official {
			role = "official"
		}
		out = append(out, Item{
			ID: id + v.ID, GameKey: gameKey, Title: html.UnescapeString(v.Title), URL: "https://www.youtube.com/watch?v=" + v.ID,
			Source: html.UnescapeString(v.Channel), Publisher: "YouTube", Category: CatVideo, Kind: "video", Role: role, Official: v.Official,
			Views: v.Views, Published: v.Published, Image: v.Thumb,
		})
	}
	return out
}

// TopVideosTTL: how long the app keeps its copy of the video list before
// asking afked.ai again (a conditional request: an unchanged file costs a
// 304). Was 12 h: the founder's QA ran on a list fetched three hours before
// the run that filled BF6 and Oblivion (QA v0.94.4). The list changes
// every 4 h, so the app checks every 2 h.
const TopVideosTTL = 2 * time.Hour

// PruneSnapshotVideos: a game's cached items without the videos the data
// file no longer lists. The file is a snapshot, not a feed: a video the job
// left out (another language, another game, clickbait) must leave every
// player's cache too, not only a fresh install's (QA v0.94.9-RC2: GTA V's
// Watch kept a Bangla roleplay video for a player who upgraded, because
// news-steam-271590.json still had it from before). Only "yt:" and "yts:"
// items come from the file; news and RSS videos are never touched. An
// unreadable file changes nothing.
func PruneSnapshotVideos(items []Item, file []byte, gameKey string, now time.Time) []Item {
	var f TopVideoFile
	if len(file) == 0 || json.Unmarshal(file, &f) != nil {
		return items
	}
	keep := map[string]bool{}
	for _, it := range TopVideoItems(file, gameKey, now) {
		keep[it.ID] = true
	}
	out := items[:0:0]
	for _, it := range items {
		if (strings.HasPrefix(it.ID, "yt:") || strings.HasPrefix(it.ID, "yts:")) && !keep[it.ID] {
			continue
		}
		out = append(out, it)
	}
	return out
}
