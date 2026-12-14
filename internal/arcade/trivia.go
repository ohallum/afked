package arcade

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
	"unicode"
)

// Trivia: World of Warcraft trivia, multiple choice and hard (founder,
// 2026-12-13: "make the trivia multiple choice but make it really hard").
// One engine, one bank per game and edition, two modes:
//
//   - "clues" (Name That NPC, handoff §6): five mysteries, up to three
//     clues each, four names to pick from. The three wrong names are the
//     same kind of NPC (raid bosses against raid bosses), so the clues
//     have to do the work. 100 points on the first clue, 75 on the
//     second, 50 on the third, 0 when wrong.
//   - "quiz" (Flight Path Trivia; founder, 2026-12-13: "trivia for you to
//     do when you are on a flight path"): pick how long the flight is,
//     then answer as many questions as you can before you land. Each has
//     its own short clock; faster right answers score more.
//
// Only verified questions are ever played (handoff: "do not automatically
// publish unverified AI-generated questions"): drafts stay in the bank
// file for review and never reach the game.

// Difficulty tiers.
var TriviaTiers = []string{"Casual", "Adventurer", "Veteran", "Loremaster", "Chronically Online"}

// Question is one mystery or quiz question.
type Question struct {
	ID         string   `json:"id"`
	Prompt     string   `json:"prompt,omitempty"` // quiz: the question
	Answer     string   `json:"answer"`
	Options    []string `json:"options,omitempty"` // hand-picked wrong answers (quiz; optional for clues)
	Aliases    []string `json:"aliases,omitempty"`
	Clues      []string `json:"clues"` // clues mode: three, vaguest first
	Difficulty string   `json:"difficulty"`
	Category   string   `json:"category"` // clues: boss, vendor, trainer… (wrong answers come from the same)
	Version    string   `json:"version"`  // the game version the facts were checked against
	Source     string   `json:"source"`   // where a reviewer checks it
	// Explanation: why the answer is right (shown after a flight's answer).
	Explanation string `json:"explanation,omitempty"`
	Status      string `json:"status"` // "draft" or "verified"
	VerifiedBy  string `json:"verifiedBy,omitempty"`
	VerifiedOn  string `json:"verifiedOn,omitempty"`
}

// Bank is one game edition's questions.
type Bank struct {
	Game      GameID     `json:"game"`
	Edition   string     `json:"edition"` // "WoW Forever"
	Kind      string     `json:"kind"`    // what a question asks for: "NPC", "question"
	Mode      string     `json:"mode"`    // "clues" (default) or "quiz"
	Questions []Question `json:"questions"`
}

// Quiz: the bank is a timed quiz.
func (b *Bank) Quiz() bool { return b != nil && b.Mode == "quiz" }

//go:embed banks/*.json
var bankFS embed.FS

var banks = map[GameID]*Bank{}

func init() {
	files, _ := bankFS.ReadDir("banks")
	for _, f := range files {
		b, err := bankFS.ReadFile("banks/" + f.Name())
		if err != nil {
			continue
		}
		var bk Bank
		if json.Unmarshal(b, &bk) == nil && bk.Game != "" {
			banks[bk.Game] = &bk
		}
	}
}

// BankOf returns a game's bank (nil = none).
func BankOf(g GameID) *Bank { return banks[g] }

// SetBank replaces a game's bank (tests).
func SetBank(b *Bank) { banks[b.Game] = b }

// playable: a question has what its mode needs.
func (b *Bank) playable(q Question) bool {
	if q.Status != "verified" || q.Answer == "" || q.Source == "" || q.Version == "" {
		return false
	}
	if b.Quiz() {
		return q.Prompt != "" && len(q.Options) >= 3
	}
	return len(q.Clues) >= 3
}

// Verified: the questions that may be played, in ID order.
func (b *Bank) Verified() []Question {
	if b == nil {
		return nil
	}
	var out []Question
	for _, q := range b.Questions {
		if b.playable(q) {
			out = append(out, q)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Trivia constants.
const (
	TriviaPerRun  = 5   // clues mode: mysteries per run
	TriviaMax     = 500 // clues mode: the best possible score
	TriviaChoices = 4
	// Quiz mode: each question's clock, and the reveal after an answer.
	QuizPerQuestion = 12.0
	QuizReveal      = 1.2
	QuizMinVerified = 12 // a quiz needs at least this many verified questions
)

// TriviaPoints by clues used (1..3).
var TriviaPoints = []int{0, 100, 75, 50}

// Flights: quiz lengths (seconds), named like the trips they match.
var Flights = []struct {
	Name    string
	Seconds float64
}{{"Short hop", 60}, {"Cross-zone", 120}, {"Continent run", 180}}

// DailyFlight: the daily challenge's flight length.
const DailyFlight = 120.0

// Playable: the bank has enough verified questions for a run.
func Playable(g GameID) bool {
	b := BankOf(g)
	n := len(b.Verified())
	if b.Quiz() {
		return n >= QuizMinVerified
	}
	return n >= TriviaPerRun
}

// TriviaRun is one run.
type TriviaRun struct {
	Game               GameID
	Seed               uint64
	Daily              bool // one answer per question (ranked rules)
	Quiz               bool
	Tick               int
	Qs                 []Question
	Opts               [][]string // each question's choices, shuffled
	Cur                int
	Clues              []int // clues mode: clues shown per mystery (1..3)
	Right              []bool
	Done               []bool
	Wrong              [][]int // choices already tried (practice)
	Picked             []int   // the choice that ended each question (-1 none)
	Score              int
	Streak, BestStreak int
	Notice             string
	// Quiz mode.
	Length float64 // the flight, seconds
	QStart float64 // when the current question appeared
	Reveal float64 // seconds left showing the last answer
	Asked  int     // questions shown so far
	// The last answer, for its animation: when (tick) and points gained.
	AnsweredAt, Gain int
}

// SinceAnswer: seconds since the current question was answered (-1 if not).
func (t *TriviaRun) SinceAnswer() float64 {
	if t.Cur >= len(t.Done) || !t.Done[t.Cur] {
		return -1
	}
	return float64(t.Tick-t.AnsweredAt) * Tick
}

// NewTrivia starts a clues run (five mysteries) or, for a quiz bank, a
// flight of DailyFlight seconds. Use NewQuiz for another flight length.
func NewTrivia(g GameID, seed uint64, daily bool) *TriviaRun {
	return NewTriviaAvoiding(g, seed, daily, DailyFlight, nil)
}

// NewQuiz starts a flight of the given length.
func NewQuiz(g GameID, seed uint64, daily bool, length float64) *TriviaRun {
	return NewTriviaAvoiding(g, seed, daily, length, nil)
}

// NewTriviaAvoiding starts a run that, in practice, asks questions not in
// asked first (The Tavern handoff: no repeats within a session). A daily
// run is the same for everyone, so it ignores asked. Questions come in a
// random order.
func NewTriviaAvoiding(g GameID, seed uint64, daily bool, length float64, asked []string) *TriviaRun {
	b := BankOf(g)
	quiz := b.Quiz()
	if !quiz {
		length = 0
	}
	pool := b.Verified()
	r := NewRNG(seed)
	for i := len(pool) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		pool[i], pool[j] = pool[j], pool[i]
	}
	if !daily && len(asked) > 0 {
		seen := map[string]bool{}
		for _, id := range asked {
			seen[id] = true
		}
		sort.SliceStable(pool, func(i, j int) bool { return !seen[pool[i].ID] && seen[pool[j].ID] })
	}
	if !quiz && len(pool) > TriviaPerRun {
		pool = pool[:TriviaPerRun]
	}
	// The order stays random (founder, 2026-12-14: "all questions need to
	// be randomized"); it used to go easiest first, so runs began alike.
	t := &TriviaRun{Game: g, Seed: seed, Daily: daily, Quiz: quiz, Qs: pool, Length: length}
	n := len(pool)
	t.Clues, t.Right, t.Done = make([]int, n), make([]bool, n), make([]bool, n)
	t.Wrong, t.Picked = make([][]int, n), make([]int, n)
	for i, q := range pool {
		t.Clues[i], t.Picked[i] = 1, -1
		t.Opts = append(t.Opts, choices(b, q, NewRNG(seed^uint64(i+1)*0x2545F4914F6CDD1D)))
	}
	if quiz && n > 0 {
		t.Asked = 1
	}
	return t
}

func tierOf(d string) int {
	for i, t := range TriviaTiers {
		if t == d {
			return i
		}
	}
	return 2
}

// revealFor: how long an answer stays on screen in a quiz (longer when
// there's an explanation to read).
func revealFor(q Question) float64 {
	if q.Explanation != "" {
		return 3.0
	}
	return QuizReveal
}

// Shown: the IDs of the questions asked so far.
func (t *TriviaRun) Shown() []string {
	var out []string
	for i, q := range t.Qs {
		if i <= t.Cur || t.Done[i] {
			out = append(out, q.ID)
		}
	}
	return out
}

// choices: the answer and three hard wrong ones, shuffled. Hand-picked
// wrong answers first; otherwise the same kind of NPC from the whole bank
// (drafts too: a name alone publishes no unverified fact), the same
// difficulty preferred.
func choices(b *Bank, q Question, r *RNG) []string {
	wrong := append([]string{}, q.Options...)
	if len(wrong) < TriviaChoices-1 {
		var same, near []string
		for _, o := range b.Questions {
			if o.ID == q.ID || o.Answer == q.Answer {
				continue
			}
			switch {
			case o.Category == q.Category && o.Difficulty == q.Difficulty:
				same = append(same, o.Answer)
			case o.Category == q.Category:
				near = append(near, o.Answer)
			}
		}
		sort.Strings(same)
		sort.Strings(near)
		for _, pool := range [][]string{same, near} {
			for len(pool) > 0 && len(wrong) < TriviaChoices-1 {
				k := r.Intn(len(pool))
				wrong = append(wrong, pool[k])
				pool = append(pool[:k], pool[k+1:]...)
			}
		}
	}
	if len(wrong) > TriviaChoices-1 {
		wrong = wrong[:TriviaChoices-1]
	}
	out := append([]string{q.Answer}, wrong...)
	for i := len(out) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// T: seconds into the run.
func (t *TriviaRun) T() float64 { return float64(t.Tick) * Tick }

// Finished: every mystery answered (clues), or landed (quiz).
func (t *TriviaRun) Finished() bool {
	if t.Quiz {
		// At 0:00 the question on screen can still be answered (or run
		// out) and its answer shown; then the run lands (founder,
		// 2026-12-14: the 1-minute run cut off the last question).
		if len(t.Qs) == 0 {
			return true
		}
		curDone := t.Cur < len(t.Done) && t.Done[t.Cur] && t.Reveal <= 0
		return (t.T() >= t.Length && curDone) || (t.Cur >= len(t.Qs)-1 && t.Done[len(t.Qs)-1] && t.Reveal <= 0)
	}
	for _, d := range t.Done {
		if !d {
			return false
		}
	}
	return true
}

// Left: quiz seconds to landing.
func (t *TriviaRun) Left() float64 { return max(0, t.Length-t.T()) }

// QLeft: quiz seconds left on the current question.
func (t *TriviaRun) QLeft() float64 {
	return max(0, QuizPerQuestion-(t.T()-t.QStart))
}

// Step advances the clock: completion time breaks clue-mode ties; in a
// quiz, a question runs out, and an answer's reveal moves on.
func (t *TriviaRun) Step() {
	if t.Finished() {
		return
	}
	t.Tick++
	if !t.Quiz || t.Cur >= len(t.Qs) {
		return
	}
	if t.Reveal > 0 {
		t.Reveal -= Tick
		if t.Reveal <= 0 {
			t.advance()
		}
		return
	}
	if t.QLeft() <= 0 && !t.Done[t.Cur] {
		t.Done[t.Cur] = true
		t.Streak, t.Gain, t.AnsweredAt = 0, 0, t.Tick
		t.Notice = "Too slow. It was " + t.Qs[t.Cur].Answer
		t.Reveal = revealFor(t.Qs[t.Cur])
	}
}

func (t *TriviaRun) advance() {
	if t.T() >= t.Length {
		return // time's up: no new question after the last one
	}
	if t.Cur+1 < len(t.Qs) {
		t.Cur++
		t.Asked++
		t.QStart = t.T()
		t.Notice = ""
	}
}

// Reveal shows the current mystery's next clue (clues mode).
func (t *TriviaRun) RevealClue() {
	if !t.Quiz && t.Cur < len(t.Qs) && !t.Done[t.Cur] && t.Clues[t.Cur] < 3 {
		t.Clues[t.Cur]++
		t.Notice = ""
	}
}

// GiveUp ends the current mystery with no points.
func (t *TriviaRun) GiveUp() {
	if t.Cur < len(t.Qs) && !t.Done[t.Cur] {
		t.Done[t.Cur] = true
		t.Streak = 0
		t.Notice = "It was " + t.Qs[t.Cur].Answer
		if t.Quiz {
			t.Reveal = QuizReveal
		}
	}
}

// Tried: whether a choice was already tried on the current question.
func (t *TriviaRun) Tried(i int) bool {
	if t.Cur >= len(t.Wrong) {
		return false
	}
	for _, w := range t.Wrong[t.Cur] {
		if w == i {
			return true
		}
	}
	return false
}

// Choose picks choice i of the current question. Daily, or any quiz:
// one answer. Clue-mode practice: a wrong pick can be followed by
// another, for no points.
func (t *TriviaRun) Choose(i int) bool {
	if t.Cur >= len(t.Qs) || t.Done[t.Cur] || i < 0 || i >= len(t.Opts[t.Cur]) || t.Tried(i) || t.Finished() {
		return false
	}
	q := t.Qs[t.Cur]
	ok := t.Opts[t.Cur][i] == q.Answer
	if ok {
		t.Right[t.Cur], t.Done[t.Cur], t.Picked[t.Cur] = true, true, i
		pts := 0
		if t.Quiz {
			pts = 100 + int(t.QLeft()*5) // faster is better: up to +60
			t.Reveal = revealFor(q)
		} else if len(t.Wrong[t.Cur]) == 0 {
			pts = TriviaPoints[t.Clues[t.Cur]]
		}
		t.Score += pts
		t.Gain, t.AnsweredAt = pts, t.Tick
		t.Streak++
		t.BestStreak = max(t.BestStreak, t.Streak)
		t.Notice = "Correct: " + q.Answer
		return true
	}
	t.Wrong[t.Cur] = append(t.Wrong[t.Cur], i)
	t.Streak, t.Gain, t.AnsweredAt = 0, 0, t.Tick
	if t.Daily || t.Quiz {
		t.Done[t.Cur], t.Picked[t.Cur] = true, i
		t.Notice = "Not quite. It was " + q.Answer
		if t.Quiz {
			t.Reveal = revealFor(q)
		}
	} else {
		t.Notice = "Not it. Pick again, or take another clue"
	}
	return false
}

// Next moves on to the next unanswered mystery (clues mode).
func (t *TriviaRun) Next() {
	if t.Quiz {
		if t.Done[t.Cur] {
			t.Reveal = 0
			t.advance()
		}
		return
	}
	for i := 1; i <= len(t.Qs); i++ {
		j := (t.Cur + i) % len(t.Qs)
		if !t.Done[j] {
			t.Cur, t.Notice = j, ""
			return
		}
	}
}

// Normalize: lower case, letters and digits only, spaces collapsed,
// a leading "the" dropped.
func Normalize(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			space = false
		case r == '\'' || r == '’':
		default:
			space = true
		}
	}
	return strings.TrimPrefix(b.String(), "the ")
}

// Result of a finished run.
func (t *TriviaRun) Result() Result {
	r := Result{Game: t.Game, Score: t.Score, Seconds: t.T(), Completed: t.Finished(), Streak: t.BestStreak, Asked: t.Shown()}
	for i, q := range t.Qs {
		if t.Right[i] {
			r.Correct++
			r.Identified = append(r.Identified, q.ID)
			if !t.Quiz && t.Clues[i] == 1 && len(t.Wrong[i]) == 0 {
				r.FirstClue++
			}
		}
		if t.Done[i] {
			r.Hits++ // answered
		}
	}
	if t.Quiz {
		r.Seconds = min(t.T(), t.Length)
	}
	return r
}
