package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

func TestEdgeOpportunitiesWarnings(t *testing.T) {
	h := func(x int) time.Time { return now.Add(-time.Duration(x) * time.Hour) }
	lo := []sources.Slot{{Name: "Muzzle", Value: "VT-7"}, {Name: "Barrel", Value: "16.5in Long"}, {Name: "Optic", Value: "Slate"}, {Name: "Magazine", Value: "60 Round"}}
	items := []sources.Item{
		{ID: "p", Title: "Season 1 Reloaded Patch Notes", Category: sources.CatPatch, Official: true, Source: "Steam News", Published: h(48), URL: "https://x/p",
			Highlights: []string{"Feng 82 damage increased from 30 to 36", "Kar98k headshot multiplier reduced from 2.0 to 1.6", "Fixed a crash"}},
		{ID: "l1", Title: "Best Feng 82 loadout in Warzone", Role: "site", Kind: "press", Source: "CharlieIntel", Publisher: "CharlieIntel", Published: h(20), URL: "https://x/l1",
			Loadout: lo, LoadoutName: "Feng 82"},
		{ID: "l2", Title: "Feng 82 is the new meta after the buff", Role: "community", Kind: "community", Source: "r/CODWarzone", Publisher: "r/CODWarzone", Engagement: 3800, Comments: 412, Published: h(10), URL: "https://x/l2",
			TLDR: []string{"It's great but only works if you run the long barrel, otherwise the recoil is rough."}, TLDRVotes: 900},
		{ID: "v1", Title: "Feng 82 loadout is BROKEN now", Kind: "video", Role: "creator", Source: "JGOD", Views: 412000, Published: h(30), URL: "https://y/v1"},
		{ID: "g", Title: "Old Kar98k sniper build guide", Category: sources.CatGuide, Role: "site", Kind: "press", Source: "Dexerto", Published: h(24 * 10), URL: "https://x/g"},
		{ID: "e", Title: "Double XP weekend ends Dec 3", Category: sources.CatEvent, Role: "site", Kind: "press", Source: "CharlieIntel", Published: h(24 * 5), URL: "https://x/e"},
		{ID: "b", Title: "Gold camo glitch patched out", Role: "site", Kind: "press", Source: "Dexerto", Published: h(6), URL: "https://x/b"},
	}
	g := &store.GameState{Launches: 3, LastEnd: now.AddDate(0, 0, -7), Shown: map[string]int64{"g": 1}}
	b := Build(Input{GameName: "Call of Duty", Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	e := b.Edge
	if e == nil {
		t.Fatal("a strong, evidenced loadout should be the Edge")
	}
	if !strings.Contains(e.Headline, "Feng 82") || len(e.Story.Loadout) != 4 || !strings.Contains(e.Do, "Feng 82") {
		t.Fatalf("edge: %+v", e)
	}
	kinds := map[string]bool{}
	for _, ev := range e.Evidence {
		kinds[ev.Kind] = true
	}
	// Reddit is link-out only (Founder Cost Mandate §9): evidence links the
	// report and the video; the Reddit thread is never used as data.
	if !kinds["video"] || !kinds["report"] || kinds["discussion"] {
		t.Fatalf("collective evidence should link the report and the video, never Reddit: %+v", e.Evidence)
	}
	if e.Version != "Season 1 Reloaded" {
		t.Fatalf("version %q", e.Version)
	}
	var lim bool
	for _, s := range b.Stories {
		for _, ev := range s.Evidence {
			if ev.Kind == "limitation" {
				lim = true
			}
		}
	}
	if lim {
		t.Fatal("no limitations from Reddit comments without authorization (link-out only)")
	}
	var opp []string
	for _, o := range b.Opportunities {
		opp = append(opp, o.Kind+":"+o.Text)
	}
	if !strings.Contains(strings.Join(opp, "|"), "Buffed: Feng 82 damage 30 → 36 (+20%)") {
		t.Fatalf("buff opportunity: %v", opp)
	}
	var ws []string
	for _, w := range b.Warnings {
		ws = append(ws, w.Text)
	}
	j := strings.Join(ws, "|")
	for _, want := range []string{"Nerfed: Kar98k headshot multiplier", "Possibly outdated: Old Kar98k sniper build guide", "Gold camo glitch patched out", "Ended Dec 3: Double XP weekend"} {
		if !strings.Contains(j, want) {
			t.Errorf("warning %q missing: %v", want, ws)
		}
	}
	// No Edge when nothing is strong enough.
	weak := Build(Input{GameName: "G", Items: []sources.Item{{ID: "w", Title: "Some guide", Category: sources.CatGuide, Role: "site", Kind: "press", Source: "S", Published: h(5), URL: "https://x/w"}},
		Game: &store.GameState{Shown: map[string]int64{}}, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if weak.Edge != nil {
		t.Fatal("never force an Edge")
	}
	_ = intel.Meta
}

// TestLatestPatchNotRepeated: the Edge and Before You Play never repeat the
// patch the Latest Patch card shows (founder, 2026-12-10: "showing patch
// notes twice").
func TestLatestPatchNotRepeated(t *testing.T) {
	h := func(x int) time.Time { return now.Add(-time.Duration(x) * time.Hour) }
	items := []sources.Item{
		{ID: "p", Title: "League of Legends Patch 26.24 Notes", Category: sources.CatPatch, Official: true, Source: "League of Legends (Riot)", Published: h(20), URL: "https://x/p",
			Highlights: []string{"Akshan: Damage 8 → 12", "Wall Damage 140 → 120", "Kai'Sa: Damage 40 → 35"}},
		{ID: "m", Title: "Best Akshan build after the buff", Role: "site", Kind: "press", Source: "Mobalytics", Published: h(8), URL: "https://x/m", Engagement: 1500},
		{ID: "old", Title: "League of Legends Patch 26.23 Notes", Category: sources.CatPatch, Official: true, Source: "League of Legends (Riot)", Published: h(24 * 14), URL: "https://x/old",
			Highlights: []string{"Annie: Tibbers Health 1150 → 1275", "Ahri: Damage 60 → 70"}},
	}
	g := &store.GameState{Launches: 3, LastEnd: now.AddDate(0, 0, -7)}
	b := Build(Input{GameName: "League of Legends", Items: items, Game: g, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if b.LatestPatch == nil {
		t.Fatal("fixture should have a latest patch")
	}
	same := func(st Story) bool { return st.URL == b.LatestPatch.URL || st.URL == "https://x/old" }
	if b.Edge != nil && same(b.Edge.Story) {
		t.Fatalf("Edge repeats the Latest Patch card: %q", b.Edge.Headline)
	}
	for _, tk := range b.BeforeYouPlay {
		if tk.Index >= 0 && tk.Index < len(b.Stories) && same(b.Stories[tk.Index]) {
			t.Fatalf("Before You Play repeats the Latest Patch card: %q", tk.Text)
		}
	}
}
