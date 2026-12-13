package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

func pulseBriefing() briefing.Briefing {
	return briefing.Briefing{GameKey: "steam-1", GameName: "Starfall Arena", State: briefing.StateFresh}
}

func hasHit(L Layout, a Action) bool {
	for _, h := range L.Hits {
		if h.Action == a {
			return true
		}
	}
	return false
}

func allText(L Layout) string {
	var b strings.Builder
	for _, ops := range [][]Op{L.Header, L.Content, L.Footer, L.Top} {
		for _, op := range ops {
			if op.Kind == OpText {
				b.WriteString(op.Text + "\n")
			}
		}
	}
	return b.String()
}

// TestPulseButtonInHeader: "Make AFKed Better" is in the header on every
// width (label when wide, icon when narrow), left of the lock.
func TestPulseButtonInHeader(t *testing.T) {
	now := time.Now()
	for _, w := range []float64{440, 760} {
		L := Build(pulseBriefing(), UIState{}, ApproxMeasurer{}, w, 800, now)
		var pulseX, lockX float64 = -1, -1
		for _, h := range L.Hits {
			switch h.Action {
			case ActPulse:
				pulseX = h.X
			case ActLock:
				if h.Index == 1 {
					lockX = h.X
				}
			}
		}
		if pulseX < 0 {
			t.Fatalf("width %v: no Make AFKed Better button", w)
		}
		if lockX >= 0 && pulseX >= lockX {
			t.Fatalf("width %v: button should sit left of the lock (%v vs %v)", w, pulseX, lockX)
		}
		if w == 760 && !strings.Contains(allText(L), "Help make AFKed better") {
			t.Fatal("wide header should show the label")
		}
	}
}

// TestFeedbackPage: the page has the four categories, the box, an
// unchecked details box, and the privacy footer; no preview until ticked.
func TestFeedbackPage(t *testing.T) {
	now := time.Now()
	st := UIState{Page: PageFeedback, Pulse: PulseUI{Preview: `{"installId": "abc"}`}}
	L := Build(pulseBriefing(), st, ApproxMeasurer{}, 440, 900, now)
	txt := allText(L)
	for _, want := range []string{"Help us level up.", "Feature idea", "Something's broken", "Missing content", "Something else",
		"What would make AFKed better for you?", "Include technical details", "Send Feedback", "No account needed. No personal information required."} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(txt, "installId") {
		t.Fatal("details preview shown while unticked")
	}
	for _, a := range []Action{ActPulseCat, ActPulseText, ActPulseDiag, ActPulseSend} {
		if !hasHit(L, a) {
			t.Fatalf("missing control %v", a)
		}
	}
	st.Pulse.Diag = true
	if !strings.Contains(allText(Build(pulseBriefing(), st, ApproxMeasurer{}, 440, 900, now)), "installId") {
		t.Fatal("ticked details should show exactly what is sent")
	}
	st.Pulse.Sent, st.Pulse.SentNote = "Feedback received. XP earned.", "Sent."
	L = Build(pulseBriefing(), st, ApproxMeasurer{}, 440, 900, now)
	if !strings.Contains(allText(L), "XP earned") || hasHit(L, ActPulseSend) {
		t.Fatal("sent state should confirm and hide the form")
	}
}

func TestPulseLinesKeepParagraphs(t *testing.T) {
	got := PulseLines(ApproxMeasurer{}, "one\n\ntwo", FontBody, 300)
	if len(got) != 3 || got[0] != "one" || got[1] != "" || got[2] != "two" {
		t.Fatalf("got %q", got)
	}
}

// TestFeedbackSentWithoutNote: a confirmation with no note under it must
// not crash (found 2026-12-10 rendering previews: Wrap("")[0] panicked).
func TestFeedbackSentWithoutNote(t *testing.T) {
	st := UIState{Page: PageFeedback, Pulse: PulseUI{Sent: "Feedback received. XP earned."}}
	L := Build(pulseBriefing(), st, ApproxMeasurer{}, 440, 700, time.Now())
	if !strings.Contains(allText(L), "XP earned") {
		t.Fatal("confirmation missing")
	}
}
