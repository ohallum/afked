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
