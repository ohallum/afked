// Package store persists everything AFKed knows on the user's own disk
// (%LOCALAPPDATA%\AFKed). There is no account and no cloud copy.
//
// Files are small JSON documents written atomically (temp file + rename) so
// a crash or power loss never leaves a half-written file behind.
package store

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"afked/internal/sources"
	"afked/internal/xp"
)

// OverlaySettings controls overlay size and placement (spec §11:
// "configurable overlay size and placement").
type OverlaySettings struct {
	Width        int    `json:"width"`        // logical px at 100% scale
	MaxHeightPct int    `json:"maxHeightPct"` // of the monitor work area
	Corner       string `json:"corner"`       // top-right | top-left | bottom-right | bottom-left
	Margin       int    `json:"margin"`       // logical px from the screen edges
	// Moved: the player unlocked the overlay and dragged it; X/Y are logical
	// px from the work area's top-left. Choosing a corner clears it.
	Moved bool `json:"moved"`
	X     int  `json:"x"`
	Y     int  `json:"y"`
	// HideMiniTools: no starred Toolkit sites on the minimized icon.
	HideMiniTools bool `json:"hideMiniTools"`
	// PlayCloses: Time to Play closes AFKed instead of minimizing it to
	// the small icon (the default since 2026-12-11).
	PlayCloses bool `json:"playCloses"`
	// MoveKey: held to drag the locked overlay: "" Ctrl, "alt", "shift".
	MoveKey string `json:"moveKey"`
	// ExitMinimize: when the game exits, AFKed minimizes to the small icon
	// instead of staying open (founder, 2026-12-11: Settings › General ›
	// "When I exit a game"; default: keep AFKed open).
	ExitMinimize bool `json:"exitMinimize"`
	// StartMini: a game launch opens AFKed as the small icon, checking
	// in the background, instead of the full briefing (founder,
	// 2026-12-11). The shortcut and the tray still open the briefing.
	StartMini bool `json:"startMini"`
	// MiniFull: the small icon always shows its full controls (no compact
	// "powered by afked.ai" resting state).
	MiniFull bool `json:"miniFull"`
	// Notifications while minimized (handoff 2026-12-11): "" all,
	// "custom", "off"; NotifyCats for custom (nil = the defaults, kept when
	// switching modes); NotifySoundOff turns the signature sound off.
	NotifyMode     string          `json:"notifyMode"`
	NotifyCats     map[string]bool `json:"notifyCats"`
	NotifySoundOff bool            `json:"notifySoundOff"`
	// MiniCorner: where the minimized icon sits ("" = the overlay's own
	// corner or spot; founder, 2026-12-10).
	MiniCorner string `json:"miniCorner"`
}

// SettingsSchema: the settings.json schema this build writes (v0.71 P0.9).
// Since 2, every key is written explicitly, so a future build can't
// silently flip a choice by changing a default in code.
const SettingsSchema = 2

// Lifecycle choices (v0.71 P0.7): what X and Time to Play do.
const (
	CloseTray = "tray" // hide; AFKed keeps running in the tray
	ClosePill = "pill" // collapse to the small icon
	CloseQuit = "quit" // the process exits
)

// QuietHours: no pulses, teasers or sounds in this window (local time;
// may cross midnight).
type QuietHours struct {
	Enabled bool   `json:"enabled"`
	From    string `json:"from"` // "22:00"
	To      string `json:"to"`   // "08:00"
}

// Settings are user preferences. Edited from the tray menu or by hand.
type Settings struct {
	SchemaVersion int  `json:"schemaVersion"`
	Autostart     bool `json:"autostart"`
	// OnClose: the header X / Alt+F4 / taskbar close (tray, pill, quit);
	// OnTimeToPlay: Time to Play (pill, tray, quit).
	OnClose      string `json:"onClose"`
	OnTimeToPlay string `json:"onTimeToPlay"`
	// QuietHours and AlertsPerHour (P0.8): the notification gate's user
	// controls. AlertsPerHour: 2 low, 4 normal, 0 no limit.
	QuietHours    QuietHours `json:"quietHours"`
	AlertsPerHour int        `json:"alertsPerHour"`
	// Flags: opt-in features in testing ("edge": read news through
	// AFKed's edge, v0.71 PR-6c).
	Flags      map[string]bool           `json:"flags"`
	Overlay    OverlaySettings           `json:"overlay"`
	Categories map[sources.Category]bool `json:"categories"` // false = hide category
	MutedGames map[string]bool           `json:"mutedGames"`
	// GameAliases: games the player identified ("Not the right game?"):
	// detected key -> the game it really is. Local to this PC.
	GameAliases map[string]GameAlias `json:"gameAliases"`
	// HideReadTime / HideUpdated: turn off the header's "N new · M min
	// read" and the UPDATED badges (both on by default).
	HideReadTime bool `json:"hideReadTime"`
	// BriefDepth: Overview depth, "quick", "full" ("" = full) or "sweaty"
	// (Intelligence 2.0). Local only.
	BriefDepth string `json:"briefDepth"`
	// Appearance: "light", or "" for dark (the default).
	Appearance         string `json:"appearance"`
	HideUpdated        bool   `json:"hideUpdated"`
	FirstRunLookbackD  int    `json:"firstRunLookbackDays"`
	RefreshIntervalMin int    `json:"refreshIntervalMinutes"`
	DeepDetection      bool   `json:"deepDetection"`    // opt-in: read file names next to unknown exes
	LargerText         bool   `json:"largerText"`       // accessibility: scale the overlay 115%
	FullscreenNotice   bool   `json:"fullscreenNotice"` // one notification at launch when a fullscreen game hides the briefing
	ShowSponsored      bool   `json:"showSponsored"`    // one labelled sponsored card per briefing, when available
	LayoutRev          int    `json:"layoutRev"`        // settings migrations (2 = wide sectioned default)
	Hotkey             string `json:"hotkey"`           // reopen shortcut: "" = Alt+Shift+A, "ctrl+shift+a", "ctrl+alt+a", "off"
	// Relaunch: "" = every launch shows the briefing (founder, 2026-12-07);
	// "quiet" = a relaunch within a few hours opens only if something is new
	// (Evolution §21, opt-in).
	Relaunch string `json:"relaunch"`
}

// DefaultSettings returns the install-and-forget defaults.
func DefaultSettings() Settings {
	cats := map[sources.Category]bool{}
	for _, c := range sources.AllCategories {
		cats[c] = true
	}
	return Settings{
		Autostart:          true,
		SchemaVersion:      SettingsSchema,
		OnClose:            CloseTray,
		OnTimeToPlay:       ClosePill,
		QuietHours:         QuietHours{From: "22:00", To: "08:00"},
		AlertsPerHour:      4,
		Overlay:            OverlaySettings{Width: 760, MaxHeightPct: 80, Corner: "top-right", Margin: 16}, // founder: wide sectioned briefing (2026-12-06); 80% cap (v0.71 P0.6)
		Categories:         cats,
		MutedGames:         map[string]bool{},
		FirstRunLookbackD:  30,
		RefreshIntervalMin: 180,
		ShowSponsored:      true,
		FullscreenNotice:   true,
	}
}

func (s *Settings) normalise() {
	d := DefaultSettings()
	if s.Overlay.Width < 320 || s.Overlay.Width > 960 { // compact 320–480 (handoff) or wide sectioned 600–960 (founder)
		s.Overlay.Width = d.Overlay.Width
	}
	if s.Overlay.MaxHeightPct < 30 || s.Overlay.MaxHeightPct > 95 {
		s.Overlay.MaxHeightPct = d.Overlay.MaxHeightPct
	}
	switch s.Overlay.Corner {
	case "top-right", "top-left", "bottom-right", "bottom-left":
	default:
		s.Overlay.Corner = d.Overlay.Corner
	}
	if s.Overlay.Margin < 0 || s.Overlay.Margin > 200 {
		s.Overlay.Margin = d.Overlay.Margin
	}
	if s.Categories == nil {
		s.Categories = d.Categories
	}
	for _, c := range sources.AllCategories {
		if _, ok := s.Categories[c]; !ok {
			s.Categories[c] = true
		}
	}
	if s.MutedGames == nil {
		s.MutedGames = map[string]bool{}
	}
	if s.FirstRunLookbackD <= 0 || s.FirstRunLookbackD > 365 {
		s.FirstRunLookbackD = d.FirstRunLookbackD
	}
	if s.RefreshIntervalMin < 30 {
		s.RefreshIntervalMin = d.RefreshIntervalMin
	}
	switch s.OnClose {
	case CloseTray, ClosePill, CloseQuit:
	default:
		s.OnClose = d.OnClose
	}
	switch s.OnTimeToPlay {
	case CloseTray, ClosePill, CloseQuit:
	default:
		s.OnTimeToPlay = d.OnTimeToPlay
	}
	s.Overlay.PlayCloses = s.OnTimeToPlay != ClosePill // older builds read this
	if !validClock(s.QuietHours.From) || !validClock(s.QuietHours.To) {
		s.QuietHours.From, s.QuietHours.To = d.QuietHours.From, d.QuietHours.To
	}
	if s.AlertsPerHour < 0 || s.AlertsPerHour > 60 {
		s.AlertsPerHour = d.AlertsPerHour
	}
	if s.Flags == nil {
		s.Flags = map[string]bool{}
	}
}

// validClock: "HH:MM", 24 h.
func validClock(c string) bool {
	t, err := time.Parse("15:04", c)
	return err == nil && t.Format("15:04") == c
}

// migrateSettings (v0.71 P0.9): schema 1 → 2. Every key gets written; the
// height cap moves to 80%; the fullscreen reminder turns on (off hid the
// failure); X minimizes to the tray; Time to Play keeps its choice.
func migrateSettings(st *Settings) {
	if st.Overlay.MaxHeightPct > 80 {
		st.Overlay.MaxHeightPct = 80
	}
	st.FullscreenNotice = true
	st.OnClose = CloseTray
	st.OnTimeToPlay = ClosePill
	if st.Overlay.PlayCloses {
		st.OnTimeToPlay = CloseTray // "Close AFKed" hid it: the tray
	}
	st.QuietHours = QuietHours{From: "22:00", To: "08:00"}
	st.AlertsPerHour = 4
	st.SchemaVersion = SettingsSchema
}

// GameState is what we remember about one game.
type GameState struct {
	Name       string           `json:"name"`
	SteamAppID int              `json:"steamAppID,omitempty"`
	FirstSeen  time.Time        `json:"firstSeen"`
	LastStart  time.Time        `json:"lastStart"`
	LastEnd    time.Time        `json:"lastEnd"`
	Launches   int              `json:"launches"`
	Shown      map[string]int64 `json:"shown"` // item ID -> unix time first shown in a briefing
	// AwaySince is the launcher's last-played time from before AFKed first
	// saw this game. Until the player has been briefed with stories, the
	// "While You Were AFK" window starts here.
	AwaySince time.Time `json:"awaySince,omitempty"`
	// SteamChecked: when AFKed last looked this game up on Steam (unknown
	// games only; retried after 30 days when nothing matched).
	SteamChecked time.Time `json:"steamChecked,omitempty"`
	// LookOnly: an installed game opened from My Games, never launched
	// with AFKed running (listed as installed, not played).
	LookOnly bool `json:"lookOnly,omitempty"`
	// Viewed: intelligence the player has looked at on this PC (story and
	// merged-member IDs, "meta:<patch>", "overview:<sig>", "dismiss:<id>")
	// -> unix time. Drives the tab indicators; kept between sessions.
	Viewed map[string]int64 `json:"viewed,omitempty"`
	// ViewedSig: what a viewed story said when it was viewed (StorySig),
	// to badge material changes as UPDATED.
	ViewedSig map[string]string `json:"viewedSig,omitempty"`
	// Rated: "Was this useful?" answers by story ID (+1 / -1).
	Rated map[string]int8 `json:"rated,omitempty"`
	// Resources tab: starred resource IDs and when each was last opened
	// (unix). Local only; never sent anywhere.
	ResFav    []string         `json:"resFav,omitempty"`
	ResPin    []string         `json:"resPin,omitempty"` // starred sites pinned to the minimized icon (max 3)
	ResOpened map[string]int64 `json:"resOpened,omitempty"`
	// Intel: the player's game-intelligence choices (ADR-0021).
	Intel IntelPrefs `json:"intel,omitempty"`
	// TabsSeen: when each tab last had something (layout.DestID → time);
	// a tab stays 7 days after its content goes (founder, 2026-12-17).
	TabsSeen map[string]time.Time `json:"tabsSeen,omitempty"`
}

// IntelPrefs: a game's optional filters and what the player opens most.
// Local only; nothing is inferred about their character, rank or gear.
type IntelPrefs struct {
	Mode  string `json:"mode,omitempty"`  // "" = all modes
	Topic string `json:"topic,omitempty"` // last topic chosen on Catch Up
	// Topics: the topics switched on (founder, 2026-12-14: "click on or
	// click off and click multiple"); none on shows every topic.
	Topics []string       `json:"topics,omitempty"`
	Opens  map[string]int `json:"opens,omitempty"`  // topic id -> times opened
	Reveal bool           `json:"reveal,omitempty"` // show possible spoilers
	// Pins: values pinned to come first (a WoW class); changes about them
	// lead, nothing else is hidden.
	Pins []string `json:"pins,omitempty"`
}

// Metrics are local-only counters for the success metrics in the brand spec
// §14. They never leave the machine; any future telemetry is opt-in.
type Metrics struct {
	GameLaunches     int `json:"gameLaunches"`
	BriefingsShown   int `json:"briefingsShown"`
	CaughtUpShown    int `json:"caughtUpShown"`
	Dismissals       int `json:"dismissals"`
	AutoClosed       int `json:"autoClosed"`
	StoriesOpened    int `json:"storiesOpened"`
	StoriesExpanded  int `json:"storiesExpanded"`
	FetchErrors      int `json:"fetchErrors"`
	RepeatSuppressed int `json:"repeatSuppressed"` // stories not re-shown because already seen
	SponsoredShown   int `json:"sponsoredShown"`
	SponsoredClicks  int `json:"sponsoredClicks"`
	ManualRefreshes  int `json:"manualRefreshes"`
	HotkeyOpens      int `json:"hotkeyOpens"`
	StoriesRead      int `json:"storiesRead"`               // opened in the in-app reader
	QuietRelaunches  int `json:"quietRelaunches,omitempty"` // relaunch with nothing new: stayed out of the way
	// Meta V2 §10 (local, aggregate counts only).
	MetaOpens     int `json:"metaOpens,omitempty"`
	BuildExpands  int `json:"buildExpands,omitempty"`
	BuildCopies   int `json:"buildCopies,omitempty"`
	PickDeepLinks int `json:"pickDeepLinks,omitempty"` // Overview pick -> Meta
	// Migrations: state migrations that ran on this PC (v0.71 P0.1).
	Migrations []MigrationRecord `json:"migrations,omitempty"`
}

// State is learned, mutable data.
type State struct {
	Version int `json:"version"`
	// SchemaVersion: the state.json schema (v0.71 P0.1; migrate.go). The
	// root Version stays 1 for older builds reading the file.
	SchemaVersion int `json:"schemaVersion"`
	// AppVersionLastRun: the AFKed version that last loaded this file.
	AppVersionLastRun string                `json:"appVersionLastRun,omitempty"`
	Games             map[string]*GameState `json:"games"`
	// XP: AFKed XP progression (ADR-0022; local, versioned).
	XP xp.State `json:"xp"`
	// ArtLookup: Steam app found (0: none) for games AFKed shows in My
	// Games without art, and when it looked (re-checked monthly).
	ArtLookup map[string]ArtLookup `json:"artLookup,omitempty"`
	// FavGames: games the player starred (side menu), in starring order.
	FavGames []string `json:"favGames,omitempty"`
	// FavTools / PinTools: the v0.70 global lists. Since schema 4 (v0.71
	// P0.5) they hold only what migration 003 couldn't place on a game
	// (kept, never shown); older builds still read them as arrays.
	FavTools []FavTool `json:"favTools,omitempty"`
	PinTools []string  `json:"pinTools,omitempty"`
	// FavToolsByGame / PinToolsByGame: Toolkit stars and pins per game key
	// (P0.5: the CurseForge pin showed on CoD, CS2 and Fall Guys). New JSON
	// names, so a downgrade never fails to read state.json.
	FavToolsByGame map[string][]FavTool `json:"favToolsByGame,omitempty"`
	// Hints: one-time UX state (v0.71 P0.8), kept out of settings.json so
	// resetting settings doesn't replay them. Only "Reset tips" clears it.
	Hints          Hints               `json:"hints"`
	PinToolsByGame map[string][]string `json:"pinToolsByGame,omitempty"`
	// Notified: notification event IDs already announced (no repeat sound,
	// even after a restart), and when the sound last played.
	Notified  map[string]time.Time `json:"notified,omitempty"`
	LastSound time.Time            `json:"lastSound,omitempty"`
	// FavCreators: creators the player starred. Global on this PC (they
	// follow the player across games), never sent anywhere.
	FavCreators []FavCreator `json:"favCreators,omitempty"`
	// SavedVideos: videos the player starred to keep (founder,
	// 2026-12-11: a video's star saves that one video). Newest first;
	// local only.
	SavedVideos []SavedVideo             `json:"savedVideos,omitempty"`
	Clicks      map[sources.Category]int `json:"clicks"` // local personalisation signal
	// Useful: "Was this useful?" balance by category (+ more, - less).
	Useful  map[sources.Category]int `json:"useful,omitempty"`
	Metrics Metrics                  `json:"metrics"`
	// SponsorSeen: sponsored item ID -> unix time last shown (frequency cap).
	SponsorSeen map[string]int64 `json:"sponsorSeen"`
	// RecentPhrases: loading-phrase IDs shown lately (no repeats across
	// consecutive launches; UI & Animation Handoff §9).
	RecentPhrases []string `json:"recentPhrases,omitempty"`
	// RecentFooter: end-of-brief and share copy IDs shown lately.
	RecentFooter []string `json:"recentFooter,omitempty"`
	// ShareEndDay, ShareEndGame: the local day and game whose briefing
	// last ended with the share card. It shows on one game a day (QA
	// v0.95.2-RC3/RC4: the referral card closed every briefing).
	ShareEndDay  string `json:"shareEndDay,omitempty"`
	ShareEndGame string `json:"shareEndGame,omitempty"`
	// Sponsorship: local-only partner measurement (docs/SPONSORSHIP.md).
	// Never sent anywhere; reporting off the PC needs founder approval.
	Sponsorship map[string]*SponsorStats `json:"sponsorship,omitempty"`
	// ActiveDays: days (YYYY-MM-DD) AFKed showed a briefing, last 400
	// days; the local basis for DAU/MAU/retention if reporting is approved.
	ActiveDays []string `json:"activeDays,omitempty"`
}

// SponsorStats counts one sponsor's exposure on this PC.
type SponsorStats struct {
	// Qualified: one per briefing session, however many placements it
	// appeared in and however often the briefing refreshed.
	Qualified int            `json:"qualified"`
	ByGame    map[string]int `json:"byGame"`  // qualified impressions by game key
	ByPlace   map[string]int `json:"byPlace"` // placement exposures (loading, brief_header, closing)
	Clicks    int            `json:"clicks"`
	ByDay     map[string]int `json:"byDay"` // qualified impressions by date
	First     string         `json:"first"` // first exposure date
}

// CachedNews is the last successful fetch for one game.
type CachedNews struct {
	FetchedAt time.Time      `json:"fetchedAt"`
	Items     []sources.Item `json:"items"`
}

// Store is safe for concurrent use.
type Store struct {
	dir string
	mu  sync.Mutex
	// AppVersion: this build's version (backup names, appVersionLastRun).
	AppVersion string
	// Logf: optional log (migrations are logged).
	Logf func(string, ...any)
	// Now: the clock (tests); nil means time.Now.
	Now func() time.Time
}

// Open creates the data directory if needed.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "cache"), 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

// Dir returns the data directory.
func (s *Store) Dir() string { return s.dir }

func (s *Store) readJSON(name string, v any) error {
	b, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (s *Store) writeJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(s.dir, name), b)
}

// LoadSettings returns saved settings merged over defaults. A missing or
// corrupt file yields defaults (and a corrupt file is preserved as .bad).
func (s *Store) LoadSettings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := DefaultSettings()
	st.LayoutRev, st.SchemaVersion = 0, 0
	existed := true
	if err := s.readJSON("settings.json", &st); err != nil {
		existed = false
		if !errors.Is(err, os.ErrNotExist) {
			_ = os.Rename(filepath.Join(s.dir, "settings.json"), filepath.Join(s.dir, "settings.json.bad"))
		}
		st = DefaultSettings()
		st.LayoutRev = 0
	}
	write := false
	if st.SchemaVersion < SettingsSchema {
		if existed {
			if raw, err := os.ReadFile(filepath.Join(s.dir, "settings.json")); err == nil {
				s.backup("settings.json", raw, s.AppVersion, s.clock())
			}
			migrateSettings(&st)
		}
		st.SchemaVersion = SettingsSchema
		write = true
	}
	if st.LayoutRev < 2 {
		// v0.7.0: the old 400 px default becomes the wide sectioned briefing
		// (founder decision, ADR 0007). A width the player chose is kept.
		if st.Overlay.Width == 400 {
			st.Overlay.Width = 760
		}
		if st.Overlay.MaxHeightPct == 80 {
			st.Overlay.MaxHeightPct = 90
		}
		st.LayoutRev = 2
	}
	st.normalise()
	if write { // write-through: every key on disk (P0.9)
		if b, err := json.MarshalIndent(st, "", "  "); err == nil {
			_ = atomicWrite(filepath.Join(s.dir, "settings.json"), b)
		}
	}
	return st
}

// SaveSettings persists settings.
func (s *Store) SaveSettings(st Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st.normalise()
	return s.writeJSON("settings.json", st)
}

// LoadState returns persisted state (empty on first run).
func (s *Store) LoadState() *State {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := &State{}
	raw, err := os.ReadFile(filepath.Join(s.dir, "state.json"))
	if err == nil {
		if err := json.Unmarshal(raw, st); err != nil {
			_ = os.Rename(filepath.Join(s.dir, "state.json"), filepath.Join(s.dir, "state.json.bad"))
			st, raw = &State{}, nil
		}
	} else {
		raw = nil
	}
	st.Version = 1
	if st.Games == nil {
		st.Games = map[string]*GameState{}
	}
	if st.Clicks == nil {
		st.Clicks = map[sources.Category]int{}
	}
	if st.SponsorSeen == nil {
		st.SponsorSeen = map[string]int64{}
	}
	for _, g := range st.Games {
		if g.Shown == nil {
			g.Shown = map[string]int64{}
		}
	}
	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	dirty := s.migrateState(st, raw, now)
	if s.AppVersion != "" && st.AppVersionLastRun != s.AppVersion {
		st.AppVersionLastRun, dirty = s.AppVersion, true
	}
	if dirty && raw != nil {
		if b, err := marshalState(st); err == nil {
			_ = atomicWrite(filepath.Join(s.dir, "state.json"), b)
		}
	}
	return st
}

// SaveState persists state, pruning shown-item records older than 180 days.
func (s *Store) SaveState(st *State, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := now.AddDate(0, 0, -180).Unix()
	for _, g := range st.Games {
		for id, ts := range g.Shown {
			if ts < cutoff {
				delete(g.Shown, id)
			}
		}
	}
	return s.writeJSON("state.json", st)
}

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func cacheName(gameKey string) string {
	return filepath.Join("cache", "news-"+unsafeChars.ReplaceAllString(gameKey, "_")+".json")
}

// ClearCache deletes every cached news file.
func (s *Store) ClearCache() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	files, _ := filepath.Glob(filepath.Join(s.dir, "cache", "news-*.json"))
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	return nil
}

// LoadNews returns cached news for a game, or nil.
func (s *Store) LoadNews(gameKey string) *CachedNews {
	s.mu.Lock()
	defer s.mu.Unlock()
	var c CachedNews
	if s.readJSON(cacheName(gameKey), &c) != nil {
		return nil
	}
	return &c
}

// SaveNews caches news for a game.
func (s *Store) SaveNews(gameKey string, c CachedNews) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON(cacheName(gameKey), c)
}

// GameAlias is the game a detected game really is (picked by the player).
type GameAlias struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	SteamAppID int    `json:"steamAppID,omitempty"`
}

// FavCreator is one favorite creator. Key is platform plus a stable
// channel ID or handle ("youtube:@xaryu", "youtube:channel/UC…"), so the
// same creator is stored once however they were starred.
type FavCreator struct {
	Key      string    `json:"key"`
	Platform string    `json:"platform"`
	Name     string    `json:"name"`
	URL      string    `json:"url"`              // canonical profile
	Avatar   string    `json:"avatar,omitempty"` // optional image reference
	Games    []string  `json:"games,omitempty"`  // game names they were seen covering
	Added    time.Time `json:"added"`
	// Latest known video, from feeds AFKed already reads (never polled).
	LatestTitle string    `json:"latestTitle,omitempty"`
	LatestURL   string    `json:"latestUrl,omitempty"`
	LatestAt    time.Time `json:"latestAt,omitempty"`
	LatestGame  string    `json:"latestGame,omitempty"`
}

// MovedTo records where the player dragged AFKed. A drag of the minimized
// icon also drops its fixed corner, or the icon would snap back there and
// feel locked (founder, 2026-12-11: "if it's unlocked and minimized, the
// little overlay is locked").
func (o *OverlaySettings) MovedTo(x, y int, fromMini bool) {
	o.Moved, o.X, o.Y = true, x, y
	if fromMini {
		o.MiniCorner = ""
	}
}

// ArtLookup is one game's Steam art lookup.
type ArtLookup struct {
	SteamAppID int       `json:"id,omitempty"`
	Checked    time.Time `json:"checked"`
}

// FavTool is a starred Toolkit site, kept with enough to show it in any
// game's Toolkit.
type FavTool struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Desc     string `json:"desc,omitempty"`
	Category string `json:"category,omitempty"`
}

// SavedVideo is one video the player saved (Watch › Saved).
type SavedVideo struct {
	URL        string    `json:"url"`
	Title      string    `json:"title"`
	Creator    string    `json:"creator,omitempty"`
	ChannelURL string    `json:"channelUrl,omitempty"`
	Image      string    `json:"image,omitempty"`
	Game       string    `json:"game,omitempty"`
	Published  time.Time `json:"published,omitempty"`
	Added      time.Time `json:"added"`
}

// MaxSavedVideos caps the Saved list (oldest saves drop off).
const MaxSavedVideos = 200

// LoadJSON / SaveJSON: other local files in AFKed's folder (atomic write;
// a corrupt file is kept as name.bad and treated as missing, never
// silently overwritten).
func (s *Store) LoadJSON(name string, v any) error {
	err := s.readJSON(name, v)
	if err != nil && !os.IsNotExist(err) {
		_ = os.Rename(filepath.Join(s.dir, name), filepath.Join(s.dir, name+".bad"))
	}
	return err
}

func (s *Store) SaveJSON(name string, v any) error { return s.writeJSON(name, v) }

// InstallSalt: this PC's random salt (install-salt, created once): signs
// XP history (v0.71 P0.4). Never sent anywhere.
func (s *Store) InstallSalt() []byte {
	p := filepath.Join(s.dir, "install-salt")
	if b, err := os.ReadFile(p); err == nil && len(b) >= 32 {
		return b
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil
	}
	if err := writeFileSync(p, b); err != nil {
		return nil
	}
	return b
}

// clock: the store's time (tests set Now).
func (s *Store) clock() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Hints: one-time tips already shown.
type Hints struct {
	// TrayMinimizeShownAt: "AFKed is still running in the tray" was shown
	// (unix seconds; 0 = not yet). Deferrals: times it waited for a game.
	TrayMinimizeShownAt   int64 `json:"trayMinimizeShownAt"`
	TrayMinimizeDeferrals int   `json:"trayMinimizeDeferrals"`
}

// ShownSnapshot: what a briefing was built from when it was shown (the
// items before the relevance step, the game's saved state, the time), so
// a replay uses exactly what the player's screen had (QA v0.94.6-RC:
// replays of the cache file did not reproduce the screen). Local only;
// one file per game, overwritten, under "shown/".
type ShownSnapshot struct {
	Key   string          `json:"key"`
	Now   time.Time       `json:"now"`
	State json.RawMessage `json:"state,omitempty"` // the game's GameState
	Items json.RawMessage `json:"items"`
}

// SaveShownSnapshot writes shown/<game>.json.
func (s *Store) SaveShownSnapshot(snap ShownSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Join(s.dir, "shown"), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(s.dir, "shown", strings.NewReplacer("@", "_", "/", "_", "\\", "_", ":", "_").Replace(snap.Key)+".json"), b)
}
