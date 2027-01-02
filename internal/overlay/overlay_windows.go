// Package overlay is the Windows briefing overlay: a borderless, topmost,
// non-activating window in the top-right corner. It never takes keyboard
// focus from the game and never interacts with the game process; it is an
// ordinary desktop window drawn above it.
package overlay

import (
	"afked/internal/hotkey"
	"afked/internal/images"
	"afked/internal/notify"
	"afked/internal/safe"
	"afked/internal/sources"
	"fmt"
	"image"
	"math"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"afked/internal/briefing"
	"afked/internal/layout"
	"afked/internal/pulse"
	"afked/internal/resources"
	"afked/internal/store"
	"afked/internal/winapi"
	"afked/internal/xp"
)

const (
	msgShow = winapi.WM_APP + 1 + iota
	msgUpdate
	msgWantKeys
	msgHide
	msgProgress
	msgHotkey
	msgNotify
	msgMinimize
	msgXP
	msgLabSrc   // a game's saved briefing for Build Lab arrived
	timerID     = 1
	animID      = 2  // loading bar + fade-in (30 ms, only while animating)
	pulseID     = 3  // AFKed Pulse: close the confirmation after a moment
	miniID      = 4  // minimized: check for news every MiniRefresh
	scrollID    = 7  // middle-button autoscroll frames
	sharedID    = 9  // "Copied: paste it in Discord" fades back
	compactID   = 10 // minimized: the one Soft Landing inactivity timer (one-shot)
	veilID      = 11 // minimized: Soft Landing frames, only while it moves
	teaserID    = 8  // minimized: hide the new-content teaser
	discordID   = 12 // after the Discord button: quick checks while Discord comes forward
	shareID     = 13 // Share AFKed: the copied state's frames (only while it changes)
	xpID        = 14 // AFKed XP: "+XP" float and celebration frames (only while they move)
	fireID      = 15 // AFKed Inferno logo flames: ~12 fps, only while shown in front
	glideID     = 31 // smooth scrolling: the wheel's glide to its target
	scrollEndID = 32 // smooth scrolling: 1.5 s after the last scroll, free the content cache
)

// MiniRefresh: how often a minimized AFKed checks for news (founder,
// 2026-12-11: "refresh every 30 mins or hour… when it is minimized to show
// you that there is something new"). Each check goes through the sources'
// guard (TTL, backoff, caps), so it never hammers a source.
const MiniRefresh = 30 * 60 * 1000

// Callbacks are invoked on the UI thread.
type Callbacks struct {
	Dismiss func()
	// Presenter: the presenting partner's link was clicked (URL).
	Presenter func(url string)
	// Closing: Time to Play started with the partner line on screen.
	Closing  func()
	Expanded func()
	// Read: a story was opened in the in-app reader.
	Read func(briefing.Story)
	Open func(briefing.Story)
	// SetShow is the footer checkbox "Show this when I launch <game>".
	SetShow func(gameKey string, show bool)
	// Covered is called when an exclusive-fullscreen game hides the
	// overlay (the app decides whether to send the launch fallback).
	Covered func()
	// Settings opens the settings menu (header gear, drawer › Settings).
	Settings func()
	// OpenGame shows another game's latest briefing (drawer › My Games).
	OpenGame func(key string)
	// SettingsRows builds the Settings page; Command runs one of its rows.
	SettingsRows func() []layout.SettingRow
	Command      func(cmd int)
	// Refresh checks this game's sources again now (header refresh icon).
	Refresh func(gameKey string)
	// HotkeyHint is the reopen shortcut shown beside Time to Play.
	HotkeyHint func() string
	// SavePosition stores where the player dragged the unlocked overlay
	// (logical px from the work area's top-left).
	PinResource    func(key, id string)                                  // starred Toolkit site on/off the minimized icon
	PinResourceAll func(key, id string)                                  // pin for every edition it serves, or this one only (P0.5)
	Lifecycle      func() (onClose, onTimeToPlay string)                 // Settings: what X and Time to Play do (P0.7)
	TrayHidden     func()                                                // AFKed went to the tray (the one-time hint)
	Quit           func()                                                // Quit AFKed
	NotifyGate     func(fullscreen, osQuiet bool) (bool, string)         // P0.8: may a pulse show now, and why not
	ToggleLast     func() bool                                           // the shortcut's open/close when not switching to the icon
	ShowLast       func() bool                                           // reopen the latest briefing (a window shown from outside AFKed recovers through it)
	FocusSite      func(url string) bool                                 // a browser window already on this site: raise it
	ToggleGameFav  func(key string)                                      // star a game for the side menu
	FollowCreator  func(addr string) bool                                // follow a YouTube @handle / channel address
	NotifyDeliver  func(ids []string, p notify.Prefs, quietOS bool) bool // records a batch; true: play the sound
	NotifyShown    func(key string)                                      // the small icon came up for a notification while closed
	DiscordUp      func() bool                                           // Discord's window is in front (its button lights)
	RefreshInPlace func(key string)                                      // a check that updates the briefing in place (no loading screen)
	SavePosition   func(x, y int, fromMini bool)
	// SetHotkey saves a recorded custom shortcut; PauseHotkey lets the
	// current one through while recording.
	SetHotkey   func(id string)
	PauseHotkey func(pause bool)
	// SetWidth saves the overlay width (dragged edge or a quick size).
	SetWidth func(int)
	// HasDiscord / OpenDiscord: the Discord app is installed; open it.
	HasDiscord  func() bool
	OpenDiscord func()
	// ShowDiscord: bring Discord forward (or start it), never minimize it
	// (Share to Discord: founder, 2026-12-11, "share in discord button
	// doesn't work either": it toggled Discord away when it was up).
	ShowDiscord func()
	// Metric counts a local, aggregate-only usage event (Meta V2 §10:
	// Meta opens, build expansions, copies). Stays on this PC.
	Metric func(name string)
	// Viewed records intelligence the player looked at (tab indicators;
	// kept per game on this PC).
	Viewed func(gameKey string, ids []string)
	// FixSearch / FixGame: "Which game is this?" (search, then the pick).
	FixSearch func(gameKey, query string)
	FixGame   func(gameKey string, pick briefing.GameRef)
	// Feedback: "Was this useful?" for the story in the reader.
	Feedback func(gameKey, storyID string, useful bool)
	// AFKed Pulse ("Make AFKed Better"). PulsePreview returns the exact
	// JSON that would be sent; PulseSend queues it (diag is nil unless the
	// player ticked "Include technical details") and returns the
	// confirmation and the line under it.
	PulsePreview func(cat pulse.Category, text string, diag *pulse.Diagnostics) string
	// FeedbackMail opens the player's email app with a message to the
	// founder (v0.95.2: "Email the founder", "Request a game") and counts
	// the weekly quest. AFKed never knows or says whether it was sent.
	FeedbackMail func(subject, body string)
	PulseSend    func(cat pulse.Category, text string, diag *pulse.Diagnostics) (confirm, note string, err error)
	// Depth / SetDepth: the Overview depth the player picked (Quick, Full,
	// Sweaty), remembered on this PC.
	Depth    func() string
	SetDepth func(string)
	// Light: light mode is on (Settings › Appearance; dark is the default).
	Light func() bool
	// Resources page: the player's local favorites/opens per game, star
	// toggling and recording an open (the link itself opens via Open).
	// Global creator favorites (Watch): the list and the toggle.
	FavCreators   func() []store.FavCreator
	ToggleCreator func(store.FavCreator)
	// SavedVideos / ToggleSavedVideo: Watch › Saved (a video's star).
	SavedVideos func() []store.SavedVideo
	// IntelPrefs: save a game's intelligence choices (mode, topic, opens).
	IntelPrefs       func(key string, p store.IntelPrefs)
	ToggleSavedVideo func(store.SavedVideo)
	// AFKed XP (ADR-0022): progression state, the last gain, Locker
	// equips, prestige, pending celebrations, and a share that worked.
	XP             func() xp.State
	XPGain         func() (int, time.Time)
	XPEquip        func(id string) error
	XPUnequip      func(slot, id string)
	XPPrestige     func() error
	XPCelebrations func() []xp.Celebration
	Shared         func() bool // AFKed XP: true when this copy earned today's +50
	// Activity: things daily challenges count (minimize, restore, search,
	// buildlab, meta). No XP of their own.
	Activity func(kind string)
	// AppVersion for the About page.
	AppVersion     func() string
	ResourcePrefs  func(gameKey string) resources.Prefs
	ToggleResource func(gameKey, id string)
	ResourceOpened func(gameKey, id string)
}

// Overlay implements app.UI. Show/Update/Hide are safe from any goroutine.
type Overlay struct {
	labSrc         *briefing.Briefing // Build Lab: the picked game's saved briefing (guarded by mu)
	xpBar          barAnim            // the XP bar's fill animation
	iconsLoading   atomic.Bool        // talent icons being fetched
	fireOn         bool               // AFKed Inferno flames running
	paintTop       float64            // this paint's rows (device px): ops outside are skipped
	paintBottom    float64
	fireStart      time.Time        // their clock
	oldFadeForTest bool             // self-test only: fade from the loading frame (pre-RC7)
	logoNow        func() time.Time // the calendar the seasonal logo follows (nil: the real clock; the self-test sets it)
	CB             Callbacks
	Lab            LabCallbacks
	Arcade         ArcadeCallbacks
	arcadeLast     time.Time // the Arcade's last frame
	arcadeCapture  bool      // the Arcade holds the mouse (a drag or a held button)
	xpu            xpUI
	// Logf records when the window really reaches the screen (founder
	// debug 2026-12-09: the log must answer "did it come up?"). nil = off.
	Logf func(format string, args ...any)
	// acc: UI Automation provider so screen readers can read the overlay.
	acc *winapi.AccessibleWindow
	// exiting: Orbital Collapse is playing (Time to Play).
	exiting   bool
	exitStart time.Time
	// readerReturn: scroll position to restore when leaving the reader.
	readerReturn    float64
	readerReturnSet bool
	Settings        func() store.OverlaySettings
	GamePID         func() uint32
	// TextScale is the accessibility multiplier (Settings › Larger text).
	TextScale func() float64
	// Images is the local thumbnail cache (nil = no images).
	Images *images.Cache
	bgra   map[string]bgraImg // UI thread: converted pixels per URL
	bgraB  int                // bytes in bgra

	mu sync.Mutex
	// queue: briefings in the order the app sent them. A single "latest"
	// slot lost the refresh's loading frame when the result arrived before
	// the window processed it (founder: refresh showed no animation).
	queue   []queued
	prog    [2]int // loading bar: sources checked / total (set off-thread)
	progKey string
	// Loading screen and fade-in (UI thread only).
	loading       bool
	loadShownAt   time.Time
	beforeLoad    briefing.Briefing // what was on screen when Refresh showed the loading screen
	cache         contentCache      // the page's content, drawn once for smooth scrolling
	keysOnShow    bool              // the next show takes the keyboard (a reopen the player asked for: tray, notification, shortcut)
	gliding       bool              // the wheel's glide is moving
	glideTo       float64           // where it's going (scroll, DIPs)
	scrolling     bool              // a scroll is under way: frames come from the content cache
	readyAt       time.Time
	loadFrac      float64
	readyPending  *briefing.Briefing
	fading        bool
	fadeStart     time.Time
	fadeFrom      layout.Layout
	fadeLen       time.Duration      // this fade's length (fadeDur, or quick for the shortcut)
	fadeOut       bool               // fading the briefing away, then hide
	miniKnown     map[string]bool    // stories on screen when minimized
	pendingNotify *briefing.Briefing // from Notify (o.mu)
	freshKnown    map[string]bool    // same, carried through the maximize loading screen
	pulseAt       time.Time          // the icon's new-content pulse started
	sbDrag        bool               // dragging the scrollbar
	miniScroll    float64            // scroll position when minimized
	land          lander             // the small icon's Soft Landing state
	discordChecks int                // watchDiscord: quick checks left
	shareAt       time.Time          // Share AFKed: when the link was copied
	miniLaunch    bool               // started minimized: the first result fills the count quietly
	textDrag      bool               // selecting text with the mouse
	textUp        bool               // the next button-up belongs to a text gesture
	textAnchor    int                // where the drag selection started (rune)
	lastDown      time.Time          // previous button-down, for double-click
	lastDownX     float64
	lastDownY     float64
	ncTracking    bool  // WM_NCMOUSELEAVE requested (drag area)
	miniDX        int32 // minimized: shift so the open button sits where "-" was
	guard         clickGuard
	tipPos        winapi.POINT // pointer when tooltips were hidden
	minusCX       int32        // screen x of the full overlay's "-" centre (0: unknown)
	exitToMini    bool         // the collapse animation ends on the small icon
	mdragV        float64      // autoscroll speed (DIPs per second)
	quickLoad     bool         // a refresh of the briefed game: short completion
	mdrag         bool         // middle button held: drag to scroll
	mdragY        float64      // last pointer y while middle-dragging (DIPs)
	recKey        bool         // Settings › Shortcut › Custom: waiting for keys
	recMsg        string

	// UI-thread state
	hwnd     uintptr
	b        briefing.Briefing
	st       layout.UIState
	L        layout.Layout
	visible  bool
	scale    float64
	dwmRound bool
	size     [2]int32
	work     winapi.RECT
	m        *measurer
	tracking bool
	// Resize by dragging the inner edge (founder, 2026-12-10).
	resizing      bool
	moveStart     winapi.RECT    // the pill's spot when a drag began (click vs drag)
	dragW         float64        // live width while dragging (0: the saved width)
	dragAnchor    int32          // the fixed edge (screen px) or the centre when centred
	dragOuter     bool           // resizing from the outer edge (the window moves)
	drawerTo      float64        // drawer slide target: 0 closed, 1 open
	drawerFrom    float64        // where the slide started
	drawerAt      time.Time      // when the slide started (the slide follows the clock, not timer ticks)
	drawerBase    *layout.Layout // the page under the drawer, built once per slide
	dframe        drawerFrame    // the page under the drawer, drawn once per slide
	inDrawerFrame bool           // drawing dframe's page
	unlocked      bool           // the overlay can be dragged (default locked, every start)
	// kept: where the player was when the briefing was hidden, restored when
	// the same briefing is reopened (hotkey) or after a manual refresh.
	kept struct {
		key    string
		gen    time.Time
		tab    int
		page   string
		scroll float64
	}
	restoreTab int     // tab to return to when a refresh completes
	prevFG     uintptr // the window that had focus before search took the keyboard
	searchTook bool    // search itself took the keyboard (closing it hands the keyboard back); false when AFKed already had it
	lastGame   uintptr // the game's window, last seen in front (Esc hands the keyboard back to it)
	lastW      float64 // last layout width / max height (animation frames reuse them)
	lastMaxH   float64
	// pulseFrom: the view the player opened "Make AFKed Better" from.
	pulseFrom layout.UIState
	// borderLight: the window border was last set for light mode.
	borderLight bool
}

var the *Overlay // single instance; the window procedure dispatches to it

// Start creates the (hidden) overlay window. Must be called on the UI
// thread, which must then run winapi.MessageLoop.
func (o *Overlay) Start() error {
	the = o
	winapi.GdiplusInit()
	if err := winapi.RegisterClass("AFKedOverlay", syscall.NewCallback(wndProc)); err != nil {
		return err
	}
	h, err := winapi.CreateWindow(winapi.WS_EX_TOPMOST|winapi.WS_EX_TOOLWINDOW|winapi.WS_EX_NOACTIVATE,
		"AFKedOverlay", "AFKed", winapi.WS_POPUP, 0, 0, 400, 300)
	if err != nil {
		return err
	}
	o.hwnd = h
	o.acc = winapi.NewAccessibleWindow(h)
	o.dwmRound = winapi.TryDwmRoundCorners(h, bgr(layout.Theme.PanelBorder))
	o.m = newMeasurer()
	o.st = layout.UIState{Expanded: map[int]bool{}}
	return nil
}

// HWND returns the window handle.
func (o *Overlay) HWND() uintptr { return o.hwnd }

// Show implements app.UI.
type queued struct {
	b      briefing.Briefing
	update bool
	mini   bool // a launch with "Start minimized" on
}

func (o *Overlay) Show(b briefing.Briefing) {
	o.mu.Lock()
	o.queue = append(o.queue, queued{b: b})
	o.mu.Unlock()
	winapi.PostMessage(o.hwnd, msgShow, 0, 0)
}

// ShowMinimized: a launch with "Start minimized" on (founder,
// 2026-12-11): the small icon appears at once, never taking focus, and the
// check fills in its count underneath.
func (o *Overlay) ShowMinimized(b briefing.Briefing) {
	o.mu.Lock()
	o.queue = append(o.queue, queued{b: b, mini: true})
	o.mu.Unlock()
	winapi.PostMessage(o.hwnd, msgShow, 0, 0)
}

// Minimize: the game exited with "Automatically minimize AFKed" set
// (founder, 2026-12-11): the existing small icon, same content, tab and
// scroll. Nothing if it's already small, closed, or still loading.
func (o *Overlay) Minimize() { winapi.PostMessage(o.hwnd, msgMinimize, 0, 0) }

// Update implements app.UI.
func (o *Overlay) Update(b briefing.Briefing) {
	o.mu.Lock()
	o.queue = append(o.queue, queued{b: b, update: true})
	o.mu.Unlock()
	winapi.PostMessage(o.hwnd, msgUpdate, 0, 0)
}

// Progress implements app.ProgressUI: the loading bar fills as sources
// are checked during the launch refresh.
func (o *Overlay) Progress(gameKey string, done, total int) {
	o.mu.Lock()
	o.prog, o.progKey = [2]int{done, total}, gameKey
	o.mu.Unlock()
	winapi.PostMessage(o.hwnd, msgProgress, 0, 0)
}

// Hide implements app.UI.
func (o *Overlay) Hide() { winapi.PostMessage(o.hwnd, msgHide, 0, 0) }

// Notify: a background check found new stories while AFKed is closed
// during play (any thread). See notifyClosed.
func (o *Overlay) Notify(b briefing.Briefing) {
	o.mu.Lock()
	o.pendingNotify = &b
	o.mu.Unlock()
	winapi.PostMessage(o.hwnd, msgNotify, 0, 0)
}

// Hotkey: the reopen shortcut was pressed (any thread).
func (o *Overlay) Hotkey() { winapi.PostMessage(o.hwnd, msgHotkey, 0, 0) }

// WantKeys: the next show is a reopen the player asked for (tray "Open
// latest briefing", the notification), so AFKed takes the keyboard and
// Ctrl+K, Tab and the arrows work at once (v0.93.1 QA, 2026-12-15: after
// X and a tray reopen, Ctrl+K did nothing until a tab was clicked).
func (o *Overlay) WantKeys() { winapi.PostMessage(o.hwnd, msgWantKeys, 0, 0) }

func bgr(c layout.Color) uint32 {
	r, g, b := c.RGB()
	return uint32(b)<<16 | uint32(g)<<8 | uint32(r)
}

// gameWindow returns the foreground window if it belongs to the game.
func (o *Overlay) gameWindow() uintptr {
	fg := winapi.ForegroundWindow()
	if fg != 0 && o.GamePID != nil {
		if pid := o.GamePID(); pid != 0 && winapi.WindowPID(fg) == pid {
			o.lastGame = fg
			return fg
		}
	}
	return 0
}

// backToGame hands the keyboard to the game: its window if AFKed has seen
// it and it's still the running game's, else the window that had it
// before (QA v0.93.5 B112: Esc closed search but left AFKed in front).
func (o *Overlay) backToGame() {
	t := o.prevFG
	if g := o.findGameWindow(); g != 0 {
		t = g
	}
	if t != 0 {
		// RaiseWindow also switches the way Alt+Tab does, where Windows'
		// focus rules refuse a plain SetForegroundWindow (QA v0.93.7: Esc
		// left AFKed in front with WoW running, 0/3).
		winapi.RaiseWindow(t)
	}
	o.prevFG, o.searchTook = 0, false
}

// findGameWindow: the running game's main window: the one AFKed last saw
// in front if it's still the game's, else the game's largest visible
// top-level window.
func (o *Overlay) findGameWindow() uintptr {
	if o.GamePID == nil {
		return 0
	}
	pid := o.GamePID()
	if pid == 0 {
		return 0
	}
	if g := o.lastGame; g != 0 && winapi.IsWindowVisible(g) && winapi.WindowPID(g) == pid {
		return g
	}
	var best uintptr
	area := int32(0)
	for _, w := range winapi.TopWindows() {
		if w.PID != pid || !w.Visible || w.Owned || w.Tool || w.Cloaked {
			continue
		}
		if a := w.W * w.H; a > area {
			best, area = w.Handle, a
		}
	}
	return best
}

// relayout recomputes layout and window geometry.
// markViewed records viewed intelligence once (local copy for the tab
// indicators now; the app keeps it between sessions).
func (o *Overlay) markViewed(ids ...string) {
	var fresh []string
	for _, id := range ids {
		if id != "" && !o.b.Viewed[id] {
			fresh = append(fresh, id)
		}
	}
	if len(fresh) == 0 {
		return
	}
	if o.b.Viewed == nil {
		o.b.Viewed = map[string]bool{}
	}
	for _, id := range fresh {
		o.b.Viewed[id] = true
	}
	if o.CB.Viewed != nil {
		o.CB.Viewed(o.b.GameKey, fresh)
	}
}

// markOnScreen: the Overview and a Meta shift count as viewed once shown.
func (o *Overlay) markOnScreen() {
	if !o.visible || o.st.Page != "" || o.st.Reader != 0 || o.b.State == briefing.StateLoading {
		return
	}
	switch o.st.Tab {
	case 0:
		o.markViewed(layout.OverviewMark(o.b))
	case layout.MetaTabIndex():
		if layout.TabSignals(o.b, time.Now())[o.st.Tab].Kind == layout.SigTrend {
			o.markViewed(layout.MetaMark(o.b))
		}
	}
}

func (o *Overlay) relayout() {
	o.markOnScreen()
	o.logoSync() // the theme for today, animated only while it shows
	set := o.Settings()
	if o.Images != nil {
		o.st.HasImage = o.Images.Has
		o.st.ImageSize = o.Images.Size
		o.st.ImageLuma = o.Images.Luma
	}
	o.work = winapi.WorkAreaForWindow(o.gameWindow())
	o.scale = float64(winapi.DPI(o.hwnd)) / 96
	if o.scale <= 0 {
		o.scale = 1
	}
	if o.TextScale != nil {
		o.scale *= o.TextScale()
	}
	o.m.scale = o.scale
	S := o.scale
	wh := float64(o.work.Bottom-o.work.Top) / S
	// One height per session (v0.71 P0.6): Time to Play stays put across tabs.
	maxH := layout.SessionHeight(wh, set.MaxHeightPct, float64(set.Margin))
	if maxH < 160 {
		maxH = 160
	}
	o.st.FixedH = true
	o.st.Scroll = layout.Clamp(o.st.Scroll, 0, math.MaxFloat64)
	width := float64(set.Width)
	if o.dragW > 0 {
		width = o.dragW
	}
	if ww := float64(o.work.Right-o.work.Left) / S * 0.62; width > ww && ww >= 320 {
		width = ww // never cover more than ~60% of the screen
	}
	// The inner edge drags to resize: the left edge when the overlay sits
	// on the right (default), the right edge when it sits on the left or
	// was moved (its left edge then stays put).
	o.st.ResizeEdge = "left"
	if set.Moved || set.Corner == "top-left" || set.Corner == "bottom-left" {
		o.st.ResizeEdge = "right"
	}
	o.st.Resizing = o.resizing
	o.st.HasDiscord = o.CB.HasDiscord != nil && o.CB.HasDiscord()
	o.st.MoveKey = set.MoveKey
	o.st.HideMiniTools = set.HideMiniTools
	o.st.OverlayWidth = set.Width
	o.lastW, o.lastMaxH = width, maxH
	o.st.Unlocked = o.unlocked
	if o.st.Page == layout.PageSettings && o.CB.SettingsRows != nil {
		o.st.Settings = o.CB.SettingsRows()
	}
	if o.CB.HotkeyHint != nil {
		o.st.HotkeyHint = o.CB.HotkeyHint()
	}
	if o.CB.Depth != nil {
		o.st.Depth = o.CB.Depth()
	}
	if o.CB.ResourcePrefs != nil {
		o.st.ResPrefs = o.CB.ResourcePrefs(o.b.GameKey) // Toolkit favorites (per game)
	}
	if o.CB.FavCreators != nil {
		o.st.FavCreators = o.CB.FavCreators() // global
	}
	if o.CB.SavedVideos != nil {
		o.st.SavedVideos = o.CB.SavedVideos() // global
	}
	o.syncXP()
	if o.CB.AppVersion != nil {
		o.st.AppVersion = o.CB.AppVersion()
	}
	if o.CB.Light != nil {
		o.st.Light = o.CB.Light()
		if o.dwmRound && o.st.Light != o.borderLight {
			// The window's own border follows the appearance.
			o.borderLight = o.st.Light
			border := layout.Theme.PanelBorder
			if o.st.Light {
				border = layout.LightColor(border)
			}
			winapi.TryDwmRoundCorners(o.hwnd, bgr(border))
		}
	}
	o.L = layout.Build(o.b, o.st, o.m, width, maxH, time.Now())
	if o.st.Scroll > o.L.MaxScroll {
		o.st.Scroll = o.L.MaxScroll
		o.L = layout.Build(o.b, o.st, o.m, width, maxH, time.Now())
	}
	w := int32(math.Ceil(o.L.W * S))
	h := int32(math.Ceil(o.L.H * S))
	if o.fading {
		// Hold the loading screen's size while the briefing fades in.
		if fh := int32(math.Ceil(o.fadeFrom.H * S)); fh > h {
			h = fh
		}
	}
	mg := int32(float64(set.Margin) * S)
	x, y := o.work.Right-w-mg, o.work.Top+mg
	// Minimized: the icon sits in its own chosen corner, else where the
	// overlay sits (its corner, or its dragged spot).
	if o.st.Minimized && set.MiniCorner != "" {
		set.Corner, set.Moved = set.MiniCorner, false
	}
	switch {
	case set.Moved:
		// Where the player put it, kept fully on screen.
		x = o.work.Left + int32(float64(set.X)*S)
		y = o.work.Top + int32(float64(set.Y)*S)
		if o.st.Minimized {
			// The icon sits at the overlay's outer edge: right-aligned when
			// the overlay is on the right half of the screen.
			fullW := int32(float64(set.Width) * S)
			if ww := int32(float64(o.work.Right-o.work.Left) * 0.62); fullW > ww {
				fullW = ww
			}
			if x+fullW/2 > (o.work.Left+o.work.Right)/2 {
				x = x + fullW - w
			}
		}
		if x+w > o.work.Right {
			x = o.work.Right - w
		}
		if y+h > o.work.Bottom {
			y = o.work.Bottom - h
		}
		if x < o.work.Left {
			x = o.work.Left
		}
		if y < o.work.Top {
			y = o.work.Top
		}
	}
	switch corner := set.Corner; {
	case set.Moved:
	case corner == "top-left":
		x = o.work.Left + mg
	case corner == "center": // founder: optional, centred on the screen
		x = o.work.Left + (o.work.Right-o.work.Left-w)/2
		y = o.work.Top + (o.work.Bottom-o.work.Top-h)/2
	case corner == "bottom-right":
		y = o.work.Bottom - h - mg
	case corner == "bottom-left":
		x, y = o.work.Left+mg, o.work.Bottom-h-mg
	}
	if o.resizing && o.dragOuter && !(set.Corner == "center" && !set.Moved) {
		// The anchor edge stays put; the dragged one follows the mouse.
		if (o.st.ResizeEdge == "right") != o.dragOuter {
			x = o.dragAnchor
		} else {
			x = o.dragAnchor - w
		}
	}
	if o.miniDX != 0 && o.st.Minimized {
		x += o.miniDX // the icon's maximize under the cursor (see minimize)
		if x+w > o.work.Right {
			x = o.work.Right - w
		}
		if x < o.work.Left {
			x = o.work.Left
		}
	}
	flags := uint32(winapi.SWP_NOACTIVATE)
	if o.visible {
		flags |= winapi.SWP_SHOWWINDOW
	}
	winapi.SetWindowPos(o.hwnd, o.zAfter(), x, y, w, h, flags)
	if (w != o.size[0] || h != o.size[1]) && !o.dwmRound {
		winapi.SetRoundRegion(o.hwnd, w, h, int32(layout.Theme.Radius*S))
	}
	o.size = [2]int32{w, h}
	winapi.InvalidateRect(o.hwnd)
}

func (o *Overlay) show(b briefing.Briefing, keepScroll bool) {
	// An in-place update (background refresh) only applies to the game on
	// screen, or the one being switched to: switching in My Games while
	// another game runs must not snap back to it (founder, 2026-12-07).
	if keepScroll && o.visible {
		target := o.b.GameKey
		if o.readyPending != nil {
			target = o.readyPending.GameKey
		}
		if target != "" && b.GameKey != target {
			return
		}
	}
	// Loading screen: shown until the briefing is ready; the real briefing
	// then waits for the bar to fill and fades in.
	if layout.IsLoading(b) {
		if !o.loading || !o.visible {
			o.restoreTab = 0
			o.quickLoad = false
			if o.visible && o.b.GameKey == b.GameKey && !layout.IsLoading(o.b) {
				o.restoreTab = o.st.Tab // a manual refresh returns to this tab
				// Already briefed: a short check, not the full launch
				// sequence (founder, 2026-12-11: "shouldn't take long after
				// it's already been launched").
				o.quickLoad = true
			}
			o.loading, o.loadShownAt, o.loadFrac, o.readyPending = true, time.Now(), 0, nil
			o.st = layout.UIState{Expanded: map[int]bool{}, ReduceMotion: winapi.ReduceMotion()}
			// A wheel glide from the briefing ends here: the loading
			// screen doesn't scroll (QA v0.95.2-RC4).
			winapi.KillTimer(o.hwnd, glideID)
			o.gliding, o.scrolling = false, false
		}
		o.b = b
		was := o.visible
		o.visible = true
		o.relayout()
		winapi.ShowWindow(o.hwnd, winapi.SW_SHOWNOACTIVATE)
		if !was {
			o.logOnScreen(b, "loading")
		}
		winapi.SetTimer(o.hwnd, timerID, 1000)
		winapi.SetTimer(o.hwnd, animID, 33)
		return
	}
	if o.loading && o.visible {
		bb := b
		if o.readyPending == nil {
			o.readyAt = time.Now() // completion sequence starts now
			if o.quickLoad {
				o.readyAt = o.readyAt.Add(-time.Duration(layout.TransitionStart * float64(time.Second)))
			}
		}
		o.readyPending = &bb
		return
	}
	// Switching games (My Games): play the end of the signature animation
	// with the next game's name, then reveal its briefing.
	if o.visible && !keepScroll && o.b.GameKey != "" && b.GameKey != o.b.GameKey {
		bb := b
		now := time.Now()
		o.loading, o.loadShownAt, o.readyPending = true, now, &bb
		o.readyAt = now.Add(-time.Duration(layout.TransitionStart * float64(time.Second)))
		o.restoreTab = 0
		o.st = layout.UIState{Expanded: map[int]bool{}, ReduceMotion: winapi.ReduceMotion(), TransitionTo: briefing.ShortName(b.GameName)}
		o.drawerTo = 0
		o.relayout()
		winapi.SetTimer(o.hwnd, animID, 33)
		return
	}
	if keepScroll && o.st.Minimized && o.visible && b.GameKey == o.b.GameKey && layout.UnreadCount(b) > layout.UnreadCount(o.b) && layout.UnreadCount(b) > o.st.MiniSeen && !o.miniLaunch {
		o.notifyMinimized(b)
	}
	o.b = b
	if o.miniLaunch && !layout.IsLoading(b) {
		// Started minimized: the launch check's result is the briefing
		// itself, not a notification (no pulse, teaser or sound). Later
		// background finds notify as usual.
		o.miniLaunch = false
		o.rememberStories()
	}
	pd, pt := o.st.ProgDone, o.st.ProgTotal
	if !keepScroll {
		o.st = layout.UIState{Expanded: map[int]bool{}}
		o.drawerTo = 0
		if o.kept.key == b.GameKey && o.kept.gen.Equal(b.Generated) {
			// Reopened (hotkey / tray): back where the player was.
			o.st.Tab, o.st.Page, o.st.Scroll = o.kept.tab, o.kept.page, o.kept.scroll
		}
	} else {
		o.st.Expanded = map[int]bool{} // story order may have changed
	}
	if keepScroll && b.GameKey == o.b.GameKey {
		o.st.ProgDone, o.st.ProgTotal = pd, pt
	}
	was := o.visible
	o.visible = true
	o.relayout()
	if !was && !winapi.ReduceMotion() && !o.st.Minimized {
		// Shown by the shortcut or tray (founder, 2026-12-11: "a quick fade
		// in fade out with loading screen, not long"): a moment of the
		// loading frame, crossfading into the briefing.
		o.quickFade(false)
	}
	winapi.ShowWindow(o.hwnd, winapi.SW_SHOWNOACTIVATE)
	if o.keysOnShow {
		o.keysOnShow = false
		o.takeKeys()
	}
	if !was {
		o.logOnScreen(b, "briefing")
	}
	name, text := spoken(b)
	o.acc.Set(name, text)
	if !was || !keepScroll {
		_ = o.acc.Announce(name + ". " + text)
	}
	winapi.SetTimer(o.hwnd, timerID, 1000)
}

// logOnScreen writes what Windows reports right after showing the window.
func (o *Overlay) logOnScreen(b briefing.Briefing, what string) {
	if o.Logf == nil {
		return
	}
	o.Logf("overlay on screen: %s for %s (window visible %v, fullscreen app in front %v)",
		what, b.GameName, winapi.IsWindowVisible(o.hwnd), winapi.ForegroundFullscreenPID() != 0)
}

// setDrawer opens or closes the navigation drawer (animated; instant with
// reduced motion).
func (o *Overlay) setDrawer(open bool) {
	o.drawerTo = 0
	if open {
		o.drawerTo = 1
	}
	if winapi.ReduceMotion() {
		o.st.DrawerT = o.drawerTo
		o.relayout()
		return
	}
	// Smooth slide (founder, 2026-12-19: "still choppy when it slides
	// out"): the slide follows the clock, so a late timer tick moves it
	// further instead of slowing it; frames come every 16 ms instead of
	// 33; the page under the drawer is built once and drawn from the
	// content cache, so a frame costs the drawer alone.
	o.drawerFrom, o.drawerBase = o.st.DrawerT, nil
	o.dframe.free()
	o.scrolling = true
	// The page under the drawer, built and drawn before the clock starts:
	// the first frame is as quick as the rest.
	st0 := o.st
	st0.DrawerT = 0
	base := layout.Build(o.b, st0, o.m, o.lastW, o.lastMaxH, time.Now())
	o.drawerBase = &base
	if w, h := o.size[0], o.size[1]; w > 0 && h > 0 {
		dc := winapi.GetDC(o.hwnd)
		o.warmDrawerFrame(dc, w, h)
		winapi.ReleaseDC(o.hwnd, dc)
	}
	o.drawerAt = time.Now()
	winapi.SetTimer(o.hwnd, animID, 16)
}

// openSearch shows Quick Intel and takes the keyboard (the player asked
// for it); focus goes back to the game when search closes.
func (o *Overlay) openSearch() { o.openTextPage(layout.PageSearch) }

// textPage: a page with a text box (Quick Intel, "Which game is this?").

func (o *Overlay) openTextPage(page string) {
	o.setDrawer(false)
	if o.st.Page != page || !o.st.SearchFocus {
		o.st.Sel = layout.TextSel{} // caret at the end, nothing selected
	}
	if o.st.Page != page {
		o.st.Page, o.st.Scroll = page, 0
	}
	o.st.SearchFocus = true
	if fg := winapi.ForegroundWindow(); fg != o.hwnd {
		o.prevFG = fg
		o.searchTook = true
		winapi.SetForegroundWindow(o.hwnd)
	}
	o.relayout()
}

// closeSearch leaves search and gives the keyboard back to the game.
// activity reports a challenge-counted action to the app (off the UI
// thread: the app takes its lock).
func (o *Overlay) activity(kind string) {
	if o.CB.Activity != nil {
		safe.Go("o.CB.Activity", func() { o.CB.Activity(kind) })
	}
}

func (o *Overlay) closeSearch() {
	if textPage(o.st.Page) && o.st.Page == layout.PageSearch && strings.TrimSpace(o.st.Query) != "" {
		o.activity("search")
	}
	if textPage(o.st.Page) {
		o.st.Page = ""
	}
	o.st.SearchFocus = false
	o.st.Sel = layout.TextSel{}
	// Hand the keyboard back only if search took it. When AFKed already
	// had it (a tray reopen, a tab click), it keeps it: handing it back to
	// the taskbar killed Ctrl+K after the first search open/close (B101,
	// v0.93.4 QA). Esc still hands it back to the game (arrowKey).
	if o.searchTook && o.prevFG != 0 && winapi.ForegroundWindow() == o.hwnd {
		winapi.SetForegroundWindow(o.prevFG)
		o.prevFG = 0
	}
	o.searchTook = false
}

func (o *Overlay) hide() {
	o.stopRecording()
	o.closeSearch()
	if !o.loading {
		o.kept.key, o.kept.gen, o.kept.tab, o.kept.page, o.kept.scroll = o.b.GameKey, o.b.Generated, o.st.Tab, o.st.Page, o.st.Scroll
	}
	o.visible = false
	o.exiting = false
	o.drawerTo = 0
	// No drag survives a hide (see WM_LBUTTONUP).
	if o.textDrag || o.sbDrag || o.mdrag {
		winapi.ReleaseCapture()
	}
	o.textDrag, o.textUp, o.sbDrag, o.mdrag = false, false, false, false
	o.keysOnShow = false
	winapi.KillTimer(o.hwnd, scrollID)
	o.loading, o.fading, o.readyPending = false, false, nil
	winapi.KillTimer(o.hwnd, animID)
	winapi.KillTimer(o.hwnd, timerID)
	winapi.KillTimer(o.hwnd, compactID) // Soft Landing: nothing runs while hidden
	winapi.KillTimer(o.hwnd, veilID)
	winapi.KillTimer(o.hwnd, discordID)
	winapi.KillTimer(o.hwnd, shareID)
	// The logo plays from its start every time the briefing comes back
	// (v0.92 QA B90, 2026-12-15: hidden and shown again, it carried on
	// from where it was, so the intro never replayed).
	winapi.KillTimer(o.hwnd, fireID)
	o.fireOn = false
	winapi.KillTimer(o.hwnd, glideID)
	o.gliding, o.scrolling = false, false
	o.freeCache() // nothing kept in memory while hidden
	// Pictures too, and give the memory back to Windows (QA v0.93.7 B110:
	// 295 MB after a 19-game cycle; a hidden overlay keeps none of it).
	o.bgra, o.bgraB = nil, 0
	if o.Images != nil {
		o.Images.Trim()
	}
	safe.Go("freeOSMemory", func() {
		time.Sleep(2 * time.Second)
		debug.FreeOSMemory()
	})
	o.beforeLoad = briefing.Briefing{}
	o.land, o.st.MiniLand = lander{}, layout.MiniLand{}
	winapi.ShowWindow(o.hwnd, winapi.SW_HIDE)
	o.st = layout.UIState{Expanded: map[int]bool{}}
}

func (o *Overlay) point(l uintptr) (float64, float64) {
	x := float64(int16(l & 0xFFFF))
	y := float64(int16((l >> 16) & 0xFFFF))
	return x / o.scale, y / o.scale
}

func (o *Overlay) hover(x, y float64) {
	h, ok := o.L.HitTest(x, y, o.st.Scroll)
	k := layout.HoverKey{Index: -1}
	if ok {
		k = layout.HoverKey{Action: h.Action, Index: h.Index}
	}
	if k != o.st.Hover {
		o.st.Hover = k
		o.relayout()
	}
}

func (o *Overlay) click(x, y float64) {
	h, ok := o.L.HitTest(x, y, o.st.Scroll)
	o.st.FocusOn = false // the mouse took over; hide the keyboard focus ring
	// A click on the resting "powered by afked.ai" lockup opens AFKed,
	// never the icon its wake slid under the pointer (audit v0.81.1).
	if o.st.Minimized && ok && restRedirect(h) && o.land.restClick(time.Now()) {
		h = layout.Hit{Action: layout.ActMinimize, Index: 1}
	}
	if !ok {
		if o.st.ProfileOpen {
			o.st.ProfileOpen = false
			o.relayout()
		}
		return
	}
	o.activate(h)
}

// startExit plays Orbital Collapse (founder-approved signature dismissal,
// 720 ms) and then dismisses. Reduced motion dismisses at once; a second
// click while it plays does nothing.
func (o *Overlay) startExit() {
	if o.exiting {
		return
	}
	if o.st.ReduceMotion || winapi.ReduceMotion() || o.loading {
		if o.CB.Dismiss != nil {
			o.CB.Dismiss()
		}
		return
	}
	o.closeSearch()
	if o.b.Presenter != nil && o.b.Presenter.ClosingOn && o.CB.Closing != nil && !o.exitToMini {
		o.CB.Closing()
	}
	o.exiting, o.exitStart = true, time.Now()
	o.st.Exiting, o.st.ExitT = true, 0
	o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
	winapi.InvalidateRect(o.hwnd)
	winapi.SetTimer(o.hwnd, animID, 16) // ~60 fps for 720 ms
}

// lifecycle: Settings › what X and Time to Play do (v0.71 P0.7).
func (o *Overlay) lifecycle() (onClose, onTimeToPlay string) {
	onClose, onTimeToPlay = store.CloseTray, store.ClosePill
	if o.CB.Lifecycle != nil {
		onClose, onTimeToPlay = o.CB.Lifecycle()
	}
	return
}

// leave carries out a close choice: the small icon, the tray (AFKed keeps
// running; the one-time hint explains where it went) or Quit.
func (o *Overlay) leave(choice string) {
	switch choice {
	case store.ClosePill:
		if o.b.GameKey != "" && !o.loading {
			o.minimize()
			return
		}
		fallthrough
	case store.CloseTray:
		if o.st.Minimized || o.loading || o.st.ReduceMotion || winapi.ReduceMotion() {
			if o.CB.Dismiss != nil {
				o.CB.Dismiss()
			} else {
				o.hide()
			}
		} else {
			o.startExit()
		}
		if o.CB.TrayHidden != nil {
			o.CB.TrayHidden()
		}
	case store.CloseQuit:
		if o.CB.Quit != nil {
			o.CB.Quit()
		}
	}
}

// cacheMinus remembers where "-" is on the full overlay (the small icon's
// open button lands there).
func (o *Overlay) cacheMinus() {
	if o.st.Minimized || o.exiting {
		return
	}
	r := winapi.WindowRect(o.hwnd)
	if r.Right <= r.Left {
		return
	}
	for _, h := range o.L.Hits {
		if h.Action == layout.ActMinimize && h.Index == 0 && !h.InContent {
			o.minusCX = r.Left + int32((h.X+h.W/2)*o.scale)
			return
		}
	}
}

// finishExit hides the overlay; AFKed keeps running in the tray. After
// Time to Play's collapse it lands on the small icon instead.
func (o *Overlay) finishExit() {
	o.exiting = false
	o.st.Exiting, o.st.ExitT = false, 0
	winapi.KillTimer(o.hwnd, animID)
	if o.exitToMini {
		o.exitToMini = false
		o.minimize()
		return
	}
	if o.CB.Dismiss != nil {
		o.CB.Dismiss()
	} else {
		o.hide()
	}
}

// closeReader returns from the in-app reader to the tab and scroll
// position the player came from.
func (o *Overlay) closeReader() {
	o.st.Reader = 0
	if o.readerReturnSet {
		o.st.Scroll = o.readerReturn
	}
	o.readerReturnSet = false
	o.relayout()
}

// activate runs a control (mouse click, or Enter / Space with keyboard focus).
func (o *Overlay) activate(h layout.Hit) {
	// What the player did last, kept on disk: a run that ends without
	// shutting down says what it was doing (QA v0.94.0 B136).
	safe.Did(fmt.Sprintf("click action %d index %d %q on %s (tab %d)", h.Action, h.Index, h.URL, o.b.GameKey, o.st.Tab))
	if o.st.Minimized && !o.guard.clickOK(time.Now()) {
		return // a second click at the spot of "-" right after collapsing (P0.6)
	}
	if o.st.ProfileOpen && h.Action != layout.ActProfile && h.Action != layout.ActSize {
		o.st.ProfileOpen = false // any choice closes the profile menu
		if h.Action == layout.ActNone {
			o.relayout()
		}
	}
	switch h.Action {
	case layout.ActProfile:
		o.st.ProfileOpen = !o.st.ProfileOpen
		o.relayout()
	case layout.ActDismiss:
		// Time to Play (founder, 2026-12-11): minimizes to the small icon,
		// so AFKed is one click away; Settings can choose the tray or Quit
		// (v0.71 P0.7).
		_, ttp := o.lifecycle()
		if ttp != store.ClosePill {
			o.leave(ttp)
			break
		}
		if o.b.GameKey != "" && !o.loading {
			// I1 (v0.71 P0.6): a ~0.7 s collapse into the small icon,
			// instant with reduced motion.
			if o.st.ReduceMotion || winapi.ReduceMotion() {
				o.minimize()
				break
			}
			o.cacheMinus()
			o.exitToMini = true
			o.startExit()
			break
		}
		o.startExit() // Orbital Collapse, then hide
	case layout.ActPresenter:
		if o.CB.Presenter != nil && h.URL != "" {
			o.CB.Presenter(h.URL)
		}
	case layout.ActClose:
		// The header X follows Settings › When I close AFKed (P0.7).
		onClose, _ := o.lifecycle()
		o.leave(onClose)
	case layout.ActUrgentOK:
		if s, ok := o.b.StoryAt(h.Index); ok {
			o.markViewed(layout.DismissMark(s))
		}
		o.relayout()
	case layout.ActToggle:
		if s, ok := o.b.StoryAt(h.Index); ok && !o.st.Expanded[h.Index] {
			o.markViewed(briefing.ViewIDs(s)...)
		}
		o.st.Expanded[h.Index] = !o.st.Expanded[h.Index]
		if o.st.Expanded[h.Index] && o.CB.Expanded != nil {
			o.CB.Expanded()
		}
		o.relayout()
	case layout.ActShareDiscord:
		if s, ok := o.b.StoryAt(h.Index); ok && h.URL != "" {
			winapi.SetClipboardText(o.hwnd, layout.ShareText(s.Line(), h.URL))
			o.st.Shared = true
			winapi.SetTimer(o.hwnd, sharedID, 4000)
			if o.CB.ShowDiscord != nil && o.st.HasDiscord {
				o.CB.ShowDiscord()
				o.watchDiscord()
			}
			o.relayout()
		}
	case layout.ActGameFav:
		if h.Index >= 0 && h.Index < len(o.b.MyGames) && o.CB.ToggleGameFav != nil {
			o.CB.ToggleGameFav(o.b.MyGames[h.Index].Key)
			o.b.MyGames[h.Index].Favorite = !o.b.MyGames[h.Index].Favorite // shown at once
			o.relayout()
		}
	case layout.ActDismissFresh:
		o.st.Fresh = nil
		o.relayout()
	case layout.ActOpen:
		if o.st.Minimized { // the teaser: open AFKed on that story
			o.restoreFromMini()
		}
		if len(o.st.Fresh) > 0 && h.URL == "" {
			o.st.Fresh = nil // opened one: the strip has done its job
		}
		// In-App Content Consumption Mandate: stories open in AFKed's own
		// reader; only explicit links (original article, YouTube,
		// community) open the browser.
		if h.URL != "" {
			if o.CB.Open != nil {
				o.CB.Open(briefing.Story{Item: sources.Item{URL: h.URL, Title: "link", Category: sources.CatVideo}})
			}
			break
		}
		var s briefing.Story
		var ok bool
		wasReading := o.st.Reader != 0
		if h.Index == -1 && o.b.LatestPatch != nil {
			s, ok, o.st.Reader = *o.b.LatestPatch, true, layout.ReaderPatch // "Full patch notes →"
		} else if s, ok = o.b.StoryAt(h.Index); ok {
			if s.Topic != "" { // what the player opens most ranks higher (local)
				p := o.b.IntelPrefs
				opens := map[string]int{}
				for k, v := range p.Opens {
					opens[k] = v
				}
				opens[s.Topic]++
				p.Opens = opens
				o.setIntel(p)
			}
			if layout.IsVideo(s) || s.IsArticle() {
				// Videos go straight to the creator's video on YouTube
				// (founder, 2026-12-07); media articles to the outlet's own
				// page (founder, 2026-12-10: their traffic stays theirs).
				o.markViewed(briefing.ViewIDs(s)...)
				if o.CB.Open != nil {
					o.CB.Open(s)
				}
				break
			}
			o.st.Reader = h.Index + 1
		}
		if ok {
			o.st.ReaderSources, o.st.ReaderWhy = false, false
			if !wasReading {
				o.readerReturn, o.readerReturnSet = o.st.Scroll, true
			}
			o.st.Scroll = 0
			o.markViewed(briefing.ViewIDs(s)...)
			if o.CB.Read != nil {
				o.CB.Read(s)
			}
			o.relayout()
		}
	case layout.ActBack:
		o.closeReader()
	case layout.ActWhy:
		o.st.ReaderWhy = !o.st.ReaderWhy
		o.relayout()
	case layout.ActUseful:
		if s, ok := layout.ReaderStory(o.b, o.st); ok && o.CB.Feedback != nil {
			o.CB.Feedback(o.b.GameKey, s.ID, h.Index == 1)
		}
	case layout.ActSources:
		o.st.ReaderSources = !o.st.ReaderSources
		o.relayout()
	case layout.ActApp:
		o.st.Full = !o.st.Full // "Open AFKed": the complete briefing, and back
		o.st.Tab = 0
		o.st.Scroll = 0
		o.relayout()
	case layout.ActBuild:
		// Meta V2: Overview pick -> its build in the Meta tab; on the Meta
		// tab the same action expands / collapses the build card.
		mt := layout.MetaTabIndex()
		if o.st.Tab == mt && o.st.Reader == 0 {
			if o.st.BuildOpen == h.Index+1 {
				o.st.BuildOpen = 0
			} else {
				o.st.BuildOpen = h.Index + 1
				if o.CB.Metric != nil {
					o.CB.Metric("buildExpand")
				}
			}
			o.st.Copied = 0
			o.relayout()
			break
		}
		o.closeSearch()
		o.st.Reader, o.readerReturnSet = 0, false
		o.st.Page = ""
		o.st.Tab, o.st.Scroll = mt, 0
		o.st.Expanded = map[int]bool{}
		o.st.BuildOpen, o.st.Copied = h.Index+1, 0
		if o.CB.Metric != nil {
			o.CB.Metric("metaOpenFromOverview")
		}
		o.relayout()
	case layout.ActClass:
		if o.st.ClassOpen == h.Index+1 {
			o.st.ClassOpen = 0
		} else {
			o.st.ClassOpen = h.Index + 1
			if o.CB.Metric != nil {
				o.CB.Metric("buildExpand")
			}
		}
		o.relayout()
	case layout.ActCopy:
		if winapi.SetClipboardText(o.hwnd, h.URL) {
			o.st.Copied = h.Index + 1
			if o.CB.Metric != nil {
				o.CB.Metric("buildCopy")
			}
			o.relayout()
		}
	case layout.ActTab, layout.ActWatch:
		h.Index = map[bool]int{true: layout.TabWatch, false: h.Index}[h.Action == layout.ActWatch]
		// Leave any text box without handing the keyboard back to the game
		// (takeKeys below keeps it for the arrow keys; no focus flicker).
		keep := o.prevFG
		o.prevFG = 0
		o.closeSearch()
		o.prevFG = keep
		o.st.Reader, o.readerReturnSet = 0, false
		o.st.Page = "" // game tabs (bar under the banner, or a module's "View all")
		if o.st.Tab != h.Index {
			o.st.TabFilter, o.st.Query, o.st.FavScope = "", "", ""
			o.st.SearchFocus = false
		}
		o.st.Tab = h.Index
		o.st.Scroll = 0
		if layout.IsMetaTab(h.Index) {
			o.activity("meta")
		}
		o.st.Expanded = map[int]bool{}
		o.st.BuildOpen, o.st.Copied = 0, 0
		if h.Index == layout.MetaTabIndex() && o.CB.Metric != nil {
			o.CB.Metric("metaOpen")
		}
		o.relayout()
		o.takeKeys() // arrow keys now walk the tabs (founder, 2026-12-11)
	case layout.ActMenu:
		o.setDrawer(o.drawerTo == 0)
	case layout.ActNav:
		o.setDrawer(false)
		o.closeSearch()
		switch h.Index {
		case layout.NavSettings:
			o.st.Page, o.st.Scroll = layout.PageSettings, 0
		case layout.NavHome:
			// "Briefing": exactly like the logo: Catch Up, freshly checked.
			o.activate(layout.Hit{Action: layout.ActRefresh, Index: 1})
			return
		case layout.NavGames:
			o.st.Page, o.st.Scroll = layout.PageGames, 0
		case layout.NavDiscover:
			o.st.Query = ""
			o.openTextPage(layout.PageDiscover) // its search box takes typing
			o.relayout()
			return
		case layout.NavBuildLab:
			o.openLab("")
			return
		case layout.NavArcade:
			o.openArcade()
			return
		case layout.NavResources:
			o.st.Query, o.st.TabFilter = "", ""
			o.st.Page, o.st.Tab, o.st.Scroll = "", layout.TabToolkit, 0
		case layout.NavAbout:
			o.st.Page, o.st.Scroll = layout.PageAbout, 0
		case layout.NavFeedback:
			o.st.Pulse.Sent, o.st.Pulse.Status = "", ""
			o.pulseFrom = o.st
			o.openTextPage(layout.PageFeedback)
			return
		}
		o.relayout()
	case layout.ActSettings:
		o.setDrawer(false)
		if o.st.Page == layout.PageSettings {
			o.st.Page = "" // the gear toggles Settings
		} else {
			o.st.Page, o.st.Scroll = layout.PageSettings, 0
		}
		o.relayout()
	case layout.ActCommand:
		if o.CB.Command != nil {
			o.CB.Command(h.Index)
		}
		if o.visible {
			o.relayout()
		}
	case layout.ActTabFilter:
		fs := layout.TabFilters(o.b, o.st)
		if h.URL != "" {
			// "See all ›" (Index -1) or Meta's guide link into Watch (-2).
			if h.Index == -2 {
				o.st.Tab = layout.TabWatch
			}
			o.st.TabFilter = h.URL
			if h.URL == layout.ShowLess {
				o.st.TabFilter = ""
			}
			o.st.Query, o.st.SearchFocus = "", false
			o.st.Scroll = 0
			o.relayout()
			return
		}
		if h.URL == "" && h.Index >= 0 && h.Index < len(fs) {
			if layout.IsCatchUp(o.b, o.st) {
				d := fs[h.Index].ID // Catch Up: All / Since Last Played / Important
				o.st.Depth = d
				if o.CB.SetDepth != nil {
					o.CB.SetDepth(d)
				}
			} else {
				o.st.TabFilter = fs[h.Index].ID
				o.st.Query, o.st.SearchFocus = "", false
			}
			o.st.Scroll = 0
			o.relayout()
		}
	case layout.ActFavScope:
		o.st.FavScope = map[bool]string{true: "this", false: ""}[h.Index == 1]
		o.relayout()
	case layout.ActTabSearch:
		if !o.st.SearchFocus {
			o.st.Sel = layout.TextSel{}
		}
		o.st.SearchFocus = true // the player clicked the box: take the keyboard
		if fg := winapi.ForegroundWindow(); fg != o.hwnd {
			o.prevFG = fg
			o.searchTook = true
			winapi.SetForegroundWindow(o.hwnd)
		}
		o.relayout()
	case layout.ActShareAFKed:
		// Copy AFKed's address; show "Link copied" only if it worked
		// (founder handoff, 2026-12-11). No sound, no window, no tracking.
		// Personality Engine V2: one copy in flight at a time (a rapid
		// double-click is one copy); the game's confirmation only after
		// the clipboard write worked; "+50 XP" only when newly awarded.
		if !o.shareAt.IsZero() && time.Since(o.shareAt) < time.Duration(layout.ShareHoldMs+layout.ShareFadeMs)*time.Millisecond {
			break
		}
		if winapi.SetClipboardText(o.hwnd, layout.ShareURL) {
			o.shareAt = time.Now()
			o.st.ShareFail = false
			o.st.ShareConfirm = o.b.Footer.Confirm
			o.st.ShareXPNew = false
			if o.CB.Shared != nil {
				o.st.ShareXPNew = o.CB.Shared() // idempotent per local day
				o.syncXP()
			}
			winapi.SetTimer(o.hwnd, shareID, 16)
		} else {
			o.st.ShareFail = true
			o.relayout()
			if o.Logf != nil {
				o.Logf("share: the clipboard was busy; nothing copied")
			}
		}
	case layout.ActJourney:
		if h.Index >= 10 {
			// Open Your Journey at a tab (The Tavern's "View all").
			o.st.Page, o.st.JourneyTab, o.st.Scroll = layout.PageJourney, h.Index-10, 0
		} else if h.Index < 0 {
			if o.st.Page == layout.PageJourney {
				o.st.Page = ""
			} else {
				o.st.Page, o.st.JourneyTab, o.st.Scroll = layout.PageJourney, 0, 0
			}
		} else {
			o.st.JourneyTab, o.st.Scroll, o.st.PrestigeAsk = h.Index, 0, false
		}
		o.relayout()
	case layout.ActLockerSlot:
		o.st.LockerSlot, o.st.Scroll = h.URL, 0
		o.relayout()
	case layout.ActEquip:
		if o.CB.XPEquip != nil {
			o.CB.XPEquip(h.URL)
		}
		o.relayout()
	case layout.ActUnequip:
		if o.CB.XPUnequip != nil {
			if i := strings.Index(h.URL, "|"); i > 0 {
				o.CB.XPUnequip(h.URL[:i], h.URL[i+1:])
			}
		}
		o.relayout()
	case layout.ActPrestige:
		if h.Index == 0 {
			o.st.PrestigeAsk = true
		} else if o.CB.XPPrestige != nil {
			o.st.PrestigeAsk = false
			o.CB.XPPrestige()
		}
		o.relayout()
	case layout.ActXPPanel:
		switch h.Index {
		case 0:
			o.st.XPPanel = !o.st.XPPanel
			if o.st.XPPanel {
				o.st.Scroll = 0 // the panel sits above the first card (P0.6)
			}
		case 1:
			o.st.XPPanel = false
		case 2: // view all rewards: Your Journey's Locker
			o.st.XPPanel = false
			o.st.Page, o.st.JourneyTab, o.st.Scroll = layout.PageJourney, 1, 0
		}
		o.relayout()
	case layout.ActCelebrate:
		if c := o.xpu.showing; c != nil && h.Index == 1 && o.CB.XPEquip != nil {
			for _, id := range c.Reward {
				o.CB.XPEquip(id)
			}
		}
		o.xpu.close()
		o.xpu.next(time.Now())
		o.relayout()
		o.xpFrames()
	case layout.ActArcade:
		o.arcadeCommand(h.URL)
		return
	case layout.ActLab:
		o.labCommand(h.URL)
		// Build Lab is a page you work in: a click there takes the
		// keyboard, so Ctrl+Z / Ctrl+Y undo and redo what you just did
		// (tester P4: wearing a set, then Ctrl+Z, did nothing).
		if o.st.Page == layout.PageBuildLab {
			o.takeKeys()
		}
	case layout.ActLabField:
		if o.st.Lab != nil {
			// (takeKeys below: the field gets the typing)
			o.st.Lab.Field = h.URL
			o.st.SearchFocus = true
			o.st.Sel = layout.SelectAllOf(o.st.Lab.FieldValue(h.URL))
			o.relayout()
			o.takeKeys()
		}
	case layout.ActIntelTopic:
		o.setIntel(layout.ToggleTopic(o.b.IntelPrefs, h.URL)) // on or off, several at once
		o.relayout()
	case layout.ActIntelMode:
		p := o.b.IntelPrefs
		p.Mode = h.URL
		o.setIntel(p)
		o.relayout()
	case layout.ActIntelPinMenu:
		o.st.PinOpen = !o.st.PinOpen
		o.relayout()
	case layout.ActIntelPin:
		// Pin / unpin a value (a WoW class); saved per game like the mode.
		p := o.b.IntelPrefs
		if ps := o.b.Intel; ps != nil && ps.Pins != nil && ps.Pins.Filter {
			// A hub's titles: none switched on shows them all.
			p.Pins = layout.ToggleTitle(o.b.Titles, ps.Pins.Values, h.URL)
			o.setIntel(p)
			o.relayout()
			break
		}
		if len(p.Pins) == 0 && len(o.b.Titles) > 0 {
			// The install's titles were in effect: toggle from those.
			p.Pins = append([]string(nil), o.b.Titles...)
		}
		p.Pins = layout.TogglePin(p.Pins, h.URL)
		o.setIntel(p)
		o.relayout()
	case layout.ActSaveVideo:
		// A video's star saves that one video (founder, 2026-12-11).
		if o.CB.ToggleSavedVideo != nil && h.URL != "" {
			sv := store.SavedVideo{URL: h.URL}
			if s, ok := o.b.StoryAt(h.Index); ok && s.URL == h.URL {
				sv = store.SavedVideo{URL: s.URL, Title: s.Title, Creator: s.Source, ChannelURL: s.ChannelURL, Image: s.Image, Game: o.b.GameName, Published: s.Published}
			}
			o.CB.ToggleSavedVideo(sv) // removal needs only the URL
			o.relayout()
		}
	case layout.ActCreatorStar:
		if o.CB.ToggleCreator != nil && h.URL != "" {
			fc := store.FavCreator{Key: h.URL}
			found := false
			for _, c := range o.b.Creators {
				if c.Key == h.URL {
					fc, found = briefing.FavoriteFor(c, o.b.GameName, time.Now()), true
					break
				}
			}
			if s, ok := o.b.StoryAt(h.Index); !found && ok {
				fc = briefing.FavoriteForStory(s, o.b.GameName, time.Now())
			}
			o.CB.ToggleCreator(fc) // removal needs only the key
			o.relayout()
		}
	case layout.ActResFilter:
		switch {
		case h.Index >= 100 && h.Index-100 < len(resources.Intents):
			v := resources.Intents[h.Index-100]
			if o.st.ResIntent == v {
				v = ""
			}
			o.st.ResIntent = v
		case h.Index >= 0 && h.Index < len(resources.Categories):
			v := resources.Categories[h.Index]
			if o.st.ResCat == v {
				v = ""
			}
			o.st.ResCat = v
		default:
			o.st.ResCat, o.st.ResIntent = "", ""
		}
		o.st.Scroll = 0
		o.relayout()
	case layout.ActResOpen:
		// Only on the player's click, in their default browser; never
		// a download (resources.SafeURL already applied).
		if h.Index >= 0 && h.Index < len(o.b.Resources) {
			x := o.b.Resources[h.Index]
			// (FocusSite takes the foreground itself when it raises a window,
			// after checking what's in front: AFKed never takes focus first.)
			if o.CB.FocusSite != nil && o.CB.FocusSite(x.URL) {
				// Already open in a browser window: brought forward.
			} else if o.CB.Open != nil {
				o.CB.Open(briefing.Story{Item: sources.Item{URL: x.URL, Title: x.Name, Category: sources.CatVideo}})
			}
			if o.CB.ResourceOpened != nil {
				o.CB.ResourceOpened(o.b.GameKey, x.ID)
			}
			o.relayout()
		}
	case layout.ActResStar:
		if h.Index >= 0 && h.Index < len(o.b.Resources) && o.CB.ToggleResource != nil {
			o.CB.ToggleResource(o.b.GameKey, o.b.Resources[h.Index].ID)
			o.relayout()
		}
	case layout.ActResPinAll:
		if h.Index >= 0 && h.Index < len(o.b.Resources) && o.CB.PinResourceAll != nil {
			o.CB.PinResourceAll(o.b.GameKey, o.b.Resources[h.Index].ID)
			o.relayout()
		}
	case layout.ActResPin:
		if h.Index >= 0 && h.Index < len(o.b.Resources) && o.CB.PinResource != nil {
			o.CB.PinResource(o.b.GameKey, o.b.Resources[h.Index].ID)
			o.relayout()
		}
	case layout.ActResSuggest:
		// Reuses the feedback page (Pulse): "Missing content", pre-filled.
		o.st.Pulse = layout.PulseUI{Cat: 3, Text: "Resource for " + o.b.GameName + ": "}
		o.pulseFrom = o.st
		o.openTextPage(layout.PageFeedback)
	case layout.ActDepth:
		if h.Index >= 0 && h.Index < len(layout.Depths) {
			d := layout.Depths[h.Index].ID
			o.st.Depth, o.st.Expanded = d, map[int]bool{}
			if o.CB.SetDepth != nil {
				o.CB.SetDepth(d)
			}
			o.relayout()
		}
	case layout.ActPulse:
		if o.st.Page == layout.PageFeedback {
			o.closeSearch() // the button toggles the page
			o.relayout()
			break
		}
		o.st.Pulse.Sent, o.st.Pulse.Status = "", ""
		o.pulseFrom = o.st // where the player was (diagnostics "section")
		o.openTextPage(layout.PageFeedback)
	case layout.ActPulseCat:
		o.st.Pulse.Cat, o.st.Pulse.Status = h.Index, ""
		o.pulsePreview()
		o.relayout()
	case layout.ActPulseText:
		o.openTextPage(layout.PageFeedback) // takes the keyboard
	case layout.ActPulseDiag:
		o.st.Pulse.Diag = !o.st.Pulse.Diag
		o.pulsePreview()
		o.relayout()
	case layout.ActPulseSend:
		o.pulseSend()
	case layout.ActPulseMail:
		if o.CB.FeedbackMail != nil {
			subj := "AFKed feedback"
			if c := o.pulseCategory(); c != "" {
				subj += ": " + string(c)
			}
			o.CB.FeedbackMail(subj, o.st.Pulse.Text)
		}
	case layout.ActRequestGame:
		if o.CB.FeedbackMail != nil && h.URL != "" {
			o.CB.FeedbackMail("Request a game: "+h.URL, "Please add "+h.URL+" to AFKed.")
		}
	case layout.ActSize:
		if h.Index >= 0 && h.Index < len(layout.OverlaySizes) && o.CB.SetWidth != nil {
			o.CB.SetWidth(layout.OverlaySizes[h.Index].Width)
		}
		o.st.Scroll = 0
		o.relayout() // the menu stays open so the player sees the new size
	case layout.ActMinimize:
		// Index 0: the header's minimize button; 1: the pill (restore).
		if h.Index == 0 {
			o.minimize()
			break
		} else if h.Index == 2 {
			// The new-items count: open on Catch Up, at the top, where
			// the new items are marked.
			o.quickRestore()
			o.st.Page, o.st.Reader, o.st.Tab, o.st.Scroll = "", 0, 0, 0
		} else {
			o.restoreFromMini()
		}
		o.st.Hover = layout.HoverKey{}
		o.relayout()
	case layout.ActOpenDiscord:
		if o.CB.OpenDiscord != nil && o.guard.discordOK(time.Now()) {
			// (Discord's own window decides open vs minimize; AFKed never
			// takes the keyboard, so Discord stays in front when it was.)
			if o.st.DiscordUp && !o.st.Minimized {
				// About to minimize Discord: AFKed back on top first, so the
				// window stack doesn't reshuffle through it (the "flash").
				o.st.DiscordUp = false
				winapi.SetWindowPos(o.hwnd, winapi.HWND_TOPMOST, 0, 0, 0, 0, winapi.SWP_NOMOVE|winapi.SWP_NOSIZE|winapi.SWP_NOACTIVATE)
			}
			o.CB.OpenDiscord()
			o.watchDiscord()
		}
	case layout.ActSettingsAdvanced:
		o.st.SettingsAdvanced = !o.st.SettingsAdvanced
		o.relayout()
	case layout.ActTabScroll:
		o.st.TabFirst, o.st.TabFirstSet, o.st.TabFirstFor = h.Index, true, o.st.Tab
		o.relayout()
	case layout.ActResize:
		// Handled on mouse down (drag); a plain click does nothing.
	case layout.ActLock:
		o.unlocked = !o.unlocked
		o.st.Unlocked = o.unlocked
		o.relayout()
	case layout.ActSearch:
		// The header's search icon (0) or the box's × (2) closes search
		// when it's open (founder, 2026-12-11: "I have to click AFKed logo
		// to get out of search").
		if o.st.Page == layout.PageSearch && h.Index != 1 {
			o.st.Query = ""
			o.closeSearch()
			o.relayout()
			break
		}
		if o.st.Page == layout.PageFix || o.st.Page == layout.PageResources || o.st.Page == layout.PageDiscover {
			o.st.SearchFocus = true // the box on "Which game is this?"
			o.relayout()
			break
		}
		o.openSearch()
	case layout.ActFix:
		o.st.Query = o.b.GameName
		o.openTextPage(layout.PageFix)
		if o.CB.FixSearch != nil {
			o.CB.FixSearch(o.b.GameKey, o.st.Query) // suggestions for the detected name
		}
	case layout.ActFixPick:
		if h.Index >= 0 && h.Index < len(o.b.Fix.Results) && o.CB.FixGame != nil {
			pick, key := o.b.Fix.Results[h.Index], o.b.GameKey
			o.closeSearch()
			o.st.Query = ""
			o.relayout()
			o.CB.FixGame(key, pick)
		}
	case layout.ActSuggest:
		o.st.Query, o.st.Scroll = h.URL, 0
		o.relayout()
	case layout.ActRefresh:
		refresh := o.CB.Refresh != nil && !o.loading && o.b.GameKey != ""
		if h.Index == 1 && o.st.Minimized {
			o.quickRestore()
			break
		}
		o.drawerTo = 0 // from the menu's logo: the menu closes
		if h.Index == 1 && o.b.GameKey != "" && refresh {
			// The logo (or the minimized icon's refresh): opened in full,
			// straight on the loading screen (never the old briefing
			// first), then Catch Up when the check is done.
			o.st.Minimized = false
			o.closeSearch()
			winapi.KillTimer(o.hwnd, miniID)
			o.freshKnown, o.miniKnown = o.miniKnown, nil // "New while minimized" after loading
			o.st.Tab, o.st.Page = 0, ""                  // lands on Catch Up
			o.beforeLoad = o.b
			o.show(layout.LoadingFor(o.b), false)
		}
		if refresh {
			o.CB.Refresh(o.b.GameKey)
		}
	case layout.ActGame:
		if h.Index >= 0 && h.Index < len(o.b.MyGames) && o.CB.OpenGame != nil {
			o.CB.OpenGame(o.b.MyGames[h.Index].Key)
		}
	case layout.ActDiscoverGame:
		if h.URL != "" && o.CB.OpenGame != nil {
			o.st.Page, o.st.Tab, o.st.Scroll = "", 0, 0
			o.CB.OpenGame(h.URL)
		}
	case layout.ActMute:
		o.st.ShowOff = !o.st.ShowOff
		if o.CB.SetShow != nil {
			o.CB.SetShow(o.b.GameKey, !o.st.ShowOff)
		}
		o.relayout()
	}
}

func wndProc(hwnd, msg, w, l uintptr) (ret uintptr) {
	// A panic while handling one message is reported and that message is
	// passed to Windows' default handler, so the window survives (class 7).
	defer func() {
		if r := recover(); r != nil {
			safe.Report("overlay window message "+fmt.Sprint(msg), r)
			ret = winapi.DefWindowProc(hwnd, uint32(msg), w, l)
		}
	}()
	o := the
	if o == nil || hwnd != o.hwnd {
		return winapi.DefWindowProc(hwnd, uint32(msg), w, l)
	}
	switch uint32(msg) {
	case winapi.WM_GETOBJECT:
		if r, ok := o.acc.HandleGetObject(w, l); ok {
			return r
		}
		return winapi.DefWindowProc(hwnd, uint32(msg), w, l)
	case msgShow, msgUpdate:
		// Every briefing in order: a loading frame followed quickly by its
		// result still plays the animation, then completes.
		o.mu.Lock()
		q := o.queue
		o.queue = nil
		o.mu.Unlock()
		for _, it := range q {
			if it.update && !o.visible {
				continue
			}
			if it.mini {
				o.showMini(it.b)
				continue
			}
			if !it.update {
				// A new briefing (launch, shortcut, tray) opens in full; a
				// background update keeps a minimized icon minimized.
				o.st.Minimized = false
				o.miniLaunch = false
			}
			o.show(it.b, it.update)
		}
		return 0
	case msgLabSrc:
		o.mu.Lock()
		src := o.labSrc
		o.mu.Unlock()
		if s := o.st.Lab; s != nil && src != nil {
			s.Src = src
			o.relayout()
		}
		return 0
	case msgXP:
		o.relayout()
		o.xpFrames()
		return 0
	case msgMinimize:
		if o.visible && !o.st.Minimized && !o.loading && !o.exiting && o.b.GameKey != "" {
			o.minimize()
		}
		return 0
	case msgNotify:
		o.mu.Lock()
		b := o.pendingNotify
		o.pendingNotify = nil
		o.mu.Unlock()
		if b != nil {
			o.notifyClosed(*b)
		}
		return 0
	case msgWantKeys:
		o.keysOnShow = true
		return 0
	case winapi.WM_SHOWWINDOW:
		// Shown from outside AFKed's own show paths (another program's
		// ShowWindow): AFKed thought it was hidden and every header control
		// was dead until a tray reopen (v0.93.1 QA). Every show of AFKed's
		// own sets visible first, so this one is foreign: reopen properly,
		// or hide again when there's nothing to show.
		if w != 0 && !o.visible {
			if o.CB.ShowLast != nil {
				o.keysOnShow = true
				safe.Go("o.CB.ShowLast", func() {
					if !o.CB.ShowLast() {
						o.Hide()
					}
				})
			} else {
				winapi.PostMessage(hwnd, msgHide, 0, 0)
			}
		}
		break
	case msgHotkey:
		// With Time to Play set to minimize (the default), the shortcut
		// switches between the full overlay and the small icon (founder,
		// 2026-12-11); otherwise it opens or closes AFKed as before.
		if o.visible && !o.loading && !o.exiting && o.b.GameKey != "" {
			if o.st.Minimized && layout.IsLoading(o.b) {
				o.quickRestore() // started minimized, still checking: the loading screen
				return 0
			} else if o.st.Minimized {
				o.restoreFromMini()
			} else {
				o.minimize()
			}
			o.relayout()
			return 0
		}
		if o.CB.ToggleLast != nil {
			// Reopened by the shortcut outside a game: take the keyboard.
			// Over a game the game keeps it (a tab click hands it over).
			o.keysOnShow = !o.visible && o.gameWindow() == 0
			safe.Go("o.CB.ToggleLast", func() { o.CB.ToggleLast() })
		}
		return 0
	case msgHide:
		if o.visible && !o.loading && !o.exiting && !winapi.ReduceMotion() && !o.st.Minimized {
			o.quickFade(true) // hides when the fade ends
			return 0
		}
		o.hide()
		return 0
	case msgProgress:
		o.mu.Lock()
		p, key := o.prog, o.progKey
		o.mu.Unlock()
		if o.visible && key == o.b.GameKey {
			o.st.ProgDone, o.st.ProgTotal = p[0], p[1]
			o.relayout()
		}
		return 0
	case winapi.WM_NCHITTEST:
		// Locked, with Ctrl held: drag from anywhere, and it stays locked
		// (founder, 2026-12-10). Windows' own move; the spot is saved.
		if !o.unlocked && o.visible && !o.resizing && winapi.KeyHeld(layout.MoveKeyVK(o.Settings().MoveKey)) {
			return winapi.HTCAPTION
		}
		// The minimized pill: drag it anywhere; a plain click opens AFKed
		// (WM_EXITSIZEMOVE tells the two apart).
		if o.st.Minimized && o.visible && o.st.MiniLand.Tools >= 1 && o.st.Teaser == 0 {
			return winapi.HTCLIENT // landed: the pointer wakes it, a click opens AFKed
		}
		if o.st.Minimized && o.visible {
			r := winapi.WindowRect(hwnd)
			sx := int32(int16(l & 0xFFFF))
			sy := int32(int16((l >> 16) & 0xFFFF))
			if float64(sy-r.Top)/o.scale >= layout.MiniH {
				return winapi.HTCLIENT // the teaser row is a button
			}
			cx, cy := float64(sx-r.Left)/o.scale, float64(sy-r.Top)/o.scale
			if h, ok := o.L.HitTest(cx, cy, 0); ok && h.Action == layout.ActMinimize && h.Index == 2 {
				return winapi.HTCLIENT // the new-items count is a button
			}
			if cx < layout.MiniWidth(o.b, o.st)-layout.MiniButtonsW(o.b, o.st) {
				return winapi.HTCAPTION
			}
			return winapi.HTCLIENT // the refresh button stays a button
		}
		// Unlocked: the header's empty area (or the whole loading screen
		// apart from ×) drags the overlay, using Windows' own window move.
		if o.unlocked && o.visible {
			r := winapi.WindowRect(hwnd)
			x := float64(int32(int16(l&0xFFFF))-r.Left) / o.scale // screen coords can be negative (left monitors)
			y := float64(int32(int16((l>>16)&0xFFFF))-r.Top) / o.scale
			if _, hit := o.L.HitTest(x, y, o.st.Scroll); !hit && y < o.L.ViewY {
				return winapi.HTCAPTION
			}
		}
	case winapi.WM_ENTERSIZEMOVE:
		o.moveStart = winapi.WindowRect(hwnd)
		if o.st.Minimized { // dragging the icon: never lands mid-drag
			o.land.enter(time.Now())
			o.landSync()
		}
		return 0
	case winapi.WM_EXITSIZEMOVE:
		r := winapi.WindowRect(hwnd)
		if o.st.Minimized {
			// The move loop ate the pointer tracking: ask again (a leave
			// arrives at once if the pointer is already off the icon).
			o.land.interact(time.Now())
			winapi.TrackMouseLeave(hwnd)
			winapi.TrackMouseLeaveNC(hwnd)
			o.tracking, o.ncTracking = true, true
			if abs32(r.Left-o.moveStart.Left)+abs32(r.Top-o.moveStart.Top) < 4 {
				// A click, not a drag: open AFKed, like maximize.
				o.quickRestore()
				return 0
			}
			o.miniDX = 0 // the drag decides where it sits now
			// Founder (2026-12-11): moving the minimized icon moves where
			// AFKed opens. The full overlay lines up with the icon: its
			// right edge on the right half of the screen, else its left.
			if o.CB.SavePosition != nil {
				S := o.scale
				fullW := float64(o.Settings().Width) * S
				if ww := float64(o.work.Right-o.work.Left) * 0.62; fullW > ww {
					fullW = ww
				}
				x := float64(r.Left)
				if (r.Left+r.Right)/2 > (o.work.Left+o.work.Right)/2 {
					x = float64(r.Right) - fullW
				}
				o.CB.SavePosition(int((x-float64(o.work.Left))/S), int(float64(r.Top-o.work.Top)/S), true)
			}
			return 0
		}
		if o.CB.SavePosition != nil {
			o.CB.SavePosition(int(float64(r.Left-o.work.Left)/o.scale), int(float64(r.Top-o.work.Top)/o.scale), false)
		}
		return 0
	case winapi.WM_MOUSEACTIVATE:
		return winapi.MA_NOACTIVATE // clicks never steal focus from the game
	case winapi.WM_ERASEBKGND:
		return 1
	case winapi.WM_PAINT:
		o.paint()
		return 0
	case winapi.WM_LBUTTONDOWN:
		o.st.FocusOn = false // a click ends keyboard focus: its tooltip goes too
		o.st.NoTip, o.tipPos = true, winapi.CursorPos()
		if x, y := o.point(l); o.arcadePointer(x, y, "down") {
			return 0
		}
		if x, y := o.point(l); o.visible {
			h, ok := o.L.HitTest(x, y, o.st.Scroll)
			if ok && h.Action == layout.ActResize {
				o.dragOuter = h.Index == 1
				o.startResize()
				return 0
			}
			if o.textMouseDown(h, ok, x, y) {
				return 0
			}
			if s := o.st.Lab; s != nil && o.st.Page == layout.PageBuildLab && s.Field != "" && !(ok && isTextBox(h)) && !(ok && layout.LabKeepsField(h)) {
				// A click anywhere else leaves the field (audit P0-1).
				s.Field, o.st.SearchFocus = "", false
				o.relayout()
			}
			// The scrollbar's thumb or track drags the content (founder,
			// 2026-12-11: "click and drag the scroll bar").
			if o.L.MaxScroll > 0 && x >= o.L.W-14 && y >= o.L.ViewY && y < o.L.ViewY+o.L.ViewH {
				o.sbDrag = true
				o.scrollToBar(y)
				winapi.SetCapture(hwnd)
				return 0
			}
		}
	case winapi.WM_MBUTTONDOWN:
		// Hold the wheel and drag to scroll (founder, 2026-12-11).
		if o.visible && !o.st.Minimized && o.L.MaxScroll > 0 {
			// Smooth autoscroll (founder, 2026-12-11: "super clunky"):
			// the further the pointer is from where the wheel was pressed,
			// the faster the content glides, frame by frame.
			_, y := o.point(l)
			o.mdrag, o.mdragY, o.mdragV = true, y, 0
			winapi.SetCapture(hwnd)
			winapi.SetCursor(winapi.LoadCursor(winapi.IDC_SIZENS))
			winapi.SetTimer(hwnd, scrollID, 16)
		}
		return 0
	case winapi.WM_MBUTTONUP:
		if o.mdrag {
			o.mdrag = false
			winapi.KillTimer(hwnd, scrollID)
			winapi.ReleaseCapture()
			o.relayout()
		}
		return 0
	case winapi.WM_RBUTTONUP:
		if s := o.st.Arcade; s != nil && o.st.Page == layout.PageArcade && s.RightClick() {
			o.relayout()
			return 0
		}
		// Right-click on a spent talent takes a rank back (audit 2026-12-14 P1-1).
		if x, y := o.point(l); o.visible && o.st.Page == layout.PageBuildLab {
			if h, ok := o.L.HitTest(x, y, o.st.Scroll); ok && h.Action == layout.ActLab && strings.HasPrefix(h.URL, "ftal:") {
				o.labCommand("ftalrm:" + strings.TrimPrefix(h.URL, "ftal:"))
				o.relayout()
				return 0
			}
		}
		// Right-click in a text box: Cut, Copy, Paste, Select all (founder,
		// 2026-12-11). An unfocused box is focused first.
		if x, y := o.point(l); o.visible {
			if h, ok := o.L.HitTest(x, y, o.st.Scroll); ok && isTextBox(h) {
				if _, focused := o.editText(); !focused {
					o.activate(h)
				}
				o.textMenu()
				return 0
			}
		}
	case winapi.WM_CAPTURECHANGED:
		o.textDrag = false
		if o.mdrag {
			winapi.KillTimer(hwnd, scrollID)
		}
		o.mdrag = false
		if o.sbDrag {
			o.sbDrag = false
			o.relayout()
		}
		if o.resizing {
			o.endResize()
		}
		return 0
	case winapi.WM_MOUSEMOVE:
		if x, y := o.point(l); o.arcadeCapture {
			o.arcadePointer(x, y, "move")
			return 0
		} else if o.st.Page == layout.PageArcade {
			o.arcadePointer(x, y, "move")
		}
		if o.st.NoTip && winapi.CursorPos() != o.tipPos {
			o.st.NoTip, o.tipPos = false, winapi.CursorPos()
			defer o.relayout()
		}
		if o.textDrag {
			x, y := o.point(l)
			o.textDragTo(x, y)
			return 0
		}
		if o.resizing {
			o.dragResize()
			return 0
		}
		if o.mdrag {
			_, y := o.point(l)
			o.mdragV = layout.AutoScrollSpeed(y - o.mdragY)
			return 0
		}
		if o.sbDrag {
			_, y := o.point(l)
			o.scrollToBar(y)
			return 0
		}
		if !o.tracking {
			winapi.TrackMouseLeave(hwnd)
			o.tracking = true
		}
		o.landEnter()
		o.hover(o.point(l))
		return 0
	case winapi.WM_NCMOUSEMOVE:
		// The small icon's drag area: it counts as being on the icon.
		if o.st.Minimized && o.visible {
			if !o.ncTracking {
				winapi.TrackMouseLeaveNC(hwnd)
				o.ncTracking = true
			}
			o.landEnter()
		}
	case winapi.WM_NCMOUSELEAVE:
		o.ncTracking = false
		o.landLeave()
		return 0
	case winapi.WM_MOUSELEAVE:
		o.tracking = false
		o.landLeave()
		if o.st.Hover != (layout.HoverKey{Index: -1}) {
			o.st.Hover = layout.HoverKey{Index: -1}
			o.relayout()
		}
		return 0
	case winapi.WM_SETCURSOR:
		if o.mdrag {
			winapi.SetCursor(winapi.LoadCursor(winapi.IDC_SIZENS))
			return 1
		}
		if uint32(l&0xFFFF) == winapi.HTCLIENT && (o.resizing || o.st.Hover.Action == layout.ActResize) {
			winapi.SetCursor(winapi.LoadCursor(winapi.IDC_SIZEWE))
			return 1
		}
		if uint32(l&0xFFFF) == winapi.HTCLIENT && o.st.Hover.Action != layout.ActNone {
			winapi.SetCursor(winapi.LoadCursor(winapi.IDC_HAND))
			return 1
		}
	case winapi.WM_LBUTTONUP:
		if x, y := o.point(l); o.arcadePointer(x, y, "up") {
			return 0
		}
		// A drag ends on button-up here, not only when Windows reports the
		// capture change: a drag whose capture never took (or was lost while
		// hidden) left its flag set, and every later click was swallowed
		// while the wheel still scrolled (v0.93 QA, 2026-12-15: "Settings,
		// Menu, Ctrl+K and the search icon all did nothing").
		if o.textDrag || o.textUp {
			// A caret placed, a drag or a double-click in a text box: not a click.
			drag := o.textDrag
			o.textUp, o.textDrag = false, false
			if drag {
				winapi.ReleaseCapture()
			}
			return 0
		}
		if o.sbDrag {
			o.sbDrag = false
			winapi.ReleaseCapture()
			o.relayout()
			return 0
		}
		if o.resizing {
			winapi.ReleaseCapture() // WM_CAPTURECHANGED saves the width
			if o.resizing {
				o.endResize()
			}
			return 0
		}
		o.click(o.point(l))
		return 0
	case winapi.WM_MOUSEWHEEL:
		delta := float64(int16((w >> 16) & 0xFFFF))
		o.st.NoTip, o.tipPos = true, winapi.CursorPos() // scrolling hides the tooltip
		if o.st.XPPanel {
			o.st.XPPanel = false // the popover closes on scroll (P0.6)
		}
		// A glide to the target, not a jump, and no layout rebuild while
		// it moves (founder, 2026-12-15: "scrolling is still super choppy").
		base := o.st.Scroll
		if o.gliding {
			base = o.glideTo
		}
		o.glideTo = layout.Clamp(base-delta/120*layout.WheelStep, 0, o.L.MaxScroll)
		if winapi.ReduceMotion() {
			o.scrolling = true
			o.setScroll(o.glideTo)
			o.scrolling = false
			o.relayout()
			return 0
		}
		if !o.gliding {
			o.gliding, o.scrolling = true, true
			winapi.SetTimer(hwnd, glideID, 8)
		}
		return 0
	case winapi.WM_TIMER:
		if w == arcadeID {
			o.arcadeTick()
			return 0
		}
		if w == compactID || w == veilID {
			if w == compactID {
				winapi.KillTimer(hwnd, compactID) // one-shot; landSync re-arms if needed
			}
			o.landSync()
			return 0
		}
		if w == teaserID {
			winapi.KillTimer(hwnd, teaserID)
			if o.st.Teaser != 0 && o.st.Hover.Action != layout.ActOpen { // not while the pointer is on it
				o.st.Teaser = 0
				o.relayout()
			} else if o.st.Teaser != 0 {
				winapi.SetTimer(hwnd, teaserID, 2000)
			}
			return 0
		}
		if w == sharedID {
			winapi.KillTimer(hwnd, sharedID)
			o.st.Shared = false
			o.relayout()
			return 0
		}
		if w == scrollEndID {
			winapi.KillTimer(hwnd, scrollEndID)
			if !o.gliding && !o.mdrag {
				o.scrolling = false
				o.freeCache() // a few MB, only while scrolling (memory target, B51)
			}
			return 0
		}
		if w == glideID {
			d := o.glideTo - o.st.Scroll
			if glideStops(o.st.Scroll, o.glideTo, o.L.MaxScroll) {
				o.glideTo = layout.Clamp(o.glideTo, 0, o.L.MaxScroll)
				winapi.KillTimer(hwnd, glideID)
				o.setScroll(o.glideTo)
				o.gliding, o.scrolling = false, false
				o.relayout() // hover and floating cards catch up once it stops (drawn directly)
				return 0
			}
			o.setScroll(o.st.Scroll + d*0.3)
			return 0
		}
		if w == scrollID {
			if !o.mdrag {
				winapi.KillTimer(hwnd, scrollID)
			} else if o.mdragV != 0 {
				o.setScroll(o.st.Scroll + o.mdragV*0.016)
			}
			return 0
		}
		if w == miniID {
			// Retired (2026-12-11): the app's automatic refresh (every 30
			// min, only what's due) updates the minimized icon; a second
			// fetch here would read the same sources twice.
			winapi.KillTimer(o.hwnd, miniID)
			return 0
		}
		if w == pulseID {
			winapi.KillTimer(o.hwnd, pulseID)
			if o.visible && o.st.Page == layout.PageFeedback && o.st.Pulse.Sent != "" {
				o.closeSearch()
				o.st.Pulse.Sent = ""
				o.relayout()
			}
			return 0
		}
		if w == animID {
			o.animate()
			return 0
		}
		if w == xpID {
			if !o.xpFrames() {
				winapi.KillTimer(hwnd, xpID)
			}
			return 0
		}
		if w == fireID {
			if !o.fireFrame() {
				winapi.KillTimer(hwnd, fireID)
			}
			return 0
		}
		if w == shareID {
			ms := float64(time.Since(o.shareAt)) / float64(time.Millisecond)
			t := layout.ShareT(ms)
			if ms >= layout.ShareHoldMs+layout.ShareFadeMs {
				winapi.KillTimer(hwnd, shareID)
				t = 0
			} else if t == o.st.ShareT {
				return 0 // holding: nothing to redraw
			}
			o.st.ShareT = t
			o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
			winapi.InvalidateRect(hwnd)
			return 0
		}
		if w == discordID {
			o.discordChecks--
			o.syncDiscordZ()
			// Keep checking while AFKed is behind Discord, so it's back on
			// top the moment the game (or anything else) is in front.
			if o.discordChecks <= 0 && !yieldToDiscord(o.st.Minimized, o.visible, o.st.DiscordUp) {
				winapi.KillTimer(hwnd, discordID)
			}
			return 0
		}
		if o.visible && o.CB.DiscordUp != nil && o.st.HasDiscord {
			// The Discord button lights while Discord is in front.
			if up := o.CB.DiscordUp(); up != o.st.DiscordUp {
				o.st.DiscordUp = up
				o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now()) // repaint only (no flash)
				winapi.InvalidateRect(hwnd)
				if yieldToDiscord(o.st.Minimized, o.visible, up) {
					winapi.SetTimer(hwnd, discordID, 150) // follow it closely while behind it
				}
			}
		}
		if w == timerID && loadWatchdog(o.visible, o.loading, o.fading) {
			winapi.SetTimer(hwnd, animID, 33) // never a frozen loading frame
		}
		if o.visible {
			// Keep above games that create their window after we appear,
			// and follow the game to its monitor. Never activates.
			// An exclusive-fullscreen game owns the display: never fight it
			// for the top (that can make games flicker or minimise).
			if gw := o.gameWindow(); gw != 0 && winapi.ExclusiveFullscreen() {
				if o.CB.Covered != nil {
					o.CB.Covered()
				}
				return 0
			}
			wa := winapi.WorkAreaForWindow(o.gameWindow())
			if wa != o.work {
				o.relayout()
			} else {
				winapi.SetWindowPos(o.hwnd, o.zAfter(), 0, 0, 0, 0,
					winapi.SWP_NOMOVE|winapi.SWP_NOSIZE|winapi.SWP_NOACTIVATE)
			}
		}
		return 0
	case winapi.WM_DPICHANGED:
		if o.visible {
			o.relayout()
		}
		return 0
	case winapi.WM_CHAR:
		labField := ""
		if o.st.Lab != nil {
			labField = o.st.Lab.Field
		}
		target := charNone
		if o.visible {
			target = charTarget(o.st.Page, labField, o.st.SearchFocus, layout.TabHasSearch(o.b, o.st))
		}
		if target == charPulse {
			o.pulseChar(rune(w))
			return 0
		}
		if target == charLab {
			// Typing, Backspace, Ctrl+A/C/X/V in a Build Lab field.
			cur := o.labFieldText()
			// The Import box takes a whole build code or link (audit
			// 2026-12-14 P0-1: a 253-character code was cut to 200 and
			// "damaged"); other fields keep their 200-character limit.
			lim := layout.LabFieldLimit(o.st.Lab.Field)
			t, sel, cp := layout.EditText(cur, o.st.Sel, rune(w), func() string { return winapi.ClipboardText(o.hwnd, lim) }, false, lim)
			if cp != "" {
				winapi.SetClipboardText(o.hwnd, cp)
			}
			if t != cur || sel != o.st.Sel {
				o.setEditText(t, sel)
			}
			return 0
		}
		if o.visible && (textPage(o.st.Page) || layout.TabHasSearch(o.b, o.st)) && o.st.SearchFocus {
			// Typing, Backspace, Ctrl+A/C/X/V (layout.EditText).
			q, sel, cp := layout.EditText(o.st.Query, o.st.Sel, rune(w), func() string { return winapi.ClipboardText(o.hwnd, 200) }, false, 60)
			if cp != "" {
				winapi.SetClipboardText(o.hwnd, cp)
			}
			if q == o.st.Query && sel == o.st.Sel {
				return 0 // copy or a key handled elsewhere: nothing to redraw
			}
			o.st.Query, o.st.Sel = q, sel
			o.st.Scroll = 0
			o.relayout()
			return 0
		}
	case winapi.WM_KEYUP:
		if o.arcadeKey(uint32(w), false) {
			return 0
		}
	case winapi.WM_KILLFOCUS:
		o.arcadePause() // the player clicked away: the run waits
		if !o.st.SearchFocus && !o.recKey {
			o.prevFG = 0 // the player clicked away: nothing to hand back
		}
		if o.st.SearchFocus {
			o.st.SearchFocus = false // the player clicked back into the game
			o.prevFG = 0
			o.relayout()
		}
	case winapi.WM_KEYDOWN, winapi.WM_SYSKEYDOWN:
		if o.recKey {
			o.recordKey(uint32(w))
			return 0
		}
		if msg == winapi.WM_SYSKEYDOWN {
			break
		}
		if o.arcadeKey(uint32(w), true) {
			return 0
		}
		if w == 0x1B && l&(1<<30) != 0 {
			return 0 // a held Esc repeats: one press closes one layer (audit P1-12)
		}
		if s := o.st.Lab; s != nil && o.visible && o.st.Page == layout.PageBuildLab {
			if w == 0x1B && s.EscBack() {
				// Esc blurs the field, closes a picker or a panel; only with
				// nothing open does the next Esc leave Build Lab (audit P0-1).
				o.st.SearchFocus = s.Field != ""
				o.relayout()
				return 0
			}
			if s.Field == "weapon" && s.WeaponKey(uint32(w)) {
				// Enter picks the highlighted weapon suggestion; Up/Down move it
				// (audit 2026-12-14 v0.81.1 P0-2).
				o.st.SearchFocus = s.Field != ""
				o.relayout()
				return 0
			}
			if w == 0x09 && s.Field != "" {
				// Tab moves through the fields in visual order (audit P0-1).
				order := layout.FieldOrder(o.L)
				i := -1
				for k, id := range order {
					if id == s.Field {
						i = k
					}
				}
				step := 1
				if winapi.KeyDown(winapi.VK_SHIFT) {
					step = -1
				}
				if len(order) > 0 {
					s.Field = order[(i+step+len(order))%len(order)]
					o.st.SearchFocus = true
					o.st.Sel = layout.SelectAllOf(s.FieldValue(s.Field))
					o.relayout()
				}
				return 0
			}
		}
		if text, ok := o.editText(); ok {
			// Caret keys in a text box: arrows, Home, End (Shift selects), Delete.
			if t, sel, handled := layout.EditKey(text, o.st.Sel, uint32(w), winapi.KeyDown(winapi.VK_SHIFT)); handled {
				o.setEditText(t, sel)
				return 0
			}
		}
		_, typing := o.editText()
		if cmd := labShortcut(o.st.Page, winapi.KeyDown(winapi.VK_CONTROL), uint32(w), typing); cmd != "" && o.visible {
			o.labCommand(cmd)
			o.relayout()
			return 0
		}
		if o.arrowKey(uint32(w)) {
			return 0
		}
		if w == 'K' && winapi.KeyDown(winapi.VK_CONTROL) && o.visible {
			// Ctrl+K opens search and, pressed again, closes it (QA v0.93.5
			// B111). Closing keeps the keyboard in AFKed: Ctrl+K works again.
			if o.st.Page == layout.PageSearch {
				o.closeSearch()
				o.relayout()
				return 0
			}
			o.openSearch()
			return 0
		}
		if w == 0x0D && o.visible && o.st.Page == "" && o.st.TabFilter == "fav" && o.st.SearchFocus && o.CB.FollowCreator != nil {
			if o.CB.FollowCreator(o.st.Query) {
				o.st.Query, o.st.Sel = "", layout.TextSel{}
				o.relayout()
			}
			return 0
		}
		if w == 0x0D && o.visible && o.st.Page == layout.PageFix && o.st.SearchFocus {
			if o.CB.FixSearch != nil {
				o.CB.FixSearch(o.b.GameKey, o.st.Query) // Enter searches
			}
			return 0
		}
		if w == 0x1B && o.visible && o.st.Page == layout.PageFeedback {
			o.closeSearch() // the draft stays for next time
			o.relayout()
			return 0
		}
		if w == 0x1B && o.visible && o.st.Page == "" && layout.TabHasSearch(o.b, o.st) && o.st.SearchFocus {
			if o.st.Query != "" {
				o.st.Query = ""
			} else {
				o.st.SearchFocus = false
				if o.prevFG != 0 {
					winapi.SetForegroundWindow(o.prevFG) // back to the game
				}
				o.prevFG = 0
			}
			o.relayout()
			return 0
		}
		if w == 0x1B && o.visible && textPage(o.st.Page) {
			if o.st.Query != "" {
				o.st.Query = "" // Escape clears, then closes search
			} else {
				o.closeSearch()
				o.backToGame() // Esc means "back to the game" (B112)
			}
			o.relayout()
			return 0
		}
		// Escape dismisses when the overlay has keyboard focus (it never
		// takes focus by itself; master handoff §02).
		if o.visible && (w == 0x09 || ((w == 0x0D || w == 0x20) && o.st.FocusOn)) && !(textPage(o.st.Page) && o.st.SearchFocus && w != 0x09) {
			// Keyboard navigation (only while AFKed has the keyboard): Tab /
			// Shift+Tab move between controls, Enter or Space activates.
			order := o.L.FocusOrder()
			if len(order) == 0 {
				return 0
			}
			cur := -1
			for i, h := range order {
				if o.st.FocusOn && h.Action == o.st.Focus.Action && h.Index == o.st.Focus.Index {
					cur = i
				}
			}
			if w == 0x09 {
				step := 1
				if winapi.KeyDown(winapi.VK_SHIFT) {
					step = -1
				}
				if cur < 0 && step < 0 {
					cur = len(order) - 1
				} else {
					cur = (cur + step + len(order)) % len(order)
				}
				o.st.FocusOn = true
				o.st.Focus = layout.HoverKey{Action: order[cur].Action, Index: order[cur].Index}
				o.relayout()
			} else if cur >= 0 {
				o.activate(order[cur])
			}
			return 0
		}
		if w == 0x1B && o.visible && o.exiting {
			o.finishExit() // Escape is always immediate
			return 0
		}
		if w == 0x1B && o.visible {
			// Esc is a stack (v0.71 P0.6): one press closes one layer; only
			// with nothing open does it collapse, like Time to Play.
			o.st.NoTip, o.tipPos = true, winapi.CursorPos()
			switch layout.EscStep(o.st, o.drawerTo > 0) {
			case layout.EscSearch:
				o.closeSearch()
			case layout.EscMenu:
				o.st.ProfileOpen, o.st.PinOpen = false, false
				if o.st.Arcade != nil {
					o.st.Arcade.ModeFor = "" // The Tavern's mode picker
				}
			case layout.EscReader:
				o.closeReader()
				return 0
			case layout.EscExpanded:
				o.st.Expanded = map[int]bool{}
			case layout.EscPopover:
				o.st.XPPanel = false
			case layout.EscDrawer:
				o.setDrawer(false)
				return 0
			case layout.EscPage:
				o.st.Page, o.st.Scroll = "", 0
			case layout.EscTab:
				o.st.Tab, o.st.Scroll = 0, 0
			case layout.EscNone:
				return 0 // the briefing's home: Esc does nothing
			case layout.EscCollapse:
				// Nothing open: like "-", the small icon. Never quits (P0.7).
				if o.b.GameKey != "" && !o.loading {
					o.minimize()
				} else if o.CB.Dismiss != nil {
					o.CB.Dismiss()
				}
				return 0
			}
			o.relayout()
			return 0
		}
	case winapi.WM_CLOSE:
		// Alt+F4 or the taskbar's Close window: same as the header X.
		onClose, _ := o.lifecycle()
		o.leave(onClose)
		return 0
	}
	return winapi.DefWindowProc(hwnd, uint32(msg), w, l)
}

// paint draws the layout into an off-screen bitmap and blits it.
func (o *Overlay) paint() {
	var ps winapi.PAINTSTRUCT
	dc := winapi.BeginPaint(o.hwnd, &ps)
	defer winapi.EndPaint(o.hwnd, &ps)
	w, h := o.size[0], o.size[1]
	if w <= 0 || h <= 0 {
		return
	}
	// Only the rows Windows asked for (a logo frame: the logo's own box);
	// everything else is already on screen.
	o.paintTop, o.paintBottom = float64(ps.RcPaint.Top), float64(ps.RcPaint.Bottom)
	if o.fading || ps.RcPaint.Bottom <= ps.RcPaint.Top {
		o.paintTop, o.paintBottom = 0, float64(h)
	}
	defer func() { o.paintTop, o.paintBottom = 0, 0 }()
	o.compose(dc, dc, w, h)
}

// compose draws what the window shows now into dst (the window's DC, or a
// bitmap for the self-test's frame captures): the layout, and during a
// fade the frame it fades from underneath. ref makes the scratch bitmaps.
func (o *Overlay) compose(dst, dc uintptr, w, h int32) {
	mem := winapi.CreateCompatibleDC(dc)
	bmp := winapi.CreateCompatibleBitmap(dc, w, h)
	old := winapi.SelectObject(mem, bmp)
	defer func() {
		winapi.SelectObject(mem, old)
		winapi.DeleteObject(bmp)
		winapi.DeleteDC(mem)
	}()
	o.paintTo(mem, w, h)
	if o.fading {
		// Crossfade: the loading frame underneath, the briefing over it.
		t := float64(time.Since(o.fadeStart)) / float64(o.fadeLength())
		if t > 1 {
			t = 1
		}
		t = t * t * (3 - 2*t) // smoothstep: soft start and finish
		if o.fadeOut {
			t = 1 - t // the briefing fades back into the loading frame
		}
		mem2 := winapi.CreateCompatibleDC(dc)
		bmp2 := winapi.CreateCompatibleBitmap(dc, w, h)
		old2 := winapi.SelectObject(mem2, bmp2)
		cur := o.L
		o.L = o.fadeFrom
		o.paintTo(mem2, w, h)
		o.L = cur
		winapi.AlphaBlend(mem2, w, h, mem, uint8(t*255))
		winapi.BitBlt(dst, 0, 0, w, h, mem2)
		winapi.SelectObject(mem2, old2)
		winapi.DeleteObject(bmp2)
		winapi.DeleteDC(mem2)
		return
	}
	winapi.BitBlt(dst, 0, 0, w, h, mem)
}

// fadeDur: the briefing's gentle fade-in after the loading screen (founder:
// "a slight quick fade in, not a flash"). Eased, and the window keeps its
// size until the fade ends so nothing jumps.
const (
	fadeDur   = 200 * time.Millisecond // QA v0.95.2-RC5: no loading frame lingers over the briefing
	slowCheck = 12.0                   // s: reveal saved intelligence if the check is slow
	minOrbit  = 1.4                    // s: the orbit shows at least this long before completing
)

// animate advances the signature loading animation (orbits while sources
// are checked; collapse, ripple and Update Complete once the briefing is
// ready), then crossfades the briefing in. Completion is driven only by
// real readiness: there is no minimum loading time.
func (o *Overlay) animate() {
	if !o.visible {
		o.exiting = false
		winapi.KillTimer(o.hwnd, animID)
		return
	}
	if o.exiting {
		o.st.ExitT = time.Since(o.exitStart).Seconds()
		// Done, or a stalled timer (fallback): never leave it on screen.
		if layout.ExitDone(o.st) || o.st.ExitT > 1.5 {
			o.finishExit()
			return
		}
		o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
		winapi.InvalidateRect(o.hwnd)
		return
	}
	if o.fading {
		if time.Since(o.fadeStart) >= o.fadeLength() {
			o.fading = false
			if !fadeEndKeepsTimer(o.loading) {
				winapi.KillTimer(o.hwnd, animID)
			}
			if o.fadeOut {
				o.fadeOut = false
				o.hide()
				return
			}
			o.relayout() // now fit the window to the briefing
		}
		winapi.InvalidateRect(o.hwnd)
		return
	}
	if !o.loading && !o.pulseAt.IsZero() {
		t := time.Since(o.pulseAt).Seconds() / 1.2
		if t >= 1 || !o.st.Minimized {
			o.pulseAt, o.st.MiniPulse = time.Time{}, 0
		} else {
			o.st.MiniPulse = math.Max(t, 0.001)
		}
		o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
		winapi.InvalidateRect(o.hwnd)
		if !o.pulseAt.IsZero() {
			return
		}
	}
	if !o.loading {
		// Drawer slide (180 ms, by the clock).
		if o.st.DrawerT != o.drawerTo {
			t, done := drawerSlide(o.drawerFrom, o.drawerTo, time.Since(o.drawerAt))
			o.st.DrawerT = t
			if done {
				o.drawerBase = nil
				o.dframe.free()
				o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
				winapi.SetTimer(o.hwnd, scrollEndID, 1500) // frees the content cache
			} else {
				if o.drawerBase == nil {
					st0 := o.st
					st0.DrawerT = 0
					base := layout.Build(o.b, st0, o.m, o.lastW, o.lastMaxH, time.Now())
					o.drawerBase = &base
				}
				o.L = layout.WithDrawer(*o.drawerBase, o.b, o.st, o.m)
			}
			winapi.InvalidateRect(o.hwnd)
			return
		}
		winapi.KillTimer(o.hwnd, animID)
		return
	}
	o.st.AnimT = time.Since(o.loadShownAt).Seconds()
	// A slow check never blocks what AFKed already has: after 12 s the
	// saved briefing is revealed (the game's name, no "Update Complete"),
	// and the check's result updates it in place when it arrives.
	// The loading screen Refresh drew itself has the briefing from before
	// it to fall back on (founder, 2026-12-15: stuck on the loading screen
	// after Refresh when no answer came).
	if o.readyPending == nil && o.st.AnimT > slowCheck && !(o.b.Animate && len(o.b.Stories) > 0) && len(o.beforeLoad.Stories) > 0 {
		saved := o.beforeLoad
		saved.Note, saved.NoteKind = "Couldn't refresh right now: showing what AFKed already had", "failed"
		o.beforeLoad = briefing.Briefing{}
		saved.Animate = false
		o.readyPending = &saved
		o.readyAt = time.Now().Add(-time.Duration(layout.TransitionStart * float64(time.Second)))
		o.st.TransitionTo = briefing.ShortName(saved.GameName)
	}
	if o.readyPending == nil && o.st.AnimT > slowCheck && o.b.Animate && len(o.b.Stories) > 0 {
		saved := o.b
		saved.Animate = false
		o.readyPending = &saved
		o.readyAt = time.Now().Add(-time.Duration(layout.TransitionStart * float64(time.Second)))
		o.st.TransitionTo = briefing.ShortName(saved.GameName)
	}
	// The orbit is always seen for a moment before completing (founder:
	// launch and refresh show the animation), even when the answer is instant.
	o.st.Ready = o.readyPending != nil && (o.st.AnimT >= minOrbit || o.st.ReduceMotion || o.st.TransitionTo != "" || o.quickLoad)
	if o.st.Ready {
		if o.st.AnimT >= minOrbit && o.readyAt.Before(o.loadShownAt.Add(time.Duration(minOrbit*float64(time.Second)))) && o.st.TransitionTo == "" && !o.quickLoad {
			// ready before the minimum orbit: completion starts now
			o.readyAt = o.loadShownAt.Add(time.Duration(minOrbit * float64(time.Second)))
		}
		o.st.ReadyT = time.Since(o.readyAt).Seconds()
	}
	if o.st.Ready && layout.LoadingDone(o.st) {
		// The briefing fades in on an empty panel, never over the loading
		// screen's logo, text and bar (QA v0.95.2-RC4..RC6).
		o.fadeFrom = layout.EmptyPanel(o.L)
		if o.oldFadeForTest {
			o.fadeFrom = o.L // the self-test's control run: RC6's fade, to show its check catches it
		}
		o.loading = false
		o.b = *o.readyPending
		o.readyPending = nil
		wasMin, seen := o.st.Minimized, o.st.MiniSeen
		o.st = layout.UIState{Expanded: map[int]bool{}, Tab: o.restoreTab}
		o.st.Fresh, o.freshKnown = layout.FreshSince(o.b, o.freshKnown), nil
		if wasMin { // minimized during the check: stay small, light up
			o.st.Minimized, o.st.MiniSeen = true, seen
			o.rememberStories()
			o.relayout()
			return
		}
		o.fading, o.fadeStart, o.fadeLen, o.fadeOut = true, time.Now(), fadeDur, false
		o.relayout()
		return
	}
	// A frame: same window, new drawing (no repositioning work).
	o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
	winapi.InvalidateRect(o.hwnd)
}

// paintTo draws the current layout into a memory DC of size w×h.
func (o *Overlay) paintTo(mem uintptr, w, h int32) {
	// Text backgrounds transparent before anything is drawn: WM_PAINT gives
	// a fresh DC each time, and a fresh DC's text background is opaque
	// white (QA v0.94.9-RC1: a white box behind every drawer label mid-slide,
	// because the cached slide frame returned before this line ran).
	winapi.SetBkTransparent(mem)
	if o.paintDrawerFrame(mem, w, h) {
		return
	}
	g := winapi.NewGraphics(mem)
	if g == nil {
		return
	}
	defer g.Close()
	S := o.scale
	T := layout.Theme

	for _, op := range o.L.Panel {
		// The panel's own fill, so light mode's background is light too
		// (founder, 2026-12-10: "light mode not working - still showing
		// dark background": this used the dark theme colour directly).
		bg := uint32(op.Fill)
		if op.Fill == 0 {
			bg = uint32(T.PanelBg)
		}
		if o.dwmRound {
			g.FillRect(0, 0, float64(w), float64(h), bg) // DWM draws corners + border
		} else {
			g.FillRect(0, 0, float64(w), float64(h), bg)
			g.FillRoundRect(0.5, 0.5, op.W*S-1, op.H*S-1, op.Radius*S, uint32(op.Fill), uint32(op.Border), true)
		}
	}
	o.drawOps(mem, g, o.L.Header, 0)

	vy, vh := int32(o.L.ViewY*S), int32(math.Ceil(o.L.ViewH*S))
	saved := winapi.SaveDC(mem)
	winapi.IntersectClipRect(mem, 0, vy, w, vy+vh)
	g.Clip(0, vy, w, vh)
	// Smooth scrolling (founder, 2026-12-15: "choppy on pages with lots of
	// text like WoW Forever Catch Up"): the page's content is drawn once
	// into a cached bitmap a few screens tall, and a scroll frame copies
	// the visible slice. Only hover cards (Float) are drawn live.
	if !o.paintContentCached(mem, g, w, vy, vh) {
		// Off-screen content is skipped, not drawn and clipped.
		pt, pb := o.paintTop, o.paintBottom
		top, bottom := float64(vy), float64(vy+vh)
		if pb > pt {
			top, bottom = math.Max(top, pt), math.Min(bottom, pb)
		}
		o.paintTop, o.paintBottom = top, bottom
		o.drawOps(mem, g, o.L.Content, o.L.ViewY-o.st.Scroll)
		o.paintTop, o.paintBottom = pt, pb
	}
	g.ResetClip()
	winapi.RestoreDC(mem, saved)
	winapi.SetBkTransparent(mem)

	if o.L.BarH > 0 {
		bar := uint32(0x3A3550)
		if o.L.Light {
			bar = 0xB4B4C4
		}
		g.FillRoundRect(o.L.ScrollbarX*S, o.L.ScrollbarY*S, 3*S, o.L.BarH*S, 1.5*S, bar, 0, false)
		g.Flush()
	}
	o.drawOps(mem, g, o.L.Footer, 0)
	o.drawOps(mem, g, o.L.Top, 0) // navigation drawer
}

// RenderPNG paints a briefing off-screen with the real Windows renderer
// (GDI+ shapes, ClearType text) and returns the pixels. Used by --selftest
// to produce a true Windows screenshot without needing a visible window.
func (o *Overlay) RenderImage(b briefing.Briefing, st layout.UIState, width, maxH, scale float64) (*image.RGBA, layout.Layout) {
	if o.m == nil {
		winapi.GdiplusInit()
		o.m = newMeasurer()
	}
	o.scale = scale
	o.m.scale = scale
	if st.Expanded == nil {
		st.Expanded = map[int]bool{}
	}
	o.b, o.st = b, st
	o.L = layout.Build(b, st, o.m, width, maxH, time.Now())
	w := int32(math.Ceil(o.L.W * scale))
	h := int32(math.Ceil(o.L.H * scale))
	o.size = [2]int32{w, h}
	screen := winapi.GetDC(0)
	defer winapi.ReleaseDC(0, screen)
	mem := winapi.CreateCompatibleDC(screen)
	bmp := winapi.CreateCompatibleBitmap(screen, w, h)
	old := winapi.SelectObject(mem, bmp)
	o.paintTo(mem, w, h)
	winapi.SelectObject(mem, old)
	bgra := winapi.BitmapPixels(mem, bmp, w, h)
	winapi.DeleteObject(bmp)
	winapi.DeleteDC(mem)
	img := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	for i := 0; i+3 < len(bgra) && i+3 < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bgra[i+2], bgra[i+1], bgra[i], 255
	}
	return img, o.L
}

func (o *Overlay) drawOps(dc uintptr, g *winapi.Graphics, ops []layout.Op, dy float64) {
	S := o.scale
	partial := o.paintBottom > o.paintTop
	for _, op := range ops {
		if partial {
			// Outside the rows being repainted: skip (paths and strokes
			// are few and their extent isn't known here, so always drawn).
			top, hh := (op.Y+dy)*S, 0.0
			switch op.Kind {
			case layout.OpRoundRect, layout.OpLine, layout.OpImage, layout.OpCheck:
				hh = math.Max(op.H, 1) * S
			case layout.OpText:
				hh = math.Max(op.Font.Line, op.Font.Size*1.4) * S
			}
			if hh > 0 && (top+hh < o.paintTop-2 || top > o.paintBottom+2) {
				continue
			}
		}
		switch op.Kind {
		case layout.OpRoundRect:
			fill := uint32(op.Fill) & 0xFFFFFF
			if op.Alpha > 0 && op.Alpha < 1 {
				fill |= uint32(op.Alpha*255) << 24
			}
			g.FillRoundRect(op.X*S, (op.Y+dy)*S, op.W*S, op.H*S, op.Radius*S, fill, uint32(op.Border), op.HasBorder)
			g.Flush()
		case layout.OpLine:
			g.FillRect(op.X*S, (op.Y+dy)*S, op.W*S, math.Max(1, op.H*S), uint32(op.Fill))
			g.Flush()
		case layout.OpPath:
			fill := uint32(op.Fill) & 0xFFFFFF
			if op.Alpha > 0 && op.Alpha < 1 { // logo themes: snow, glows, fog
				fill |= uint32(op.Alpha*255) << 24
			}
			g.FillPath(fill, op.X*S, (op.Y+dy)*S, op.W*S, pathCmds(op.Text))
			g.Flush()
		case layout.OpImage:
			if px, ok := o.pixels(op.Text); ok {
				x, y, w, h := op.X*S, (op.Y+dy)*S, op.W*S, op.H*S
				if op.Plate {
					p := op.PlatePad * S
					g.FillRoundRect(x-p, y-p, w+2*p, h+2*p, op.Radius*S, uint32(op.Fill)&0xFFFFFF, 0, false)
				}
				if op.Contain && px.w > 0 && px.h > 0 {
					// Fit inside, keep aspect, left-aligned and vertically centred.
					sc := math.Min(w/float64(px.w), h/float64(px.h))
					nw, nh := float64(px.w)*sc, float64(px.h)*sc
					y += (h - nh) / 2
					if op.Center {
						x += (w - nw) / 2
					}
					w, h = nw, nh
				}
				g.DrawImage(px.pix, px.w, px.h, x, y, w, h, op.Radius*S)
				g.Flush()
			}
		case layout.OpStroke:
			pts := make([]float32, len(op.Pts))
			for i := range op.Pts {
				v := op.Pts[i] + op.X // points are offset by the op's X/Y, so strokes move with their card
				if i%2 == 1 {
					v = op.Pts[i] + op.Y + dy
				}
				pts[i] = float32(v * S)
			}
			c := uint32(op.Color) & 0xFFFFFF
			if op.Alpha > 0 && op.Alpha < 1 {
				c |= uint32(op.Alpha*255) << 24
			}
			g.Lines(c, op.W*S, pts)
			g.Flush()
		case layout.OpCheck:
			x, y, w, h := op.X*S, (op.Y+dy)*S, op.W*S, op.H*S
			g.Polyline(uint32(op.Color), 2*S, [2]float64{x, y + h*0.55}, [2]float64{x + w*0.38, y + h}, [2]float64{x + w, y})
			g.Flush()
		case layout.OpText:
			f := o.m.font(op.Font)
			old := winapi.SelectObject(dc, f)
			winapi.SetCharExtra(dc, int32(math.Round(op.Font.Tracking*S)))
			winapi.SetTextColor(dc, bgr(op.Color))
			winapi.TextOut(dc, int32(math.Round(op.X*S)), int32(math.Round((op.Y+dy)*S)), op.Text)
			winapi.SelectObject(dc, old)
		}
	}
	winapi.SetCharExtra(dc, 0)
}

type bgraImg struct {
	pix  []byte
	w, h int
}

// pixels converts a cached image to premultiplied BGRA once (UI thread).
func (o *Overlay) pixels(url string) (bgraImg, bool) {
	if px, ok := o.bgra[url]; ok {
		return px, true
	}
	if o.Images == nil {
		return bgraImg{}, false
	}
	img, ok := o.Images.Get(url)
	if !ok {
		return bgraImg{}, false
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := make([]byte, w*h*4)
	for i := 0; i+3 < len(img.Pix) && i+3 < len(out); i += 4 {
		r, g, b, a := uint32(img.Pix[i]), uint32(img.Pix[i+1]), uint32(img.Pix[i+2]), uint32(img.Pix[i+3])
		out[i], out[i+1], out[i+2], out[i+3] = byte(b*a/255), byte(g*a/255), byte(r*a/255), byte(a)
	}
	if o.bgra == nil || len(o.bgra) > 64 || o.bgraB+len(out) > 24<<20 {
		o.bgra, o.bgraB = map[string]bgraImg{}, 0
	}
	px := bgraImg{out, w, h}
	o.bgra[url] = px
	o.bgraB += len(out)
	return px, true
}

var pathCache = map[string][]winapi.PathCmd{}

// pathCmds parses (once) the generated wordmark outlines for GDI+.
func pathCmds(d string) []winapi.PathCmd {
	if c, ok := pathCache[d]; ok {
		return c
	}
	if len(pathCache) > 1024 {
		// Animated logos (AFKed Inferno's flames) make new outlines every
		// frame: a bounded cache, or memory grows for as long as they run.
		pathCache = map[string][]winapi.PathCmd{}
	}
	segs := layout.ParsePath(d)
	out := make([]winapi.PathCmd, len(segs))
	for i, s := range segs {
		out[i] = winapi.PathCmd{Cmd: s.Cmd, Pts: s.Pts}
	}
	pathCache[d] = out
	return out
}

// measurer measures text with the real Windows font at the current scale
// and reports logical pixels, so wrapping matches what is painted.
type measurer struct {
	dc    uintptr
	scale float64
	fonts map[[2]int32]uintptr
}

func newMeasurer() *measurer {
	return &measurer{dc: winapi.CreateCompatibleDC(0), scale: 1, fonts: map[[2]int32]uintptr{}}
}

func (m *measurer) font(f layout.Font) uintptr {
	px := int32(math.Round(f.Size * m.scale))
	k := [2]int32{px, int32(f.Weight)}
	if h, ok := m.fonts[k]; ok {
		return h
	}
	// A bounded set: sizes that change frame by frame (animations, zoom)
	// made a new GDI font each time, never deleted (B136: a native crash
	// after ~10 games, when Windows runs out of GDI objects). Fonts are
	// selected only for one call and put back, so none is in use here.
	if len(m.fonts) >= 48 {
		for kk, hh := range m.fonts {
			winapi.DeleteObject(hh)
			delete(m.fonts, kk)
		}
	}
	h := winapi.CreateFont(layout.Theme.Font, px, f.Weight)
	m.fonts[k] = h
	return h
}

// Width implements layout.Measurer.
func (m *measurer) Width(s string, f layout.Font) float64 {
	old := winapi.SelectObject(m.dc, m.font(f))
	winapi.SetCharExtra(m.dc, int32(math.Round(f.Tracking*m.scale)))
	w := winapi.TextWidth(m.dc, s)
	winapi.SetCharExtra(m.dc, 0)
	winapi.SelectObject(m.dc, old)
	return float64(w) / m.scale
}

// spoken is what screen readers hear: the window name and a short read-out
// of the briefing (headline, subtitle, first stories). Kept to plain text.
func spoken(b briefing.Briefing) (name, text string) {
	name = "AFKed briefing: " + b.GameName
	parts := []string{}
	for _, p := range []string{b.Headline, b.Subtitle} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	n := 0
	for _, st := range b.Stories {
		if st.Item.Title == "" {
			continue
		}
		parts = append(parts, st.Item.Title)
		if n++; n == 5 {
			break
		}
	}
	parts = append(parts, "Alt+Shift+A closes it or brings it back.")
	return name, strings.Join(parts, ". ")
}

// pulseChar types into the feedback box (Enter adds a line; Ctrl+V pastes).
func (o *Overlay) pulseChar(r rune) {
	p := &o.st.Pulse
	if p.Sent != "" {
		return
	}
	if r == 27 || r == 11 { // Esc, Ctrl+K: handled as keys
		return
	}
	txt, sel, cp := layout.EditText(p.Text, o.st.Sel, r, func() string { return winapi.ClipboardText(o.hwnd, pulse.MaxTextRunes) }, true, pulse.MaxTextRunes)
	if cp != "" {
		winapi.SetClipboardText(o.hwnd, cp)
	}
	o.st.Sel = sel
	if txt == p.Text {
		o.relayout() // selection shown or cleared
		return
	}
	p.Text, p.Status = txt, ""
	o.pulsePreview()
	o.relayout()
}

func (o *Overlay) pulseCategory() pulse.Category {
	if i := o.st.Pulse.Cat - 1; i >= 0 && i < len(pulse.Categories) {
		return pulse.Categories[i].ID
	}
	return ""
}

func (o *Overlay) pulseDiag() *pulse.Diagnostics {
	if !o.st.Pulse.Diag {
		return nil
	}
	m := winapi.MonitorRectForWindow(o.gameWindow())
	return pulseDiagnostics(o.b, o.pulseFrom, int(m.Right-m.Left), int(m.Bottom-m.Top), float64(winapi.DPI(o.hwnd))/96)
}

// pulsePreview refreshes the "exactly what will be sent" preview.
func (o *Overlay) pulsePreview() {
	o.st.Pulse.Preview = ""
	if o.st.Pulse.Diag && o.CB.PulsePreview != nil {
		o.st.Pulse.Preview = o.CB.PulsePreview(o.pulseCategory(), o.st.Pulse.Text, o.pulseDiag())
	}
}

func (o *Overlay) pulseSend() {
	p := &o.st.Pulse
	if o.CB.PulseSend == nil || p.Sent != "" {
		return
	}
	confirm, note, err := o.CB.PulseSend(o.pulseCategory(), p.Text, o.pulseDiag())
	if err != nil {
		p.Status = err.Error()
		o.relayout()
		return
	}
	*p = layout.PulseUI{Sent: confirm, SentNote: note}
	o.st.SearchFocus = false
	o.st.Sel = layout.TextSel{}
	if o.prevFG != 0 && winapi.ForegroundWindow() == o.hwnd {
		winapi.SetForegroundWindow(o.prevFG) // back to the game while the thanks shows
	}
	o.prevFG = 0
	winapi.SetTimer(o.hwnd, pulseID, 2600)
	o.relayout()
}

// startResize: the inner edge was pressed. The opposite edge stays fixed
// (or the centre, for a centred overlay) while the mouse moves.
func (o *Overlay) startResize() {
	r := winapi.WindowRect(o.hwnd)
	set := o.Settings()
	switch {
	case set.Corner == "center" && !set.Moved:
		o.dragAnchor = (r.Left + r.Right) / 2
	case (o.st.ResizeEdge == "right") != o.dragOuter: // dragging the right edge
		o.dragAnchor = r.Left
	default:
		o.dragAnchor = r.Right
	}
	o.resizing, o.dragW = true, o.lastW
	o.st.ResizeOuter = o.dragOuter
	winapi.SetCapture(o.hwnd)
	o.relayout()
}

func (o *Overlay) dragResize() {
	p := winapi.CursorPos()
	set := o.Settings()
	var px float64
	switch {
	case set.Corner == "center" && !set.Moved:
		px = 2 * math.Abs(float64(o.dragAnchor-p.X))
	case (o.st.ResizeEdge == "right") != o.dragOuter:
		px = float64(p.X - o.dragAnchor)
	default:
		px = float64(o.dragAnchor - p.X)
	}
	w := math.Max(layout.MinOverlayWidth, math.Round(px/o.scale))
	if ww := float64(o.work.Right-o.work.Left) / o.scale * 0.62; w > ww && ww >= 320 {
		w = ww
	}
	if w != o.dragW {
		o.dragW = w
		o.relayout()
	}
}

// endResize: save the dragged width (in Settings, so it survives restarts
// and the tray's Size menu matches).
func (o *Overlay) endResize() {
	w := int(o.dragW)
	if o.dragOuter && o.CB.SavePosition != nil {
		// The outer edge moved the window: keep it where it now sits.
		r := winapi.WindowRect(o.hwnd)
		o.CB.SavePosition(int(float64(r.Left-o.work.Left)/o.scale), int(float64(r.Top-o.work.Top)/o.scale), false)
	}
	o.dragOuter, o.st.ResizeOuter = false, false
	o.resizing = false
	if o.CB.SetWidth != nil && w > 0 {
		o.CB.SetWidth(w)
	}
	o.dragW = 0
	o.relayout()
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// quickFade: the shortcut's short crossfade with the loading frame, in
// (frame → briefing) or out (briefing → frame, then hidden).
const quickFadeIn, quickFadeOut = 220 * time.Millisecond, 180 * time.Millisecond

func (o *Overlay) quickFade(out bool) {
	if o.loading || o.exiting {
		return // the loading screen owns the animation
	}
	lb := o.b
	lb.State = briefing.StateLoading
	frame := layout.Build(lb, layout.UIState{AnimT: 0.35, ReduceMotion: false}, o.m, o.lastW, o.lastMaxH, time.Now())
	frame.H = o.L.H // same size: nothing jumps
	o.fadeFrom = frame
	o.fading, o.fadeStart, o.fadeOut = true, time.Now(), out
	o.fadeLen = quickFadeIn
	if out {
		o.fadeLen = quickFadeOut
	}
	winapi.SetTimer(o.hwnd, animID, 16)
}

func (o *Overlay) fadeLength() time.Duration {
	if o.fadeLen > 0 {
		return o.fadeLen
	}
	return fadeDur
}

// RecordHotkey starts recording a custom shortcut (Settings › Shortcut ›
// Custom): AFKed takes the keyboard until a usable combination or Esc.
func (o *Overlay) RecordHotkey() {
	o.recKey, o.recMsg = true, "Press the keys you want, like Ctrl+Alt+F9. Esc cancels."
	if o.CB.PauseHotkey != nil {
		o.CB.PauseHotkey(true)
	}
	if fg := winapi.ForegroundWindow(); fg != o.hwnd {
		o.prevFG = fg
		winapi.SetForegroundWindow(o.hwnd)
	}
	o.relayout()
}

// HotkeyPrompt is the Shortcut row's live note while recording ("" if not).
func (o *Overlay) HotkeyPrompt() string {
	if !o.recKey {
		return ""
	}
	return o.recMsg
}

func (o *Overlay) recordKey(vk uint32) {
	switch vk {
	case winapi.VK_SHIFT, winapi.VK_CONTROL, winapi.VK_MENU, winapi.VK_LWIN, winapi.VK_RWIN, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5:
		return // a modifier on its own: wait for the key
	case winapi.VK_ESCAPE:
		o.stopRecording()
		o.relayout()
		return
	}
	var mods uint32
	for _, m := range []struct {
		vk   int
		flag uint32
	}{{winapi.VK_CONTROL, hotkey.Ctrl}, {winapi.VK_MENU, hotkey.Alt}, {winapi.VK_SHIFT, hotkey.Shift}, {winapi.VK_LWIN, hotkey.Win}, {winapi.VK_RWIN, hotkey.Win}} {
		if winapi.KeyDown(m.vk) {
			mods |= m.flag
		}
	}
	if err := hotkey.Valid(mods, vk); err != nil {
		o.recMsg = "Can't use that: " + err.Error() + ". Try another, or Esc."
		o.relayout()
		return
	}
	id := hotkey.Format(mods, vk)
	o.recKey = false // SetHotkey registers the new one, no unpause needed
	if o.CB.SetHotkey != nil {
		o.CB.SetHotkey(id)
	}
	o.stopRecording()
	o.relayout()
}

func (o *Overlay) stopRecording() {
	if o.recKey {
		o.recKey = false
		if o.CB.PauseHotkey != nil {
			o.CB.PauseHotkey(false)
		}
	}
	if o.prevFG != 0 && !textPage(o.st.Page) && winapi.ForegroundWindow() == o.hwnd {
		winapi.SetForegroundWindow(o.prevFG)
		o.prevFG = 0
	}
}

func storyKey(st briefing.Story) string { return st.URL + "|" + st.Title }

// rememberStories notes what was on screen when AFKed was minimized.
func (o *Overlay) rememberStories() {
	o.miniKnown = map[string]bool{}
	for _, st := range o.b.Stories {
		o.miniKnown[storyKey(st)] = true
	}
}

// restoreFromMini opens AFKed from the icon, with what arrived meanwhile
// at the top of Catch Up.
func (o *Overlay) restoreFromMini() {
	if o.st.Minimized {
		o.activity("restore")
	}
	o.guard.flipped(time.Now())
	o.pulseAt, o.st.MiniPulse = time.Time{}, 0
	winapi.KillTimer(o.hwnd, miniID)
	winapi.KillTimer(o.hwnd, compactID)
	winapi.KillTimer(o.hwnd, veilID)
	o.land = lander{}
	o.st.MiniLand = layout.MiniLand{}
	// Back exactly where the player was (reopenState).
	o.st = reopenState(o.st, o.miniScroll, layout.FreshSince(o.b, o.miniKnown))
	o.miniKnown = nil
}

// minimize shrinks AFKed to the small icon (header button, Time to Play).
// The icon shifts sideways so its open button lands under the pointer
// (founder, 2026-12-11: "it should be hovering over maximize, not the
// discord button").
func (o *Overlay) minimize() {
	o.activity("minimize")
	o.miniScroll = o.st.Scroll // reopening returns exactly here (founder, 2026-12-11)
	o.closeSearch()
	o.st.Minimized = true
	o.st.MiniSeen = layout.UnreadCount(o.b)
	o.st.Fresh = nil
	o.st.Hover = layout.HoverKey{}
	o.rememberStories()
	// Where "-" sits on the full overlay: the icon's open button lands
	// there, the same for "-", Time to Play, the hotkey and Esc (P0.6).
	o.cacheMinus()
	minusCX, haveMinus := o.minusCX, o.minusCX != 0
	o.guard.flipped(time.Now())
	o.miniDX = 0
	o.st.MiniLand = layout.MiniLand{}
	o.land = newLander(time.Now(), winapi.ReduceMotion())
	o.relayout()
	p := winapi.CursorPos()
	r := winapi.WindowRect(o.hwnd)
	if haveMinus {
		if d := miniShift(minusCX, r.Right, o.scale); d != 0 {
			o.miniDX = d
			o.relayout()
		}
	}
	// Track the pointer from here: on the icon it holds; off it (a leave
	// arrives at once), the six seconds start now.
	winapi.TrackMouseLeave(o.hwnd)
	winapi.TrackMouseLeaveNC(o.hwnd)
	o.tracking, o.ncTracking = true, true
	r = winapi.WindowRect(o.hwnd)
	p = winapi.CursorPos()
	o.land.hovered = p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
	o.landSync()
}

// setScroll moves the content without rebuilding the layout (smooth
// scrolling): only the scrollbar is recomputed.
func (o *Overlay) setScroll(v float64) {
	v = layout.Clamp(v, 0, o.L.MaxScroll)
	if v == o.st.Scroll {
		return
	}
	o.st.Scroll = v
	o.scrolling = true // drags and the glide draw from the content cache
	winapi.SetTimer(o.hwnd, scrollEndID, 1500)
	if o.L.MaxScroll > 0 && o.L.ViewH > 0 {
		o.L.ScrollbarY = o.L.ViewY + (o.L.ViewH-o.L.BarH)*(v/o.L.MaxScroll)
	}
	winapi.InvalidateRect(o.hwnd)
}

// scrollToBar centres the scrollbar thumb on pointer y (DIPs).
func (o *Overlay) scrollToBar(y float64) {
	o.setScroll(layout.ScrollForBar(y, o.L.ViewY, o.L.ViewH, o.L.BarH, o.L.MaxScroll))
}

// quickRestore opens AFKed from the small icon at once, with a short fade,
// and checks for news underneath, updating in place (founder, 2026-12-11:
// "it doesn't need to go through the full refresh screen").
func (o *Overlay) quickRestore() {
	if layout.IsLoading(o.b) {
		// Started minimized and still checking: open onto the loading
		// screen, which completes into the briefing as usual.
		o.restoreFromMini()
		o.miniDX = 0
		o.show(o.b, false)
		return
	}
	hasNew := layout.UnreadCount(o.b) > o.st.MiniSeen
	o.restoreFromMini()
	o.miniDX = 0
	o.relayout()
	fade, refresh := restorePlan(o.loading, hasNew)
	if fade && !winapi.ReduceMotion() {
		o.quickFade(false)
	}
	if refresh && o.CB.RefreshInPlace != nil && o.b.GameKey != "" {
		key := o.b.GameKey
		safe.Go("o.CB.RefreshInPlace", func() { o.CB.RefreshInPlace(key) })
	}
}

// Window: the overlay's window handle (for handing focus to another app).
func (o *Overlay) Window() uintptr { return o.hwnd }

// notifyMinimized: a background check brought new stories while AFKed is
// minimized. Those the player's notification choices allow get the pulse,
// the teaser and, for a genuinely new batch, the signature sound (handoff
// 2026-12-11). Nothing else in AFKed makes a sound.
func (o *Overlay) notifyMinimized(b briefing.Briefing) {
	set := o.Settings()
	p := notify.Prefs{Mode: set.NotifyMode, Cats: set.NotifyCats, SoundOff: set.NotifySoundOff}
	favs := map[string]bool{}
	for _, f := range o.st.FavCreators {
		favs[f.Key] = true
	}
	var eligible []int
	var stories []briefing.Story
	for _, i := range layout.FreshSince(b, o.miniKnown) {
		s, ok := b.StoryAt(i)
		if !ok || !p.Allows(notify.CategoryOf(s, favs[briefing.CreatorKey(s.ChannelURL, s.Source)])) {
			continue
		}
		eligible = append(eligible, i)
		stories = append(stories, s)
	}
	logf := func(f string, x ...any) {
		if o.Logf != nil {
			o.Logf(f, x...)
		}
	}
	if len(eligible) == 0 {
		logf("notify: %d new while minimized, none in the categories you chose", len(layout.FreshSince(b, o.miniKnown)))
		return // nothing the player asked to hear about: the count still updates
	}
	// The notification gate (v0.71 P0.8): never over a fullscreen or
	// borderless game, Focus Assist / Do Not Disturb, the player's quiet
	// hours or past the hourly cap. Held back means the count only.
	quiet := winapi.QuietHours()
	pid := winapi.ForegroundFullscreenPID()
	fullscreen := pid != 0 && pid != uint32(os.Getpid())
	allow, why := notify.Decide(fullscreen, quiet, false)
	if o.CB.NotifyGate != nil {
		allow, why = o.CB.NotifyGate(fullscreen, quiet)
	}
	if !allow {
		logf("notify: %d new held back (%s): count only", len(eligible), why)
		return
	}
	if !winapi.ReduceMotion() {
		o.pulseAt = time.Now()
		winapi.SetTimer(o.hwnd, animID, 33)
	}
	if !quiet {
		o.land.notify(time.Now()) // wake now; awake 10 s from the latest one
	}
	o.st.Teaser = eligible[0] + 1 // the newest: a short teaser under the icon (always drawn awake)
	winapi.SetTimer(o.hwnd, teaserID, 7000)
	o.landSync()
	played := false
	if o.CB.NotifyDeliver != nil && o.CB.NotifyDeliver(notify.IDsOf(stories), p, quiet) {
		played = winapi.PlayWave(notify.Sound)
	}
	logf("notify: %d new shown (pulse + teaser); sound %s", len(eligible), map[bool]string{true: "played", false: "not played (off, quiet, already announced, or within 30 s of the last)"}[played])
}

// notifyClosed: AFKed was closed during play and a background check found
// stories. If the player's choices allow any of them, the small icon comes
// up (never taking focus) with the pulse, teaser and sound; otherwise
// nothing appears (handoff 2026-12-11: closed counts as minimized).
func (o *Overlay) notifyClosed(b briefing.Briefing) {
	route := routeClosed(o.visible, o.st.Minimized, o.loading, o.b.GameKey == b.GameKey)
	if route == routeMinimized {
		// Time to Play minimizes, and the app counts that as closed: its
		// finds arrive here. Update the small icon as a minimized one
		// (count, pulse, teaser, sound) instead of dropping them (founder,
		// 2026-12-14: "notification sound doesnt seem to be working when
		// new things come in"; the icon's count went stale too).
		o.show(b, true)
		return
	}
	if route == routeDrop {
		if o.Logf != nil {
			o.Logf("notify: %s update not shown (AFKed open or busy, or another game)", b.GameName)
		}
		return // open (updates in place), or another game
	}
	known := map[string]bool{}
	for _, s := range o.b.Stories {
		known[storyKey(s)] = true
	}
	set := o.Settings()
	p := notify.Prefs{Mode: set.NotifyMode, Cats: set.NotifyCats, SoundOff: set.NotifySoundOff}
	favs := map[string]bool{}
	if o.CB.FavCreators != nil {
		for _, f := range o.CB.FavCreators() {
			favs[f.Key] = true
		}
	}
	any := false
	for _, i := range layout.FreshSince(b, known) {
		if s, ok := b.StoryAt(i); ok && p.Allows(notify.CategoryOf(s, favs[briefing.CreatorKey(s.ChannelURL, s.Source)])) {
			any = true
			break
		}
	}
	if !any {
		return
	}
	prevCount := layout.UnreadCount(o.b)
	o.b = b
	o.st = layout.UIState{Expanded: map[int]bool{}, Minimized: true, MiniSeen: prevCount}
	o.miniKnown = known
	o.visible = true
	o.relayout()
	winapi.ShowWindow(o.hwnd, winapi.SW_SHOWNOACTIVATE)
	o.land = newLander(time.Now(), winapi.ReduceMotion())
	if o.CB.NotifyShown != nil {
		o.CB.NotifyShown(b.GameKey)
	}
	o.notifyMinimized(b)
}

// Soft Landing (approved 09E at 0.4x, founder 2026-12-11). The small icon
// lands to "powered by afked.ai" 6 s after the last interaction (1,625 ms)
// and wakes in 250 ms on the pointer, a drag, a click or an eligible
// notification. Driven by events: one one-shot inactivity timer and one
// frame timer that runs only while it moves. No sound, no focus, no network.

// landSync applies the current state: pose, frames, next landing.
func (o *Overlay) landSync() {
	if !o.st.Minimized || !o.visible || o.Settings().MiniFull {
		winapi.KillTimer(o.hwnd, compactID)
		winapi.KillTimer(o.hwnd, veilID)
		if !o.st.MiniLand.Zero() {
			o.st.MiniLand = layout.MiniLand{}
			o.relayout()
		}
		return
	}
	now := time.Now()
	pose, moving := o.land.step(now)
	if moving {
		winapi.SetTimer(o.hwnd, veilID, 16) // same id: replaces, never stacks
	} else {
		winapi.KillTimer(o.hwnd, veilID)
	}
	if d := o.land.due(); o.land.phase == landExpanded && !d.IsZero() {
		ms := d.Sub(now).Milliseconds()
		if ms < 1 {
			ms = 1
		}
		winapi.SetTimer(o.hwnd, compactID, uint32(ms))
	} else {
		winapi.KillTimer(o.hwnd, compactID)
	}
	if pose == o.st.MiniLand {
		return
	}
	o.st.MiniLand = pose
	o.logoSync() // Soft Landing stops the logo's animation; waking resumes it
	// Same container every frame: rebuild and repaint, no window change.
	o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, now)
	winapi.InvalidateRect(o.hwnd)
}

// landEnter: the pointer is on the small icon.
func (o *Overlay) landEnter() {
	if o.st.Minimized && o.visible && !o.land.hovered {
		o.land.enter(time.Now())
		o.landSync()
	}
}

// landLeave: the pointer left the client or drag part. Still over the
// icon (moved between the two parts) is not leaving.
func (o *Overlay) landLeave() {
	if !o.st.Minimized || !o.visible || !o.land.hovered {
		return
	}
	p, r := winapi.CursorPos(), winapi.WindowRect(o.hwnd)
	if p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom {
		return
	}
	o.land.leave(time.Now())
	o.landSync()
}

// editText: the focused text box's text (feedback, or the search/query
// box), if one has the keyboard.
func (o *Overlay) editText() (string, bool) {
	if !o.visible || !o.st.SearchFocus {
		return "", false
	}
	if o.st.Page == layout.PageBuildLab {
		if o.st.Lab == nil || o.st.Lab.Field == "" {
			return "", false
		}
		return o.labFieldText(), true
	}
	if o.st.Page == layout.PageFeedback {
		if o.st.Pulse.Sent != "" {
			return "", false
		}
		return o.st.Pulse.Text, true
	}
	if textPage(o.st.Page) || layout.TabHasSearch(o.b, o.st) {
		return o.st.Query, true
	}
	return "", false
}

func (o *Overlay) setEditText(t string, sel layout.TextSel) {
	if o.st.Page == layout.PageBuildLab && o.st.Lab != nil {
		o.setLabFieldText(t)
		o.st.Sel = sel
		o.relayout()
		return
	}
	changed := false
	if o.st.Page == layout.PageFeedback {
		changed = o.st.Pulse.Text != t
		o.st.Pulse.Text = t
	} else {
		changed = o.st.Query != t
		o.st.Query = t
	}
	o.st.Sel = sel
	if changed && o.st.Page == layout.PageFeedback {
		o.st.Pulse.Status = ""
		o.pulsePreview()
	}
	o.relayout()
}

// textMouseDown: a button-down on the focused text box places the caret
// and starts a drag selection; a second one within the double-click time
// selects everything (founder, 2026-12-11). Reports whether it was one.
func (o *Overlay) textMouseDown(h layout.Hit, ok bool, x, y float64) bool {
	now := time.Now()
	dbl := now.Sub(o.lastDown) <= winapi.DoubleClickTime() && math.Abs(x-o.lastDownX) < 5 && math.Abs(y-o.lastDownY) < 5
	o.lastDown, o.lastDownX, o.lastDownY = now, x, y
	if !ok || !isTextBox(h) {
		return false
	}
	text, focused := o.editText()
	if !focused || !o.isFocusedBox(h) {
		// Another box (audit P0-1: clicking field B while A had focus
		// moved the caret but kept typing in A): the click focuses B on
		// button-up, caret at the end.
		return false
	}
	n := len([]rune(text))
	if dbl {
		o.st.Sel = layout.SelectAllOf(text)
		o.lastDown = time.Time{} // a third click starts again
		o.textUp = true
		o.relayout()
		return true
	}
	i, okIdx := o.textIndex(x, y)
	if !okIdx {
		return false
	}
	o.st.Sel = layout.SelFrom(n, i, i)
	o.textAnchor, o.textDrag, o.textUp = i, true, true
	winapi.SetCapture(o.hwnd)
	o.relayout()
	return true
}

func (o *Overlay) textIndex(x, y float64) (int, bool) {
	lines, inContent := layout.EditLines(o.L)
	if len(lines) == 0 {
		return 0, false
	}
	if inContent {
		y = y - o.L.ViewY + o.st.Scroll
	}
	return layout.IndexAt(o.m, lines, x, y), true
}

func (o *Overlay) textDragTo(x, y float64) {
	text, ok := o.editText()
	i, okIdx := o.textIndex(x, y)
	if !ok || !okIdx {
		return
	}
	sel := layout.SelFrom(len([]rune(text)), o.textAnchor, i)
	if sel != o.st.Sel {
		o.st.Sel = sel
		o.relayout()
	}
}

// showMini opens a launch as the small icon (Start minimized). Everything
// in the briefing is new to the player, so the count shows with the
// purple ring; opening it shows the full briefing.
func (o *Overlay) showMini(b briefing.Briefing) {
	winapi.KillTimer(o.hwnd, animID)
	winapi.KillTimer(o.hwnd, timerID)
	o.closeSearch()
	o.loading, o.fading, o.fadeOut, o.readyPending, o.exiting = false, false, false, nil, false
	o.b = b
	o.st = layout.UIState{Expanded: map[int]bool{}, ReduceMotion: winapi.ReduceMotion()}
	o.miniLaunch = layout.IsLoading(b)
	o.visible = true
	o.minimize()
	o.st.MiniSeen = 0 // nothing seen yet
	o.relayout()
	winapi.ShowWindow(o.hwnd, winapi.SW_SHOWNOACTIVATE)
	o.logOnScreen(b, "minimized")
}

// zAfter: where AFKed sits in the window stack: on top of everything,
// except just behind Discord while Discord is in front (yieldToDiscord).
func (o *Overlay) zAfter() uintptr {
	if yieldToDiscord(o.st.Minimized, o.visible, o.st.DiscordUp) {
		// Only behind the window in front, and never behind the game.
		if fg := winapi.ForegroundWindow(); fg != 0 && fg != o.hwnd && o.gameWindow() == 0 {
			return fg // below Discord: no longer topmost
		}
	}
	return winapi.HWND_TOPMOST
}

// syncDiscordZ re-reads whether Discord is in front and places AFKed.
func (o *Overlay) syncDiscordZ() {
	if !o.visible || o.CB.DiscordUp == nil || !o.st.HasDiscord {
		return
	}
	if up := o.CB.DiscordUp(); up != o.st.DiscordUp {
		o.st.DiscordUp = up
		// Light the button with a repaint only: no window move or resize
		// (a full relayout here made the window flash).
		o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
		winapi.InvalidateRect(o.hwnd)
	}
	winapi.SetWindowPos(o.hwnd, o.zAfter(), 0, 0, 0, 0, winapi.SWP_NOMOVE|winapi.SWP_NOSIZE|winapi.SWP_NOACTIVATE)
}

// watchDiscord: after the Discord button, follow Discord coming forward
// (or going away) quickly rather than on the next 1 s tick.
func (o *Overlay) watchDiscord() {
	o.discordChecks = 12 // ~1.8 s
	winapi.SetTimer(o.hwnd, discordID, 150)
}

// isFocusedBox: whether a text-box hit is the box that has the keyboard.
func (o *Overlay) isFocusedBox(h layout.Hit) bool {
	if h.Action == layout.ActLabField {
		return o.st.Lab != nil && o.st.Lab.Field == h.URL && o.st.SearchFocus
	}
	if o.st.Page == layout.PageBuildLab && o.st.Lab != nil && o.st.Lab.Field != "" {
		return false
	}
	return true
}

// isTextBox: a hit that focuses one of AFKed's text boxes.
func isTextBox(h layout.Hit) bool {
	return h.Action == layout.ActTabSearch || h.Action == layout.ActPulseText || (h.Action == layout.ActSearch && h.Index == 1) || h.Action == layout.ActLabField
}

// textMenu: the focused text box's right-click menu. Each item sends the
// same key as its shortcut (Ctrl+X/C/V/A), so menu and keys never differ.
func (o *Overlay) textMenu() {
	text, ok := o.editText()
	if !ok {
		return
	}
	items := layout.TextMenu(text, o.st.Sel, winapi.ClipboardText(o.hwnd, 200) != "")
	var menu []winapi.MenuItem
	for i, it := range items {
		menu = append(menu, winapi.MenuItem{ID: uint32(i + 1), Text: it.Label, Grayed: !it.Enabled})
	}
	if id := int(winapi.ContextMenu(o.hwnd, menu)); id >= 1 && id <= len(items) && items[id-1].Enabled {
		winapi.PostMessage(o.hwnd, winapi.WM_CHAR, uintptr(items[id-1].Key), 0)
	}
}

// takeKeys: after the player clicks a tab, AFKed takes the keyboard so the
// arrow keys can walk the tabs and scroll (founder, 2026-12-11). Never
// over an exclusive-fullscreen game (taking focus can minimize it). Esc,
// or clicking back into the game, gives the keyboard back.
func (o *Overlay) takeKeys() {
	if !o.visible || o.st.Minimized || winapi.ExclusiveFullscreen() {
		return
	}
	if fg := winapi.ForegroundWindow(); fg != o.hwnd {
		o.prevFG = fg
		winapi.SetForegroundWindow(o.hwnd)
	}
}

// arrowKey: Left/Right switch tabs; Up/Down, Page Up/Down, Home and End
// scroll; Esc hands the keyboard back to the game. Only in the tab view
// with no text box typing (text boxes use the arrows for the cursor).
func (o *Overlay) arrowKey(vk uint32) bool {
	if !o.visible || o.st.Minimized || o.loading || o.st.Page != "" || o.st.Reader != 0 {
		return false
	}
	if _, typing := o.editText(); typing {
		return false
	}
	switch vk {
	case 0x25, 0x27: // Left, Right
		dir := -1
		if vk == 0x27 {
			dir = 1
		}
		if t := layout.NextTab(o.b, o.st, dir); t != o.st.Tab {
			o.activate(layout.Hit{Action: layout.ActTab, Index: t})
		}
	case 0x26: // Up
		o.setScroll(o.st.Scroll - layout.ArrowScroll)
	case 0x28: // Down
		o.setScroll(o.st.Scroll + layout.ArrowScroll)
	case 0x21: // Page Up
		o.setScroll(o.st.Scroll - o.L.ViewH*0.9)
	case 0x22: // Page Down
		o.setScroll(o.st.Scroll + o.L.ViewH*0.9)
	case 0x24: // Home
		o.setScroll(0)
	case 0x23: // End
		o.setScroll(o.L.MaxScroll)
	case 0x1B: // Esc: back to the game
		if o.prevFG == 0 {
			return false
		}
		if winapi.ForegroundWindow() == o.hwnd {
			winapi.SetForegroundWindow(o.prevFG)
		}
		o.prevFG = 0
	default:
		return false
	}
	return true
}

// setIntel applies a game's intelligence choices now and saves them.
func (o *Overlay) setIntel(p store.IntelPrefs) {
	o.b.IntelPrefs = p
	if o.CB.IntelPrefs != nil && o.b.GameKey != "" {
		o.CB.IntelPrefs(o.b.GameKey, p)
	}
}

// XPChanged implements app.XPUI (any thread): XP moved; float the gain
// and queue celebrations for when AFKed is in front.
func (o *Overlay) XPChanged() { winapi.PostMessage(o.hwnd, msgXP, 0, 0) }

// syncXP: progression state for the layout; celebrations come out of the
// app only while the full overlay is on screen (never while minimized or
// hidden, so nothing pops over a game).
func (o *Overlay) syncXP() {
	if o.CB.XP == nil {
		return
	}
	s := o.CB.XP()
	o.st.XP = &s
	if !s.Enabled {
		o.st.XP = nil
	}
	o.st.ShareXPEligible = s.Enabled && s.ShareEligible(time.Now())
	o.logoSync()
	// The XP bar's animation: slide to the new value, or fill and carry
	// over on a level-up.
	if s.Enabled {
		have, need := s.Progress()
		frac, lvl := 1.0, s.Level
		if need > 0 {
			frac = float64(have) / float64(need)
		}
		if s.Prestige > xp.PrestigeMax {
			lvl = s.MasterLevel
		}
		now := time.Now()
		o.xpBar.reduce = winapi.ReduceMotion()
		o.xpBar.observe(lvl, frac, now)
		l, f, g, e, act := o.xpBar.frame(now)
		o.st.XPAnim, o.st.XPShownLevel, o.st.XPShownFrac, o.st.XPGlow, o.st.XPEdge = act, l, f, g, e
		if act {
			winapi.SetTimer(o.hwnd, xpID, 16)
		}
	}
	now := time.Now()
	if o.CB.XPGain != nil {
		n, at := o.CB.XPGain()
		o.st.XPGain, o.st.XPGainT = n, gainT(at, now)
	}
	if o.visible && !o.st.Minimized && o.CB.XPCelebrations != nil {
		o.xpu.reduce = winapi.ReduceMotion()
		if cs := o.CB.XPCelebrations(); len(cs) > 0 {
			o.xpu.push(cs)
		}
		o.xpu.expire(now)
		o.xpu.next(now)
	}
	o.st.Celebration = o.xpu.showing
	o.st.CelebrateT = o.xpu.celebrateT(now)
	o.st.CelebrateOut = o.xpu.outT(now)
}

// xpFrames redraws while the "+XP" float or a celebration's entrance
// moves; reports whether more frames are needed.
func (o *Overlay) xpFrames() bool {
	now := time.Now()
	// A notice keeps the timer alive until it has faded on its own.
	moving := (o.st.XPGainT > 0) || o.xpu.showing != nil || o.st.XPAnim
	if !moving {
		return false
	}
	o.syncXP()
	o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, now)
	winapi.InvalidateRect(o.hwnd)
	tick := uint32(33)
	if o.st.XPGainT == 0 && o.st.CelebrateT >= 1 && o.st.CelebrateOut == 0 && !o.st.XPAnim {
		tick = 200 // a notice sitting still: just wait for its fade
	}
	winapi.SetTimer(o.hwnd, xpID, tick)
	return true
}

// logoSync settles the logo theme (seasonal, picked, or AFKed Inferno)
// and runs its animation only while the logo is on screen: the main window
// open, or the small icon awake. Soft Landing's Standby ("powered by"),
// hidden, or Windows' reduced motion: no frames (founder brief,
// 2026-12-14). Reuses the Inferno timer (~12 fps).
func (o *Overlay) logoSync() {
	o.st.Logo = layout.ActiveLogo(o.st, o.logoClock())
	if !o.logoLive() || winapi.ReduceMotion() {
		o.fireOn = false
		o.st.FireT = 0.6 // one still frame
		return
	}
	if !o.fireOn {
		o.fireOn, o.fireStart = true, time.Now()
		winapi.SetTimer(o.hwnd, fireID, 83)
	}
}

// logoLive: the themed logo is on screen and moves.
func (o *Overlay) logoLive() bool {
	if !o.visible || !layout.LogoAnimated(o.st.Logo) {
		return false
	}
	if o.st.Minimized {
		return o.st.MiniLand.Zero() // awake: no part of Soft Landing showing
	}
	return true
}

// fireFrame: one logo frame; false stops the timer.
func (o *Overlay) fireFrame() bool {
	logo := layout.ActiveLogo(o.st, o.logoClock()) // a new day can bring a new theme
	if logo != o.st.Logo {
		o.st.Logo = logo
		o.relayout()
	}
	if !o.fireOn || !o.logoLive() || winapi.ReduceMotion() {
		o.fireOn = false
		return false
	}
	o.st.FireT = time.Since(o.fireStart).Seconds()
	// Only the logo's shapes change, and only its box is repainted: a
	// frame is a few dozen shapes, not the page (founder brief, 2026-12-14:
	// lightweight while games run).
	if o.loading {
		return true // the loading screen redraws itself (and shows no header)
	}
	if o.fading || !layout.AnimateLogo(&o.L, o.st.FireT) {
		o.L = layout.Build(o.b, o.st, o.m, o.lastW, o.lastMaxH, time.Now())
		winapi.InvalidateRect(o.hwnd)
		return true
	}
	S := o.scale
	x, y, w, h := o.L.Logo.Box()
	winapi.InvalidateArea(o.hwnd, int32(math.Floor(x*S)), int32(math.Floor(y*S)), int32(math.Ceil((x+w)*S)), int32(math.Ceil((y+h)*S)))
	return true
}

func (o *Overlay) logoClock() time.Time {
	if o.logoNow != nil {
		return o.logoNow()
	}
	return time.Now()
}

// SetLogoClock: the self-test's calendar for the seasonal logo, to switch
// themes (Christmas → Fireworks at midnight) while loading completes.
// Call it on the window's thread. nil returns to the real clock.
func (o *Overlay) SetLogoClock(now func() time.Time) { o.logoNow = now }

// SetOldFadeForTest: the self-test's control run. true fades into the
// briefing from the loading frame, as v0.95.2-RC6 did, so the check can
// show it detects the loading screen showing through. Never set in use.
func (o *Overlay) SetOldFadeForTest(on bool) { o.oldFadeForTest = on }

// FrameState: what the window is doing, for the self-test.
type FrameState struct {
	Loading, Fading bool
	FadeT           float64 // 0..1 through the fade
	Logo            string
	FadeFromOps     int // what the fade starts from: drawing ops beyond the bare panel
}

// CaptureFrame composes exactly what WM_PAINT would put on screen now
// (the briefing, and mid-fade the frame under it) into an image, with the
// window's state. Self-test only: proves on real Windows that nothing of
// the loading screen is drawn once it reaches 100% (QA v0.95.2-RC4..RC6).
func (o *Overlay) CaptureFrame() (*image.RGBA, FrameState) {
	fs := FrameState{Loading: o.loading, Fading: o.fading, Logo: o.st.Logo}
	if o.fading {
		fs.FadeT = math.Min(1, float64(time.Since(o.fadeStart))/float64(o.fadeLength()))
		f := o.fadeFrom
		fs.FadeFromOps = len(f.Header) + len(f.Content) + len(f.Footer) + len(f.Top)
		if len(f.Panel) > 1 {
			fs.FadeFromOps += len(f.Panel) - 1
		}
	}
	w, h := o.size[0], o.size[1]
	if w <= 0 || h <= 0 {
		return nil, fs
	}
	screen := winapi.GetDC(0)
	defer winapi.ReleaseDC(0, screen)
	dst := winapi.CreateCompatibleDC(screen)
	bmp := winapi.CreateCompatibleBitmap(screen, w, h)
	old := winapi.SelectObject(dst, bmp)
	o.paintTop, o.paintBottom = 0, float64(h)
	o.compose(dst, screen, w, h)
	o.paintTop, o.paintBottom = 0, 0
	winapi.SelectObject(dst, old)
	bgra := winapi.BitmapPixels(dst, bmp, w, h)
	winapi.DeleteObject(bmp)
	winapi.DeleteDC(dst)
	img := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	for i := 0; i+3 < len(bgra) && i+3 < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bgra[i+2], bgra[i+1], bgra[i], 255
	}
	return img, fs
}
