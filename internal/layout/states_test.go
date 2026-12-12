package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
	"afked/internal/store"
)

// v0.71 P0.3: one state block, a footer that never repeats it, no error
// on a cold start, a saved briefing when offline, and no empty tabs.

var stateNow = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

func stateCases() map[string]briefing.Input {
	old := []sources.Item{{ID: "a", Title: "Old patch notes", Published: stateNow.Add(-40 * 24 * time.Hour), Source: "steam-news", Category: sources.CatPatch}}
	gs := &store.GameState{Name: "X", LastEnd: stateNow.Add(-2 * time.Hour), Shown: map[string]int64{"a": stateNow.Add(-3 * time.Hour).Unix()}}
	set := store.DefaultSettings()
	return map[string]briefing.Input{
		"bc2-nosource":      {GameKey: "ea-bc2", GameName: "Battlefield: Bad Company 2", NoSources: true, Now: stateNow, Settings: set},
		"swbf2-offline":     {GameKey: "local-swbf2", GameName: "Star Wars Battlefront II", Offline: true, Now: stateNow, Settings: set},
		"swbf2-offline-old": {GameKey: "local-swbf2", GameName: "Star Wars Battlefront II", Offline: true, Items: old, CachedAt: stateNow.Add(-5 * time.Hour), Game: gs, Now: stateNow, Settings: set},
		"cold-start":        {GameKey: "steam-2694490", GameName: "Path of Exile 2", Now: stateNow, Settings: set},
		"cold-checking":     {GameKey: "steam-2694490", GameName: "Path of Exile 2", Fetching: true, Now: stateNow, Settings: set},
		"caught-up":         {GameKey: "steam-1", GameName: "Game", Items: old, CachedAt: stateNow.Add(-time.Minute), Game: gs, Now: stateNow, Settings: set},
	}
}

var statePhrases = []string{"All caught up", "Couldn't check", "No briefing sources", "No news source", "You're caught up", "You're offline", "Showing saved"}

func TestOneStateBlock(t *testing.T) {
	want := map[string]map[string]int{ // Catch Up: phrase -> exactly this many
		"bc2-nosource":      {"No briefing sources": 1},
		"swbf2-offline":     {"Couldn't check": 1},
		"swbf2-offline-old": {"Couldn't check": 1},
		"cold-start":        {},
		"cold-checking":     {},
		"caught-up":         {"All caught up": 1},
	}
	for name, in := range stateCases() {
		b := briefing.Build(in)
		for _, tab := range GameTabs(b) {
			L := Build(b, UIState{Tab: tab.ID}, ApproxMeasurer{}, 760, 900, stateNow)
			body := texts(L)
			foot := opsText(L.Footer)
			for _, p := range statePhrases {
				n := strings.Count(body, p)
				w := 0
				if tab.ID == 0 {
					w = want[name][p]
				}
				if n != w {
					t.Errorf("%s / %s: %q ×%d, want %d", name, tab.Label, p, n, w)
				}
				if strings.Contains(foot, p) {
					t.Errorf("%s / %s: footer repeats %q", name, tab.Label, p)
				}
			}
		}
	}
}

func TestOfflineShowsSavedBriefing(t *testing.T) {
	b := briefing.Build(stateCases()["swbf2-offline-old"])
	if b.State != briefing.StateCached || len(b.Stories) == 0 {
		t.Fatalf("state %d, %d stories: want the saved briefing", b.State, len(b.Stories))
	}
	txt := texts(Build(b, UIState{}, ApproxMeasurer{}, 760, 900, stateNow))
	if !strings.Contains(txt, "Showing your saved briefing from 5h ago") || !strings.Contains(txt, "Old patch notes") {
		t.Errorf("want one banner and the saved items:\n%s", txt)
	}
	if strings.Contains(txt, "caught up") {
		t.Error("a failed check never says caught up")
	}
}

func TestColdStartNeverShowsError(t *testing.T) {
	// Before the first fetch ends (or before it even started, the v0.69
	// flash) the state is checking, never an error.
	for _, k := range []string{"cold-start", "cold-checking"} {
		b := briefing.Build(stateCases()[k])
		if b.State != briefing.StateLoading {
			t.Errorf("%s: state %d, want loading", k, b.State)
		}
		if txt := allText(Build(b, UIState{}, ApproxMeasurer{}, 760, 900, stateNow)); strings.Contains(txt, "Couldn't") {
			t.Errorf("%s: error text before any check failed", k)
		}
	}
}

func TestFooterSaysWhenUpdated(t *testing.T) {
	in := stateCases()["caught-up"]
	in.CachedAt = stateNow.Add(-4 * time.Minute)
	L := Build(briefing.Build(in), UIState{}, ApproxMeasurer{}, 760, 900, stateNow)
	if f := opsText(L.Footer); !strings.Contains(f, "Updated 4m ago") {
		t.Errorf("footer: %q", f)
	}
}

func TestNoSourceShowsToolkit(t *testing.T) {
	b := briefing.Build(stateCases()["bc2-nosource"])
	b.Resources = nil
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 900, stateNow)
	if txt := strings.ReplaceAll(texts(L), "\n", " "); !strings.Contains(txt, "Here's what we've got:") || !strings.Contains(txt, "Suggest a resource") {
		t.Errorf("E4 needs the Toolkit and a suggest button:\n%s", texts(L))
	}
}

// TestEmptyTabsHidden (L1): a tab shows only with something in it, and
// the bar closes up in the usual order.
func TestEmptyTabsHidden(t *testing.T) {
	patch := sources.Item{ID: "p", Title: "Patch 1.2 notes", Published: stateNow.Add(-time.Hour), Source: "steam-news", Category: sources.CatPatch}
	b := briefing.Build(briefing.Input{GameKey: "steam-1", GameName: "Game", Items: []sources.Item{patch}, CachedAt: stateNow, Now: stateNow, Settings: store.DefaultSettings()})
	var labels []string
	for _, tb := range GameTabs(b) {
		labels = append(labels, tb.Label)
	}
	got := strings.Join(labels, ",")
	for _, never := range []string{"Events", "Community"} {
		if strings.Contains(got, never) {
			t.Errorf("empty %s tab shown: %s", never, got)
		}
	}
	if got != "Catch Up,What's New,Meta,Watch,Toolkit" {
		t.Errorf("tabs %s", got)
	}
}
