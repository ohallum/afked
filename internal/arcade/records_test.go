package arcade

import "testing"

// TestRaidProgressSurvivesRules (audit v0.86 P1): a Fire record from the
// rules before the boss fights (best 59,205 = tier 3, encounter 20; best
// tier 3) keeps the Practice Arena at tier 3 (Living Bomb, encounter 4,
// can be practised) and its best shows as an earlier-rules best.
func TestRaidProgressSurvivesRules(t *testing.T) {
	r := &Records{Games: map[GameID]*GameRecord{Fire: {Rules: 2, Best: 59205, BestTier: 3, Runs: 8}}}
	if tier, enc := r.RaidReached(); tier != 3 || enc != 20 {
		t.Fatalf("reached tier %d encounter %d, want 3/20", tier, enc)
	}
	if !r.RaidUnlocked(4, 3) {
		t.Fatal("Living Bomb at tier 3 is locked")
	}
	g := r.Rec(Fire)
	if g.Best != 0 || g.PrevBest != 59205 {
		t.Fatalf("best %d, earlier best %d", g.Best, g.PrevBest)
	}
	// A record whose best was already set aside still keeps its best tier.
	r2 := &Records{Games: map[GameID]*GameRecord{Fire: {Rules: 3, BestTier: 3, Runs: 8}}}
	if tier, _ := r2.RaidReached(); tier != 3 {
		t.Fatalf("best tier ignored: %d", tier)
	}
}
