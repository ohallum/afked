package layout

import (
	"os"
	"strings"
	"testing"
	"time"

	"afked/internal/arcade"
	"afked/internal/briefing"
	"afked/internal/xp"
)

var arcNow = time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)

func arcBuild(s *ArcadeState, x *xp.State) Layout {
	return Build(briefing.Demo(arcNow), UIState{Page: PageArcade, Arcade: s, XP: x}, ApproxMeasurer{}, 560, 1100, arcNow)
}

func arcHit(L Layout, cmd string) (Hit, bool) {
	for _, h := range L.Hits {
		if h.Action == ActArcade && h.URL == cmd {
			return h, true
		}
	}
	return Hit{}, false
}

// TestArcadeLanding (Arcade handoff §2): the headline, the level and XP
// bar, The Daily Sweat, every game card with Daily and Practice (trivia
// only once its questions are verified), and the drawer's Arcade tab.
func TestArcadeLanding(t *testing.T) {
	x := xp.New(arcNow)
	s := &ArcadeState{}
	L := arcBuild(s, &x)
	tx := texts(L)
	for _, want := range []string{"AFK Arcade", "Your game is loading. Your XP doesn't have to.", "Level 1", "The Daily Sweat", "+100 XP",
		"Don't Stand in the Fire", "Skill Issue", "Loot Goblin", "Name That NPC", "Flight Path Trivia", "Its questions are being checked"} {
		if !strings.Contains(tx, want) {
			t.Errorf("landing lacks %q", want)
		}
	}
	for _, g := range []arcade.GameID{arcade.Fire, arcade.Aim, arcade.Loot} {
		if _, ok := arcHit(L, "daily:"+string(g)); !ok {
			t.Errorf("no Daily button for %s", g)
		}
		if _, ok := arcHit(L, "practice:"+string(g)); !ok {
			t.Errorf("no Practice button for %s", g)
		}
	}
	if _, ok := arcHit(L, "practice:npc"); ok {
		t.Error("unverified NPC questions are playable")
	}
	d := Build(briefing.Demo(arcNow), UIState{Page: PageArcade, Arcade: s, DrawerT: 1}, ApproxMeasurer{}, 560, 1100, arcNow)
	found := false
	for _, h := range d.Hits {
		if h.Action == ActNav && h.Index == NavArcade {
			found = true
		}
	}
	if !found {
		t.Fatal("no Arcade tab in the menu")
	}
}

// TestArcadeRuns: each game plays through the page: keys steer the fire
// run, clicks shoot Skill Issue targets through the arena mapping, drags
// fill the Loot Goblin bag, and a finished run lands on its results.
func TestArcadeRuns(t *testing.T) {
	x := xp.New(arcNow)
	// Don't Stand in the Fire.
	s := &ArcadeState{}
	if e := s.Do("practice:fire", arcNow); !e.TakeKeys || !e.Timer || s.Screen != "play" {
		t.Fatalf("start: %+v", e)
	}
	L := arcBuild(s, &x)
	if L.Arcade[2] < 300 || !strings.Contains(texts(L), "Ready") {
		t.Fatalf("arena %v", L.Arcade)
	}
	s.Key('D', true)
	for i := 0; i < 120; i++ {
		s.Advance(1.0 / 60)
	}
	if s.Fire.X <= 0.5 {
		t.Fatal("D didn't move right")
	}
	s.Key('D', false)
	s.Do("pause", arcNow)
	tk := s.Fire.Tick
	s.Advance(1)
	if s.Fire.Tick != tk || !strings.Contains(texts(arcBuild(s, &x)), "Paused") {
		t.Fatal("pause")
	}
	s.Do("pause", arcNow)
	var fin ArcadeEffect
	for i := 0; i < 60*400 && !fin.Finished; i++ {
		fin = s.Advance(1.0 / 60)
	}
	if !fin.Finished || s.Screen != "result" || s.Res.Game != arcade.Fire || !s.Res.Completed {
		t.Fatalf("fire run didn't finish: %+v", s.Res)
	}
	s.Out = s.Rec.Record(s.Res, arcNow)
	tx := texts(arcBuild(s, &x))
	for _, want := range []string{"Survived", "Copy result", "Save score card", "Back to Arcade"} {
		if !strings.Contains(tx, want) {
			t.Errorf("results lack %q", want)
		}
	}
	if e := s.Do("copy", arcNow); !strings.Contains(e.CopyText, "Don't Stand in the Fire") || !strings.Contains(e.CopyText, "AFKed.ai") {
		t.Fatalf("share text %q", e.CopyText)
	}
	// Skill Issue: clicks through the arena.
	s.Do("practice:aim", arcNow)
	L = arcBuild(s, &x)
	for s.Ready > 0 {
		s.Advance(0.1)
	}
	hits := 0
	for i := 0; i < 60*31; i++ {
		s.Advance(1.0 / 60)
		if s.Screen != "play" {
			break
		}
		if i%25 == 0 && len(s.Aim.Targets) > 0 {
			g := s.Aim.Targets[0]
			gx, gy := g.At(s.Aim.T())
			a := L.Arcade
			s.Pointer(a[0]+gx*a[2], a[1]+gy*a[3], "down")
			s.Pointer(a[0]+gx*a[2], a[1]+gy*a[3], "up")
			hits++
		}
	}
	if s.Screen != "result" || s.Res.Hits < hits/2 || s.Res.Hits == 0 {
		t.Fatalf("aim: %d hits of %d clicks", s.Res.Hits, hits)
	}
	// Loot Goblin: drag the first drop into the bag's corner.
	s.Do("practice:loot", arcNow)
	L = arcBuild(s, &x)
	for s.Ready > 0 {
		s.Advance(0.1)
	}
	g := LootGeomFor(L.Arcade)
	o := g.Offers[0]
	s.Pointer(o[0]+o[2]/2, o[1]+o[3]/2, "down")
	if s.Drag == nil {
		t.Fatal("no drag from the pile")
	}
	it := *s.Loot.Offers[0]
	s.Pointer(g.Bag[0]+float64(it.W)*g.C/2, g.Bag[1]+float64(it.H)*g.C/2, "move")
	_ = arcBuild(s, &x) // the item in hand draws
	s.Pointer(g.Bag[0]+float64(it.W)*g.C/2, g.Bag[1]+float64(it.H)*g.C/2, "up")
	if len(s.Loot.Bag) != 1 || s.Loot.Bag[0].CX != 0 || s.Loot.Bag[0].CY != 0 {
		t.Fatalf("drop into the bag: %+v", s.Loot.Bag)
	}
	// Drag it to the trash strip.
	s.Pointer(g.Bag[0]+5, g.Bag[1]+5, "down")
	s.Pointer(g.Trash[0]+20, g.Trash[1]+5, "up")
	if len(s.Loot.Bag) != 0 {
		t.Fatal("trash")
	}
	s.Do("quit", arcNow)
	if s.Screen != "" {
		t.Fatal("quit")
	}
	if os.Getenv("ARCADE_SVG") != "" {
		s.Do("practice:loot", arcNow)
		for i := 0; i < 200; i++ {
			s.Advance(1.0 / 60)
		}
		L = arcBuild(s, &x)
		os.WriteFile(os.Getenv("ARCADE_SVG"), []byte(L.SVG(0)), 0o644)
	}
}

// TestArcadeTrivia: typed answers, clues, the daily one-answer rule and
// one daily run per day.
func TestArcadeTrivia(t *testing.T) {
	old := arcade.BankOf(arcade.Flight)
	defer arcade.SetBank(old)
	b := &arcade.Bank{Game: arcade.Flight, Edition: "WoW Forever", Kind: "flight point"}
	for _, n := range []string{"Booty Bay", "Ratchet", "Gadgetzan", "Everlook", "Thorium Point", "Moonglade"} {
		b.Questions = append(b.Questions, arcade.Question{ID: n, Answer: n, Clues: []string{"a", "b", "c"}, Version: "t", Source: "t", Status: "verified", VerifiedBy: "test", VerifiedOn: "2026-12-13", Difficulty: "Casual"})
	}
	arcade.SetBank(b)
	x := xp.New(arcNow)
	s := &ArcadeState{}
	s.Do("daily:flight", arcNow)
	if s.Trivia == nil {
		t.Fatal("no run")
	}
	tx := texts(arcBuild(s, &x))
	if !strings.Contains(tx, "Mystery flight point") || !strings.Contains(tx, "Type the flight point's name") {
		t.Fatalf("trivia screen:\n%s", tx)
	}
	for i := range s.Trivia.Qs {
		for _, r := range s.Trivia.Qs[i].Answer {
			s.Type(r)
		}
		s.Key(0x0D, true) // Enter submits
		if !s.Trivia.Right[i] {
			t.Fatalf("typed answer %d not accepted", i)
		}
		s.Key(0x0D, true) // Enter: next
	}
	if s.Screen != "result" || s.Res.Score != arcade.TriviaMax {
		t.Fatalf("score %d", s.Res.Score)
	}
	s.Out = s.Rec.Record(s.Res, arcNow)
	s.Do("home", arcNow)
	s.Do("daily:flight", arcNow)
	if s.Screen == "play" || !strings.Contains(s.Notice, "played today") {
		t.Fatal("a second daily trivia run the same day")
	}
}
