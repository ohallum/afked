package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

var composeNow = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func planTexts(p Plan) []string {
	var out []string
	if p.Alert != nil {
		out = append(out, p.Alert.Text)
	}
	for _, r := range p.CatchUp {
		out = append(out, r.Text)
	}
	for _, a := range p.NextMove {
		out = append(out, a.Text)
	}
	return out
}

// TestComposeEachStoryOnce: acceptance "avoid repeated stories". The demo
// game had the Winter Solstice event in four places; it now appears once,
// and no story index is used twice.
func TestComposeEachStoryOnce(t *testing.T) {
	p := Compose(Demo(composeNow), composeNow)
	seen := map[int]bool{}
	idx := []int{}
	if p.Alert != nil {
		idx = append(idx, p.Alert.Index)
	}
	for _, r := range p.CatchUp {
		idx = append(idx, r.Index)
	}
	for _, a := range p.NextMove {
		idx = append(idx, a.Index)
	}
	for _, i := range idx {
		if seen[i] {
			t.Fatalf("story %d shown twice: %q", i, planTexts(p))
		}
		seen[i] = true
		if !p.Has(i) {
			t.Fatalf("story %d not marked used", i)
		}
	}
	n := 0
	for _, s := range planTexts(p) {
		if strings.Contains(strings.ToLower(s), "winter solstice") {
			n++
		}
	}
	if n > 1 {
		t.Fatalf("Winter Solstice shown %d times", n)
	}
}

// TestComposeTopDevelopmentFirst: a new patch leads; 3–5 rows; the
// conclusion carries real counts and the biggest sized change.
func TestComposeTopDevelopmentFirst(t *testing.T) {
	p := Compose(Demo(composeNow), composeNow)
	if len(p.CatchUp) < 3 || len(p.CatchUp) > catchMax {
		t.Fatalf("catch-up has %d rows", len(p.CatchUp))
	}
	r := p.CatchUp[0]
	if r.Index != PatchIndex || !strings.Contains(r.Text, "is live") || !strings.Contains(r.Text, "buff") {
		t.Fatalf("first row should be the new patch: %+v", r)
	}
	if !strings.Contains(r.Why, "→") {
		t.Fatalf("patch row should size its biggest change: %q", r.Why)
	}
	for _, x := range p.CatchUp {
		if x.Kind == "video" {
			t.Fatalf("a video title is not a takeaway: %q", x.Text)
		}
	}
}

func eventBriefing(ends time.Time, conf intel.Confidence, sec intel.Section, title string) Briefing {
	s := Story{Item: sources.Item{ID: "e1", Title: title, Source: "Official"}, Section: sec, Confidence: conf, Ends: ends, Score: 1}
	b := Briefing{GameName: "Test Game", Stories: []Story{s}}
	b.Opportunities = []Opportunity{{Kind: "Claim", Text: title, Source: "Official", Ends: ends, Index: 0}}
	return b
}

// TestComposeExpiredRewardRemoved: acceptance "expired reward removed".
func TestComposeExpiredRewardRemoved(t *testing.T) {
	p := Compose(eventBriefing(composeNow.Add(-time.Hour), intel.Official, intel.Events, "Free skin event"), composeNow)
	if len(p.NextMove) != 0 || len(p.CatchUp) != 0 {
		t.Fatalf("expired reward still suggested: %q", planTexts(p))
	}
}

// TestComposeUnknownExpiryNoCountdown: acceptance "unknown expiration has
// no countdown". It's still a move, with no end date.
func TestComposeUnknownExpiryNoCountdown(t *testing.T) {
	p := Compose(eventBriefing(time.Time{}, intel.Official, intel.Events, "Free skin event"), composeNow)
	if len(p.NextMove) != 1 || !p.NextMove[0].Ends.IsZero() {
		t.Fatalf("got %+v", p.NextMove)
	}
	for _, s := range planTexts(p) {
		if strings.Contains(s, "Ends") {
			t.Fatalf("countdown without a verified date: %q", s)
		}
	}
	// Ending within three days: it leads the catch-up as urgent instead.
	p = Compose(eventBriefing(composeNow.Add(30*time.Hour), intel.Official, intel.Events, "Free skin event"), composeNow)
	if len(p.CatchUp) != 1 || p.CatchUp[0].Impact != ImpactUrgent || len(p.NextMove) != 0 {
		t.Fatalf("urgent event: %+v / %+v", p.CatchUp, p.NextMove)
	}
}

// TestComposeAlertNeedsConfirmation: one player's report never raises a
// critical alert; an official one does.
func TestComposeAlertNeedsConfirmation(t *testing.T) {
	title := "Servers down: can't log in to ranked"
	if p := Compose(eventBriefing(time.Time{}, intel.PlayerReport, intel.Health, title), composeNow); p.Alert != nil {
		t.Fatal("a player report raised an alert")
	}
	if p := Compose(eventBriefing(time.Time{}, intel.Official, intel.Health, title), composeNow); p.Alert == nil {
		t.Fatal("an official outage should raise an alert")
	}
}

// TestComposeNoRepeatOnRelaunch: acceptance "repeat launch: no unchanged
// stories presented as new". Stories already seen (Earlier) never lead.
func TestComposeNoRepeatOnRelaunch(t *testing.T) {
	b := eventBriefing(time.Time{}, intel.Official, intel.Meta, "Warden jumps to S-tier")
	b.Opportunities = nil
	b.Stories[0].Earlier = true
	if p := Compose(b, composeNow); len(p.CatchUp) != 0 {
		t.Fatalf("seen story presented as new: %q", planTexts(p))
	}
}

func TestComposeIsPure(t *testing.T) {
	b := Demo(composeNow)
	a, c := Compose(b, composeNow), Compose(b, composeNow)
	if strings.Join(planTexts(a), "|") != strings.Join(planTexts(c), "|") {
		t.Fatal("same input, different plan")
	}
}

// TestComposeLeakLabelled: a leak is labelled Speculation, never Reported
// or Confirmed (found on the v0.38.0 Fortnite capture).
func TestComposeLeakLabelled(t *testing.T) {
	b := eventBriefing(time.Time{}, intel.Confirmed, intel.ComingSoon, "Fortnite leak reveals a new collab")
	b.Opportunities = nil
	b.Stories[0].Claim = intel.ClaimSpeculation
	p := Compose(b, composeNow)
	if len(p.CatchUp) != 1 || p.CatchUp[0].Label != "Speculation" {
		t.Fatalf("got %+v", p.CatchUp)
	}
}

// TestSourcesOnlyOnArticles: founder, 2026-12-10. Only media articles
// name their source, and AFKed never summarizes an article's contents
// (the player reads it on the outlet's own page).
func TestSourcesOnlyOnArticles(t *testing.T) {
	b := Demo(composeNow)
	p := Compose(b, composeNow)
	arts := 0
	for _, r := range p.CatchUp {
		if r.Article {
			arts++
			if r.Source == "" || len(r.Detail) != 0 {
				t.Fatalf("article row: %+v", r)
			}
		} else if r.Source != "" {
			t.Fatalf("non-article row names a source: %+v", r)
		}
	}
	if arts == 0 {
		t.Fatal("demo should include at least one press article")
	}
	for _, a := range p.NextMove {
		if (a.Source != "") != a.Article {
			t.Fatalf("next move source rule broken: %+v", a)
		}
	}
	if p.Alert != nil && p.Alert.Source != "" {
		t.Fatal("official alert names a source")
	}
}
