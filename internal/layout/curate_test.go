package layout

import (
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// TestVideoCuration (founder 2026-12-16, QA v0.93.9 §4): the videos QA
// flagged never list; current guides, patch videos and the developer's own
// do.
func TestVideoCuration(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	v := func(title, src string, age time.Duration, official bool) briefing.Story {
		return briefing.Story{Item: sources.Item{Title: title, Source: src, Kind: "video", Official: official, Published: now.Add(-age)}}
	}
	day := 24 * time.Hour
	for _, bad := range []briefing.Story{
		v("[RE:CORD] Legends Never Die | KIIRI Cover", "KIIRI", day, false),
		v("É possível subir de Rank com MMR RUIM?", "Creator", day, false),
		v("Call of Duty finally exposed every Streamer", "Metaphor", day, false),
		v("COD's Secret Change Has Streamers Fighting Each Other", "JGOD", day, false),
		v("When Xaryu Rage Quit WOW", "Xaryu", day, false),
		v("Riot made an oopsie.", "Vandiril", day, false),
		v("I got GEEKED in ROBLOX", "Flamingo", day, false),
		v("BF6 x Dead Space: Convergence Event Trailer", "Battlefield", 57*day, true),
		v("The FASTEST Regional Games In LoL Esports History", "LoL Esports", day, true),
	} {
		if curatedVideo(bad, now) {
			t.Errorf("listed: %q", bad.Title)
		}
	}
	for _, good := range []briefing.Story{
		v("Top 10 Best Builds for Diablo 4 Lord of Hatred Season 16 (All Classes)", "Rhykker", 6*day, false),
		v("FULL Season 16 Feedback: The Good & Bad (Diablo 4)", "wudijo", 6*day, false),
		v("Diablo 4 Season 16 Ultimate Guide", "Rhykker", 13*day, false),
		v("TFT Patch 19.2 Rundown", "Teamfight Tactics", day, true),
		v("Doctor Doom Joins Marvel Rivals, Season 12 Trailer", "Marvel Rivals", 5*day, true),
	} {
		if !curatedVideo(good, now) {
			t.Errorf("not listed: %q", good.Title)
		}
	}
}
