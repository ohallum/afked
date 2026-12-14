package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
	"afked/internal/xp"
)

// Founder, 2026-12-12: "make sure all the items are working". Every
// reward in the catalog, equipped, changes what AFKed draws where that
// slot shows (Journey, the level-up notice, the header logo), and every
// reward has a Locker preview.
func TestEveryItemShows(t *testing.T) {
	now := catchNow
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	render := func(s xp.State, slot string) string {
		switch slot {
		case "effect":
			c := xp.Celebration{Kind: "level", Level: 12, Title: "Level 12"}
			return Build(b, UIState{Expanded: map[int]bool{}, XP: &s, Celebration: &c, CelebrateT: 1}, m, 760, 600, now).SVG(0)
		case "logo":
			return Build(b, UIState{Expanded: map[int]bool{}, XP: &s, FireT: 1}, m, 760, 600, now).SVG(0)
		}
		tab := 0
		if slot == "badge" {
			tab = 3 // the Passport shows equipped badges
		}
		return Build(b, UIState{XP: &s, Page: PageJourney, JourneyTab: tab}, m, 760, 1600, now).SVG(0)
	}
	base := xp.Sample(100, 0, now)
	for _, r := range xp.AllRewards() {
		if strings.HasSuffix(r.ID, ":original") || r.ID == "title:fresh-spawn" || r.ID == "logo:seasonal" {
			continue // the defaults: what "unchanged" looks like (Seasonal: TestSeasonalLogos)
		}
		s := base
		s.Equipped = map[string]string{}
		for k, v := range base.Equipped {
			s.Equipped[k] = v
		}
		s.Unlocked = map[string]int64{}
		for k, v := range base.Unlocked {
			s.Unlocked[k] = v
		}
		if r.Slot == "logo" {
			s.Equipped["logo"] = "logo:original" // compare with the plain logo, whatever the date
		}
		ref := render(s, r.Slot)
		s.Unlocked[r.ID] = 1
		if err := s.Equip(r.ID); err != nil {
			t.Fatalf("%s: can't equip: %v", r.ID, err)
		}
		if got := render(s, r.Slot); got == ref {
			t.Errorf("%s (%s) changes nothing when equipped", r.ID, r.Slot)
		}
		if len(previewOps(m, r, 0, 0, 60)) < 2 {
			t.Errorf("%s has no Locker preview", r.ID)
		}
	}
	// The level 100 reward sets the logo on fire, and the flames move.
	if _, ok := xp.RewardByID("logo:inferno"); !ok {
		t.Fatal("no level 100 logo reward")
	}
	found := false
	for _, id := range xp.RewardsAtLevel(100, 0) {
		found = found || id == "logo:inferno"
	}
	if !found {
		t.Fatal("AFKed Inferno must unlock at level 100")
	}
	s := xp.Sample(100, 0, now)
	s.Unlocked["logo:inferno"] = 1
	s.Equip("logo:inferno")
	f1 := Build(b, UIState{Expanded: map[int]bool{}, XP: &s, FireT: 0.1}, m, 760, 600, now).SVG(0)
	f2 := Build(b, UIState{Expanded: map[int]bool{}, XP: &s, FireT: 0.4}, m, 760, 600, now).SVG(0)
	if f1 == f2 {
		t.Fatal("the flames don't move")
	}
}
