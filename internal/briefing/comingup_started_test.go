package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.94.7-RC2: Fortnite's "Doctor Doom" and Roblox's "Giftsplosion",
// both official and starting Dec 17 with no stated end, left Coming up the
// morning after. An item announced ahead of its day stays a week as
// "Started Thu Dec 17"; an end another post states this week makes it
// "Live · ends in …, per IGN"; a notice that something ends never shows.
func TestStartedEventsStayAWeek(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 18, 3, 52, 0, 0, loc)
	st := func(title, src string, official bool, pub time.Time, ends time.Time) Story {
		return Story{Item: sources.Item{Title: title, Source: src, Official: official, Published: pub, URL: "https://x/" + title}, Ends: ends}
	}
	b := Briefing{GameName: "Fortnite", Stories: []Story{
		st("December 17 🚨 Doctor Doom lands in Fortnite Reload with a new Marvel map!", "Fortnite", true, time.Date(2026, 12, 13, 18, 36, 0, 0, time.UTC), time.Time{}),
	}}
	ups := ComingUp(b, now)
	if len(ups) != 1 || ups[0].When(now) != "Started Thu Dec 17" {
		t.Fatalf("Fortnite: %+v", ups)
	}
	if w := ups[0].When(time.Date(2026, 12, 17, 12, 0, 0, 0, loc)); w != "Live" {
		t.Errorf("on its start day: %q, want Live", w)
	}
	if ups := ComingUp(b, now.AddDate(0, 0, 7)); len(ups) != 0 {
		t.Errorf("a week after its start: %+v", ups)
	}

	b = Briefing{GameName: "Roblox", Stories: []Story{
		st("bring an umbrella. or don't. Giftsplosion starts Dec 17.", "Roblox", true, time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC), time.Time{}),
		st("Roblox Giftsplosion Returns With Free Avatar Items Until the End of December", "IGN", false, time.Date(2026, 12, 17, 22, 16, 0, 0, time.UTC), time.Date(2026, 12, 31, 23, 59, 0, 0, loc)),
	}}
	ups = ComingUp(b, now)
	if len(ups) != 1 || ups[0].When(now) != "Live · ends in 13 days, per IGN" {
		t.Fatalf("Roblox: %+v %q", ups, func() string {
			if len(ups) > 0 {
				return ups[0].When(now)
			}
			return ""
		}())
	}

	b = Briefing{GameName: "7 Days to Die", Stories: []Story{
		st("Older Builds: Epic Online Services Support Ends December 14", "The Fun Pimps on Steam", true, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), time.Time{}),
	}}
	for _, u := range ComingUp(b, now) {
		t.Errorf("an end-of-support notice in Coming up: %q", u.Name+" · "+u.When(now))
	}
}

// QA v0.94.7-RC3: Deep Rock Galactic's Coming up read "Yuletide 2026 -
// Preview · Started Thu Dec 17" under Ghost Ship's own "Yuletide 2026 is
// now live!" from that day. The developer saying so makes it Live.
func TestDeveloperSaysLive(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 18, 6, 45, 0, 0, loc)
	b := Briefing{GameName: "Deep Rock Galactic", Stories: []Story{
		{Item: sources.Item{Title: "Yuletide 2026 - Preview", Summary: "Yuletide arrives on December 17.", Source: "Ghost Ship Games on Steam", Official: true, Published: time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), URL: "https://x/p"}},
		{Item: sources.Item{Title: "Yuletide 2026 is now live!", Summary: "Unlock the new Shooting Stars hat.", Source: "Ghost Ship Games on Steam", Official: true, Published: time.Date(2026, 12, 17, 17, 0, 0, 0, time.UTC), URL: "https://x/l"}},
	}}
	ups := ComingUp(b, now)
	if len(ups) != 1 || ups[0].When(now) != "Live" {
		w := ""
		if len(ups) > 0 {
			w = ups[0].Name + " · " + ups[0].When(now)
		}
		t.Fatalf("got %d rows, %q; want one Live row", len(ups), w)
	}
}
