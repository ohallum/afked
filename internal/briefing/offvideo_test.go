package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC4: No Man's Sky's Watch listed Hello Games' Stage Fright
// videos as "2 current videos about No Man's Sky". A publisher's channel
// not named after the game must name the game, like creators; a channel
// named after it (Roblox, Minecraft, Fortnite) needn't.
func TestPublisherChannelVideosMustBeAboutTheGame(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	v := func(id, title, ch string) sources.Item {
		return sources.Item{ID: id, Title: title, Source: ch, Channel: ch, Kind: "video", Official: true, Role: "official", Category: sources.CatVideo,
			URL: "https://www.youtube.com/watch?v=" + id, Published: now.AddDate(0, 0, -3)}
	}
	terms := []string{"No Man's Sky", "NMS"}
	if !offVideoOtherGame(v("a", "Stage Fright - Official Gameplay Trailer", "Hello Games"), terms) {
		t.Error("Stage Fright trailer kept for No Man's Sky")
	}
	if offVideoOtherGame(v("b", "No Man's Sky: Breach Update Trailer", "Hello Games"), terms) {
		t.Error("No Man's Sky's own update video dropped")
	}
	if offVideoOtherGame(v("c", "unwrapping day 2 is here.", "Roblox"), []string{"Roblox"}) {
		t.Error("the Roblox channel's own video dropped")
	}
	// QA v0.95.2-RC5: channels that spell the game without spaces are its own.
	if offVideoOtherGame(v("d", "Our Happy Holiday Event is live now! ✨", "PlayOverwatch"), []string{"Overwatch 2", "Overwatch"}) {
		t.Error("PlayOverwatch's own event video dropped from Overwatch 2")
	}
	if offVideoOtherGame(v("e", "The Winter Update", "dota2"), []string{"Dota 2", "Dota"}) {
		t.Error("the dota2 channel's own video dropped")
	}
}
