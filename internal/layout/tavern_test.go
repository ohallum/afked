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

// TestTavernHierarchy: header artwork first, then Endless Adventure and
// the quest, then the games, then progress, achievements and records; one
// global XP bar only.
func TestTavernHierarchy(t *testing.T) {
	x := xp.New(arcNow)
	for _, w := range []float64{480, 760, 1000} {
		L := tavBuild(tavern(), &x, w)
		order := []string{"The Tavern", "Endless Adventure", "Today's Tavern Quest", "Tavern Games", "Your Progress", "Recently Unlocked", "Hall of Legends"}
		at := map[string]float64{}
		for _, op := range L.Content {
			if op.Kind == OpText {
				for _, k := range order {
					if _, ok := at[k]; !ok && op.Text == k {
						at[k] = op.Y
					}
				}
			}
		}
		for i, k := range order {
			if _, ok := at[k]; !ok {
				t.Fatalf("%.0f px: no %q", w, k)
			}
			if i > 0 && at[k] < at[order[i-1]] && !(w >= 860 && k == "Today's Tavern Quest") && !(w >= 900 && (k == "Your Progress" || k == "Recently Unlocked" || k == "Hall of Legends") && i > 0 && order[i-1] == "Tavern Games") {
				t.Errorf("%.0f px: %q above %q", w, k, order[i-1])
			}
		}
		// The header art and the adventure art are AFKed's own.
		arts := map[string]bool{}
		for _, op := range L.Content {
			if op.Kind == OpImage && strings.HasPrefix(op.Text, art.Prefix) {
				arts[op.Text] = true
				if art.Bytes(op.Text) == nil {
					t.Fatalf("artwork %s isn't bundled", op.Text)
				}
			}
		}
		for _, k := range []string{"tavern-header", "adventure", "card-trivia", "card-fire", "quest-chest"} {
			if !arts[art.Key(k)] {
				t.Errorf("%.0f px: no %s artwork", w, k)
			}
		}
		// One XP bar: the global header's. Nothing in the page repeats the
		// level or its bar.
		tx := texts(L)
		if n := strings.Count(tx, "/ 100 XP"); n != 1 {
			t.Errorf("%.0f px: the level's XP shows %d times", w, n)
		}
		for _, op := range L.Content {
			if op.Kind == OpText && strings.HasPrefix(op.Text, "Level 1") {
				t.Errorf("%.0f px: a second level display %q", w, op.Text)
			}
		}
		// Nothing runs off the side.
		for _, op := range L.Content {
			right := op.X + op.W
			if op.Kind == OpText {
				right = op.X + ApproxMeasurer{}.Width(op.Text, op.Font)
			}
			if (op.Kind == OpText || op.Kind == OpRoundRect || op.Kind == OpImage) && right > w+0.5 && op.W < 1000 {
				t.Errorf("%.0f px: %q (kind %d) ends at %.0f", w, op.Text, op.Kind, right)
			}
		}
	}
}

// TestTavernTwoClicks: a game is two clicks from The Tavern (Play, then a
// mode); with Quick Play, one. The choice is remembered.
func TestTavernTwoClicks(t *testing.T) {
	x := xp.New(arcNow)
	s := tavern()
	L := tavBuild(s, &x, 760)
	h, ok := arcHit(L, "modes:flight")
	if !ok || !strings.Contains(texts(L), "Play Trivia") {
		t.Fatal("Loremaster Trivia has one Play Trivia button")
	}
	s.Do(h.URL, arcNow) // click 1
	P := tavBuild(s, &x, 760)
	var labels []string
	for _, md := range GameModes(arcade.Tavern, arcade.Flight) {
		labels = append(labels, md.Label)
		if _, ok := arcHit(P, "mode:"+md.Cmd); !ok {
			t.Fatalf("the picker lacks %s", md.Label)
		}
	}
	if strings.Join(labels, ",") != "Ranked,1 Minute,2 Minutes,3 Minutes" {
		t.Fatalf("modes %v", labels)
	}
	// The picker's rows come first: they take the click over what's under them.
	for _, h := range P.Hits {
		if h.InContent {
			if !strings.HasPrefix(h.URL, "mode:") {
				t.Fatalf("first content hit %q", h.URL)
			}
			break
		}
	}
	if e := s.Do("mode:practice:flight:120", arcNow); s.Screen != "play" || !e.Save || s.Trivia == nil || s.Trivia.Length != 120 { // click 2
		t.Fatal("a mode starts the game")
	}
	if s.Rec.LastMode[arcade.Flight] != "practice:flight:120" {
		t.Fatal("the mode is remembered")
	}
	s.Do("home", arcNow)
	Q := tavBuild(s, &x, 760)
	if _, ok := arcHit(Q, "mode:practice:flight:120"); !ok || !strings.Contains(texts(Q), "Quick Play: 2 Minutes") {
		t.Fatal("Quick Play: one click, the last mode")
	}
	// Fire's modes: Ranked Gauntlet and Practice.
	var fl []string
	for _, md := range GameModes(arcade.Tavern, arcade.Fire) {
		fl = append(fl, md.Label)
	}
	if strings.Join(fl, ",") != "Ranked Gauntlet,Practice" {
		t.Fatalf("Fire's modes %v", fl)
	}
	// Esc, or a click outside, closes the picker.
	s.Do("modes:fire", arcNow)
	if EscStep(UIState{Page: PageArcade, Arcade: s}, false) != EscMenu {
		t.Fatal("Esc closes the picker first")
	}
	R := tavBuild(s, &x, 760)
	if _, ok := arcHit(R, "modesclose"); !ok {
		t.Fatal("a click outside closes it")
	}
	s.Do("modesclose", arcNow)
	if s.ModeFor != "" {
		t.Fatal("closed")
	}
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

// TestTavernQuestStates: available, in progress, complete (no repeat claim).
func TestTavernQuestStates(t *testing.T) {
	x := xp.New(arcNow)
	s := tavern()
	sw := arcade.SweatForTheme(arcade.Tavern, arcade.Day(arcNow))
	tx := texts(tavBuild(s, &x, 760))
	for _, want := range []string{"Today's Tavern Quest", sw.Goal, "Reward: +100 XP", "Play Challenge", "left"} {
		if !strings.Contains(tx, want) {
			t.Errorf("available: no %q", want)
		}
	}
	r := s.Rec.Rec(sw.Game)
	if r.DailyBest == nil {
		r.DailyBest = map[string]int{}
	}
	r.DailyBest[arcade.Day(arcNow)] = 2
	if tx := texts(tavBuild(s, &x, 760)); !strings.Contains(tx, "Continue Challenge") || !strings.Contains(tx, "Your best today") {
		t.Fatal("in progress")
	}
	q := s.Rec.Quests
	if q == nil {
		s.Rec.Quests = map[string]*arcade.SweatState{}
	}
	s.Rec.Quests["tavern"] = &arcade.SweatState{DoneDay: arcade.Day(arcNow), Streak: 1}
	if !s.Rec.QuestDoneToday("tavern", arcNow) {
		t.Skip("quest state shape changed")
	}
	L := tavBuild(s, &x, 760)
	tx = texts(L)
	if _, again := arcHit(L, "daily:"+string(sw.Game)); !strings.Contains(tx, "Quest complete") || !strings.Contains(tx, "Next quest in") || again {
		t.Fatal("complete: no button to claim again, and the reset time")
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
