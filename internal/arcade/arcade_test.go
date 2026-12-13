package arcade

import (
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestFireFairAndDeterministic (handoff §3, §9): every hazard warns for at
// least 0.6 s before it can hurt; a seed always produces the same fight;
// a logged run replays to the same score; difficulty keeps rising.
func TestFireFairAndDeterministic(t *testing.T) {
	f := NewFire(42)
	dirs := []uint8{DirLeft, DirUp, DirRight, DirDown, DirLeft | DirUp}
	for f.Tick < 60*200 && !f.Dead {
		if f.Tick%45 == 0 {
			f.SetInput(FireInput{Dir: dirs[(f.Tick/45)%len(dirs)]})
		}
		f.Step()
		for _, h := range f.Hazards {
			if h.Warn < 0.6 {
				t.Fatalf("%s warned only %.2fs", h.Kind, h.Warn)
			}
		}
	}
	if !f.Dead {
		t.Fatal("a wandering player survived 200 s: the fight never gets hard")
	}
	if got := ReplayFire(42, f.Log, f.Tick+10); got != f.Score() {
		t.Fatalf("replay %d, run %d", got, f.Score())
	}
	g := NewFire(42)
	for g.Tick < 600 {
		g.Step()
	}
	h := NewFire(42)
	for h.Tick < 600 {
		h.Step()
	}
	if len(g.Hazards) != len(h.Hazards) || g.Hazards[0].X != h.Hazards[0].X {
		t.Fatal("same seed, different hazards")
	}
	if fireInterval(120) >= fireInterval(91) || fireInterval(91) >= fireInterval(10) {
		t.Fatal("difficulty must keep scaling past 90 s")
	}
	if FireStage(14) != 0 || FireStage(20) != 1 || FireStage(45) != 2 || FireStage(75) != 3 || FireStage(95) != 4 {
		t.Fatal("stage boundaries")
	}
}

// TestFireDodgeable: a simple dodging bot (step away from what's about to
// burn) lives longer than one that stands still: the game rewards play.
func TestFireDodgeable(t *testing.T) {
	still, dodge := 0, 0
	for seed := uint64(1); seed <= 20; seed++ {
		a := NewFire(seed)
		for !a.Dead && a.Tick < 60*180 {
			a.Step()
		}
		still += a.Score()
		b := NewFire(seed)
		for !b.Dead && b.Tick < 60*180 {
			b.SetInput(FireInput{Mouse: true, MX: safest(b), MY: safestY})
			b.Step()
		}
		dodge += b.Score()
	}
	if dodge*2 <= still*3 {
		t.Fatalf("dodging (%d ms total) isn't much better than standing still (%d)", dodge, still)
	}
}

var safestY float64

// safest: the grid point with the fewest hazards soon, near the player.
func safest(f *FireRun) float64 {
	best, bx, by := math.MaxFloat64, f.X, f.Y
	for gx := 0.05; gx < 1; gx += 0.1 {
		for gy := 0.05; gy < 1; gy += 0.1 {
			danger := 0.0
			probe := &FireRun{X: gx, Y: gy}
			for _, h := range f.Hazards {
				for _, dt := range []float64{0, 0.3, 0.6} {
					tt := f.T() + dt
					if h.Phase(tt) == 2 && probe.hits(h, tt) {
						danger += 10
					}
				}
			}
			danger += math.Hypot(gx-f.X, gy-f.Y) * 2
			if danger < best {
				best, bx, by = danger, gx, gy
			}
		}
	}
	safestY = by
	return bx
}

// TestAimScoring (handoff §4): 100 a hit, a capped streak bonus, −25 a
// missed click, never below zero; the same seed gives the same targets.
func TestAimScoring(t *testing.T) {
	a := NewAim(7)
	a.Click(0.0001, 0.0001) // nothing there yet
	if a.Score != 0 || a.Misses() != 1 {
		t.Fatalf("score %d after a miss at 0: never below zero", a.Score)
	}
	hits := 0
	for !a.Done() {
		a.Step()
		if len(a.Targets) > 0 && a.Tick%20 == 0 {
			g := a.Targets[0]
			x, y := g.At(a.T())
			if a.Click(x, y) {
				hits++
			}
		}
	}
	if a.Hits != hits || a.Hits < 20 {
		t.Fatalf("hits %d (bot %d)", a.Hits, hits)
	}
	want := 0
	for i := 0; i < hits; i++ {
		want += AimHit + min(i*AimBonusStep, AimBonusCap)
	}
	if a.Expired == 0 && a.Score != max(want-AimMissClick, 0) && a.Score != want {
		t.Fatalf("score %d, want about %d", a.Score, want)
	}
	if ReplayAim(7, a.Log) != a.Score {
		t.Fatal("replay differs")
	}
	if aimTarget(7, 3, 12).X != aimTarget(7, 3, 12).X || aimTarget(7, 30, 25).R >= aimTarget(7, 1, 1).R {
		t.Fatal("targets: same seed same place; later smaller")
	}
	r := a.Result()
	if r.Accuracy <= 0 || r.ReactAvg <= 0 || r.ReactBest > r.ReactAvg {
		t.Fatalf("stats: %+v", r)
	}
}

// TestLootBag (handoff §5): items fit only on free cells, rotate, can be
// dropped for better loot; the score is what's in the bag; a decent
// greedy player lands mid-tier, not at the top.
func TestLootBag(t *testing.T) {
	l := NewLoot(99)
	it := *l.Offers[0]
	if !l.Take(0, 0, 0, false) {
		t.Fatal("first item didn't fit an empty bag")
	}
	if l.Fits(it.W, it.H, 0, 0, -1) {
		t.Fatal("two items in one place")
	}
	if l.Value() != it.Value {
		t.Fatal("value")
	}
	if !l.Drop(0) || l.Value() != 0 {
		t.Fatal("drop")
	}
	// Greedy bot over many seeds: take the densest offer that fits.
	total := 0
	for seed := uint64(1); seed <= 30; seed++ {
		g := NewLoot(seed)
		for !g.Done() {
			if g.Tick%45 == 0 {
				greedy(g)
			}
			g.Step()
		}
		if ReplayLoot(seed, g.Log) != g.Value() {
			t.Fatal("replay differs")
		}
		total += g.Value()
	}
	avg := total / 30
	if tier := LootTier(avg); tier < 1 || tier > 3 {
		t.Fatalf("a greedy bot averages %d gold (tier %d): tiers need tuning", avg, tier)
	}
}

func greedy(g *LootRun) {
	bi, bd := -1, 0.0
	for i, it := range g.Offers {
		d := float64(it.Value) / float64(it.W*it.H)
		if d > bd {
			bi, bd = i, d
		}
	}
	it := g.Offers[bi]
	for _, rot := range []bool{false, true} {
		w, h := dims(*it, rot)
		for y := 0; y < BagH; y++ {
			for x := 0; x < BagW; x++ {
				if g.Fits(w, h, x, y, -1) {
					g.Take(bi, x, y, rot)
					return
				}
			}
		}
	}
	// Full: swap out the least dense item if this one is denser.
	wi, wd := -1, math.MaxFloat64
	for j, p := range g.Bag {
		if d := float64(p.Value) / float64(p.W*p.H); d < wd {
			wi, wd = j, d
		}
	}
	if wi >= 0 && wd < bd {
		g.Drop(wi)
	} else {
		g.Skip(bi)
	}
}

func testBank(g GameID, n, verified int) *Bank {
	b := &Bank{Game: g, Edition: "Test", Kind: "thing"}
	for i := 0; i < n; i++ {
		st := "draft"
		if i < verified {
			st = "verified"
		}
		b.Questions = append(b.Questions, Question{ID: string(rune('a' + i)), Answer: "Answer " + string(rune('A'+i)), Category: "boss", Difficulty: "Veteran",
			Clues: []string{"one", "two", "three"}, Version: "test", Source: "test", Status: st})
	}
	return b
}

func pickAnswer(r *TriviaRun) int {
	for i, o := range r.Opts[r.Cur] {
		if o == r.Qs[r.Cur].Answer {
			return i
		}
	}
	return -1
}

// TestTriviaVerifiedOnly (handoff §6; founder, 2026-12-13: multiple choice,
// really hard): only verified questions are played; four choices, the
// wrong ones the same kind as the answer; 100/75/50/0; one daily answer.
func TestTriviaVerifiedOnly(t *testing.T) {
	old := BankOf(NPC)
	defer func() { banks[NPC] = old }()
	SetBank(testBank(NPC, 8, 4))
	if Playable(NPC) {
		t.Fatal("4 verified questions can't make a 5-question run")
	}
	b := testBank(NPC, 10, 6)
	b.Questions[9].Category = "vendor" // never offered against a boss while bosses remain
	SetBank(b)
	r := NewTrivia(NPC, 1, true)
	for i, q := range r.Qs {
		if q.Status != "verified" {
			t.Fatalf("draft %s played", q.ID)
		}
		if len(r.Opts[i]) != TriviaChoices {
			t.Fatalf("%d choices", len(r.Opts[i]))
		}
		for _, o := range r.Opts[i] {
			if o == "Answer J" {
				t.Fatal("a vendor offered as a boss")
			}
		}
	}
	// 1st clue right, 2nd clue right, 3rd clue right, wrong, give up.
	r.Choose(pickAnswer(r))
	r.Next()
	r.RevealClue()
	r.Choose(pickAnswer(r))
	r.Next()
	r.RevealClue()
	r.RevealClue()
	r.Choose(pickAnswer(r))
	r.Next()
	r.Choose((pickAnswer(r) + 1) % TriviaChoices)
	if !r.Done[3] {
		t.Fatal("daily: one answer per mystery")
	}
	r.Next()
	r.GiveUp()
	if !r.Finished() || r.Score != 225 {
		t.Fatalf("score %d, want 225", r.Score)
	}
	res := r.Result()
	if res.Correct != 3 || res.FirstClue != 1 || len(res.Identified) != 3 {
		t.Fatalf("%+v", res)
	}
	// Practice: a wrong pick, then the right one, scores nothing but ends it.
	p := NewTrivia(NPC, 2, false)
	p.Choose((pickAnswer(p) + 1) % TriviaChoices)
	if p.Done[0] {
		t.Fatal("practice: a wrong pick ended the mystery")
	}
	p.Choose(pickAnswer(p))
	if !p.Done[0] || p.Score != 0 {
		t.Fatalf("practice after a miss: %d", p.Score)
	}
}

// TestQuizFlight (founder, 2026-12-13: "trivia for you to do when you are
// on a flight path"): questions keep coming until the flight lands; each
// has its own clock; faster right answers score more; a slow one is
// wrong; the wrong choices are the hand-picked ones.
func TestQuizFlight(t *testing.T) {
	old := BankOf(Flight)
	defer func() { banks[Flight] = old }()
	b := &Bank{Game: Flight, Edition: "Test", Kind: "question", Mode: "quiz"}
	for i := 0; i < 40; i++ {
		b.Questions = append(b.Questions, Question{ID: string(rune('A' + i)), Prompt: "Q?", Answer: "right", Options: []string{"w1", "w2", "w3"},
			Version: "t", Source: "t", Status: "verified", VerifiedBy: "t", VerifiedOn: "t"})
	}
	SetBank(b)
	if !Playable(Flight) {
		t.Fatal("not playable")
	}
	q := NewQuiz(Flight, 9, false, 60)
	q.Choose(pickAnswer(q)) // instantly: the full speed bonus
	if q.Score != 100+int(QuizPerQuestion*5) {
		t.Fatalf("fast answer %d", q.Score)
	}
	for !q.Finished() && q.Cur == 0 {
		q.Step()
	}
	// Let the second question run out.
	for q.Cur == 1 && !q.Finished() {
		q.Step()
	}
	if q.Right[1] || !q.Done[1] {
		t.Fatal("a question that ran out counts as wrong")
	}
	for !q.Finished() {
		if !q.Done[q.Cur] && q.QLeft() < QuizPerQuestion-2 {
			q.Choose(pickAnswer(q))
		}
		q.Step()
	}
	res := q.Result()
	if res.Seconds > 60.01 || res.Correct < 10 || !res.Completed {
		t.Fatalf("a 60 s flight: %+v", res)
	}
	for _, o := range q.Opts[0] {
		if o != "right" && o != "w1" && o != "w2" && o != "w3" {
			t.Fatalf("unexpected choice %q", o)
		}
	}
}

// TestShippedBanksAreDrafts: every shipped question is complete for its
// mode; none is verified until a person verifies it.
func TestShippedBanksAreDrafts(t *testing.T) {
	for _, g := range []GameID{Flight} {
		b := BankOf(g)
		if b == nil || len(b.Questions) < 40 {
			t.Fatalf("%s bank missing or small", g)
		}
		ids := map[string]bool{}
		for _, q := range b.Questions {
			ok := q.Version != "" && q.Source != "" && q.Answer != "" && q.Difficulty != ""
			if b.Quiz() {
				ok = ok && q.Prompt != "" && len(q.Options) == 3
			} else {
				ok = ok && len(q.Clues) == 3
			}
			if !ok {
				t.Fatalf("%s incomplete", q.ID)
			}
			if ids[q.ID] {
				t.Fatalf("%s twice", q.ID)
			}
			ids[q.ID] = true
			if q.Status == "verified" && (q.VerifiedBy == "" || q.VerifiedOn == "") {
				t.Fatalf("%s verified without a reviewer and date", q.ID)
			}
		}
		if !b.Quiz() {
			// Hard: every NPC has three wrong names of its own kind.
			for _, q := range b.Questions {
				n := 0
				for _, o := range b.Questions {
					if o.Category == q.Category && o.ID != q.ID {
						n++
					}
				}
				if n+len(q.Options) < 3 {
					t.Errorf("%s (%s): only %d others of its kind for wrong answers", q.ID, q.Category, n)
				}
			}
		}
	}
}

// TestRecordsAndSweat (handoff §10, §11): personal bests persist and only
// compare like with like; first-of-day, all four and the Sweat streak.
func TestRecordsAndSweat(t *testing.T) {
	now := time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)
	r := NewRecords()
	o := r.Record(Result{Game: Aim, Score: 3000, Completed: true}, now)
	if !o.FirstToday || o.NewBest {
		t.Fatalf("first run: %+v", o)
	}
	o = r.Record(Result{Game: Aim, Score: 3500, Completed: true}, now)
	if !o.NewBest || o.FirstToday || r.Rec(Aim).Best != 3500 {
		t.Fatalf("new best: %+v", o)
	}
	if o := r.Record(Result{Game: Aim, Score: 9999}, now); o.NewBest || r.Rec(Aim).Best != 3500 {
		t.Fatal("an unfinished run counted")
	}
	r.Record(Result{Game: Fire, Score: 1000, Completed: true}, now)
	r.Record(Result{Game: Loot, Score: 10, Completed: true, Rarities: map[string]int{}}, now)
	if o := r.Record(Result{Game: NPC, Score: 10, Completed: true}, now); !o.AllFour {
		t.Fatal("four games today")
	}
	// The Sweat: meet the day's goal three days running.
	for d := 0; d < 3; d++ {
		day := now.AddDate(0, 0, d)
		sw := SweatFor(Day(day))
		res := sweatPass(sw)
		o := r.Record(res, day)
		if !o.SweatDone || o.SweatStreak != d+1 {
			t.Fatalf("day %d (%s %s): %+v", d, sw.Game, sw.Goal, o)
		}
	}
	if r.SweatStreak(now.AddDate(0, 0, 5)) != 0 {
		t.Fatal("a missed day ends the streak")
	}
	if Day(time.Date(2026, 12, 13, 23, 30, 0, 0, time.FixedZone("CST", -6*3600))) != "2026-12-14" {
		t.Fatal("daily challenges reset at the UTC boundary")
	}
}

func sweatPass(sw Sweat) Result {
	return Result{Game: sw.Game, Daily: true, Completed: true, Score: 999999, Hits: 40, Accuracy: 100, Streak: 40,
		Rarities: map[string]int{"Legendary": 3, "Epic": 3}, Correct: 5, FirstClue: 5}
}

// TestNoRepeatedTrivia (founder, 2026-12-13: "make sure none that are
// repeating"): no question asked twice, and no fact asked twice, forwards
// or backwards ("Which dungeon holds X?" and "Which boss is in Y?" with
// the same pair).
func TestNoRepeatedTrivia(t *testing.T) {
	pats := []*regexp.Regexp{
		regexp.MustCompile(`^Which of these bosses is encountered in (.+)\?$`), regexp.MustCompile(`^In which zone is (.+) located\?$`),
		regexp.MustCompile(`^Which of these locations is found in (.+)\?$`), regexp.MustCompile(`^Which dungeon contains the encounter with (.+)\?$`),
		regexp.MustCompile(`^Which raid contains the encounter with (.+)\?$`), regexp.MustCompile(`^Which of these abilities belongs to the (.+) class in original Classic\?$`),
		regexp.MustCompile(`^Which original Classic class has the ability (.+)\?$`), regexp.MustCompile(`^Which of these items is crafted through (.+)\?$`),
		regexp.MustCompile(`^Which profession crafts (.+)\?$`), regexp.MustCompile(`^Which zone is (.+) in\?$`),
	}
	for _, g := range []GameID{Flight} {
		prompts, facts := map[string]string{}, map[string]string{}
		for _, q := range BankOf(g).Questions {
			p := Normalize(q.Prompt + strings.Join(q.Clues, " "))
			if o, ok := prompts[p]; ok {
				t.Errorf("%s repeats %s", q.ID, o)
			}
			prompts[p] = q.ID
			for _, re := range pats {
				if m := re.FindStringSubmatch(q.Prompt); m != nil {
					a, b := Normalize(m[1]), Normalize(q.Answer)
					if a > b {
						a, b = b, a
					}
					if o, ok := facts[a+"|"+b]; ok {
						t.Errorf("%s asks the same fact as %s", q.ID, o)
					}
					facts[a+"|"+b] = q.ID
				}
			}
			if Normalize(q.Answer) == "" {
				t.Errorf("%s: no answer", q.ID)
			}
			// A Name That NPC question must not repeat a "which place holds
			// this NPC" question (merged 2026-12-13).
			if strings.HasPrefix(q.Category, "NPC") {
				text := " " + Normalize(q.Prompt+" "+q.Explanation) + " "
				for _, o := range BankOf(g).Questions {
					for _, re := range pats {
						if m := re.FindStringSubmatch(o.Prompt); m != nil {
							ent, ans := Normalize(m[1]), Normalize(o.Answer)
							if (ent == Normalize(q.Answer) && strings.Contains(text, " "+ans+" ")) || (ans == Normalize(q.Answer) && strings.Contains(text, " "+ent+" ")) {
								t.Errorf("%s repeats %s", q.ID, o.ID)
							}
						}
					}
				}
			}
			seen := map[string]bool{Normalize(q.Answer): true}
			for _, o := range q.Options {
				if seen[Normalize(o)] {
					t.Errorf("%s offers %q twice", q.ID, o)
				}
				seen[Normalize(o)] = true
			}
		}
	}
}

// TestTavernQuest (The Tavern handoff §6): the Tavern's own daily, on its
// own games, with its own streak, beside The Daily Sweat.
func TestTavernQuest(t *testing.T) {
	now := time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)
	if ThemeFor("bnet-wow@forever").ID != "tavern" || ThemeFor("steam-730").ID != "" {
		t.Fatal("themes by game")
	}
	r := NewRecords()
	for d := 0; d < 3; d++ {
		day := now.AddDate(0, 0, d)
		q := SweatForTheme(Tavern, Day(day))
		if !Tavern.Has(q.Game) {
			t.Fatalf("Tavern quest on %s", q.Game)
		}
		res := sweatPass(Sweat{Game: q.Game})
		res.Theme = "tavern"
		o := r.Record(res, day)
		has := false
		for _, id := range o.Quests {
			if id == "tavern" {
				has = true
			}
		}
		if !has || r.QuestStreak("tavern", day) != d+1 {
			t.Fatalf("day %d: %+v", d, o)
		}
	}
	if r.QuestStreak("tavern", now.AddDate(0, 0, 6)) != 0 {
		t.Fatal("a missed day ends the Tavern streak")
	}
}
