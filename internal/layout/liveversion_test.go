package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// QA v0.95.2-RC1: Genshin Impact's Latest update card was empty for five
// builds while HoYoverse's own "Version 7.3 Now Available" video (Dec 16)
// was in the cache. Without patch notes, the card names the developer's own
// "version is live" announcement, dated and linked, and lists no changes.
// Generalized: any game's official channel.
func TestLatestUpdateFromDevelopersVersionVideo(t *testing.T) {
	now := time.Date(2026, 12, 30, 20, 0, 0, 0, time.UTC)
	vid := func(title, src string, age time.Duration, official bool) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: title, Title: title, Source: src, Kind: "video", Official: official,
			URL: "https://www.youtube.com/watch?v=" + strings.ReplaceAll(title, " ", ""), Published: now.Add(-age)}}
	}
	b := briefing.Briefing{GameKey: "mihoyo-genshin", GameName: "Genshin Impact", State: briefing.StateFresh, Generated: now, CachedAt: now,
		Stories: []briefing.Story{
			vid("Version 7.3 Now Available | Genshin Impact #Anastasya", "Genshin Impact", 14*24*time.Hour, true),
			vid("Version 7.4 Now Available fan edit", "Some Creator", 2*24*time.Hour, false),           // not the developer's
			vid("Version 7.2 Now Available | Genshin Impact", "Genshin Impact", 50*24*time.Hour, true), // too old
		}}
	v := LiveVersionVideo(b, now)
	if v == nil || !strings.HasPrefix(v.Title, "Version 7.3") {
		t.Fatalf("LiveVersionVideo = %v, want the official 7.3 video", v)
	}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now))
	for _, want := range []string{"Latest update · ", "Version 7.3 Now Available", "Genshin Impact on YouTube · Watch the announcement", "lists no changes"} {
		if !strings.Contains(tx, want) {
			t.Errorf("Discover lacks %q", want)
		}
	}
	if strings.Contains(tx, "No Genshin Impact patch notes in AFKed's sources yet") {
		t.Error("Discover still says no patch notes over the developer's version announcement")
	}
	// A trailer or a shop video is not an update.
	for _, title := range []string{"Lord of the Rings journeys into Fortnite!", "Danica's Character Trailer (Extract 4)"} {
		if reVersionLive.MatchString(title) {
			t.Errorf("%q counted as a version announcement", title)
		}
	}
}

// QA v0.95.2-RC3: Minecraft ("THE SNOWBALL SHOWDOWN STARTS NOW!") and
// Roblox ("unwrapping day 2 is here") posted their events live on their
// own channels while the Latest update card said nothing. A developer's own
// "on now" video from the last 14 days fills it; older, or someone else's,
// doesn't.
func TestLatestUpdateFromDevelopersEventVideo(t *testing.T) {
	now := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC)
	mk := func(title, src string, age int, official bool) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: title, Title: title, Source: src, Kind: "video", Official: official, URL: "https://www.youtube.com/watch?v=" + strings.ReplaceAll(title, " ", ""), Published: now.AddDate(0, 0, -age)}}
	}
	for _, c := range []struct {
		s    briefing.Story
		want bool
	}{
		{mk("THE SNOWBALL SHOWDOWN STARTS NOW!", "Minecraft", 5, true), true},
		{mk("rested? stretched? good. now let's go get 'em. unwrapping day 2 is here.", "Roblox", 4, true), true},
		{mk("THE ICE HOTEL IS OPEN! | EP 1", "Minecraft", 20, true), false},
		{mk("The new update is here!", "Some Creator", 1, false), false},
	} {
		got := LiveVersionVideo(briefing.Briefing{Stories: []briefing.Story{c.s}}, now) != nil
		if got != c.want {
			t.Errorf("%q: %v, want %v", c.s.Title, got, c.want)
		}
	}
}
