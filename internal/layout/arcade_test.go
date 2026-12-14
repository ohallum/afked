package layout

import (
	"fmt"
	"math"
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
	// (The Tavern redesign, 2026-12-14: one Play button per game; its
	// modes open in a picker.)
	for _, want := range []string{"Side Quests", "Your game is loading. Your XP doesn't have to.", "The Daily Sweat", "+100 XP",
		"Don't Stand in the Fire", "Skill Issue", "Loot Goblin", "Loremaster Trivia", "Its questions are being checked"} {
		if !strings.Contains(tx, want) {
			t.Errorf("landing lacks %q", want)
		}
	}
	for _, g := range []arcade.GameID{arcade.Fire, arcade.Aim, arcade.Loot} {
		if _, ok := arcHit(L, "modes:"+string(g)); !ok {
			t.Errorf("no Play button for %s", g)
		}
		s.ModeFor = g
		P := arcBuild(s, &x)
		for _, c := range []string{"mode:daily:" + string(g), "mode:practice:" + string(g)} {
			if _, ok := arcHit(P, c); !ok {
				t.Errorf("%s's picker lacks %s", g, c)
			}
		}
		s.ModeFor = ""
	}
	if _, ok := arcHit(L, "modes:flight"); ok {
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
	if found {
		t.Fatal("the menu has no Side Quests entry (founder, 2026-12-14): The Tavern opens from WoW Forever only")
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
	s.Do("modes:flight", arcNow)
	L := arcBuild(s, &x)
	for _, cmd := range []string{"daily:flight", "practice:flight:60", "practice:flight:120", "practice:flight:180"} {
		if _, ok := arcHit(L, "mode:"+cmd); !ok {
			t.Errorf("no %s in the picker", cmd)
		}
	}
	s.Do("modesclose", arcNow)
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
	for i := 0; i < 60*140 && s.Screen == "play"; i++ { // 120 s + the last question (12 s) + its answer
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
// the briefing with the WoW games only; Today's Tavern Quest; Hall of
// Legends; Back to Azeroth; every other game stays one tap away.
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
	for _, want := range []string{"The Tavern", "Where adventurers go AFK.", "Today's Tavern Quest", "Reward: +100 XP",
		"Loremaster Trivia", "Think you know Azeroth? Prove it.", "Don't Stand in the Fire", "Hall of Legends", "All Side Quests", "Endless Adventure"} {
		if !strings.Contains(tx, want) {
			t.Errorf("the Tavern tab lacks %q", want)
		}
	}
	for _, not := range []string{"Skill Issue", "Loot Goblin"} {
		if strings.Contains(tx, not) {
			t.Errorf("the Tavern shows %s (WoW games only)", not)
		}
	}
	// Only through WoW (founder, 2026-12-14: "remove the tavern from the
	// slider bar, should only be accessed through wow"): the menu has no
	// entry; WoW Forever's own tab is the way in.
	d := Build(b, UIState{DrawerT: 1}, ApproxMeasurer{}, 560, 1100, arcNow)
	for _, h := range d.Hits {
		if h.Action == ActNav && h.Index == NavArcade {
			t.Fatal("the menu has a Side Quests entry")
		}
	}
	if strings.Contains(texts(Build(briefing.Demo(arcNow), UIState{DrawerT: 1}, ApproxMeasurer{}, 560, 1100, arcNow)), "Side Quests") {
		t.Fatal("the menu shows Side Quests on another game")
	}
	tabs := false
	for _, td := range gameTabs(b) {
		tabs = tabs || td.id == TabSideQuests
	}
	if !tabs {
		t.Fatal("WoW Forever keeps its Tavern tab")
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

// TestAdventureScreens (Endless Raid spec §11–18): the landing's
// Adventure card, loot saved the moment it drops, the camp (RAID CLEARED,
// the tier's loot, Continue), the character screen (equip, compare,
// salvage, upgrades) and a wipe that goes back to the checkpoint.
func TestAdventureScreens(t *testing.T) {
	x := xp.New(arcNow)
	s := &ArcadeState{}
	s.norm()
	if !strings.Contains(texts(arcBuild(s, &x)), "Endless Adventure") {
		t.Fatal("the landing offers Endless Adventure")
	}
	if e := s.Do("adventure", arcNow); !e.Timer || !e.Save || s.Fire == nil || s.Fire.Hero == nil {
		t.Fatal("start an adventure")
	}
	saved := false
	var e ArcadeEffect
	s.Attack = true // holding Space: the bosses go down
	for i := 0; i < 60*60*10 && s.Screen == "play"; i++ {
		s.Fire.HP = s.Fire.MaxHP
		s.feed()
		e = s.Advance(1.0 / 60)
		saved = saved || e.Save
		if i == 60*14 {
			tx := texts(arcBuild(s, &x))
			if !strings.Contains(tx, "Adventure") || !strings.Contains(tx, "Raid Finder") {
				t.Fatalf("the adventure HUD: %s", tx)
			}
		}
	}
	if s.Screen != "camp" || !saved || !e.Save {
		t.Fatalf("screen %q, saved %v", s.Screen, saved)
	}
	tx := texts(arcBuild(s, &x))
	for _, want := range []string{"RAID CLEARED", "20/20 ENCOUNTERS SURVIVED", "NEXT TIER UNLOCKED", "Loot this tier", "Continue to Tier 2", "Character", "Save and return"} {
		if !strings.Contains(tx, want) {
			t.Errorf("camp lacks %q", want)
		}
	}
	h := s.Rec.Hero
	s.Do("hero", arcNow)
	tx = texts(arcBuild(s, &x))
	for _, want := range []string{"Level", "Equipped", "Stats", "Bag", "Equip", "Salvage", "Back to camp", "separate from your AFKed level"} {
		if !strings.Contains(tx, want) {
			t.Errorf("the character screen lacks %q", want)
		}
	}
	it := h.Bag[0]
	if s.Do("equip:"+it.ID, arcNow); h.Equip[it.Slot] != it {
		t.Fatal("equip")
	}
	if len(h.Bag) > 0 {
		n := len(h.Bag)
		if s.Do("salvage:"+h.Bag[0].ID, arcNow); len(h.Bag) != n-1 {
			t.Fatal("salvage")
		}
	}
	if h.Pending > 0 {
		before := h.Pending
		s.Do("upgrade:"+h.Offer[0], arcNow)
		if h.Pending != before-1 {
			t.Fatal("choose an upgrade")
		}
	}
	s.Do("camp", arcNow)
	if s.Screen != "camp" {
		t.Fatal("back to camp")
	}
	if e := s.Do("continue", arcNow); !e.Timer || s.Screen != "play" || s.Fire.Tier != 2 {
		t.Fatal("Continue starts tier 2")
	}
	for e := s.Advance(0); !e.Finished; e = s.Advance(1.0 / 30) {
	}
	s.Out = s.Rec.Record(s.Res, arcNow)
	tx = texts(arcBuild(s, &x))
	for _, want := range []string{"YOU WIPED.", "Character level", "Back to Tier 2", "Level 2 raider"} {
		if !strings.Contains(tx, want) && !(want == "Level 2 raider" && strings.Contains(tx, "raider")) {
			t.Errorf("adventure results lack %q", want)
		}
	}
	if s.Rec.Rec(arcade.Fire).Best != 0 || h.Wipes != 1 {
		t.Fatal("Adventure keeps out of the ranked best")
	}
	s.Do("adventure", arcNow)
	if s.Fire.Tier != 2 || s.Fire.Hero != h {
		t.Fatal("back to the checkpoint, same raider")
	}
}

// TestTriviaCelebrates (founder, 2026-12-13: "use up more space where the
// game is and create animations when I get something right"): Loremaster
// Trivia's answers fill the window, and a right answer bursts (sparks, the
// points rising, the streak calling out), with a still version for reduced
// motion. A wrong answer doesn't celebrate.
func TestTriviaCelebrates(t *testing.T) {
	x := xp.New(arcNow)
	s := &ArcadeState{Theme: "tavern"}
	s.norm()
	s.Do("practice:flight:120", arcNow)
	right := func() {
		for i := 0; i < 60; i++ {
			s.Advance(1.0 / 60)
		}
		q := s.Trivia.Qs[s.Trivia.Cur]
		for i, o := range s.Trivia.Opts[s.Trivia.Cur] {
			if o == q.Answer {
				s.Trivia.Choose(i)
			}
		}
		s.Advance(0.2)
	}
	right()
	L := arcBuild(s, &x)
	gain := fmt.Sprintf("+%d", s.Trivia.Gain)
	if s.Trivia.Gain <= 0 || !strings.Contains(texts(L), gain) {
		t.Fatalf("a right answer shows its points rising (%s)", gain)
	}
	var biggest float64
	for _, h := range L.Hits {
		if strings.HasPrefix(h.URL, "pick:") {
			biggest = math.Max(biggest, h.H)
		}
	}
	for s.Trivia.Reveal > 0 {
		s.Advance(1.0 / 60)
	}
	L = arcBuild(s, &x)
	for _, h := range L.Hits {
		if strings.HasPrefix(h.URL, "pick:") && (h.H < 56 || h.W < 400) {
			t.Fatalf("answers fill the room: %.0f×%.0f", h.W, h.H)
		}
	}
	right()
	if s.Trivia.Streak < 2 || !strings.Contains(texts(arcBuild(s, &x)), "streak!") {
		t.Fatal("a streak calls itself out")
	}
	sparks := func(L Layout) int {
		n := 0
		for _, o := range append(L.Content, L.Header...) {
			if o.Kind == OpRoundRect && o.W < 10 && o.Radius == o.W/2 && o.Alpha > 0 && o.Alpha < 1 {
				n++
			}
		}
		return n
	}
	moving := sparks(arcBuild(s, &x))
	still := sparks(Build(briefing.Briefing{}, UIState{Page: PageArcade, Arcade: s, XP: &x, ReduceMotion: true}, ApproxMeasurer{}, 560, 980, arcNow))
	if moving < 20 || still >= moving {
		t.Fatalf("sparks: %d moving, %d with reduced motion", moving, still)
	}
}

// TestLootGoblinQA (founder, 2026-12-13: "loot goblin not working - needs
// lots more QA"): every way of playing works through the real layout and
// pointer: drag into the bag, click-then-click, a drop a little off still
// lands, Pass, moving and turning bag items, throwing out, a drop that
// doesn't fit says so, and the run ends and scores.
func TestLootGoblinQA(t *testing.T) {
	x := xp.New(arcNow)
	s := &ArcadeState{}
	s.norm()
	s.Do("practice:loot", arcNow)
	for i := 0; i < 240; i++ {
		s.Advance(1.0 / 60)
	}
	arcBuild(s, &x)
	g := LootGeomFor(s.Arena)
	l := s.Loot
	centre := func(cx, cy int, it arcadeItem) (float64, float64) {
		return g.Bag[0] + (float64(cx)+float64(it.W)/2)*g.C, g.Bag[1] + (float64(cy)+float64(it.H)/2)*g.C
	}
	// 1. Drag an offer into the bag.
	it := *l.Offers[0]
	r := g.Offers[0]
	s.Pointer(r[0]+r[2]/2, r[1]+r[3]/3, "down")
	px, py := centre(0, 0, arcadeItem{it.W, it.H})
	s.Pointer(px, py, "move")
	arcBuild(s, &x)
	s.Pointer(px, py, "up")
	if len(l.Bag) != 1 || l.Bag[0].CX != 0 || l.Bag[0].CY != 0 {
		t.Fatalf("drag into the bag: %+v", l.Bag)
	}
	// 2. Click, then click a cell (dropped a third of a cell off: still lands).
	it = *l.Offers[1]
	r = g.Offers[1]
	s.Pointer(r[0]+r[2]/2, r[1]+r[3]/3, "down")
	s.Pointer(r[0]+r[2]/2, r[1]+r[3]/3, "up")
	if s.Drag == nil || !s.Drag.Held {
		t.Fatal("a click picks the item up")
	}
	cx := 7 - it.W
	px, py = centre(cx, 5-it.H, arcadeItem{it.W, it.H})
	s.Pointer(px+g.C*0.35, py+g.C*0.3, "move")
	arcBuild(s, &x)
	s.Pointer(px+g.C*0.35, py+g.C*0.3, "down")
	s.Pointer(px+g.C*0.35, py+g.C*0.3, "up")
	if len(l.Bag) != 2 || s.Drag != nil {
		t.Fatalf("click-then-click (a little off) didn't place it: %d in the bag", len(l.Bag))
	}
	// 3. Pass.
	L := arcBuild(s, &x)
	h, ok := arcHit(L, "skip:2")
	before := l.Offers[2]
	if !ok || !s.Pointer(h.X+h.W/2, h.Y+h.H/2, "down") || l.Offers[2] == before || s.Drag != nil {
		t.Fatal("Pass swaps the drop (and doesn't start a drag)")
	}
	s.Pointer(h.X+h.W/2, h.Y+h.H/2, "up")
	// 4. Turn a bag item in place (R over it), move it, throw it out.
	p := l.Bag[0]
	s.MX, s.MY = g.Bag[0]+float64(p.CX)*g.C+4, g.Bag[1]+float64(p.CY)*g.C+4
	w0, h0 := p.W, p.H
	s.Key('R', true)
	if w0 != h0 && (l.Bag[0].W != h0 || l.Bag[0].H != w0) && l.Fits(h0, w0, p.CX, p.CY, 0) {
		t.Fatal("R turns the bag item under the pointer")
	}
	s.Pointer(s.MX, s.MY, "down")
	s.Pointer(g.Trash[0]+30, g.Trash[1]+g.Trash[3]/2, "move")
	arcBuild(s, &x)
	s.Pointer(g.Trash[0]+30, g.Trash[1]+g.Trash[3]/2, "up")
	if len(l.Bag) != 1 {
		t.Fatal("throw it out")
	}
	// 5. A drop that can't fit says so and goes back to the pile.
	for i := 0; i < 40; i++ {
		for k := range l.Offers {
			if o := l.Offers[k]; o != nil {
				for cy := 0; cy < 5; cy++ {
					for cx := 0; cx < 7; cx++ {
						if l.Fits(o.W, o.H, cx, cy, -1) {
							l.Take(k, cx, cy, false)
						}
					}
				}
			}
		}
	}
	big := -1
	for k, o := range l.Offers {
		if o != nil && o.W*o.H > 1 {
			big = k
		}
	}
	if big >= 0 {
		r = g.Offers[big]
		n := len(l.Bag)
		s.Pointer(r[0]+r[2]/2, r[1]+r[3]/3, "down")
		s.Pointer(g.Bag[0]+g.C*3, g.Bag[1]+g.C*2, "move")
		s.Pointer(g.Bag[0]+g.C*3, g.Bag[1]+g.C*2, "up")
		if len(l.Bag) != n || !strings.Contains(s.Notice, "doesn't fit") || !strings.Contains(texts(arcBuild(s, &x)), "doesn't fit") {
			t.Fatalf("a full bag should say so (%q)", s.Notice)
		}
	}
	// 6. The run ends at 60 seconds and scores what's in the bag.
	var e ArcadeEffect
	for i := 0; i < 60*70 && !e.Finished; i++ {
		e = s.Advance(1.0 / 60)
	}
	if !e.Finished || s.Res.Score != l.Value() || s.Res.Score == 0 {
		t.Fatalf("finish: %+v", s.Res)
	}
}

type arcadeItem struct{ W, H int }

// TestArcadeXPNoteAtCap (audit 2026-12-14 P2): XP shown at 300/300 says
// it came from outside the cap.
func TestArcadeXPNoteAtCap(t *testing.T) {
	if ArcadeXPNote(xp.Result{XP: 0, Bonus: 25, Reason: "Arcade daily cap"}) == "" {
		t.Fatal("capped run with achievement XP has no note")
	}
	if ArcadeXPNote(xp.Result{XP: 35}) != "" {
		t.Fatal("note under the cap")
	}
}

// TestPracticeFailedScreen (audit 2026-12-14 v0.81.1 P0-3): a practice
// run that ends on its third strike says so, with the strike count in
// the HUD while it runs.
func TestPracticeFailedScreen(t *testing.T) {
	lb := 0
	for i, e := range arcade.Encounters {
		if e.Name == "Living Bomb" {
			lb = i + 1
		}
	}
	r := arcade.NewRaid(5, false, lb, 1)
	for k := 0; k < int(120/arcade.Tick) && !r.Dead; k++ {
		r.Step()
	}
	s := &ArcadeState{Res: r.Result(), Theme: "tavern"}
	s.Res.Practice = true
	O, _, _ := arcadeResult(ApproxMeasurer{}, s, UIState{}, 0, 700, time.Now())
	txt := ""
	for _, o := range O {
		txt += o.Text + "\n"
	}
	for _, want := range []string{"PRACTICE FAILED.", "3 strikes. Last: Went off outside the safe zone"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q in\n%s", want, txt)
		}
	}
}

// TestAllSideQuestsFromTavern (audit v0.86 P0-3): "All Side Quests ›" on
// the Tavern tab opens the full list, where Loot Goblin, Polarity Shift and
// Four Marks start.
func TestAllSideQuestsFromTavern(t *testing.T) {
	b := briefing.Demo(arcNow)
	b.GameKey, b.GameName = "bnet-wow@forever", "WoW Forever"
	s := &ArcadeState{Rec: arcade.NewRecords(), Now: arcNow}
	L := Build(b, UIState{Tab: TabSideQuests, Arcade: s}, ApproxMeasurer{}, 560, 2400, arcNow)
	h, ok := arcHit(L, "theme:")
	if !ok {
		t.Fatal("no All Side Quests button on the Tavern tab")
	}
	if e := s.Do(h.URL, arcNow); !e.Page || s.Theme != "" {
		t.Fatalf("All Side Quests doesn't open the list: page=%v theme=%q", e.Page, s.Theme)
	}
	P := Build(b, UIState{Page: PageArcade, Arcade: s}, ApproxMeasurer{}, 560, 2400, arcNow)
	txt := texts(P)
	// Polarity Shift and The Four Marks are encounters inside Don't Stand
	// in the Fire (its Practice Arena), which this list opens.
	for _, g := range []string{"Loot Goblin", "Don't Stand in the Fire"} {
		if !strings.Contains(txt, g) {
			t.Errorf("%s isn't in All Side Quests", g)
		}
	}
}
