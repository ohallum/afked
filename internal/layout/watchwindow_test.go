package layout

import (
	"fmt"
	"testing"
	"time"

	"afked/internal/briefing"
)

// QA v0.95.2-RC7: Rocket League's Watch fell to 9 because seven official
// Shorts counted as a good page, so Watch stayed at 14 days and hid ten
// creators' videos from the last 30. Shorts don't make a page good.
func TestShortsDontKeepWatchNarrow(t *testing.T) {
	now := time.Date(2027, 1, 1, 19, 30, 0, 0, time.UTC)
	var b briefing.Briefing
	for i := 0; i < 8; i++ {
		s := briefing.Story{}
		s.Title, s.Source, s.Kind, s.Official, s.Short = fmt.Sprintf("New Rocket League event reward %d", i), "Rocket League", "video", true, true
		s.URL, s.Published = fmt.Sprintf("https://www.youtube.com/shorts/s%d", i), now.AddDate(0, 0, -2-i)
		b.TopVideos = append(b.TopVideos, s)
	}
	for i := 0; i < 6; i++ {
		s := briefing.Story{}
		s.Title, s.Source, s.Kind = fmt.Sprintf("Best Rocket League Settings guide part %d", i), fmt.Sprintf("Creator%d", i), "video"
		s.URL, s.Published = fmt.Sprintf("https://www.youtube.com/watch?v=l%d", i), now.AddDate(0, 0, -20)
		b.TopVideos = append(b.TopVideos, s)
	}
	if got := watchWindow(b, now); got != videoMaxAgeWide {
		t.Fatalf("eight Shorts kept Watch at %v; want %v so the creators' videos show", got, videoMaxAgeWide)
	}
}

// QA v0.95.2-RC7: League's Watch fell to 8 while competitive videos were
// hidden as vague hooks. Vague hooks stay out.
func TestCompetitiveTitlesAreInformative(t *testing.T) {
	v := func(title string) briefing.Story {
		s := briefing.Story{}
		s.Title, s.Kind, s.Source = title, "video", "Doublelift"
		return s
	}
	for _, in := range []string{
		"This is why Zeri has the HIGHEST ADC winrate",
		"Doublelift Explains Why He Isn't Rank 1 in NA",
		"What a FED Katarina in Challenger Looks Like.",
		"Best mechanics to learn at every rank in rocket league",
		"2026 League Stats just DROPPED. and WOW!",
	} {
		if !informative(v(in)) {
			t.Errorf("%q hidden as a vague hook", in)
		}
	}
	for _, out := range []string{"Riot made an oopsie.", "Riot has been COOKING.", "Bots Are Taking Over Rocket League…"} {
		if informative(v(out)) {
			t.Errorf("%q is a vague hook", out)
		}
	}
}

// QA v0.95.2-RC8: Call of Duty fell from 15 to 12. Widening Watch to 30
// days filled the page with older videos, so the top-up of this fortnight's
// JoeWo video and two Shorts never ran. Widening only ever adds.
func TestWideningKeepsTheFortnightsTopUp(t *testing.T) {
	now := time.Date(2027, 1, 1, 22, 30, 0, 0, time.UTC)
	var b briefing.Briefing
	add := func(title, ch string, days int, short bool) {
		s := briefing.Story{}
		s.Title, s.Source, s.Kind, s.Role, s.Short = title, ch, "video", "creator", short
		s.URL = fmt.Sprintf("https://www.youtube.com/watch?v=%011d", len(b.TopVideos))
		s.Published = now.AddDate(0, 0, -days)
		b.TopVideos = append(b.TopVideos, s)
	}
	// Three informative long videos from the last 14 days: too few, so
	// Watch widens to 30 days.
	for i := 0; i < 3; i++ {
		add(fmt.Sprintf("Warzone meta loadout guide %d", i), "MetaCreator", 2+i, false)
	}
	// Eight informative ones from 15–25 days ago fill the wide page.
	for i := 0; i < 8; i++ {
		add(fmt.Sprintf("Best Warzone settings guide %d", i), fmt.Sprintf("Older%d", i), 15+i, false)
	}
	// This fortnight's less descriptive creator video and a Short: a 14-day
	// page's top-up had them.
	add("I Brought Back the ORIGINAL M4 in Warzone.", "JoeWo", 3, false)
	add("A TEXTBOOK 1v4 in Warzone", "JoeWo", 10, true)
	if watchWindow(b, now) != videoMaxAgeWide {
		t.Fatal("setup: Watch should widen")
	}
	has := func(rows []vrow, title string) bool {
		for _, r := range rows {
			if r.s.Title == title {
				return true
			}
		}
		return false
	}
	if !has(watchRows(b, "", now, nil), "I Brought Back the ORIGINAL M4 in Warzone.") {
		t.Error("the fortnight's top-up video was lost when Watch widened")
	}
	if !has(watchRows(b, "shorts", now, nil), "A TEXTBOOK 1v4 in Warzone") {
		t.Error("the fortnight's Short was lost when Watch widened")
	}
}

// QA v0.95.2-RC8 (Call of Duty): past the fortnight, matches and offers whose
// dates have passed are over: "Kickoff Classic | Day 2 Playoffs", "…for FREE
// December 18–21." A dated recap ("Mods Spotlight, November 30 - December
// 4") and a mode guide ("New Tournament Mode Explained") stay.
func TestTimeBoundVideosEndWithTheirMoment(t *testing.T) {
	now := time.Date(2027, 1, 1, 22, 30, 0, 0, time.UTC)
	v := func(title string, days int) briefing.Story {
		s := briefing.Story{}
		s.Title, s.Kind, s.Official, s.Source = title, "video", true, "Call of Duty"
		s.Published = now.AddDate(0, 0, -days)
		return s
	}
	for _, out := range []briefing.Story{v("Kickoff Classic | Day 2 Playoffs", 19), v("Play the best-reviewed Call of Duty in a decade for FREE December 18–21.", 15)} {
		if curatedWithin(out, now, videoMaxAgeWide) || backfillVideo(out, now, videoMaxAgeWide) {
			t.Errorf("%q still listed", out.Title)
		}
	}
	for _, in := range []briefing.Story{v("ASA Cross-Platform Mods Spotlight, November 30 - December 4, 2026", 27), v("New Tournament Mode Explained, Rank, Rewards, Loot- Delta Force Updates", 22), v("Kickoff Classic | Day 2 Playoffs", 3)} {
		if !curatedWithin(in, now, videoMaxAgeWide) {
			t.Errorf("%q dropped", in.Title)
		}
	}
}
