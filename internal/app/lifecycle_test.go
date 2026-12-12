package app

import (
	"context"

	"afked/internal/catalog"
	"afked/internal/detect"
	"errors"
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// v0.71 P0.8 (N1): "AFKed is still running in the tray" shows once ever;
// over a game it waits without being used up; Reset tips shows it again.
func TestTrayHintOnce(t *testing.T) {
	a, _, _, c := newApp(t, &fakeFetcher{})
	if a.TrayHintDue(false) || a.TrayHintDue(false) || a.TrayHintDue(false) {
		t.Fatal("never over a game")
	}
	n := 0
	for i := 0; i < 10; i++ {
		c.add(time.Minute)
		if a.TrayHintDue(true) {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d hints in 10 tray-minimizes, want 1", n)
	}
	// A restart (state reloaded) still remembers it.
	a.saveState()
	b := New(a.Store, &fakePoller{}, &fakeUI{upd: make(chan struct{}, 4)}, &fakeFetcher{})
	b.Now = c.now
	if b.TrayHintDue(true) {
		t.Fatal("hint again after restart")
	}
	b.ResetTips()
	if !b.TrayHintDue(true) || b.TrayHintDue(true) {
		t.Fatal("Reset tips: once more")
	}
	b.ResetTips()
	b.MarkTrayHintKnown() // chose the tray in Settings: they know
	if b.TrayHintDue(true) {
		t.Fatal("skipped when the player chose the tray")
	}
}

// v0.71 P0.8: the gate in the app: quiet hours and the hourly cap.
func TestNotifyGateSettings(t *testing.T) {
	a, _, _, c := newApp(t, &fakeFetcher{})
	st := a.Settings()
	if st.OnClose != store.CloseTray || st.OnTimeToPlay != store.ClosePill || st.AlertsPerHour != 4 {
		t.Fatalf("defaults %+v", st)
	}
	if ok, _ := a.NotifyGate(true, false); ok {
		t.Fatal("fullscreen: held back")
	}
	shown := 0
	for i := 0; i < 20; i++ {
		c.add(3 * time.Minute)
		if ok, _ := a.NotifyGate(false, false); ok {
			shown++
		}
	}
	if shown > 4 {
		t.Fatalf("%d pulses in an hour, cap 4", shown)
	}
	st.QuietHours = store.QuietHours{Enabled: true, From: "00:00", To: "23:59"}
	a.SetSettings(st)
	c.add(2 * time.Hour)
	if ok, why := a.NotifyGate(false, false); ok || why != "your quiet hours" {
		t.Fatalf("quiet hours: %v %q", ok, why)
	}
}

type edgeStub struct {
	items []sources.Item
	err   error
	n     int
}

func (e *edgeStub) Name() string { return "edge" }
func (e *edgeStub) Fetch(context.Context, string, int) ([]sources.Item, error) {
	e.n++
	return e.items, e.err
}

// v0.71 PR-6c: with the edge flag on, a refresh reads the edge and no
// publisher; when the edge fails it reads the sources directly; off, the
// edge is never read.
func TestEdgeFirstWithFallback(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("direct", sources.CatNews, 1)}}
	a, _, _, _ := newApp(t, f)
	e := &edgeStub{items: []sources.Item{it("edge", sources.CatNews, 1)}}
	a.Edge = e
	key := "steam-730"
	if items, _ := a.refresh(context.Background(), key, 730); e.n != 0 || !hasTitle(items, "direct") {
		t.Fatal("flag off: direct only")
	}
	st := a.Settings()
	st.Flags = map[string]bool{"edge": true}
	a.SetSettings(st)
	calls := f.calls
	if items, _ := a.refresh(context.Background(), key, 730); e.n != 1 || f.calls != calls || !hasTitle(items, "edge") {
		t.Fatalf("flag on: edge only (edge %d, direct %d→%d)", e.n, calls, f.calls)
	}
	e.err, e.items = errors.New("down"), nil
	if _, _ = a.refresh(context.Background(), key, 730); f.calls == calls {
		t.Fatal("edge down: direct sources")
	}
}

func hasTitle(items []sources.Item, s string) bool {
	for _, x := range items {
		if strings.Contains(x.Title, s) {
			return true
		}
	}
	return false
}

// The titles a Call of Duty player chooses decide the hub's news (founder,
// 2026-12-12).
func TestHubTitleChoiceFiltersNews(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("Call of Duty: Modern Warfare 4 Season 1 Reloaded", sources.CatNews, 1), it("Black Ops 7 patch notes", sources.CatPatch, 2)}}
	a, _, _, _ := newApp(t, f)
	key := "steam-1938090"
	a.IntelProfile = func(k string) *catalog.IntelProfile { return catalog.ProfileFor(k) }
	base := &store.GameState{Name: "Call of Duty", Intel: store.IntelPrefs{Pins: []string{"Black Ops 7"}}}
	b := a.buildCore(detect.Game{Key: key, Name: "Call of Duty"}, base, f.items, a.Now(), false, false)
	for _, s := range b.Stories {
		if strings.Contains(s.Title, "Modern Warfare 4") {
			t.Fatal("MW4 shown to a Black Ops 7-only player")
		}
	}
	base.Intel.Pins = nil
	b = a.buildCore(detect.Game{Key: key, Name: "Call of Duty"}, base, f.items, a.Now(), false, false)
	found := false
	for _, s := range b.Stories {
		found = found || strings.Contains(s.Title, "Modern Warfare 4")
	}
	if !found {
		t.Fatal("nothing chosen: every title shows")
	}
}
