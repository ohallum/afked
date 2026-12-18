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

// QA v0.94.5: WoW Forever's Events & Resets filled and pushed Patch Notes
// behind "›". On a tab row that doesn't fit, Patch Notes moves to just
// after Discover, so it is always in view.
func TestPatchNotesTabAlwaysInView(t *testing.T) {
	now := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	patch := briefing.Story{Item: sources.Item{ID: "a", Title: "Weekly Reset Hotfixes: Patch 12.1.7 Notes for December 15",
		Category: sources.CatPatch, Official: true, Kind: "official", Published: now.Add(-20 * time.Hour)}}
	veil := briefing.Story{Item: sources.Item{ID: "b", Title: "The Festive Feast of Winter Veil Fun Has Begun!", URL: "https://x/veil",
		Category: "news", Official: true, Kind: "official", Published: now.Add(-30 * time.Hour)}}
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	b := briefing.Briefing{GameKey: "bnet-wow", GameName: "World of Warcraft", Generated: now, State: briefing.StateFresh,
		Stories: []briefing.Story{patch, veil}, LatestPatch: &patch, Intel: cat.ProfileForKey("bnet-wow")}
	tabs := gameTabs(b)
	pos := -1
	for i, td := range tabs {
		if td.label == "Patch Notes" || strings.HasPrefix(td.label, "Patch Notes") {
			pos = i
		}
	}
	if pos < 2 {
		t.Fatalf("setup: Patch Notes at %d in %d tabs", pos, len(tabs))
	}
	for _, w := range []float64{360, 420, 560, 700} {
		L := Build(b, UIState{}, ApproxMeasurer{}, w, 1400, now)
		if !strings.Contains(texts(Layout{Content: L.Header}), "Patch Notes") {
			t.Errorf("width %v: Patch Notes not in the tab row: %s", w, texts(Layout{Content: L.Header}))
		}
	}
}

// A tab row that doesn't fit uses short names first, so every tab stays
// in view (QA v0.94.5: WoW Forever's seven tabs).
func TestShortTabNames(t *testing.T) {
	for in, want := range map[string]string{"Builds & Talents": "Builds", "Patch Notes · All modes": "Patch Notes", "Raids & Dungeons": "Raids", "Optimize": "Optimize", "Meta & Loadouts · Warzone": "Meta"} {
		if got := shortTabLabel(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

// QA v0.94.7-RC4: a "1" badge on Patch Notes pushed WoW Forever's The
// Tavern behind "›" at 627 px. A row that fits without a badge still fits,
// every tab in the same order, with it: the spacing tightens first.
func TestBadgeNeverPushesATabOut(t *testing.T) {
	now := time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC)
	patch := briefing.Story{Item: sources.Item{ID: "a", Title: "WoW: Forever Hotfixes - December 17, 2026",
		Category: sources.CatPatch, Official: true, Kind: "official", Published: now.Add(-14 * time.Hour)}}
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	mk := func(badge bool) briefing.Briefing {
		seen := map[string]time.Time{}
		for _, d := range []string{"builds:Builds & Talents", "prog:Raids & Dungeons", "farming:Farming", "events:Events & Resets", "patch:Patch Notes", "mods:Addons"} {
			seen[d] = now.Add(-time.Hour)
		}
		return briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Generated: now, State: briefing.StateFresh,
			Stories: []briefing.Story{patch}, LatestPatch: &patch, LatestPatchNew: badge, Intel: cat.ProfileForKey("bnet-wow@forever"), TabsSeen: seen}
	}
	tried, first := 0, 0.0
	for w := 360.0; w <= 900; w += 3 {
		h0 := texts(Layout{Content: Build(mk(false), UIState{}, ApproxMeasurer{}, w, 1400, now).Header})
		if strings.Contains(h0, "›") {
			continue
		}
		if first == 0 {
			first = w // the narrowest row that fits without a badge
		}
		h1 := texts(Layout{Content: Build(mk(true), UIState{}, ApproxMeasurer{}, w, 1400, now).Header})
		tried++
		// From 620 px (QA captures at 627) a badge never pushes a tab out or
		// reorders the row (RC4 code pushed The Tavern out from 678 to 699).
		if w >= 620 && (strings.Contains(h1, "›") || strings.Replace(h1, "\n1\n", "\n", 1) != h0) {
			t.Errorf("width %v: the badge pushed a tab out:\nwithout %s\nwith    %s", w, h0, h1)
		}
	}
	if tried == 0 {
		t.Fatal("setup: no width fits the row")
	}
}
