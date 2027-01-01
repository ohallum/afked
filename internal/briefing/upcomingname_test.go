package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC3/RC4: CS2's Coming up listed "Counter-Strike 2 Update" and
// "FURIA, Champions of Singapore" for Jan 1, Apex "Latest Update 12/15/2026"
// for Jan 5. A dated line is named by what it says begins, when the post's
// title is a generic label or about something else; one thing on one day is
// listed once.
func TestUpcomingNamedByItsLine(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	mk := func(id, title, line string) Story {
		return Story{Item: sources.Item{ID: id, Title: title, Source: "Steam News", Official: true, Kind: "official", URL: "https://store.steampowered.com/news/" + id,
			Published: time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC), Dated: []string{line}}}
	}
	b := Briefing{GameKey: "steam-730", GameName: "Counter-Strike 2", Stories: []Story{
		mk("a", "Counter-Strike 2 Update", "Added the next collection of service medals that will become available starting January 1, 2027."),
		mk("b", "FURIA, Champions of Singapore", "Beginning January 1, 2027, the newest Service Medal will be available in-game for players who reach Global General."),
		mk("c", "Apex Legends: Latest Update 12/15/2026", "While a new Battle Pass and Split 2 started today, the official mid season update begins on January 5th."),
	}}
	var names []string
	for _, u := range ComingUp(b, now) {
		names = append(names, u.Name)
	}
	j := strings.Join(names, " | ")
	for _, bad := range []string{"Counter-Strike 2 Update", "FURIA", "Latest Update"} {
		if strings.Contains(j, bad) {
			t.Errorf("Coming up names a post title: %s", j)
		}
	}
	if strings.Count(strings.ToLower(j), "service medal") != 1 || !strings.Contains(strings.ToLower(j), "mid season update") {
		t.Errorf("Coming up: %s", j)
	}
}
