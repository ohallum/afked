package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/resources"
	"afked/internal/sources"
)

func resBriefing(t *testing.T, key, name string) briefing.Briefing {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	g := c.LookupKey(key)
	var comms []catalog.Community
	if g != nil {
		comms = g.Communities
	}
	return briefing.Briefing{GameKey: key, GameName: name, Resources: resources.For(key, c, comms)}
}

// TestToolkitTab (navigation handoff): Resources is the Toolkit tab
// (the old route still lands there), two-column cards at standard widths,
// favorites first, filters and search combine, Discord never dominates.
func TestToolkitTab(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := resBriefing(t, "bnet-wow@retail", "World of Warcraft")
	for _, st := range []UIState{{Tab: TabToolkit}, {Page: PageResources}} {
		L := Build(b, st, ApproxMeasurer{}, 760, 4000, now)
		txt := allText(L)
		for _, want := range []string{"Every gamer needs a toolkit.", "Everything worth bookmarking for your game.", "Essential resources", "Raidbots", "raidbots.com", "Suggest a resource"} {
			if !strings.Contains(txt, want) {
				t.Fatalf("missing %q", want)
			}
		}
		for _, a := range []Action{ActResOpen, ActResStar, ActTabFilter, ActTabSearch, ActResSuggest} {
			if !hasHit(L, a) {
				t.Fatalf("missing control %v", a)
			}
		}
		// Two columns: some cards start at the right half.
		right := false
		for _, h := range L.Hits {
			right = right || (h.Action == ActResOpen && h.X > 760/2)
		}
		if !right {
			t.Fatal("two-column cards at 760")
		}
	}
	for _, it := range navItems(b) {
		if it.id == NavResources {
			t.Fatal("Resources is a tab now, not a sidebar item")
		}
	}
	var ix int
	for i, x := range b.Resources {
		if x.ID == "murlok" {
			ix = i
		}
	}
	st := UIState{Tab: TabToolkit, ResPrefs: resources.Prefs{Favorites: map[string]bool{b.Resources[ix].ID: true}}}
	if !strings.Contains(allText(Build(b, st, ApproxMeasurer{}, 760, 4000, now)), "Your favorites") {
		t.Fatal("favorites first")
	}
	st = UIState{Tab: TabToolkit, TabFilter: "Builds", Query: "sim"}
	ft := allText(Build(b, st, ApproxMeasurer{}, 760, 4000, now))
	if !strings.Contains(ft, "1 result") || !strings.Contains(ft, "Raidbots") || strings.Contains(ft, "Warcraft Logs") {
		t.Fatalf("combined filter wrong:\n%s", ft)
	}
}

// TestResourcesEmptyAndNarrow: an unknown game gets an honest empty state;
// every width renders without overflow of the main controls.
func TestResourcesEmptyAndNarrow(t *testing.T) {
	now := time.Now()
	b := briefing.Briefing{GameKey: "unknown-123", GameName: "Some Indie Game"}
	if txt := allText(Build(b, UIState{Tab: TabToolkit}, ApproxMeasurer{}, 400, 900, now)); !strings.Contains(txt, "No verified resources") {
		t.Fatal("empty state missing")
	}
	for _, w := range []float64{400, 520, 760, 900} {
		L := Build(resBriefing(t, "steam-620", "Portal 2"), UIState{Tab: TabToolkit}, ApproxMeasurer{}, w, 1400, now)
		for _, op := range L.Content {
			if op.Kind == OpText && op.X+(ApproxMeasurer{}).Width(op.Text, op.Font) > w+1 {
				t.Fatalf("width %v: %q overflows", w, op.Text)
			}
		}
	}
}

// TestForeverTierSetsAndMetaVideos (founder, 2026-12-11): WoW Forever's
// Meta has "Tier Sets" with a way to see every set (Wowhead, Icy Veins);
// nerf news and vlogs aren't "meta builds" videos.
func TestForeverTierSetsAndMetaVideos(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := resBriefing(t, "bnet-wow@forever", "WoW Forever")
	b.ApplyTags([]string{"mmo", "rpg"})
	vid := func(id, title string) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: id, Title: title, Kind: "video", Role: "creator", Source: "C" + id, Views: 10000, Published: now.Add(-12 * time.Hour), URL: "https://youtu.be/" + id}}
	}
	b.TopVideos = []briefing.Story{vid("n", "WoW Forever Raids NERFED"), vid("s", "Becoming Strongest Warrior EU - I have no idea where to even start"), vid("t", "WoW Forever Tier List: Best DPS Specs for Raids")}
	meta := tabID("meta")
	chips := TabFilters(b, UIState{Tab: meta})
	tierChip := false
	for _, c := range chips {
		tierChip = tierChip || (c.ID == "tiers" && c.Label == "Tier Sets")
	}
	if !tierChip {
		t.Fatalf("MMO Meta: Tier Sets chip, got %+v", chips)
	}
	for _, f := range []string{"", "tiers"} {
		L := Build(b, UIState{Tab: meta, TabFilter: f}, ApproxMeasurer{}, 760, 4000, now)
		txt := allText(L)
		if strings.Contains(txt, "Raids NERFED") || strings.Contains(txt, "Becoming Strongest") {
			t.Fatalf("filter %q: nerf news / vlog shown as meta builds", f)
		}
		if !strings.Contains(txt, "See every tier set") || !strings.Contains(txt, "Wowhead: Forever item sets") {
			t.Fatalf("filter %q: a way to see every tier set", f)
		}
		if !strings.Contains(txt, "Tier List: Best DPS") {
			t.Fatalf("filter %q: the tier-list video belongs here", f)
		}
	}
}
