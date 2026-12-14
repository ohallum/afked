package layout

import (
	"fmt"
	"math"
	"strings"
	"time"

	"afked/internal/arcade"
)

// AFK Arcade interaction state (founder handoff "AFK Arcade", 2026-12-13).
// Platform-neutral like Build Lab: the overlay forwards clicks, keys, the
// pointer and the frame clock; this file runs the game and says what the
// overlay must do (Effect). The games themselves live in internal/arcade.

// PageArcade is the Arcade page.
const PageArcade = "arcade"

// ArcadeState is the Arcade's UI state.
type ArcadeState struct {
	Rec *arcade.Records
	// Theme: the Side Quests theme on screen ("" universal, "tavern");
	// FromTab: opened from the game's briefing tab (leaving goes back there).
	Theme   string
	FromTab bool
	Screen  string        // "" landing, "play", "result"
	ModeFor arcade.GameID // the game whose mode picker is open on the landing ("" none)
	Game    arcade.GameID
	Daily   bool
	RunID   string
	Fire    *arcade.RaidRun
	Aim     *arcade.AimRun
	Loot    *arcade.LootRun
	Trivia  *arcade.TriviaRun
	// HeroBack: where the character screen goes back to (camp, result, home).
	HeroBack string
	// Act: Shift (Blink, Shadowstep). Attack: Space held (channel into
	// the boss).
	Attack bool
	Act    bool
	// PickTier: the tier chosen on the Practice Arena screen.
	PickTier int
	// Death: the death line on "YOU WIPED." (picked when the run ends).
	Death string
	// Ready: seconds of "Ready… Go" left before the clock starts.
	Ready  float64
	Paused bool
	acc    float64
	// Input.
	Keys      uint8   // held directions (Don't Stand in the Fire)
	MX, MY    float64 // pointer in panel px
	MouseDown bool
	Drag      *LootDrag
	// Arena: where the game is drawn (panel px), set by the layout.
	Arena [4]float64
	// Results.
	Res     arcade.Result
	Out     arcade.Outcome
	XP      int
	XPNote  string // where the XP came from when the daily cap was reached (audit 2026-12-14 P2)
	Unlocks []string
	Copied  bool
	Saved   string
	Notice  string
	// Now: the clock for the landing page (set by the overlay).
	Now time.Time
}

// LootDrag: an item being dragged in Loot Goblin.
type LootDrag struct {
	From   string // "offer" or "bag"
	Idx    int
	Rot    bool    // rotated from how it lies
	DX, DY float64 // grab offset inside the item (px)
	SX, SY float64 // where the press started (a click, not a drag, picks it up)
	Held   bool    // picked up by a click: the next click places it
}

// lootPassRect: an offer slot's "Pass" button (it must not start a drag).
func lootPassRect(r [4]float64) [4]float64 {
	return [4]float64{r[0] + r[2] - 46, r[1] + r[3] - 26, 46, 26}
}

func inRect(px, py float64, r [4]float64) bool {
	return px >= r[0] && py >= r[1] && px < r[0]+r[2] && py < r[1]+r[3]
}

// ArcadeEffect: what the overlay must do after a command.
type ArcadeEffect struct {
	TakeKeys  bool // the run needs the keyboard (the player chose to play)
	GiveBack  bool // hand the keyboard back (left a run)
	Finished  bool // record the run (Res) and award XP
	CopyText  string
	SaveImage bool
	Timer     bool // the frame clock should run
	Exit      bool // Back to Azeroth: the game's briefing
	Save      bool // the records changed (Adventure loot, gear): save them
	// Page: show the Side Quests page (a set of games was picked, e.g. "All
	// Side Quests ›" from the Tavern tab: audit v0.86 P0-3).
	Page bool
}

// Running: a run is on screen and its clock moves.
func (s *ArcadeState) Running() bool {
	return s != nil && s.Screen == "play" && !s.Paused
}

func (s *ArcadeState) norm() {
	if s.Rec == nil {
		s.Rec = arcade.NewRecords()
	}
}

// Start begins a run: the day's challenge or practice.
func (s *ArcadeState) Start(g arcade.GameID, daily bool, now time.Time) ArcadeEffect {
	return s.StartFlight(g, daily, 0, now)
}

// StartFlight: Start, with a flight length for Flight Path Trivia
// (seconds; 0 = the daily flight's).
func (s *ArcadeState) StartFlight(g arcade.GameID, daily bool, length float64, now time.Time) ArcadeEffect {
	s.norm()
	if (g == arcade.NPC || g == arcade.Flight) && !arcade.Playable(g) {
		s.Notice = "Its questions are still being checked"
		return ArcadeEffect{}
	}
	day := arcade.Day(now)
	if daily && (g == arcade.NPC || g == arcade.Flight) && s.Rec.Rec(g).DailyLast == day {
		s.Notice = "You've played today's " + arcade.InfoOf(g).Name + ". Practice is open, and a new one comes at midnight UTC."
		return ArcadeEffect{}
	}
	seed := arcade.Seed(g, day)
	if !daily {
		seed = uint64(now.UnixNano())
	}
	*s = ArcadeState{Rec: s.Rec, Theme: s.Theme, FromTab: s.FromTab, Screen: "play", Game: g, Daily: daily, Ready: 1.6, Now: now,
		RunID: fmt.Sprintf("arcade:%s:%d", g, now.UnixNano())}
	switch g {
	case arcade.Fire:
		s.Fire = arcade.NewRaid(seed, daily, 0, 1)
		s.Fire.SetInput(arcade.FireInput{})
		s.Ready = 0 // the raid warning is the countdown
	case arcade.Aim:
		s.Aim = arcade.NewAim(seed)
	case arcade.Loot:
		s.Loot = arcade.NewLoot(seed)
	default:
		if daily || length <= 0 {
			length = arcade.DailyFlight
		}
		s.Trivia = arcade.NewTriviaAvoiding(g, seed, daily, length, s.Rec.Asked[g])
		s.Ready = 0
		if s.Trivia.Quiz {
			s.Ready = 1.6
		}
	}
	return ArcadeEffect{TakeKeys: true, Timer: true}
}

// Advance moves the run on by dt seconds of real time; it returns an
// Effect with Finished set when the run just ended.
func (s *ArcadeState) Advance(dt float64) ArcadeEffect {
	if !s.Running() {
		return ArcadeEffect{}
	}
	if dt > 0.25 { // a stall (window dragged, PC busy) isn't play time
		dt = 0.25
	}
	if s.Ready > 0 {
		s.Ready -= dt
		if s.Ready > 0 {
			return ArcadeEffect{Timer: true}
		}
		dt = -s.Ready
		s.Ready = 0
	}
	s.acc += dt
	save := false
	for s.acc >= arcade.Tick {
		s.acc -= arcade.Tick
		s.feed()
		switch {
		case s.Fire != nil:
			s.Fire.Step()
		case s.Aim != nil:
			s.Aim.Step()
		case s.Loot != nil:
			s.Loot.Step()
		case s.Trivia != nil:
			s.Trivia.Step()
		}
		if f := s.Fire; f != nil && f.CampWait {
			// The Adventure camp: a safe screen, no clock, saved.
			f.Saved = false
			s.Screen, s.Keys, s.Act, s.Attack, s.MouseDown = "camp", 0, false, false, false
			return ArcadeEffect{Save: true, GiveBack: true}
		}
		if f := s.Fire; f != nil && f.Saved {
			f.Saved, save = false, true // loot or a level: saved straight away
		}
		if s.over() {
			e := s.finish()
			e.Save = true
			return e
		}
	}
	return ArcadeEffect{Timer: true, Save: save}
}

// feed: Don't Stand in the Fire reads the held keys or the pointer.
func (s *ArcadeState) feed() {
	if s.Fire == nil {
		return
	}
	in := arcade.FireInput{Dir: s.Keys, Act: s.Act, Attack: s.Attack}
	if s.Rec.Mouse && s.MouseDown && s.Keys == 0 {
		if x, y, ok := s.arenaPoint(s.MX, s.MY); ok {
			in = arcade.FireInput{Mouse: true, MX: x, MY: y, Act: s.Act, Attack: s.Attack}
		}
	}
	s.Fire.SetInput(in)
}

func (s *ArcadeState) over() bool {
	switch {
	case s.Fire != nil:
		return s.Fire.Dead
	case s.Aim != nil:
		return s.Aim.Done()
	case s.Loot != nil:
		return s.Loot.Done()
	case s.Trivia != nil && s.Trivia.Quiz:
		return s.Trivia.Finished() // landed
	}
	// Clue trivia ends on "See your score", so the last answer can be read.
	return false
}

func (s *ArcadeState) finish() ArcadeEffect {
	var r arcade.Result
	switch {
	case s.Fire != nil:
		r = s.Fire.Result()
	case s.Aim != nil:
		r = s.Aim.Result()
	case s.Loot != nil:
		r = s.Loot.Result()
	case s.Trivia != nil:
		r = s.Trivia.Result()
	}
	r.Daily = s.Daily
	r.Theme = s.Theme
	s.Res = r
	if s.Fire != nil && s.Fire.Hero != nil {
		s.Fire.Hero.Wipes++ // back to the checkpoint next time
	}
	if s.Fire != nil {
		s.Death = arcade.DeathLines[(s.Fire.Seed+uint64(s.Fire.Tick))%uint64(len(arcade.DeathLines))]
	}
	s.Screen, s.Drag = "result", nil
	return ArcadeEffect{Finished: true, GiveBack: true}
}

// arenaPoint: a panel point in the arena's 0..1 square.
func (s *ArcadeState) arenaPoint(px, py float64) (float64, float64, bool) {
	a := s.Arena
	if a[2] <= 0 || a[3] <= 0 {
		return 0, 0, false
	}
	x, y := (px-a[0])/a[2], (py-a[1])/a[3]
	return x, y, x >= 0 && y >= 0 && x <= 1 && y <= 1
}

// Do runs a command from a click.
func (s *ArcadeState) Do(cmd string, now time.Time) ArcadeEffect {
	s.norm()
	s.Notice = ""
	verb, arg, _ := strings.Cut(cmd, ":")
	switch verb {
	case "modes": // a game card's mode picker, open or closed
		if s.ModeFor == arcade.GameID(arg) {
			s.ModeFor = ""
		} else {
			s.ModeFor = arcade.GameID(arg)
		}
		return ArcadeEffect{}
	case "modesclose":
		s.ModeFor = ""
		return ArcadeEffect{}
	case "modesnone": // a click on the picker's own panel
		return ArcadeEffect{}
	case "mode": // a mode chosen (or Quick Play): remembered, then played
		_, rest, _ := strings.Cut(arg, ":")
		g, _, _ := strings.Cut(rest, ":")
		if s.Rec.LastMode == nil {
			s.Rec.LastMode = map[arcade.GameID]string{}
		}
		s.Rec.LastMode[arcade.GameID(g)] = arg
		s.ModeFor = ""
		e := s.Do(arg, now)
		e.Save = true
		return e
	case "daily":
		return s.Start(arcade.GameID(arg), true, now)
	case "adventure": // Endless Adventure from the checkpoint
		h := s.Rec.Adventurer(now)
		*s = ArcadeState{Rec: s.Rec, Theme: s.Theme, FromTab: s.FromTab, Screen: "play", Game: arcade.Fire, Now: now,
			RunID: fmt.Sprintf("arcade:fire:adventure:%d", now.UnixNano())}
		s.Fire = arcade.NewAdventure(h, arcade.Day(now))
		s.Fire.SetInput(arcade.FireInput{})
		return ArcadeEffect{TakeKeys: true, Timer: true, Save: true}
	case "hero": // the character screen (never mid-fight)
		if s.Screen == "play" {
			return ArcadeEffect{}
		}
		if s.Screen != "hero" {
			s.HeroBack = s.Screen
		}
		s.Rec.Adventurer(now)
		s.Screen = "hero"
		return ArcadeEffect{Save: true}
	case "heroback":
		s.Screen = s.HeroBack
		if s.Screen == "" || s.Screen == "hero" {
			s.Screen = "home"
		}
		if h := s.Rec.Hero; h != nil {
			h.SeenAll()
		}
		return ArcadeEffect{Save: true}
	case "camp":
		if s.Fire != nil && s.Fire.CampWait {
			if h := s.Rec.Hero; h != nil {
				h.SeenAll()
			}
			s.Screen = "camp"
		}
		return ArcadeEffect{Save: true}
	case "continue": // leave the camp for the next tier
		if s.Fire == nil || !s.Fire.CampWait {
			return ArcadeEffect{}
		}
		if h := s.Rec.Hero; h != nil {
			h.SeenAll()
		}
		s.Fire.Continue()
		s.Screen, s.Paused = "play", false
		return ArcadeEffect{TakeKeys: true, Timer: true, Save: true}
	case "equip", "fav", "salvage", "upgrade", "quickequip", "tips":
		h := s.Rec.Hero
		if h == nil {
			return ArcadeEffect{}
		}
		switch verb {
		case "equip":
			h.EquipItem(arg)
		case "fav":
			h.Favorite(arg)
		case "salvage":
			h.Salvage(arg)
		case "upgrade":
			h.Choose(arg)
		case "quickequip":
			h.QuickEquip()
		case "tips":
			h.NoTips = !h.NoTips
		}
		return ArcadeEffect{Save: true}
	case "raidpick": // the Practice Arena's encounter list
		t, e := s.Rec.RaidReached()
		_ = e
		*s = ArcadeState{Rec: s.Rec, Theme: s.Theme, FromTab: s.FromTab, Screen: "raidpick", Game: arcade.Fire, PickTier: t, Now: now}
	case "picktier":
		var d int
		fmt.Sscan(arg, &d)
		t, _ := s.Rec.RaidReached()
		s.PickTier = max(1, min(t, s.PickTier+d))
	case "raid": // practice one encounter at a tier
		var enc, tier int
		fmt.Sscanf(arg, "%d:%d", &enc, &tier)
		if enc < 1 || enc > arcade.RaidEncounters || !s.Rec.RaidUnlocked(enc, tier) {
			return ArcadeEffect{}
		}
		*s = ArcadeState{Rec: s.Rec, Theme: s.Theme, FromTab: s.FromTab, Screen: "play", Game: arcade.Fire, PickTier: tier, Now: now,
			RunID: fmt.Sprintf("arcade:fire:practice:%d", now.UnixNano())}
		s.Fire = arcade.NewRaid(uint64(now.UnixNano()), false, enc, tier)
		s.Fire.SetInput(arcade.FireInput{})
		return ArcadeEffect{TakeKeys: true, Timer: true}
	case "practice":
		g, l, _ := strings.Cut(arg, ":")
		if arcade.GameID(g) == arcade.Fire {
			return s.Do("raidpick", now)
		}
		var length float64
		fmt.Sscan(l, &length)
		return s.StartFlight(arcade.GameID(g), false, length, now)
	case "again":
		if f := s.Fire; f != nil && f.Practice > 0 {
			return s.Do(fmt.Sprintf("raid:%d:%d", f.Practice, f.Tier), now)
		}
		length := 0.0
		if s.Trivia != nil {
			length = s.Trivia.Length
		}
		return s.StartFlight(s.Game, s.Daily && s.Game != arcade.NPC && s.Game != arcade.Flight, length, now)
	case "pause":
		if s.Screen == "play" {
			s.Paused = !s.Paused
			s.MouseDown, s.Keys, s.Drag = false, 0, nil
			return ArcadeEffect{Timer: !s.Paused, TakeKeys: !s.Paused}
		}
	case "quit", "home":
		// Leaving a run: nothing recorded, nothing paid.
		*s = ArcadeState{Rec: s.Rec, Theme: s.Theme, FromTab: s.FromTab, Now: now}
		return ArcadeEffect{GiveBack: true, Save: true}
	case "theme":
		*s = ArcadeState{Rec: s.Rec, Theme: arcade.ThemeByID(arg).ID, Now: now}
		return ArcadeEffect{Page: true}
	case "exit":
		*s = ArcadeState{Rec: s.Rec, Theme: s.Theme, Now: now}
		return ArcadeEffect{Exit: true, GiveBack: true}
	case "mouse":
		s.Rec.Mouse = !s.Rec.Mouse
	case "reveal":
		if s.Trivia != nil {
			s.Trivia.RevealClue()
		}
	case "pick":
		if s.Trivia != nil && s.Ready <= 0 {
			var i int
			fmt.Sscan(arg, &i)
			s.Trivia.Choose(i)
		}
	case "giveup":
		if s.Trivia != nil {
			s.Trivia.GiveUp()
		}
	case "next":
		if s.Trivia != nil {
			if s.Trivia.Finished() {
				return s.finish()
			}
			s.Trivia.Next()
		}
	case "skip":
		if s.Loot != nil {
			var i int
			fmt.Sscan(arg, &i)
			s.Loot.Skip(i)
		}
	case "copy":
		s.Copied = true
		return ArcadeEffect{CopyText: ArcadeShareText(s.Res, s.Out)}
	case "card":
		return ArcadeEffect{SaveImage: true}
	}
	return ArcadeEffect{Timer: s.Running()}
}

// Key handles a key press or release while a run is on screen. It
// returns whether the Arcade used it.
func (s *ArcadeState) Key(vk uint32, down bool) bool {
	if s == nil || s.Screen != "play" {
		return false
	}
	var bit uint8
	switch vk {
	case 'W', 0x26:
		bit = arcade.DirUp
	case 'S', 0x28:
		bit = arcade.DirDown
	case 'A', 0x25:
		bit = arcade.DirLeft
	case 'D', 0x27:
		bit = arcade.DirRight
	case 'R':
		if down && s.Loot != nil {
			s.rotate()
		}
		return s.Loot != nil
	case '1', '2', '3', '4', 0x61, 0x62, 0x63, 0x64: // a choice (number row or keypad)
		if down && s.Trivia != nil && s.Ready <= 0 {
			n := int(vk - '1')
			if vk >= 0x61 {
				n = int(vk - 0x61)
			}
			s.Trivia.Choose(n)
		}
		return s.Trivia != nil
	case 0x20: // Space held: attack the boss (founder, 2026-12-14)
		if s.Fire == nil {
			return false
		}
		s.Attack = down
		s.feed()
		return true
	case 0x10, 0xA0, 0xA1: // Shift: Blink / Shadowstep (Adventure)
		if s.Fire == nil || s.Fire.Hero == nil {
			return false
		}
		s.Act = down
		s.feed()
		return true
	case 0x0D: // Enter: the next question
		if down && s.Trivia != nil {
			if cur := s.Trivia.Cur; cur < len(s.Trivia.Done) && s.Trivia.Done[cur] {
				s.Do("next", s.Now)
			}
		}
		return s.Trivia != nil
	}
	if bit == 0 || s.Fire == nil {
		return false
	}
	if down {
		s.Keys |= bit
	} else {
		s.Keys &^= bit
	}
	return true
}

// Pointer: the mouse moved, went down or up (panel px). Clicks on the
// arena go to the game (Skill Issue shots, Loot Goblin drags, steering).
func (s *ArcadeState) Pointer(px, py float64, event string) bool {
	if s == nil || s.Screen != "play" || s.Paused {
		return false
	}
	s.MX, s.MY = px, py
	switch event {
	case "down":
		s.MouseDown = true
	case "up":
		s.MouseDown = false
	}
	switch {
	case s.Aim != nil:
		if event == "down" && s.Ready <= 0 {
			if x, y, ok := s.arenaPoint(px, py); ok {
				s.Aim.Click(x, y)
				return true
			}
		}
		_, _, in := s.arenaPoint(px, py)
		return in
	case s.Loot != nil:
		return s.lootPointer(px, py, event)
	case s.Fire != nil:
		_, _, in := s.arenaPoint(px, py)
		return in && s.Rec.Mouse
	}
	return false
}

// RightClick rotates the dragged Loot Goblin item.
func (s *ArcadeState) RightClick() bool {
	if s == nil || s.Loot == nil || s.Screen != "play" {
		return false
	}
	s.rotate()
	return true
}

func (s *ArcadeState) rotate() {
	if s.Drag != nil {
		s.Drag.Rot = !s.Drag.Rot
		return
	}
	// Not dragging: turn the bag item under the pointer in place.
	g := LootGeomFor(s.Arena)
	if cx, cy, ok := g.Cell(s.MX, s.MY); ok {
		if j := s.Loot.At(cx, cy); j >= 0 {
			p := s.Loot.Bag[j]
			s.Loot.Move(j, p.CX, p.CY, true)
		}
	}
}

func (s *ArcadeState) lootPointer(px, py float64, event string) bool {
	g := LootGeomFor(s.Arena)
	l := s.Loot
	switch event {
	case "down":
		if s.Ready > 0 {
			return true
		}
		if d := s.Drag; d != nil && d.Held {
			// Click to place what you picked up (QA 2026-12-13: click,
			// then click a cell, has to work as well as dragging).
			s.lootPlace(d, px, py)
			return true
		}
		for i, r := range g.Offers {
			if l.Offers[i] != nil && inRect(px, py, r) {
				if inRect(px, py, lootPassRect(r)) {
					s.Loot.Skip(i) // "Pass" (it used to start a drag instead)
					s.Notice = ""
					return true
				}
				// Grab it at its centre (offers are drawn smaller).
				it := l.Offers[i]
				s.Drag = &LootDrag{From: "offer", Idx: i, DX: float64(it.W) * g.C / 2, DY: float64(it.H) * g.C / 2, SX: px, SY: py}
				return true
			}
		}
		if cx, cy, ok := g.Cell(px, py); ok {
			if j := l.At(cx, cy); j >= 0 {
				p := l.Bag[j]
				s.Drag = &LootDrag{From: "bag", Idx: j, DX: px - (g.Bag[0] + float64(p.CX)*g.C), DY: py - (g.Bag[1] + float64(p.CY)*g.C), SX: px, SY: py}
				return true
			}
		}
		return false
	case "up":
		d := s.Drag
		if d == nil {
			return false
		}
		if d.Held {
			return true // placed (or not) on the press
		}
		if math.Hypot(px-d.SX, py-d.SY) < 8 {
			// A click, not a drag: hold it until the next click.
			d.Held = true
			s.Notice = "Click a spot in the bag to place it (right-click or R turns it)"
			return true
		}
		s.lootPlace(d, px, py)
		return true
	}
	return s.Drag != nil
}

// lootPlace drops the item in hand at a point: into the bag (snapping to
// the nearest spot it fits, within a cell), into the throw-away strip, or
// back where it came from.
func (s *ArcadeState) lootPlace(d *LootDrag, px, py float64) {
	g := LootGeomFor(s.Arena)
	l := s.Loot
	s.Drag = nil
	if d.From == "bag" && g.InTrash(px, py) {
		l.Drop(d.Idx)
		s.Notice = ""
		return
	}
	var it arcade.Item
	skip := -1
	if d.From == "offer" {
		it = *l.Offers[d.Idx]
	} else {
		it, skip = l.Bag[d.Idx].Item, d.Idx
	}
	if d.Rot {
		it.W, it.H = it.H, it.W
	}
	cx, cy, ok := lootSnap(l, it, skip, px-d.DX, py-d.DY, g)
	if !ok {
		if inRect(px, py, g.Bag) {
			s.Notice = "It doesn't fit there. Move or throw something out, or turn it (R)"
		}
		return
	}
	if d.From == "offer" {
		l.Take(d.Idx, cx, cy, d.Rot)
	} else {
		l.Move(d.Idx, cx, cy, d.Rot)
	}
	s.Notice = ""
}

// lootSnap: the cell for an item whose top-left is at (x0, y0): the
// nearest cell, or the closest one within a cell where it fits.
func lootSnap(l *arcade.LootRun, it arcade.Item, skip int, x0, y0 float64, g LootGeom) (int, int, bool) {
	fx, fy := (x0-g.Bag[0])/g.C, (y0-g.Bag[1])/g.C
	if fx < -1 || fy < -1 || fx > float64(arcade.BagW) || fy > float64(arcade.BagH) {
		return 0, 0, false
	}
	best, bx, by := math.MaxFloat64, 0, 0
	for cy := int(math.Floor(fy)) - 1; cy <= int(math.Ceil(fy))+1; cy++ {
		for cx := int(math.Floor(fx)) - 1; cx <= int(math.Ceil(fx))+1; cx++ {
			dd := math.Hypot(float64(cx)-fx, float64(cy)-fy)
			if dd <= 1.25 && dd < best && l.Fits(it.W, it.H, cx, cy, skip) {
				best, bx, by = dd, cx, cy
			}
		}
	}
	return bx, by, best < math.MaxFloat64
}

// LootGeom: Loot Goblin's board inside the arena.
type LootGeom struct {
	C      float64    // bag cell size
	Bag    [4]float64 // x, y, w, h
	Offers [arcade.LootOffers][4]float64
	OC     float64 // cell size inside an offer slot
	Trash  [4]float64
}

// LootGeomFor lays out the board in an arena rectangle.
func LootGeomFor(a [4]float64) LootGeom {
	var g LootGeom
	c := a[2] / arcade.BagW
	if h := a[3] / 8.9; h < c {
		c = h
	}
	g.C = c
	bw, bh := c*arcade.BagW, c*arcade.BagH
	x0 := a[0] + (a[2]-bw)/2
	g.Bag = [4]float64{x0, a[1], bw, bh}
	y := a[1] + bh + c*0.35
	sw := bw / arcade.LootOffers
	g.OC = (sw - 12) / 3
	for i := range g.Offers {
		g.Offers[i] = [4]float64{x0 + float64(i)*sw + 4, y, sw - 8, g.OC*3 + 30}
	}
	y += g.OC*3 + 30 + c*0.25
	g.Trash = [4]float64{x0, y, bw, c * 0.8}
	return g
}

// Cell: the bag cell under a point.
func (g LootGeom) Cell(px, py float64) (int, int, bool) {
	if px < g.Bag[0] || py < g.Bag[1] || px >= g.Bag[0]+g.Bag[2] || py >= g.Bag[1]+g.Bag[3] {
		return 0, 0, false
	}
	return int((px - g.Bag[0]) / g.C), int((py - g.Bag[1]) / g.C), true
}

// InTrash: whether a point is over the throw-away strip.
func (g LootGeom) InTrash(px, py float64) bool {
	t := g.Trash
	return px >= t[0] && py >= t[1] && px < t[0]+t[2] && py < t[1]+t[3]
}

// ArcadeShareText: the result to paste anywhere (handoff §13), with the game's
// line. Ranks only when real ones exist (none yet: local first).
func ArcadeShareText(r arcade.Result, o arcade.Outcome) string {
	score := arcade.Pretty(r.Game, r.Score)
	var line string
	switch r.Game {
	case arcade.Fire:
		tier, enc := arcade.RaidScore(r.Score)
		line = fmt.Sprintf("I reached raid tier %d (%s), encounter %d of 20, in Don't Stand in the Fire. My healer is officially unemployed.", tier, arcade.TierName(tier), enc)
	case arcade.Aim:
		line = fmt.Sprintf("I scored %s in Skill Issue (%.0f%% accuracy). Turns out it wasn't my mouse.", score, r.Accuracy)
	case arcade.Loot:
		line = fmt.Sprintf("I stuffed %s into my bags in Loot Goblin. My bags are full and my priorities are questionable.", score)
	case arcade.NPC:
		line = fmt.Sprintf("I named %d of 5 NPCs (%s) in Name That NPC. Apparently, those 10,000 hours in Azeroth paid off.", r.Correct, score)
	case arcade.Flight:
		line = fmt.Sprintf("I got %d right (%s) in Loremaster Trivia before my flight landed. Think you know Azeroth? Prove it.", r.Correct, score)
	}
	if r.Daily {
		line += " (today's challenge)"
	}
	return line + " Beat my score at AFKed.ai"
}
