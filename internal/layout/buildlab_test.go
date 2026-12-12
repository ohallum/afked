package layout

import (
	"strconv"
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
	if s.Tool != buildlab.GearToolID {
		t.Fatalf("WoW Forever opens on %s, want gear progression", s.Tool)
	}
	s.Do("tool:wow-talents", nil)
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

// Retail talent calculator (Blizzard data, ADR-0023): pick class and
// spec, spend points by tapping nodes, rules refuse illegal taps with a
// reason, remove mode, hero tree tab, Blizzard credited, undo works.
func TestTalentCalculatorFlow(t *testing.T) {
	d := buildlab.SyntheticRetail(time.Now())
	buildlab.SetRetail(d)
	defer buildlab.SetRetail(nil)
	gs := labGames()
	s := &LabState{Games: gs}
	s.Game = LabGame{Key: buildlab.RetailGame, Name: "World of Warcraft"}
	s.Ensure()
	found := false
	for _, tl := range s.Tools() {
		found = found || tl.ID == buildlab.RetailToolID
		if tl.ID == "wow-talents" {
			t.Fatal("text-only tool hidden while live data exists")
		}
	}
	if !found {
		t.Fatal("Retail gets the live calculator")
	}
	s.Do("tool:"+buildlab.RetailToolID, nil)
	b := briefing.Demo(labNow)
	m := ApproxMeasurer{}
	L := Build(b, UIState{Page: PageBuildLab, Lab: s}, m, 760, 1400, labNow)
	if !strings.Contains(texts(L), "Testclass") {
		t.Fatal("class picker")
	}
	sp := d.Specs[0]
	s.Do("talspec:"+strconv.Itoa(sp.ID), nil)
	c := sp.ClassNodes
	s.Do("tal:"+strconv.Itoa(c[1])+":0", nil) // not reachable yet
	if s.Notice == "" || buildlab.ReadAlloc(s.Draft.Config).Rank[c[1]] != 0 {
		t.Fatal("an illegal tap is refused with a reason")
	}
	s.Do("tal:"+strconv.Itoa(c[0])+":0", nil)
	s.Do("tal:"+strconv.Itoa(c[1])+":0", nil)
	if a := buildlab.ReadAlloc(s.Draft.Config); a.Rank[c[0]] != 1 || a.Rank[c[1]] != 1 {
		t.Fatal("taps spend points")
	}
	s.Do("talmode", nil)
	s.Do("tal:"+strconv.Itoa(c[1])+":0", nil)
	if buildlab.ReadAlloc(s.Draft.Config).Rank[c[1]] != 0 {
		t.Fatal("remove mode")
	}
	s.Do("undo", nil)
	if buildlab.ReadAlloc(s.Draft.Config).Rank[c[1]] != 1 {
		t.Fatal("undo restores the point")
	}
	s.Do("talhero:"+strconv.Itoa(sp.Hero[0].ID), nil)
	L = Build(b, UIState{Page: PageBuildLab, Lab: s}, m, 760, 1600, labNow)
	txt := texts(L)
	for _, want := range []string{"Hero A", buildlab.RetailSource, "Testclass"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q", want)
		}
	}
	taps := 0
	for _, h := range L.Hits {
		if h.Action == ActLab && strings.HasPrefix(h.URL, "tal:") {
			taps++
		}
	}
	if taps == 0 {
		t.Fatal("hero tree nodes are tappable")
	}
}

// Import preview (2026-12-12 screenshot review): fields show by their
// labels in the tool's order, and the game by name, never raw keys.
func TestImportPreviewLabels(t *testing.T) {
	p := &buildlab.Payload{V: 1, Name: "MCW", Game: "steam-1938090", Tool: "loadout",
		Config: buildlab.Config{"weapon": "MCW", "att.1": "Monolithic Suppressor", "lethal": "Semtex"}}
	rows := importRows(p)
	if len(rows) < 3 || rows[0] != "Weapon: MCW" {
		t.Fatalf("rows: %q", rows)
	}
	for _, r := range rows {
		if strings.HasPrefix(r, "att.") || strings.HasPrefix(r, "weapon:") {
			t.Fatalf("raw key shown: %q", r)
		}
	}
}

// WoW Forever gear progression (founder, 2026-12-12): pre-raid BiS, BiS
// and PvP BiS per spec, each item linked to Wowhead, saved in My Builds;
// PvP has no invented list; a missing raid list says why.
func TestForeverGearProgression(t *testing.T) {
	buildlab.SetGearData(map[string]buildlab.GearBlock{
		buildlab.ForeverKey + ":preraid": {Window: "level-60 dungeon logs before raids opened", Gear: []buildlab.GearSpec{
			{Class: "Hunter", Spec: "BeastMastery", Sample: 4, Gear: []buildlab.GearSlot{{Slot: "Head", Name: "Blue Suede Hat", Share: 50, ID: 252482}, {Slot: "Neck", Name: "Mark of Fordring", Share: 100, ID: 15411}}}}},
	})
	defer buildlab.SetGearData(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	if s.Tool != buildlab.GearToolID {
		t.Fatalf("Forever opens on %s", s.Tool)
	}
	s.Do("gearclass:Hunter", nil)
	s.Do("gearspec:BeastMastery", nil)
	b := briefing.Demo(labNow)
	L := Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow)
	tx := texts(L)
	for _, want := range []string{"Beast Mastery Hunter", "Pre-raid BiS", "BiS", "PvP BiS", "Blue Suede Hat", "Most worn by 4 top players"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("missing %q", want)
		}
	}
	link := false
	for _, h := range L.Hits {
		if h.Action == ActOpen && h.URL == "https://www.wowhead.com/forever/item=252482" {
			link = true
		}
	}
	if !link {
		t.Fatal("items link to Wowhead Forever")
	}
	if s.Draft.Config["slot.Head"] != "Blue Suede Hat|252482" || !strings.Contains(s.Draft.Name, "Pre-raid BiS") {
		t.Fatalf("the list is saved with the build: %v %q", s.Draft.Config, s.Draft.Name)
	}
	if st, _ := buildlab.Tools[buildlab.GearToolID].Validate(buildlab.ForeverKey, s.Draft.Config); st != buildlab.Valid {
		t.Fatal("a chosen list is ready to save")
	}
	s.Do("gearphase:raid", nil)
	if tx := texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow)); !strings.Contains(tx, "Raids opened on December 9") {
		t.Fatal("no raid list: say why")
	}
	s.Do("gearphase:pvp", nil)
	L = Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow)
	ok := false
	for _, h := range L.Hits {
		if h.Action == ActOpen && strings.HasPrefix(h.URL, "https://www.wowhead.com/forever/search?q=Beast+Mastery+Hunter+pvp") {
			ok = true
		}
	}
	if !ok || strings.Contains(texts(L), "Blue Suede Hat") {
		t.Fatal("PvP: a Wowhead link, no invented list")
	}
}
