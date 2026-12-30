package layout

import (
	"strings"
	"testing"
	"time"

	"fmt"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/xp"
)

// v0.95.1 (roadmap step 3; founder 2026-12-28): The Tavern is archived and
// Build Lab tabled. WoW Forever loses its "The Tavern" tab (8 → 7 on a full briefing), no game has
// a Side Quests tab, the side menu has no Build Lab, and Discover never
// offers "Open in Build Lab".
func TestTavernAndBuildLabArchived(t *testing.T) {
	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	patch := briefing.Story{Item: sources.Item{ID: "a", Title: "WoW: Forever Hotfixes - December 28, 2026",
		Category: sources.CatPatch, Official: true, Kind: "official", Published: now.Add(-14 * time.Hour)}}
	seen := map[string]time.Time{}
	for _, d := range []string{"builds:Builds & Talents", "prog:Raids & Dungeons", "farming:Farming", "events:Events & Resets", "patch:Patch Notes", "mods:Addons"} {
		seen[d] = now.Add(-time.Hour)
	}
	wf := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Generated: now, State: briefing.StateFresh,
		Stories: []briefing.Story{patch}, LatestPatch: &patch, Intel: cat.ProfileForKey("bnet-wow@forever"), TabsSeen: seen}
	var labels []string
	for _, tb := range gameTabs(wf) {
		labels = append(labels, tb.label)
		if tb.id == TabSideQuests {
			t.Errorf("WoW Forever still has a Side Quests tab (%q)", tb.label)
		}
	}
	if len(labels) < 5 || labels[0] != "Discover" {
		t.Errorf("WoW Forever tabs = %q: its own tabs should stay", labels)
	}
	for _, w := range []float64{480, 627, 900} {
		tx := texts(Layout{Content: Build(wf, UIState{}, ApproxMeasurer{}, w, 1400, now).Header})
		if strings.Contains(tx, "Tavern") || strings.Contains(tx, "Side Quests") {
			t.Errorf("%v px header still shows the Tavern:\n%s", w, tx)
		}
	}
	for _, it := range navItems(wf) {
		if it.id == NavBuildLab || strings.Contains(it.label, "Build Lab") || it.id == NavArcade {
			t.Errorf("side menu lists %q", it.label)
		}
	}
	// A creator loadout on Discover (the Meta topic rows): readable, and
	// never "Open in Build Lab" (the v0.95.0 row offered it).
	ld := briefing.Story{Item: sources.Item{ID: "l", Title: "Best XM4 loadout", Source: "JGOD", Published: now.Add(-3 * time.Hour),
		Loadout: []sources.Slot{{Name: "Weapon", Value: "XM4"}, {Name: "Optic", Value: "Volzhskiy Reflex"}}}}
	cod := briefing.Briefing{GameKey: "steam-1938090", GameName: "Call of Duty", Generated: now, State: briefing.StateFresh, Stories: []briefing.Story{ld}}
	ops, _, _ := intelRow(ApproxMeasurer{}, cod, briefing.MetaBrief{}, briefing.IntelRow{Story: &cod.Stories[0], Index: 0}, catalog.Topic{}, UIState{}, 560, now)
	row := texts(Layout{Content: ops})
	if !strings.Contains(row, "Best XM4 loadout") {
		t.Fatalf("setup: the loadout row didn't render:\n%s", row)
	}
	for _, op := range ops {
		if strings.Contains(op.Text, "Build Lab") || (op.Kind == OpEdit && strings.HasPrefix(op.Text, "lab:")) {
			t.Errorf("Discover's loadout row offers Build Lab: %q", op.Text)
		}
	}
}

// RC3 running-app proof (2026-12-30): Your Journey's overview said 49/124
// achievements while its Achievements page said "47 of 124 earned": the
// overview counted every saved "ach:" key, including achievements no
// longer in the list. Both now count the achievements the page lists.
func TestJourneyAchievementCountsAgree(t *testing.T) {
	s := xp.State{Unlocked: map[string]int64{"ach:tavern-gone-1": 1, "ach:tavern-gone-2": 1}}
	var archived, listed int
	for _, a := range xp.AllAchievements() {
		if a.Archived && archived < 2 {
			s.Unlocked[a.ID] = 1
			archived++
			listed++
		}
	}
	for _, a := range xp.VisibleAchievements(s) {
		if _, got := s.Unlocked[a.ID]; !got && listed < 7 {
			s.Unlocked[a.ID] = 1
			listed++
		}
	}
	if archived == 0 {
		t.Fatal("setup: no archived achievement")
	}
	now := time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)
	text := func(ops []Op) string {
		var b strings.Builder
		for _, o := range ops {
			b.WriteString(o.Text + "\n")
		}
		return b.String()
	}
	ov, _, _ := journeyOverview(ApproxMeasurer{}, s, UIState{}, 16, 600, now)
	pg, _, _ := achievementsView(ApproxMeasurer{}, s, UIState{}, 16, 600)
	total := len(xp.VisibleAchievements(s))
	if want := fmt.Sprintf("%d/%d", listed, total); !strings.Contains(text(ov), want) {
		t.Errorf("overview doesn't say %s", want)
	}
	if want := fmt.Sprintf("%d of %d earned", listed, total); !strings.Contains(text(pg), want) {
		t.Errorf("Achievements page doesn't say %s", want)
	}
}
