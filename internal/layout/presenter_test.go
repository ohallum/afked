package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

func opsText(ops []Op) string {
	var b strings.Builder
	for _, o := range ops {
		b.WriteString(o.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

// TestPresenterPlacements: the partner shows in the header, loading screen
// and Time to Play only when the briefing has one; it adds no height, and
// a narrow overlay keeps AFKed's own header (partner dropped, not squeezed).
func TestPresenterPlacements(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	m := ApproxMeasurer{}
	plain := briefing.Demo(now)
	with := plain
	with.Presenter = &briefing.Presenter{ID: "p", Name: "Example Partner", URL: "https://example.com", Label: "Presented by", Closing: "AFKed × Example Partner", Header: true, Loading: true, ClosingOn: true}

	// 900 px: the header's middle has room for the partner's mark (search
	// sits by the logo since the XP bar handoff, 2026-12-12; narrower
	// overlays drop the mark, never squeeze it).
	a, b := Build(plain, UIState{}, m, 900, 900, now), Build(with, UIState{}, m, 900, 900, now)
	if strings.Contains(opsText(a.Header), "Presented by") {
		t.Fatal("no partner without a presenter")
	}
	if !strings.Contains(opsText(b.Header), "Presented by") || !strings.Contains(opsText(b.Header), "EXAMPLE PARTNER") {
		t.Fatal("header placement missing")
	}
	if a.ViewY != b.ViewY || a.ContentH != b.ContentH {
		t.Fatalf("no extra vertical space: %v/%v vs %v/%v", a.ViewY, a.ContentH, b.ViewY, b.ContentH)
	}
	found := false
	for _, h := range b.Hits {
		found = found || (h.Action == ActPresenter && h.URL == "https://example.com" && h.Key)
	}
	if !found {
		t.Fatal("partner mark is a keyboard-reachable link")
	}
	if n := Build(with, UIState{}, m, 380, 900, now); strings.Contains(opsText(n.Header), "Presented by") {
		t.Fatal("narrow overlay: AFKed's header comes first")
	}

	lb := with
	lb.State = briefing.StateLoading
	if !strings.Contains(opsText(Build(lb, UIState{AnimT: 1.6}, m, 760, 900, now).Header), "Presented by") {
		t.Fatal("loading placement")
	}
	if strings.Contains(opsText(Build(lb, UIState{AnimT: 0.1}, m, 760, 900, now).Header), "Presented by") {
		t.Fatal("loading placement fades in, it doesn't pop")
	}
	ex := Build(with, UIState{Exiting: true, ExitT: 0.30}, m, 760, 900, now)
	if !strings.Contains(opsText(ex.Top), "AFKed × Example Partner") || !strings.Contains(opsText(ex.Top), "Time to play.") {
		t.Fatal("closing placement")
	}
	if strings.Contains(opsText(Build(with, UIState{Exiting: true, ExitT: ExitDur * 0.99}, m, 760, 900, now).Top), "AFKed × Example Partner") {
		t.Fatal("partner line must vanish with the wordmark")
	}

	// Partners tab: last, only with a presenter that enables it.
	tabs := gameTabs(with)
	if tabs[len(tabs)-1].id == TabPartners {
		t.Fatal("no Partners tab unless the partner enables it")
	}
	with.Presenter.Tab = true
	with.Presenter.About = "Example Partner manages creators."
	with.Presenter.Links = []briefing.Link{{Label: "Meet the creators", URL: "https://example.com/creators"}}
	tabs = gameTabs(with)
	if tabs[len(tabs)-1].id != TabPartners || tabs[len(tabs)-1].label != "Partners" {
		t.Fatalf("Partners must be the last tab: %+v", tabs)
	}
	pg := Build(with, UIState{Tab: TabPartners}, m, 760, 900, now)
	if !strings.Contains(opsText(pg.Content), "Example Partner manages creators.") || !strings.Contains(opsText(pg.Content), "Meet the creators") {
		t.Fatal("Partners tab shows about + links")
	}
	link := false
	for _, h := range pg.Hits {
		link = link || (h.Action == ActPresenter && h.URL == "https://example.com/creators" && h.InContent)
	}
	if !link {
		t.Fatal("partner links are clickable")
	}
	// With the official logo cached, the mark is the logo image.
	with.Presenter.Logo = "embedded:partner-logo.png"
	has := func(u string) bool { return u == with.Presenter.Logo }
	logo := false
	for _, o := range Build(with, UIState{HasImage: has}, m, 760, 900, now).Header {
		logo = logo || (o.Kind == OpImage && o.Text == with.Presenter.Logo && o.H >= 20)
	}
	if !logo {
		t.Fatal("header shows the partner's logo when supplied")
	}
}
