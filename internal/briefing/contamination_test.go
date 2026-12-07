package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// Phase 2 §21: content about another game never reaches a briefing, from
// any kind of source; official posts and content naming this game stay.
func TestCrossGameContamination(t *testing.T) {
	terms := []string{"Call of Duty", "Warzone", "Black Ops", "COD"}
	others := []string{"Grand Theft Auto V", "GTA 6", "GTA VI", "Fortnite", "Minecraft", "Rust game"}
	mk := func(id, title, summary, role string, cat sources.Category) sources.Item {
		return sources.Item{ID: id, Title: title, Summary: summary, Role: role, Category: cat, URL: "https://x/" + id,
			Published: now.Add(-3 * time.Hour), Source: role, Publisher: role, Engagement: 900, Views: 50000,
			Kind: map[string]string{"creator": "video", "community": "community", "press": "press", "official": "official"}[role]}
	}
	items := []sources.Item{
		mk("v1", "GTA 6 trailer reaction is INSANE", "", "creator", sources.CatVideo),
		mk("v2", "My morning routine", "", "creator", sources.CatVideo),
		mk("v3", "The NEW #1 SMG in Warzone", "", "creator", sources.CatVideo),
		mk("r1", "GTA VI pre-orders are live", "", "community", sources.CatNews),
		mk("r2", "Fortnite's new season looks better than this", "", "community", sources.CatNews),
		mk("r3", "This Warzone loadout is broken after the patch", "", "community", sources.CatNews),
		mk("p1", "CoD streamer reviews GTA 6", "", "press", sources.CatNews),
		mk("p2", "Minecraft gets a new biome", "", "press", sources.CatNews),
		mk("o1", "Season 1 Reloaded patch notes", "", "official", sources.CatPatch),
	}
	b := Build(Input{GameKey: "cod", GameName: "Call of Duty", Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now,
		GameTerms: terms, OtherGames: others})
	var all []string
	for _, s := range b.Stories {
		all = append(all, s.Title)
		for _, m := range s.MemberIDs {
			all = append(all, m)
		}
	}
	for _, v := range b.TopVideos {
		all = append(all, v.Title)
	}
	got := strings.Join(all, " | ")
	for _, bad := range []string{"GTA 6 trailer", "morning routine", "GTA VI pre-orders", "Fortnite's new season", "Minecraft gets"} {
		if strings.Contains(got, bad) {
			t.Errorf("cross-game content leaked: %q in %s", bad, got)
		}
	}
	if b.Dropped["about another game"] < 5 {
		t.Errorf("drop reasons: %v", b.Dropped)
	}
	// "CoD streamer reviews GTA 6" names this game too: the gate keeps it
	// (the junk filter decides on its own merits).
	for _, ok := range []string{"Season 1 Reloaded patch notes", "The NEW #1 SMG in Warzone"} {
		if !strings.Contains(got, ok) {
			t.Errorf("official content must stay: %q missing from %s", ok, got)
		}
	}
}
