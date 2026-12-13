package arcade

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
	"unicode"
)

// Trivia (handoff §6 Name That NPC; founder, 2026-12-13: Flight Path
// Trivia): five mysteries a run, up to three clues each, name it. 100
// points on the first clue, 75 on the second, 50 on the third, 0 when
// wrong; completion time breaks ties. One engine, one bank per game and
// edition (WoW Forever first), so new games or editions are a new bank,
// not new code (handoff: "support additional games without rebuilding").
//
// Only verified questions are ever played (handoff: "do not
// automatically publish unverified AI-generated questions"): drafts stay
// in the bank file for review and never reach the game.

// Difficulty tiers.
var TriviaTiers = []string{"Casual", "Adventurer", "Veteran", "Loremaster", "Chronically Online"}

// Question is one mystery.
type Question struct {
	ID         string   `json:"id"`
	Answer     string   `json:"answer"`
	Aliases    []string `json:"aliases,omitempty"`
	Clues      []string `json:"clues"` // three, vaguest first
	Difficulty string   `json:"difficulty"`
	Category   string   `json:"category"` // boss, vendor, trainer, quest giver… / alliance, horde, neutral…
	Version    string   `json:"version"`  // the game version the facts were checked against
	Source     string   `json:"source"`   // where a reviewer checks it
	Status     string   `json:"status"`   // "draft" or "verified"
	VerifiedBy string   `json:"verifiedBy,omitempty"`
	VerifiedOn string   `json:"verifiedOn,omitempty"`
}

// Bank is one game edition's questions.
type Bank struct {
	Game      GameID     `json:"game"`
	Edition   string     `json:"edition"` // "WoW Forever"
	Kind      string     `json:"kind"`    // what a question asks for: "NPC", "flight point"
	Questions []Question `json:"questions"`
}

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

// Verified: the questions that may be played, in ID order.
func (b *Bank) Verified() []Question {
	if b == nil {
		return nil
	}
	var out []Question
	for _, q := range b.Questions {
		if q.Status == "verified" && len(q.Clues) >= 3 && q.Answer != "" && q.Source != "" && q.Version != "" {
			out = append(out, q)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// TriviaPerRun: mysteries per run; TriviaMax: the best possible score.
const (
	TriviaPerRun = 5
	TriviaMax    = 500
)

// TriviaPoints by clues used (1..3).
var TriviaPoints = []int{0, 100, 75, 50}

// Playable: the bank has enough verified questions for a run.
func Playable(g GameID) bool { return len(BankOf(g).Verified()) >= TriviaPerRun }

// TriviaRun is one run.
type TriviaRun struct {
	Game   GameID
	Seed   uint64
	Daily  bool // one answer per mystery (ranked rules)
	Tick   int
	Qs     []Question
	Cur    int   // current mystery
	Clues  []int // clues shown per mystery (1..3)
	Right  []bool
	Done   []bool
	Wrong  []int // wrong guesses per mystery (practice)
	Score  int
	Guess  string // what the player is typing
	Notice string // "Not it" / "Correct" / the answer
}

// NewTrivia starts a run of five verified questions picked by the seed.
func NewTrivia(g GameID, seed uint64, daily bool) *TriviaRun {
	pool := BankOf(g).Verified()
	r := NewRNG(seed)
	for i := len(pool) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		pool[i], pool[j] = pool[j], pool[i]
	}
	if len(pool) > TriviaPerRun {
		pool = pool[:TriviaPerRun]
	}
	t := &TriviaRun{Game: g, Seed: seed, Daily: daily, Qs: pool}
	t.Clues = make([]int, len(pool))
	t.Right = make([]bool, len(pool))
	t.Done = make([]bool, len(pool))
	t.Wrong = make([]int, len(pool))
	for i := range t.Clues {
		t.Clues[i] = 1
	}
	return t
}

// Finished: every mystery answered or given up.
func (t *TriviaRun) Finished() bool {
	for _, d := range t.Done {
		if !d {
			return false
		}
	}
	return true
}

// Step advances the clock (completion time is the tiebreaker).
func (t *TriviaRun) Step() {
	if !t.Finished() {
		t.Tick++
	}
}

// Reveal shows the current mystery's next clue.
func (t *TriviaRun) Reveal() {
	if t.Cur < len(t.Qs) && !t.Done[t.Cur] && t.Clues[t.Cur] < 3 {
		t.Clues[t.Cur]++
		t.Notice = ""
	}
}

// GiveUp ends the current mystery with no points.
func (t *TriviaRun) GiveUp() {
	if t.Cur < len(t.Qs) && !t.Done[t.Cur] {
		t.Done[t.Cur] = true
		t.Notice = "It was " + t.Qs[t.Cur].Answer
	}
}

// Submit checks the typed guess. Daily: one answer per mystery. Practice:
// a wrong guess may be followed by another.
func (t *TriviaRun) Submit() bool {
	if t.Cur >= len(t.Qs) || t.Done[t.Cur] || strings.TrimSpace(t.Guess) == "" {
		return false
	}
	q := t.Qs[t.Cur]
	ok := Matches(t.Guess, q)
	t.Guess = ""
	if ok {
		t.Right[t.Cur], t.Done[t.Cur] = true, true
		if t.Wrong[t.Cur] == 0 {
			t.Score += TriviaPoints[t.Clues[t.Cur]]
		}
		t.Notice = "Correct: " + q.Answer
		return true
	}
	t.Wrong[t.Cur]++
	if t.Daily {
		t.Done[t.Cur] = true
		t.Notice = "Not quite. It was " + q.Answer
	} else {
		t.Notice = "Not it. Try again, or take another clue"
	}
	return false
}

// Next moves on to the next unanswered mystery.
func (t *TriviaRun) Next() {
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

// Matches: the answer, an alias, or a small typo of either.
func Matches(guess string, q Question) bool {
	g := Normalize(guess)
	if g == "" {
		return false
	}
	for _, a := range append([]string{q.Answer}, q.Aliases...) {
		n := Normalize(a)
		if g == n {
			return true
		}
		allow := 0
		switch {
		case len(n) >= 10:
			allow = 2
		case len(n) >= 5:
			allow = 1
		}
		if allow > 0 && levenshtein(g, n) <= allow {
			return true
		}
	}
	return false
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// Result of a finished run.
func (t *TriviaRun) Result() Result {
	r := Result{Game: t.Game, Score: t.Score, Seconds: float64(t.Tick) * Tick, Completed: t.Finished()}
	for i, q := range t.Qs {
		if t.Right[i] {
			r.Correct++
			r.Identified = append(r.Identified, q.ID)
			if t.Clues[i] == 1 && t.Wrong[i] == 0 {
				r.FirstClue++
			}
		}
	}
	return r
}
