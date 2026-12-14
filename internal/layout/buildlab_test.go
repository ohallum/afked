package layout

import (
	"math"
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
	if d.Tool != "loadout" || d.Config["weapon"] != "MCW" || d.Config["gs.Muzzle"] != "Monolithic Suppressor" || d.Source.Creator != "Dexerto" {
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

// WoW Forever talent calculator (founder, 2026-12-12: "see the actual
// talent points and click them in… copy and paste links"): class picker,
// three trees side by side, clicks spend points, refusals say why, remove
// mode, and the build shares as a link that imports back.
func TestForeverTalentCalculator(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	if s.Tool != buildlab.ForeverTalentToolID {
		t.Fatalf("Forever opens on %s, want the talent calculator", s.Tool)
	}
	cl := d.Classes[0]
	s.Do("fclass:"+strconv.Itoa(cl.ID), nil)
	b := briefing.Demo(labNow)
	L := Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1600, labNow)
	tx := texts(L)
	for _, tr := range cl.Trees {
		if !strings.Contains(tx, tr.Name) {
			t.Fatalf("tree %s not shown", tr.Name)
		}
	}
	taps := 0
	for _, h := range L.Hits {
		if h.Action == ActLab && strings.HasPrefix(h.URL, "ftal:") {
			taps++
		}
	}
	if taps != 63 {
		t.Fatalf("%d clickable talents, want 63", taps)
	}
	first := cl.Trees[0].Nodes[0]
	locked := cl.Trees[0].Nodes[4] // row 2
	s.Do("ftal:"+strconv.Itoa(locked), nil)
	if s.Notice == "" || !strings.Contains(s.Notice, "5 more points") {
		t.Fatalf("locked row: %q", s.Notice)
	}
	for i := 0; i < 3; i++ {
		s.Do("ftal:"+strconv.Itoa(first), nil)
	}
	if buildlab.ReadCAlloc(s.Draft.Config).Rank[first] != 3 || !strings.Contains(texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1600, labNow)), "3/0/0 · 3 of 51 points") {
		t.Fatal("clicks spend points and the header counts them")
	}
	s.Do("talmode", nil)
	s.Do("ftal:"+strconv.Itoa(first), nil)
	if buildlab.ReadCAlloc(s.Draft.Config).Rank[first] != 2 {
		t.Fatal("remove mode")
	}
	// What each rank does (founder, 2026-12-12): the clicked or hovered
	// talent's card shows the current and next rank's text and what it
	// needs; icons draw when cached.
	n := d.Nodes[first]
	n.Opts[0].Desc = []string{"Does one thing.", "Does two things.", "Does three things.", "Does four things.", "Does five things."}
	n.Opts[0].Icon = "https://render.worldofwarcraft.com/us/icons/56/spell_x.jpg"
	// v0.72 (founder: "exactly like the talents in WoW where you hover
	// over"): the game's tooltip on hover: rank, this rank's text, "Next
	// rank:" and its text.
	D := Build(b, UIState{Page: PageBuildLab, Lab: s, Hover: HoverKey{Action: ActLab, Index: first}, HasImage: func(u string) bool { return u == n.Opts[0].Icon }}, ApproxMeasurer{}, 760, 1600, labNow)
	dt := texts(D)
	if !strings.Contains(dt, "Rank 2/5") || !strings.Contains(dt, "Does two things.") || !strings.Contains(dt, "Next rank:") || !strings.Contains(dt, "Does three things.") || !strings.Contains(dt, "Click to learn") {
		t.Fatalf("tooltip texts missing")
	}
	img := false
	for _, o := range D.Content {
		img = img || (o.Kind == OpImage && o.Text == n.Opts[0].Icon)
	}
	if !img {
		t.Fatal("the talent's icon draws when cached")
	}
	locked = cl.Trees[0].Nodes[6] // row 3
	H := Build(b, UIState{Page: PageBuildLab, Lab: s, Hover: HoverKey{Action: ActLab, Index: locked}}, ApproxMeasurer{}, 760, 1600, labNow)
	if !strings.Contains(texts(H), "Requires 10 points in "+cl.Trees[0].Name+" Talents") || !strings.Contains(texts(H), "Rank 0/") {
		t.Fatal("hovering a locked talent says what it needs")
	}
	// Share as a link; the link imports back as the same build.
	p := buildlab.PayloadOf(s.Draft)
	link, err := buildlab.Link(p)
	if err != nil {
		t.Fatal(err)
	}
	s2 := &LabState{Games: labGames(), View: "import", ImportText: "check this out " + link}
	s2.Do("doimport", nil)
	if s2.Preview == nil || buildlab.ReadCAlloc(s2.Preview.Config).Rank[first] != 2 {
		t.Fatal("a pasted link imports the build")
	}
	if rows := importRows(s2.Preview); len(rows) == 0 {
		t.Fatal("import preview")
	}
}

// TestForeverBuildStats (founder, 2026-12-12): a stats panel beside the
// trees adds up what the build's talents give, and a saved build of the
// same class can be compared side by side.
func TestForeverBuildStats(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	cl := d.Classes[0]
	n := d.Nodes[cl.Trees[0].Nodes[0]]
	n.Opts[0].Desc = []string{"Increases your Intellect by 2%.", "Increases your Intellect by 4%.", "Increases your Intellect by 6%.", "Increases your Intellect by 8%.", "Increases your Intellect by 10%."}
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("fclass:"+strconv.Itoa(cl.ID), nil)
	for i := 0; i < 2; i++ {
		s.Do("ftal:"+strconv.Itoa(cl.Trees[0].Nodes[0]), nil)
	}
	saved := s.Draft
	saved.ID, saved.Name = "other", "Older build"
	saved.Config = buildlab.Config{"class": strconv.Itoa(cl.ID), "n." + strconv.Itoa(cl.Trees[0].Nodes[0]): "1"}
	b := briefing.Demo(labNow)
	L := Build(b, UIState{Page: PageBuildLab, Lab: s, LabLibrary: []buildlab.Build{saved}}, ApproxMeasurer{}, 900, 1900, labNow)
	tx := texts(L)
	if !strings.Contains(tx, "Build stats") || !strings.Contains(tx, "Intellect") || !strings.Contains(tx, "+4%") || !strings.Contains(tx, "Older build") {
		t.Fatalf("stats panel: %s", tx)
	}
	s.Do("fcmp:other", nil)
	C := texts(Build(b, UIState{Page: PageBuildLab, Lab: s, LabLibrary: []buildlab.Build{saved}}, ApproxMeasurer{}, 900, 1900, labNow))
	if !strings.Contains(C, "Yours vs Older build") || !strings.Contains(C, "+2%") || !strings.Contains(C, "Theirs") {
		t.Fatal("comparison column")
	}
}

// TestCharacterPanel (founder, 2026-12-12: "the gear adder exactly like in
// the game, with the character panel"): slots down both sides and the
// weapons below; a slot lists the items that fit; picking one equips it
// and the build stats add it up.
func TestCharacterPanel(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	buildlab.SetItems(&buildlab.ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]buildlab.Item{
		"10041": {ID: 10041, Name: "Dreamweave Circlet", Quality: "RARE", Slot: "Head", Level: 60, Stats: []buildlab.ItemStat{{Name: "Intellect", Value: 15}}},
	}})
	defer buildlab.SetItems(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("fclass:"+strconv.Itoa(d.Classes[0].ID), nil)
	s.Do("fview:char", nil)
	b := briefing.Demo(labNow)
	L := Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 1900, labNow)
	slots := 0
	for _, h := range L.Hits {
		if strings.HasPrefix(h.URL, "gslot:") {
			slots++
		}
	}
	if slots != 17 {
		t.Fatalf("%d slots, want 17", slots)
	}
	s.Do("gslot:Head", nil)
	if !strings.Contains(texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 1900, labNow)), "Dreamweave Circlet") {
		t.Fatal("the Head slot lists its items")
	}
	s.Do("gpick:10041", nil)
	tx := texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 1900, labNow))
	if buildlab.GearOf(s.Draft.Config)["Head"] != 10041 || !strings.Contains(tx, "Intellect") || !strings.Contains(tx, "+15") {
		t.Fatal("equipped and counted in the stats")
	}
}

// TestGunsmithBench (founder, 2026-12-12: "build them exactly like I'm
// building them in the game … compare them and see which ones are better
// for long or mid range"): ten Gunsmith slots, the ranked loadouts, Use
// puts one on the bench, Compare shows both slot by slot with a verdict.
func TestGunsmithBench(t *testing.T) {
	s := &LabState{Games: labGames()}
	s.Do("game:"+labGames()[0].Key, nil)
	s.Do("tool:loadout", nil)
	b := briefing.Demo(labNow)
	b.GameKey = labGames()[0].Key // the loadouts are the picked game's own (audit P0-2)
	L := Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow)
	slots := 0
	for _, h := range L.Hits {
		if h.Action == ActLabField && strings.HasPrefix(h.URL, "gs.") {
			slots++
		}
	}
	tx := texts(L)
	if slots != 10 || len(s.Picks) < 2 || !strings.Contains(tx, "Top loadouts right now") || !strings.Contains(tx, "#1") {
		t.Fatalf("bench: %d slots, %d picks", slots, len(s.Picks))
	}
	// "Best range" once: the meter; the field says what it is (audit P2).
	s.Draft.Config["weapon"] = "XM4"
	if n := strings.Count(texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow)), "Best range"); n != 1 {
		t.Fatalf("\"Best range\" %d times", n)
	}
	// Another game's briefing on screen: not its loadouts (audit P0-2).
	other := briefing.Demo(labNow)
	other.GameKey = "jagex-osrs"
	s2 := &LabState{Games: labGames()}
	s2.Do("game:"+labGames()[0].Key, nil)
	s2.Do("tool:loadout", nil)
	Build(other, UIState{Page: PageBuildLab, Lab: s2}, ApproxMeasurer{}, 900, 3000, labNow)
	if len(s2.Picks) != 0 {
		t.Fatal("another game's briefing gave Call of Duty loadouts")
	}
	s2.Src = &b // the picked game's own saved briefing arrives
	Build(other, UIState{Page: PageBuildLab, Lab: s2}, ApproxMeasurer{}, 900, 3000, labNow)
	if len(s2.Picks) == 0 {
		t.Fatal("the picked game's own briefing gives its loadouts")
	}
	s.Do("gsuse:1", nil)
	if s.Draft.Config["weapon"] != s.Picks[0].Weapon || len(buildlab.GunsmithOf(s.Draft.Config)) == 0 {
		t.Fatalf("Use: %v", s.Draft.Config)
	}
	s.Do("gscmp:2", nil)
	tx = texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow))
	for _, want := range []string{"Compare", "Best range", "Longer fights:", "Close fights:", "not game stats"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("compare is missing %q", want)
		}
	}
}

// TestCharacterSetsAndCompare (founder, 2026-12-12): wear a BiS set with
// its enchants, compare with another set or build (+/−), talents and gear
// together or apart, piece against piece, and where each item is from.
func TestCharacterSetsAndCompare(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	cls := d.Classes[0]
	buildlab.SetGearData(map[string]buildlab.GearBlock{buildlab.ForeverKey + ":raid": {Gear: []buildlab.GearSpec{{Class: cls.Name, Spec: "Main", Sample: 5,
		Gear:    []buildlab.GearSlot{{Slot: "Head", Name: "Crown of Tests", ID: 1}},
		Enchant: []buildlab.GearSlot{{Slot: "Head", Name: "Intellect +8", Share: 60}}}}}})
	defer buildlab.SetGearData(nil)
	buildlab.SetItems(&buildlab.ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]buildlab.Item{
		"1": {ID: 1, Name: "Crown of Tests", Quality: "EPIC", Slot: "Head", Level: 66, Stats: []buildlab.ItemStat{{Name: "Intellect", Value: 20}}, Source: "Onyxia · Onyxia's Lair"},
		"2": {ID: 2, Name: "Hat of Checks", Quality: "RARE", Slot: "Head", Level: 60, Stats: []buildlab.ItemStat{{Name: "Intellect", Value: 12}}},
	}})
	defer buildlab.SetItems(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("fclass:"+strconv.Itoa(cls.ID), nil)
	s.Do("fview:char", nil)
	b := briefing.Demo(labNow)
	build := func() string {
		return texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 1000, 4000, labNow))
	}
	if !strings.Contains(build(), "BiS · Main") {
		t.Fatal("no set to wear")
	}
	// Piece against piece, and where it's from.
	s.Do("gslot:Head", nil)
	s.Do("gpick:2", nil)
	tx := build()
	if !strings.Contains(tx, "+8 Intellect") || !strings.Contains(tx, "Onyxia · Onyxia's Lair") || !strings.Contains(tx, "Where it's from: Wowhead") {
		t.Fatalf("the picker compares pieces and says where they're from:\n%s", tx)
	}
	// Enchant the slot.
	s.Do("genc:Intellect +8", nil)
	if buildlab.EnchantsOf(s.Draft.Config)["Head"] != "Intellect +8" {
		t.Fatal("enchant not applied")
	}
	// Compare with the set: +/−, the different piece, all three scopes.
	s.Do("fcmp:set:raid:Main", nil)
	tx = build()
	if !strings.Contains(tx, "+/−") || !strings.Contains(tx, "Head: Hat of Checks → Crown of Tests") || !strings.Contains(tx, "−8") {
		t.Fatalf("set compare:\n%s", tx)
	}
	for _, sc := range []string{"talents", "gear", ""} {
		s.Do("fscope:"+sc, nil)
		_ = build()
	}
	// Wear the set: gear and enchants replaced, talents kept.
	s.Do("gset:raid:Main", nil)
	if buildlab.GearOf(s.Draft.Config)["Head"] != 1 || buildlab.ReadCAlloc(s.Draft.Config).Class != cls.ID {
		t.Fatalf("set not worn: %v", s.Draft.Config)
	}
}

// TestSetWeaponsShow (founder, 2026-12-13: "weapons aren't showing on BIS
// talents / gear"): a worn set's weapons show by name under their icons,
// including one the item file doesn't have yet, with the enchant.
func TestSetWeaponsShow(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	cls := d.Classes[0]
	buildlab.SetGearData(map[string]buildlab.GearBlock{buildlab.ForeverKey + ":raid": {Gear: []buildlab.GearSpec{{Class: cls.Name, Spec: "Main", Sample: 5,
		Gear: []buildlab.GearSlot{{Slot: "Main hand", Name: "Sageblade", ID: 22383}, {Slot: "Off hand", Name: "Tome of the Lost", ID: 22253},
			{Slot: "Ranged", Name: "Sparklance", ID: 280031}},
		Enchant: []buildlab.GearSlot{{Slot: "Main hand", Name: "Spell Power +30", Share: 80}}}}}})
	defer buildlab.SetGearData(nil)
	buildlab.SetItems(&buildlab.ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]buildlab.Item{
		"22383": {ID: 22383, Name: "Sageblade", Quality: "EPIC", Slot: "Main Hand", Level: 77},
		"22253": {ID: 22253, Name: "Tome of the Lost", Quality: "EPIC", Slot: "Held In Off-hand", Level: 77},
	}})
	defer buildlab.SetItems(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("fclass:"+strconv.Itoa(cls.ID), nil)
	s.Do("fview:char", nil)
	s.Do("gset:raid:Main", nil)
	tx := texts(Build(briefing.Demo(labNow), UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 1000, 4000, labNow))
	for _, want := range []string{"Sageblade", "Tome of the Lost", "Sparklance", "Spell Power +30"} {
		if !strings.Contains(tx, want) {
			t.Errorf("worn set's weapon %q not shown", want)
		}
	}
}

// TestLabFieldFocus (audit P0-1): Tab moves through the Loadout Builder's
// fields in visual order (weapon, attachments, name), and Esc closes one
// layer at a time: the field, then a picker or panel, then Build Lab.
// (The overlay's click handling, which sends typing to the clicked field
// and blurs on empty space, is covered by its Windows build and the
// real-Windows checklist.)
func TestLabFieldFocus(t *testing.T) {
	s := &LabState{Games: labGames()}
	s.Do("game:"+labGames()[0].Key, nil)
	s.Do("tool:loadout", nil)
	L := Build(briefing.Demo(labNow), UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow)
	order := FieldOrder(L)
	want := []string{"name", "weapon", "gs.Optic", "gs.Muzzle", "gs.Barrel", "gs.Underbarrel", "gs.Magazine", "gs.Rear Grip", "gs.Stock", "gs.Laser", "gs.Fire Mods", "gs.Ammunition"}
	for i, id := range want {
		if i >= len(order) || order[i] != id {
			t.Fatalf("Tab order %v, want it to start %v", order, want)
		}
	}
	s.Field = "gs.Muzzle"
	s.GearSlot = "head"
	if !s.EscBack() || s.Field != "" || s.GearSlot != "head" {
		t.Fatal("Esc blurs the field first")
	}
	if !s.EscBack() || s.GearSlot != "" {
		t.Fatal("then closes the picker")
	}
	s.View = "share"
	if !s.EscBack() || s.View != "edit" {
		t.Fatal("then the panel")
	}
	if s.EscBack() {
		t.Fatal("with nothing open, Esc leaves Build Lab")
	}
}

// TestForeverRightClickAndClassSwitch (audit 2026-12-14 P1-1, P2): a
// right-click ("ftalrm") takes one rank back without remove mode, and is
// refused with a reason when a later talent depends on it; switching class
// with talents spent asks first.
func TestForeverRightClickAndClassSwitch(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	cl := d.Classes[0]
	s.Do("fclass:"+strconv.Itoa(cl.ID), nil)
	first := cl.Trees[0].Nodes[0]
	for i := 0; i < 5; i++ {
		s.Do("ftal:"+strconv.Itoa(first), nil)
	}
	n := buildlab.ReadCAlloc(s.Draft.Config).Rank[first]
	s.Do("ftalrm:"+strconv.Itoa(first), nil)
	if got := buildlab.ReadCAlloc(s.Draft.Config).Rank[first]; got != n-1 || s.TalRemove {
		t.Fatalf("right-click: %d → %d", n, got)
	}
	// Exactly 5 points in row 1, one in row 2: taking a row-1 point back
	// would leave row 2 without its 5, so it's refused with a reason.
	s.Do("reset", nil)
	s.Do("fclass:"+strconv.Itoa(cl.ID), nil)
	spent := 0
	for _, id := range cl.Trees[0].Nodes[:4] {
		for spent < 5 {
			before := buildlab.ReadCAlloc(s.Draft.Config).Rank[id]
			s.Do("ftal:"+strconv.Itoa(id), nil)
			if buildlab.ReadCAlloc(s.Draft.Config).Rank[id] == before {
				break // this talent is full
			}
			spent++
		}
	}
	row2 := cl.Trees[0].Nodes[4]
	s.Do("ftal:"+strconv.Itoa(row2), nil)
	if buildlab.ReadCAlloc(s.Draft.Config).Rank[row2] != 1 {
		t.Fatalf("row 2 didn't open with 5 points (%q)", s.Notice)
	}
	s.Do("ftalrm:"+strconv.Itoa(cl.Trees[0].Nodes[0]), nil)
	if buildlab.ReadCAlloc(s.Draft.Config).Rank[cl.Trees[0].Nodes[0]] == 0 || !strings.Contains(s.Notice, "depend") {
		t.Fatalf("taking a point a later talent needs must be refused with a reason (%q)", s.Notice)
	}
	// Class switch with talents spent: asks, then switches.
	other := d.Classes[1].ID
	s.Do("fclass:"+strconv.Itoa(other), nil)
	if buildlab.ReadCAlloc(s.Draft.Config).Class == other || !strings.Contains(s.Notice, "clears your talents") {
		t.Fatal("switching class silently discarded talents")
	}
	s.Do("fclass:"+strconv.Itoa(other), nil)
	if buildlab.ReadCAlloc(s.Draft.Config).Class != other {
		t.Fatal("the second click switches")
	}
}

// TestGearProgressionEveryClass (audit 2026-12-14 P1-3): Rogue was
// missing because its only list was in the dungeon block. Every class is
// listed; a spec without a list says so; picking one opens the phase that
// has its list.
func TestGearProgressionEveryClass(t *testing.T) {
	buildlab.SetGearData(map[string]buildlab.GearBlock{
		buildlab.ForeverKey: {Window: "level-60 dungeon logs", Gear: []buildlab.GearSpec{
			{Class: "Rogue", Spec: "Combat", Sample: 5, Gear: []buildlab.GearSlot{{Slot: "Head", Name: "Mask of the Unforgiven", Share: 60, ID: 13404}}}}},
		buildlab.ForeverKey + ":raid": {Window: "raid logs", Gear: []buildlab.GearSpec{
			{Class: "Warrior", Spec: "Fury", Sample: 6, Gear: []buildlab.GearSlot{{Slot: "Head", Name: "Lionheart Helm", Share: 70, ID: 12640}}}}},
	})
	defer buildlab.SetGearData(nil)
	cls := buildlab.GearClasses()
	if len(cls) != 9 || strings.Join(cls, ",") != "Druid,Hunter,Mage,Paladin,Priest,Rogue,Shaman,Warlock,Warrior" {
		t.Fatalf("classes %v", cls)
	}
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("gearclass:Rogue", nil)
	b := briefing.Demo(labNow)
	tx := texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow))
	for _, want := range []string{"Combat", "Assassination (no list yet)", "Subtlety (no list yet)"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("missing %q in %s", want, tx)
		}
	}
	if strings.Contains(tx, "Combat (no list yet)") {
		t.Fatal("Combat has a list")
	}
	s.Do("gearspec:Combat", nil)
	tx = texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow))
	if s.Draft.Config["phase"] != "dungeon" || !strings.Contains(tx, "Mask of the Unforgiven") {
		t.Fatalf("Combat opens its dungeon list: phase %q", s.Draft.Config["phase"])
	}
	if s.Draft.Name != "Combat Rogue Dungeon gear" {
		t.Fatalf("name %q (audit v0.81.1: was \"…Dungeon gear gear\")", s.Draft.Name)
	}
	s.Do("gearphase:preraid", nil)
	tx = texts(Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 760, 1400, labNow))
	if !strings.Contains(tx, "This spec has a list under Dungeon gear.") {
		t.Fatal("an empty phase points to the one with a list")
	}
}

// TestEnchantNamesWhole (audit 2026-12-14 P2): the doll shows a long
// enchant whole ("Spell Power +6 and Armor +40"), never cut with "…".
func TestEnchantNamesWhole(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	buildlab.SetItems(&buildlab.ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]buildlab.Item{
		"10041": {ID: 10041, Name: "Dreamweave Circlet", Quality: "RARE", Slot: "Head", Level: 60, Stats: []buildlab.ItemStat{{Name: "Intellect", Value: 15}}},
	}})
	defer buildlab.SetItems(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("fclass:"+strconv.Itoa(d.Classes[0].ID), nil)
	s.Do("fview:char", nil)
	s.Draft.Config["g.Head"] = "10041"
	s.Draft.Config["e.Head"] = "Spell Power +6 and Armor +40"
	tx := texts(Build(briefing.Demo(labNow), UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 1900, labNow))
	if strings.Contains(tx, "Armo…") || !strings.Contains(strings.ReplaceAll(tx, "\n", " "), "Armor +40") {
		t.Fatalf("enchant cut: %s", tx)
	}
}

// TestEscClosesPickerFirst (audit 2026-12-14 P2): Esc in an item picker
// closes the picker (after blurring its search), not Build Lab.
func TestEscClosesPickerFirst(t *testing.T) {
	s := &LabState{GearSlot: "Head", Field: "gq"}
	if !s.EscBack() || s.Field != "" || s.GearSlot != "Head" {
		t.Fatal("first Esc blurs the picker's search")
	}
	if !s.EscBack() || s.GearSlot != "" {
		t.Fatal("second Esc closes the picker")
	}
	if s.EscBack() {
		t.Fatal("only then does Esc leave Build Lab")
	}
}

// TestBuildIconsDiffer (audit 2026-12-14 P2): My Builds' icons show the
// tool's shape and the class's colour.
func TestBuildIconsDiffer(t *testing.T) {
	mage := buildIcon(0, 0, 40, buildlab.Build{Tool: buildlab.GearToolID, Config: buildlab.Config{"class": "Mage"}})
	war := buildIcon(0, 0, 40, buildlab.Build{Tool: buildlab.GearToolID, Config: buildlab.Config{"class": "Warrior"}})
	plain := labToolIcon(0, 0, 40, "")
	if mage[0].Fill == war[0].Fill || len(mage) == len(plain) && mage[1].Text == plain[1].Text {
		t.Fatal("gear builds look generic or alike")
	}
}

// TestWeaponSuggestions (audit 2026-12-14 P2): typing in the weapon field
// suggests the weapons published loadouts name; one click sets it.
func TestWeaponSuggestions(t *testing.T) {
	s := &LabState{Games: labGames()}
	s.Do("game:"+labGames()[0].Key, nil)
	s.Do("tool:loadout", nil)
	b := briefing.Demo(labNow)
	b.GameKey = labGames()[0].Key
	Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow)
	if len(s.Picks) == 0 {
		t.Skip("no picks in the demo")
	}
	w := s.Picks[0].Weapon
	s.Field = "weapon"
	s.Draft.Config["weapon"] = w[:2]
	L := Build(b, UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow)
	found := false
	for _, h := range L.Hits {
		found = found || h.URL == "gsweapon:"+w
	}
	if !found {
		t.Fatalf("no suggestion for %q", w)
	}
	s.Do("gsweapon:"+w, nil)
	if s.Draft.Config["weapon"] != w || s.Field != "" {
		t.Fatal("a suggestion sets the weapon")
	}
}

// TestCoDCodeRoundTrip (audit 2026-12-14 v0.81.1 P0-1): a CoD build with
// six attachments shares as a code over 200 characters; pasted into
// Import it comes back identical, and its share card lists all six.
func TestCoDCodeRoundTrip(t *testing.T) {
	c := buildlab.Config{"weapon": "XM4", "gs.Optic": "Kepler Microflex Sight", "gs.Muzzle": "Monolithic Suppressor (long)", "gs.Barrel": "Gain-Twist Barrel Extended",
		"gs.Underbarrel": "Vertical Foregrip Mk.II Heavy", "gs.Magazine": "Extended Mag II (45 rounds)", "gs.Rear Grip": "Commando Grip Precision"}
	b := buildlab.Build{Name: "QA Test XM4 six attachments", Game: "steam-1938090", GameName: "Call of Duty", Tool: "loadout", Config: c}
	code, err := buildlab.Encode(buildlab.PayloadOf(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(code) <= 200 {
		t.Logf("code is %d characters", len(code))
	}
	lim := LabFieldLimit("import")
	pasted, _, _ := EditText("", TextSel{}, 0x16, func() string {
		if len(code) > lim {
			return code[:lim]
		}
		return code
	}, false, lim)
	if pasted != code {
		t.Fatalf("the Import box cut the code: %d of %d characters", len(pasted), len(code))
	}
	p, err := buildlab.Decode(pasted)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	for k, v := range c {
		if p.Config[k] != v {
			t.Fatalf("%s came back %q, want %q", k, p.Config[k], v)
		}
	}
	tx := texts(Layout{Content: ShareCardOps(ApproxMeasurer{}, b, 0, 0, 560, UIState{})})
	for _, v := range []string{"Kepler Microflex", "Monolithic Suppressor", "Gain-Twist", "Vertical Foregrip", "Extended Mag II", "Commando Grip"} {
		if !strings.Contains(tx, v) {
			t.Errorf("the share card drops %q", v)
		}
	}
	if LabFieldLimit("weapon") != buildlab.MaxFieldLen {
		t.Fatal("other fields keep their limit")
	}
}

// TestWeaponPickByClickAndEnter (audit 2026-12-14 v0.81.1 P0-2): "XM4"
// is suggested though no creator pick uses it; a click on the suggestion
// doesn't blur the field first; Enter takes the highlighted one, Down
// moves the highlight.
func TestWeaponPickByClickAndEnter(t *testing.T) {
	s := &LabState{Games: labGames()}
	s.Do("game:"+labGames()[0].Key, nil)
	s.Do("tool:loadout", nil)
	s.Field = "weapon"
	s.SetField("weapon", "xm")
	sug := WeaponSuggestions(s, "xm")
	if len(sug) == 0 || sug[0] != "XM4" {
		t.Fatalf("xm → %v", sug)
	}
	if got := WeaponSuggestions(s, "XM4"); len(got) == 0 || got[0] != "XM4" {
		t.Fatalf("XM4 typed in full → %v", got)
	}
	if got := WeaponSuggestions(s, "jager"); len(got) == 0 || got[0] != "Jäger 45" {
		t.Fatalf("jager → %v", got)
	}
	L := Build(briefing.Demo(labNow), UIState{Page: PageBuildLab, Lab: s}, ApproxMeasurer{}, 900, 3000, labNow)
	var hit Hit
	for _, h := range L.Hits {
		if h.URL == "gsweapon:XM4" {
			hit = h
		}
	}
	if hit.URL == "" || !LabKeepsField(hit) {
		t.Fatal("the suggestion is on screen and a click on it keeps the field")
	}
	s.SetField("weapon", "m")
	s.WeaponKey(0x28) // Down
	want := WeaponSuggestions(s, "m")[1]
	if !s.WeaponKey(0x0D) || s.Draft.Config["weapon"] != want || s.Field != "" {
		t.Fatalf("Enter took %q, want %q", s.Draft.Config["weapon"], want)
	}
	n := 0
	for _, wn := range buildlab.CoDLaunchWeapons {
		if got := WeaponSuggestions(&LabState{}, wn); len(got) > 0 && got[0] == wn {
			n++
		}
	}
	if n != len(buildlab.CoDLaunchWeapons) {
		t.Fatalf("%d of %d launch weapons findable", n, len(buildlab.CoDLaunchWeapons))
	}
}

// TestUniqueByHand (audit 2026-12-14 v0.81.1): picking the trinket
// that's already in the other trinket slot is refused, with the reason.
func TestUniqueByHand(t *testing.T) {
	s := &LabState{Games: labGames()}
	s.Draft.Config = buildlab.Config{"g.Trinket 1": "13965"}
	s.GearSlot = "Trinket 2"
	s.Do("gpick:13965", nil)
	if s.Draft.Config["g.Trinket 2"] != "" || !strings.Contains(s.Notice, "unique-equipped") || s.Dirty {
		t.Fatalf("second copy: %v, notice %q", s.Draft.Config, s.Notice)
	}
	s.Do("gpick:11815", nil)
	if s.Draft.Config["g.Trinket 2"] != "11815" {
		t.Fatal("a different trinket is fine")
	}
}

// TestOpenAsksWhenUnsaved (audit 2026-12-14 v0.81.1): opening a saved
// build while the draft has unsaved changes asks first; keeping returns
// to the draft untouched, discarding opens the saved one.
func TestOpenAsksWhenUnsaved(t *testing.T) {
	lib := []buildlab.Build{{ID: "b1", Name: "Saved one", Game: labGames()[0].Key, Tool: "loadout", Config: buildlab.Config{"weapon": "M4"}}}
	s := &LabState{Games: labGames(), View: "library"}
	s.Draft.Config = buildlab.Config{"weapon": "XM4"}
	s.Dirty = true
	if e := s.Do("open:b1", lib); e.UseTool || s.ConfirmOpen != "b1" || s.Draft.Config["weapon"] != "XM4" {
		t.Fatal("unsaved changes must ask before opening")
	}
	tx := texts(Build(briefing.Demo(labNow), UIState{Page: PageBuildLab, Lab: s, LabLibrary: lib}, ApproxMeasurer{}, 900, 2000, labNow))
	if !strings.Contains(tx, "unsaved changes") || !strings.Contains(tx, "Discard and open") {
		t.Fatalf("no confirm shown:\n%s", tx)
	}
	s.Do("openno", lib)
	if s.ConfirmOpen != "" || s.View != "edit" || s.Draft.Config["weapon"] != "XM4" {
		t.Fatal("keep editing returns to the draft")
	}
	s.Do("open:b1", lib)
	s.Do("openok:b1", lib)
	if s.Draft.ID != "b1" || s.Draft.Config["weapon"] != "M4" {
		t.Fatal("discard opens the saved build")
	}
	// Nothing unsaved: opens at once.
	s.Dirty = false
	if e := s.Do("open:b1", lib); !e.UseTool || s.ConfirmOpen != "" {
		t.Fatal("a clean draft opens without asking")
	}
}

// TestCompareWithVideoOnlyPick (audit 2026-12-14 v0.81.1): a creator pick
// that names only the gun reads "In the video", never "Empty", and gets
// no made-up range verdict.
func TestCompareWithVideoOnlyPick(t *testing.T) {
	s := &LabState{Games: labGames()}
	s.Draft.Config = buildlab.Config{"weapon": "M4", "gs.Optic": "Red dot", "gs.Muzzle": "Brake"}
	p := buildlab.LoadoutPick{Weapon: "Kastov 762", Rank: 1, Slots: map[string]string{}}
	O, _, _ := gunsmithCompare(ApproxMeasurer{}, s, buildlab.LoadoutRange("M4", "", buildlab.GunsmithOf(s.Draft.Config)), p, 0, 0, 700)
	tx := ""
	for _, o := range O {
		tx += o.Text + "\n"
	}
	if strings.Contains(tx, "Empty") || !strings.Contains(tx, "In the video") || !strings.Contains(tx, "only in the creator's video") || strings.Contains(tx, "Longer fights") {
		t.Fatalf("video-only pick:\n%s", tx)
	}
}

// TestTalentTipStaysVisible (founder, 2026-12-14): a bottom-row talent's
// card at the bottom of the view isn't cut off: it moves up to fit.
func TestTalentTipStaysVisible(t *testing.T) {
	d := buildlab.SyntheticClassic(time.Now())
	buildlab.SetClassic(d)
	defer buildlab.SetClassic(nil)
	s := &LabState{Games: labGames()}
	s.Do("game:"+buildlab.ForeverKey, nil)
	s.Do("fclass:"+strconv.Itoa(d.Classes[0].ID), nil)
	b := briefing.Demo(labNow)
	st := UIState{Page: PageBuildLab, Lab: s}
	L := Build(b, st, ApproxMeasurer{}, 760, 700, labNow)
	var low Hit
	for _, h := range L.Hits {
		if h.Action == ActLab && strings.HasPrefix(h.URL, "ftal:") && h.Y > low.Y {
			low = h
		}
	}
	if low.URL == "" {
		t.Fatal("no talent nodes")
	}
	// Scroll so the lowest node sits at the bottom edge, then hover it.
	st.Scroll = low.Y + low.H + 4 - L.ViewH
	st.Hover = HoverKey{Action: ActLab, Index: low.Index}
	L = Build(b, st, ApproxMeasurer{}, 760, 700, labNow)
	top, bottom, n := 1e9, 0.0, 0
	for _, o := range L.Content {
		if o.Float == 1 {
			n++
			top, bottom = math.Min(top, o.Y), math.Max(bottom, o.Y+math.Max(o.H, lineH(o.Font)))
		}
	}
	if n == 0 {
		t.Fatal("hovering the node shows no card")
	}
	if bottom > st.Scroll+L.ViewH || top < st.Scroll {
		t.Fatalf("card %.0f–%.0f, view %.0f–%.0f", top, bottom, st.Scroll, st.Scroll+L.ViewH)
	}
}

// TestLabComingSoon: a popular game not ready yet says so, with no tools,
// and a game no longer listed isn't kept (founder, 2026-12-14).
func TestLabComingSoon(t *testing.T) {
	s := &LabState{Games: []LabGame{{Key: "steam-1938090@bo7", Name: "Black Ops 7"}, {Key: "ggg-poe2", Name: "Path of Exile 2", Soon: true}}}
	s.Game = LabGame{Key: "steam-24960", Name: "Battlefield: Bad Company 2"}
	s.PickListed()
	if s.Game.Key != "steam-1938090@bo7" {
		t.Fatalf("an unlisted game was kept: %s", s.Game.Key)
	}
	s.Game = s.Games[1]
	O, H, _ := labWorkspace(ApproxMeasurer{}, s, UIState{}, 0, 600)
	txt := ""
	for _, o := range O {
		txt += o.Text + "|"
	}
	if !strings.Contains(txt, "Path of Exile 2 is coming soon") || len(H) != 0 {
		t.Fatalf("coming-soon workspace: %q, %d hits", txt, len(H))
	}
}

// TestUnsavedWorkSurvives (audit v0.86 P0-4): Gear Progression with
// unsaved changes, open another saved build, come back to Gear
// Progression: the changes are still there. The confirm offers Save and
// open, Discard and open, Keep editing.
func TestUnsavedWorkSurvives(t *testing.T) {
	g := labGames()[0]
	lib := []buildlab.Build{{ID: "m1", Name: "QA Test Mage A", Game: g.Key, Tool: "notes", Config: buildlab.Config{"note": "mage"}}}
	s := &LabState{Games: labGames(), Game: g, Tool: "loadout", View: "edit"}
	s.Ensure()
	s.Draft.Config["weapon"] = "XM4"
	s.Dirty = true
	s.Do("view:library", lib)
	s.Do("open:m1", lib)
	tx := texts(Build(briefing.Demo(labNow), UIState{Page: PageBuildLab, Lab: s, LabLibrary: lib}, ApproxMeasurer{}, 900, 2000, labNow))
	for _, want := range []string{"Save and open", "Discard and open", "Keep editing"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("the confirm has no %q", want)
		}
	}
	if e := s.Do("opensave:m1", lib); !e.Save || e.OpenAfter != "m1" {
		t.Fatalf("Save and open: %+v", e)
	}
	// Opened without saving (another path), then back to the tool: kept.
	s.Open(lib[0])
	s.Do("tool:loadout", lib)
	if s.Draft.Config["weapon"] != "XM4" || !s.Dirty {
		t.Fatalf("Gear Progression's unsaved work was reset: %v", s.Draft.Config)
	}
	// Switching tools and back keeps it too; discarding really discards.
	s.Do("tool:notes", lib)
	s.Do("tool:loadout", lib)
	if s.Draft.Config["weapon"] != "XM4" {
		t.Fatal("switching tools reset the work")
	}
	s.Do("open:m1", lib)
	s.Do("openok:m1", lib)
	s.Do("tool:loadout", lib)
	if s.Draft.Config["weapon"] == "XM4" {
		t.Fatal("Discard and open kept the discarded work")
	}
}
