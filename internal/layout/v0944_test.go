package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
)

// QA v0.94.3: "Winterfest · reported by Destructoid" sat over a
// "Destructoid · Official" badge. A reported event shows the site's badge.
func TestReportedEventNeverBadgedOfficial(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	ups := []briefing.Upcoming{
		{Name: "Winterfest", Index: -1, Source: "Destructoid", URL: "https://x/y", Reported: true},
		{Name: "Season 41", Index: -1, Source: "Blizzard", URL: "https://x/z", Start: now.Add(48 * time.Hour)},
	}
	ops, _, _ := comingUpCard(ApproxMeasurer{}, ups, 560, now)
	var texts []string
	for _, o := range ops {
		if o.Kind == OpText {
			texts = append(texts, o.Text)
		}
	}
	all := strings.Join(texts, "\n")
	if strings.Contains(all, "Destructoid · Official") || !strings.Contains(all, "\nDestructoid\n") {
		t.Errorf("reported event badge wrong:\n%s", all)
	}
	if !strings.Contains(all, "Blizzard · Official") {
		t.Errorf("official event lost its badge:\n%s", all)
	}
}

// QA v0.94.3 (7 builds): retail WoW's "Weekly Reset" tab was shown and
// empty: the tab check counted a live Winter Veil post, the page only drew
// its own subtopics' stories. Now both use the same candidates: a tab
// shows only when its page draws a card, and a patch post alone hides it.
func TestResetTabOnlyWhenItsPageDrawsACard(t *testing.T) {
	now := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	mk := func(st ...briefing.Story) briefing.Briefing {
		return briefing.Briefing{GameKey: "bnet-wow", GameName: "World of Warcraft", Generated: now, State: briefing.StateFresh, Stories: st}
	}
	patch := briefing.Story{Item: sources.Item{ID: "a", Title: "Weekly Reset Hotfixes: Patch 12.1.7 Notes for December 15",
		Category: sources.CatPatch, Official: true, Kind: "official", Published: now.Add(-20 * time.Hour)}}
	veil := briefing.Story{Item: sources.Item{ID: "b", Title: "The Festive Feast of Winter Veil Fun Has Begun!", URL: "https://x/veil",
		Category: "news", Official: true, Kind: "official", Published: now.Add(-30 * time.Hour)}}
	for name, c := range map[string]struct {
		b    briefing.Briefing
		want bool
	}{"patch only": {mk(patch), false}, "winter veil": {mk(patch, veil), true}} {
		shown := false
		for _, td := range gameTabs(c.b) {
			if !reResetLabel.MatchString(td.label) {
				continue
			}
			shown = true
			page := texts(Build(c.b, UIState{Tab: td.id}, ApproxMeasurer{}, 700, 4000, now))
			if !strings.Contains(page, "Winter Veil") {
				t.Errorf("%s: %q shown with no card: %s", name, td.label, page)
			}
		}
		if shown != c.want {
			t.Errorf("%s: reset tab shown = %v, want %v", name, shown, c.want)
		}
	}
}

// Founder decision (Dec 16, 12:44 PM; QA v0.94.4): Oblivion Remastered has
// no Watch button; every other game keeps it.
func TestOblivionHasNoWatchButton(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	hasWatch := func(key string) bool {
		b := briefing.Briefing{GameKey: key, GameName: cat.NameFor(key), Generated: now, State: briefing.StateFresh, Intel: cat.ProfileForKey(key)}
		for _, h := range Build(b, UIState{}, ApproxMeasurer{}, 700, 2000, now).Hits {
			if h.Action == ActWatch {
				return true
			}
		}
		return false
	}
	if hasWatch("steam-2623190") {
		t.Error("Oblivion Remastered still has the Watch button")
	}
	for _, k := range []string{"steam-730", "steam-2807960", "riot-lol"} {
		if !hasWatch(k) {
			t.Errorf("%s lost its Watch button", k)
		}
	}
}
