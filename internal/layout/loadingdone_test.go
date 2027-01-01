package layout

import "testing"

// QA v0.95.2-RC5: after a manual refresh, Call of Duty held "Update
// Complete. 100%" and then faded it over the briefing. The loading screen
// ends the moment its bar reaches 100%, and never holds a full bar.
func TestLoadingEndsWhenTheBarIsFull(t *testing.T) {
	full := tLock + 0.6 // the bar's fill: easeOut(span(rt, tLock, tLock+0.6))
	if !LoadingDone(UIState{Ready: true, ReadyT: full}) {
		t.Fatalf("loading must end when the bar reads 100%% (%.2f s after ready)", full)
	}
	if LoadingDone(UIState{Ready: true, ReadyT: full - 0.1}) {
		t.Fatal("loading must not end before the bar is full")
	}
	if CompleteDur-full > 0.05 {
		t.Fatalf("the full bar holds %.2f s before the briefing", CompleteDur-full)
	}
}
