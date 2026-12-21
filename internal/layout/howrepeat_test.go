package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// CI v0.94.9-RC1 (R6.duplicate-sentence, live): NARAKA's reward card said
// "Good news! 20GB lighter and download the game to claim Devourer
// Treasure x10" as its headline and again as How.
func TestEventHowDoesNotRepeatTheHeadline(t *testing.T) {
	title := "Good news! 20GB lighter and download the game to claim Devourer Treasure x10"
	s := briefing.Story{Item: sources.Item{ID: "n1", Title: title, Summary: "The client is smaller after this patch.", URL: "https://example.com/n1", Source: "NARAKA on Steam",
		Published: catchNow.Add(-5 * time.Hour), Official: true}, Section: intel.Events}
	if h := howToClaim(s); h != "" && !repeats(s.Title, h) {
		t.Skipf("How differs here (%q); nothing to test", h)
	}
	ops, _, _ := card(ApproxMeasurer{}, s, 0, UIState{Expanded: map[int]bool{}}, 600, catchNow)
	n := 0
	for _, o := range ops {
		if o.Kind == OpText && strings.Contains(o.Text, "20GB lighter") {
			n++
		}
	}
	if n > 1 {
		t.Errorf("the headline is said %d times on its card", n)
	}
	if !repeats("Good news! 20GB lighter and download the game", "20GB lighter and download the game") || repeats("Claim it in the shop", "Log in daily") {
		t.Error("repeats")
	}
}
