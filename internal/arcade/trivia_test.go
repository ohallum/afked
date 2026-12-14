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

// TestAnswerPositionsEven (audit v0.86 P1: "pressing 1 on every question
// scored 6/11"): over many runs the right answer sits in each of the four
// places about equally (24–26%), so always pressing one key scores about
// 25%. (6 of 11 is a ~3% streak at 25%.)
func TestAnswerPositionsEven(t *testing.T) {
	cnt := make([]int, TriviaChoices)
	n := 0
	for seed := uint64(1); seed < 300; seed++ {
		r := NewTrivia(Flight, seed*104729+3, false)
		for i, q := range r.Qs {
			if len(r.Opts[i]) != TriviaChoices {
				t.Fatalf("%s has %d choices", q.ID, len(r.Opts[i]))
			}
			for k, o := range r.Opts[i] {
				if o == q.Answer {
					cnt[k]++
				}
			}
			n++
		}
	}
	for k, c := range cnt {
		if f := float64(c) / float64(n); f < 0.24 || f > 0.26 {
			t.Fatalf("answer in place %d %.1f%% of the time: %v", k+1, 100*f, cnt)
		}
	}
}
