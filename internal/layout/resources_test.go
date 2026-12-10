package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/resources"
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

// TestResourcesPage: header, essentials, categories, star and open
// controls, suggest button; Resources sits right above Settings.
func TestResourcesPage(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := resBriefing(t, "bnet-wow@retail", "World of Warcraft")
	L := Build(b, UIState{Page: PageResources}, ApproxMeasurer{}, 760, 3000, now)
	txt := allText(L)
	for _, want := range []string{"Your gaming toolkit", "Everything worth bookmarking", "Essentials", "Raidbots", "Suggest a resource"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q", want)
		}
	}
	for _, a := range []Action{ActResOpen, ActResStar, ActResFilter, ActResSuggest} {
		if !hasHit(L, a) {
			t.Fatalf("missing control %v", a)
		}
	}
	items := navItems(b)
	if len(items) < 2 || items[len(items)-2].id != NavResources || items[len(items)-1].id != NavSettings {
		t.Fatal("Resources must sit immediately above Settings")
	}
	// Starred: My Toolkit appears and lists it first.
	var ix int
	for i, x := range b.Resources {
		if x.ID == "murlok" {
			ix = i
		}
	}
	st := UIState{Page: PageResources, ResPrefs: resources.Prefs{Favorites: map[string]bool{b.Resources[ix].ID: true}}}
	if !strings.Contains(allText(Build(b, st, ApproxMeasurer{}, 760, 3000, now)), "My Toolkit") {
		t.Fatal("My Toolkit missing with a favorite")
	}
	// Filters + search combine.
	st = UIState{Page: PageResources, ResCat: "Builds", ResIntent: "improve build", Query: "sim"}
	ft := allText(Build(b, st, ApproxMeasurer{}, 760, 3000, now))
	if !strings.Contains(ft, "1 result") || !strings.Contains(ft, "Raidbots") || strings.Contains(ft, "Warcraft Logs") {
		t.Fatalf("combined filter wrong:\n%s", ft)
	}
}

// TestResourcesEmptyAndNarrow: an unknown game gets an honest empty state;
// every width renders without overflow of the main controls.
func TestResourcesEmptyAndNarrow(t *testing.T) {
	now := time.Now()
	b := briefing.Briefing{GameKey: "unknown-123", GameName: "Some Indie Game"}
	if txt := allText(Build(b, UIState{Page: PageResources}, ApproxMeasurer{}, 400, 900, now)); !strings.Contains(txt, "No verified resources") {
		t.Fatal("empty state missing")
	}
	for _, w := range []float64{400, 520, 760, 900} {
		L := Build(resBriefing(t, "steam-620", "Portal 2"), UIState{Page: PageResources}, ApproxMeasurer{}, w, 1400, now)
		for _, op := range L.Content {
			if op.Kind == OpText && op.X+(ApproxMeasurer{}).Width(op.Text, op.Font) > w+1 {
				t.Fatalf("width %v: %q overflows", w, op.Text)
			}
		}
	}
}
