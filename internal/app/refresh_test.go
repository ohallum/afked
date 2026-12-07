package app

import (
	"context"
	"errors"
	"testing"

	"afked/internal/briefing"
	"afked/internal/detect"
	"afked/internal/sources"
)

// Retention handoff P0: manual refresh.
func TestManualRefresh(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)

	// Nothing new: loading animation, then "already caught up".
	now.add(10 * 60e9)
	n0 := len(ui.updates)
	if !a.RefreshNow(ctx, cs2.Key) {
		t.Fatal("refresh should succeed")
	}
	got := ui.updates[n0:]
	if len(got) != 2 || (got[0].State != briefing.StateLoading && got[0].State != briefing.StateRefreshing) || len(got[0].LoadingPhrases) == 0 || got[0].LoadingPhrases[0] == "" {
		t.Fatalf("refresh shows the loading animation with phrases first: %+v", got)
	}
	if got[1].NoteKind != "caughtup" {
		t.Fatalf("nothing new: %q", got[1].Note)
	}
	// New intelligence is highlighted.
	// Pressed again moments later: answered from cache, no requests.
	calls := f.n()
	a.RefreshNow(ctx, cs2.Key)
	if f.n() != calls || ui.updates[len(ui.updates)-1].Note != "Already up to date · checked moments ago" {
		t.Fatal("a refresh within 2 minutes must not hit the sources")
	}
	now.add(3 * 60e9)
	f.mu.Lock()
	f.items = append(f.items, it("e", sources.CatEvent, 1))
	f.mu.Unlock()
	n0 = len(ui.updates)
	a.RefreshNow(ctx, cs2.Key)
	b := ui.updates[len(ui.updates)-1]
	fresh := 0
	for _, s := range b.Stories {
		if s.Fresh {
			fresh++
			if s.ID != "e" {
				t.Fatalf("only the new story is NEW: %s", s.ID)
			}
		}
	}
	if fresh != 1 || b.NoteKind != "new" || b.Note != "1 new since you last looked" {
		t.Fatalf("new highlighted: fresh=%d note=%q", fresh, b.Note)
	}
	// A failure keeps the previous intelligence and says so.
	f.setErr(errors.New("offline"))
	now.add(3 * 60e9)
	a.RefreshNow(ctx, cs2.Key)
	b = ui.updates[len(ui.updates)-1]
	if b.NoteKind != "failed" || len(b.Stories) == 0 {
		t.Fatalf("failure keeps stories and explains: %q %d", b.Note, len(b.Stories))
	}
	f.setErr(nil)
	// One refresh per game at a time.
	a.mu.Lock()
	a.refreshing = map[string]bool{cs2.Key: true}
	a.mu.Unlock()
	if a.RefreshNow(ctx, cs2.Key) {
		t.Fatal("overlapping refresh must be refused")
	}
	a.mu.Lock()
	a.refreshing = nil
	a.mu.Unlock()
	// Dismissed: a refresh never reopens the overlay.
	a.Dismiss()
	now.add(3 * 60e9)
	n0 = len(ui.updates)
	a.RefreshNow(ctx, cs2.Key)
	if len(ui.updates) != n0 || len(ui.shows) != 1 {
		t.Fatal("a dismissed overlay is never reopened by a refresh")
	}
}

// Zero-friction direction: with cached intelligence the briefing shows at
// once (no animation), the check runs underneath, and what's new is marked.
func TestCachedLaunchAnimatesOverSavedBriefing(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	a.settings.Relaunch = "always" // this test covers the always-open path
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	now.add(2 * 60 * 60e9)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	f.mu.Lock()
	f.items = append(f.items, it("e", sources.CatEvent, 1))
	f.mu.Unlock()
	now.add(60 * 60e9)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	ui.mu.Lock()
	first := ui.shows[len(ui.shows)-1]
	ui.mu.Unlock()
	// Founder: the animation plays on every launch while the sources are
	// checked; the saved briefing is ready behind it (revealed after 12 s at
	// the latest if the check is slow).
	if first.State != briefing.StateRefreshing || !first.Animate || len(first.Stories) == 0 {
		t.Fatalf("launch: animation over the saved briefing: state=%v animate=%v stories=%d", first.State, first.Animate, len(first.Stories))
	}
	waitUpdate(t, a, ui)
	ui.mu.Lock()
	upd := ui.updates[len(ui.updates)-1]
	ui.mu.Unlock()
	if upd.NoteKind != "new" || upd.Note != "1 new just came in" {
		t.Fatalf("in-place update marks what's new: %q", upd.Note)
	}
}
