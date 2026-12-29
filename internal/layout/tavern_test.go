package layout

import (
	"math"
	"strings"
	"testing"

	"afked/internal/arcade"
	"afked/internal/art"
	"afked/internal/briefing"
	"afked/internal/xp"
)

// The Tavern redesign (founder handoff "The Tavern UI/UX Redesign",
// 2026-12-14), against its acceptance criteria.

func tavBuild(s *ArcadeState, x *xp.State, w float64) Layout {
	b := briefing.Demo(arcNow)
	b.GameKey = "bnet-wow@forever"
	return Build(b, UIState{Page: PageArcade, Arcade: s, XP: x}, ApproxMeasurer{}, w, 6000, arcNow)
}

func tavern() *ArcadeState {
	s := &ArcadeState{Theme: "tavern"}
	s.norm()
	return s
}



// TestTavernAdventure: Start for a new player; Continue (one click) and My
// Character for a returning one, with their real level and furthest tier.
func TestTavernAdventure(t *testing.T) {
	x := xp.New(arcNow)
	s := tavern()
	tx := texts(tavBuild(s, &x, 760))
	if !strings.Contains(tx, "Start Adventure") || strings.Contains(tx, "My Character") || strings.Contains(tx, "Level 1 raider") {
		t.Fatal("a new player starts an adventure; no character to show")
	}
	h := s.Rec.Adventurer(arcNow)
	h.Level, h.Tier, h.BestTier = 7, 3, 5
	L := tavBuild(s, &x, 760)
	tx = texts(L)
	for _, want := range []string{"Continue Adventure", "My Character", "Level 7 raider", "Furthest: Tier 5"} {
		if !strings.Contains(tx, want) {
			t.Errorf("returning player: no %q", want)
		}
	}
	if _, ok := arcHit(L, "adventure"); !ok {
		t.Fatal("Continue is one click")
	}
	if s.Do("adventure", arcNow); s.Screen != "play" || s.Fire == nil || s.Fire.Tier != 3 {
		t.Fatal("Continue resumes at the checkpoint")
	}
}


// TestTavernNoFictionalBoards: records are the player's own; no invented
// players, ranks or scores.
func TestTavernNoFictionalBoards(t *testing.T) {
	x := xp.New(arcNow)
	tx := strings.ReplaceAll(texts(tavBuild(tavern(), &x, 1000)), "\n", " ")
	if !strings.Contains(tx, "No record yet") || !strings.Contains(tx, "Leaderboards open once scores can be") {
		t.Fatal("honest records")
	}
	for _, fake := range []string{"#1", "Weekly XP", "RaidDad", "This Week's Leaders"} {
		if strings.Contains(tx, fake) {
			t.Fatalf("invented leaderboard content %q", fake)
		}
	}
}

// TestTavernBadges: the four newest achievements as badges, each a glyph,
// with its description on hover.
func TestTavernBadges(t *testing.T) {
	x := xp.New(arcNow)
	x.Unlocked = map[string]int64{"ach:arcade-bag-enjoyer": arcNow.Unix() - 50, "ach:arcade-dancing-queen": arcNow.Unix() - 40, "ach:arcade-not-terrible": arcNow.Unix() - 30, "ach:arcade-professionally-afk": arcNow.Unix() - 20, "ach:arcade-first-wipe": arcNow.Unix() - 10}
	L := tavBuild(tavern(), &x, 760)
	paths := 0
	for _, op := range L.Content {
		if op.Kind == OpPath {
			paths++
		}
	}
	if paths < 4 {
		t.Fatalf("%d badge glyphs", paths)
	}
	tx := texts(L)
	if !strings.Contains(tx, "First Wipe") || strings.Contains(tx, "Bag Enjoyer") {
		t.Fatal("the four newest, newest first")
	}
	found := false
	for _, h := range L.Hits {
		found = found || strings.Contains(h.Tip, "Finish your first Don't Stand in the Fire raid.")
	}
	if !found {
		t.Fatal("a badge's description on hover")
	}
	for _, a := range xp.ArcadeAchievements() {
		g, _ := badgeFor(a.ID)
		if badgeGlyphs[g] == "" {
			t.Fatalf("%s has no glyph", a.ID)
		}
	}
}

// TestSideQuestsSameLayout: every other game gets the same layout, themed
// (handoff §18).
func TestSideQuestsSameLayout(t *testing.T) {
	x := xp.New(arcNow)
	s := &ArcadeState{}
	L := Build(briefing.Demo(arcNow), UIState{Page: PageArcade, Arcade: s, XP: &x}, ApproxMeasurer{}, 760, 6000, arcNow)
	tx := texts(L)
	for _, want := range []string{"Side Quests", "Endless Adventure", "The Daily Sweat", "Games", "Your Progress", "Your records"} {
		if !strings.Contains(tx, want) {
			t.Errorf("Side Quests lacks %q", want)
		}
	}
	hasArt := false
	for _, op := range L.Content {
		hasArt = hasArt || op.Text == art.Key("sidequests-header")
	}
	if !hasArt {
		t.Fatal("Side Quests header art")
	}
}

// TestEveryModeClickable (founder, 2026-12-14: "when I click some of the
// games, like loremaster, it doesnt work"): at every width, every game's
// picker opens on a click and each of its modes can be reached (inside the
// page) and clicked.
func TestEveryModeClickable(t *testing.T) {
	x := xp.New(arcNow)
	th := arcade.ThemeByID("tavern")
	for _, w := range []float64{480, 760, 1000} {
		for _, g := range th.Games {
			if !arcade.Playable(g) {
				continue
			}
			for _, md := range GameModes(th, g) {
				s := tavern()
				s.Do("modes:"+string(g), arcNow)
				L := tavBuild(s, &x, w)
				url := "mode:" + md.Cmd
				var h Hit
				for _, hh := range L.Hits {
					if hh.URL == url {
						h = hh
					}
				}
				if h.URL == "" || h.Y+h.H > L.ContentH {
					t.Fatalf("w=%v %s: %q is missing or below the page's end (%.0f > %.0f)", w, g, md.Label, h.Y+h.H, L.ContentH)
				}
				scroll := math.Max(0, ModeMenuBottom(L)-L.ViewH+12)
				got, ok := L.HitTest(h.X+h.W/2, L.ViewY+h.Y+h.H/2-scroll, scroll)
				if !ok || got.URL != url {
					t.Fatalf("w=%v %s: clicking %q hits %q", w, g, md.Label, got.URL)
				}
				s.Do(got.URL, arcNow)
				if s.Screen == "" || s.Screen == "home" {
					t.Fatalf("w=%v %s: %q didn't start (screen %q)", w, g, md.Label, s.Screen)
				}
			}
		}
	}
}
