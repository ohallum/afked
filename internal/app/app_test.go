package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/buildlab"
	"afked/internal/detect"
	"afked/internal/resources"
	"afked/internal/sources"
	"afked/internal/sponsor"
	"afked/internal/store"
	"afked/internal/xp"
)

type fakeUI struct {
	mu       sync.Mutex
	shows    []briefing.Briefing
	updates  []briefing.Briefing
	hides    int
	notifies []briefing.Briefing
	upd      chan struct{}
}

func (f *fakeUI) Show(b briefing.Briefing) { f.mu.Lock(); f.shows = append(f.shows, b); f.mu.Unlock() }
func (f *fakeUI) Notify(b briefing.Briefing) {
	f.mu.Lock()
	f.notifies = append(f.notifies, b)
	f.mu.Unlock()
}
func (f *fakeUI) Update(b briefing.Briefing) {
	f.mu.Lock()
	f.updates = append(f.updates, b)
	ch := f.upd
	f.mu.Unlock()
	if ch != nil {
		select { // never block the app on a slow test reader
		case ch <- struct{}{}:
		default:
		}
	}
}
func (f *fakeUI) Hide() { f.mu.Lock(); f.hides++; f.mu.Unlock() }

// miniUI is a UI that can start minimized.
type miniUI struct {
	fakeUI
	minis     []briefing.Briefing
	minimized int
}

func (f *miniUI) Minimize() { f.mu.Lock(); f.minimized++; f.mu.Unlock() }

func (f *miniUI) ShowMinimized(b briefing.Briefing) {
	f.mu.Lock()
	f.minis = append(f.minis, b)
	f.mu.Unlock()
}

type fakePoller struct {
	queue [][]detect.Event
	lib   []detect.InstalledGame
}

func (p *fakePoller) Poll(time.Time) []detect.Event {
	if len(p.queue) == 0 {
		return nil
	}
	ev := p.queue[0]
	p.queue = p.queue[1:]
	return ev
}
func (p *fakePoller) Library(time.Time) []detect.InstalledGame { return p.lib }

type fakeFetcher struct {
	items []sources.Item
	err   error
	calls int
	mu    sync.Mutex
}

func (f *fakeFetcher) Name() string { return "fake" }
func (f *fakeFetcher) Fetch(_ context.Context, key string, _ int) ([]sources.Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.items, f.err
}

var t0 = time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

var cs2 = detect.Game{Key: "steam-730", Name: "Counter-Strike 2", SteamAppID: 730, PID: 1, Source: "library"}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time       { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration)  { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }
func (f *fakeFetcher) n() int         { f.mu.Lock(); defer f.mu.Unlock(); return f.calls }
func (f *fakeFetcher) setErr(e error) { f.mu.Lock(); f.err = e; f.mu.Unlock() }

func newApp(t *testing.T, f *fakeFetcher) (*App, *fakeUI, *fakePoller, *clock) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ui := &fakeUI{upd: make(chan struct{}, 4)}
	p := &fakePoller{}
	a := New(st, p, ui, f)
	c := &clock{t: t0}
	a.Now = c.now
	t.Cleanup(a.Wait)
	return a, ui, p, c
}

func it(id string, cat sources.Category, ageH int) sources.Item {
	return sources.Item{ID: id, Title: "T" + id, URL: "https://example.com/" + id, Source: "Steam News", Category: cat, Published: t0.Add(-time.Duration(ageH) * time.Hour)}
}

func waitUpdate(t *testing.T, a *App, ui *fakeUI) {
	t.Helper()
	select {
	case <-ui.upd:
	case <-time.After(10 * time.Second): // a cold Windows CI runner took >2 s (2026-12-15)
		t.Fatal("expected a background update")
	}
	a.Wait()
}

func TestLaunchShowsThenRefreshesThenAutoCloses(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3), it("n", sources.CatNews, 10)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()

	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	if len(ui.shows) != 1 {
		t.Fatalf("overlay must show on every recognised launch, shows=%d", len(ui.shows))
	}
	if ui.shows[0].State != briefing.StateLoading || ui.shows[0].CaughtUp {
		t.Fatalf("with nothing cached the first frame must say it's checking, not 'caught up': %+v", ui.shows[0])
	}
	waitUpdate(t, a, ui)
	ui.mu.Lock()
	got := ui.updates[0]
	ui.mu.Unlock()
	if len(got.Stories) != 2 || got.Stories[0].ID != "p" || got.Offline {
		t.Fatalf("refreshed briefing = %+v", got)
	}

	now.add(5 * time.Minute) // short session
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	// Founder (2026-12-11, "When I exit a game"): AFKed stays open by
	// default (TestExitGameSetting covers minimize).
	if ui.hides != 0 {
		t.Fatal("by default AFKed stays open when the game exits")
	}
	m := a.Metrics()
	if m.GameLaunches != 1 || m.BriefingsShown != 1 || m.AutoClosed != 0 {
		t.Fatalf("metrics = %+v", m)
	}

	// Relaunch the same day with "always" (Settings → On relaunch): the
	// briefing opens again. The default (quiet) is TestQuietRelaunch.
	now.add(5 * time.Minute) // relaunch while the cache is still fresh (<20 min)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	// Founder: every launch shows the loading screen while sources are
	// checked, then the briefing (here: nothing new, current state only).
	if len(ui.shows) != 2 || (ui.shows[1].State != briefing.StateRefreshing && ui.shows[1].State != briefing.StateLoading) {
		t.Fatalf("relaunch starts with the loading screen: %+v", ui.shows[1])
	}
	waitUpdate(t, a, ui)
	a.Wait()
	ui.mu.Lock()
	fin := ui.updates[len(ui.updates)-1]
	ui.mu.Unlock()
	if !fin.Recap || fin.Subtitle != briefing.SubtitleRecap || len(fin.Stories) < 1 || fin.Stories[0].ID != "p" || (len(fin.Stories) > 1 && !fin.Stories[1].Earlier) {
		t.Fatalf("relaunch: nothing new, current state only: %+v", fin)
	}
	if f.n() != 2 {
		t.Fatalf("every launch checks the sources, calls=%d", f.n())
	}
}

func TestOfflineFallsBackToCache(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("a", sources.CatEvent, 2)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	if _, err := a.refresh(ctx, cs2.Key, 730); err != nil { // warm the cache
		t.Fatal(err)
	}
	now.add(2 * time.Hour) // cache now stale
	f.setErr(errors.New("offline"))
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	if len(ui.shows) != 1 || len(ui.shows[0].Stories) != 1 {
		t.Fatalf("cached story should show instantly: %+v", ui.shows)
	}
	waitUpdate(t, a, ui)
	if !ui.updates[0].Offline || len(ui.updates[0].Stories) != 1 || ui.updates[0].State != briefing.StateCached {
		t.Fatalf("offline update = %+v", ui.updates[0])
	}
}

func TestDismissMuteAndOpen(t *testing.T) {
	f := &fakeFetcher{}
	a, ui, p, _ := newApp(t, f)
	var opened []string
	a.Opener = func(u string) error { opened = append(opened, u); return nil }
	ctx := context.Background()

	val := detect.Game{Key: "riot-valorant", Name: "VALORANT", Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: val}}}
	a.Tick(ctx)
	if len(ui.shows) != 1 || !ui.shows[0].NoSources || !strings.HasPrefix(ui.shows[0].Subtitle, "No briefing sources for VALORANT yet.") {
		t.Fatalf("game without sources still gets an honest briefing: %+v", ui.shows)
	}
	if f.n() != 0 {
		t.Fatal("no fetch for games without a source")
	}

	a.Dismiss()
	if ui.hides != 1 || a.Metrics().Dismissals != 1 {
		t.Fatal("one-click dismissal")
	}

	a.OpenStory(briefing.Story{Item: it("x", sources.CatPatch, 1)})
	a.OpenStory(briefing.Story{Item: sources.Item{URL: "file:///C:/Windows/system32/calc.exe"}})
	if len(opened) != 1 || opened[0] != "https://example.com/x" {
		t.Fatalf("only http(s) links may open: %v", opened)
	}

	a.MuteGame("riot-valorant")
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: val}}, {{Type: detect.GameStarted, Game: val}}}
	a.Tick(ctx)
	a.Tick(ctx)
	if len(ui.shows) != 1 {
		t.Fatal("muted game must not show a briefing")
	}
	a.UnmuteAll()
	if a.MutedCount() != 0 {
		t.Fatal("unmute")
	}
}

type fakeSponsors struct{ item *sources.Item }

func (f fakeSponsors) Pick(string, int, time.Time) *sources.Item { return f.item }

func TestSponsoredFrequencyCapAndClicks(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	a.Sponsors = fakeSponsors{&sources.Item{ID: "ad1", Title: "Ad", URL: "https://example.com/ad", Sponsor: "S"}}
	var opened []string
	a.Opener = func(u string) error { opened = append(opened, u); return nil }
	ctx := context.Background()
	if _, err := a.refresh(ctx, cs2.Key, 730); err != nil {
		t.Fatal(err)
	}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait() // the launch's background check finishes before the game stops
	if ui.shows[0].SponsoredItem() == nil {
		t.Fatal("sponsored card expected on first briefing")
	}
	a.OpenStory(*ui.shows[0].SponsoredItem())
	m := a.Metrics()
	if m.SponsoredShown != 1 || m.SponsoredClicks != 1 || m.StoriesOpened != 0 || a.state.Clicks[sources.CatSponsored] != 0 {
		t.Fatalf("ad metrics must be separate from personalisation: %+v", m)
	}
	// New story arrives an hour later: briefing shows, ad is capped.
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	now.add(time.Hour)
	f.mu.Lock()
	f.items = append(f.items, it("q", sources.CatEvent, 0))
	f.mu.Unlock()
	if _, err := a.refresh(ctx, cs2.Key, 730); err != nil {
		t.Fatal(err)
	}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	if ui.shows[1].SponsoredItem() != nil || ui.shows[1].NewsCount() != 1 {
		t.Fatalf("same ad within 24h must be capped: %+v", ui.shows[1].Stories)
	}
}

func TestFirstLaunchOfflineIsUnavailableNotCaughtUp(t *testing.T) {
	f := &fakeFetcher{err: errors.New("no network")}
	a, ui, p, _ := newApp(t, f)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(context.Background())
	waitUpdate(t, a, ui)
	u := ui.updates[0]
	if u.State != briefing.StateUnavailable || u.CaughtUp || u.Subtitle != briefing.SubtitleFailed {
		t.Fatalf("offline first launch = %+v", u)
	}
	if a.Metrics().CaughtUpShown != 0 {
		t.Fatal("must not count a failed check as caught up")
	}
}

func TestShowCheckboxIsReversibleAndKeepsBriefingOpen(t *testing.T) {
	a, ui, p, _ := newApp(t, &fakeFetcher{})
	val := detect.Game{Key: "riot-valorant", Name: "VALORANT"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: val}}}
	a.Tick(context.Background())
	a.SetGameShow("riot-valorant", false)
	if ui.hides != 0 || a.MutedCount() != 1 {
		t.Fatal("unticking stops future briefings without closing this one")
	}
	a.SetGameShow("riot-valorant", true)
	if a.MutedCount() != 0 {
		t.Fatal("ticking again restores briefings")
	}
}

func TestPauseClearAndReset(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 1)}}
	a, ui, p, _ := newApp(t, f)
	ctx := context.Background()
	a.SetPaused(true)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	if len(ui.shows) != 0 || a.Metrics().GameLaunches != 1 {
		t.Fatal("paused: launch recorded, nothing shown")
	}
	a.SetPaused(false)
	if _, err := a.refresh(ctx, cs2.Key, 730); err != nil {
		t.Fatal(err)
	}
	if a.Store.LoadNews(cs2.Key) == nil {
		t.Fatal("cache expected")
	}
	if err := a.ClearData(); err != nil {
		t.Fatal(err)
	}
	if a.Store.LoadNews(cs2.Key) != nil || a.Metrics().GameLaunches != 0 {
		t.Fatal("clear data removes cache and learned state")
	}
	s := a.Settings()
	s.Overlay.Corner = "bottom-left"
	a.SetSettings(s)
	a.ResetSettings()
	if a.Settings().Overlay.Corner != "top-right" {
		t.Fatal("reset restores defaults")
	}
}

func TestFullscreenFallbackOnlyAtLaunchOnce(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 1)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	if _, err := a.refresh(ctx, cs2.Key, 730); err != nil {
		t.Fatal(err)
	}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	_ = ui
	var sent []string
	notify := func(title, body string) { sent = append(sent, title+"|"+body) }
	if !a.Covered(notify) || len(sent) != 1 {
		t.Fatal("first cover at launch sends one notification")
	}
	if a.Covered(notify) || len(sent) != 1 {
		t.Fatal("never repeated in the same session")
	}
	if !strings.Contains(sent[0], "While You Were AFK — Counter-Strike 2") || !strings.Contains(sent[0], "1 new update") || strings.Contains(sent[0], "Saved just now") {
		t.Fatalf("notification text = %q", sent[0])
	}
	// New session, but covered only after the launch window: silent.
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}, {{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Tick(ctx)
	now.add(3 * time.Minute)
	if a.Covered(notify) {
		t.Fatal("no notifications mid-game")
	}
	// Disabled in settings: silent.
	s := a.Settings()
	s.FullscreenNotice = false
	a.SetSettings(s)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}, {{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Tick(ctx)
	if a.Covered(notify) {
		t.Fatal("respects the setting")
	}
}

func TestAwayTimeSurvivesLauncherStampAndEarlySessions(t *testing.T) {
	// Founder's PC: Steam stamps "last played" at launch, and an earlier
	// briefing with no stories recorded a session minutes ago. A game unplayed
	// for over a year must still get the year's news.
	old := it("old", sources.CatPatch, 24*200)
	f := &fakeFetcher{items: []sources.Item{old}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	p.lib = []detect.InstalledGame{{Key: cs2.Key, SteamAppID: 730, LastPlayed: t0.AddDate(-1, -1, 0)}}
	f.mu.Lock()
	f.items = nil // first launch: source had nothing (e.g. wrong window / outage)
	f.mu.Unlock()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	// Steam now says "last played: just now".
	p.lib[0].LastPlayed = now.now()
	now.add(30 * time.Minute)
	f.mu.Lock()
	f.items = []sources.Item{old}
	f.mu.Unlock()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	last := ui.updates[len(ui.updates)-1]
	if last.NewsCount() != 1 || !strings.Contains(last.Headline, "1 year") {
		t.Fatalf("expected the 200-day-old patch and a 1-year headline, got %q stories=%d", last.Headline, last.NewsCount())
	}
}

// Evolution §21: a relaunch soon after, with nothing new, doesn't interrupt;
// news arriving during the background check opens it; the hotkey still works.
func TestQuietRelaunch(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3), it("n", sources.CatNews, 10)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	a.settings.Relaunch = "quiet" // opt-in since 2026-12-07
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	now.add(20 * time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)

	now.add(30 * time.Minute) // relaunch, nothing new
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	shows := len(ui.shows)
	ui.mu.Unlock()
	if shows != 1 {
		t.Fatalf("quiet relaunch must not open the overlay again, shows=%d", shows)
	}
	if a.Metrics().QuietRelaunches != 1 {
		t.Fatal("quiet relaunch counted locally")
	}
	if !a.ShowLast() {
		t.Fatal("the hotkey/tray still opens the briefing")
	}

	// Relaunch again, and this time news arrives during the check: it opens.
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	now.add(10 * time.Minute)
	f.mu.Lock()
	f.items = append(f.items, sources.Item{ID: "x", Title: "Hotfix", URL: "https://example.com/x", Source: "Steam News", Category: sources.CatNews, Published: now.now().Add(-time.Minute)})
	f.mu.Unlock()
	ui.mu.Lock()
	before := len(ui.shows)
	ui.mu.Unlock()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	after := len(ui.shows)
	ui.mu.Unlock()
	if after <= before {
		t.Fatal("news found during a quiet relaunch opens the briefing")
	}

	// Much later (outside the window): normal launch.
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	now.add(6 * time.Hour)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	last := len(ui.shows)
	ui.mu.Unlock()
	if last <= after {
		t.Fatal("a launch hours later opens normally")
	}
}

// Tab indicators: what the player viewed is kept per game across sessions
// (a new App over the same data directory) and flows into the briefing.
func TestViewedPersistsAcrossSessions(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3), it("n", sources.CatNews, 10)}}
	a, ui, p, _ := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	a.Viewed(cs2.Key, []string{"n", "meta:p"})
	a.Viewed("not-a-game", []string{"x"}) // ignored

	st2, err := store.Open(a.Store.Dir())
	if err != nil {
		t.Fatal(err)
	}
	b := New(st2, &fakePoller{}, &fakeUI{upd: make(chan struct{}, 4)}, f)
	// The second app's background writes finish before the temp folder is
	// removed (CI, RC5: "TempDir RemoveAll cleanup: directory not empty").
	t.Cleanup(b.Wait)
	gs := b.state.Games[cs2.Key]
	if gs == nil || gs.Viewed["n"] == 0 || gs.Viewed["meta:p"] == 0 {
		t.Fatalf("viewed marks not kept: %+v", gs)
	}
	br := b.build(cs2, f.items, t0, false, false)
	if !br.Viewed["n"] || !br.IsViewed(briefing.Story{Item: sources.Item{ID: "n"}}) {
		t.Fatal("briefing carries the viewed marks")
	}
}

// Founder 2026-12-07: switching to another game while COD keeps running,
// then COD closing in the background, must not end the new game's session.
func TestSwitchGameThenOldOneCloses(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	other := detect.Game{Key: "steam-1086940", Name: "Baldur's Gate 3", SteamAppID: 1086940, PID: 2, Source: "library"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	now.add(10 * time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: other}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	last := ui.shows[len(ui.shows)-1].GameKey
	hides := ui.hides
	ui.mu.Unlock()
	if last != other.Key {
		t.Fatalf("briefing for the game now played, got %s", last)
	}
	if a.state.Games[cs2.Key].LastEnd.IsZero() {
		t.Fatal("the previous game's session ended at the switch")
	}
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	a.mu.Lock()
	act := a.active
	a.mu.Unlock()
	if act == nil || act.game.Key != other.Key {
		t.Fatal("CS2 closing in the background must not end BG3's session")
	}
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if ui.hides != hides {
		t.Fatal("and must not hide BG3's briefing")
	}
}

// Founder 2026-12-07: "refresh briefing isn't working" while another game
// (COD) kept running: a background update for that game made the app think
// it was on screen, so refreshing the game being viewed did nothing.
func TestRefreshWorksForGameOpenedFromMyGames(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	other := "steam-1086940"
	a.state.Games[other] = &store.GameState{Name: "Baldur's Gate 3", SteamAppID: 1086940, LastStart: t0.Add(-48 * time.Hour)}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui) // cs2's background check updates its briefing
	if !a.ShowGame(other) {
		t.Fatal("My Games opens the other game")
	}
	a.bg.Wait() // v0.71 P0.3: a game with no saved briefing is checked at once
	// A background refresh for the running game arrives meanwhile.
	now.add(5 * time.Minute)
	if _, err := a.refresh(ctx, cs2.Key, 730); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	b := a.buildLocked(cs2, a.active.base, f.items, now.now(), false, false)
	a.mu.Unlock()
	a.present(b, false)

	ui.mu.Lock()
	before := len(ui.updates)
	ui.mu.Unlock()
	a.RefreshNow(ctx, other)
	ui.mu.Lock()
	defer ui.mu.Unlock()
	got := 0
	for _, u := range ui.updates[before:] {
		if u.GameKey == other {
			got++
		}
	}
	if got == 0 {
		t.Fatalf("refresh of the game on screen must update it (updates: %d)", len(ui.updates)-before)
	}
}

// Founder 2026-12-07: "when I launch a game real quickly it doesn't load
// up sometimes". Every launch shows the briefing by default; a quick
// relaunch shows the saved briefing at once (no loading animation).
func TestRelaunchShowsByDefault(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	now.add(5 * time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	now.add(2 * time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if len(ui.shows) != 2 {
		t.Fatalf("a relaunch shows the briefing again, shows=%d", len(ui.shows))
	}
	if ui.shows[1].Animate {
		t.Fatal("a quick relaunch shows the saved briefing at once")
	}
}

func TestMyGamesHidesLauncherMistakes(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.state.Games["local-launcher"] = &store.GameState{Name: "Launcher", LastStart: t0}
	a.state.Games["local-epic-games-launcher"] = &store.GameState{Name: "Epic Games Launcher", LastStart: t0}
	a.state.Games["local-hollow-knight"] = &store.GameState{Name: "Hollow Knight", LastStart: t0}
	a.mu.Lock()
	got := a.myGamesLocked()
	a.mu.Unlock()
	if len(got) != 1 || got[0].Name != "Hollow Knight" {
		t.Fatalf("My Games: %+v", got)
	}
}

func TestMyGamesHidesOldGuessOnceRecognised(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.SteamAppFor = func(key, name string) int {
		if name == "cod25" {
			return 3606480
		}
		return 0
	}
	a.state.Games["local-cod25"] = &store.GameState{Name: "cod25", LastStart: t0}
	a.mu.Lock()
	n := len(a.myGamesLocked())
	a.mu.Unlock()
	if n != 1 {
		t.Fatal("kept until the recognised entry exists")
	}
	a.state.Games["steam-3606480"] = &store.GameState{Name: "Call of Duty: Black Ops 7", SteamAppID: 3606480, LastStart: t0}
	a.mu.Lock()
	got := a.myGamesLocked()
	a.mu.Unlock()
	if len(got) != 1 || got[0].Key != "steam-3606480" {
		t.Fatalf("My Games: %+v", got)
	}
}

// Founder 2026-12-07: "it keeps coming up even when I close it in COD".
// COD hands off between processes, so AFKed sees it stop and start again
// within seconds. A briefing the player closed stays closed; a real quit
// and relaunch still shows it; the hotkey always works.
func TestClosedBriefingStaysClosedOnRedetection(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	shows := func() int { ui.mu.Lock(); defer ui.mu.Unlock(); return len(ui.shows) }
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	now.add(time.Minute)
	a.Dismiss()
	// Process hand-off: stop, then start again 5 s later.
	now.add(30 * time.Second)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	now.add(5 * time.Second)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	if n := shows(); n != 1 {
		t.Fatalf("closed briefing popped back up on re-detection, shows=%d", n)
	}
	if !a.ShowLast() {
		t.Fatal("the hotkey still opens it")
	}
	a.Dismiss()
	// A real quit and relaunch 3 minutes later shows it again.
	now.add(time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	now.add(3 * time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	if n := shows(); n != 3 { // launch, hotkey, relaunch
		t.Fatalf("a real relaunch shows the briefing, shows=%d", n)
	}
}

func TestFamilyHandOffKeepsClosedBriefingClosed(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	a.Family = func(key string) string {
		if key == "steam-1938090" || key == "steam-3606480" {
			return "cod"
		}
		return ""
	}
	ctx := context.Background()
	hq := detect.Game{Key: "steam-1938090", Name: "Call of Duty", SteamAppID: 1938090, PID: 3, Source: "catalog"}
	bo7 := detect.Game{Key: "steam-3606480", Name: "Call of Duty: Black Ops 7", SteamAppID: 3606480, PID: 4, Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: hq}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	a.Dismiss()
	now.add(20 * time.Second)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: bo7}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	n := len(ui.shows)
	ui.mu.Unlock()
	if n != 1 {
		t.Fatalf("COD HQ -> Black Ops 7 with the briefing closed must not reopen it, shows=%d", n)
	}
}

// "We need a solution to finding all games" (founder, 2026-12-07): a game
// AFKed detects but doesn't recognise is looked up on Steam once, in the
// background; the briefing on screen then gets its Steam news.
func TestUnknownGameResolvedOnSteam(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	lookups := 0
	a.SteamResolve = func(_ context.Context, name string) (int, string, error) {
		lookups++
		if name == "STAR WARS Battlefront II" {
			return 1237950, "STAR WARS™ Battlefront™ II", nil
		}
		return 0, "", nil
	}
	ctx := context.Background()
	swbf := detect.Game{Key: "ea-swbf2", Name: "STAR WARS Battlefront II", PID: 7, Source: "library"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: swbf}}}
	a.Tick(ctx)
	a.Wait()
	if gs := a.state.Games[swbf.Key]; gs == nil || gs.SteamAppID != 1237950 || gs.SteamChecked.IsZero() {
		t.Fatalf("resolved and kept: %+v", gs)
	}
	ui.mu.Lock()
	var newsShown bool
	for _, u := range ui.updates {
		newsShown = newsShown || (u.GameKey == swbf.Key && len(u.Stories) > 0)
	}
	ui.mu.Unlock()
	if !newsShown {
		t.Fatal("the briefing on screen gets the Steam news")
	}
	// Next launch: no new lookup, Steam ID used straight away.
	now.add(time.Hour)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: swbf}}}
	a.Tick(ctx)
	now.add(2 * time.Hour)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: swbf}}}
	a.Tick(ctx)
	a.Wait()
	if lookups != 1 {
		t.Fatalf("one lookup per game, got %d", lookups)
	}
	// No exact match: remembered, not retried for 30 days.
	bc2 := detect.Game{Key: "ea-bc2", Name: "Battlefield: Bad Company 2", PID: 8, Source: "library"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: bc2}}}
	a.Tick(ctx)
	a.Wait()
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: bc2}}}
	a.Tick(ctx)
	now.add(24 * time.Hour)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: bc2}}}
	a.Tick(ctx)
	a.Wait()
	if lookups != 2 {
		t.Fatalf("an unmatched game is not looked up again within 30 days, lookups=%d", lookups)
	}
}

func TestFixGameRemembersIdentity(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	a.FixCandidates = func(_ context.Context, q string) ([]briefing.GameRef, error) {
		return []briefing.GameRef{{Key: "steam-3606480", Name: "Call of Duty: Black Ops 7", SteamAppID: 3606480}}, nil
	}
	ctx := context.Background()
	raw := detect.Game{Key: "local-cod25", Name: "cod25", PID: 9, Source: "engine"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: raw}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	first := ui.shows[len(ui.shows)-1]
	ui.mu.Unlock()
	if !first.Unrecognised {
		t.Fatal("no sources, no Steam identity: unrecognised")
	}
	a.FixSearch(ctx, raw.Key, "black ops 7")
	a.Wait()
	ui.mu.Lock()
	got := ui.updates[len(ui.updates)-1]
	ui.mu.Unlock()
	if got.Fix.Query != "black ops 7" || len(got.Fix.Results) != 1 {
		t.Fatalf("results reach the screen: %+v", got.Fix)
	}
	a.FixGame(ctx, raw.Key, got.Fix.Results[0])
	a.Wait()
	ui.mu.Lock()
	last := ui.shows[len(ui.shows)-1]
	ui.mu.Unlock()
	if last.GameKey != "steam-3606480" || last.GameName != "Call of Duty: Black Ops 7" || last.Unrecognised {
		t.Fatalf("switches to the picked game now: %s %q", last.GameKey, last.GameName)
	}
	// Next session: the detected game is the picked one straight away.
	now.add(time.Hour)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: raw}}}
	a.Tick(ctx)
	a.mu.Lock()
	stopped := a.active == nil
	a.mu.Unlock()
	if !stopped {
		t.Fatal("the detected game stopping ends the picked game's session")
	}
	now.add(3 * time.Hour)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: raw}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	again := ui.shows[len(ui.shows)-1]
	ui.mu.Unlock()
	if again.GameKey != "steam-3606480" {
		t.Fatalf("remembered on this PC: %s", again.GameKey)
	}
	a.mu.Lock()
	mg := a.myGamesLocked()
	a.mu.Unlock()
	for _, g := range mg {
		if g.Key == raw.Key {
			t.Fatal("the raw detection is listed under the picked game only")
		}
	}
}

// My Games also lists installed games AFKed already knows about; opening
// one loads its briefing without counting a launch.
func TestMyGamesShowsInstalled(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, _ := newApp(t, f)
	p.lib = []detect.InstalledGame{
		{Key: "steam-730", Name: "Counter-Strike 2", SteamAppID: 730},
		{Key: "steam-1086940", Name: "Baldur's Gate 3", SteamAppID: 1086940},
		{Key: "steam-228980", Name: "Steamworks Common Redistributables", SteamAppID: 228980, Tool: true},
	}
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	a.mu.Lock()
	mg := a.myGamesLocked()
	a.mu.Unlock()
	if len(mg) != 2 || mg[0].Key != cs2.Key || mg[0].Installed || mg[1].Key != "steam-1086940" || !mg[1].Installed {
		t.Fatalf("played first, then installed (no tools): %+v", mg)
	}
	if !a.ShowGame("steam-1086940") {
		t.Fatal("an installed game opens")
	}
	a.Wait()
	ui.mu.Lock()
	var loaded bool
	for _, u := range ui.updates {
		loaded = loaded || (u.GameKey == "steam-1086940" && len(u.Stories) > 0)
	}
	ui.mu.Unlock()
	if !loaded {
		t.Fatal("its briefing loads")
	}
	a.mu.Lock()
	mg = a.myGamesLocked()
	launches := a.state.Games["steam-1086940"].Launches
	a.mu.Unlock()
	if launches != 0 || len(mg) != 2 || !mg[1].Installed {
		t.Fatalf("a look isn't a launch: launches=%d %+v", launches, mg)
	}
}

// CI 2026-12-08: a Steam answer faster than the briefing appearing left the
// screen without news. Instant answers must still reach the screen.
func TestInstantSteamAnswerReachesScreen(t *testing.T) {
	for i := 0; i < 20; i++ {
		f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
		a, ui, p, _ := newApp(t, f)
		a.SteamResolve = func(context.Context, string) (int, string, error) { return 1237950, "x", nil }
		g := detect.Game{Key: "ea-swbf2", Name: "STAR WARS Battlefront II", PID: 7, Source: "library"}
		p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: g}}}
		a.Tick(context.Background())
		a.Wait()
		ui.mu.Lock()
		ok := false
		for _, u := range ui.updates {
			ok = ok || (u.GameKey == g.Key && len(u.Stories) > 0)
		}
		ui.mu.Unlock()
		if !ok {
			t.Fatalf("run %d: news never reached the screen", i)
		}
	}
}

// Product Evolution §4: a story the player read that changes materially is
// badged UPDATED and unread again; §1: "Was this useful?" tunes ranking.
func TestUpdatedStoriesAndFeedback(t *testing.T) {
	p1 := it("p", sources.CatPatch, 3)
	p1.Title, p1.Summary = "Patch 3.2 notes", "Rifles adjusted."
	f := &fakeFetcher{items: []sources.Item{p1, it("n", sources.CatNews, 10)}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	a.Viewed(cs2.Key, []string{"p", "n"})

	// "Was this useful?": yes on the patch, then changed to no.
	a.Feedback(cs2.Key, "p", true)
	if a.state.Useful[sources.CatPatch] != 1 || a.state.Games[cs2.Key].Rated["p"] != 1 {
		t.Fatalf("useful recorded: %+v", a.state.Useful)
	}
	a.Feedback(cs2.Key, "p", false)
	if a.state.Useful[sources.CatPatch] != -1 {
		t.Fatalf("changing an answer replaces it: %d", a.state.Useful[sources.CatPatch])
	}
	a.mu.Lock()
	pref := a.preferencesLocked()
	a.mu.Unlock()
	if pref[sources.CatPatch] != 0 {
		t.Fatalf("not useful lowers that kind of story: %v", pref)
	}

	// The patch notes get edited after the player read them.
	p2 := p1
	p2.Title = "Patch 3.2 notes [Updated]"
	f.mu.Lock()
	f.items = []sources.Item{p2, it("n", sources.CatNews, 10)}
	f.mu.Unlock()
	now.add(10 * time.Minute)
	a.RefreshNow(ctx, cs2.Key)
	ui.mu.Lock()
	last := ui.updates[len(ui.updates)-1]
	ui.mu.Unlock()
	changed, newsChanged := false, false
	for _, s := range last.Stories {
		if s.ID == "p" {
			changed = s.Changed
		}
		if s.ID == "n" {
			newsChanged = s.Changed
		}
	}
	if last.LatestPatch != nil && last.LatestPatch.ID == "p" {
		changed = changed || last.LatestPatch.Changed
	}
	if !changed || newsChanged {
		t.Fatalf("only the edited story is UPDATED (patch %v, news %v)", changed, newsChanged)
	}
}

func TestFeatureSettingsAndReset(t *testing.T) {
	p1 := it("p", sources.CatPatch, 3)
	f := &fakeFetcher{items: []sources.Item{p1}}
	a, ui, p, now := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	waitUpdate(t, a, ui)
	a.Viewed(cs2.Key, []string{"p"})
	a.Feedback(cs2.Key, "p", true)
	s := a.Settings()
	s.HideUpdated, s.HideReadTime = true, true
	a.SetSettings(s)
	p2 := p1
	p2.Title = "Patch notes [Updated]"
	f.mu.Lock()
	f.items = []sources.Item{p2}
	f.mu.Unlock()
	now.add(10 * time.Minute)
	a.RefreshNow(ctx, cs2.Key)
	ui.mu.Lock()
	last := ui.updates[len(ui.updates)-1]
	ui.mu.Unlock()
	if !last.HideReadTime {
		t.Fatal("reading time off reaches the briefing")
	}
	for _, st := range last.Stories {
		if st.Changed {
			t.Fatal("UPDATED off: no story marked changed")
		}
	}
	if last.LatestPatch != nil && last.LatestPatch.Changed {
		t.Fatal("UPDATED off: patch not marked changed")
	}
	a.ResetPersonalization()
	if len(a.state.Useful) != 0 || len(a.state.Games[cs2.Key].Rated) != 0 {
		t.Fatal("reset clears Was this useful? answers")
	}
}

// TestMutedGameTellsThePlayer: founder report 2026-12-08 "it doesn't seem to
// be coming up when I launch call of duty". COD was muted (overlay checkbox
// or tray), and nothing said so. A muted launch now tells the player once
// per run, with how to undo it; still no briefing.
func TestMutedGameTellsThePlayer(t *testing.T) {
	a, ui, p, _ := newApp(t, &fakeFetcher{})
	var told []string
	a.OnMuted = func(_, name string) { told = append(told, name) }
	cod := detect.Game{Key: "steam-1938090", Name: "Call of Duty", Source: "catalog"}
	a.MuteGame(cod.Key)
	ctx := context.Background()
	p.queue = [][]detect.Event{
		{{Type: detect.GameStarted, Game: cod}}, {{Type: detect.GameStopped, Game: cod}},
		{{Type: detect.GameStarted, Game: cod}},
	}
	a.Tick(ctx)
	a.Tick(ctx)
	a.Tick(ctx)
	if len(ui.shows) != 0 {
		t.Fatal("a muted game still gets no briefing")
	}
	if len(told) != 1 || told[0] != "Call of Duty" {
		t.Fatalf("player must be told once per run, got %v", told)
	}
}

// TestUnmuteAndShowFromNotice: clicking the "Briefings are off" notice turns
// that game back on and shows its briefing while it's running (2026-12-08).
func TestUnmuteAndShowFromNotice(t *testing.T) {
	a, ui, p, _ := newApp(t, &fakeFetcher{})
	cod := detect.Game{Key: "steam-1938090", Name: "Call of Duty", Source: "catalog"}
	a.MuteGame(cod.Key)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cod}}}
	a.Tick(ctx)
	if len(ui.shows) != 0 {
		t.Fatal("muted: nothing shown")
	}
	a.UnmuteAndShow(ctx, cod.Key)
	a.Wait()
	if a.MutedCount() != 0 || len(ui.shows) != 1 || ui.shows[0].GameKey != cod.Key {
		t.Fatalf("click must unmute and show COD: muted=%d shows=%d", a.MutedCount(), len(ui.shows))
	}
}

// TestLogExplainsEveryLaunch: founder debug 2026-12-09. The log must say
// whether each launch's briefing was shown, skipped (and why) or closed.
func TestLogExplainsEveryLaunch(t *testing.T) {
	a, _, p, _ := newApp(t, &fakeFetcher{})
	var mu sync.Mutex
	var lines []string
	a.Log = func(f string, x ...any) { mu.Lock(); lines = append(lines, fmt.Sprintf(f, x...)); mu.Unlock() }
	ctx := context.Background()
	val := detect.Game{Key: "riot-valorant", Name: "VALORANT", Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: val}}}
	a.Tick(ctx)
	a.Dismiss()
	a.MuteGame(val.Key)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: val}}, {{Type: detect.GameStarted, Game: val}}}
	a.Tick(ctx)
	a.Tick(ctx)
	a.Wait()
	all := strings.Join(lines, "\n")
	for _, want := range []string{"briefing shown: VALORANT", "briefing closed by the player: VALORANT", "briefings are off for VALORANT"} {
		if !strings.Contains(all, want) {
			t.Errorf("log lacks %q:\n%s", want, all)
		}
	}
}

// TestVideosRefreshDuringPlay: founder 2026-12-09 "it needs to be updating
// videos regularly". During a session the running game is re-checked every
// SessionRefresh; a visible briefing updates in place, a closed one is never
// reopened. Non-Steam games are kept fresh in the background too.
func TestVideosRefreshDuringPlay(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("a", sources.CatNews, 1)}}
	a, ui, p, c := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	calls := f.calls
	a.sessionRefresh(ctx)
	if f.calls != calls {
		t.Fatal("fresh cache: no re-check yet")
	}
	c.add(SessionRefresh + time.Minute)
	f.items = append(f.items, sources.Item{ID: "v", Title: "New video", Kind: "video", Role: "creator", Source: "JGOD", Views: 5000, Published: c.now(), URL: "https://y/v"})
	ui.mu.Lock()
	ups := len(ui.updates)
	ui.mu.Unlock()
	a.sessionRefresh(ctx)
	ui.mu.Lock()
	got := len(ui.updates)
	ui.mu.Unlock()
	if f.calls != calls+1 || got != ups+1 {
		t.Fatalf("stale during play: one re-check and an in-place update (calls %d→%d, updates %d→%d)", calls, f.calls, ups, got)
	}
	a.Dismiss()
	shows := len(ui.shows)
	c.add(SessionRefresh + time.Minute)
	a.sessionRefresh(ctx)
	if len(ui.shows) != shows {
		t.Fatal("a closed briefing must never be reopened by a refresh")
	}
}

// TestPresentingPartner: a presenting partner appears only in preview mode,
// counts one qualified impression per briefing session (refreshes don't
// add more), and clicks are counted locally. Public config: nothing.
func TestPresentingPartner(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("a", sources.CatNews, 1)}}
	a, ui, p, c := newApp(t, f)
	ctx := context.Background()
	var opened []string
	a.Opener = func(u string) error { opened = append(opened, u); return nil }
	a.Partners = sponsor.Builtin() // public build: empty
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	if ui.shows[0].Presenter != nil || len(a.state.Sponsorship) != 0 {
		t.Fatal("public builds show no partner")
	}

	a.Partners = sponsor.Config{Enabled: true, Sponsors: []sponsor.Sponsor{{ID: "partner", Name: "Example Partner", Website: "https://example.com",
		Type: sponsor.TypePresenting, Scope: "global", Enabled: true, Preview: true,
		Placements: map[string]bool{sponsor.PlaceHeader: true, sponsor.PlaceLoading: true, sponsor.PlaceClosing: true}}}}
	a.SponsorPreview = true
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}, {{Type: detect.GameStarted, Game: cs2}}}
	c.add(time.Hour)
	a.Tick(ctx)
	a.Tick(ctx)
	a.Wait()
	last := ui.shows[len(ui.shows)-1]
	if last.Presenter == nil || !last.Presenter.Header || last.Presenter.Label != "Presented by" {
		t.Fatalf("partner in the header: %+v", last.Presenter)
	}
	c.add(SessionRefresh + time.Minute)
	a.sessionRefresh(ctx) // a refresh must not add an impression
	a.ClosingShown()
	a.OpenPresenter("https://example.com")
	a.OpenPresenter("file:///C:/x.exe")
	st := a.state.Sponsorship["partner"]
	if st == nil || st.Qualified != 1 || st.ByGame[cs2.Key] != 1 || st.ByPlace[sponsor.PlaceHeader] != 1 || st.ByPlace[sponsor.PlaceClosing] != 1 || st.Clicks != 1 {
		t.Fatalf("one qualified impression per session, placements and clicks: %+v", st)
	}
	if len(opened) != 1 || opened[0] != "https://example.com" {
		t.Fatalf("only http(s) partner links open: %v", opened)
	}
	if len(a.state.ActiveDays) != 1 {
		t.Fatalf("active day recorded once: %v", a.state.ActiveDays)
	}
}

// TestRefreshKeepsPartner: founder 2026-12-09 "when I hit refresh in the
// partner app preview mythic goes away". The manual refresh built its
// briefings without the presenter; every build path now attaches it.
func TestRefreshKeepsPartner(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("a", sources.CatNews, 1)}}
	a, ui, p, _ := newApp(t, f)
	ctx := context.Background()
	a.Partners = sponsor.Config{Enabled: true, Sponsors: []sponsor.Sponsor{{ID: "partner", Name: "Example Partner", Website: "https://example.com",
		Type: sponsor.TypePresenting, Scope: "global", Enabled: true, Preview: true,
		Placements: map[string]bool{sponsor.PlaceHeader: true, sponsor.PlaceTab: true}}}}
	a.SponsorPreview = true
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	if !a.RefreshNow(ctx, cs2.Key) {
		t.Fatal("refresh should run")
	}
	a.Wait()
	ui.mu.Lock()
	defer ui.mu.Unlock()
	all := append(append([]briefing.Briefing{}, ui.shows...), ui.updates...)
	if len(all) < 2 {
		t.Fatalf("expected the refresh to show/update: %d", len(all))
	}
	for i, b := range all {
		if b.Presenter == nil || !b.Presenter.Tab {
			t.Fatalf("briefing %d lost the partner", i)
		}
	}
}

// TestStartWithGameRunningShowsLoading (founder, 2026-12-11): AFKed started
// while a game is already running (its last start minutes ago, a fresh
// cache) still plays the loading screen and checks; a later quick relaunch
// in the same AFKed session stays instant.
func TestStartWithGameRunningShowsLoading(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, now := newApp(t, f)
	a.state.Games[cs2.Key] = &store.GameState{Name: cs2.Name, SteamAppID: 730, LastStart: now.now().Add(-10 * time.Minute)}
	_ = a.Store.SaveNews(cs2.Key, store.CachedNews{FetchedAt: now.now().Add(-5 * time.Minute), Items: f.items})
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	ui.mu.Lock()
	n, anim := len(ui.shows), len(ui.shows) > 0 && ui.shows[0].Animate
	ui.mu.Unlock()
	if n != 1 || !anim {
		t.Fatalf("first game after AFKed starts: loading screen expected (shows %d, animate %v)", n, anim)
	}
}

// TestMyGamesArtLookup (founder, 2026-12-11: letters instead of game art):
// a game with no known Steam art or logo is looked up once by name (test
// builds under the main game's name) and then shows that art.
func TestMyGamesArtLookup(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	asked := []string{}
	a.SteamResolve = func(ctx context.Context, name string) (int, string, error) {
		asked = append(asked, name)
		if name == "Halo Infinite" {
			return 1240440, name, nil
		}
		return 0, "", nil
	}
	a.state.Games["xbox-halo-insider"] = &store.GameState{Name: "Halo Infinite - Insider", LastStart: t0}
	a.mu.Lock()
	g := a.myGamesLocked()
	a.mu.Unlock()
	if len(g) != 1 || g[0].Art != "" {
		t.Fatalf("no art before the lookup: %+v", g)
	}
	a.lookupArt(context.Background())
	if len(asked) != 1 || asked[0] != "Halo Infinite" {
		t.Fatalf("looked up %v", asked)
	}
	a.mu.Lock()
	g = a.myGamesLocked()
	a.mu.Unlock()
	if g[0].Art != sources.SteamHeader(1240440) {
		t.Fatalf("art after lookup: %q", g[0].Art)
	}
	a.lookupArt(context.Background())
	if len(asked) != 1 {
		t.Fatal("looked up once, not every time")
	}
}

// coversViaFavorites asks the favorite-creators hook from Covers, like the
// real feed fetcher (which lists favorites' channels for the game).
type coversViaFavorites struct{ fakeFetcher }

func (c *coversViaFavorites) Covers(string, int) bool {
	if sources.FavoriteCreators != nil {
		_ = sources.FavoriteCreators()
	}
	return true
}

// TestLaunchWithFavoritesDoesNotFreeze (founder, 2026-12-11: "this version
// isn't working when I launch it"): building a briefing asks every fetcher
// whether it covers the game while holding the app lock; the favorites hook
// must not take that lock again.
func TestLaunchWithFavoritesDoesNotFreeze(t *testing.T) {
	ff := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, _ := newApp(t, ff)
	a.Fetchers = append([]sources.Fetcher{&coversViaFavorites{}}, a.Fetchers...) // asked first, like the feed fetcher
	a.ToggleCreatorFavorite(store.FavCreator{Key: "k", Name: "Xaryu", URL: "https://www.youtube.com/@Xaryu"})
	old := sources.FavoriteCreators
	sources.FavoriteCreators = func() []sources.CreatorRef {
		var out []sources.CreatorRef
		for _, u := range a.FavCreatorURLs() {
			if r, ok := sources.CreatorRefFromURL(u); ok {
				out = append(out, r)
			}
		}
		return out
	}
	defer func() { sources.FavoriteCreators = old }()
	done := make(chan struct{})
	go func() {
		p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
		a.Tick(context.Background())
		a.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("launching a game with a favorite creator froze AFKed (lock taken twice)")
	}
	if got := a.FavCreatorURLs(); len(got) != 1 {
		t.Fatalf("favorites snapshot: %v", got)
	}
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if len(ui.shows) == 0 {
		t.Fatal("the briefing should show")
	}
}

// TestNotifyWhileClosed (handoff 2026-12-11: closed counts as minimized):
// a background check during play that finds new stories while AFKed is
// closed hands them to the overlay's notification path; nothing when muted.
func TestNotifyWhileClosed(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("a", sources.CatNews, 1)}}
	a, ui, p, c := newApp(t, f)
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	a.Dismiss() // the player closed AFKed and kept playing
	c.add(SessionRefresh + time.Minute)
	f.items = append(f.items, it("b", sources.CatPatch, 3))
	a.sessionRefresh(ctx)
	ui.mu.Lock()
	n := len(ui.notifies)
	ui.mu.Unlock()
	if n != 1 {
		t.Fatalf("closed during play: one notification hand-off, got %d", n)
	}
	a.mu.Lock()
	a.settings.MutedGames = map[string]bool{cs2.Key: true}
	a.mu.Unlock()
	c.add(SessionRefresh + time.Minute)
	f.items = append(f.items, it("c", sources.CatPatch, 3))
	a.sessionRefresh(ctx)
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if len(ui.notifies) != 1 {
		t.Fatal("a game with briefings turned off never notifies")
	}
}

type urlRecorder struct{ urls []string }

func (r *urlRecorder) Prefetch(ctx context.Context, urls []string) int {
	r.urls = append(r.urls, urls...)
	return 0
}

// TestAllMyGamesArtIsFetched (founder, 2026-12-11: "still can't see game
// logos"): other games' pictures are downloaded too, not only the one
// being played.
func TestAllMyGamesArtIsFetched(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	rec := &urlRecorder{}
	a.Images = rec
	a.state.Games["steam-24960"] = &store.GameState{Name: "Battlefield: Bad Company 2", SteamAppID: 24960, LastStart: t0}
	a.prefetchImages("steam-730", 730, nil)
	want := sources.SteamHeader(24960)
	for _, u := range rec.urls {
		if u == want {
			return
		}
	}
	t.Fatalf("My Games art not fetched: %v", rec.urls)
}

// TestToolkitPinsStayWithTheGame (v0.71 P0.5; replaces the v0.70 global
// favorites of 2026-12-11): the CurseForge pin showed on CoD, CS2 and Fall
// Guys. Stars and pins belong to the game they were made on; "all WoW
// editions" is the only wider scope, and never crosses families.
func TestToolkitPinsStayWithTheGame(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	wow := []string{"bnet-wow@forever", "bnet-wow@classic", "bnet-wow@retail"}
	a.Resources = func(key string) []resources.Resource {
		if strings.HasPrefix(key, "bnet-wow") {
			return []resources.Resource{{ID: "curseforge-wow", Name: "CurseForge", URL: "https://www.curseforge.com/wow"}, {ID: "icy", Name: "Icy Veins", URL: "https://www.icy-veins.com"}}
		}
		return []resources.Resource{{ID: "wzstats", Name: "WZ Stats", URL: "https://wzstats.gg"}}
	}
	a.ToolServes = func(id, key string) bool { return id != "curseforge-wow" || strings.HasPrefix(key, "bnet-wow") }
	a.ToolEditions = func(id, key string) (string, []string) {
		if id == "curseforge-wow" && strings.HasPrefix(key, "bnet-wow") {
			return "WoW", wow
		}
		return "", nil
	}
	a.state.Games["bnet-wow@forever"] = &store.GameState{Name: "WoW Forever", ResFav: []string{"icy"}} // starred before v0.70
	a.ToggleResourceFavorite("bnet-wow@forever", "curseforge-wow")
	a.ToggleResourcePin("bnet-wow@forever", "curseforge-wow")
	p := a.ResourcePrefs("bnet-wow@forever")
	if !p.Pinned["curseforge-wow"] || !p.Favorites["icy"] || p.Share["curseforge-wow"] != "WoW" || p.AllEditions["curseforge-wow"] {
		t.Fatalf("forever prefs %+v", p)
	}
	// 20 other games: never there.
	others := []string{"steam-1938090@bo7", "steam-730", "steam-1097150", "bnet-wow@retail", "bnet-wow@classic"}
	for i := 0; i < 15; i++ {
		others = append(others, fmt.Sprintf("steam-%d", 100+i))
	}
	for _, k := range others {
		p := a.ResourcePrefs(k)
		ids := map[string]bool{}
		for _, r := range a.ResourcesFor(k) {
			ids[r.ID] = true
		}
		if p.Pinned["curseforge-wow"] || p.Favorites["curseforge-wow"] || (!strings.HasPrefix(k, "bnet-wow") && ids["curseforge-wow"]) || p.Favorites["icy"] {
			t.Errorf("%s shows another game's star or pin: %+v", k, p)
		}
	}
	// "Pin for all WoW editions": Retail and Classic too, CoD still never.
	a.ToggleResourcePinAll("bnet-wow@forever", "curseforge-wow")
	for _, k := range wow {
		if p := a.ResourcePrefs(k); !p.Pinned["curseforge-wow"] || !p.AllEditions["curseforge-wow"] {
			t.Errorf("%s not pinned for all editions: %+v", k, p)
		}
	}
	a.ToggleResourcePinAll("steam-1938090@bo7", "curseforge-wow")
	if a.ResourcePrefs("steam-1938090@bo7").Pinned["curseforge-wow"] {
		t.Error("cross-family pin")
	}
	// Back to this edition only.
	a.ToggleResourcePinAll("bnet-wow@forever", "curseforge-wow")
	if !a.ResourcePrefs("bnet-wow@forever").Pinned["curseforge-wow"] || a.ResourcePrefs("bnet-wow@retail").Pinned["curseforge-wow"] {
		t.Error("this edition only")
	}
	// The render guard: a star saved on the wrong game (old global data) is dropped.
	a.mu.Lock()
	a.state.FavToolsByGame["steam-730"] = []store.FavTool{{ID: "curseforge-wow", Name: "CurseForge", URL: "https://www.curseforge.com/wow"}}
	a.state.PinToolsByGame["steam-730"] = []string{"curseforge-wow"}
	a.mu.Unlock()
	for _, r := range a.ResourcesFor("steam-730") {
		if r.ID == "curseforge-wow" {
			t.Error("guard let a WoW tool onto CS2")
		}
	}
	if a.ResourcePrefs("steam-730").Pinned["curseforge-wow"] {
		t.Error("guard let a WoW pin onto CS2")
	}
}

// TestArtFallbacks: no Steam art → the official page's picture (logo kept
// as the next fallback) and a Steam lookup is still queued.
func TestArtFallbacks(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.BrandLogo = func(string) string { return "https://example.com/logo.svg" }
	a.SteamResolve = func(context.Context, string) (int, string, error) { return 0, "", nil }
	a.Resources = func(string) []resources.Resource {
		return []resources.Resource{{ID: "off", Name: "Fortnite", URL: "https://www.fortnite.com", Credibility: "official"}}
	}
	a.state.Games["epic-fortnite"] = &store.GameState{Name: "Fortnite", LastStart: t0}
	a.mu.Lock()
	g := a.myGamesLocked()
	queued := len(a.artQueue)
	a.mu.Unlock()
	if g[0].Art != "page:https://www.fortnite.com" || g[0].Logo == "" || queued != 1 {
		t.Fatalf("art %q logo %q queued %d", g[0].Art, g[0].Logo, queued)
	}
}

// Founder (2026-12-11): "a setting to where you can have it start
// minimized with the minimized overlay on the screen". With it on, a
// launch opens the small icon (and keeps checking: the update follows);
// the shortcut still opens the full briefing. Off: unchanged.
func TestStartMinimizedSetting(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3), it("n", sources.CatNews, 10)}}
	a, ui0, p, _ := newApp(t, f)
	ui := &miniUI{}
	a.UI = ui
	_ = ui0
	st := a.Settings()
	st.Overlay.StartMini = true
	a.SetSettings(st)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(context.Background())
	ui.mu.Lock()
	minis, shows := len(ui.minis), len(ui.shows)
	ui.mu.Unlock()
	if minis != 1 || shows != 0 {
		t.Fatalf("launch must open the small icon: minis=%d shows=%d", minis, shows)
	}
	a.Wait()
	ui.mu.Lock()
	upd := len(ui.updates)
	ui.mu.Unlock()
	if upd == 0 {
		t.Fatal("the check still runs and updates the icon")
	}
	if !a.ShowLast() {
		t.Fatal("ShowLast")
	}
	ui.mu.Lock()
	shows = len(ui.shows)
	ui.mu.Unlock()
	if shows != 1 {
		t.Fatal("the shortcut / tray still opens the full briefing")
	}
}

// Founder (2026-12-11): Settings › General › "When I exit a game": Keep
// AFKed open (default) or Automatically minimize AFKed. Never closed by a
// game exit; the last game's briefing stays for the shortcut; the next
// launch switches to the new game.
func TestExitGameSetting(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, _, p, now := newApp(t, f)
	ui := &miniUI{}
	a.UI = ui
	ctx := context.Background()
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	now.add(time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	if ui.hides != 0 || ui.minimized != 0 {
		t.Fatalf("default: kept open (hides=%d minimized=%d)", ui.hides, ui.minimized)
	}
	if !a.ToggleLast() {
		t.Fatal("the shortcut still works on the last game's briefing")
	}
	st := a.Settings()
	st.Overlay.ExitMinimize = true
	a.SetSettings(st)
	if !a.Settings().Overlay.ExitMinimize {
		t.Fatal("the preference is saved")
	}
	now.add(time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}}
	a.Tick(ctx)
	a.Wait()
	shows, hidesBefore := len(ui.shows), ui.hides
	now.add(time.Minute)
	p.queue = [][]detect.Event{{{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(ctx)
	if ui.minimized != 1 || ui.hides != hidesBefore {
		t.Fatalf("minimize: the existing small icon (minimized=%d hides=%d)", ui.minimized, ui.hides)
	}
	if shows == 0 {
		t.Fatal("the next launch showed its briefing")
	}
}

// TestBriefingLogoMatchesMyGames (founder, 2026-12-11: "no logo showing
// here but showing in discover and game browser, make sure logos showing
// everywhere"): the briefing takes its pictures from the same Steam app as
// My Games and Discover, including one found by the store lookup, and keeps
// the official brand logo as a fallback when Steam has no logo image.
func TestBriefingLogoMatchesMyGames(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.BrandLogo = func(string) string { return "https://example.com/brand.png" }
	a.state.ArtLookup = map[string]store.ArtLookup{"xbox-halo": {SteamAppID: 1240440}}
	b := a.build(detect.Game{Key: "xbox-halo", Name: "Halo Infinite"}, nil, time.Time{}, false, false)
	if b.Logo != sources.SteamLogo(1240440) || b.Art != sources.SteamHeader(1240440) {
		t.Fatalf("briefing pictures not from the looked-up Steam app: logo %q art %q", b.Logo, b.Art)
	}
	if b.LogoAlt != "https://example.com/brand.png" {
		t.Fatalf("brand logo fallback: %q", b.LogoAlt)
	}
	found := false
	for _, u := range b.ImageURLs() {
		found = found || u == b.LogoAlt
	}
	if !found {
		t.Fatal("the fallback logo is never fetched")
	}
}

// TestMyGamesOneEntryPerHub (v0.71 P0.2): Call of Duty and Black Ops 7
// were two My Games entries; a hub and its titles are one, the one played
// last, and a favorite on either shows on it.
func TestMyGamesOneEntryPerHub(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.GroupKey = func(k string) string {
		if strings.HasPrefix(k, "steam-1938090") {
			return "steam-1938090"
		}
		return k
	}
	a.state.Games["steam-1938090"] = &store.GameState{Name: "Call of Duty", LastStart: t0}
	a.state.Games["steam-1938090@bo7"] = &store.GameState{Name: "Call of Duty: Black Ops 7", LastStart: t0.Add(time.Hour)}
	a.state.Games["steam-730"] = &store.GameState{Name: "Counter-Strike 2", LastStart: t0.Add(-time.Hour)}
	a.state.FavGames = []string{"steam-1938090"}
	a.mu.Lock()
	got := a.myGamesLocked()
	a.mu.Unlock()
	var keys []string
	for _, r := range got {
		if !r.Installed {
			keys = append(keys, r.Key)
		}
	}
	if len(keys) != 2 || keys[0] != "steam-1938090@bo7" || keys[1] != "steam-730" || !got[0].Favorite {
		t.Fatalf("My Games: %v (favorite %v)", keys, got[0].Favorite)
	}
}

// TestTitleScopeAppliesToEverySource (v0.71 P0.2): the briefing's filter
// runs InScope on every item (Steam News included), not only on videos.
func TestTitleScopeAppliesToEverySource(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.InScope = func(key string, it sources.Item) bool { return !strings.Contains(it.Title, "MW4") }
	got := a.onTopic("steam-1938090@bo7", []sources.Item{
		{Title: "Black Ops 7 patch notes", Source: "steam-news"},
		{Title: "MW4 beta dates", Source: "steam-news"},
	})
	if len(got) != 1 || got[0].Title != "Black Ops 7 patch notes" {
		t.Fatalf("%+v", got)
	}
}

// TestStaleBriefingRefreshesOnOpen (v0.71 P0.3): Fortnite opened from My
// Games with a 23 h-old saved briefing showed it and never checked again.
// It shows at once, marked as checking, and refreshes in the background.
func TestStaleBriefingRefreshesOnOpen(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{{ID: "n1", Title: "Fresh news", Published: t0, Source: "steam-news"}}}
	a, ui, _, now := newApp(t, f)
	key := "steam-730"
	a.state.Games[key] = &store.GameState{Name: "Counter-Strike 2", SteamAppID: 730, Shown: map[string]int64{}, LastEnd: t0.Add(-48 * time.Hour)}
	_ = a.Store.SaveNews(key, store.CachedNews{FetchedAt: now.now().Add(-23 * time.Hour)})
	if !a.ShowGame(key) {
		t.Fatal("opens")
	}
	ui.mu.Lock()
	shown := ui.shows[len(ui.shows)-1]
	ui.mu.Unlock()
	if shown.State != briefing.StateLoading && shown.State != briefing.StateRefreshing {
		t.Errorf("shown as state %d, want checking", shown.State)
	}
	a.bg.Wait()
	if f.n() == 0 {
		t.Fatal("no background check for a 23 h-old briefing")
	}
	if c := a.Store.LoadNews(key); c == nil || now.now().Sub(c.FetchedAt) > time.Minute {
		t.Error("the saved briefing's time didn't update")
	}
	// Opened again right away: fresh, no second check.
	n := f.n()
	a.ShowGame(key)
	a.bg.Wait()
	if f.n() != n {
		t.Error("a fresh briefing was checked again")
	}
}

// TestCatalogGameIsRecognised (v0.71 P0.3): Fall Guys has no Steam app and
// no readable feed; it's still the right game, so no "Not the right game?".
func TestCatalogGameIsRecognised(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.CatalogGame = func(key string) (string, int, bool) { return "Fall Guys", 0, key == "epic-fallguys" }
	g := detect.Game{Key: "epic-fallguys", Name: "Fall Guys", Source: "catalog"}
	a.mu.Lock()
	b := a.buildLocked(g, nil, nil, time.Time{}, false, false)
	a.mu.Unlock()
	if b.Unrecognised {
		t.Error("Fall Guys shown as an unrecognised game")
	}
	g2 := detect.Game{Key: "local-some-tool", Name: "Some Tool", Source: "engine"}
	a.mu.Lock()
	b2 := a.buildLocked(g2, nil, nil, time.Time{}, false, false)
	a.mu.Unlock()
	if !b2.Unrecognised {
		t.Error("an unknown game should still offer \"Not the right game?\"")
	}
}

// TestLaunchXPAfterFiveMinutes (v0.71 P0.4): a launch earns XP only once
// the game has run 5 minutes; opening and closing a game earns nothing.
func TestLaunchXPAfterFiveMinutes(t *testing.T) {
	a, _, p, now := newApp(t, &fakeFetcher{})
	a.xpInitLocked()
	gl := func() int { return a.state.XP.DayCount[string(xp.GameLaunch)] }
	g := detect.Game{Key: "steam-730", Name: "Counter-Strike 2", SteamAppID: 730, PID: 1, Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: g}}}
	a.Tick(context.Background())
	if gl() != 0 {
		t.Fatal("launch paid at once")
	}
	now.add(4 * time.Minute)
	a.Tick(context.Background())
	if gl() != 0 {
		t.Fatal("launch paid before 5 minutes")
	}
	now.add(time.Minute + time.Second)
	a.Tick(context.Background())
	a.Tick(context.Background())
	if gl() != 1 {
		t.Fatalf("launch after 5 minutes: %d", gl())
	}
}

// TestTimeToPlayXPAfterTenSeconds: Time to Play on a briefing seen for
// less than 10 s earns nothing.
func TestTimeToPlayXPAfterTenSeconds(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{{ID: "n1", Title: "Patch notes", Published: t0, Source: "steam-news"}}}
	a, ui, p, now := newApp(t, f)
	g := detect.Game{Key: "steam-730", Name: "Counter-Strike 2", SteamAppID: 730, PID: 1, Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: g}}}
	a.Tick(context.Background())
	waitUpdate(t, a, ui)
	ttp := func() int { return a.state.XP.DayCount[string(xp.TimeToPlay)] }
	now.add(3 * time.Second)
	a.Dismiss()
	if ttp() != 0 {
		t.Fatal("Time to Play after 3 s paid")
	}
	a.ShowLast()
	now.add(11 * time.Second)
	a.Dismiss()
	if ttp() != 1 {
		t.Fatalf("Time to Play after 11 s: %d", ttp())
	}
}

// TestIncompleteBuildEarnsNothing: an empty or incomplete build (the
// v0.69 "(copy)" of an empty TTK build) is never a useful action.
func TestIncompleteBuildEarnsNothing(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	a.mu.Lock()
	a.xpInitLocked()
	before := a.state.XP.Lifetime + a.state.XP.Carry
	a.mu.Unlock()
	a.UseTool("ttk", "steam-1938090@bo7")
	b := a.SaveBuild(buildlab.Build{Name: "My ttk calculator", Game: "steam-1938090@bo7", Tool: "ttk"})
	a.SaveBuild(buildlab.Build{Name: "My ttk calculator (copy)", Game: "steam-1938090@bo7", Tool: "ttk"})
	if b.Status == buildlab.Valid {
		t.Fatalf("an empty build is valid: %+v", b)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if got := a.state.XP.Lifetime + a.state.XP.Carry; got != before {
		t.Fatalf("empty builds earned %d XP", got-before)
	}
}

// TestCheckingAlwaysResolves (audit 2026-12-14 P1-6): Elden Ring and BG3
// opened from My Games while the background sweep was already checking
// them stayed on "Checking what changed…". The shown briefing resolves to
// the sweep's result once it ends.
func TestCheckingAlwaysResolves(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	a, ui, p, _ := newApp(t, f)
	const bg3 = "steam-1086940"
	p.lib = []detect.InstalledGame{{Key: bg3, Name: "Baldur's Gate 3", SteamAppID: 1086940}}
	a.mu.Lock()
	a.refreshing = map[string]bool{bg3: true} // the sweep is checking it
	a.mu.Unlock()
	if !a.ShowGame(bg3) {
		t.Fatal("an installed game opens")
	}
	ui.mu.Lock()
	shown := ui.shows[len(ui.shows)-1].State
	ui.mu.Unlock()
	if shown != briefing.StateLoading && shown != briefing.StateRefreshing {
		t.Fatalf("opens as checking first, got %v", shown)
	}
	time.Sleep(150 * time.Millisecond)
	if err := a.Store.SaveNews(bg3, store.CachedNews{FetchedAt: a.Now(), Items: f.items}); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	delete(a.refreshing, bg3) // the sweep ends
	a.mu.Unlock()
	a.Wait()
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if len(ui.updates) == 0 {
		t.Fatal("the checking briefing was never replaced")
	}
	last := ui.updates[len(ui.updates)-1]
	if last.State == briefing.StateLoading || last.State == briefing.StateRefreshing || len(last.Stories) == 0 {
		t.Fatalf("still checking: state %v, %d stories", last.State, len(last.Stories))
	}
}

type progFetcher struct{ fakeFetcher }

func (f *progFetcher) Fetch(ctx context.Context, key string, id int) ([]sources.Item, error) {
	if p := sources.ProgressFrom(ctx); p != nil {
		p.Add(2)
		p.Step()
		p.Step()
	}
	return f.fakeFetcher.Fetch(ctx, key, id)
}

type progUI struct {
	*fakeUI
	mu    sync.Mutex
	steps []string
}

func (p *progUI) Progress(key string, done, total int) {
	p.mu.Lock()
	p.steps = append(p.steps, fmt.Sprintf("%s %d/%d", key, done, total))
	p.mu.Unlock()
}

// TestFirstOpenShowsProgress (audit 2026-12-14 P1-13): a game opened from
// search for the first time shows the loading screen at once and its
// progress bar moves as each source is checked, as on launch.
func TestFirstOpenShowsProgress(t *testing.T) {
	f := &progFetcher{fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}}
	a, ui, p, _ := newApp(t, &f.fakeFetcher)
	a.Fetchers = []sources.Fetcher{f}
	pu := &progUI{fakeUI: ui}
	a.UI = pu
	p.lib = []detect.InstalledGame{{Key: "steam-252950", Name: "Rocket League", SteamAppID: 252950}}
	if !a.ShowGame("steam-252950") {
		t.Fatal("opens")
	}
	a.Wait()
	pu.mu.Lock()
	defer pu.mu.Unlock()
	var done, total int
	if len(pu.steps) > 0 {
		fmt.Sscanf(pu.steps[len(pu.steps)-1], "steam-252950 %d/%d", &done, &total)
	}
	if len(pu.steps) < 2 || done == 0 || done != total {
		t.Fatalf("progress %v", pu.steps)
	}
}

type countingImages struct {
	mu   sync.Mutex
	urls []string
}

func (r *countingImages) Prefetch(ctx context.Context, urls []string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.urls = append(r.urls, urls...)
	return len(urls)
}

// TestShowGameFetchesThumbnails (founder, 2026-12-14): Elden Ring opened
// from search (its cache recent, so no refresh) showed blank video
// thumbnails until a refresh; opening it now fetches them, Shorts past
// the 40 newest stories included, and redraws.
func TestShowGameFetchesThumbnails(t *testing.T) {
	a, ui, _, _ := newApp(t, &fakeFetcher{})
	rec := &countingImages{}
	a.Images = rec
	key := "steam-1245620"
	a.state.Games[key] = &store.GameState{Name: "ELDEN RING", SteamAppID: 1245620, Shown: map[string]int64{}}
	var items []sources.Item
	for i := 0; i < 50; i++ {
		items = append(items, sources.Item{ID: fmt.Sprint("n", i), Title: fmt.Sprint("News ", i), URL: fmt.Sprint("https://example.com/", i), Published: a.Now().Add(-time.Duration(i) * time.Minute)})
	}
	short := sources.Item{ID: "s", Title: "Who is Ensha? | Lore Shorts", URL: "https://www.youtube.com/shorts/Y9zzGCslnag", Image: "https://i2.ytimg.com/vi/Y9zzGCslnag/hqdefault.jpg", Published: a.Now().Add(-5 * time.Hour)}
	items = append(items, short)
	if err := a.Store.SaveNews(key, store.CachedNews{FetchedAt: a.Now(), Items: items}); err != nil {
		t.Fatal(err)
	}
	if !a.ShowGame(key) {
		t.Fatal("not shown")
	}
	a.bg.Wait()
	rec.mu.Lock()
	got := strings.Join(rec.urls, " ")
	rec.mu.Unlock()
	if !strings.Contains(got, short.Image) {
		t.Fatalf("the Short's thumbnail wasn't fetched: %s", got)
	}
	ui.mu.Lock()
	n := len(ui.updates)
	ui.mu.Unlock()
	if n == 0 {
		t.Fatal("the briefing isn't redrawn once its pictures arrive")
	}
}

// TestHotkeyHideEarnsNothingAndSaysHowBack (v0.92 QA B89, 2026-12-15):
// the shortcut's close isn't Time to Play, and the player is told how to
// bring the briefing back.
func TestHotkeyHideEarnsNothingAndSaysHowBack(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{{ID: "n1", Title: "Patch notes", Published: t0, Source: "steam-news"}}}
	a, ui, p, now := newApp(t, f)
	g := detect.Game{Key: "steam-730", Name: "Counter-Strike 2", SteamAppID: 730, PID: 1, Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: g}}}
	a.Tick(context.Background())
	waitUpdate(t, a, ui)
	var told string
	HiddenNotifier = func(title, body string) { told = body }
	defer func() { HiddenNotifier = nil }()
	now.add(30 * time.Second)
	a.ToggleLast()
	if n := a.state.XP.DayCount[string(xp.TimeToPlay)]; n != 0 {
		t.Fatalf("the hotkey's close paid Time to Play (%d)", n)
	}
	if !strings.Contains(told, "Alt+Shift+A") {
		t.Fatalf("no way back said: %q", told)
	}
}

// TestRefreshAfterCloseEndsTheLoadingScreen (founder, 2026-12-15): the
// briefing was closed, then Refresh was pressed on the overlay; the check
// must still answer, or the loading screen never ends.
func TestRefreshAfterCloseEndsTheLoadingScreen(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{{ID: "n1", Title: "Patch notes", Published: t0, Source: "steam-news"}}}
	a, ui, p, _ := newApp(t, f)
	g := detect.Game{Key: "steam-730", Name: "Counter-Strike 2", SteamAppID: 730, PID: 1, Source: "catalog"}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: g}}}
	a.Tick(context.Background())
	waitUpdate(t, a, ui)
	a.Dismiss() // closed by the player
	count := func() int { ui.mu.Lock(); defer ui.mu.Unlock(); return len(ui.updates) }
	n := count()
	a.RefreshFromOverlay(context.Background(), "steam-730")
	if count() <= n {
		t.Fatal("Refresh after a close showed nothing: the loading screen would never end")
	}
}

// QA v0.94.9 to v0.95.1-RC3: after AFKed restarted, the tray's "Open
// latest briefing" did nothing until a game launched. It now opens the
// game played last, from the cache.
func TestShowLastAfterRestart(t *testing.T) {
	dir := t.TempDir()
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3)}}
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ui := &fakeUI{upd: make(chan struct{}, 4)}
	p := &fakePoller{}
	a := New(st, p, ui, f)
	c := &clock{t: t0}
	a.Now = c.now
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cs2}}, {{Type: detect.GameStopped, Game: cs2}}}
	a.Tick(context.Background())
	a.Wait()
	c.t = c.t.Add(10 * time.Minute)
	a.Tick(context.Background())
	a.Wait()
	// Restart: a new App on the same data, nothing shown yet.
	st2, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ui2 := &fakeUI{upd: make(chan struct{}, 4)}
	a2 := New(st2, &fakePoller{}, ui2, f)
	a2.Now = c.now
	t.Cleanup(a2.Wait)
	if !a2.ShowLast() {
		t.Fatal("Open latest briefing did nothing after a restart")
	}
	a2.Wait()
	ui2.mu.Lock()
	defer ui2.mu.Unlock()
	if len(ui2.shows) == 0 || ui2.shows[len(ui2.shows)-1].GameKey != cs2.Key {
		t.Fatalf("shows %d, want Counter-Strike 2's briefing", len(ui2.shows))
	}
}
