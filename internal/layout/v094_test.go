package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/nav"
	"afked/internal/sources"
)

// TestModePagesShowTheirMode (QA v0.93.9 B119): Call of Duty's "Zombies
// Guides · Zombies" never shows a streamer drama video; a Zombies guide
// does.
func TestModePagesShowTheirMode(t *testing.T) {
	d := nav.Dest{Key: "guides", Label: "Zombies Guides", Mode: "Zombies", Subs: []string{"Easter eggs", "Map guides"}}
	if ofMode(d, "COD's Secret Change Has Streamers Fighting Each Other") {
		t.Error("a drama video is not a Zombies guide")
	}
	if !ofMode(d, "Zombies Easter egg guide: the full main quest") {
		t.Error("a Zombies guide belongs there")
	}
	if !ofMode(nav.Dest{Mode: "Warzone & Multiplayer"}, "Warzone ranked rewards explained") {
		t.Error("either mode of a combined page")
	}
}

// TestEventsAreNotPatchNotes (QA v0.93.9 B119): an events page never lists
// patch notes, and an events page left with nothing is hidden.
func TestEventsAreNotPatchNotes(t *testing.T) {
	now := catchNow
	notes := briefing.Story{Item: sources.Item{ID: "p", Title: "Call of Duty: Modern Warfare 4 Season 1 Reloaded Patch Notes", URL: "https://example.com/p", Source: "Steam News", Official: true, Published: now.Add(-24 * time.Hour)}}
	b := briefing.Briefing{GameKey: "steam-1938090", GameName: "Call of Duty", State: briefing.StateFresh, Generated: now, CachedAt: now, Stories: []briefing.Story{notes}}
	for _, tb := range Tabs(b) {
		if strings.HasPrefix(tb.Label, "Events") {
			t.Errorf("an Events tab with only patch notes: %v", tb.Label)
		}
	}
}

// TestNoBalanceLineUnderChanges (QA v0.93.9 B129): "No balance changes
// since you last played." never sits under a card that lists changes.
func TestNoBalanceLineUnderChanges(t *testing.T) {
	now := catchNow
	p := briefing.Story{Item: sources.Item{ID: "p", Title: "Diablo IV Patch Notes", URL: "https://example.com/p", Source: "Blizzard (Diablo IV)", Official: true, Published: now.Add(-20 * 24 * time.Hour),
		Highlights: []string{"Necromancer: Before: You gain 5% Critical Strike Chance", "Necromancer: Now: You gain 10% Critical Strike Chance and 10% Attack Speed"}}}
	news := briefing.Story{Item: sources.Item{ID: "n", Title: "Diablo IV community spotlight", URL: "https://example.com/n", Source: "Blizzard (Diablo IV)", Official: true, Published: now.Add(-24 * time.Hour)}}
	b := briefing.Briefing{GameKey: "bnet-diablo4", GameName: "Diablo IV", State: briefing.StateFresh, Generated: now, CachedAt: now, AwayFrom: now.Add(-3 * 24 * time.Hour), Stories: []briefing.Story{p, news}}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now))
	if !strings.Contains(tx, "Necromancer") {
		t.Fatalf("no card:\n%s", tx)
	}
	if strings.Contains(tx, NoGameplayLine) {
		t.Errorf("contradiction under the card:\n%s", tx)
	}
}

// TestWatchButtonEveryGame (founder 2026-12-16, QA §4): the same Watch
// button at the end of the tab bar on every game, profiled or not; no
// Watch or Toolkit tab (Oblivion matches the others).
func TestWatchButtonEveryGame(t *testing.T) {
	now := catchNow
	for _, k := range []string{"steam-2623190", "riot-lol", "bnet-wow@forever", "steam-1938090"} {
		b := briefing.Briefing{GameKey: k, GameName: k, State: briefing.StateFresh, Generated: now}
		L := Build(b, UIState{}, ApproxMeasurer{}, 560, 1200, now)
		if !hasHit(L, ActWatch) {
			t.Errorf("%s: no Watch button", k)
		}
		for _, tb := range Tabs(b) {
			if tb.Label == "Watch" || tb.Label == "Toolkit" {
				t.Errorf("%s: %s is a tab", k, tb.Label)
			}
		}
	}
}
