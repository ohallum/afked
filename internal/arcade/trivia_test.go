package arcade

import "testing"

// TestQuizLastQuestionFinishes (founder, 2026-12-14): in the 1-minute
// run, the question on screen at 0:00 can still be answered; no new
// question comes after it.
func TestQuizLastQuestionFinishes(t *testing.T) {
	var g GameID
	for _, id := range []GameID{Flight, NPC} {
		if BankOf(id).Quiz() && len(BankOf(id).Verified()) >= QuizMinVerified {
			g = id
			break
		}
	}
	if g == "" {
		t.Skip("no quiz bank")
	}
	r := NewQuiz(g, 7, false, 60)
	for r.T() < 59.5 { // let questions run out until the last second
		r.Step()
	}
	cur := r.Cur
	for r.T() < 61 {
		r.Step()
	}
	if r.Finished() || r.Cur != cur {
		t.Fatalf("at 0:00 the question on screen ended (finished %v, cur %d→%d)", r.Finished(), cur, r.Cur)
	}
	for i, o := range r.Opts[r.Cur] {
		if o == r.Qs[r.Cur].Answer {
			if !r.Choose(i) {
				t.Fatal("the last question can't be answered after 0:00")
			}
		}
	}
	for i := 0; i < 400 && !r.Finished(); i++ {
		r.Step()
	}
	if !r.Finished() || r.Cur != cur || !r.Right[cur] {
		t.Fatal("the run lands after the last answer, with it counted")
	}
}

// TestQuizOrderRandom (founder, 2026-12-14): question order is random,
// not easiest first: two runs rarely start with the same question.
func TestQuizOrderRandom(t *testing.T) {
	var g GameID
	for _, id := range []GameID{Flight, NPC} {
		if BankOf(id).Quiz() && len(BankOf(id).Verified()) >= 20 {
			g = id
			break
		}
	}
	if g == "" {
		t.Skip("no big quiz bank")
	}
	firsts := map[string]bool{}
	for seed := uint64(1); seed <= 10; seed++ {
		firsts[NewQuiz(g, seed, false, 60).Qs[0].ID] = true
	}
	if len(firsts) < 5 {
		t.Fatalf("10 runs started with only %d different questions", len(firsts))
	}
}
