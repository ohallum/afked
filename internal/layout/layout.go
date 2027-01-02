package layout

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"

	"afked/internal/briefing"
	"afked/internal/buildlab"
	"afked/internal/intel"
	"afked/internal/resources"
	"afked/internal/sources"
	"afked/internal/store"
	"afked/internal/xp"
)

// Font describes a text style. Tracking is extra letter spacing in px.
type Font struct {
	Size     float64
	Line     float64 // line height; 0 = derived from Size
	Weight   int
	Tracking float64
}

// Measurer measures single-line text width in logical px.
type Measurer interface {
	Width(s string, f Font) float64
}

// OpKind is a drawing primitive.
type OpKind int

const (
	OpRoundRect OpKind = iota // filled rounded rectangle, optional border
	OpText                    // one line of text, top-left anchored
	OpLine                    // horizontal hairline
	OpCheck                   // check mark inside W×H, stroked in Color
	OpPath                    // vector path Text (SVG d) at X,Y scaled by W, filled with Fill
	OpImage                   // cached image Text (URL) cover-fitted into X,Y,W,H with corner Radius
	OpStroke                  // open polyline Pts (x,y pairs, offset by X,Y) stroked in Color, width W, opacity Alpha
	OpEdit                    // not drawn: a text box line (X,Y origin, Text, Font; W = its first rune index) for mouse selection
)

// Op is one drawing instruction in logical px.
type Op struct {
	Kind       OpKind
	X, Y, W, H float64
	Radius     float64
	Fill       Color
	Border     Color
	HasBorder  bool
	Text       string
	Font       Font
	Color      Color
	Alpha      float64 // fill opacity 0..1 for OpRoundRect (0 = opaque)
	Contain    bool    // OpImage: fit inside (keep the whole image, left-aligned) instead of cover
	Center     bool    // OpImage with Contain: centre horizontally instead of left-aligning
	Plate      bool    // OpImage: when the image is there, first fill a Fill plate PlatePad around it (covers a fallback)
	PlatePad   float64
	Pts        []float64
	Float      int // a hover card (same number = one card): kept inside the visible area
}

// Action is what a click does.
type Action int

const (
	ActNone Action = iota
	ActClose
	ActDismiss
	ActToggle           // expand/collapse a story
	ActOpen             // open the story's original source in the browser
	ActMute             // toggle "Show this when I launch <game>"
	ActTab              // switch tab (Index = tab position; 0 = Overview)
	ActApp              // open / close the full view ("Open AFKed")
	ActMenu             // toggle the navigation drawer
	ActNav              // drawer destination (Index = Nav*)
	ActSettings         // settings menu
	ActGame             // My Games: open that game's briefing (Index = position)
	ActCommand          // Settings page: run app command Index
	ActRefresh          // header: refresh this game's intelligence now
	ActSearch           // header: open Quick Intel search
	ActLock             // header: lock/unlock moving the overlay
	ActSuggest          // search page: run a suggested search (URL = the query)
	ActProfile          // header: open / close the profile menu
	ActBack             // reader: back to the tab and scroll position you came from
	ActSources          // reader: show / hide the sources list
	ActBuild            // Meta V2: open a top pick's build in the Meta tab (Index = pick)
	ActCopy             // Meta V2: copy a build as text (URL = the text)
	ActClass            // Meta: expand / collapse a class build (Index = spec)
	ActUrgentOK         // Events: dismiss the "ending soon" indicator (Index = story)
	ActFix              // header: "Not the right game?" (opens PageFix)
	ActFixPick          // PageFix: this is the game (Index = result)
	ActUseful           // reader: "Was this useful?" (Index 1 = yes, 0 = no)
	ActWhy              // reader: show / hide "Why you're seeing this"
	ActPresenter        // header: the presenting partner's link (URL)
	ActPulse            // header: "Make AFKed Better" (opens PageFeedback)
	ActPulseCat         // feedback page: pick a category (Index = 1..4)
	ActPulseText        // feedback page: focus the text box
	ActPulseDiag        // feedback page: include technical details (toggle)
	ActPulseSend        // feedback page: Send Feedback
	ActDepth            // Overview: briefing depth (Index into Depths: Quick, Full, Sweaty)
	ActResFilter        // Resources: category (Index 0..) / intent (Index 100+); -1 clears
	ActResOpen          // Resources: open b.Resources[Index] in the browser
	ActResStar          // Resources: star / unstar b.Resources[Index]
	ActResPin           // Toolkit: pin a starred b.Resources[Index] to the minimized icon
	ActResPinAll        // Toolkit: pin b.Resources[Index] for every edition it serves, or this one only (P0.5)
	ActDismissFresh     // Catch Up: dismiss "New while minimized"
	ActGameFav          // Discover › Your games: star b.MyGames[Index]
	ActShareDiscord     // reader: copy the story's headline + link and bring Discord forward
	ActResSuggest       // Resources: suggest a resource (opens the feedback page)
	ActTabFilter        // a tab's filter chip (Index into TabFilters)
	ActTabSearch        // focus the search field inside a tab (Toolkit, My Favorites)
	ActCreatorStar      // favorite / unfavorite a creator (URL = key; Index = video story or -1)
	ActFavScope         // My Favorites: All Games (0) / This Game (1)
	ActResize           // drag the overlay's left edge to resize it
	ActSize             // quick size (Index into OverlaySizes)
	ActTabScroll        // narrow tab bar: Index = the first tab to show
	ActDiscoverGame     // Discover: open a suggested game's briefing (URL = game key)
	ActSettingsAdvanced // Settings: show or hide the Advanced group
	ActMinimize         // collapse the overlay to a small pill (restore: click it)
	ActOpenDiscord      // open (or focus) the Discord app, no Alt+Tab
	ActSaveVideo        // save / unsave a video (URL = video URL; Index = its story or -1)
	ActShareAFKed       // copy AFKed's address to share with friends (layout.ShareURL)
	ActJourney          // AFKed XP: open Your Journey (Index -1) or a tab (Index 0..3)
	ActLockerSlot       // Locker: show a slot (URL = slot id)
	ActEquip            // Locker: equip a cosmetic (URL = reward id)
	ActUnequip          // Locker: restore default / remove a badge (URL = "slot|id")
	ActPrestige         // Journey: prestige (Index 0 = ask, 1 = confirmed)
	ActCelebrate        // celebration card: 0 = later / close, 1 = equip now
	ActXPPanel          // XP bar: 0 = toggle the panel, 1 = close (outside click), 2 = view all rewards, 3 = inside (nothing)
	ActLab              // Build Lab: a command (URL; see LabState.Do)
	ActLabField         // Build Lab: focus a text field (URL = field id)
	ActIntelTopic       // game intelligence: show a topic (URL = topic id)
	ActIntelMode        // game intelligence: mode filter (URL = mode; "" = all)
	ActIntelPin         // catch-up: pin / unpin a value (URL = "Mage")
	ActIntelPinMenu     // catch-up: open / close the pin chips
	ActArcade           // AFK Arcade: a command (URL)
	ActWatch            // the Watch button at the end of the tab bar: open the Watch page
	ActPulseMail        // feedback page: "Email the founder" (opens the player's email app)
	ActRequestGame      // search: "Request a game" for the typed name (URL = the query)
)

// Hit is a clickable region.
type Hit struct {
	X, Y, W, H float64
	Action     Action
	Index      int    // story index for ActToggle / ActOpen
	InContent  bool   // coordinates are in scrolled content space
	URL        string // ActOpen: open this link instead of a story
	Tip        string // tooltip for icon-only controls (hover or keyboard focus)
	Key        bool   // reachable with Tab / Shift+Tab (keyboard navigation)
	// ContentTip: an InContent hit whose Tip shows on hover too, wrapped
	// over several lines ("\n" starts a line): a Watch video's full title,
	// channel, views and date (QA v0.94.7-RC6: titles are cut to a line).
	ContentTip bool
}

// Contains reports whether a point is inside the hit rect.
func (h Hit) Contains(x, y float64) bool {
	return x >= h.X && x < h.X+h.W && y >= h.Y && y < h.Y+h.H
}

// HoverKey identifies the hovered element for hover styling.
type HoverKey struct {
	Action Action
	Index  int
}

// UIState is the overlay's interactive state.
type UIState struct {
	// PinOpen: the catch-up's pin chips are open (founder, 2026-12-12:
	// "you can pin the classes you want prioritized").
	PinOpen bool
	// ResizeEdge: "left" or "right", the edge that drags to resize ("" off).
	ResizeEdge  string
	ResizeOuter bool // dragging the outer edge
	Resizing    bool // the edge is being dragged
	// OverlayWidth: the saved width (the avatar menu's quick sizes).
	OverlayWidth int
	// TabFirst: the narrow tab bar's first visible tab, once the player
	// scrolls it with ‹ › (otherwise it follows the active tab).
	TabFirst    int
	TabFirstSet bool
	// TabFirstFor: the tab that was open when the player scrolled the bar.
	// While it stays open the bar stays where they put it, even with it out
	// of view (founder, 2026-12-14: "the more tabs button when compressed
	// doesnt work": the bar snapped back to keep Catch Up in view).
	TabFirstFor int
	// SettingsAdvanced: Settings' Advanced group is open.
	SettingsAdvanced bool
	// Minimized: the overlay is collapsed to a pill in its corner.
	Minimized bool
	// HideMiniTools: don't show starred Toolkit sites on the minimized icon.
	HideMiniTools bool
	// HasDiscord: the Discord app is installed (its discord:// link is
	// registered), so the header and the minimized icon offer it.
	HasDiscord bool
	// MiniSeen: the new-story count when it was minimized; a higher count
	// later lights the pill up (something new came in).
	MiniSeen int
	// MiniPulse: 0..1 through the icon's short pulse when a background
	// check finds something new (0: no pulse).
	MiniPulse float64
	// Fresh: stories that arrived while AFKed was minimized, shown at the
	// top of Catch Up until opened or dismissed (founder, 2026-12-11).
	Fresh []int
	// Teaser: minimized, a new story (index+1) slides out under the icon
	// for a few seconds (founder, 2026-12-11: "a little notification
	// slider").
	Teaser int
	// MiniLand: how far the small icon has gone through Soft Landing
	// (founder-approved 09E, 2026-12-11): zero = full controls, Standby =
	// "powered by afked.ai". The overlay drives it; layout only draws it.
	MiniLand MiniLand
	// DiscordUp: Discord's window is in front: its button is lit, and a
	// click minimizes it (founder, 2026-12-11).
	DiscordUp bool
	// MoveKey: the key held to drag the locked overlay (lock tooltip).
	MoveKey string
	// Sel: the focused text box's caret and selection (zero: caret at the
	// end, nothing selected).
	Sel      TextSel
	Expanded map[int]bool
	Hover    HoverKey
	Scroll   float64
	ShowOff  bool // player unticked "Show this when I launch <game>"
	Tab      int  // wide layout: 0 = Overview, n = section tab
	// HasImage reports whether an image URL is cached and drawable. Nil
	// means no images (layout reserves no space for them).
	HasImage func(url string) bool
	// ImageSize: a cached image's pixel size, to fit click areas to what
	// is drawn (nil: unknown).
	ImageSize func(url string) (w, h int, ok bool)
	// ImageLuma: a cached image's visible luminance (0–1), so a dark logo
	// gets a light plate on the dark header (QA v0.95.2-RC8, CS2).
	ImageLuma func(url string) (float64, bool)
	// PreviewAdSlot draws the reserved ad slot's outline (design previews
	// only; the app never sets it).
	PreviewAdSlot bool
	// Full: the complete, tabbed briefing ("Open AFKed"). Otherwise the
	// curated launch briefing (visual handoff §05).
	Full bool
	// Loading bar: sources checked so far during the launch refresh.
	ProgDone, ProgTotal int
	// SkipTop: build only the overview's sections (the launch overlay shows
	// its own Edge / Before You Play above them).
	SkipTop bool
	// AFKed XP (ADR-0022): the player's progression (nil = off), the last
	// gain to float in the header (XPGainT 1 → 0 as it fades), the Journey
	// tab and Locker slot, the prestige confirmation, and a celebration
	// to show (CelebrateT 0 → 1 entrance).
	// Build Lab (ADR-0023): its state, My Builds, approved creator builds.
	Lab *LabState
	// Arcade (AFK Arcade handoff): its state.
	Arcade     *ArcadeState
	LabLibrary []buildlab.Build
	// LabTop: top players' builds for the Forever talent comparison
	// (the briefing's ClassBuilds when it's WoW Forever's).
	LabTop       *briefing.ClassBuilds
	LabCreators  []buildlab.Build
	XP           *xp.State
	XPGain       int
	XPGainT      float64
	JourneyTab   int
	LockerSlot   string
	PrestigeAsk  bool
	Celebration  *xp.Celebration
	CelebrateT   float64
	CelebrateOut float64 // 0..1 fade-out of the notice
	// FireT: clock (seconds) for the AFKed Inferno logo flames.
	FireT float64
	// The XP bar: XPPanel = the progression panel is open; while XPAnim,
	// the bar draws XPShownLevel at XPShownFrac (filling to the new
	// value, or to the end and over into the next level). XPGlow 0..1:
	// level-up illumination; XPEdge 0..1: the leading edge's highlight
	// while XP lands.
	XPPanel bool
	// Now: the frame's clock (Build sets it; the header's streak reads it).
	Now          time.Time
	XPAnim       bool
	XPShownLevel int
	XPShownFrac  float64
	XPGlow       float64
	XPEdge       float64
	// SkipVideos: the curated top already showed Worth Watching, so the
	// sections below don't repeat it.
	SkipVideos bool
	MoreLinked bool // Catch Up linked the unread rest to What's New above its end
	// LoadFrac: the loading bar's displayed fill (eased by the overlay).
	LoadFrac float64
	// Signature loading animation clock (seconds): AnimT since the loading
	// screen appeared; ReadyT since the briefing became ready (Ready).
	AnimT, ReadyT float64
	Ready         bool
	// Logo: the logo theme being drawn (ActiveLogo, settled by the
	// overlay); empty means work it out now.
	Logo string
	// ReduceMotion: Windows "Show animations" is off (accessibility).
	ReduceMotion bool
	// DrawerT: navigation drawer slide (0 closed … 1 open, eased by the overlay).
	DrawerT float64
	// Page: a full-view page other than the briefing tabs (PageGames).
	Page string
	// Exclude: story indices already shown above (Overview's lower half).
	Exclude map[int]bool
	// Settings: the Settings page rows (from the app).
	Settings []SettingRow
	// HotkeyHint: the reopen shortcut shown beside Time to Play ("" = none).
	HotkeyHint string
	// TransitionTo: switching games (My Games): the end of the signature
	// animation plays, with this game's name, before its briefing appears.
	TransitionTo string
	// Unlocked: the overlay can be dragged by its header (default locked).
	Unlocked bool
	// LoadingH: the loading screen's height (the briefing's own height when
	// known; 0 = a compact default).
	LoadingH float64
	// Quick Intel search: the query, and whether the box has the keyboard.
	Query       string
	SearchFocus bool
	// Reader: the in-app reader shows a story (index+1; ReaderPatch = the
	// latest patch notes; 0 = closed). In-App Content Consumption Mandate.
	Reader int
	// Exiting: Orbital Collapse is playing (Time to Play); ExitT is the
	// seconds since it started.
	Exiting bool
	ExitT   float64
	// ReaderSources: the reader's Sources list is expanded.
	ReaderSources bool
	ReaderWhy     bool // "Why you're seeing this" expanded
	// ProfileOpen: the header's profile menu is open.
	ProfileOpen bool
	// Focus: the control with keyboard focus (Tab / Shift+Tab); zero = none.
	Focus HoverKey
	// FocusOn: keyboard navigation is active (shows the focus ring).
	FocusOn bool
	// FixedH: every page takes the full session height (P0.6).
	FixedH bool
	// brief: the briefing being drawn (set by Build), so a card can say
	// each change once across it.
	brief *briefing.Briefing
	// said: every sentence already drawn on this screen (set by Build), so
	// none is drawn twice (R6, 2026-12-15: Rocket League's "Season Start"
	// line twice in What's New, from two different stories' text).
	said map[string]bool
	// NoTip: tooltips hidden until the pointer moves again (v0.71 P0.6:
	// they stuck after scroll, Esc and clicks).
	NoTip bool
	// BuildOpen: the Meta tab's expanded build card (pick index+1; 0 = none).
	BuildOpen int
	// Copied: a build was just copied (pick index+1), for the confirmation.
	Copied int
	// Shared: "Share to Discord" just copied the story (confirmation).
	Shared bool
	// ClassOpen: the expanded class build on the Meta tab (spec index+1).
	ClassOpen int
	// Pulse: the "Make AFKed Better" page (PageFeedback).
	Pulse PulseUI
	// Resources page: active category / intent filter ("" = all) and the
	// player's local favorites and recent opens.
	ResCat, ResIntent string
	ResPrefs          resources.Prefs
	// TabFilter: the current tab's filter chip ID ("" = All).
	TabFilter string
	// FavCreators: favorite creators across all games (global, local).
	FavCreators []store.FavCreator
	// ShareT: the share button's copied state, 0..1 (layout.ShareT).
	ShareT float64
	// ShareConfirm: the game's confirmation shown while copied ("Link
	// copied. Guild buff incoming."); ShareXPNew: +50 XP was awarded by
	// this copy; ShareXPEligible: today's share XP is still available
	// ("+50 XP" beside the button); ShareFail: the clipboard write failed
	// ("Could not copy link. Try again." until the next click or 4 s).
	ShareConfirm    string
	ShareXPNew      bool
	ShareXPEligible bool
	ShareFail       bool
	// SavedVideos: videos the player saved (Watch › Saved), global.
	SavedVideos []store.SavedVideo
	// FavScope: My Favorites shows "" all games or "this" game only.
	FavScope string
	// AppVersion: shown on the About page.
	AppVersion string
	// Light: light mode (Settings › Appearance; dark is the default).
	Light bool
	// Depth: Overview depth, DepthQuick / DepthFull ("" = Full) /
	// DepthSweaty. Remembered on this PC.
	Depth string
}

func (st UIState) img(url string) bool { return url != "" && st.HasImage != nil && st.HasImage(url) }

// Layout is the computed overlay.
type Layout struct {
	W, H   float64
	Panel  []Op // panel background (not clipped)
	Header []Op
	// Logo: where the logo theme sits in Header, so each animation frame
	// swaps only its shapes (AnimateLogo) instead of laying out the page.
	Logo             *LogoSlot
	Content          []Op // y is in content space; renderer offsets by ViewY-Scroll and clips
	Footer           []Op
	Top              []Op    // drawn last, above everything (navigation drawer)
	ViewY, ViewH     float64 // scroll viewport in panel space
	ContentH         float64
	MaxScroll        float64
	Hits             []Hit
	ScrollbarY, BarH float64 // thumb geometry in panel space (BarH 0 = no scrollbar)
	ScrollbarX       float64
	Light            bool // drawn for light mode (renderers pick the scrollbar colour)
	// XPPill: the header's level pill (x, y, w, h; w 0 = none); level-up
	// notices drop down beneath it.
	XPPill [4]float64
	// Arcade: the game's arena on screen (x, y, w, h; panel px), so the
	// overlay can hand the pointer to the game.
	Arcade [4]float64
}

// Build computes the layout for a briefing at a given width and maximum
// height (logical px). Structure (master handoff §05): fixed header, one
// scrolling column of story cards, fixed footer with Time to Play.
// Build lays out the overlay (light mode applied last, when on).
func Build(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	st.Now = now
	st.brief = &b // cards condense against the whole briefing
	st.said = map[string]bool{}
	var L Layout
	if st.Minimized && b.GameKey != "" {
		L = buildMini(b, st, m)
	} else {
		L = build(b, st, m, width, maxH, now)
	}
	fitFloats(&L, st.Scroll)
	if st.Light {
		L = Lighten(L)
	}
	return L
}

func build(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	if st.Exiting {
		return buildExit(b, st, m, width, maxH, now)
	}
	if IsLoading(b) || st.TransitionTo != "" {
		return buildLoading(b, st, m, width, maxH, now)
	}
	var L Layout
	switch {
	case st.Reader != 0 && st.Page == "":
		L = buildReader(b, st, m, width, maxH, now)
	case st.Page == PageGames:
		L = buildGames(b, st, m, width, maxH, now)
	case st.Page == PageSearch:
		L = buildSearch(b, st, m, width, maxH, now)
	case st.Page == PageFix:
		L = buildFix(b, st, m, width, maxH, now)
	case st.Page == PageFeedback:
		L = buildFeedback(b, st, m, width, maxH, now)
	case st.Page == PageResources:
		// Legacy route: Resources is the Toolkit tab now.
		st.Page, st.Tab = "", TabToolkit
		L = buildGrid(b, st, m, width, maxH, now)
	case st.Page == PageAbout:
		L = buildAbout(b, st, m, width, maxH, now)
	case st.Page == PageSettings:
		L = buildSettings(b, st, m, width, maxH, now)
	case st.Page == PageDiscover:
		L = buildDiscover(b, st, m, width, maxH, now)
	case st.Page == PageBuildLab:
		L = buildBuildLab(b, st, m, width, maxH, now)
	case st.Page == PageJourney:
		L = buildJourney(b, st, m, width, maxH, now)
	case st.Page == PageArcade:
		L = buildArcade(b, st, m, width, maxH, now)
	case validTab(b, st.Tab) == 0:
		// Overview: the best of everything, opened on every launch.
		L = buildBrief(b, st, m, width, maxH, now)
	default:
		L = buildGrid(b, st, m, width, maxH, now)
	}
	if st.FixedH {
		stretchTo(&L, maxH, width)
	}
	addDrawer(&L, b, st, m)
	finishChrome(&L, st, m)
	resizeEdge(&L, st)
	xpPanel(&L, st, m, width, L.H, now)
	if st.Celebration != nil && st.XP != nil {
		celebrate(&L, m, *st.XP, *st.Celebration, st, width, L.H)
	}
	return L
}

// stretchTo gives a page the session's fixed height (v0.71 P0.6: the
// overlay was 640 px on Events, 420 on Community and 1221 on Catch Up, so
// Time to Play moved on every tab). The body grows; the footer is pinned
// at the bottom; the content scrolls inside.
func stretchTo(L *Layout, h, width float64) {
	d := h - L.H
	if d <= 0.5 {
		return
	}
	footTop := L.ViewY + L.ViewH
	for i := range L.Footer {
		L.Footer[i].Y += d
	}
	for i := range L.Hits {
		if !L.Hits[i].InContent && L.Hits[i].Y >= footTop-0.5 {
			L.Hits[i].Y += d
		}
	}
	for i := range L.Panel {
		// Full-height backgrounds grow with the panel.
		if p := &L.Panel[i]; p.Y <= 0.5 && p.Y+p.H >= L.H-0.5 {
			p.H += d
		}
	}
	L.H = h
	L.ViewH += d
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.BarH, L.ScrollbarY = 0, 0
	if L.MaxScroll > 0 && L.ViewH > 0 {
		L.BarH = math.Max(24, L.ViewH*L.ViewH/L.ContentH)
		L.ScrollbarY = L.ViewY
		L.ScrollbarX = width - 6
	}
}

// SessionHeight: the overlay's one height for the session (v0.71 P0.6):
// clamp(min(maxHeightPct, 80%) × screen height, 560, 960), never taller
// than the screen allows. Sizes in DIPs.
func SessionHeight(screenH float64, pct int, margin float64) float64 {
	if pct > 80 {
		pct = 80
	}
	h := clamp(screenH*float64(pct)/100, 560, 960)
	return math.Min(h, screenH-2*margin)
}

// OverlaySizes: the quick sizes (founder, 2026-12-10: "an easier way to
// change the size of the overlay, not just going to settings"). Widths
// match the tray's Size menu.
var OverlaySizes = []struct {
	Label string
	Width int
}{{"Compact", 400}, {"Standard", 760}, {"Large", 900}}

// SizeIndex: which quick size a width is closest to (a dragged width
// lands between them).
func SizeIndex(w int) int {
	best, bd := 0, 1<<30
	for i, s := range OverlaySizes {
		d := s.Width - w
		if d < 0 {
			d = -d
		}
		if d < bd {
			best, bd = i, d
		}
	}
	return best
}

// MinOverlayWidth: the narrowest a dragged overlay gets.
const MinOverlayWidth = 360

// ResizeGrip: how wide the draggable edge is.
const ResizeGrip = 6.0

// resizeEdge: the overlay's inner edge (left when it sits on the right of
// the screen, right when it sits on the left) drags to resize. A thin
// purple line shows while hovered or dragging.
func resizeEdge(L *Layout, st UIState) {
	if st.ResizeEdge == "" {
		return
	}
	// Both edges resize (founder, 2026-12-11: "on both sides if you
	// want"): Index 0 the inner edge, 1 the outer one.
	inner, outer := 0.0, L.W-ResizeGrip
	if st.ResizeEdge == "right" {
		inner, outer = L.W-ResizeGrip, 0
	}
	for k, x := range []float64{inner, outer} {
		if (st.Hover.Action == ActResize && st.Hover.Index == k) || (st.Resizing && st.ResizeOuter == (k == 1)) {
			lx := x + 1
			if x > 0 {
				lx = L.W - 4
			}
			L.Top = append(L.Top, Op{Kind: OpRoundRect, X: lx, Y: 18, W: 3, H: L.H - 36, Radius: 1.5, Fill: TokBrandAfkPurple})
		}
		L.Hits = append([]Hit{{X: x, Y: 0, W: ResizeGrip, H: L.H, Action: ActResize, Index: k, Tip: "Drag to resize"}}, L.Hits...)
	}
}

// GridMinWidth is the width from which the sectioned briefing (approved
// WoW concept: Big Picture + section grid + tabs) is used; narrower panels
// use the single-column "Compact" layout.
const GridMinWidth = 600

func buildColumn(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad
	inner := width - 2*pad

	// ---- Header (§15) ------------------------------------------------
	y := headerBar(&L, b, st, m, width) - 44
	y += lineH(FontWordmark) + 10

	for _, ln := range Wrap(m, b.Headline, FontHeadline, inner, 2) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontHeadline, Color: T.AccentSoft})
		y += lineH(FontHeadline)
	}
	y += 2
	for _, ln := range Wrap(m, b.GameName, FontGame, inner, 2) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontGame, Color: T.Text})
		y += lineH(FontGame)
	}
	y += 4
	for _, ln := range Wrap(m, b.Subtitle, FontSubtitle, inner, 3) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSubtitle, Color: T.Text2})
		y += lineH(FontSubtitle)
	}
	if b.Complete {
		// Signature device: a completed bar + "Update Complete." — shown only
		// when the briefing check actually succeeded.
		y += 6
		L.Header = append(L.Header,
			Op{Kind: OpRoundRect, X: pad, Y: y + 5, W: 28, H: 6, Radius: 3, Fill: TokBrandAfkPurple},
			Op{Kind: OpText, X: pad + 36, Y: y, Text: briefing.CompleteLabel, Font: FontSmallB, Color: T.Text},
		)
		if b.Status != "" {
			sx := pad + 36 + m.Width(briefing.CompleteLabel+" ", FontSmallB)
			for _, ln := range Wrap(m, "· "+b.Status, FontMeta, inner-(sx-pad), 1) {
				L.Header = append(L.Header, Op{Kind: OpText, X: sx, Y: y, Text: ln, Font: FontMeta, Color: T.Text2})
			}
		}
		y += lineH(FontMeta)
	} else if b.Status != "" {
		y += 6
		dot := T.Text2
		switch b.State {
		case briefing.StateFresh:
			dot = T.Success
		case briefing.StateCached, briefing.StateUnavailable:
			dot = T.Warning
		}
		lines := Wrap(m, b.Status, FontMeta, inner-14, 2)
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: pad, Y: y + 5, W: 7, H: 7, Radius: 3.5, Fill: dot})
		for _, ln := range lines {
			L.Header = append(L.Header, Op{Kind: OpText, X: pad + 14, Y: y, Text: ln, Font: FontMeta, Color: T.Text2})
			y += lineH(FontMeta)
		}
	}
	y += 14
	headerH := y

	// ---- Content (scrollable story cards) ------------------------------
	cy2 := 0.0
	if len(b.Stories) > 0 {
		L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: headerH - 1, W: width, H: 1, Fill: T.Divider})
		cy2 = 12
		if len(b.BigPicture) > 0 {
			ops, h := bigPicture(m, b.BigPicture, inner)
			for _, op := range ops {
				op.X += pad
				op.Y += cy2
				L.Content = append(L.Content, op)
			}
			cy2 += h + T.Gap
		}
		for i, s := range b.Stories {
			ops, h, hits := card(m, s, i, st, inner, now)
			for _, op := range ops {
				op.X += pad
				op.Y += cy2
				L.Content = append(L.Content, op)
			}
			for _, h2 := range hits {
				h2.X += pad
				h2.Y += cy2
				h2.InContent = true
				L.Hits = append(L.Hits, h2)
			}
			cy2 += h + T.Gap
		}
		cy2 += 4
	}
	L.ContentH = cy2

	// ---- Footer: per-game checkbox + Time to Play -----------------------
	foot, dismissHit, muteHit, footerH := buildFooter(b, st, m, width)

	// ---- Fit to max height ----------------------------------------------
	total := headerH + L.ContentH + footerH
	if total > maxH {
		total = maxH
	}
	L.H = total
	L.ViewY = headerH
	L.ViewH = total - headerH - footerH
	if L.ViewH < 0 {
		L.ViewH = 0
	}
	L.MaxScroll = L.ContentH - L.ViewH
	if L.MaxScroll < 0 {
		L.MaxScroll = 0
	}
	footY := total - footerH
	for _, op := range foot {
		op.Y += footY
		L.Footer = append(L.Footer, op)
	}
	dismissHit.Y += footY
	muteHit.Y += footY
	L.Hits = append(L.Hits, dismissHit, muteHit)

	if L.MaxScroll > 0 && L.ViewH > 0 {
		frac := L.ViewH / L.ContentH
		L.BarH = maxf(24, L.ViewH*frac)
		sc := clamp(st.Scroll, 0, L.MaxScroll)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(sc/L.MaxScroll)
		L.ScrollbarX = width - 6
	}

	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// bigPicture lays out the recap card ("The Big Picture — quick recap of
// what matters most" in the approved reference).
func bigPicture(m Measurer, lines []string, w float64) ([]Op, float64) {
	T := Theme
	ip := float64(TokOverlayCardPadding)
	tw := w - 2*ip - 22
	y := ip
	ops := []Op{
		{Kind: OpText, X: ip, Y: y, Text: "The Big Picture", Font: FontTitle, Color: T.Text},
	}
	y += lineH(FontTitle)
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "Quick recap of what matters most.", Font: FontMeta, Color: T.Text2})
	y += lineH(FontMeta) + 8
	for _, l := range lines {
		wl := Wrap(m, l, FontBody, tw, factLines(l))
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ip, Y: y + 2, W: 16, H: 16, Radius: 8, Fill: Mix(T.Success, T.CardHighlight, 0.22)},
			Op{Kind: OpCheck, X: ip + 4, Y: y + 7, W: 8, H: 6, Color: T.Success},
		)
		for _, ln := range wl {
			ops = append(ops, Op{Kind: OpText, X: ip + 22, Y: y, Text: ln, Font: FontBody, Color: T.Text})
			y += lineH(FontBody)
		}
		y += 4
	}
	y += ip - 4
	bg := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardHighlight, Border: Mix(TokAccent, T.CardHighlight, 0.35), HasBorder: true}
	return append([]Op{bg}, ops...), y
}

// ProvenanceLabel tells official facts from opinion and press (master
// handoff §06: distinguish official facts, opinions and rumors).
func ProvenanceLabel(it sources.Item) string {
	switch {
	case it.Official || it.Kind == "official":
		return "OFFICIAL"
	case it.Kind == "community":
		return "COMMUNITY"
	case it.Kind == "video":
		return "CREATOR"
	case it.Kind == "press":
		return "PRESS"
	}
	return "NEWS"
}

// buildFooter lays out the fixed footer at y=0: per-game checkbox and the
// persistent Time to Play button.
func buildFooter(b briefing.Briefing, st UIState, m Measurer, width float64) ([]Op, Hit, Hit, float64) {
	T := Theme
	pad := T.Pad
	var foot []Op
	fy := 0.0
	foot = append(foot, Op{Kind: OpLine, X: 0, Y: fy, W: width, H: 1, Fill: T.Divider})
	fy += 12
	bh := float64(TokOverlayPrimaryActionHeight)
	lbl := briefing.DismissLabel
	bw := m.Width(lbl, FontButton) + 40
	bx := width - pad - bw
	bfill := T.Accent
	if st.Hover.Action == ActDismiss {
		bfill = T.AccentHover
	}
	foot = append(foot,
		Op{Kind: OpRoundRect, X: bx, Y: fy, W: bw, H: bh, Radius: T.ButtonRadius, Fill: bfill},
		Op{Kind: OpText, X: bx + 20, Y: fy + (bh-lineH(FontButton))/2, Text: lbl, Font: FontButton, Color: 0xFFFFFF},
	)
	dismissHit := Hit{X: bx, Y: fy, W: bw, H: bh, Action: ActDismiss}

	// "Show this when I launch <game>" — per-game control from the reference.
	box := 18.0
	by := fy + (bh-box)/2
	on := !st.ShowOff
	boxFill, boxBorder := T.Accent, T.Accent
	if !on {
		boxFill, boxBorder = T.PanelBg, T.Text2
	}
	foot = append(foot, Op{Kind: OpRoundRect, X: pad, Y: by, W: box, H: box, Radius: 4, Fill: boxFill, Border: boxBorder, HasBorder: true})
	if on {
		foot = append(foot, Op{Kind: OpCheck, X: pad + 4, Y: by + 5, W: box - 8, H: box - 10, Color: 0xFFFFFF})
	}
	tx := pad + box + 8
	avail := bx - 12 - tx
	game := b.GameName
	if game == "" {
		game = "this game"
	}
	lines := Wrap(m, "Show this when I launch "+game, FontMeta, avail, 2)
	ty := fy + (bh-float64(len(lines))*lineH(FontMeta))/2
	mc := T.Text2
	if st.Hover.Action == ActMute {
		mc = T.Text
	}
	for _, ln := range lines {
		foot = append(foot, Op{Kind: OpText, X: tx, Y: ty, Text: ln, Font: FontMeta, Color: mc})
		ty += lineH(FontMeta)
	}
	muteHit := Hit{X: pad - 4, Y: fy, W: bx - 8 - (pad - 4), H: bh, Action: ActMute}
	fy += bh + pad
	footerH := fy

	return foot, dismissHit, muteHit, footerH
}

// card lays out one story at origin (0,0) with width w: 12 px padding,
// 8 px radius, category, age, headline, 1–3 line summary, source.
func card(m Measurer, s briefing.Story, i int, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ip := float64(TokOverlayCardPadding)
	x0 := ip
	tw := w - 2*ip
	expanded := st.Expanded[i]
	hovered := st.Hover.Index == i && (st.Hover.Action == ActToggle || st.Hover.Action == ActOpen)
	var thumb []Op
	thumbBottom := 0.0
	if st.img(s.Image) && w >= 420 {
		tW := 168.0
		tH := tW * 9 / 16
		thumb = []Op{{Kind: OpImage, X: w - ip - tW, Y: ip + 28, W: tW, H: tH, Radius: 8, Text: s.Image}}
		thumbBottom = ip + 28 + tH
		tw -= tW + 14
	}

	bgCard := T.CardBg
	if s.Highlight {
		bgCard = T.CardHighlight
	}
	if hovered {
		bgCard = T.CardHover
	}
	var ops []Op
	y := ip
	lbl := s.Category.Label()
	bc := BadgeColor(s.Category)
	// Section-aware badge when the category says little ("NEWS").
	switch {
	case s.DevPost:
		lbl, bc = "DEV RESPONSE", BadgeColor(sources.CatUpdate)
	case s.Category == sources.CatNews || s.Category == "":
		if l, ok := sectionBadge[s.Section]; ok {
			lbl = l
		}
	}
	// EVENT only for real events: free items and drops are REWARD, store
	// items SHOP (founder, 2026-12-10).
	if lbl == "EVENT" {
		switch intel.OfferKind(s.Title) {
		case "reward":
			lbl = "REWARD"
		case "shop":
			lbl, bc = "SHOP", BadgeColor(sources.CatSale)
		}
	}
	bw := m.Width(lbl, FontBadge) + 12
	ops = append(ops,
		Op{Kind: OpRoundRect, X: x0, Y: y, W: bw, H: 20, Radius: 4, Fill: Mix(bc, bgCard, 0.16)},
		Op{Kind: OpText, X: x0 + 6, Y: y + 2, Text: lbl, Font: FontBadge, Color: bc},
	)
	if s.Fresh {
		// Found by the refresh just now (Retention handoff: highlight new).
		nw := m.Width("NEW", FontBadge) + 12
		ops = append(ops, Op{Kind: OpRoundRect, X: x0 + bw + 6, Y: y, W: nw, H: 20, Radius: 4, Fill: T.Success},
			Op{Kind: OpText, X: x0 + bw + 12, Y: y + 2, Text: "NEW", Font: FontBadge, Color: 0x101018})
	} else if s.Changed {
		// Read before, materially changed since (Product Evolution §4).
		uw := m.Width("UPDATED", FontBadge) + 12
		ops = append(ops, Op{Kind: OpRoundRect, X: x0 + bw + 6, Y: y, W: uw, H: 20, Radius: 4, Fill: Mix(TokBrandAfkPurple, bgCard, 0.25)},
			Op{Kind: OpText, X: x0 + bw + 12, Y: y + 2, Text: "UPDATED", Font: FontBadge, Color: T.AccentSoft})
	}
	ago := briefing.Ago(s.Published, now)
	if s.Older {
		ago = "Older · " + s.Published.Format("Jan 2, 2006")
	} else if s.Earlier {
		ago = "Earlier · " + ago
	}
	if e := s.EndsIn(now); e != "" {
		ago = e + " · " + ago
	}
	aw := m.Width(ago, FontSmall)
	ops = append(ops, Op{Kind: OpText, X: w - ip - aw, Y: y + 2, Text: ago, Font: FontSmall, Color: T.Text2})
	y += 20 + 8

	maxT, maxB := 2, 5 // cards show the intelligence itself (In-App Content Mandate)
	if expanded {
		maxT, maxB = 6, 14
	}
	for _, ln := range Wrap(m, s.Title, FontTitle, tw, maxT) {
		ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: ln, Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle)
	}
	// Reddit: subreddit, real upvotes and comments (never estimated).
	if s.Kind == "community" && s.Engagement > 0 {
		stats := redditStats(s, "  ·  ")
		if s.Flair != "" {
			stats += "  ·  " + s.Flair
		}
		for _, ln := range Wrap(m, stats, FontSmall, tw, 2) {
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y + 2, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 6
	}
	// Video: creator and real view count.
	if s.Kind == "video" && s.Views > 0 {
		for _, ln := range Wrap(m, s.Source+"  ·  "+views(s.Views), FontSmall, tw, 2) {
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y + 2, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 6
	}
	// Don't Miss Out: what, how, when it expires, who is eligible (§14).
	if s.Section == intel.Events {
		var rows [][2]string
		if !s.Ends.IsZero() {
			rows = append(rows, [2]string{"Expires", s.Ends.Format("Mon Jan 2") + " (" + strings.ToLower(s.EndsIn(now)) + ")"})
		} else {
			rows = append(rows, [2]string{"Expires", "Not stated by the source"})
		}
		// "How" that repeats the headline says nothing new (CI v0.94.9-RC1,
		// R6: NARAKA's "Good news! 20GB lighter and download the game to
		// claim Devourer Treasure x10" was its title and its How).
		if how := howToClaim(s); how != "" && !repeats(s.Title, how) {
			rows = append(rows, [2]string{"How", how})
		}
		rows = append(rows, [2]string{"Eligibility", eligibility(s)})
		for _, r := range rows {
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y + 2, Text: r[0], Font: FontSmallB, Color: T.Text2})
			for k, ln := range Wrap(m, r[1], FontSmall, tw-88, 2) {
				ops = append(ops, Op{Kind: OpText, X: x0 + 88, Y: y + 2 + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text})
				if k > 0 {
					y += lineH(FontSmall)
				}
			}
			y += lineH(FontSmall) + 2
		}
		y += 4
	}
	if len(s.TLDR) > 0 {
		// The useful part of the discussion, verbatim from top comments.
		hd := "TL;DR from the top comments"
		if s.TLDRVotes > 0 {
			hd += " (▲ " + compact(s.TLDRVotes) + ")"
		}
		for _, ln := range Wrap(m, hd, FontSmallB, tw, 2) {
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y + 2, Text: ln, Font: FontSmallB, Color: T.AccentSoft})
			y += lineH(FontSmallB)
		}
		y += 4
		for _, t := range s.TLDR {
			if st.said != nil {
				k := lineKey(t)
				if len(strings.Fields(k)) >= 7 && st.said[k] {
					continue
				}
				st.said[k] = true
			}
			for k, ln := range Wrap(m, "“"+t+"”", FontBody, tw-14, map[bool]int{false: 2, true: 5}[expanded]) {
				if k == 0 {
					ops = append(ops, Op{Kind: OpRoundRect, X: x0, Y: y + 3, W: 3, H: lineH(FontBody) - 6, Radius: 1.5, Fill: T.AccentSoft})
				}
				ops = append(ops, Op{Kind: OpText, X: x0 + 12, Y: y, Text: ln, Font: FontBody, Color: T.Text})
				y += lineH(FontBody)
			}
			y += 2
		}
		y += 4
	}
	// Condensed like the 30-second catch-up (founder, 2026-12-12): the
	// story's key points in AFKed's words, sized, each change once across
	// the briefing; no pasted article text.
	var pts []briefing.DigestPoint
	if st.brief != nil {
		pts = briefing.CardPoints(*st.brief, s, now)
	}
	// No sentence is drawn twice on a screen (R6): a line already said,
	// by this card or another, is left out; a paragraph keeps its new
	// sentences only.
	said := st.said
	if said == nil {
		said = map[string]bool{}
	}
	said[lineKey(s.Title)] = true
	once := func(t string) bool {
		k := lineKey(t)
		if len(strings.Fields(k)) >= 7 && said[k] {
			return false
		}
		said[k] = true
		return true
	}
	fresh := func(text string) string {
		var keep []string
		for _, sn := range splitSentences(text) {
			if once(sn) {
				keep = append(keep, sn)
			}
		}
		return strings.Join(keep, " ")
	}
	if st.brief != nil {
		y += 2
		// A story that changes several things leads with the same summary
		// the catch-up and the patch section use (founder, 2026-12-12:
		// "apply the same logic … to all the other parts"); the card opens
		// to each change in detail.
		if sum := briefing.CardSummary(s, st.brief.IntelPrefs.Pins...); sum != "" && !expanded && sum != s.Title {
			pts = []briefing.DigestPoint{{Kind: "summary", Text: sum}}
		}
		if !expanded && len(pts) > 3 {
			pts = pts[:3]
		}
		if expanded && len(pts) > 8 {
			pts = pts[:8]
		}
		bw := m.Width("▲  ", FontBody)
		for _, p := range pts {
			if !once(p.Text) {
				continue
			}
			mk, mc := factMark(p.Kind)
			lines := map[bool]int{false: 2, true: 4}[expanded]
			if p.Kind == "summary" {
				lines = 4
			}
			for j, ln := range Wrap(m, p.Text, FontBody, tw-bw, lines) {
				if j == 0 {
					ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: mk, Font: FontBody, Color: mc})
				}
				ops = append(ops, Op{Kind: OpText, X: x0 + bw, Y: y, Text: ln, Font: FontBody, Color: T.Text})
				y += lineH(FontBody)
			}
		}
	} else if len(s.Highlights) > 0 || len(s.Facts) > 0 {
		// Concrete changes first (founder: "real changes, not PR").
		y += 2
		hl := s.Highlights
		marks := map[string]string{}
		if len(s.Facts) > 0 {
			hl = nil
			for _, f := range s.Facts {
				hl = append(hl, f.Text)
				marks[f.Text] = f.Kind
			}
		}
		if !expanded && len(hl) > 3 {
			hl = hl[:3]
		}
		bw := m.Width("• ", FontBody)
		if len(marks) > 0 {
			bw = m.Width("▲  ", FontBody)
		}
		for _, h := range hl {
			if !once(h) {
				continue
			}
			lines := Wrap(m, h, FontBody, tw-bw, map[bool]int{false: 2, true: 5}[expanded])
			for j, ln := range lines {
				if j == 0 {
					mk, mc := factMark(marks[h])
					ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: mk, Font: FontBody, Color: mc})
				}
				ops = append(ops, Op{Kind: OpText, X: x0 + bw, Y: y, Text: ln, Font: FontBody, Color: T.Text})
				y += lineH(FontBody)
			}
		}
		if sum := fresh(s.Summary); expanded && sum != "" {
			y += 4
			for _, ln := range Wrap(m, sum, FontBody, tw, maxB) {
				ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
		}
	} else if sum := fresh(s.Summary); sum != "" {
		y += 2
		for _, ln := range Wrap(m, sum, FontBody, tw, maxB) {
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
	}
	if y < thumbBottom {
		y = thumbBottom
	}
	ops = append(ops, thumb...)
	y += 8
	open := "Read more →" // opens the in-app reader
	if s.Sponsored {
		// Paid placement: say so plainly, name the advertiser, no "Official" chip.
		attr := "Sponsored"
		if s.Sponsor != "" {
			attr += " · " + s.Sponsor
		}
		ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: attr, Font: FontSmall, Color: T.Text2})
		open = "Learn more →"
	} else {
		// Only media articles name their source, and they open on the
		// outlet's own page (founder, 2026-12-10).
		ax := x0
		if s.IsArticle() {
			attr := s.Source
			if len(s.Sources) > 1 {
				attr = s.Sources[0] + " + " + count(len(s.Sources)-1, "more source", "more sources")
			}
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: attr, Font: FontSmall, Color: T.Text2})
			ax = x0 + m.Width(attr, FontSmall) + 6
			open = "Read on " + s.Source + " →"
			if m.Width(open, FontSmallB) > (w-2*ip)*0.42 {
				open = "Read article →"
			}
		}
		off := ProvenanceLabel(s.Item)
		if s.Section != "" {
			off = s.Claim.Label()
			if s.Confidence == intel.Official {
				off = "OFFICIAL"
			}
		}
		ow := m.Width(off, FontBadge) + 10
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ax, Y: y, W: ow, H: 16, Radius: 4, Fill: Mix(0xFFFFFF, bgCard, 0.08)},
			Op{Kind: OpText, X: ax + 5, Y: y, Text: off, Font: FontBadge, Color: T.Text2},
		)
	}
	ow2 := m.Width(open, FontSmallB)
	oc := T.AccentSoft
	if st.Hover.Action == ActOpen && st.Hover.Index == i {
		oc = T.Text
	}
	ops = append(ops, Op{Kind: OpText, X: w - ip - ow2, Y: y, Text: open, Font: FontSmallB, Color: oc})
	openHit := Hit{X: w - ip - ow2 - 6, Y: y - 6, W: ow2 + 12, H: lineH(FontSmallB) + 12, Action: ActOpen, Index: i}
	y += lineH(FontSmall) + ip

	bg := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bgCard}
	if s.Highlight && !hovered {
		bg.Border, bg.HasBorder = Mix(TokAccent, bgCard, 0.45), true
	}
	all := append([]Op{bg}, ops...)
	// Open hit is listed first so it wins over the card-wide toggle.
	return all, y, []Hit{openHit, {X: 0, Y: 0, W: w, H: y, Action: ActToggle, Index: i}}
}

func lineH(f Font) float64 {
	if f.Line > 0 {
		return f.Line
	}
	return f.Size*1.36 + 0.5
}

// LineHeight exposes the line height used for a font.
func LineHeight(f Font) float64 { return lineH(f) }

// Wrap greedily word-wraps s to width w, at most maxLines lines; the last
// line is ellipsised if text remains.
func Wrap(m Measurer, s string, f Font, w float64, maxLines int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for i := 0; i < len(words); i++ {
		word := words[i]
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if m.Width(try, f) <= w {
			cur = try
			continue
		}
		if cur == "" { // single word wider than line: hard-break
			cut := fitRunes(m, word, f, w)
			lines = append(lines, cut)
			words[i] = word[len(cut):]
			i--
		} else {
			lines = append(lines, cur)
			cur = ""
			i--
		}
		if len(lines) == maxLines {
			rest := strings.Join(words[i+1:], " ")
			if rest != "" || cur != "" {
				lines[maxLines-1] = ellipsis(m, lines[maxLines-1], f, w)
			}
			return lines
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func fitRunes(m Measurer, s string, f Font, w float64) string {
	r := []rune(s)
	n := len(r)
	for n > 1 && m.Width(string(r[:n]), f) > w {
		n--
	}
	return string(r[:n])
}

func ellipsis(m Measurer, s string, f Font, w float64) string {
	r := []rune(strings.TrimRight(s, " ,.;:"))
	for len(r) > 0 && m.Width(string(r)+"…", f) > w {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ,.;:") + "…"
}

// HitTest returns the first hit at panel coordinates (x, y).
func (L Layout) HitTest(x, y, scroll float64) (Hit, bool) {
	for _, h := range L.Hits {
		if h.InContent {
			if y < L.ViewY || y >= L.ViewY+L.ViewH {
				continue
			}
			if h.Contains(x, y-L.ViewY+scroll) {
				return h, true
			}
		} else if h.Contains(x, y) {
			return h, true
		}
	}
	return Hit{}, false
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Clamp is exported for renderers that manage scroll.
func Clamp(v, lo, hi float64) float64 { return clamp(v, lo, hi) }

var sectionBadge = map[intel.Section]string{
	intel.Meta: "META", intel.Community: "COMMUNITY", intel.Viral: "VIRAL",
	intel.Guides: "GUIDE", intel.Events: "EVENT", intel.Dev: "DEV WATCH",
}

// compact formats counts like Reddit does: 950, 4.2k, 1.3M.
func compact(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 10_000:
		return fmt.Sprintf("%.0fk", float64(n)/1e3)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprintf("%d", n)
}

var (
	reHow      = regexp.MustCompile(`(?i)\b(claim|redeem|log ?in|link (your|an?)|watch|complete|play|visit|enter (the )?code|connect)\b`)
	rePlatform = regexp.MustCompile(`(?i)\b(all players|everyone|pc|playstation|ps5|ps4|xbox|switch|mobile|game pass|prime gaming|battle\.net|steam|epic games store|region|na|eu|members?)\b`)
)

// howToClaim: the source's own line about how to get it, if any.
func howToClaim(s briefing.Story) string {
	for _, h := range append(append([]string{}, s.Highlights...), s.Summary, s.Title) {
		if reHow.MatchString(h) && len(h) <= 200 {
			return h
		}
	}
	return ""
}

// eligibility: only what the source states; otherwise say it's unknown.
func eligibility(s briefing.Story) string {
	for _, h := range append(append([]string{}, s.Highlights...), s.Summary, s.Title) {
		if m := rePlatform.FindString(h); m != "" {
			return "Source mentions: " + m + " (check the source for details)"
		}
	}
	return "Not stated: check the source before assuming you qualify"
}

// redditStats: subreddit, upvotes and (when known) comment count.
func redditStats(s briefing.Story, sep string) string {
	out := s.Source + sep + "▲ " + compact(s.Engagement)
	if s.Comments > 0 {
		out += sep + compact(s.Comments) + " comments"
	}
	return out
}

// MiniW, MiniH: the minimized icon's size (logical px); MiniRefreshW is
// its refresh button at the right end.
const MiniW, MiniH, MiniRefreshW = 158.0, 44.0, 38.0

// MiniDiscordGap: space between Discord and the open button (v0.71 P0.6),
// so Discord's centre is ≥ 48 px from where "-" was: a second click at the
// same spot after collapsing opens AFKed, never Discord.
const MiniDiscordGap = 12.0

// WheelStep: how far one mouse-wheel notch scrolls (founder, 2026-12-11:
// "scroll speed sped up a bit": 60 → 96 px).
const WheelStep = 96.0

// MiniRadius: the small icon's corners: softly squared, not a full pill
// (founder, 2026-12-11: "make it a little less rounded").
const MiniRadius = 10.0

// MiniTools: the game's starred Toolkit sites shown on the minimized icon
// (founder, 2026-12-11: "links to the toolkit to get you there faster say
// to wowhead"), up to three, in Toolkit order; none when turned off.
// PinnedTools: the starred Toolkit sites the player pinned (up to 3), in
// Toolkit order. Shown under the top bar and, unless turned off, on the
// minimized icon.
func PinnedTools(b briefing.Briefing, st UIState) []int {
	var out []int
	for i, r := range b.Resources {
		if st.ResPrefs.Pinned[r.ID] && len(out) < 3 {
			out = append(out, i)
		}
	}
	return out
}

func MiniTools(b briefing.Briefing, st UIState) []int {
	if st.HideMiniTools {
		return nil
	}
	return PinnedTools(b, st)
}

// MiniWidth: the pill's width (wider with the Discord and tool buttons).
func MiniWidth(b briefing.Briefing, st UIState) float64 {
	if st.Teaser > 0 {
		if w := miniBaseWidth(b, st); w < MiniTeaserW {
			return MiniTeaserW
		}
	}
	return miniBaseWidth(b, st)
}

func miniBaseWidth(b briefing.Briefing, st UIState) float64 {
	w := MiniW + float64(len(MiniTools(b, st)))*MiniRefreshW
	if st.HasDiscord {
		w += MiniRefreshW + MiniDiscordGap
	}
	return w
}

// MiniButtonsW: the width of the pill's buttons at its right end.
func MiniButtonsW(b briefing.Briefing, st UIState) float64 {
	return miniBaseWidth(b, st) - (MiniW - MiniRefreshW) // the buttons, not the teaser's extra width
}

// buildMini: the minimized overlay, a small pill with the wordmark and how
// many new stories wait. One click opens the briefing (founder,
// 2026-12-10: "you can just maximize it", no shortcut needed).
func buildMini(b briefing.Briefing, st UIState, m Measurer) Layout {
	T := Theme
	land := st.MiniLand
	if st.Teaser > 0 {
		land = MiniLand{} // a teaser is always shown awake
	}
	W := MiniWidth(b, st)
	L := Layout{W: W, H: MiniH}
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: W, H: MiniH, Radius: MiniRadius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	if st.Hover.Action == ActMinimize {
		L.Panel = append(L.Panel, Op{Kind: OpRoundRect, X: 2, Y: 2, W: W - 4, H: MiniH - 4, Radius: MiniRadius - 2, Fill: T.CardHover})
	}
	// The real wordmark (founder, 2026-12-11: "logo colors are wrong in the
	// minimized shortcut"): "afk" and the dot purple, "ed" white.
	wmH := 17.0
	wmScale := wmH / (WordmarkBottom - WordmarkTop)
	wy := (MiniH-wmH)/2 - WordmarkTop*wmScale
	logo := []Op{
		{Kind: OpPath, X: 16, Y: wy, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		{Kind: OpPath, X: 16, Y: wy, W: wmScale, Text: WordmarkEd, Fill: T.Text}, // white on dark, dark on light
		{Kind: OpPath, X: 16, Y: wy, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple}}
	tip := "Open AFKed"
	var badge Hit
	// Unread stories, the same count as the header's "N new stories"
	// (founder, 2026-12-14: "the totals for notifications on the minimize
	// arent adding up": it counted read stories too).
	if n, _ := unreadSummary(b); n > 0 {
		lbl := fmt.Sprint(n)
		if n > 99 {
			lbl = "99+"
		}
		bw := math.Max(24, m.Width(lbl, FontSmallB)+12)
		bx := W - MiniButtonsW(b, st) - 6 - bw
		if n > st.MiniSeen {
			// Something new since it was minimized: a soft glow ring.
			L.Panel[0].Border = TokBrandAfkPurple
			if st.MiniPulse > 0 && st.MiniPulse < 1 {
				// Three soft purple pulses (~1.2 s), then the steady ring.
				a := 0.30 * math.Abs(math.Sin(st.MiniPulse*3*math.Pi))
				L.Panel = append(L.Panel, Op{Kind: OpRoundRect, X: 1, Y: 1, W: W - 2, H: MiniH - 2, Radius: MiniRadius - 1, Fill: TokBrandAfkPurple, Alpha: math.Max(a, 0.01)})
			}
			tip = fmt.Sprintf("Open AFKed · %d new (%d since you minimized)", n, n-st.MiniSeen)
		}
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: bx, Y: (MiniH - 24) / 2, W: bw, H: 24, Radius: 12, Fill: actionPurple},
			Op{Kind: OpText, X: bx + (bw-m.Width(lbl, FontSmallB))/2, Y: (MiniH - lineH(FontSmallB)) / 2, Text: lbl, Font: FontSmallB, Color: 0xFFFFFF})
		if n <= st.MiniSeen {
			tip = fmt.Sprintf("Open AFKed · %d new", n)
		}
		// The count opens AFKed on what's new (founder, 2026-12-11: "when I
		// click the… number of how many notifications, it should also
		// maximize the app and take me into it").
		badge = Hit{X: bx - 4, Y: 0, W: bw + 8, H: MiniH, Action: ActMinimize, Index: 2, Key: true, Tip: fmt.Sprintf("See the %d new", n)}
	}
	// Maximize (founder, 2026-12-11: "it needs to be a maximize button that
	// will bring the window back up with the loading animation"): opens
	// AFKed through the loading screen onto a freshly checked Catch Up.
	rx := W - MiniRefreshW
	if st.Hover.Action == ActRefresh {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: rx + 2, Y: 6, W: MiniRefreshW - 8, H: MiniH - 12, Radius: (MiniH - 12) / 2, Fill: T.CardHover})
	}
	L.Header = append(L.Header, Op{Kind: OpLine, X: rx, Y: 10, W: 1, H: MiniH - 20, Fill: T.Divider})
	L.Header = append(L.Header, maximizeIcon(rx+(MiniRefreshW-4)/2, MiniH/2, T.Text2)...)
	L.Hits = []Hit{{X: rx, Y: 0, W: MiniRefreshW, H: MiniH, Action: ActRefresh, Index: 1, Key: true, Tip: "Open AFKed"}}
	left := rx
	if st.HasDiscord {
		dx := rx - MiniRefreshW - MiniDiscordGap
		dcol, dtip := T.Text2, "Open Discord"
		switch {
		case st.DiscordUp: // lit while Discord is in front, like Settings when open
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: dx + 2, Y: 6, W: MiniRefreshW - 8, H: MiniH - 12, Radius: (MiniH - 12) / 2, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.22)})
			dcol, dtip = TokBrandAfkPurple, "Minimize Discord"
		case st.Hover.Action == ActOpenDiscord:
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: dx + 2, Y: 6, W: MiniRefreshW - 8, H: MiniH - 12, Radius: (MiniH - 12) / 2, Fill: T.CardHover})
		}
		L.Header = append(L.Header, Op{Kind: OpLine, X: dx, Y: 10, W: 1, H: MiniH - 20, Fill: T.Divider})
		L.Header = append(L.Header, discordIcon(dx+(MiniRefreshW-4)/2, MiniH/2, dcol)...)
		L.Hits = append(L.Hits, Hit{X: dx, Y: 0, W: MiniRefreshW, H: MiniH, Action: ActOpenDiscord, Key: true, Tip: dtip})
		left = dx
	}
	// Starred Toolkit sites: a letter tile each, one click opens the site.
	tools := MiniTools(b, st)
	for k := len(tools) - 1; k >= 0; k-- {
		r := b.Resources[tools[k]]
		tx := left - MiniRefreshW
		hov := st.Hover.Action == ActResOpen && st.Hover.Index == tools[k]
		fill := T.CardHighlight
		if hov {
			fill = T.CardHover
		}
		L.Header = append(L.Header, Op{Kind: OpLine, X: left, Y: 10, W: 1, H: MiniH - 20, Fill: T.Divider})
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx + 6, Y: 8, W: MiniRefreshW - 12, H: MiniH - 16, Radius: 7, Fill: fill})
		letter := strings.ToUpper(string([]rune(r.Name)[:1]))
		lw := m.Width(letter, FontSmallB)
		L.Header = append(L.Header, Op{Kind: OpText, X: tx + (MiniRefreshW-lw)/2, Y: (MiniH - lineH(FontSmallB)) / 2, Text: letter, Font: FontSmallB, Color: T.Text})
		L.Header = append(L.Header, siteIcon(r.URL, tx+(MiniRefreshW-24)/2, (MiniH-24)/2, 24, 6))
		L.Hits = append(L.Hits, Hit{X: tx, Y: 0, W: MiniRefreshW, H: MiniH, Action: ActResOpen, Index: tools[k], Key: true, Tip: "Open " + r.Name})
		left = tx
	}
	if badge.W > 0 {
		L.Hits = append(L.Hits, badge)
	}
	L.Hits = append(L.Hits, Hit{X: 0, Y: 0, W: left, H: MiniH, Action: ActMinimize, Index: 1, Key: true, Tip: tip})
	if st.Teaser > 0 {
		if s, ok := b.StoryAt(st.Teaser - 1); ok {
			// The card grows a row: "New" and the headline; click to read.
			L.H = MiniH + TeaserH
			L.Panel[0].H, L.Panel[0].Radius = L.H, MiniRadius
			if len(L.Panel) > 1 {
				L.Panel = L.Panel[:1]
			}
			L.Panel = append(L.Panel, Op{Kind: OpLine, X: 14, Y: MiniH, W: W - 28, H: 1, Fill: T.Divider})
			if st.Hover.Action == ActOpen && st.Hover.Index == st.Teaser-1 {
				L.Panel = append(L.Panel, Op{Kind: OpRoundRect, X: 4, Y: MiniH + 3, W: W - 8, H: TeaserH - 7, Radius: 14, Fill: T.CardHover})
			}
			bw := m.Width("New", FontBadge) + 14
			ty := MiniH + (TeaserH-lineH(FontSmallB))/2
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: 14, Y: MiniH + (TeaserH-18)/2, W: bw, H: 18, Radius: 9, Fill: TokBrandAfkPurple},
				Op{Kind: OpText, X: 21, Y: MiniH + (TeaserH-lineH(FontBadge))/2, Text: "New", Font: FontBadge, Color: TokBrandCloudWhite},
				Op{Kind: OpText, X: 14 + bw + 8, Y: ty, Text: line1(m, s.Line(), FontSmallB, W-bw-40), Font: FontSmallB, Color: T.Text})
			L.Hits = append([]Hit{{X: 0, Y: MiniH, W: W, H: TeaserH, Action: ActOpen, Index: st.Teaser - 1, Key: true, Tip: "Read it"}}, L.Hits...)
		}
	}
	if land.Zero() {
		// The logo theme, as in the main window, around the small
		// wordmark; never once Soft Landing starts (Standby's "powered by"
		// stays exactly as it is: founder brief, 2026-12-14).
		wmW := WordmarkWidth * wmScale
		slot := &LogoSlot{Theme: logoOf(st), At: 0, X: 16, Y: (MiniH - wmH) / 2, W: wmW, H: wmH, BX: 6, BY: 3, BW: wmW + 18, BH: MiniH - 6}
		back, front := slot.fx(st.FireT)
		slot.NBack, slot.NFront = len(back), len(front)
		head := append(append(append([]Op{}, back...), logo...), front...)
		L.Header = append(head, L.Header...)
		L.Logo = slot
		return L
	}
	return softLand(L, logo, land, W, tip, st, m)
}

// softLand draws the small icon part-way through (or at the end of) Soft
// Landing. The pill is one solid colour, so a part's opacity is drawn by
// mixing its own colours toward the pill's: nothing is laid over a
// neighbour, and text and icons keep their crisp rendering. Order: the
// "powered by" reveal (its mask only ever covers empty pill), ".ai", the
// fading controls, then the wordmark above everything. The container
// never changes.
func softLand(L Layout, logo []Op, land MiniLand, W float64, tip string, st UIState, m Measurer) Layout {
	T := Theme
	H := MiniH
	bg := T.PanelBg
	if st.Hover.Action == ActMinimize {
		bg = T.CardHover
	}
	fade := func(c Color, op float64) Color { return Mix(c, bg, op) } // op: opacity 0..1
	var out []Op
	// Standby geometry: "powered by" + wordmark + "ai", centred.
	pw := m.Width("powered by", FontSmall)
	wmH := 13.0
	s2 := wmH / (WordmarkBottom - WordmarkTop)
	ww := WordmarkWidth * s2
	aiW := m.Width("ai", FontSmallB)
	x0 := math.Max(4, (W-(pw+6+ww+aiW))/2) // centred on the real measurements
	logoX2 := x0 + pw + 6
	// 1. "powered by": revealed right to left through a mask, 12 px in,
	// opacity 0 → 1.
	if e := land.Label; e > 0 {
		lx := x0 + 12*(1-e)
		ty := (H - lineH(FontSmall)) / 2
		out = append(out, Op{Kind: OpText, X: lx, Y: ty, Text: "powered by", Font: FontSmall, Color: fade(T.Text2, e)})
		if e < 1 {
			out = append(out, Op{Kind: OpRoundRect, X: lx - 2, Y: ty - 2, W: (1-e)*pw + 2, H: lineH(FontSmall) + 4, Fill: bg}) // the mask
		}
	}
	// 2. ".ai": opacity 0 → 1 from 3 px left.
	if e := land.Suffix; e > 0 {
		out = append(out, Op{Kind: OpText, X: logoX2 + ww - 3*(1-e), Y: (H-lineH(FontSmallB))/2 + 1, Text: "ai", Font: FontSmallB, Color: fade(TokBrandAfkPurple, e)})
	}
	// 3. Utility icons and badge: opacity 1 → 0, 5 px right, scale .94.
	if tools := L.Header; len(tools) > 0 && land.Tools < 1 {
		minX := W
		for _, o := range tools {
			if o.Kind == OpStroke { // points are absolute, offset by X
				for k := 0; k+1 < len(o.Pts); k += 2 {
					minX = math.Min(minX, o.X+o.Pts[k])
				}
				continue
			}
			minX = math.Min(minX, o.X)
		}
		e := land.Tools
		op := 1 - e
		moved := make([]Op, len(tools))
		copy(moved, tools)
		for i := range moved {
			moved[i].Pts = append([]float64(nil), moved[i].Pts...)
		}
		scaleOps(moved, (minX+W)/2, H/2, 1-0.06*e, 5*e)
		for _, o := range moved {
			switch o.Kind {
			case OpText:
				o.Color = fade(o.Color, op)
			case OpStroke, OpCheck:
				o.Color = fade(o.Color, op)
			case OpImage: // pictures: a veil over just the picture
				if o.Plate {
					o.Fill = fade(o.Fill, op)
				}
				out = append(out, o)
				if e > 0.001 {
					a := e
					if a >= 0.999 {
						a = 0 // opaque
					}
					out = append(out, Op{Kind: OpRoundRect, X: o.X - 0.5, Y: o.Y - 0.5, W: o.W + 1, H: o.H + 1, Radius: o.Radius, Fill: bg, Alpha: a})
				}
				continue
			default:
				o.Fill = fade(o.Fill, op)
				if o.HasBorder {
					o.Border = fade(o.Border, op)
				}
			}
			out = append(out, o)
		}
	}
	// 4. The wordmark: one continuous glide and scale, on top.
	e := land.Logo
	s1 := logo[0].W
	sc := s1 + (s2-s1)*e
	x := logo[0].X + (logoX2-logo[0].X)*e
	y := (H-(WordmarkBottom-WordmarkTop)*sc)/2 - WordmarkTop*sc
	for _, o := range logo {
		o.X, o.Y, o.W = x, y, sc
		out = append(out, o)
	}
	L.Header = out
	// Hidden controls can't be clicked: once they're gone, the whole icon
	// opens AFKed (and the pointer arriving wakes it first).
	if land.Tools >= 1 {
		L.Hits = []Hit{{X: 0, Y: 0, W: W, H: H, Action: ActMinimize, Index: 1, Key: true, Tip: tip}}
	}
	return L
}

// TeaserH: the minimized icon's new-story row.
const TeaserH = 46.0

// MiniTeaserW: the icon widens to fit a headline while the teaser shows.
const MiniTeaserW = 340.0

// discordIcon: a chat bubble (a generic glyph, not Discord's logo).
func discordIcon(cx, cy float64, c Color) []Op {
	return []Op{
		{Kind: OpStroke, Pts: []float64{cx - 8, cy - 6, cx + 8, cy - 6, cx + 8, cy + 4, cx - 1, cy + 4, cx - 5, cy + 8, cx - 5, cy + 4, cx - 8, cy + 4, cx - 8, cy - 6}, Color: c, W: 1.8},
		{Kind: OpRoundRect, X: cx - 4.5, Y: cy - 2.5, W: 3, H: 3, Radius: 1.5, Fill: c},
		{Kind: OpRoundRect, X: cx + 1.5, Y: cy - 2.5, W: 3, H: 3, Radius: 1.5, Fill: c},
	}
}

// AutoScrollSpeed: middle-button autoscroll speed (DIPs/second) for a
// pointer dy DIPs from where the wheel was pressed: a small dead zone, then
// faster the further away, like a browser.
func AutoScrollSpeed(dy float64) float64 {
	const dead = 8.0
	a := math.Abs(dy)
	if a <= dead {
		return 0
	}
	v := (a - dead) * 9
	if v > 4000 {
		v = 4000
	}
	if dy < 0 {
		return -v
	}
	return v
}

// ScrollForBar: the scroll position that puts the scrollbar thumb's centre
// at pointer y (DIPs) in a view starting at viewY of height viewH.
func ScrollForBar(y, viewY, viewH, barH, maxScroll float64) float64 {
	track := viewH - barH
	if track <= 0 || maxScroll <= 0 {
		return 0
	}
	return Clamp((y-viewY-barH/2)/track, 0, 1) * maxScroll
}

// fitFloats keeps hover cards inside the visible part of the content
// (founder, 2026-12-14: a bottom-row talent's card was cut off below):
// a card that would cross the bottom moves up, never above the top.
func fitFloats(L *Layout, scroll float64) {
	if L.ViewH <= 0 {
		return
	}
	scroll = math.Max(0, math.Min(scroll, L.MaxScroll))
	type box struct{ top, bottom float64 }
	cards := map[int]*box{}
	for _, o := range L.Content {
		if o.Float == 0 {
			continue
		}
		b := cards[o.Float]
		if b == nil {
			b = &box{o.Y, o.Y}
			cards[o.Float] = b
		}
		b.top, b.bottom = math.Min(b.top, o.Y), math.Max(b.bottom, o.Y+math.Max(o.H, lineH(o.Font)))
	}
	if len(cards) == 0 {
		return
	}
	shift := map[int]float64{}
	for id, b := range cards {
		limit := scroll + L.ViewH - 8
		if b.bottom > limit {
			shift[id] = -math.Min(b.bottom-limit, math.Max(0, b.top-scroll-8))
		}
	}
	for i := range L.Content {
		if d := shift[L.Content[i].Float]; d != 0 {
			L.Content[i].Y += d
		}
	}
}

// lineKey: a line's words, lower case, for "said already?".
func lineKey(t string) string {
	return strings.ToLower(strings.Join(strings.FieldsFunc(t, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " "))
}

var reSentenceEnd = regexp.MustCompile(`([.!?])\s+`)

// splitSentences splits a paragraph at sentence ends (keeping them).
func splitSentences(t string) []string {
	t = reSentenceEnd.ReplaceAllString(strings.TrimSpace(t), "$1\x00")
	var out []string
	for _, s := range strings.Split(t, "\x00") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// repeats: one text is the other, or holds it, by words (case, punctuation
// and spacing aside).
func repeats(a, b string) bool {
	ka, kb := lineKey(a), lineKey(b)
	if ka == "" || kb == "" {
		return false
	}
	return strings.Contains(ka, kb) || strings.Contains(kb, ka)
}
