package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

func demoClassBuilds(now time.Time) *briefing.ClassBuilds {
	return &briefing.ClassBuilds{Edition: "WoW Forever", Source: "Warcraft Logs", Window: "top-ranked recent dungeon logs", Generated: now.Add(-26 * time.Hour), Fights: 240,
		Specs: []briefing.ClassBuild{
			{Class: "Priest", Spec: "Shadow", Sample: 140, Share: 38, Points: 51, TopLog: "https://forever.warcraftlogs.com/reports/x#fight=7",
				Gear:     []briefing.SlotPick{{Slot: "Head", Name: "Felheart Horns", Share: 41}, {Slot: "Chest", Name: "Robe of Winter Night", Share: 32}, {Slot: "Main hand", Name: "Rod of the Ogre Magi", Share: 22}},
				Enchants: []briefing.SlotPick{{Slot: "Head", Name: "Arcanum of Focus", Share: 8}}},
			{Class: "Rogue", Spec: "Combat", Sample: 220, Share: 51, Points: 51},
			{Class: "Warrior", Spec: "Protection", Sample: 96, Share: 29, Points: 51},
		}}
}

func TestClassBuildsOnMeta(t *testing.T) {
	now := time.Now()
	b := briefing.Demo(now)
	b.ClassBuilds = demoClassBuilds(now)
	m := ApproxMeasurer{}
	tab := Build(b, UIState{Tab: MetaTabIndex()}, m, 760, 2400, now).SVG(0)
	for _, want := range []string{"Class builds", "Shadow Priest", "Top build: 38% of 140 players"} {
		if !strings.Contains(tab, want) {
			t.Errorf("Meta tab missing %q", want)
		}
	}
	open := Build(b, UIState{Tab: MetaTabIndex(), ClassOpen: 1}, m, 760, 2400, now)
	s := open.SVG(0)
	if !strings.Contains(s, "Robe of Winter Night") || !strings.Contains(s, "See the talents in a top log") {
		t.Error("expanded class build shows gear and the top log")
	}
	// No data for this edition: no section at all (never another edition's).
	b.ClassBuilds = nil
	if strings.Contains(Build(b, UIState{Tab: MetaTabIndex()}, m, 760, 2400, now).SVG(0), "Class builds") {
		t.Error("no class builds without data for this exact edition")
	}
}
