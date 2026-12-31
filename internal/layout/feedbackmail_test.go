package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

// v0.95.2 scope: the feedback page gains "Email the founder"; a search for
// a game AFKed doesn't have offers "Request a game". Both open the player's
// email app, and neither ever says the email was sent.
func TestFeedbackMailAndRequestGame(t *testing.T) {
	now := time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameName: "Fortnite", GameKey: "epic-fortnite"}
	text := func(L Layout) string {
		var s strings.Builder
		for _, op := range append(L.Header, L.Content...) {
			s.WriteString(op.Text + "\n")
		}
		return s.String()
	}
	has := func(L Layout, a Action) (Hit, bool) {
		for _, h := range L.Hits {
			if h.Action == a {
				return h, true
			}
		}
		return Hit{}, false
	}
	for _, w := range []float64{480, 627, 900} {
		F := Build(b, UIState{Page: PageFeedback}, ApproxMeasurer{}, w, 3000, now)
		if _, ok := has(F, ActPulseMail); !ok || !strings.Contains(text(F), "Email the founder") {
			t.Errorf("%v px: the feedback page has no Email the founder", w)
		}
		if strings.Contains(strings.ToLower(text(F)), "email sent") {
			t.Errorf("%v px: the feedback page says the email was sent", w)
		}
		S := Build(b, UIState{Page: PageSearch, Query: "zzqx unknown game"}, ApproxMeasurer{}, w, 3000, now)
		h, ok := has(S, ActRequestGame)
		if !ok || h.URL != "zzqx unknown game" || !strings.Contains(text(S), "Request") {
			t.Errorf("%v px: no Request a game for an unknown game", w)
		}
		if S2 := Build(b, UIState{Page: PageSearch, Query: "fortnite"}, ApproxMeasurer{}, w, 3000, now); func() bool { _, ok := has(S2, ActRequestGame); return ok }() {
			t.Errorf("%v px: Request a game offered for a game AFKed has", w)
		}
	}
}

// QA v0.95.2-RC1: Discover's games search had no "Request a game" chip
// when nothing matched (header search had one).
func TestDiscoverSearchRequestsAGame(t *testing.T) {
	now := time.Date(2026, 12, 30, 20, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameKey: "riot-lol", GameName: "League of Legends", State: briefing.StateFresh, Generated: now, CachedAt: now}
	L := Build(b, UIState{Page: PageDiscover, Query: "qqzzxwvu"}, ApproxMeasurer{}, 560, 3000, now)
	ok := false
	for _, h := range L.Hits {
		if h.Action == ActRequestGame && h.URL == "qqzzxwvu" {
			ok = true
		}
	}
	if !ok {
		t.Error("Discover's games search shows no Request a game chip for an unknown game")
	}
	if !strings.Contains(allText(L), RequestFallback) {
		t.Error("no email fallback under Discover's Request chip")
	}
}
