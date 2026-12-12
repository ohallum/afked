package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/buildlab"
	"afked/internal/sources"
)

var labNow = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

func labGames() []LabGame {
	return []LabGame{
		{Key: "steam-1938090", Name: "Call of Duty", Tags: []string{"shooter", "fps"}, Kinds: []string{"loadout", "meta", "patch"}, Modes: []string{"Warzone", "Multiplayer", "Zombies"}},
		{Key: "jagex-osrs", Name: "Old School RuneScape", Tags: []string{"mmo", "rpg"}, Kinds: []string{"economy", "progression"}},
		{Key: "riot-valorant", Name: "VALORANT", Tags: []string{"shooter", "tactical"}, Kinds: []string{"meta", "map"}},
		{Key: "bnet-wow@forever", Name: "WoW Forever", Tags: []string{"mmo", "rpg"}, Kinds: []string{"build", "farm", "boss", "patch"}},
		{Key: "steam-427520", Name: "Factorio", Tags: []string{"building", "strategy"}, Kinds: []string{"base", "mods"}},
	}
}

// Build Lab end to end in the layout: tools adapt to the game; editing,
// undo/redo, save, share (code round trip), import preview then import,
// compare, delete with confirmation; Discover → Build Lab with credit.
func TestBuildLabFlow(t *testing.T) {
	b := briefing.Demo(labNow)
	s := &LabState{Games: labGames()}
	s.Game = s.Games[0]
	s.Ensure()
	if s.Tool != "loadout" {
		t.Fatalf("CoD opens on %s", s.Tool)
	}
	var lib buildlab.Library
	st := UIState{Page: PageBuildLab, Lab: s}
	tx := texts(Build(b, st, ApproxMeasurer{}, 760, 1400, labNow))
	for _, want := range []string{"Build Lab", "Loadout Builder", "TTK Calculator", "Warzone", "Incomplete"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("workspace missing %q", want)
		}
	}
	s.SetField("weapon", "MCW")
	s.SetField("att.1", "Monolithic Suppressor")
	s.Do("mode:Warzone", nil)
	s.SetField("att.2", "oops")
	s.Do("undo", nil)
	if s.Draft.Config["att.2"] != "" {
		t.Fatal("undo")
	}
	s.Do("redo", nil)
	s.Do("undo", nil)
	if eff := s.Do("save", nil); !eff.Save {
		t.Fatal("save effect")
	}
	saved := lib.Save(s.Draft, labNow)
	if saved.Status != buildlab.Valid {
		t.Fatalf("status %s", saved.Status)
	}
	s.Draft = saved
	code, err := buildlab.Encode(buildlab.PayloadOf(saved))
	if err != nil {
		t.Fatal(err)
	}
	// Import: preview first, then a new build.
	s.Do("view:import", lib.Builds)
	s.ImportText = "gg " + code
	if eff := s.Do("doimport", lib.Builds); eff.Import || s.Preview == nil {
		t.Fatal("no preview before importing")
	}
	st.LabLibrary = lib.Builds
	if tx := texts(Build(b, st, ApproxMeasurer{}, 760, 1400, labNow)); !strings.Contains(tx, "Import as a new build") {
		t.Fatal("preview screen")
	}
	eff := s.Do("doimport", lib.Builds)
	if !eff.Import {
		t.Fatal("import effect")
	}
	imp, err := lib.Import(mustDecode(t, eff.Text), "Call of Duty", labNow)
	if err != nil || imp.ID == saved.ID {
		t.Fatal("import")
	}
	// Compare two builds.
	s.Do("view:library", lib.Builds)
	s.Do("cmp:"+saved.ID, lib.Builds)
	if eff := s.Do("cmp:"+imp.ID, lib.Builds); !eff.Compared || s.View != "compare" {
		t.Fatal("compare")
	}
	st.LabLibrary = lib.Builds
	if tx := texts(Build(b, st, ApproxMeasurer{}, 760, 1400, labNow)); !strings.Contains(tx, "identical") {
		t.Fatal("compare screen")
	}
	// Delete asks first.
	s.Do("view:library", lib.Builds)
	if eff := s.Do("del:"+imp.ID, lib.Builds); eff.Delete || s.ConfirmDel != imp.ID {
		t.Fatal("delete without confirmation")
	}
	if eff := s.Do("delok:"+imp.ID, lib.Builds); !eff.Delete {
		t.Fatal("confirmed delete")
	}
	// Other games get their own tools; WoW's talents wait for data.
	s.Do("game:jagex-osrs", nil)
	if s.Tool != "osrs-xp" {
		t.Fatalf("OSRS opens on %s", s.Tool)
	}
	s.Do("game:bnet-wow@forever", nil)
	s.Do("view:edit", nil)
	tx = texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow))
	if !strings.Contains(tx, "Talent Calculator · soon") || !strings.Contains(tx, "permitted") {
		t.Fatal("WoW talent tool must say its data is pending")
	}
	// Discover → Build Lab: a published loadout, credited.
	story := briefing.Story{Item: sources.Item{Title: "Best MCW loadout", Source: "Dexerto", URL: "https://www.dexerto.com/x", Published: labNow,
		Loadout: []sources.Slot{{Name: "Weapon", Value: "MCW"}, {Name: "Muzzle", Value: "Monolithic Suppressor"}, {Name: "Perk 1", Value: "Scavenger"}}}}
	d := LabFromStory(story, labGames()[0])
	if d.Tool != "loadout" || d.Config["weapon"] != "MCW" || d.Config["att.1"] != "Muzzle: Monolithic Suppressor" || d.Source.Creator != "Dexerto" {
		t.Fatalf("from story: %+v", d)
	}
}

func mustDecode(t *testing.T, s string) buildlab.Payload {
	p, err := buildlab.Decode(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
