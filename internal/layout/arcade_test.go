package layout

import (
	"fmt"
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
	// The founder approved the shipped questions (2026-12-13): both trivia
	// games are playable.
	if !arcade.Playable(arcade.Flight) {
		t.Fatal("approved trivia isn't playable")
	}
	// A bank of drafts only stays closed.
	old := arcade.BankOf(arcade.Flight)
	defer arcade.SetBank(old)
	drafts := *old
	drafts.Questions = nil
	for _, q := range old.Questions {
		q.Status = "draft"
		drafts.Questions = append(drafts.Questions, q)
	}
	arcade.SetBank(&drafts)
	x := xp.New(arcNow)
	s := &ArcadeState{}
	L := arcBuild(s, &x)
	tx := texts(L)
	for _, want := range []string{"Side Quests", "Your game is loading. Your XP doesn't have to.", "Level 1", "The Daily Sweat", "+100 XP",
		"Don't Stand in the Fire", "Skill Issue", "Loot Goblin", "Loremaster Trivia", "Its questions are being checked"} {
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
	if _, ok := arcHit(L, "practice:flight:60"); ok {
		t.Error("unverified questions are playable")
	}
	if strings.Contains(tx, "Name That NPC") {
		t.Error("Name That NPC is part of Loremaster Trivia now")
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
	// Don't Stand in the Fire: the Endless Raid's Ranked Gauntlet.
	s := &ArcadeState{}
	if e := s.Do("daily:fire", arcNow); !e.TakeKeys || !e.Timer || s.Screen != "play" {
		t.Fatalf("start: %+v", e)
	}
	L := arcBuild(s, &x)
	tx := texts(L)
	if L.Arcade[2] < 300 {
		t.Fatalf("arena %v", L.Arcade)
	}
	for _, want := range []string{"100 / 100 HP", "RAID TIER 01 · ENCOUNTER 01/20", "DON'T STAND IN THE FIRE!", "Tier 1 Raid Finder"} {
		if !strings.Contains(tx, want) {
			t.Errorf("the raid lacks %q", want)
		}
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
	for i := 0; i < 60*900 && !fin.Finished; i++ {
		fin = s.Advance(1.0 / 60)
		if i == 60*4 {
			arcBuild(s, &x) // mid-fight frames build
		}
	}
	if !fin.Finished || s.Screen != "result" || s.Res.Game != arcade.Fire || !s.Res.Completed || s.Res.Raid == nil {
		t.Fatalf("fire run didn't finish: %+v", s.Res)
	}
	s.Out = s.Rec.Record(s.Res, arcNow)
	tx = texts(arcBuild(s, &x))
	for _, want := range []string{"YOU WIPED.", "Raid tier reached", "Cause of death", "Potions collected", "Pull Again", "Practice Mechanic", "Copy result", "Save score card", "Back to Side Quests"} {
		if !strings.Contains(tx, want) {
			t.Errorf("results lack %q", want)
		}
	}
	if e := s.Do("copy", arcNow); !strings.Contains(e.CopyText, "Don't Stand in the Fire") || !strings.Contains(e.CopyText, "raid tier 1") {
		t.Fatalf("share text %q", e.CopyText)
	}
	// The Practice Arena: reached encounters only, no records but its own.
	best := s.Rec.Rec(arcade.Fire).Best
	s.Do("practice:fire", arcNow)
	P := arcBuild(s, &x)
	if s.Screen != "raidpick" || !strings.Contains(texts(P), "Practice Arena") {
		t.Fatal("Practice opens the Practice Arena")
	}
	if _, ok := arcHit(P, "raid:1:1"); !ok {
		t.Fatal("encounter 1 is always open")
	}
	if _, ok := arcHit(P, "raid:20:1"); ok || s.Do("raid:20:1", arcNow).Timer {
		t.Fatal("encounter 20 opens once a raid reaches it")
	}
	s.Do("raid:1:1", arcNow)
	if s.Fire == nil || s.Fire.Practice != 1 {
		t.Fatal("practice run")
	}
	for e := s.Advance(0); !e.Finished; e = s.Advance(1.0 / 30) {
	}
	s.Out = s.Rec.Record(s.Res, arcNow)
	if !s.Res.Practice || s.Rec.Rec(arcade.Fire).Best != best || len(s.Rec.Practice) != 1 {
		t.Fatalf("practice must keep only its own record (%v)", s.Rec.Practice)
	}
	if !strings.Contains(texts(arcBuild(s, &x)), "Practice Arena: doesn't count for rankings") {
		t.Fatal("practice results")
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

// TestArcadeTrivia (founder, 2026-12-13: multiple choice and hard;
// Flight Path Trivia is trivia for while you're on a flight path): four
// choices with keys 1–4, flights of a chosen length that end on landing,
// one daily run per day.
func TestArcadeTrivia(t *testing.T) {
	old := arcade.BankOf(arcade.Flight)
	defer arcade.SetBank(old)
	b := &arcade.Bank{Game: arcade.Flight, Edition: "WoW Forever", Kind: "question", Mode: "quiz"}
	for i := 0; i < 30; i++ {
		b.Questions = append(b.Questions, arcade.Question{ID: fmt.Sprint(i), Prompt: fmt.Sprintf("Question %d?", i), Answer: "Right", Options: []string{"Wrong A", "Wrong B", "Wrong C"},
			Version: "t", Source: "t", Status: "verified", VerifiedBy: "test", VerifiedOn: "2026-12-13", Difficulty: "Veteran"})
	}
	arcade.SetBank(b)
	x := xp.New(arcNow)
	s := &ArcadeState{}
	L := arcBuild(s, &x)
	for _, cmd := range []string{"daily:flight", "practice:flight:60", "practice:flight:120", "practice:flight:180"} {
		if _, ok := arcHit(L, cmd); !ok {
			t.Errorf("no %s button", cmd)
		}
	}
	s.Do("practice:flight:60", arcNow)
	if s.Trivia == nil || !s.Trivia.Quiz || s.Trivia.Length != 60 {
		t.Fatal("a 60 s flight")
	}
	for s.Ready > 0 {
		s.Advance(0.1)
	}
	L = arcBuild(s, &x)
	tx := texts(L)
	if !strings.Contains(tx, "Landing in") || !strings.Contains(tx, "Question 1?") && !strings.Contains(tx, "?") {
		t.Fatalf("flight screen:\n%s", tx)
	}
	picks := 0
	for _, h := range L.Hits {
		if strings.HasPrefix(h.URL, "pick:") {
			picks++
		}
	}
	if picks != 4 {
		t.Fatalf("%d choices on screen", picks)
	}
	var fin ArcadeEffect
	for i := 0; i < 60*70 && !fin.Finished; i++ {
		if tr := s.Trivia; tr != nil && !tr.Done[tr.Cur] && i%40 == 0 {
			for k, o := range tr.Opts[tr.Cur] {
				if o == "Right" {
					s.Key(uint32('1'+k), true)
				}
			}
		}
		fin = s.Advance(1.0 / 60)
	}
	if !fin.Finished || s.Res.Correct < 5 || s.Res.Seconds > 60.5 {
		t.Fatalf("landed: %+v", s.Res)
	}
	s.Out = s.Rec.Record(s.Res, arcNow)
	if tx := texts(arcBuild(s, &x)); !strings.Contains(tx, "Best streak") {
		t.Fatal("flight results")
	}
	// One daily flight a day.
	s.Do("home", arcNow)
	s.Do("daily:flight", arcNow)
	for s.Ready > 0 {
		s.Advance(0.1)
	}
	for i := 0; i < 60*130 && s.Screen == "play"; i++ {
		if e := s.Advance(1.0 / 60); e.Finished {
			s.Out = s.Rec.Record(s.Res, arcNow)
		}
	}
	s.Do("home", arcNow)
	s.Do("daily:flight", arcNow)
	if s.Screen == "play" || !strings.Contains(s.Notice, "played today") {
		t.Fatal("a second daily flight the same day")
	}
}

// TestTavern (founder handoff "The Tavern", 2026-12-13): on WoW Forever
// the Side Quests are The Tavern, in the menu (tankard) and as a tab of
// the briefing with the WoW games only; the header shows the streak, the
// quest, a best and the XP to earn; Today's Tavern Quest; Hall of Legends;
// Back to Azeroth; every other game stays one tap away.
func TestTavern(t *testing.T) {
	b := briefing.Demo(arcNow)
	b.GameKey = "bnet-wow@forever"
	found := false
	for _, tb := range GameTabs(b) {
		if tb.ID == TabSideQuests && tb.Label == "The Tavern" {
			found = true
		}
	}
	if !found {
		t.Fatal("no Tavern tab on WoW Forever")
	}
	for _, tb := range GameTabs(briefing.Demo(arcNow)) {
		if tb.ID == TabSideQuests {
			t.Fatal("a Tavern tab on another game")
		}
	}
	x := xp.New(arcNow)
	s := &ArcadeState{}
	L := Build(b, UIState{Tab: TabSideQuests, Arcade: s, XP: &x}, ApproxMeasurer{}, 560, 2400, arcNow)
	tx := texts(L)
	for _, want := range []string{"THE TAVERN", "Where adventurers go AFK.", "Streak 0", "XP to earn today", "Today's Tavern Quest", "Ranked: the same for everyone",
		"Loremaster Trivia", "Think you know Azeroth? Prove it.", "Don't Stand in the Fire", "Hall of Legends", "All Side Quests"} {
		if !strings.Contains(tx, want) {
			t.Errorf("the Tavern tab lacks %q", want)
		}
	}
	for _, not := range []string{"Skill Issue", "Loot Goblin"} {
		if strings.Contains(tx, not) {
			t.Errorf("the Tavern shows %s (WoW games only)", not)
		}
	}
	d := Build(b, UIState{DrawerT: 1}, ApproxMeasurer{}, 560, 1100, arcNow)
	if !strings.Contains(texts(d), "The Tavern") {
		t.Fatal("the menu says The Tavern on WoW Forever")
	}
	if !strings.Contains(texts(Build(briefing.Demo(arcNow), UIState{DrawerT: 1}, ApproxMeasurer{}, 560, 1100, arcNow)), "Side Quests") {
		t.Fatal("the menu says Side Quests elsewhere")
	}
	// The full page: the header's exit, then a run in the Tavern's words.
	s.Theme = "tavern"
	P := Build(b, UIState{Page: PageArcade, Arcade: s, XP: &x}, ApproxMeasurer{}, 560, 2400, arcNow)
	if _, ok := arcHit(P, "exit"); !ok || !strings.Contains(texts(P), "Back to Azeroth") {
		t.Fatal("Back to Azeroth")
	}
	if e := s.Do("exit", arcNow); !e.Exit {
		t.Fatal("exit effect")
	}
	s.Do("daily:fire", arcNow)
	if s.Theme != "tavern" {
		t.Fatal("a run keeps its theme")
	}
	for e := s.Advance(0); !e.Finished; e = s.Advance(1.0 / 30) {
	}
	if s.Res.Theme != "tavern" || !strings.Contains(texts(Build(b, UIState{Page: PageArcade, Arcade: s, XP: &x}, ApproxMeasurer{}, 560, 2400, arcNow)), "Back to The Tavern") {
		t.Fatal("results in the Tavern")
	}
	s.Do("theme:", arcNow)
	if s.Theme != "" {
		t.Fatal("All Side Quests")
	}
}
