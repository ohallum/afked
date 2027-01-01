// Package app is AFKed's orchestrator: it turns game start/stop events
// into briefings, keeps the local cache fresh, and records local state. It
// has no OS dependencies; the Windows shell plugs in through UI and Opener.
package app

import (
	"afked/internal/arcade"
	"afked/internal/intel"
	"afked/internal/layout"
	"afked/internal/notify"
	"afked/internal/personality"
	"afked/internal/resources"
	"afked/internal/safe"
	"afked/internal/sponsor"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"afked/internal/briefing"
	"afked/internal/buildlab"
	"afked/internal/catalog"
	"afked/internal/detect"
	"afked/internal/images"
	"afked/internal/sources"
	"afked/internal/store"
	"afked/internal/xp"
)

// UI is the overlay. Implementations must be safe to call from any goroutine.
type UI interface {
	Show(b briefing.Briefing)   // display a new briefing (top-right, no focus steal)
	Update(b briefing.Briefing) // replace content of a visible briefing, keep scroll
	Hide()                      // close the overlay
}

// ProgressUI is optionally implemented by the overlay: it shows a loading
// bar that fills as the launch briefing's sources are checked.
type ProgressUI interface {
	Progress(gameKey string, done, total int)
}

// Poller is the game watcher.
type Poller interface {
	Poll(now time.Time) []detect.Event
	Library(now time.Time) []detect.InstalledGame
}

// SponsorProvider supplies at most one sponsored card for a game. It must
// work locally (e.g. from a cached, signed sponsor file); no per-user ad
// requests or tracking. nil = no sponsored content.
type SponsorProvider interface {
	Pick(gameKey string, steamAppID int, now time.Time) *sources.Item
}

// App wires everything together.
type App struct {
	// TopVideoData: the current video data file (nil when none yet). Cached
	// videos it no longer lists are left out of every cache read (loadNews).
	TopVideoData func() []byte
	// GUIResources: the process's GDI and USER object counts, logged with each
	// briefing (QA v0.94.0 B136: native crashes after ~10 games).
	GUIResources func() string

	footers     map[string]personality.FooterCopy // per game, see pickFooterLocked
	favURLs     atomic.Pointer[[]string]          // favorite creators' URLs, lock-free (see FavCreatorURLs)
	artQueue    map[string]string                 // My Games entries awaiting a Steam art lookup (a.mu)
	sawGame     bool                              // a game was detected since AFKed started (a.mu)
	last        briefing.Briefing                 // most recent briefing (for the hotkey after the game closed)
	lastVisible bool
	// onScreen: the game whose briefing the overlay is showing ("" when
	// hidden). Another game can run in the background meanwhile.
	onScreen      string
	onScreenSince time.Time
	// dismissed: when the player last closed each game's briefing. A
	// re-detection soon after (COD handing off between its processes)
	// must not bring it back (founder, 2026-12-07).
	dismissed map[string]time.Time
	// fix: "Which game is this?" searches by detected game key.
	fix        map[string]briefing.FixSearch
	refreshing map[string]bool // manual refreshes in flight (one per game)
	// showCancel stops the background checks started for the game opened
	// before this one (founder, 2026-12-14: briefing ten games in a row
	// left ten refreshes competing with the one on screen).
	showCancel context.CancelFunc
	arcadeRec  *arcade.Records // AFK Arcade records (arcade.json), loaded on first use
	// tabNote: the last tab line logged per game; snapAt: when its shown
	// snapshot was last written (a.mu).
	tabNote  map[string]string
	snapAt   map[string]time.Time
	Store    *store.Store
	Watcher  Poller
	Fetchers []sources.Fetcher
	Sponsors SponsorProvider // optional; off until a sponsor source exists
	// OnMuted is told (once per game per run) that a game with briefings
	// turned off just started, so the player learns why nothing appeared
	// and how to undo it (founder report 2026-12-08: COD had been muted
	// and the overlay "stopped coming up"). nil = silent.
	OnMuted    func(key, gameName string)
	mutedNoted map[string]bool
	// Partners: the local sponsorship config (sponsor.Builtin(); empty and
	// off in public builds). SponsorPreview shows preview-only partners.
	Partners       sponsor.Config
	SponsorPreview bool
	// OffTopic reports a creator video clearly about another game (catalog;
	// nil = keep everything).
	OffTopic func(key, title string) bool
	// Relevant: the shared relevance step (sources.Relevant); when set it
	// replaces OffTopic, InScope and the title filter.
	Relevant func(key, edition string, chosen []string, items []sources.Item) []sources.Item
	// GameStatus: the catalog's curated status line for a game (nil: none).
	GameStatus func(key string) *catalog.GameStatus
	// InScope keeps a hub title's own stories (v0.71 P0.2: Black Ops 7
	// never shows Modern Warfare 4 news). nil: everything is in scope.
	InScope func(key string, it sources.Item) bool
	// GroupKey: the game a key belongs to in My Games (a hub's titles are
	// one entry: v0.71 P0.2). nil: the key itself.
	GroupKey func(key string) string
	// GameTags returns a game's catalog tags (category sponsorships).
	GameTags func(key string) []string
	// Discover suggests similar games (local catalog; nil = off).
	Discover func(gameKey string) []intel.Suggestion
	// Profile returns the player's local profile (nil = none shown).
	Profile func() briefing.Profile
	// Images prefetches thumbnails into the local cache (nil = off).
	Images interface {
		Prefetch(ctx context.Context, urls []string) int
	}
	UI     UI
	Opener func(url string) error
	Now    func() time.Time
	Log    func(format string, args ...any)

	PollEvery  time.Duration
	CacheFresh time.Duration // skip network refresh if cache is newer than this
	// Tags returns a game's genre tags (catalog) for contextual categories.
	Tags func(key string) []string
	// NetworkUp reports whether Windows has an internet connection (nil =
	// unknown). Lets the footer say "You're offline" honestly.
	NetworkUp func() bool
	// Terms returns a game's identifying words and other games' names
	// (cross-game quality gate).
	Terms func(key string) (terms, other []string)
	// Subreddits returns a game's subreddits (catalog), for link-out discovery.
	Subreddits func(key string) []string
	// Communities returns a game's verified official community servers.
	Communities func(key string) []briefing.Link
	// Resources: the toolkit for a game key ("game" or "game@edition").
	Resources func(key string) []resources.Resource
	// Edge: AFKed's static edge (v0.71 PR-6c), read first when the
	// "edge" flag is on; any failure falls back to the direct sources.
	Edge sources.Fetcher
	// ToolServes: whether a starred or pinned resource may show on a game
	// (P0.5: no cross-family pins; nil: always). ToolEditions: the edition
	// keys a resource serves when it can be pinned for all of them, and
	// their family name ("WoW").
	ToolServes   func(id, key string) bool
	toolWarned   map[string]bool // guard warnings already logged (a.mu)
	pulses       notify.Pulses   // small-icon pulses this hour (a.mu; P0.8 cap)
	ToolEditions func(id, key string) (family string, keys []string)
	// MetaStats: permitted statistics for a game (Meta V2), cached.
	MetaStats func(key string) *briefing.MetaStats
	// Family: a game's family in the catalog ("cod"), "" = none.
	Family func(key string) string
	// FixCandidates searches AFKed's catalog and Steam for "Which game is
	// this?" (the player's query).
	FixCandidates func(ctx context.Context, q string) ([]briefing.GameRef, error)
	// SteamResolve looks a game up on Steam by name (exact match only):
	// app ID and store name, 0 when none.
	SteamResolve func(ctx context.Context, name string) (int, string, error)
	// SteamAppFor: the catalog's Steam app ID for a game launched
	// elsewhere (0 = none), for its art in My Games.
	SteamAppFor func(key, name string) int
	// CatalogGame: a catalog game's name and Steam ID (Discover: open a
	// suggested game's briefing even when it isn't installed).
	CatalogGame func(key string) (name string, steamAppID int, ok bool)
	// CatalogAlias: a catalog game's real name when name is one of its
	// aliases or launcher codes ("cod25" → "Call of Duty: Black Ops 7").
	CatalogAlias func(name string) (realName string, ok bool)
	// BrandLogo: official logo URL for games without Steam art.
	BrandLogo func(key string) string
	// EntityIcons: official icons by entity name for a game, cached.
	EntityIcons func(key string) map[string]string
	// ClassBuilds: top players' builds for an exact edition, cached.
	ClassBuilds func(key string) *briefing.ClassBuilds
	// IntelProfile: the game's intelligence profile (ADR-0021).
	IntelProfile func(key string) *catalog.IntelProfile
	// Version: AFKed's version; OriginalRoster: the launch game list
	// (XP legacy cosmetics, local history only).
	Version        string
	OriginalRoster map[string]bool
	SkipLoading    time.Duration // no loading screen if the cache is newer than this
	RelaunchWindow time.Duration // Evolution §21: a relaunch this soon with nothing new stays quiet
	FetchTimeout   time.Duration
	Sleep          func(ctx context.Context, d time.Duration) // for staggered prefetch; overridable in tests

	bg       sync.WaitGroup // background refreshes; waited on at shutdown
	mu       sync.Mutex
	paused   bool // tray "Pause briefings" (until resumed or restart)
	settings store.Settings
	state    *store.State
	lastGain xpGain
	library  *buildlab.Library
	active   *session
}

type session struct {
	started  time.Time
	notified bool
	game     detect.Game
	base     *store.GameState // snapshot before this launch: defines "new"
	current  briefing.Briefing
	visible  bool
	copy     personality.Copy
	newGame  bool
	quiet    bool // relaunch with nothing new: not shown unless news arrives
	held     bool // closed by the player moments ago: never reopens by itself
	// sponsorCounted: this session's qualified sponsor impression is in.
	sponsorCounted bool
	// launchPaid: this session's launch XP is in (after LaunchXPAfter).
	launchPaid bool
}

// LaunchXPAfter: a launch earns XP once the game has run this long (v0.71
// P0.4: real play, not a game opened and closed).
const LaunchXPAfter = 5 * time.Minute

// BriefXPAfter: Time to Play earns XP when the briefing was on screen at
// least this long (v0.71 P0.4).
const BriefXPAfter = 10 * time.Second

// New creates an App with production defaults.
func New(st *store.Store, w Poller, ui UI, fetchers ...sources.Fetcher) *App {
	a := &App{
		Store: st, Watcher: w, UI: ui, Fetchers: fetchers,
		Now:            time.Now,
		Log:            func(string, ...any) {},
		Opener:         func(string) error { return nil },
		PollEvery:      2 * time.Second,
		CacheFresh:     20 * time.Minute,
		SkipLoading:    0, // founder: the animation on every launch
		RelaunchWindow: 3 * time.Hour,
		FetchTimeout:   8 * time.Second,
		Sleep: func(ctx context.Context, d time.Duration) {
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
		},
		settings: st.LoadSettings(),
		state:    st.LoadState(),
	}
	a.snapFavsLocked() // not shared yet: no lock needed
	return a
}

// Settings returns a copy of the current settings.
func (a *App) Settings() store.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

// SetSettings saves new settings.
func (a *App) SetSettings(s store.Settings) {
	a.mu.Lock()
	a.settings = s
	a.mu.Unlock()
	if err := a.Store.SaveSettings(s); err != nil {
		a.Log("save settings: %v", err)
	}
}

// Run polls for games until ctx is cancelled. Cost when idle: one process
// snapshot and one registry read every PollEvery.
func (a *App) Run(ctx context.Context) {
	a.xpAppStart()
	safe.Go("a.prefetchLoop", func() { a.prefetchLoop(ctx) })
	t := time.NewTicker(a.PollEvery)
	defer t.Stop()
	for {
		a.Tick(ctx)
		select {
		case <-ctx.Done():
			a.Wait()
			a.saveState()
			return
		case <-t.C:
		}
	}
}

// Wait blocks until background refreshes finish.
func (a *App) Wait() { a.bg.Wait() }

// Tick performs one poll and handles resulting events.
func (a *App) Tick(ctx context.Context) {
	for _, ev := range a.Watcher.Poll(a.Now()) {
		switch ev.Type {
		case detect.GameStarted:
			a.onStart(ctx, a.aliased(ev.Game))
		case detect.GameStopped:
			a.onStop(a.aliased(ev.Game))
		}
	}
	a.payLaunch()
}

// payLaunch: the running game has been played LaunchXPAfter: its launch
// earns XP now (once per session; the rules allow one per game per day).
func (a *App) payLaunch() {
	a.mu.Lock()
	s := a.active
	if s == nil || s.launchPaid || a.Now().Sub(s.started) < LaunchXPAfter {
		a.mu.Unlock()
		return
	}
	s.launchPaid = true
	g := s.game
	r := a.awardLocked(xp.Event{ID: fmt.Sprintf("launch:%s:%d", g.Key, s.started.Unix()), Kind: xp.GameLaunch, Game: g.Key})
	a.mu.Unlock()
	if r.XP+r.Bonus > 0 || len(r.Unlocked) > 0 || len(r.Achievements) > 0 {
		a.saveState()
		if u, ok := a.UI.(XPUI); ok {
			u.XPChanged()
		}
	}
}

func cloneGame(g *store.GameState) *store.GameState {
	if g == nil {
		return nil
	}
	c := *g
	c.Shown = make(map[string]int64, len(g.Shown))
	for k, v := range g.Shown {
		c.Shown[k] = v
	}
	return &c
}

func (a *App) hasSource(g detect.Game) bool {
	for _, f := range a.Fetchers {
		if sources.Covers(f, g.Key, g.SteamAppID) {
			return true
		}
	}
	return false
}

func (a *App) onStart(ctx context.Context, g detect.Game) {
	now := a.Now()
	a.mu.Lock()
	gs := a.state.Games[g.Key]
	base := cloneGame(gs)
	newGame := gs == nil
	if gs == nil {
		gs = &store.GameState{Name: g.Name, SteamAppID: g.SteamAppID, FirstSeen: now, Shown: map[string]int64{}}
		a.state.Games[g.Key] = gs
	}
	if gs.AwaySince.IsZero() && len(gs.Shown) == 0 {
		gs.AwaySince = a.launcherLastPlayed(g.Key, now)
		if base != nil {
			base.AwaySince = gs.AwaySince
		}
	}
	// Steam identity found earlier for a game detection doesn't know.
	if g.SteamAppID == 0 && gs.SteamAppID != 0 {
		g.SteamAppID = gs.SteamAppID
	}
	gs.Name, gs.LastStart, gs.LookOnly = g.Name, now, false
	if g.SteamAppID != 0 {
		gs.SteamAppID = g.SteamAppID
	}
	lookup := g.SteamAppID == 0 && g.Source != "player" && a.SteamResolve != nil &&
		(gs.SteamChecked.IsZero() || now.Sub(gs.SteamChecked) > steamRecheck)
	gs.Launches++
	a.state.Metrics.GameLaunches++
	// AFKed XP: a detected launch (once per game per day); the first one
	// with AFKed is a one-time bonus.
	if gs.Launches == 1 {
		a.awardLocked(xp.Event{ID: "first:" + g.Key, Kind: xp.FirstLaunch, Game: g.Key})
	}
	// The launch's XP waits until the game has run LaunchXPAfter (Tick):
	// rule 3, real play only.
	prevKey, prevVisible := "", false
	if a.active != nil {
		prevKey, prevVisible = a.active.game.Key, a.active.visible
	}
	// The player moved on to this game while another was still running:
	// that game's session ends here.
	if a.active != nil && a.active.game.Key != g.Key {
		if prev := a.state.Games[a.active.game.Key]; prev != nil {
			prev.LastEnd = now
		}
	}
	muted := a.settings.MutedGames[g.Key] || a.paused
	cp := personality.Default().Pick(g.Name, newGame, a.state.RecentPhrases, now, nil)
	a.state.RecentPhrases = personality.Remember(a.state.RecentPhrases, cp.IDs, 60)
	a.pickFooterLocked(g.Key)
	a.active = &session{game: g, base: base, started: now, copy: cp, newGame: newGame}
	a.mu.Unlock()
	a.Log("game started: %s (%s via %s)", g.Name, g.Key, g.Source)
	if lookup && !a.hasSource(g) {
		// Started once the briefing is on screen (deferred to the end of
		// onStart): a fast answer then refreshes what the player sees.
		defer func() {
			a.bg.Add(1)
			safe.Go("app.go:402", func() {
				defer a.bg.Done()
				a.resolveSteam(ctx, g)
			})
		}()
	}

	if muted {
		tell := false
		a.mu.Lock()
		off := a.settings.MutedGames[g.Key]
		paused := a.paused
		if !paused && off && !a.mutedNoted[g.Key] {
			if a.mutedNoted == nil {
				a.mutedNoted = map[string]bool{}
			}
			a.mutedNoted[g.Key], tell = true, true
		}
		a.mu.Unlock()
		if paused && !off {
			a.Log("AFKed is paused: %s not shown", g.Name)
		}
		if off {
			a.Log("briefings are off for %s (turned off by the player): not shown", g.Name)
		}
		if tell && a.OnMuted != nil {
			a.OnMuted(g.Key, g.Name)
		}
		a.saveState()
		return
	}

	// 1) Show immediately from cache, so the briefing appears while the game
	//    is still loading. 2) Refresh in the background and update in place.
	var cached []sources.Item
	var cachedAt time.Time
	fresh := false
	if c := a.loadNews(g.Key); c != nil {
		cached, cachedAt = c.Items, c.FetchedAt
		fresh = now.Sub(c.FetchedAt) < a.CacheFresh
	}
	// Founder: every launch shows the loading screen while AFKed checks the
	// sources (cheap: unchanged feeds answer "not modified"; shared sites are
	// reused for 15 minutes), then the briefing fades in.
	// Skip the loading sequence when the intelligence was prepared moments
	// ago (a quick relaunch): UI & Animation Handoff §4.
	// Founder (2026-12-07): the launch animation plays on every launch while
	// AFKed really checks the sources; the saved briefing is ready behind it.
	// The first game AFKed sees after starting (founder, 2026-12-11:
	// "if I launch AFKed while a game is already running, I don't see the
	// loading screen") always gets the loading screen and a real check.
	a.mu.Lock()
	firstSinceStart := !a.sawGame
	a.sawGame = true
	a.mu.Unlock()
	needFetch := a.hasSource(g) && (firstSinceStart || !(a.SkipLoading > 0 && cached != nil && now.Sub(cachedAt) < a.SkipLoading))
	_ = fresh
	// Cached intelligence shows at once; the check runs underneath and
	// updates in place. The animation is only for a first look at a game
	// (nothing cached) or a manual refresh.
	first := a.build(g, cached, cachedAt, needFetch, false)
	first.Animate = needFetch
	// A quick relaunch with a saved briefing shows it straight away; the
	// check runs underneath and updates it in place.
	if hadRecent := base != nil && !base.LastStart.IsZero() && now.Sub(base.LastStart) < a.RelaunchWindow; hadRecent && len(cached) > 0 && !firstSinceStart {
		first.Animate = false
	}
	hadCache := len(cached) > 0
	// Evolution §21: relaunching a game briefed moments ago, with nothing
	// new, doesn't interrupt again. The hotkey/tray still open it, and a
	// background check that finds news brings it up.
	if !firstSinceStart && (a.recentlyDismissed(g.Key, base, now) || a.familyHandOff(prevKey, prevVisible, g.Key)) {
		a.mu.Lock()
		if a.active != nil {
			a.active.held = true
		}
		a.last, a.lastVisible = first, false
		a.mu.Unlock()
		a.Log("%s detected again shortly after the player closed it: not reopening", g.Name)
		a.saveState()
	} else if !firstSinceStart && a.quietRelaunch(base, first, now) {
		a.mu.Lock()
		if a.active != nil {
			a.active.quiet = true
		}
		a.last, a.lastVisible = first, false
		a.state.Metrics.QuietRelaunches++
		a.mu.Unlock()
		a.Log("relaunch of %s within %s, nothing new: staying quiet", g.Name, a.RelaunchWindow)
		a.saveState()
	} else {
		a.present(first, true)
	}

	if !needFetch {
		return
	}
	a.bg.Add(1)
	safe.Go("app.go:500", func() {
		defer a.bg.Done()
		// The loading bar: every source check advances it (throttled).
		var last time.Time
		var mu sync.Mutex
		p := &sources.Progress{OnChange: func(done, total int) {
			mu.Lock()
			defer mu.Unlock()
			if now := time.Now(); now.Sub(last) > 120*time.Millisecond || done == total {
				last = now
				if pu, ok := a.UI.(ProgressUI); ok {
					pu.Progress(g.Key, done, total)
				}
			}
		}}
		items, err := a.refresh(sources.WithProgress(ctx, p), g.Key, g.SteamAppID)
		a.mu.Lock()
		still := a.active != nil && a.active.game.Key == g.Key && (a.active.visible || a.active.quiet)
		quiet := a.active != nil && a.active.quiet && !a.active.visible
		held := a.active != nil && a.active.game.Key == g.Key && a.active.held && !a.active.visible
		a.mu.Unlock()
		if held {
			// Closed by the player: keep the result for the hotkey, never pop.
			if err == nil {
				nb := a.build(g, items, a.Now(), false, false)
				a.mu.Lock()
				a.last = nb
				a.mu.Unlock()
			}
			return
		}
		if !still {
			// Not on screen now, but this is still the briefing the hotkey
			// and the small icon reopen: never leave it saying "checking"
			// (audit 2026-12-14 P1-6).
			a.mu.Lock()
			if a.active != nil && a.active.game.Key == g.Key {
				nb := a.buildLocked(g, a.active.base, cached, cachedAt, false, true)
				if err == nil {
					nb = a.buildLocked(g, a.active.base, items, a.Now(), false, false)
				}
				a.active.current = nb
				if a.last.GameKey == g.Key {
					a.last = nb
				}
			}
			a.mu.Unlock()
			return
		}
		if err != nil {
			// Honest: keep cached stories with their age, or say we
			// couldn't check. Never claim "caught up" without data.
			a.present(a.build(g, cached, cachedAt, false, true), false)
			return
		}
		nb := a.build(g, items, a.Now(), false, false)
		if quiet {
			if (!nb.Recap && nb.NewsCount() > 0) || nb.LatestPatchNew {
				a.present(nb, true) // news arrived: now it's worth opening
			} else {
				a.mu.Lock()
				a.last = nb
				a.mu.Unlock()
			}
			return
		}
		if hadCache {
			// Updated in place under the cached briefing: say what's new,
			// stay quiet when nothing changed.
			if n := markFresh(first, &nb); n == 1 {
				nb.Note, nb.NoteKind = "1 new just came in", "new"
			} else if n > 1 {
				nb.Note, nb.NoteKind = fmt.Sprintf("%d new just came in", n), "new"
			}
		}
		a.present(nb, false)
	})
}

// launcherLastPlayed returns the launcher's last-played time for a game,
// ignoring values from the last 10 minutes: launchers stamp "last played"
// when the game starts, which would erase how long the player was away.
// (Found on the founder's PC: a game unplayed for over a year showed
// "Since your last session".)
func (a *App) launcherLastPlayed(key string, now time.Time) time.Time {
	for _, lg := range a.Watcher.Library(now) {
		if lg.Key == key && !lg.LastPlayed.IsZero() && now.Sub(lg.LastPlayed) > 10*time.Minute {
			return lg.LastPlayed
		}
	}
	return time.Time{}
}

// build ranks items against the snapshot taken at launch, so stories shown
// at the start of this session stay visible after a background refresh.
func (a *App) build(g detect.Game, items []sources.Item, cachedAt time.Time, fetching, failed bool) briefing.Briefing {
	a.mu.Lock()
	defer a.mu.Unlock()
	var base *store.GameState
	if a.active != nil && a.active.game.Key == g.Key {
		base = a.active.base
	}
	return a.buildLocked(g, base, items, cachedAt, fetching, failed)
}

// presenterFor resolves the presenting partner for a game (nil = none).
func (a *App) presenterFor(key string) *briefing.Presenter {
	var tags []string
	if a.GameTags != nil {
		tags = a.GameTags(key)
	}
	sp := a.Partners.Presenting(key, tags, a.Now(), a.SponsorPreview)
	if sp == nil || !(sp.Has(sponsor.PlaceHeader) || sp.Has(sponsor.PlaceLoading) || sp.Has(sponsor.PlaceClosing) || sp.Has(sponsor.PlaceTab)) {
		return nil
	}
	return Presenter(sp)
}

// Presenter turns a configured sponsor into what the overlay shows.
func Presenter(sp *sponsor.Sponsor) *briefing.Presenter {
	p := &briefing.Presenter{ID: sp.ID, Name: sp.Name, URL: sp.Website, Label: sp.LabelText(), Closing: sp.ClosingText(), Logo: sp.Logo,
		LogoAspect: sp.LogoAspect, About: sp.About,
		Header: sp.Has(sponsor.PlaceHeader), Loading: sp.Has(sponsor.PlaceLoading), ClosingOn: sp.Has(sponsor.PlaceClosing), Tab: sp.Has(sponsor.PlaceTab)}
	for _, l := range sp.Links {
		if strings.HasPrefix(l.URL, "https://") || strings.HasPrefix(l.URL, "http://") {
			p.Links = append(p.Links, briefing.Link{Group: "Partner", Label: l.Label, URL: l.URL})
		}
	}
	return p
}

// countSponsor records this session's sponsor exposure (a.mu held): one
// qualified impression per briefing session, never again on refreshes.
func (a *App) countSponsor(s *session, b briefing.Briefing, now time.Time) {
	p := b.Presenter
	if p == nil || s.sponsorCounted {
		return
	}
	s.sponsorCounted = true
	st := a.sponsorStats(p.ID, now)
	day := now.Format("2006-01-02")
	st.Qualified++
	st.ByGame[b.GameKey]++
	st.ByDay[day]++
	if p.Header {
		st.ByPlace[sponsor.PlaceHeader]++
	}
	if p.Loading && b.Animate {
		st.ByPlace[sponsor.PlaceLoading]++
	}
}

func (a *App) sponsorStats(id string, now time.Time) *store.SponsorStats {
	if a.state.Sponsorship == nil {
		a.state.Sponsorship = map[string]*store.SponsorStats{}
	}
	st := a.state.Sponsorship[id]
	if st == nil {
		st = &store.SponsorStats{ByGame: map[string]int{}, ByPlace: map[string]int{}, ByDay: map[string]int{}, First: now.Format("2006-01-02")}
		a.state.Sponsorship[id] = st
	}
	return st
}

// markActiveDay notes that AFKed briefed the player today (a.mu held).
// Returns true when XP changed (a streak milestone), for the overlay.
func (a *App) markActiveDay(now time.Time) bool {
	d := now.Format("2006-01-02")
	if n := len(a.state.ActiveDays); n > 0 && a.state.ActiveDays[n-1] == d {
		return false
	}
	a.state.ActiveDays = append(a.state.ActiveDays, d)
	if n := len(a.state.ActiveDays); n > 400 {
		a.state.ActiveDays = a.state.ActiveDays[n-400:]
	}
	// A briefing day keeps the streak alive (founder, 2026-12-12: a
	// briefing day or a challenge done both count).
	if a.state.XP.Version != 0 {
		r := a.state.XP.MarkActiveDay(now)
		return r.XP+r.Bonus > 0 || len(r.Unlocked) > 0
	}
	return false
}

// ClosingShown: the overlay played Time to Play with the partner line.
func (a *App) ClosingShown() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active == nil || a.active.current.Presenter == nil || !a.active.current.Presenter.ClosingOn {
		return
	}
	a.sponsorStats(a.active.current.Presenter.ID, a.Now()).ByPlace[sponsor.PlaceClosing]++
}

// OpenPresenter is a click on the presenting partner (counted locally).
func (a *App) OpenPresenter(url string) {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return
	}
	a.mu.Lock()
	if a.active != nil && a.active.current.Presenter != nil {
		a.sponsorStats(a.active.current.Presenter.ID, a.Now()).Clicks++
	}
	a.mu.Unlock()
	if a.Opener != nil {
		_ = a.Opener(url)
	}
	a.saveState()
}

// buildLocked builds a briefing against base (nil = never briefed). a.mu held.
// Every briefing gets the presenting partner here, so no path (launch,
// refresh, My Games, hotkey) can drop it (founder 2026-12-09: "when I hit
// refresh ... mythic goes away").
func (a *App) buildLocked(g detect.Game, base *store.GameState, items []sources.Item, cachedAt time.Time, fetching, failed bool) briefing.Briefing {
	b := a.buildCore(g, base, items, cachedAt, fetching, failed)
	b.Presenter = a.presenterFor(g.Key)
	return b
}

func (a *App) buildCore(g detect.Game, base *store.GameState, items []sources.Item, cachedAt time.Time, fetching, failed bool) briefing.Briefing {
	rawItems := items
	if a.Relevant != nil {
		// The one shared relevance step (audit 2026-12-14 rule 9): unsafe
		// headlines, other games, other editions, titles not played (the
		// player's choice, else the install's edition).
		var chosen []string
		if base != nil {
			chosen = base.Intel.Pins
		}
		items = a.Relevant(g.Key, a.playedEditionLocked(g.Key), chosen, items)
	} else {
		items = a.onTopic(g.Key, items)
	}
	// The titles the player plays (a hub like Call of Duty; founder,
	// 2026-12-12: "some people only play a few"): headlines naming only
	// titles they didn't choose are left out. Nothing chosen: all.
	if a.Relevant == nil && a.IntelProfile != nil && base != nil {
		if p := a.IntelProfile(g.Key); p != nil && p.Pins != nil && p.Pins.Filter && len(base.Intel.Pins) > 0 {
			kept := items[:0:0]
			for _, it := range items {
				if p.Pins.Keeps(base.Intel.Pins, it.Title) {
					kept = append(kept, it)
				}
			}
			items = kept
		}
	}
	var hint time.Time
	if base == nil {
		hint = a.launcherLastPlayed(g.Key, a.Now())
	}
	var sp *sources.Item
	if a.Sponsors != nil && a.settings.ShowSponsored {
		if c := a.Sponsors.Pick(g.Key, g.SteamAppID, a.Now()); c != nil {
			// Frequency cap: the same sponsored card at most once a day.
			if last, ok := a.state.SponsorSeen[c.ID]; !ok || a.Now().Unix()-last >= 24*3600 {
				sp = c
			}
		}
	}
	var disc []intel.Suggestion
	if a.Discover != nil {
		disc = a.Discover(g.Key)
	}
	var gt, og, subs []string
	if a.Terms != nil {
		gt, og = a.Terms(g.Key)
	}
	if a.Subreddits != nil {
		subs = a.Subreddits(g.Key)
	}
	var comms []briefing.Link
	if a.Communities != nil {
		comms = a.Communities(g.Key)
	}
	var stats *briefing.MetaStats
	if a.MetaStats != nil {
		stats = a.MetaStats(g.Key) // cached; never waits on the network
	}
	var cbs *briefing.ClassBuilds
	if a.ClassBuilds != nil {
		cbs = a.ClassBuilds(g.Key)
	}
	var prof *catalog.IntelProfile
	if a.IntelProfile != nil {
		prof = a.IntelProfile(g.Key)
	}
	var iprefs store.IntelPrefs
	if base != nil {
		iprefs = base.Intel
	}
	var cp personality.Copy
	newGame := false
	if a.active != nil && a.active.game.Key == g.Key {
		cp, newGame = a.active.copy, a.active.newGame
	}
	var seen map[string]time.Time
	if gs := a.state.Games[g.Key]; gs != nil && len(gs.TabsSeen) > 0 {
		seen = make(map[string]time.Time, len(gs.TabsSeen))
		for k, t := range gs.TabsSeen {
			seen[k] = t
		}
	}
	b := briefing.Build(briefing.Input{
		TabsSeen: seen,
		Discover: disc, SteamAppID: a.steamIDLocked(g.Key, g.Name, g.SteamAppID), Profile: a.profile(),
		GameKey: g.Key, GameName: g.Name, Items: items, Game: base,
		Settings: a.settings, Clicks: a.preferencesLocked(), LastPlayedHint: hint,
		Now: a.Now(), Offline: failed, NoSources: !a.hasSource(g), Sponsored: sp,
		Fetching: fetching, CachedAt: cachedAt,
		GameTerms: gt, OtherGames: og, Subreddits: subs, Communities: comms,
		MetaStats: stats, ClassBuilds: cbs, Intel: prof, IntelPrefs: iprefs, PlayedEdition: a.playedEditionLocked(g.Key), EntityIcons: a.entityIcons(g.Key), BrandLogo: a.brandLogo(g.Key), Status: a.gameStatus(g.Key),
	})
	b.LoadingIntro, b.LoadingPhrases, b.NewGame = cp.Intro, cp.Phrases, newGame
	b.Footer = a.footerLocked(g.Key)
	b.HideShareEnd = !a.shareEndTodayLocked(g.Key)
	b.Unrecognised = g.SteamAppID == 0 && !a.hasSource(g)
	if a.CatalogGame != nil {
		// A game the catalog knows is never "Not the right game?" (v0.71
		// P0.3: Fall Guys, whose Steam app was retired, has official news
		// but no feed AFKed may read): it shows E4 and its Toolkit.
		if _, _, ok := a.CatalogGame(g.Key); ok {
			b.Unrecognised = false
		}
	}
	b.HideReadTime = a.settings.HideReadTime
	if a.Resources != nil {
		b.Resources = a.mergeFavToolsLocked(g.Key, a.Resources(g.Key)) // a.mu held: no ResourcesFor (it locks)
	}
	// After the Toolkit: the Add-ons tab counts its mod sites (QA
	// v0.94.6-RC2: the log said "hidden [mods:Addons]" over a visible tab).
	a.noteTabsLocked(g.Key, b, rawItems)
	if a.touchFavoritesLocked(g.Name, items) {
		safe.Go("a.saveState", func() { a.saveState() })
	}
	if gs := a.state.Games[g.Key]; gs != nil {
		// Read before and materially changed since: UPDATED, unread again
		// (unless turned off in Settings).
		mark := func(st *briefing.Story) {
			if a.settings.HideUpdated {
				return
			}
			if old, ok := gs.ViewedSig[st.ID]; ok && old != "" && old != briefing.StorySig(*st) {
				st.Changed = true
			}
		}
		for i := range b.Stories {
			mark(&b.Stories[i])
		}
		if b.LatestPatch != nil {
			p := *b.LatestPatch
			mark(&p)
			b.LatestPatch = &p
		}
		if len(gs.Rated) > 0 {
			b.Rated = make(map[string]int8, len(gs.Rated))
			for k, v := range gs.Rated {
				b.Rated[k] = v
			}
		}
	}
	b.Fix = a.fix[g.Key]
	if gs := a.state.Games[g.Key]; gs != nil && len(gs.Viewed) > 0 {
		b.Viewed = make(map[string]bool, len(gs.Viewed))
		for id := range gs.Viewed {
			b.Viewed[id] = true
		}
	}
	if a.Tags != nil {
		b.ApplyTags(a.Tags(g.Key))
	}
	b.MyGames = a.myGamesLocked()
	if failed && a.NetworkUp != nil && !a.NetworkUp() {
		b.NoNetwork = true // offline, as opposed to sources not answering
	}
	return b
}

// myGamesLocked lists every game AFKed has seen, most recently played
// first (drawer › My Games). a.mu held.
// hasGameNamedLocked: a remembered game has this exact name.
func (a *App) hasGameNamedLocked(name string) bool {
	for _, gs := range a.state.Games {
		if gs.Name == name {
			return true
		}
	}
	return false
}

func (a *App) myGamesLocked() []briefing.GameRef {
	var out []briefing.GameRef
	named := map[string]int{} // one entry per name: four builds of a game are one game
	for k, gs := range a.state.Games {
		if gs.LookOnly {
			continue // only looked at from My Games; listed as installed below
		}
		if _, aliased := a.settings.GameAliases[k]; aliased {
			continue // the player said which game this is; listed under that game
		}
		if strings.HasPrefix(k, "local-") && detect.LauncherName(gs.Name) {
			continue // a launcher once mistaken for a game (fixed in v0.29.4)
		}
		if detect.NotAGame(gs.Name) {
			continue // a server or tool remembered before v0.86
		}
		if base := detect.BaseGameName(gs.Name); base != gs.Name && base != "" {
			// A test build remembered before v0.86 is the main game
			// (founder, 2026-12-14: "halo infinite insider isnt a game"):
			// listed once, under the game's own name.
			if a.hasGameNamedLocked(base) {
				continue
			}
			cp := *gs
			cp.Name = base
			gs = &cp
		}
		if strings.HasPrefix(k, "local-") && a.SteamAppFor != nil {
			// A guess from before the catalog knew the game ("cod25" is
			// Black Ops 7): hidden once the recognised entry exists.
			if id := a.SteamAppFor(k, gs.Name); id != 0 && a.state.Games["steam-"+strconv.Itoa(id)] != nil {
				continue
			}
		}
		// Saved before detection knew the code (founder, 2026-12-11: the
		// drawer still said "cod25"): show, and keep, the real name.
		if a.CatalogAlias != nil && !strings.Contains(gs.Name, " ") {
			if real, ok := a.CatalogAlias(gs.Name); ok && real != gs.Name {
				gs.Name = real
			}
		}
		r := briefing.GameRef{Key: k, Name: gs.Name, LastPlayed: gs.LastEnd}
		if r.LastPlayed.IsZero() {
			r.LastPlayed = gs.LastStart
		}
		if j, dup := named[detect.NormName(r.Name)]; dup && strings.HasPrefix(k, "local-") {
			if r.LastPlayed.After(out[j].LastPlayed) {
				out[j].LastPlayed = r.LastPlayed
			}
			continue
		}
		// Launched outside Steam (EA app, Xbox, Battle.net): the catalog
		// still knows the game's Steam art; else the official logo.
		a.setArtLocked(&r, gs.SteamAppID)
		r.Favorite = a.favGameLocked(k)
		r.Current = a.active != nil && a.active.game.Key == k
		named[detect.NormName(r.Name)] = len(out)
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		return out[i].LastPlayed.After(out[j].LastPlayed)
	})
	out = a.oneEntryPerGame(out)
	return append(out, a.installedLocked(out)...)
}

// oneEntryPerGame keeps the first (current, else most recent) entry of
// each game: Call of Duty and Black Ops 7 are one entry (v0.71 P0.2).
func (a *App) oneEntryPerGame(in []briefing.GameRef) []briefing.GameRef {
	if a.GroupKey == nil {
		return in
	}
	seen := map[string]bool{}
	out := in[:0]
	for _, r := range in {
		k := a.GroupKey(r.Key)
		if seen[k] {
			continue
		}
		seen[k] = true
		r.Favorite = r.Favorite || a.favGameLocked(k)
		out = append(out, r)
	}
	return out
}

// installedLocked: games in the player's launcher libraries not played with
// AFKed yet (founder, 2026-12-08: show what AFKed already knows about).
func (a *App) installedLocked(played []briefing.GameRef) []briefing.GameRef {
	if a.Watcher == nil {
		return nil
	}
	group := func(k string) string {
		if a.GroupKey != nil {
			return a.GroupKey(k)
		}
		return k
	}
	have := map[string]bool{}
	for _, g := range played {
		have[group(g.Key)] = true
	}
	var out []briefing.GameRef
	for _, lg := range a.Watcher.Library(a.Now()) {
		if lg.Tool || lg.Key == "" || have[group(lg.Key)] || detect.LauncherName(lg.Name) || detect.BaseGameName(lg.Name) != lg.Name {
			// Test builds ("Halo Infinite - Insider") are their main game,
			// not a game of their own (audit v0.86 AI3).
			continue
		}
		if _, aliased := a.settings.GameAliases[lg.Key]; aliased {
			continue
		}
		have[group(lg.Key)] = true
		r := briefing.GameRef{Key: lg.Key, Name: lg.Name, SteamAppID: lg.SteamAppID, Installed: true}
		a.setArtLocked(&r, lg.SteamAppID)
		r.Favorite = a.favGameLocked(lg.Key)
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// ShowGame opens a game's latest briefing from its local cache (drawer ›
// My Games). Nothing is marked as seen: it's a look, not a launch.
func (a *App) ShowGame(key string) bool {
	safe.Did("open briefing " + key)
	a.mu.Lock()
	if a.active != nil && a.active.game.Key == key {
		a.mu.Unlock()
		return a.ShowLast()
	}
	gs := a.state.Games[key]
	fresh := false
	if gs == nil {
		// An installed game opened from My Games: a look-only entry (no
		// launch counted) so its briefing can load.
		for _, lg := range a.Watcher.Library(a.Now()) {
			if lg.Key == key && !lg.Tool {
				id := lg.SteamAppID
				if id == 0 && a.SteamAppFor != nil {
					id = a.SteamAppFor(key, lg.Name)
				}
				gs = &store.GameState{Name: lg.Name, SteamAppID: id, FirstSeen: a.Now(), Shown: map[string]int64{}, LookOnly: true}
				a.state.Games[key] = gs
				fresh = true
				break
			}
		}
	}
	if gs != nil || a.CatalogGame != nil {
		// AFKed XP: the first time a game's briefing is opened (once per game).
		a.awardLocked(xp.Event{ID: "discover:" + key, Kind: xp.DiscoverGame, Game: key})
	}
	if gs == nil && a.CatalogGame != nil {
		// A suggested game from Discover: look-only, nothing counted.
		if name, id, ok := a.CatalogGame(key); ok {
			gs = &store.GameState{Name: name, SteamAppID: id, FirstSeen: a.Now(), Shown: map[string]int64{}, LookOnly: true}
			a.state.Games[key] = gs
			fresh = true
		}
	}
	a.mu.Unlock()
	if gs == nil {
		return false
	}
	a.mu.Lock()
	if a.showCancel != nil {
		a.showCancel()
	}
	sctx, scancel := context.WithCancel(context.Background())
	a.showCancel = scancel
	a.mu.Unlock()
	if fresh {
		defer func() {
			a.bg.Add(1)
			safe.Go("app.go:1047", func() {
				defer a.bg.Done()
				a.RefreshNow(sctx, key)
				a.settleShown(key)
			})
		}()
	}
	var items []sources.Item
	var at time.Time
	if c := a.loadNews(key); c != nil {
		items, at = c.Items, c.FetchedAt
	}
	// Stale-while-revalidate (v0.71 P0.3): the saved briefing shows at
	// once; one older than StaleAfter is checked in the background and
	// updates in place (Fortnite opened with a 23 h cache never refreshed).
	stale := !fresh && (at.IsZero() || a.Now().Sub(at) > StaleAfter)
	if stale {
		defer func() {
			a.bg.Add(1)
			safe.Go("app.go:1066", func() {
				defer a.bg.Done()
				a.RefreshInPlace(sctx, key)
				a.settleShown(key)
			})
		}()
	}
	g := detect.Game{Key: key, Name: gs.Name, SteamAppID: gs.SteamAppID}
	a.mu.Lock()
	b := a.buildLocked(g, cloneGame(gs), items, at, stale || fresh, false)
	a.last, a.lastVisible = b, true
	a.mu.Unlock()
	a.setOnScreen(b.GameKey)
	a.UI.Show(b)
	if !stale && !fresh && len(items) > 0 {
		// A briefing from the cache never went through a refresh, which is
		// what downloads pictures (founder, 2026-12-14: Elden Ring opened
		// from search in WoW Forever showed blank thumbnails until a
		// refresh). Fetch them now and redraw.
		appID := gs.SteamAppID
		a.bg.Add(1)
		safe.Go("app.go:1087", func() {
			defer a.bg.Done()
			if a.prefetchImages(key, appID, items) == 0 {
				return
			}
			a.mu.Lock()
			cur, on := a.last, a.lastVisible
			a.mu.Unlock()
			if on && cur.GameKey == key {
				a.UI.Update(cur)
			}
		})
	}
	return true
}

func (a *App) present(b briefing.Briefing, first bool) {
	a.mu.Lock()
	s := a.active
	if s == nil || s.game.Key != b.GameKey {
		now := "no game running"
		if s != nil {
			now = s.game.Name + " is running now"
		}
		a.mu.Unlock()
		if first {
			a.Log("briefing for %s not shown: %s", b.GameName, now)
		}
		return
	}
	if !first && !s.visible {
		a.mu.Unlock()
		return
	}
	wasCaughtUp := s.current.CaughtUp
	s.current = b
	a.last = b
	s.visible = true
	if b.CaughtUp && (first || !wasCaughtUp) {
		a.state.Metrics.CaughtUpShown++
	}
	if gs := a.state.Games[b.GameKey]; gs != nil {
		briefing.MarkShown(gs, b, a.Now())
	}
	if s := b.SponsoredItem(); s != nil {
		if _, seen := a.state.SponsorSeen[s.ID]; !seen || first {
			a.state.SponsorSeen[s.ID] = a.Now().Unix()
			a.state.Metrics.SponsoredShown++
		}
	}
	xpChanged := false
	if first {
		a.state.Metrics.BriefingsShown++
		xpChanged = a.markActiveDay(a.Now())
	}
	a.countSponsor(s, b, a.Now())
	a.mu.Unlock()
	if first {
		res := ""
		if a.GUIResources != nil {
			res = " [" + a.GUIResources() + "]"
		}
		a.Log("briefing shown: %s (%s)%s", b.GameName, showKind(b), res)
	}
	if first {
		a.setOnScreen(b.GameKey)
		// "Start minimized" (founder, 2026-12-11): a launch opens as the
		// small icon; the check runs underneath and fills in its count.
		if m, ok := a.UI.(interface{ ShowMinimized(briefing.Briefing) }); ok && a.Settings().Overlay.StartMini {
			m.ShowMinimized(b)
		} else {
			a.UI.Show(b)
		}
	} else {
		a.UI.Update(b)
	}
	a.saveState()
	if u, ok := a.UI.(XPUI); ok && xpChanged {
		u.XPChanged()
	}
}

func (a *App) onStop(g detect.Game) {
	now := a.Now()
	a.mu.Lock()
	if gs := a.state.Games[g.Key]; gs != nil {
		gs.LastEnd = now
	}
	if a.active != nil && a.active.game.Key != g.Key {
		// A game closed in the background after the player moved on: the
		// current game's session and overlay are untouched.
		a.mu.Unlock()
		a.saveState()
		return
	}
	wasVisible := a.active != nil && a.active.visible
	if wasVisible {
		// The overlay stays with the last game's content (founder,
		// 2026-12-11: "When I exit a game": keep AFKed open by default, or
		// minimize it). The shortcut and tray still toggle it, and the next
		// game's launch switches to that game.
		a.last, a.lastVisible = a.active.current, true
	}
	a.active = nil
	minimize := a.settings.Overlay.ExitMinimize
	a.mu.Unlock()
	switch {
	case !wasVisible:
		a.Log("game stopped: %s", g.Name)
	case minimize:
		a.Log("game stopped: %s (AFKed minimized, as set)", g.Name)
		if m, ok := a.UI.(interface{ Minimize() }); ok {
			m.Minimize() // the existing small icon (nothing if already minimized)
		}
	default:
		a.Log("game stopped: %s (AFKed kept open, as set)", g.Name)
	}
	a.saveState()
}

// refresh fetches from all sources, merges with cache and saves.
func (a *App) refresh(ctx context.Context, key string, appID int) ([]sources.Item, error) {
	ctx, cancel := context.WithTimeout(ctx, a.FetchTimeout)
	defer cancel()
	var all []sources.Item
	var lastErr error
	ok := false
	prog := sources.ProgressFrom(ctx)
	a.mu.Lock()
	useEdge := a.Edge != nil && a.settings.Flags["edge"]
	a.mu.Unlock()
	if useEdge {
		prog.Add(1)
		items, err := a.Edge.Fetch(ctx, key, appID)
		prog.Step()
		if err == nil && len(items) > 0 {
			ok, all = true, items
		} else if err != nil {
			a.Log("edge for %s: %v (reading the sources directly)", key, err)
		}
	}
	for _, f := range a.Fetchers {
		if ok && useEdge {
			break // the edge answered: no direct reads
		}
		if !sources.Covers(f, key, appID) {
			continue
		}
		prog.Add(1)
		items, err := f.Fetch(ctx, key, appID)
		prog.Step()
		if errors.Is(err, sources.ErrNotModified) {
			ok = true // cache is still current
			continue
		}
		if err != nil {
			lastErr = err
			a.Log("fetch %s for %s: %v", f.Name(), key, err)
			continue
		}
		ok = true
		all = append(all, items...)
	}
	if !ok && errors.Is(ctx.Err(), context.Canceled) {
		return nil, ctx.Err() // stopped, not failed
	}
	if !ok {
		a.mu.Lock()
		a.state.Metrics.FetchErrors++
		a.mu.Unlock()
		return nil, lastErr
	}
	merged := mergeItems(all, a.loadNews(key))
	if err := a.Store.SaveNews(key, store.CachedNews{FetchedAt: a.Now(), Items: merged}); err != nil {
		a.Log("save cache: %v", err)
	}
	if sources.IsBackground(ctx) {
		prog.Add(1)
		a.prefetchImages(key, appID, merged)
		prog.Step()
		return merged, nil
	}
	// A player is waiting: the words show now and the pictures fill in
	// their reserved space as they arrive (class 7, 2026-12-15: every
	// thumbnail was downloaded before the briefing showed; StS 6.6 s,
	// WoW Classic 7.4 s cold).
	a.bg.Add(1)
	safe.Go("pictures", func() {
		defer a.bg.Done()
		if a.prefetchImages(key, appID, merged) == 0 {
			return
		}
		a.mu.Lock()
		cur, on := a.last, a.lastVisible
		a.mu.Unlock()
		if on && cur.GameKey == key {
			a.UI.Update(cur)
		}
	})
	return merged, nil
}

// prefetchImages caches the pictures a briefing for this game can show:
// game art, the newest stories' thumbnails and Game Discovery art.
func (a *App) prefetchImages(key string, appID int, items []sources.Item) int {
	if a.Images == nil {
		return 0
	}
	urls := []string{sources.SteamLogo(appID), sources.SteamHero(appID), sources.SteamHeader(appID), a.brandLogo(key)}
	recent := append([]sources.Item(nil), items...)
	sort.SliceStable(recent, func(i, j int) bool { return recent[i].Published.After(recent[j].Published) })
	for i, it := range recent {
		if i == 40 {
			break
		}
		urls = append(urls, it.Image)
	}
	// The most-watched videos' thumbnails: Worth Watching leads with the
	// most viewed, which can be older than the 40 newest (founder,
	// 2026-12-13: "I want worth watching to show thumbnail").
	watched := append([]sources.Item(nil), items...)
	sort.SliceStable(watched, func(i, j int) bool { return watched[i].Views > watched[j].Views })
	for i, it := range watched {
		if i == 12 || it.Views == 0 {
			break
		}
		urls = append(urls, it.Image)
	}
	// Every video the Watch tab can list, Shorts included (founder,
	// 2026-12-14: Shorts beyond the 40 newest stories had no thumbnail).
	nv := 0
	for _, it := range recent {
		if nv == 36 {
			break
		}
		if it.Image != "" && strings.Contains(it.URL, "youtube.com/") {
			urls = append(urls, it.Image)
			nv++
		}
	}
	// Official entity icons named in recent stories (e.g. LoL champions).
	if icons := a.entityIcons(key); len(icons) > 0 {
		seen := map[string]bool{}
		for i, it := range recent {
			if i == 40 || len(seen) >= 30 {
				break
			}
			for _, txt := range append([]string{it.Title, it.Summary}, it.Highlights...) {
				if e := sources.EntityIn(txt, icons); e != "" && !seen[e] {
					seen[e] = true
					urls = append(urls, icons[e])
				}
			}
		}
	}
	if a.Discover != nil {
		for _, d := range a.Discover(key) {
			urls = append(urls, d.Image, sources.SteamHeader(d.SteamAppID))
		}
	}
	// Every My Games picture, not only the game being played (founder,
	// 2026-12-11: "still can't see game logos": other games' art was
	// never downloaded).
	a.mu.Lock()
	for _, g := range a.myGamesLocked() {
		urls = append(urls, g.Art, g.Logo)
	}
	a.mu.Unlock()
	// Toolkit site icons (founder, 2026-12-11), asked of each site itself.
	var res []resources.Resource
	if a.Resources != nil {
		res = a.Resources(key)
	}
	for _, r := range res {
		if k := images.IconKey(r.URL); k != "" {
			urls = append(urls, k)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	n := a.Images.Prefetch(ctx, urls)
	if n > 0 {
		a.Log("images: cached %d for %s", n, key)
	}
	a.lookupArt(ctx) // My Games entries still without a picture
	return n
}

func mergeItems(fresh []sources.Item, cached *store.CachedNews) []sources.Item {
	byID := map[string]sources.Item{}
	if cached != nil {
		for _, it := range cached.Items {
			byID[it.ID] = it
		}
	}
	newest := map[string]time.Time{}
	for _, it := range byID {
		if k := briefing.LivingPostKey(it); k != "" && it.Published.After(newest[k]) {
			newest[k] = it.Published
		}
	}
	for _, it := range fresh {
		if t, ok := newest[briefing.LivingPostKey(it)]; ok && it.Published.Before(t.Add(-6*time.Hour)) {
			// Only an older version of a rewritten post (a day apart); a
			// copy of the same post may carry the notes (QA v0.94.6-RC2).
			continue // a stale copy of a living post the cache has newer (QA v0.94.5)
		}
		if old, ok := byID[it.ID]; ok && it.Undated {
			if !old.Undated {
				continue // an earlier fetch read its real date (and its changes): keep that
			}
			it.Published = old.Published // keep "first seen", don't make old news new
		}
		byID[it.ID] = it
	}
	out := make([]sources.Item, 0, len(byID))
	for _, it := range byID {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Published.After(out[j].Published) })
	if len(out) > 240 { // many source families per game now
		out = out[:240]
	}
	return out
}

// prefetchLoop keeps recently played games' caches warm so briefings are
// instant and complete. Requests are staggered with jitter so 100,000
// installs never hit a source in lockstep, and only games this player
// actually plays are fetched.
func (a *App) prefetchLoop(ctx context.Context) {
	a.Sleep(ctx, time.Duration(30+rand.Intn(90))*time.Second)
	for ctx.Err() == nil {
		// Founder Cost Mandate §5: nonessential work pauses while a game is
		// running (the launch refresh itself still happens).
		if a.gameRunning() {
			// Founder (2026-12-09): "it needs to be updating videos
			// regularly". The running game alone is re-checked every
			// SessionRefresh (feeds answer "not modified" when unchanged),
			// updating the briefing in place, never popping it open.
			a.sessionRefresh(ctx)
			// Every 30 minutes (plus a little jitter), only what's due is
			// re-read (sources.AutoEvery; founder, 2026-12-11).
			a.Sleep(ctx, sources.AutoCheck+time.Duration(rand.Int63n(int64(3*time.Minute))))
			continue
		}
		// No game running: nothing refreshes automatically, and no other
		// game ever does (founder, 2026-12-11: "it should only auto refresh
		// the one game you are in, never all the games at once"). Launching
		// a game, opening one, or pressing refresh reads that game alone.
		a.Sleep(ctx, sources.AutoCheck)
	}
}

// SessionRefresh: how often AFKed looks for due sources while a game runs.
const SessionRefresh = sources.AutoCheck

// sessionRefresh re-checks the running game when its cache is older than
// SessionRefresh. A visible briefing updates in place (scroll kept); a
// closed one is kept ready for the hotkey. Never opens the overlay.
func (a *App) sessionRefresh(ctx context.Context) {
	a.mu.Lock()
	s := a.active
	if s == nil {
		a.mu.Unlock()
		return
	}
	g := s.game
	a.mu.Unlock()
	if !a.hasSource(g) {
		return
	}
	// Checked within the last check window (e.g. the launch refresh): wait.
	// Otherwise each source decides whether it's due (sources.Schedule).
	if c := a.loadNews(g.Key); c != nil && a.Now().Sub(c.FetchedAt) < SessionRefresh-5*time.Minute {
		return
	}
	items, err := a.refresh(sources.WithBackground(ctx), g.Key, g.SteamAppID)
	if err != nil {
		return
	}
	nb := a.build(g, items, a.Now(), false, false)
	a.mu.Lock()
	same := a.active != nil && a.active.game.Key == g.Key
	visible := same && a.active.visible
	var prev briefing.Briefing
	if same {
		prev = a.active.current
	}
	if same && !visible {
		a.last = nb
		a.active.current = nb
	}
	muted := a.paused || a.settings.MutedGames[g.Key]
	a.mu.Unlock()
	if visible {
		a.present(nb, false)
	} else if same && !muted {
		// Closed while playing: the handoff counts this as minimized. New
		// stories the player opted into bring up the small icon with its
		// teaser (the overlay decides, by the notification choices; it
		// never takes focus).
		if n, ok := a.UI.(interface{ Notify(briefing.Briefing) }); ok && prev.GameKey == g.Key && len(prev.Stories) > 0 {
			n.Notify(nb)
		}
	}
	a.Log("refreshed %s during play (%d items)", g.Name, len(items))
}

func (a *App) gameRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.active != nil
}

// ---- UI callbacks (called from the UI thread) ---------------------------

// Notifier shows one quiet system notification (the tray balloon on Windows).
type Notifier func(title, body string)

// LaunchWindow is how long after a game starts the fullscreen fallback may
// fire. After that, nothing interrupts play (master handoff §02).
const LaunchWindow = 2 * time.Minute

// Covered is called when an exclusive-fullscreen game hides the briefing.
// At launch only, once per session, if enabled: send one notification that
// the briefing is ready. Never mid-game, never repeated.
func (a *App) Covered(notify Notifier) bool {
	a.mu.Lock()
	s := a.active
	if s == nil || !s.visible || s.notified || !a.settings.FullscreenNotice || a.Now().Sub(s.started) > LaunchWindow {
		a.mu.Unlock()
		return false
	}
	s.notified = true
	b := s.current
	a.mu.Unlock()
	body := b.Subtitle
	if b.Status != "" {
		body = b.Status + ". " + body
	}
	if b.State == briefing.StateLoading || b.State == briefing.StateRefreshing {
		// Still checking: say what's known, not the loading status.
		if n := b.NewsCount(); n > 0 {
			body = fmt.Sprintf("%d new update%s so far, still checking.", n, map[bool]string{true: "s", false: ""}[n != 1])
		} else {
			body = "Checking what you missed."
		}
	}
	notify(briefing.HeadlinePrefix+b.GameName, body+" Your briefing is ready: click here or Alt+Tab.")
	return true
}

// Dismiss is the "Time to Play" button or the close button. It only
// hides our window; it never touches the game.
func (a *App) Dismiss() { a.dismiss(true) }

// HiddenNotifier tells the player how to bring a hidden briefing back
// (tray notification; nil in tests).
var HiddenNotifier Notifier

// dismiss hides the briefing. byPlayer: the player chose Time to Play or
// close; only that earns Time to Play XP (v0.92 QA B89, 2026-12-15: the
// hotkey's close awarded it).
func (a *App) dismiss(byPlayer bool) {
	a.mu.Lock()
	if a.onScreen != "" {
		name := a.onScreen
		if gs := a.state.Games[name]; gs != nil && gs.Name != "" {
			name = gs.Name
		}
		defer a.Log("briefing closed by the player: %s", name)
	}
	if key := a.onScreen; key != "" {
		if a.dismissed == nil {
			a.dismissed = map[string]time.Time{}
		}
		a.dismissed[key] = a.Now()
	}
	a.lastVisible = false
	if a.active != nil {
		a.active.visible = false
	}
	a.state.Metrics.Dismissals++
	// AFKed XP: Time to Play from a briefing with something new in it.
	if b := a.last; byPlayer && b.GameKey != "" && b.NewsCount() > 0 && !a.onScreenSince.IsZero() && a.Now().Sub(a.onScreenSince) >= BriefXPAfter {
		a.awardLocked(xp.Event{ID: "ttp:" + b.GameKey + ":" + b.Generated.Format(time.RFC3339), Kind: xp.TimeToPlay, Game: b.GameKey, Content: b.GameKey + "@" + b.Generated.Format(time.RFC3339)})
	}
	a.mu.Unlock()
	a.setOnScreen("")
	a.UI.Hide()
	a.saveState()
}

// Expanded records that a story was expanded (local metric only).
func (a *App) Expanded() {
	a.mu.Lock()
	a.state.Metrics.StoriesExpanded++
	a.mu.Unlock()
}

// OpenStory opens a story's original source in the default browser and
// counts the click as a local personalisation signal.
func (a *App) OpenStory(s briefing.Story) {
	u := s.URL
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return
	}
	a.mu.Lock()
	if s.Sponsored {
		a.state.Metrics.SponsoredClicks++ // never feeds personalisation
	} else {
		a.state.Clicks[s.Category]++
		a.state.Metrics.StoriesOpened++
	}
	a.mu.Unlock()
	a.storyEvent(s)
	if err := a.Opener(u); err != nil {
		a.Log("open %s: %v", u, err)
	}
	a.saveState()
}

// ReadStory records that a story was read inside AFKed (in-app reader):
// the same local personalisation signal as opening it, without leaving.
// Metric counts a local usage event (overlay Callbacks.Metric).
func (a *App) Metric(name string) {
	a.mu.Lock()
	m := &a.state.Metrics
	switch name {
	case "metaOpen":
		m.MetaOpens++
	case "metaOpenFromOverview":
		m.MetaOpens++
		m.PickDeepLinks++
	case "buildExpand":
		m.BuildExpands++
	case "buildCopy":
		m.BuildCopies++
	default:
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	a.saveState()
}

func (a *App) ReadStory(s briefing.Story) {
	a.mu.Lock()
	if s.Sponsored {
		a.state.Metrics.SponsoredClicks++
	} else {
		a.state.Clicks[s.Category]++
		a.state.Metrics.StoriesRead++
	}
	a.mu.Unlock()
	a.storyEvent(s)
	a.saveState()
}

// MuteGame stops briefings for a game (reversible from the tray menu).
func (a *App) MuteGame(key string) {
	a.mu.Lock()
	a.settings.MutedGames[key] = true
	s := a.settings
	if a.active != nil && a.active.game.Key == key {
		a.active.visible = false
	}
	a.mu.Unlock()
	a.SetSettings(s)
	a.setOnScreen("")
	a.UI.Hide()
}

// UnmuteAndShow is a click on the "Briefings are off for <game>" notice:
// turn that game's briefings back on and show it now if it's running.
func (a *App) UnmuteAndShow(ctx context.Context, key string) {
	a.SetGameShow(key, true)
	a.mu.Lock()
	var g *detect.Game
	if a.active != nil && a.active.game.Key == key {
		cp := a.active.game
		g = &cp
	}
	a.mu.Unlock()
	if g != nil {
		a.onStart(ctx, *g)
		return
	}
	a.ShowGame(key)
}

// SetGameShow is the overlay's "Show this when I launch <game>" checkbox.
// Unticking keeps the current briefing open and stops future ones for this
// game; ticking again restores them. Reversible from the tray as well.
// noteTabsLocked (a.mu held): after a successful check, records which tabs
// have something (GameState.TabsSeen: a tab stays 7 days after its
// content goes; founder, 2026-12-17) and, when a game's tab line changes,
// logs it and saves what the briefing was built from (shown/<game>.json),
// so a replay matches the screen (QA v0.94.6-RC).
func (a *App) noteTabsLocked(key string, b briefing.Briefing, items []sources.Item) {
	if b.State != briefing.StateFresh && b.State != briefing.StateCaughtUp {
		return
	}
	gs := a.state.Games[key]
	if gs == nil {
		return
	}
	now := a.Now()
	filled, empty := layout.FilledDests(b)
	if gs.TabsSeen == nil {
		gs.TabsSeen = map[string]time.Time{}
	}
	for _, id := range filled {
		gs.TabsSeen[id] = now
	}
	var held, hidden []string
	for _, id := range empty {
		if t, ok := gs.TabsSeen[id]; ok && now.Sub(t) <= layout.TabHold {
			held = append(held, id+" (last "+t.Format("Jan 2 15:04")+")")
		} else {
			delete(gs.TabsSeen, id)
			hidden = append(hidden, id)
		}
	}
	line := fmt.Sprintf("filled %v; held %v; hidden %v; titles %v", filled, held, hidden, gs.Intel.Pins)
	if a.tabNote == nil {
		a.tabNote, a.snapAt = map[string]string{}, map[string]time.Time{}
	}
	changed := a.tabNote[key] != line
	if changed {
		a.tabNote[key] = line
		a.Log("tabs %s: %s", b.GameName, line)
	}
	if !changed && now.Sub(a.snapAt[key]) < 10*time.Minute {
		return
	}
	a.snapAt[key] = now
	st, err1 := json.Marshal(gs) // now, under a.mu: the state keeps changing
	raw, err2 := json.Marshal(items)
	if err1 != nil || err2 != nil || a.Store == nil {
		return
	}
	a.bg.Add(1)
	safe.Go("shown snapshot", func() {
		defer a.bg.Done()
		_ = a.Store.SaveShownSnapshot(store.ShownSnapshot{Key: key, Now: now, State: st, Items: raw})
	})
}

// SetIntelPrefs saves a game's intelligence choices (ADR-0021; local).
func (a *App) SetIntelPrefs(key string, p store.IntelPrefs) {
	a.mu.Lock()
	gs := a.state.Games[key]
	if gs == nil {
		a.mu.Unlock()
		return
	}
	filterChanged := !sameStrings(gs.Intel.Pins, p.Pins)
	if filterChanged {
		// Logged (QA v0.94.6-RC: Call of Duty's Black Ops 7 choice became
		// "All titles" between two passes, with no record of when).
		a.Log("title choice for %s: %v -> %v", key, gs.Intel.Pins, p.Pins)
	}
	gs.Intel = p
	if a.last.GameKey == key {
		a.last.IntelPrefs = p
	}
	a.mu.Unlock()
	if filterChanged && a.IntelProfile != nil {
		if pr := a.IntelProfile(key); pr != nil && pr.Pins != nil && pr.Pins.Filter {
			defer func() {
				a.bg.Add(1)
				safe.Go("show game", func() { defer a.bg.Done(); a.ShowGame(key) }) // rebuilt with the chosen titles
			}()
		}
	}
	a.saveState()
}

func (a *App) SetGameShow(key string, show bool) {
	a.mu.Lock()
	if show {
		delete(a.settings.MutedGames, key)
	} else {
		a.settings.MutedGames[key] = true
	}
	s := a.settings
	a.mu.Unlock()
	a.SetSettings(s)
}

// SetPaused pauses or resumes briefings (tray). Detection keeps running so
// sessions are still recorded; nothing is shown while paused.
func (a *App) SetPaused(p bool) {
	a.mu.Lock()
	a.paused = p
	a.mu.Unlock()
}

// Paused reports whether briefings are paused.
func (a *App) Paused() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.paused
}

// ClearData deletes learned state and cached stories (tray › Settings ›
// Clear local data). Settings are kept.
func (a *App) ClearData() error {
	a.mu.Lock()
	a.state = &store.State{Games: map[string]*store.GameState{}, Clicks: map[sources.Category]int{}, SponsorSeen: map[string]int64{}}
	a.snapFavsLocked()
	a.mu.Unlock()
	if err := a.Store.ClearCache(); err != nil {
		return err
	}
	a.saveState()
	return nil
}

// ResetSettings restores defaults (tray › Settings › Reset settings).
func (a *App) ResetSettings() { a.SetSettings(store.DefaultSettings()) }

// UnmuteAll clears all muted games.
func (a *App) UnmuteAll() {
	a.mu.Lock()
	a.settings.MutedGames = map[string]bool{}
	s := a.settings
	a.mu.Unlock()
	a.SetSettings(s)
}

// ShowLast re-opens the current game's briefing, or the most recent one
// when no game is running (tray "Open latest briefing", Alt+Shift+A).
func (a *App) ShowLast() bool {
	a.mu.Lock()
	s := a.active
	var b briefing.Briefing
	switch {
	case s != nil && s.current.GameKey != "":
		s.visible = true
		b = s.current
	case a.last.GameKey != "":
		b = a.last
		a.lastVisible = true
	default:
		// Nothing shown since AFKed started (QA v0.94.9 to v0.95.1-RC3:
		// the tray's "Open latest briefing" did nothing after a restart):
		// the game played last, from the cache.
		key := a.lastPlayedLocked()
		a.mu.Unlock()
		if key == "" {
			return false
		}
		return a.ShowGame(key)
	}
	a.mu.Unlock()
	a.setOnScreen(b.GameKey)
	a.UI.Show(b)
	return true
}

// ToggleLast is the hotkey: bring the briefing back, or close it if open.
func (a *App) ToggleLast() bool {
	a.mu.Lock()
	open := (a.active != nil && a.active.visible) || (a.active == nil && a.lastVisible)
	a.mu.Unlock()
	if open {
		a.mu.Lock()
		a.lastVisible = false
		key := a.settings.Hotkey
		a.mu.Unlock()
		a.dismiss(false)
		// Hidden by the shortcut: say how to get it back (B89: "no
		// visible way back on screen").
		if HiddenNotifier != nil {
			msg := "Press " + HotkeyLabel(key) + " or click the tray icon to bring your briefing back."
			if strings.EqualFold(key, "off") {
				msg = "Click the AFKed tray icon to bring your briefing back."
			}
			HiddenNotifier("AFKed hidden", msg)
		}
		return true
	}
	a.mu.Lock()
	a.state.Metrics.HotkeyOpens++ // a manual reopen, never a launch briefing
	a.mu.Unlock()
	return a.ShowLast()
}

// MutedCount returns how many games are muted.
func (a *App) MutedCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.settings.MutedGames)
}

// Metrics returns a copy of the local metrics (for tests and diagnostics).
func (a *App) Metrics() store.Metrics {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state.Metrics
}

func (a *App) saveState() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.Store.SaveState(a.state, a.Now()); err != nil {
		a.Log("save state: %v", err)
	}
}

func (a *App) profile() briefing.Profile {
	if a.Profile == nil {
		return briefing.Profile{}
	}
	return a.Profile()
}

// RefreshNow is the header's refresh button: a real check of the game's
// sources with the signature animation, then the briefing back on the tab
// the player was on, new items highlighted. One refresh per game at a time;
// a failure keeps what was there and says so; a dismissed overlay is never
// reopened by it.
func (a *App) RefreshNow(ctx context.Context, key string) bool { return a.refreshNow(ctx, key, true) }

// RefreshFromOverlay is the overlay's own Refresh button.
func (a *App) RefreshFromOverlay(ctx context.Context, key string) bool {
	// The player pressed Refresh in the overlay, so it's on screen whatever
	// AFKed last recorded (founder, 2026-12-15: closed at 13:10, refreshed
	// from the small icon at 14:06, the check thought nothing was showing
	// and the loading screen never ended).
	a.setOnScreen(key)
	a.mu.Lock()
	a.lastVisible = true
	if a.active != nil && a.active.game.Key == key {
		a.active.visible = true
	}
	busy := a.refreshing[key]
	a.mu.Unlock()
	if busy {
		return false // the check already running will update the screen
	}
	return a.refreshNow(ctx, key, true)
}

// StaleAfter: a saved briefing older than this is checked again in the
// background when the player opens it (v0.71 P0.3, default 3 h).
const StaleAfter = 3 * time.Hour

// RefreshInPlace is a manual check without the loading screen: the
// briefing updates where it is (opening AFKed from its small icon).
func (a *App) RefreshInPlace(ctx context.Context, key string) bool {
	return a.refreshNow(ctx, key, false)
}

func (a *App) refreshNow(ctx context.Context, key string, animate bool) bool {
	a.mu.Lock()
	if a.refreshing == nil {
		a.refreshing = map[string]bool{}
	}
	if a.refreshing[key] || key == "" {
		a.mu.Unlock()
		return false
	}
	var g detect.Game
	var base *store.GameState
	var prev briefing.Briefing
	active := a.active != nil && a.active.game.Key == key
	switch {
	case active:
		g, base, prev = a.active.game, a.active.base, a.active.current
	case a.state.Games[key] != nil:
		gs := a.state.Games[key]
		g = detect.Game{Key: key, Name: gs.Name, SteamAppID: gs.SteamAppID}
		base, prev = cloneGame(gs), a.last
	default:
		a.mu.Unlock()
		return false
	}
	a.refreshing[key] = true
	cp := personality.Default().PickRefresh(g.Name, a.state.RecentPhrases, a.Now(), nil)
	a.state.RecentPhrases = personality.Remember(a.state.RecentPhrases, cp.IDs, 60)
	a.state.Metrics.ManualRefreshes++
	a.pickFooterLocked(key) // a manual refresh rotates the footer copy
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.refreshing, key)
		a.mu.Unlock()
	}()

	var cached []sources.Item
	var cachedAt time.Time
	if c := a.loadNews(key); c != nil {
		cached, cachedAt = c.Items, c.FetchedAt
	}
	// Manual refresh never causes uncontrolled requests: checked moments
	// ago means the answer is already here (Founder Cost Mandate §12).
	if len(cached) > 0 && a.Now().Sub(cachedAt) < 2*time.Minute {
		a.mu.Lock()
		lb := a.buildLocked(g, base, cached, cachedAt, true, false)
		b := a.buildLocked(g, base, cached, cachedAt, false, false)
		a.mu.Unlock()
		lb.LoadingIntro, lb.LoadingPhrases, lb.Animate = "", cp.Phrases, true
		b.Note, b.NoteKind = "Already up to date · checked moments ago", "caughtup"
		if a.visibleFor(key) {
			if animate {
				a.UI.Update(lb) // founder: the refresh button always shows the animation
			}
			a.UI.Update(b)
		}
		return true
	}
	a.mu.Lock()
	lb := a.buildLocked(g, base, cached, cachedAt, true, false)
	a.mu.Unlock()
	lb.LoadingIntro, lb.LoadingPhrases, lb.Animate = "", cp.Phrases, true
	if !a.visibleFor(key) {
		return false
	}
	if animate {
		a.UI.Update(lb)
	}

	// The loading screen's progress bar moves with every source checked,
	// as on launch (audit 2026-12-14 P1-13: a first open from search sat
	// 4-7 s on a screen with no progress).
	var plast time.Time
	var pmu sync.Mutex
	pctx := sources.WithProgress(ctx, &sources.Progress{OnChange: func(done, total int) {
		pmu.Lock()
		defer pmu.Unlock()
		if t := time.Now(); t.Sub(plast) > 120*time.Millisecond || done == total {
			plast = t
			if pu, ok := a.UI.(ProgressUI); ok {
				pu.Progress(key, done, total)
			}
		}
	}})
	items, err := a.refresh(pctx, key, g.SteamAppID)
	if errors.Is(ctx.Err(), context.Canceled) {
		return false // the player moved on: nothing to show, nothing failed
	}
	a.mu.Lock()
	var b briefing.Briefing
	if err != nil {
		b = a.buildLocked(g, base, cached, cachedAt, false, true)
		b.Note, b.NoteKind = "Couldn't refresh right now: showing what AFKed already had", "failed"
	} else {
		b = a.buildLocked(g, base, items, a.Now(), false, false)
		n := markFresh(prev, &b)
		if n > 0 {
			b.Note, b.NoteKind = fmt.Sprintf("%d new since you last looked", n), "new"
			if n == 1 {
				b.Note = "1 new since you last looked"
			}
		} else {
			b.Note, b.NoteKind = "Already caught up · checked just now", "caughtup"
		}
	}
	if active && a.active != nil && a.active.game.Key == key {
		a.active.current = b
	}
	if a.last.GameKey == key || a.last.GameKey == "" {
		a.last = b // never the game the player already left
	}
	a.mu.Unlock()
	if a.visibleFor(key) {
		a.UI.Update(b)
	}
	a.saveState()
	return err == nil
}

// settleShown: a briefing shown as "checking" always resolves. When the
// check it waited on was skipped (another refresh of the same game was
// already running, such as the background sweep), that run's result is
// shown here once it ends, or the saved state with its real age (audit
// 2026-12-14 P1-6: Elden Ring and BG3 stayed on "Checking what changed…").
func (a *App) settleShown(key string) {
	for i := 0; i < 600; i++ { // ≤60 s; a refresh has its own timeouts
		a.mu.Lock()
		busy := a.refreshing[key]
		a.mu.Unlock()
		if !busy {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	a.mu.Lock()
	checking := a.last.GameKey == key && (a.last.State == briefing.StateLoading || a.last.State == briefing.StateRefreshing)
	gs := a.state.Games[key]
	a.mu.Unlock()
	if !checking || gs == nil {
		return
	}
	var items []sources.Item
	var at time.Time
	if c := a.loadNews(key); c != nil {
		items, at = c.Items, c.FetchedAt
	}
	g := detect.Game{Key: key, Name: gs.Name, SteamAppID: gs.SteamAppID}
	a.mu.Lock()
	// Still this game's check on screen? Another game opened since then
	// keeps its own briefing (founder, 2026-12-14: briefing games in a row).
	if a.last.GameKey != key || (a.last.State != briefing.StateLoading && a.last.State != briefing.StateRefreshing) {
		a.mu.Unlock()
		return
	}
	b := a.buildLocked(g, cloneGame(gs), items, at, false, at.IsZero())
	if a.active != nil && a.active.game.Key == key {
		a.active.current = b
	}
	a.last = b
	a.mu.Unlock()
	if a.visibleFor(key) {
		a.UI.Update(b)
	}
}

// visibleFor: the overlay is showing this game's briefing (never reopen a
// dismissed overlay).
func (a *App) visibleFor(key string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return key != "" && a.onScreen == key
}

func (a *App) setOnScreen(key string) {
	a.mu.Lock()
	if key != a.onScreen {
		a.onScreenSince = a.Now() // Time to Play XP needs 10 s on screen
	}
	a.onScreen = key
	a.mu.Unlock()
}

// CurrentGame: the game the overlay is about (the running one, else the
// last briefing), for per-game settings.
func (a *App) CurrentGame() (key, name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active != nil {
		return a.active.game.Key, a.active.game.Name
	}
	return a.last.GameKey, a.last.GameName
}

// ResetPersonalization forgets what AFKed learned locally (opened
// categories, phrase history). Games and settings are kept.
func (a *App) ResetPersonalization() {
	a.mu.Lock()
	a.state.Clicks = map[sources.Category]int{}
	a.state.Useful = nil // "Was this useful?" answers
	for _, gs := range a.state.Games {
		gs.Rated = nil
	}
	a.state.RecentPhrases = nil
	a.mu.Unlock()
	a.saveState()
}

// markFresh flags stories in b that weren't in prev (by member IDs) as
// Fresh and returns how many.
func markFresh(prev briefing.Briefing, b *briefing.Briefing) int {
	had := map[string]bool{}
	for _, s := range prev.Stories {
		for _, id := range s.MemberIDs {
			had[id] = true
		}
	}
	n := 0
	for i, s := range b.Stories {
		isNew := !s.Earlier && !s.Sponsored
		for _, id := range s.MemberIDs {
			if had[id] {
				isNew = false
			}
		}
		if isNew {
			b.Stories[i].Fresh = true
			n++
		}
	}
	return n
}

func (a *App) entityIcons(key string) map[string]string {
	if a.EntityIcons == nil {
		return nil
	}
	return a.EntityIcons(key)
}

// quietRelaunch: the same game was launched within RelaunchWindow, the
// player didn't ask for "always", and the briefing has nothing new.
func (a *App) quietRelaunch(base *store.GameState, b briefing.Briefing, now time.Time) bool {
	a.mu.Lock()
	always := a.settings.Relaunch != "quiet" // founder 2026-12-07: every launch shows by default
	a.mu.Unlock()
	if always || a.RelaunchWindow <= 0 || base == nil || base.LastStart.IsZero() || len(base.Shown) == 0 {
		return false
	}
	if now.Sub(base.LastStart) > a.RelaunchWindow {
		return false
	}
	return (b.Recap || b.NewsCount() == 0) && !b.LatestPatchNew
}

// steamIDLocked: the Steam app a game's pictures come from: the one AFKed
// knows (catalog, launcher), else the store lookup. Every screen uses this,
// so a logo that shows in Discover and the game browser also shows in the
// briefing (founder, 2026-12-11: "make sure logos showing everywhere").
// a.mu held.
func (a *App) steamIDLocked(key, name string, known int) int {
	id := known
	if id == 0 && a.SteamAppFor != nil {
		id = a.SteamAppFor(key, name)
	}
	if id == 0 {
		if l, ok := a.state.ArtLookup[key]; ok {
			id = l.SteamAppID
		}
	}
	return id
}

func (a *App) brandLogo(key string) string {
	if a.BrandLogo == nil {
		return ""
	}
	return a.BrandLogo(key)
}

// viewedKeep: how long viewed marks are kept (old stories never return).
const viewedKeep = 120 * 24 * time.Hour

// Viewed records intelligence the player looked at in a game's briefing
// (tab indicators). Local only; old marks are pruned.
func (a *App) Viewed(key string, ids []string) {
	if len(ids) == 0 {
		return
	}
	a.mu.Lock()
	gs := a.state.Games[key]
	if gs == nil {
		a.mu.Unlock()
		return
	}
	if gs.Viewed == nil {
		gs.Viewed = map[string]int64{}
	}
	now := a.Now()
	if gs.ViewedSig == nil {
		gs.ViewedSig = map[string]string{}
	}
	shown := a.shownLocked(key)
	for _, id := range ids {
		if id != "" {
			gs.Viewed[id] = now.Unix()
			if st, ok := shown[id]; ok {
				gs.ViewedSig[id] = briefing.StorySig(st) // what it said when read
			}
		}
	}
	for id := range gs.ViewedSig {
		if _, ok := gs.Viewed[id]; !ok {
			delete(gs.ViewedSig, id)
		}
	}
	// AFKed XP: the Catch Up of a briefing with something new was seen.
	for _, id := range ids {
		if strings.HasPrefix(id, "overview:") && a.last.GameKey == key && a.last.NewsCount() > 0 {
			a.briefReadLocked(key, strings.TrimPrefix(id, "overview:"))
		}
	}
	cut := now.Add(-viewedKeep).Unix()
	for id, t := range gs.Viewed {
		if t < cut {
			delete(gs.Viewed, id)
		}
	}
	a.mu.Unlock()
	a.saveState()
}

// dismissHold: how long a closed briefing stays closed when the same game
// is detected again without a real break (process hand-offs, restarts).
const dismissHold = 10 * time.Minute

// recentlyDismissed: the player closed this game's briefing moments ago and
// the game hasn't really been away since (stopped for under a minute, or
// not at all). A real quit and relaunch shows the briefing as usual.
func (a *App) recentlyDismissed(key string, base *store.GameState, now time.Time) bool {
	a.mu.Lock()
	t, ok := a.dismissed[key]
	a.mu.Unlock()
	if !ok || now.Sub(t) > dismissHold {
		return false
	}
	if base == nil || base.LastEnd.IsZero() || base.LastEnd.Before(t) {
		return true
	}
	return now.Sub(base.LastEnd) < time.Minute
}

// familyHandOff: detection moved between games of one product (Call of
// Duty HQ and Black Ops 7) while the player had the briefing closed: the
// same play session, so it stays closed.
func (a *App) familyHandOff(prev string, prevVisible bool, next string) bool {
	if prev == "" || prev == next || prevVisible || a.Family == nil {
		return false
	}
	f := a.Family(prev)
	return f != "" && f == a.Family(next)
}

// steamRecheck: how long before an unmatched game is looked up again.
const steamRecheck = 30 * 24 * time.Hour

// resolveSteam gives a game AFKed doesn't recognise its Steam identity
// (news and art), once, in the background. The briefing on screen updates
// when it is that game's.
func (a *App) resolveSteam(ctx context.Context, g detect.Game) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	id, name, err := a.SteamResolve(ctx, g.Name)
	now := a.Now()
	a.mu.Lock()
	gs := a.state.Games[g.Key]
	if gs == nil {
		a.mu.Unlock()
		return
	}
	if err != nil {
		a.mu.Unlock()
		a.Log("steam lookup for %s failed: %v", g.Name, err)
		return
	}
	gs.SteamChecked = now
	if id == 0 {
		a.mu.Unlock()
		a.Log("steam lookup: no exact match for %q", g.Name)
		a.saveState()
		return
	}
	gs.SteamAppID = id
	if a.active != nil && a.active.game.Key == g.Key {
		a.active.game.SteamAppID = id
	}
	a.mu.Unlock()
	a.Log("steam lookup: %s is Steam app %d (%s)", g.Name, id, name)
	a.saveState()
	if a.visibleFor(g.Key) {
		a.RefreshNow(ctx, g.Key)
	}
}

// aliased maps a detected game to the game the player said it is.
func (a *App) aliased(g detect.Game) detect.Game {
	a.mu.Lock()
	al, ok := a.settings.GameAliases[g.Key]
	a.mu.Unlock()
	if !ok || al.Key == "" {
		return g
	}
	return detect.Game{Key: al.Key, Name: al.Name, SteamAppID: al.SteamAppID, PID: g.PID, Source: "player"}
}

// FixSearch runs "Which game is this?" for the game on screen: catalog and
// Steam matches for the player's query, shown as they arrive.
func (a *App) FixSearch(ctx context.Context, key, q string) {
	q = strings.TrimSpace(q)
	if key == "" || q == "" || a.FixCandidates == nil {
		return
	}
	a.setFix(key, briefing.FixSearch{Query: q, Searching: true})
	a.bg.Add(1)
	safe.Go("app.go:2226", func() {
		defer a.bg.Done()
		ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		res, err := a.FixCandidates(ctx, q)
		a.setFix(key, briefing.FixSearch{Query: q, Results: res, Failed: err != nil && len(res) == 0})
	})
}

// setFix stores the search state and updates the briefing on screen.
func (a *App) setFix(key string, f briefing.FixSearch) {
	a.mu.Lock()
	if a.fix == nil {
		a.fix = map[string]briefing.FixSearch{}
	}
	a.fix[key] = f
	var b briefing.Briefing
	switch {
	case a.active != nil && a.active.game.Key == key && a.active.current.GameKey == key:
		b = a.active.current
	case a.last.GameKey == key:
		b = a.last
	}
	a.mu.Unlock()
	if b.GameKey == "" || !a.visibleFor(key) {
		return
	}
	b.Fix = f
	a.UI.Update(b)
}

// FixGame: the player says the detected game `key` is `pick`. Remembered on
// this PC (settings.GameAliases); the briefing switches to that game now.
func (a *App) FixGame(ctx context.Context, key string, pick briefing.GameRef) {
	if key == "" || pick.Key == "" || key == pick.Key {
		return
	}
	a.mu.Lock()
	s := a.settings
	al := make(map[string]store.GameAlias, len(s.GameAliases)+1)
	for k, v := range s.GameAliases {
		al[k] = v
	}
	al[key] = store.GameAlias{Key: pick.Key, Name: pick.Name, SteamAppID: pick.SteamAppID}
	s.GameAliases = al
	delete(a.fix, key)
	running := a.active != nil && a.active.game.Key == key
	var pid uint32
	if running {
		pid = a.active.game.PID
	}
	if a.state.Games[pick.Key] == nil {
		now := a.Now()
		prev := a.state.Games[key]
		ng := &store.GameState{Name: pick.Name, SteamAppID: pick.SteamAppID, FirstSeen: now, Shown: map[string]int64{}}
		if prev != nil {
			ng.FirstSeen, ng.LastStart, ng.LastEnd, ng.AwaySince, ng.Launches = prev.FirstSeen, prev.LastStart, prev.LastEnd, prev.AwaySince, prev.Launches
		}
		a.state.Games[pick.Key] = ng
	}
	a.mu.Unlock()
	a.SetSettings(s)
	a.Log("player identified %s as %s (%s)", key, pick.Name, pick.Key)
	if running {
		a.onStart(ctx, detect.Game{Key: pick.Key, Name: pick.Name, SteamAppID: pick.SteamAppID, PID: pid, Source: "player"})
		return
	}
	a.saveState()
	a.ShowGame(pick.Key)
}

// shownLocked: the stories of the briefing on screen for a game, by every
// ID they carry (lead and merged items).
func (a *App) shownLocked(key string) map[string]briefing.Story {
	var b briefing.Briefing
	switch {
	case a.active != nil && a.active.game.Key == key && a.active.current.GameKey == key:
		b = a.active.current
	case a.last.GameKey == key:
		b = a.last
	}
	out := map[string]briefing.Story{}
	add := func(st briefing.Story) {
		for _, id := range briefing.ViewIDs(st) {
			out[id] = st
		}
	}
	for _, st := range b.Stories {
		add(st)
	}
	if b.LatestPatch != nil {
		add(*b.LatestPatch)
	}
	return out
}

// preferencesLocked: the ranking's personal signal. Clicks, plus "Was this
// useful?" answers weighted three clicks each (never below zero).
func (a *App) preferencesLocked() map[sources.Category]int {
	if len(a.state.Useful) == 0 {
		return a.state.Clicks
	}
	out := map[sources.Category]int{}
	for c, n := range a.state.Clicks {
		out[c] = n
	}
	for c, n := range a.state.Useful {
		if v := out[c] + 3*n; v > 0 {
			out[c] = v
		} else {
			delete(out, c)
		}
	}
	return out
}

// Feedback records "Was this useful?" for a story the player read. It
// tunes which kinds of stories rank higher, locally on this PC.
func (a *App) Feedback(key, id string, useful bool) {
	a.mu.Lock()
	gs := a.state.Games[key]
	st, ok := a.shownLocked(key)[id]
	if gs == nil || !ok {
		a.mu.Unlock()
		return
	}
	v := int8(-1)
	if useful {
		v = 1
	}
	prev := gs.Rated[id]
	if gs.Rated == nil {
		gs.Rated = map[string]int8{}
	}
	gs.Rated[id] = v
	if a.state.Useful == nil {
		a.state.Useful = map[sources.Category]int{}
	}
	n := a.state.Useful[st.Category] - int(prev) + int(v) // changing an answer replaces it
	if n > 10 {
		n = 10
	} else if n < -10 {
		n = -10
	}
	a.state.Useful[st.Category] = n
	var b briefing.Briefing
	if a.active != nil && a.active.game.Key == key && a.active.current.GameKey == key {
		b = a.active.current
	} else if a.last.GameKey == key {
		b = a.last
	}
	a.mu.Unlock()
	a.saveState()
	if b.GameKey == key && a.visibleFor(key) {
		r := map[string]int8{}
		for k, x := range b.Rated {
			r[k] = x
		}
		r[id] = v
		b.Rated = r
		a.UI.Update(b)
	}
}

// showKind describes a briefing for the log.
func showKind(b briefing.Briefing) string {
	switch {
	case b.NoSources:
		return "no sources for this game yet"
	case b.Animate:
		return "loading, checking sources"
	case b.CaughtUp:
		return "all caught up"
	}
	return fmt.Sprintf("%d new", b.NewsCount())
}

// onTopic drops creator videos that are clearly about a different game
// (founder 2026-12-09: GTA 6 videos from Call of Duty creators showed in the
// Call of Duty briefing). Official and press items are never filtered here.
// playedEditionLocked: for a key without an edition (the umbrella Call of
// Duty entry), the edition of the same game played most recently ("" for
// none). a.mu held.
func (a *App) playedEditionLocked(key string) string {
	if strings.Contains(key, "@") {
		return ""
	}
	best, at := "", int64(0)
	for k, gs := range a.state.Games {
		base, ed, ok := strings.Cut(k, "@")
		if !ok || base != key || gs == nil {
			continue
		}
		if t := gs.LastEnd.Unix(); best == "" || t > at {
			best, at = ed, t
		}
	}
	return best
}

func (a *App) onTopic(key string, items []sources.Item) []sources.Item {
	if a.OffTopic == nil && a.InScope == nil {
		return items
	}
	out := items[:0:0]
	for _, it := range items {
		// Creators' videos and press articles both (tester P1, 2026-12-13:
		// a Rock Paper Shotgun Armored Core article was Elden Ring's Meta).
		// The game's own official posts are never filtered here.
		if a.OffTopic != nil && !it.Official && it.Role != "official" && a.OffTopic(key, it.Title) {
			continue
		}
		if a.InScope != nil && !a.InScope(key, it) {
			continue
		}
		out = append(out, it)
	}
	return out
}

// gameStateLocked returns the game's state (creating it). a.mu held.
func (a *App) resGameLocked(key string) *store.GameState {
	gs := a.state.Games[key]
	if gs == nil {
		gs = &store.GameState{Name: key}
		a.state.Games[key] = gs
	}
	return gs
}

// ResourcePrefs: the player's starred, pinned and recently opened
// resources for a game (Toolkit; local only). Stars and pins belong to
// the game they were made on (v0.71 P0.5).
func (a *App) ResourcePrefs(key string) resources.Prefs {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := resources.Prefs{Favorites: map[string]bool{}, Pinned: map[string]bool{}, Opened: map[string]time.Time{},
		AllEditions: map[string]bool{}, Share: map[string]string{}}
	a.migrateToolsLocked(key)
	for _, f := range a.state.FavToolsByGame[key] {
		if a.servesLocked(f.ID, key) {
			p.Favorites[f.ID] = true
		}
	}
	for _, id := range a.state.PinToolsByGame[key] {
		if !p.Favorites[id] {
			continue
		}
		p.Pinned[id] = true
		if a.ToolEditions != nil {
			if fam, keys := a.ToolEditions(id, key); len(keys) > 1 {
				p.Share[id] = fam
				all := true
				for _, k := range keys {
					all = all && contains(a.state.PinToolsByGame[k], id)
				}
				p.AllEditions[id] = all
			}
		}
	}
	if gs := a.state.Games[key]; gs != nil {
		for id, t := range gs.ResOpened {
			p.Opened[id] = time.Unix(t, 0)
		}
	}
	return p
}

// servesLocked: the render guard (P0.5). A star or pin for a resource not
// mapped to this game is dropped from the page and logged.
func (a *App) servesLocked(id, key string) bool {
	if a.ToolServes == nil || a.ToolServes(id, key) {
		return true
	}
	if a.toolWarned == nil {
		a.toolWarned = map[string]bool{}
	}
	if !a.toolWarned[id+" "+key] && a.Log != nil {
		a.toolWarned[id+" "+key] = true
		a.Log("toolkit: %s is not mapped to %s; not shown", id, key)
	}
	return false
}

// ToggleResourceFavorite stars or unstars a resource on this game.
func (a *App) ToggleResourceFavorite(key, id string) {
	var info *resources.Resource
	if a.Resources != nil {
		for _, r := range a.Resources(key) {
			if r.ID == id {
				r := r
				info = &r
			}
		}
	}
	a.mu.Lock()
	a.migrateToolsLocked(key)
	if a.state.FavToolsByGame == nil {
		a.state.FavToolsByGame = map[string][]store.FavTool{}
	}
	found := false
	var out []store.FavTool
	for _, f := range a.state.FavToolsByGame[key] {
		if f.ID == id {
			found = true
			continue
		}
		out = append(out, f)
	}
	if !found && info != nil {
		out = append(out, favOf(*info))
	}
	setFavs(a.state, key, out)
	if found { // unstarred: off the minimized icon too
		setPins(a.state, key, without(a.state.PinToolsByGame[key], id))
	}
	a.mu.Unlock()
	a.saveState()
}

func favOf(r resources.Resource) store.FavTool {
	cat := ""
	if len(r.Categories) > 0 {
		cat = r.Categories[0]
	}
	return store.FavTool{ID: r.ID, Name: r.Name, URL: r.URL, Desc: r.Desc, Category: cat}
}

func setFavs(st *store.State, key string, fs []store.FavTool) {
	if len(fs) == 0 {
		delete(st.FavToolsByGame, key)
		return
	}
	if st.FavToolsByGame == nil {
		st.FavToolsByGame = map[string][]store.FavTool{}
	}
	st.FavToolsByGame[key] = fs
}

func setPins(st *store.State, key string, ids []string) {
	if len(ids) == 0 {
		delete(st.PinToolsByGame, key)
		return
	}
	if st.PinToolsByGame == nil {
		st.PinToolsByGame = map[string][]string{}
	}
	st.PinToolsByGame[key] = ids
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// MaxPinned: starred sites that fit on the minimized icon (per game).
const MaxPinned = 3

// ToggleResourcePin puts a starred site on this game's minimized icon, or
// takes it off. A fourth pin replaces the oldest one.
func (a *App) ToggleResourcePin(key, id string) {
	a.mu.Lock()
	a.migrateToolsLocked(key)
	a.pinLocked(key, id, !contains(a.state.PinToolsByGame[key], id))
	a.mu.Unlock()
	a.saveState()
}

// pinLocked pins or unpins one game's site (starring it there if needed).
func (a *App) pinLocked(key, id string, on bool) {
	pins := without(a.state.PinToolsByGame[key], id)
	if on {
		if !hasFavTool(a.state.FavToolsByGame[key], id) {
			fav, ok := a.favFromLocked(key, id)
			if !ok {
				return
			}
			setFavs(a.state, key, append(a.state.FavToolsByGame[key], fav))
		}
		pins = append(pins, id)
		if len(pins) > MaxPinned {
			pins = pins[len(pins)-MaxPinned:]
		}
	}
	setPins(a.state, key, pins)
}

// favFromLocked: a star for id, from any game's stars or this game's Toolkit.
func (a *App) favFromLocked(key, id string) (store.FavTool, bool) {
	for _, fs := range a.state.FavToolsByGame {
		for _, f := range fs {
			if f.ID == id {
				return f, true
			}
		}
	}
	if a.Resources != nil {
		for _, r := range a.Resources(key) {
			if r.ID == id {
				return favOf(r), true
			}
		}
	}
	return store.FavTool{}, false
}

func hasFavTool(xs []store.FavTool, id string) bool {
	for _, x := range xs {
		if x.ID == id {
			return true
		}
	}
	return false
}

// ToggleResourcePinAll: "Pin for all WoW editions" (P0.5). Pins the site on
// every edition it serves, or, when it already is, keeps it on this one
// only. Never across families: ToolEditions lists one game's editions.
func (a *App) ToggleResourcePinAll(key, id string) {
	if a.ToolEditions == nil {
		return
	}
	_, keys := a.ToolEditions(id, key)
	if len(keys) < 2 {
		return
	}
	a.mu.Lock()
	all := true
	for _, k := range keys {
		all = all && contains(a.state.PinToolsByGame[k], id)
	}
	for _, k := range keys {
		a.pinLocked(k, id, !all || k == key)
	}
	a.mu.Unlock()
	a.saveState()
}

// migrateToolsLocked moves a game's pre-v0.70 per-game stars and pins into
// that game's lists (once). a.mu held.
func (a *App) migrateToolsLocked(key string) {
	gs := a.state.Games[key]
	if gs == nil || (len(gs.ResFav) == 0 && len(gs.ResPin) == 0) || a.Resources == nil {
		return
	}
	for _, r := range a.Resources(key) {
		for _, id := range gs.ResFav {
			if r.ID == id && !hasFavTool(a.state.FavToolsByGame[key], id) {
				setFavs(a.state, key, append(a.state.FavToolsByGame[key], favOf(r)))
			}
		}
	}
	for _, id := range gs.ResPin {
		pins := a.state.PinToolsByGame[key]
		if hasFavTool(a.state.FavToolsByGame[key], id) && !contains(pins, id) && len(pins) < MaxPinned {
			setPins(a.state, key, append(pins, id))
		}
	}
	gs.ResFav, gs.ResPin = nil, nil
}

// ResourcesFor: a game's Toolkit plus the sites starred on this game that
// the Toolkit doesn't list.
func (a *App) ResourcesFor(key string) []resources.Resource {
	var out []resources.Resource
	if a.Resources != nil {
		out = a.Resources(key)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.mergeFavToolsLocked(key, out)
}

func (a *App) mergeFavToolsLocked(key string, res []resources.Resource) []resources.Resource {
	var favs []store.FavTool
	for _, f := range a.state.FavToolsByGame[key] {
		if a.servesLocked(f.ID, key) {
			favs = append(favs, f)
		}
	}
	return mergeFavTools(res, favs)
}

// mergeFavTools appends starred sites the game's Toolkit doesn't list.
func mergeFavTools(res []resources.Resource, favs []store.FavTool) []resources.Resource {
	have := map[string]bool{}
	for _, r := range res {
		have[r.ID] = true
		have[strings.TrimSuffix(strings.ToLower(r.URL), "/")] = true
	}
	for _, f := range favs {
		if have[f.ID] || have[strings.TrimSuffix(strings.ToLower(f.URL), "/")] {
			continue
		}
		r := resources.Resource{ID: f.ID, Name: f.Name, URL: f.URL, Desc: f.Desc, Compat: "universal", Note: "From your favorites"}
		if f.Category != "" {
			r.Categories = []string{f.Category}
		}
		res = append(res, r)
	}
	return res
}

func without(xs []string, id string) []string {
	var out []string
	for _, x := range xs {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}

// ResourceOpened records that the player opened a resource (recent list).
func (a *App) ResourceOpened(key, id string) {
	a.mu.Lock()
	gs := a.resGameLocked(key)
	if gs.ResOpened == nil {
		gs.ResOpened = map[string]int64{}
	}
	gs.ResOpened[id] = a.Now().Unix()
	a.awardLocked(xp.Event{ID: "res:" + key + ":" + id + ":" + a.Now().Format("2006-01-02"), Kind: xp.LinkClick, Game: key, Content: "res:" + id})
	a.mu.Unlock()
	a.saveState()
}

// FavCreators: the player's favorite creators across all games (newest
// first). Local only.
// FavCreatorURLs: the favorite creators' profile addresses, read without
// the app lock (the feed list asks for them while a briefing is built under
// it; v0.50.0 froze at launch taking the lock twice).
func (a *App) FavCreatorURLs() []string {
	if p := a.favURLs.Load(); p != nil {
		return *p
	}
	return nil
}

// snapFavsLocked refreshes the lock-free copy. a.mu held.
func (a *App) snapFavsLocked() {
	var urls []string
	for _, f := range a.state.FavCreators {
		urls = append(urls, f.URL)
	}
	a.favURLs.Store(&urls)
}

func (a *App) FavCreators() []store.FavCreator {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := append([]store.FavCreator(nil), a.state.FavCreators...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Added.After(out[j].Added) })
	return out
}

// SavedVideos: the player's saved videos, newest save first.
func (a *App) SavedVideos() []store.SavedVideo {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]store.SavedVideo(nil), a.state.SavedVideos...)
}

// ToggleSavedVideo saves a video, or removes it if already saved (by URL).
func (a *App) ToggleSavedVideo(v store.SavedVideo) {
	if v.URL == "" {
		return
	}
	a.mu.Lock()
	var out []store.SavedVideo
	found := false
	for _, x := range a.state.SavedVideos {
		if x.URL == v.URL {
			found = true
			continue
		}
		out = append(out, x)
	}
	if !found {
		if v.Added.IsZero() {
			v.Added = a.Now()
		}
		out = append([]store.SavedVideo{v}, out...)
		if len(out) > store.MaxSavedVideos {
			out = out[:store.MaxSavedVideos]
		}
		a.awardLocked(xp.Event{ID: "save:" + v.URL, Kind: xp.Save, Content: "save:" + v.URL})
	}
	a.state.SavedVideos = out
	a.mu.Unlock()
	a.saveState()
}

// ToggleCreatorFavorite stars or unstars a creator (by Key), everywhere.
func (a *App) ToggleCreatorFavorite(fc store.FavCreator) {
	if fc.Key == "" {
		return
	}
	a.mu.Lock()
	out := a.state.FavCreators[:0]
	found := false
	for _, x := range a.state.FavCreators {
		if x.Key == fc.Key {
			found = true
			continue
		}
		out = append(out, x)
	}
	if !found {
		if fc.Added.IsZero() {
			fc.Added = a.Now()
		}
		out = append(out, fc)
		a.awardLocked(xp.Event{ID: "fav:" + fc.Key, Kind: xp.FavCreator, Content: "creator:" + fc.Key})
	}
	a.state.FavCreators = out
	a.snapFavsLocked()
	a.mu.Unlock()
	a.saveState()
}

// touchFavoritesLocked: favorites seen in this game's already-fetched
// creator videos get the game tag and their latest video. No extra
// requests (no favorite polling). a.mu held.
func (a *App) touchFavoritesLocked(game string, items []sources.Item) bool {
	changed := false
	for i := range a.state.FavCreators {
		f := &a.state.FavCreators[i]
		for _, it := range items {
			if it.Kind != "video" || briefing.CreatorKey(it.ChannelURL, it.Source) != f.Key {
				continue
			}
			has := false
			for _, g := range f.Games {
				has = has || g == game
			}
			if !has {
				f.Games = append(f.Games, game)
				changed = true
			}
			if it.Published.After(f.LatestAt) {
				f.LatestTitle, f.LatestURL, f.LatestAt, f.LatestGame = it.Title, it.URL, it.Published, game
				changed = true
			}
		}
	}
	return changed
}

// setArtLocked gives a My Games entry its picture: the Steam art AFKed
// knows (catalog, launcher, or an earlier store lookup), else the official
// logo; with neither, a one-time Steam store lookup by exact name is
// queued (founder, 2026-12-11: "all the logos are still messed up"). a.mu
// held.
func (a *App) setArtLocked(r *briefing.GameRef, known int) {
	if id := a.steamIDLocked(r.Key, r.Name, known); id != 0 {
		r.Art = sources.SteamHeader(id)
		return
	}
	r.Logo = a.brandLogo(r.Key)
	// No Steam art (Fortnite, Epic-only games): the picture the game's
	// official site uses for link previews; the logo if that fails.
	if a.Resources != nil {
		for _, res := range a.Resources(r.Key) {
			if res.Credibility == "official" || hasCat(res.Categories, "Official") {
				if k := images.PageArtKey(res.URL); k != "" {
					r.Art = k
					break
				}
			}
		}
	}
	// Still worth one Steam look even with a logo on file (founder: Fall
	// Guys and Halo Infinite showed letters: their logos didn't load).
	if a.SteamResolve == nil {
		return
	}
	if l, ok := a.state.ArtLookup[r.Key]; ok && a.Now().Sub(l.Checked) < steamRecheck {
		return
	}
	if a.artQueue == nil {
		a.artQueue = map[string]string{}
	}
	a.artQueue[r.Key] = r.Name
}

// ArtName: the name to look a game up by in the Steam store (test builds
// and editions share the main game's art).
func ArtName(name string) string {
	n := strings.TrimSpace(name)
	for _, suf := range []string{" - Insider", " Insider", " Technical Playtest", " Playtest", " Beta", " (Beta)", " Open Beta"} {
		if strings.HasSuffix(strings.ToLower(n), strings.ToLower(suf)) {
			n = strings.TrimSpace(n[:len(n)-len(suf)])
		}
	}
	return n
}

// lookupArt runs queued Steam art lookups in the background (at most 5 per
// run; the store search's daily cap still applies).
func (a *App) lookupArt(ctx context.Context) {
	a.mu.Lock()
	q := a.artQueue
	a.artQueue = nil
	a.mu.Unlock()
	n := 0
	for key, name := range q {
		if n == 5 || ctx.Err() != nil {
			break
		}
		n++
		c, cancel := context.WithTimeout(ctx, 15*time.Second)
		id, _, err := a.SteamResolve(c, ArtName(name))
		cancel()
		if err != nil {
			continue // try again another day
		}
		a.mu.Lock()
		if a.state.ArtLookup == nil {
			a.state.ArtLookup = map[string]store.ArtLookup{}
		}
		a.state.ArtLookup[key] = store.ArtLookup{SteamAppID: id, Checked: a.Now()}
		a.mu.Unlock()
		if id != 0 && a.Images != nil {
			a.Images.Prefetch(ctx, []string{sources.SteamHeader(id)})
		}
	}
	if n > 0 {
		a.saveState()
	}
}

func (a *App) favGameLocked(key string) bool {
	for _, k := range a.state.FavGames {
		if k == key {
			return true
		}
	}
	return false
}

// ToggleGameFavorite stars or unstars a game (side menu favorites; local).
func (a *App) ToggleGameFavorite(key string) {
	a.mu.Lock()
	if a.favGameLocked(key) {
		a.state.FavGames = without(a.state.FavGames, key)
	} else {
		a.state.FavGames = append(a.state.FavGames, key)
	}
	a.mu.Unlock()
	a.saveState()
}

// NotifyDeliver records a batch of notifications shown while minimized and
// reports whether the signature sound plays for it (notify.Gate: new IDs
// only, one per batch, 30 s apart; remembered across restarts).
func (a *App) NotifyDeliver(ids []string, p notify.Prefs, quietOS bool) bool {
	a.mu.Lock()
	g := notify.Gate{Seen: a.state.Notified, Last: a.state.LastSound}
	play := g.Deliver(ids, p, quietOS, a.Now())
	a.state.Notified, a.state.LastSound = g.Seen, g.Last
	a.mu.Unlock()
	a.saveState()
	return play
}

// Playing: a game is running now (updates wait for this to be false).
func (a *App) Playing() bool { return a.gameRunning() }

// NotifyShown: the overlay brought up its small icon for a notification
// while closed; it's on screen again (Esc/× close it as usual).
func (a *App) NotifyShown(key string) {
	a.mu.Lock()
	if a.active != nil && a.active.game.Key == key {
		a.active.visible = true
	}
	a.lastVisible = true
	a.mu.Unlock()
	a.setOnScreen(key)
}

func hasCat(cs []string, c string) bool {
	for _, x := range cs {
		if strings.EqualFold(x, c) {
			return true
		}
	}
	return false
}

// Footer copy (Personality Engine V2): chosen on a game launch or a
// completed manual refresh, then kept for every re-render and background
// refresh. Recently shown IDs are remembered so pairs don't repeat.
func (a *App) pickFooterLocked(key string) {
	if a.footers == nil {
		a.footers = map[string]personality.FooterCopy{}
	}
	c := personality.Footers().PickFooter(key, a.tagsLocked(key), a.state.RecentFooter, nil)
	a.state.RecentFooter = personality.Remember(a.state.RecentFooter, c.IDs, 40)
	a.footers[key] = c
}

// shareEndTodayLocked: this game's briefing ends with the share card: the
// first game opened today, and that game again for the rest of the day.
func (a *App) shareEndTodayLocked(key string) bool {
	day := a.Now().Format("2006-01-02")
	if a.state.ShareEndDay != day {
		a.state.ShareEndDay, a.state.ShareEndGame = day, key
		return true
	}
	return a.state.ShareEndGame == key
}

func (a *App) footerLocked(key string) personality.FooterCopy {
	if c, ok := a.footers[key]; ok {
		return c
	}
	a.pickFooterLocked(key) // a game opened from the browser: pick once
	return a.footers[key]
}

func (a *App) tagsLocked(key string) []string {
	if a.Tags != nil {
		return a.Tags(key)
	}
	return nil
}

func (a *App) gameStatus(key string) *catalog.GameStatus {
	if a.GameStatus == nil {
		return nil
	}
	return a.GameStatus(key)
}

// Lifecycle: what the header X and Time to Play do (v0.71 P0.7).
func (a *App) Lifecycle() (onClose, onTimeToPlay string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.OnClose, a.settings.OnTimeToPlay
}

// NotifyGate (v0.71 P0.8): whether the small icon may pulse now. The
// overlay supplies what Windows says (a fullscreen or borderless window
// in front, Focus Assist / Do Not Disturb); the player's quiet hours and
// the hourly cap are applied here.
func (a *App) NotifyGate(fullscreen, osQuiet bool) (bool, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.Now()
	q := a.settings.QuietHours
	if ok, why := notify.Decide(fullscreen, osQuiet, notify.InQuiet(q.Enabled, q.From, q.To, now)); !ok {
		return false, why
	}
	if !a.pulses.Allow(now, a.settings.AlertsPerHour) {
		return false, "the hourly limit (or one pulse per 10 min)"
	}
	return true, ""
}

// TrayHintDue (v0.71 P0.8, N1): the first time AFKed goes to the tray by
// the player's action, "AFKed is still running" shows once ever, never
// over a game (it waits for the next time instead). True: show it now.
func (a *App) TrayHintDue(gateOpen bool) bool {
	a.mu.Lock()
	h := &a.state.Hints
	if h.TrayMinimizeShownAt != 0 {
		a.mu.Unlock()
		return false
	}
	if !gateOpen {
		h.TrayMinimizeDeferrals++
		a.mu.Unlock()
		a.saveState()
		return false
	}
	h.TrayMinimizeShownAt = a.Now().Unix()
	a.mu.Unlock()
	a.saveState()
	return true
}

// ResetTips: the one-time tips show again (Settings › Reset tips).
func (a *App) ResetTips() {
	a.mu.Lock()
	a.state.Hints = store.Hints{}
	a.mu.Unlock()
	a.saveState()
}

// MarkTrayHintKnown: the player chose the tray themselves in Settings, so
// they know where AFKed goes (P0.8 skip condition).
func (a *App) MarkTrayHintKnown() {
	a.mu.Lock()
	if a.state.Hints.TrayMinimizeShownAt == 0 {
		a.state.Hints.TrayMinimizeShownAt = a.Now().Unix()
	}
	a.mu.Unlock()
	a.saveState()
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// LateSources: sources still loading when the briefing showed (load
// budget) have arrived with news; redraw it in place if it's still on
// screen. A refresh already running for the game is waited out.
func (a *App) LateSources(key string) {
	for try := 0; try < 4 && a.visibleFor(key); try++ {
		if a.RefreshInPlace(context.Background(), key) {
			return
		}
		time.Sleep(time.Second)
	}
}

// HotkeyLabel: the reopen shortcut as the player types it.
func HotkeyLabel(setting string) string {
	switch strings.ToLower(setting) {
	case "ctrl+shift+a":
		return "Ctrl+Shift+A"
	case "ctrl+alt+a":
		return "Ctrl+Alt+A"
	}
	return "Alt+Shift+A"
}

// loadNews: a game's cache without the videos the current video data file
// no longer lists (sources.PruneSnapshotVideos; QA v0.94.9-RC2). Every
// read of the cache goes through here, so a player who upgrades sees the
// same Watch as a fresh install.
func (a *App) loadNews(key string) *store.CachedNews {
	c := a.Store.LoadNews(key)
	if c == nil || a.TopVideoData == nil {
		return c
	}
	if b := a.TopVideoData(); len(b) > 0 {
		c.Items = sources.PruneSnapshotVideos(c.Items, b, key, a.Now())
	}
	return c
}

// lastPlayedLocked (a.mu held): the game with the newest finished or
// started session, "" when none was ever played.
func (a *App) lastPlayedLocked() string {
	best, at := "", time.Time{}
	for k, gs := range a.state.Games {
		if gs == nil {
			continue
		}
		t := gs.LastEnd
		if gs.LastStart.After(t) {
			t = gs.LastStart
		}
		if t.After(at) {
			best, at = k, t
		}
	}
	return best
}
