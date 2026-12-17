package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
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
	if got != "Discover,Meta" { // D29: What's New is on Discover; Watch and Toolkit are fixed buttons (founder, 2026-12-16)
		t.Errorf("tabs %s", got)
	}
}

// TestPinControl: games with something to pin (WoW classes) get "Pin
// classes" on the catch-up; open, one chip per class; others get nothing.
// TestPinControl (founder, 2026-12-13): no pin control for classes, which
// all show; a game whose pins choose what's shown (Call of Duty's titles)
// keeps its control.
func TestPinControl(t *testing.T) {
	b := briefing.Briefing{GameName: "WoW Forever", Intel: catalog.ProfileFor("bnet-wow@forever")}
	rows := []briefing.CatchRow{{Text: "▲ Mage Ice Barrier", Label: "Buff", Index: 0}}
	ops, _, hits := catchUpCard(ApproxMeasurer{}, b, rows, UIState{PinOpen: true}, 700)
	if strings.Contains(opsText(ops), "Pin ") || hasHitIn(hits, ActIntelPinMenu) || hasHitIn(hits, ActIntelPin) {
		t.Fatalf("classes still have a pin control:\n%s", opsText(ops))
	}
	// Call of Duty's titles are chips now (audit 2026-12-14 P0-3): BO7,
	// BO6, MW4, Warzone, the install's lit; each toggles.
	cod := briefing.Briefing{GameName: "Call of Duty", Intel: catalog.ProfileFor("steam-1938090"), Titles: []string{"Black Ops 7", "Warzone"}}
	ops2, _, hits2 := titleBar(ApproxMeasurer{}, cod, 700)
	tx := opsText(ops2)
	for _, want := range []string{"BO7", "BO6", "MW4", "WZ", "CDL"} {
		if !strings.Contains(tx, want) {
			t.Errorf("title chips lack %s: %s", want, tx)
		}
	}
	if !hasHitIn(hits2, ActIntelPin) {
		t.Error("each title toggles")
	}
	lit := 0
	for _, o := range ops2 {
		if o.Kind == OpRoundRect && o.Y == 2 {
			lit++
		}
	}
	if lit != 2 {
		t.Errorf("%d titles lit, want the install's two", lit)
	}
	if got := TogglePin(TogglePin([]string{"Mage"}, "Priest"), "mage"); len(got) != 1 || got[0] != "Priest" {
		t.Errorf("toggle: %v", got)
	}
}

func hasHitIn(hs []Hit, a Action) bool {
	for _, h := range hs {
		if h.Action == a {
			return true
		}
	}
	return false
}

// TestNoVideoOnDiscover (founder, QA v0.94.4, 2026-12-17: "Remove the
// Worth Watching video card from Discover on every game… Keep the Watch
// button as the one way into videos"; replaces 2026-12-12's viral-video
// rule): not even a viral video is on Discover; it is on Watch.
func TestNoVideoOnDiscover(t *testing.T) {
	now := stateNow
	vid := func(id, title string, views int, hrs int) sources.Item {
		return sources.Item{ID: id, Title: title, Kind: "video", Role: "creator", Source: "Creator " + id, URL: "https://www.youtube.com/watch?v=" + id,
			Category: sources.CatVideo, Views: views, Published: now.Add(-time.Duration(hrs) * time.Hour)}
	}
	items := []sources.Item{
		{ID: "p", Title: "Patch 2.1 notes", Category: sources.CatPatch, Official: true, Kind: "official", Source: "Steam News", URL: "https://x/p", Published: now.Add(-5 * time.Hour), Highlights: []string{"Dash cooldown reduced from 8s to 6s"}},
		vid("v1", "Ranked tips for the new season", 18000, 20),
		vid("v2", "Best settings for more FPS in Starfall Arena", 25000, 30),
		vid("viral", "Starfall Arena's new hero trailer broke the internet", 3200000, 40),
		vid("v3", "Every change in patch 2.1 explained", 12000, 10),
	}
	b := briefing.Build(briefing.Input{GameKey: "steam-1", GameName: "Starfall Arena", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings(),
		Game: &store.GameState{Launches: 2, LastEnd: now.AddDate(0, 0, -3), Shown: map[string]int64{}}})
	for _, w := range []float64{560, 760, 1180} {
		txt := texts(Build(b, UIState{}, ApproxMeasurer{}, w, 4000, now))
		if strings.Contains(txt, "broke the internet") || strings.Contains(txt, "Ranked tips") || strings.Contains(strings.ToLower(txt), "worth watching") {
			t.Fatalf("width %v: a video on Discover:\n%s", w, txt)
		}
	}
	if txt := texts(Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 760, 4000, now)); !strings.Contains(txt, "broke the internet") {
		t.Fatalf("viral video not on Watch:\n%s", txt)
	}
}
