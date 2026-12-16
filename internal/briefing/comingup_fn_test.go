package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
)

// TestComingUpFromOfficialChannel (v0.93.6, founder: Epic's Fortnite news
// as a source; Epic's site answers AFKed with HTTP 403, so the developer's
// own channel is the official word): "December 17 🚨 Doctor Doom lands in
// Fortnite Reload" from Fortnite's channel is Coming up on Dec 16; the
// same words from a creator aren't.
func TestComingUpFromOfficialChannel(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 16, 7, 0, 0, 0, loc)
	mk := func(src, role string) Story {
		return Story{Item: sources.Item{ID: src, Title: "December 17 🚨 Doctor Doom lands in Fortnite Reload with a new Marvel map!", Source: src, Role: role, Kind: "video",
			Published: time.Date(2026, 12, 13, 18, 0, 0, 0, time.UTC)}}
	}
	ups := ComingUp(Briefing{Stories: []Story{mk("Fortnite", "official")}}, now)
	if len(ups) != 1 || ups[0].Name != "Doctor Doom" || ups[0].When(now) != "Thu Dec 17 · tomorrow" {
		t.Fatalf("got %+v", ups)
	}
	if ups := ComingUp(Briefing{Stories: []Story{mk("SypherPK", "creator")}}, now); len(ups) != 0 {
		t.Errorf("a creator's video dated something: %+v", ups)
	}
}

// TestComingUpEveryGame (QA v0.93.5 #1): Roblox's own video, GTA's
// published holiday schedule and Apex's dated live event each show; a
// game with nothing official dated shows nothing.
func TestComingUpEveryGame(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 16, 8, 0, 0, 0, loc)
	pub := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	rbx := Story{Item: sources.Item{ID: "r", Title: "bring an umbrella. or don't. Giftsplosion starts Dec 17.", Source: "Roblox", Role: "official", Kind: "video", Published: pub}}
	gta := Story{Item: sources.Item{ID: "g", Title: "Enjoy the Holidays in GTA Online with a Free Maibatsu MonstroCiti", Source: "Steam News", Official: true, Kind: "official", Published: pub,
		Dated: []string{"December 3–9: FIB Files are awarding 2X GTA$ and RP.", "December 17–January 6: Snow returns to Southern San Andreas with festive modes."}}}
	apex := Story{Item: sources.Item{ID: "a", Title: "Apex Legends: Winter Express Event", Source: "Steam News", Official: true, Kind: "official", Published: pub,
		Dated: []string{"December 8 – January 5: Winter Express returns as a limited-time mode."}}}
	want := map[string]string{
		"r": "Giftsplosion · Thu Dec 17 · tomorrow",
		"g": "Snow returns to Southern San Andreas with festive modes · Thu Dec 17 · tomorrow",
		"a": "Winter Express returns as a limited-time mode · Live · ends in 20 days",
	}
	for _, st := range []Story{rbx, gta, apex} {
		ups := ComingUp(Briefing{Stories: []Story{st}}, now)
		if len(ups) == 0 {
			t.Errorf("%s: nothing", st.ID)
			continue
		}
		if got := ups[0].Name + " · " + ups[0].When(now); got != want[st.ID] {
			t.Errorf("%s: %q, want %q", st.ID, got, want[st.ID])
		}
	}
	news := Story{Item: sources.Item{ID: "n", Title: "Patch notes for this week", Source: "Steam News", Official: true, Published: pub}}
	if ups := ComingUp(Briefing{Stories: []Story{news}}, now); len(ups) != 0 {
		t.Errorf("filler: %+v", ups)
	}
}

// TestComingUpLiveWhileStillNamed (QA v0.93.8: Apex's Winter Express): an
// event with no stated end stays "Live" while the developer's newer posts
// still talk about it, and goes once they stop.
func TestComingUpLiveWhileStillNamed(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, loc)
	trailer := Story{Item: sources.Item{Title: "Apex Legends™ Winter Express Event Trailer", Official: true, Source: "Steam News", URL: "https://x/t", Published: time.Date(2026, 12, 3, 0, 0, 0, 0, loc), Dated: []string{"The Winter Express Event embarks on December 8."}}}
	update := Story{Item: sources.Item{Title: "Apex Legends: Latest Update 12/15/2026", Official: true, Source: "Steam News", URL: "https://x/u", Published: time.Date(2026, 12, 15, 0, 0, 0, 0, loc), Summary: "Made adjustments to Winter Express’ matchmaking to shorten queue times."}}
	ups := ComingUp(Briefing{Stories: []Story{trailer, update}}, now)
	if len(ups) == 0 || !strings.Contains(ups[0].Name, "Winter Express") {
		t.Fatalf("Winter Express not live: %+v", ups)
	}
	if ups2 := ComingUp(Briefing{Stories: []Story{trailer}}, now); len(ups2) != 0 {
		t.Errorf("with nothing newer naming it, it's over: %+v", ups2)
	}
}

// TestComingUpFromBlizzardWhenLine (founder 2026-12-16: Winter Veil from
// Blizzard's own post): "When: December 15 – January 2" is the event's
// window; a second When line (Classic's dates) is not used.
func TestComingUpFromBlizzardWhenLine(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, loc)
	post := Story{Item: sources.Item{Title: "The Festive Feast of Winter Veil Fun Has Begun!", Official: true, Source: "Blizzard (World of Warcraft)", URL: "https://x/wv", Published: time.Date(2026, 12, 15, 17, 0, 0, 0, loc),
		Dated: []string{"When: December 15 – January 2.", "When: December 16 - January 2."}}}
	ups := ComingUp(Briefing{GameName: "World of Warcraft", Stories: []Story{post}}, now)
	if len(ups) == 0 || ups[0].Name != "The Festive Feast of Winter Veil" {
		t.Fatalf("no Winter Veil: %+v", ups)
	}
	u := ups[0]
	if u.Start.Day() != 15 || u.End.Month() != time.January || u.End.Day() != 2 || u.End.Year() != 2027 {
		t.Errorf("window %v – %v", u.Start, u.End)
	}
	if w := u.When(now); !strings.HasPrefix(w, "Live") {
		t.Errorf("when %q", w)
	}
}

// TestComingUpNoFiller (QA v0.93.9 B128): "Refer a Friend" and a FAQ are
// not coming up.
func TestComingUpNoFiller(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, loc)
	mk := func(title string) Story {
		return Story{Item: sources.Item{Title: title, Official: true, Source: "Path of Exile", URL: "https://x/" + title, Published: now.Add(-48 * time.Hour), Dated: []string{"Starts December 12, 2026."}}}
	}
	ups := ComingUp(Briefing{Stories: []Story{mk("Refer a Friend starts December 12"), mk("1.0 Full Release FAQ starts December 12")}}, now)
	if len(ups) != 0 {
		t.Errorf("filler: %+v", ups)
	}
}

// TestRobloxDevPostNotTheUpdate (QA v0.93.9 B127): a DevForum post for
// creators is never the latest update.
func TestRobloxDevPostNotTheUpdate(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	dev := Story{Item: sources.Item{Title: "Experiments: Break Down Results by Player Segments", Source: "Roblox (DevForum announcements)", Official: true, Published: now.Add(-24 * time.Hour)}}
	if p := (Briefing{Generated: now, Stories: []Story{dev}}).TopPatch(); p != nil {
		t.Errorf("dev post as the update: %s", p.Title)
	}
}

// TestCurrentScheduleLine (QA v0.93.9 B134): a monthly event post leads
// with this week's line.
func TestCurrentScheduleLine(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	p := &Story{Item: sources.Item{Title: "Enjoy the Holidays in GTA Online", Published: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
		Dated: []string{"December 3–9: FIB Files are awarding 2X GTA$ and RP.", "December 10–16: Take flight with doubled returns on Air Freight Cargo Sales."}}}
	if l := CurrentScheduleLine(p, now); !strings.Contains(l, "Air Freight") {
		t.Errorf("line %q", l)
	}
}

// TestComingUpReportedNoDate (QA v0.94.0): with no official date, a
// holiday the press reports this week is named honestly, without a date;
// an official one wins.
func TestComingUpReportedNoDate(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	press := Story{Item: sources.Item{Title: "World of Warcraft: Forever Officially Adds New Event, Quests, and Rewards", Summary: "World of Warcraft: Forever adds the Winter Veil event with new quests and rewards to collect.", Source: "Game Rant", Kind: "press", Published: now.Add(-24 * time.Hour)}}
	ups := ComingUp(Briefing{GameName: "WoW Forever", Stories: []Story{press}}, now)
	if len(ups) != 1 || ups[0].Name != "Winter Veil" || !ups[0].Reported || ups[0].When(now) != "reported by Game Rant · no official date yet" {
		t.Fatalf("got %+v", ups)
	}
	fn := Story{Item: sources.Item{Title: "Fortnite Winterfest 2026 release countdown: Exact release date and time", Source: "Destructoid", Kind: "press", Published: now.Add(-24 * time.Hour)}}
	if ups := ComingUp(Briefing{GameName: "Fortnite", Stories: []Story{fn}}, now); len(ups) != 1 || ups[0].Name != "Winterfest" {
		t.Errorf("got %+v", ups)
	}
}
