package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/sources"
)

// TestCallOfDutyLoadouts (founder, 2026-12-13): "the loadout tabs …
// All, warzone, multiplayer (really need to remove zombies)", "show buff /
// nerf first like in wow", "we need more top creators".
func TestCallOfDutyLoadouts(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"steam-1938090", "steam-1938090@bo6", "steam-1938090@bo7"} {
		p := catalog.ProfileFor(k)
		if p == nil {
			t.Fatalf("%s: no profile", k)
		}
		for _, m := range p.Modes {
			if m.Name == "Zombies" {
				t.Fatalf("%s still has Zombies", k)
			}
		}
		if p.Primary[0].Kind != "meta" {
			t.Fatalf("%s: buffs and nerfs first, got %s", k, p.Primary[0].Label)
		}
	}
	g := cat.LookupKey("steam-1938090")
	if len(g.Creators) < 8 {
		t.Fatalf("Call of Duty creators: %v", g.Creators)
	}
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	vid := func(id, src, title string, chapters ...string) Story {
		s := Story{Item: sources.Item{ID: id, Title: title, URL: "https://www.youtube.com/watch?v=" + id, Kind: "video", Role: "creator", Source: src, Published: now.Add(-48 * time.Hour), Views: 100000}}
		for i, c := range chapters {
			s.Chapters = append(s.Chapters, sources.Chapter{At: i * 60, Title: c})
		}
		return s
	}
	b := Briefing{GameName: "Call of Duty", GameKey: "steam-1938090", Generated: now, Intel: catalog.ProfileFor("steam-1938090"),
		TopVideos: []Story{
			vid("a", "WhosImmortal", "MW4 WARZONE: New TOP 10 META LOADOUTS", "WARZONE Best Mosin Nagant & M4 Hurricane META Loadout", "WARZONE Best KG-7 Vulcan & N-58 Nyx META Loadout", "WARZONE Best Axion & WZ.55 Striga META Loadout"),
			vid("b", "JGOD", "Best MULTIPLAYER Loadouts in MW4", "Best Kastov 762 Class Setup", "Best Han-86 Class Setup"),
		}}
	mb := MetaFor(b)
	creators := map[string]int{}
	for _, p := range mb.Picks {
		creators[p.Source]++
	}
	if creators["JGOD"] == 0 || creators["WhosImmortal"] == 0 {
		t.Fatalf("picks from one creator: %v", creators)
	}
	names := map[string]bool{}
	for _, p := range mb.Picks {
		names[p.Name] = true
	}
	if !names["WZ.55 Striga"] {
		t.Fatalf("WZ.55 Striga lost its WZ: %v", names)
	}
	// The mode chips filter the picks; creator picks are Best Loadouts,
	// not Meta Changes.
	for _, mode := range []string{"Warzone", "Multiplayer"} {
		for _, tp := range b.IntelTopics(nil, mode, now) {
			for _, r := range tp.Rows {
				if r.Pick == nil {
					continue
				}
				if tp.Topic.Kind == "meta" && r.Pick.Evidence == EvCreator {
					t.Fatal("creator picks belong in Best Loadouts")
				}
				in := strings.Contains(strings.ToLower(r.Pick.Context), strings.ToLower(mode))
				if !in && r.Pick.Context != "" && len(b.Intel.ModeOf(r.Pick.Context)) > 0 {
					t.Fatalf("%s shows %s (%s)", mode, r.Pick.Name, r.Pick.Context)
				}
			}
		}
	}
	_ = intel.Meta
}

// TestCatchUpLinesSaidOnce (founder, 2026-12-13, Counter-Strike: "is
// Counter Strike showing redundant info twice??": two Major rows both
// opened to the Major Shop sticker line).
func TestCatchUpLinesSaidOnce(t *testing.T) {
	stick := "Stickers are available in the Major Shop, with 50% of the proceeds going to the players, teams and tournament organizer"
	rows := onceAcrossRows([]CatchRow{
		{Text: "The PGL Singapore Major Grand Finals", Detail: []string{"The Grand Finals are a best of five on Sunday, December 13th", stick}},
		{Text: "Playoffs at the PGL Singapore Major", Detail: []string{"Team and player autograph stickers are available in the Major Shop, with 50% of the proceeds going to the players, teams and tournament organizer"}},
		{Text: "Buffed: Mage absorbs", Detail: []string{"▲ Mage Ice Barrier (up to +20%)"}},
	}, nil)
	if len(rows[1].Detail) != 0 {
		t.Fatalf("the sticker line twice: %v", rows[1].Detail)
	}
	if len(rows[2].Detail) != 1 {
		t.Fatal("a row's own sized lines stay")
	}
}
