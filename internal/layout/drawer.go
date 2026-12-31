package layout

import (
	"afked/internal/arcade"
	"math"
	"strconv"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// Navigation drawer (UI & Animation Handoff §14): hidden by default, slides
// out from the left from the menu icon beside the wordmark. Closes on a
// destination, a click outside it, Escape or the menu icon.

// Nav destinations (Hit.Index for ActNav).
const (
	NavHome = iota + 1
	NavGames
	NavDiscover
	NavGuides
	NavBuilds
	NavVideos
	NavCommunity
	NavRewards
	NavSettings
	NavResources // legacy route: now the Toolkit tab
	NavAbout
	NavFeedback // Make AFKed Better
	NavBuildLab // Build Lab (ADR-0023)
	NavJourney  // Your Journey (AFKed XP)
	NavArcade   // AFK Arcade
)

type navItem struct {
	id      int
	label   string
	count   int  // games tracked (My Games), shown as a quiet number
	game    int  // recent game: index into b.MyGames (+1); 0 = not a game
	indent  bool // shown under My Games
	fav     bool // a favorite game (thumbnail before its name)
	current bool // the game being viewed
	hint    bool // a quiet line of help, not clickable
}

// navItems: the drawer is global navigation only (founder, 2026-12-07);
// game categories live in the tab bar under the banner.
func navItems(b briefing.Briefing) []navItem {
	// Navigation handoff (2026-12-10): the sidebar is for switching games,
	// recent games, Discover Games, feedback, Settings and About. The
	// game's content lives in the tabs (Catch Up replaced Home, Toolkit
	// replaced Resources), so nothing here duplicates a tab.
	var items []navItem
	// Briefing: back to this game's Catch Up, checked, like the logo
	// (founder, 2026-12-11).
	if b.GameKey != "" {
		items = append(items, navItem{id: NavHome, label: "Briefing"})
	}
	if len(b.MyGames) > 0 {
		items = append(items, navItem{id: NavGames, label: "My Games", count: len(b.MyGames)})
		// Only the games the player starred (founder, 2026-12-11: "remove
		// any games off side bar that aren't favorited"), the one being
		// viewed included, so switching to it doesn't drop it.
		f := 0
		for i, g := range b.MyGames {
			if g.Favorite && f < 8 {
				items = append(items, navItem{id: NavGames, label: g.Name, game: i + 1, indent: true, fav: true, current: g.Key == b.GameKey})
				f++
			}
		}
		if f == 0 {
			items = append(items, navItem{label: "Star games in My Games to keep them here", hint: true})
		}
	}
	if len(b.Discover) > 0 || len(b.MyGames) > 1 {
		items = append(items, navItem{id: NavDiscover, label: "Discover games"})
	}
	// Build Lab is archived (founder, 2026-12-28: tabled; v0.95.1): no
	// menu entry. Saved builds stay in the player's data, untouched.
	if !BuildLabArchived {
		items = append(items, navItem{id: NavBuildLab, label: "Build Lab"})
	}
	// No Side Quests entry (founder, 2026-12-14: "remove the tavern from
	// the slider bar, should only be accessed through wow"): The Tavern
	// opens from WoW Forever's own Side Quests tab.
	return append(items, navItem{id: NavFeedback, label: "Help make AFKed better"}, navItem{id: NavSettings, label: "Settings"}, navItem{id: NavAbout, label: "About AFKed"})
}

// BuildLabArchived: Build Lab is hidden from the app (v0.95.1). Its code
// and every saved build are kept; turning this off brings it back.
const BuildLabArchived = true

// navActive is the destination for the current view.
func navActive(b briefing.Briefing, st UIState) int {
	switch st.Page {
	case PageSettings:
		return NavSettings
	case PageGames:
		return NavGames
	case PageDiscover:
		return NavDiscover
	case PageBuildLab:
		return NavBuildLab
	case PageArcade:
		return NavArcade
	case PageAbout:
		return NavAbout
	case PageFeedback:
		return NavFeedback
	}
	return NavHome
}

// Pages beyond the briefing tabs.
const (
	PageGames     = "games"
	PageDiscover  = "discover"
	PageSettings  = "settings"
	PageSearch    = "search"
	PageResources = "resources" // legacy route: the Toolkit tab
	PageAbout     = "about"
	PageFix       = "fix" // "Which game is this?" (player picks the identity)
)

// headerBar draws the compact header (§15): menu, wordmark, "Your Gaming
// Intelligence Agent", settings, close. Returns the bottom edge.
// gear: a small settings cog drawn as strokes (no icon font needed).
func gear(cx, cy float64, c Color) []Op {
	var ring []float64
	for i := 0; i <= 40; i++ {
		a := 2 * math.Pi * float64(i) / 40
		ring = append(ring, cx+5.2*math.Cos(a), cy+5.2*math.Sin(a))
	}
	ops := []Op{{Kind: OpStroke, Pts: ring, Color: c, W: 1.8}}
	for k := 0; k < 8; k++ {
		a := 2 * math.Pi * float64(k) / 8
		ops = append(ops, Op{Kind: OpStroke, Pts: []float64{cx + 6*math.Cos(a), cy + 6*math.Sin(a), cx + 8.4*math.Cos(a), cy + 8.4*math.Sin(a)}, Color: c, W: 2.4})
	}
	return append(ops, Op{Kind: OpRoundRect, X: cx - 1.8, Y: cy - 1.8, W: 3.6, H: 3.6, Radius: 1.8, Fill: c})
}

// WithDrawer: base (built with the drawer closed) with the drawer layered
// at st.DrawerT. A slide frame costs the drawer alone, not a whole page
// build (founder, 2026-12-19: "the sidebar slider is still choppy when it
// slides out"). base is not changed.
func WithDrawer(base Layout, b briefing.Briefing, st UIState, m Measurer) Layout {
	L := base
	L.Top = append([]Op(nil), base.Top...)
	L.Hits = append([]Hit(nil), base.Hits...)
	addDrawer(&L, b, st, m)
	return L
}

// addDrawer layers the navigation drawer over a built layout. st.DrawerT
// (0..1, eased by the overlay) slides it in. Its hits come first; any other
// click closes it.
func addDrawer(L *Layout, b briefing.Briefing, st UIState, m Measurer) {
	if st.DrawerT <= 0 {
		return
	}
	T := Theme
	t := easeOut(st.DrawerT)
	dw := math.Min(276, L.W*0.72) // room for full game names (founder: "super messy")
	x0 := -dw + dw*t
	var O []Op
	O = append(O, Op{Kind: OpRoundRect, X: 0, Y: 0, W: L.W, H: L.H, Radius: T.Radius, Fill: 0x000000, Alpha: 0.45 * t})
	O = append(O, Op{Kind: OpRoundRect, X: x0, Y: 0, W: dw, H: L.H, Radius: T.Radius, Fill: TokBrandGraphite, Border: T.PanelBorder, HasBorder: true})
	var hits []Hit
	// Drawer header: menu icon (closes) + wordmark, aligned with the
	// application header (shared chrome).
	c := ChromeFor(L.W)
	top := (c.HeaderH - c.Hit) / 2
	mx := x0 + c.PadX - (c.Hit-c.Icon)/2
	O = append(O, menuIcon(mx+c.Hit/2, top+c.Hit/2, T.Text)...)
	hits = append(hits, Hit{X: mx, Y: top, W: c.Hit, H: c.Hit, Action: ActMenu, Tip: "Close menu", Key: true})
	wmScale := 20 / (WordmarkBottom - WordmarkTop)
	wx := mx + c.Hit + c.Gap - (c.Hit-c.Icon)/2
	wb := (c.HeaderH-20)/2 - WordmarkTop*wmScale
	O = append(O,
		Op{Kind: OpPath, X: wx, Y: wb, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: wx, Y: wb, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: wx, Y: wb, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple})
	// The menu's logo doesn't refresh (founder, 2026-12-11: "I don't like
	// afked click refreshes it in the slide"): it closes the menu.
	hits = append(hits, Hit{X: wx - 2, Y: top, W: WordmarkWidth*wmScale + 6, H: c.Hit, Action: ActMenu, Tip: "Close menu", Key: true})
	y := c.HeaderH + 6
	active := navActive(b, st)
	f := Font{Size: 14, Line: 20, Weight: 600}
	for _, it := range navItems(b) {
		if it.hint {
			for _, ln := range Wrap(m, it.label, FontSmall, dw-60, 2) {
				O = append(O, Op{Kind: OpText, X: x0 + 36, Y: y + 4, Text: ln, Font: FontSmall, Color: T.Text3})
				y += lineH(FontSmall)
			}
			y += 10
			continue
		}
		if it.id == NavFeedback {
			O = append(O, Op{Kind: OpLine, X: x0 + 16, Y: y + 4, W: dw - 32, H: 1, Fill: T.Divider})
			y += 10
		}
		if it.id == NavSettings {
			// Share, just above Settings (founder handoff, 2026-12-11).
			y += 6
			O = append(O, Op{Kind: OpText, X: x0 + 16, Y: y, Text: line1(m, ShareHeadline, FontSmall, dw-32), Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall) + 6
			so, sh := shareButton(m, x0+12, y, dw-24, ShareSidebarLabel, false, TokBrandGraphite, st)
			O = append(O, so...)
			hits = append(hits, sh)
			y += 36 + 10
		}
		rh := 38.0
		fill := Color(TokBrandGraphite)
		col := T.Text2
		switch {
		case it.id == active:
			fill, col = Mix(TokBrandAfkPurple, TokBrandGraphite, 0.16), T.Text
		case st.Hover.Action == ActNav && st.Hover.Index == it.id:
			fill, col = T.CardHover, T.Text
		}
		if it.game > 0 {
			rh = 32
			act := it.game - 1
			hov := st.Hover.Action == ActGame && st.Hover.Index == act
			gf, gc := Color(TokBrandGraphite), T.Text2
			if it.current {
				gf, gc = Mix(TokBrandAfkPurple, TokBrandGraphite, 0.16), T.Text
			}
			if hov {
				gf, gc = T.CardHover, T.Text
			}
			tx := x0 + 36.0
			O = append(O, Op{Kind: OpRoundRect, X: x0 + 22, Y: y, W: dw - 32, H: rh, Radius: 8, Fill: gf})
			if it.fav {
				// A small picture of the game (its art, else its logo,
				// else a star), so the list reads at a glance.
				g := b.MyGames[act]
				art := g.Art
				if !st.img(art) {
					art = g.Logo
				}
				if st.img(art) {
					O = append(O, Op{Kind: OpImage, X: x0 + 32, Y: y + (rh-18)/2, W: 32, H: 18, Radius: 4, Text: art, Contain: art == g.Logo, Center: true})
					tx = x0 + 72
				} else {
					O = append(O, starIcon(x0+44, y+rh/2, 6, T.Warning, true)...)
					tx = x0 + 58
				}
			}
			O = append(O, Op{Kind: OpText, X: tx, Y: y + (rh-lineH(FontSmallB))/2, Text: line1(m, it.label, FontSmallB, dw-(tx-x0)-16), Font: FontSmallB, Color: gc})
			hits = append(hits, Hit{X: x0 + 22, Y: y, W: dw - 32, H: rh, Action: ActGame, Index: act, Key: true, Tip: "Open the " + it.label + " briefing"})
			y += rh + 2
			continue
		}
		O = append(O, Op{Kind: OpRoundRect, X: x0 + 10, Y: y, W: dw - 20, H: rh, Radius: 8, Fill: fill})
		if it.id == active {
			O = append(O, Op{Kind: OpRoundRect, X: x0 + 10, Y: y + 9, W: 3, H: rh - 18, Radius: 1.5, Fill: TokBrandAfkPurple})
		}
		lx := x0 + 26
		if it.id == NavArcade {
			if arcade.ThemeFor(b.GameKey).Icon == "tankard" {
				O = append(O, tankardIcon(lx+9, y+rh/2, col)...)
			} else {
				O = append(O, controllerIcon(lx+9, y+rh/2, col)...)
			}
			lx += 26
		}
		O = append(O, Op{Kind: OpText, X: lx, Y: y + (rh-lineH(f))/2, Text: it.label, Font: f, Color: col})
		if it.count > 0 {
			n := strconv.Itoa(it.count)
			O = append(O, Op{Kind: OpText, X: x0 + dw - 26 - m.Width(n, FontSmall), Y: y + (rh-lineH(FontSmall))/2, Text: n, Font: FontSmall, Color: T.Text2})
		}
		hits = append(hits, Hit{X: x0 + 10, Y: y, W: dw - 20, H: rh, Action: ActNav, Index: it.id, Key: true})
		y += rh + 2
	}
	L.Top = O
	// Drawer first, then a catch-all: clicking outside closes it.
	hits = append(hits, Hit{X: x0, Y: 0, W: dw, H: L.H, Action: ActNone},
		Hit{X: 0, Y: 0, W: L.W, H: L.H, Action: ActMenu})
	L.Hits = append(hits, L.Hits...)
}

// buildGames is the My Games page: every game AFKed has seen, most recent
// first; a click opens that game's latest briefing.
func buildGames(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "My Games", Font: Font{Size: 22, Line: 28, Weight: 700}, Color: T.Text})
	y += 30
	played, installed := 0, 0
	for _, g := range b.MyGames {
		if g.Installed {
			installed++
		} else {
			played++
		}
	}
	sub := count(played, "game AFKed keeps up with", "games AFKed keeps up with")
	if installed > 0 {
		sub += " · " + count(installed, "more installed", "more installed")
	}
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: sub, Font: FontSmall, Color: T.Text2})
	y += 28
	headerH := y
	cols := 1
	if inner >= 560 {
		cols = 2
	}
	gap := 12.0
	cw := (inner - gap*float64(cols-1)) / float64(cols)
	ch := 76.0
	cy := 0.0
	col := 0
	for i, g := range b.MyGames {
		if g.Installed && (i == 0 || !b.MyGames[i-1].Installed) {
			// Installed but not played yet: AFKed already knows them.
			if i > 0 {
				cy += ch + gap + 8
			}
			L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy, Text: "INSTALLED · NOT PLAYED YET", Font: FontSmallB, Color: T.Text3})
			cy += lineH(FontSmallB) + 8
			col = 0
		} else if i > 0 && col == 0 {
			cy += ch + gap
		}
		x := pad + float64(col)*(cw+gap)
		col = (col + 1) % cols
		fill := T.CardBg
		if st.Hover.Action == ActGame && st.Hover.Index == i {
			fill = T.CardHover
		}
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: x, Y: cy, W: cw, H: ch, Radius: T.CardRadius, Fill: fill})
		// Every tile has art so names line up: Steam art, else the
		// official logo on a dark tile, else the game's initials.
		tx := x + 142
		ax, ay, aw, ah := x+10, cy+10, 120.0, ch-20
		switch {
		case st.img(g.Art):
			L.Content = append(L.Content, Op{Kind: OpImage, X: ax, Y: ay, W: aw, H: ah, Radius: 8, Text: g.Art})
		case st.img(g.Logo):
			L.Content = append(L.Content,
				Op{Kind: OpRoundRect, X: ax, Y: ay, W: aw, H: ah, Radius: 8, Fill: Mix(0x000000, T.CardBg, 0.45)},
				Op{Kind: OpImage, X: ax + 10, Y: ay + 6, W: aw - 20, H: ah - 12, Text: g.Logo, Contain: true, Center: true})
		default:
			L.Content = append(L.Content, monogramTile(m, g.Name, ax, ay, aw, ah)...)
		}
		for _, ln := range Wrap(m, g.Name, FontSmallB, x+cw-tx-12, 1) {
			L.Content = append(L.Content, Op{Kind: OpText, X: tx, Y: cy + 16, Text: ln, Font: FontSmallB, Color: T.Text})
		}
		meta := "Not played yet"
		if g.Installed {
			meta = "Installed"
		} else if !g.LastPlayed.IsZero() {
			meta = "Played " + briefing.Ago(g.LastPlayed, now) // "Played 2h ago", "Played yesterday"
		}
		if g.Current {
			meta = "Playing now"
		}
		L.Content = append(L.Content, Op{Kind: OpText, X: tx, Y: cy + 40, Text: meta, Font: FontSmall, Color: T.Text2})
		// Favorite star (founder, 2026-12-11: "favorite in my games"):
		// favorites are what the side menu lists.
		scol := T.Text3
		if g.Favorite {
			scol = T.Warning
		}
		L.Content = append(L.Content, starIcon(x+cw-24, cy+ch/2, 8, scol, g.Favorite)...)
		ftip := "Favorite: keep " + g.Name + " in the side menu"
		if g.Favorite {
			ftip = "Remove " + g.Name + " from the side menu"
		}
		L.Hits = append(L.Hits, Hit{X: x + cw - 42, Y: cy, W: 38, H: ch, Action: ActGameFav, Index: i, InContent: true, Key: true, Tip: ftip})
		L.Hits = append(L.Hits, Hit{X: x, Y: cy, W: cw, H: ch, Action: ActGame, Index: i, InContent: true})
	}
	if len(b.MyGames) > 0 {
		cy += ch
	}
	L.ContentH = cy + 16
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// buildDiscover: games like this one the player doesn't have yet (the
// existing Game Discovery, as a page).
func buildDiscover(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	// Founder (2026-12-10): "game discovery needs to be games that I play
	// and I click them and it takes me to that briefing". Your games come
	// first, then suggestions; every row opens that game's briefing.
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Discover games", Font: Font{Size: 22, Line: 28, Weight: 700}, Color: T.Text})
	y += 30
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Click a game to open its briefing.", Font: FontSmall, Color: T.Text2})
	y += 26
	// Search (founder, 2026-12-14: "In the discovery games is there a search
	// bar? Needs to be"): filters your games and the suggestions, and finds
	// any other game AFKed knows.
	y = searchBox(&L, st, m, pad, inner, y, "Search games")
	headerH := y
	q := foldName(strings.TrimSpace(st.Query))
	matches := func(name string) bool { return q == "" || strings.Contains(foldName(name), q) }

	var O []Op
	cy := 0.0
	rh := 60.0
	thumbW := 96.0
	cols := 1
	if inner >= 600 {
		cols = 2
	}
	colW := (inner - float64(cols-1)*10) / float64(cols)
	section := func(title string) {
		O = append(O, Op{Kind: OpText, X: pad, Y: cy, Text: title, Font: FontTitle, Color: T.Text})
		cy += lineH(FontTitle) + 8
	}
	type row struct {
		name, sub, art string
		hit            Hit
		star           int // >=0: b.MyGames index with a favorite star
		fav            bool
	}
	grid := func(rows []row) {
		for k, r := range rows {
			x := pad + float64(k%cols)*(colW+10)
			ry := cy + float64(k/cols)*(rh+10)
			hit := r.hit
			hov := st.Hover.Action == hit.Action && st.Hover.Index == hit.Index && st.Hover.Action != ActNone
			fill := T.CardBg
			if hov {
				fill = T.CardHover
			}
			O = append(O, Op{Kind: OpRoundRect, X: x, Y: ry, W: colW, H: rh, Radius: T.CardRadius, Fill: fill})
			tx := x + 12
			if r.art != "" && st.img(r.art) {
				O = append(O, Op{Kind: OpImage, X: x + 8, Y: ry + 8, W: thumbW, H: rh - 16, Radius: 6, Text: r.art})
				tx = x + 8 + thumbW + 12
			} else {
				O = append(O, Op{Kind: OpRoundRect, X: x + 8, Y: ry + 8, W: 44, H: rh - 16, Radius: 6, Fill: T.CardHighlight})
				letter := strings.ToUpper(string([]rune(r.name)[:1]))
				lw := m.Width(letter, FontTitle)
				O = append(O, Op{Kind: OpText, X: x + 8 + (44-lw)/2, Y: ry + (rh-lineH(FontTitle))/2, Text: letter, Font: FontTitle, Color: T.Text})
				tx = x + 8 + 44 + 12
			}
			tw := x + colW - tx - 28
			if r.star >= 0 {
				tw -= 30
				scol := T.Text3
				if r.fav {
					scol = T.Warning
				}
				O = append(O, starIcon(x+colW-48, ry+rh/2, 8, scol, r.fav)...)
				tip := "Favorite: keep " + r.name + " in the side menu"
				if r.fav {
					tip = "Remove " + r.name + " from favorites"
				}
				L.Hits = append(L.Hits, Hit{X: x + colW - 64, Y: ry, W: 32, H: rh, Action: ActGameFav, Index: r.star, InContent: true, Key: true, Tip: tip})
			}
			ty := ry + (rh-lineH(FontSmallB)-lineH(FontSmall))/2
			O = append(O, Op{Kind: OpText, X: tx, Y: ty, Text: line1(m, r.name, FontSmallB, tw), Font: FontSmallB, Color: T.Text})
			O = append(O, Op{Kind: OpText, X: tx, Y: ty + lineH(FontSmallB), Text: line1(m, r.sub, FontSmall, tw), Font: FontSmall, Color: T.Text2})
			O = append(O, Op{Kind: OpText, X: x + colW - 22, Y: ry + (rh-lineH(FontBody))/2, Text: "›", Font: FontBody, Color: T.Text2})
			hit.X, hit.Y, hit.W, hit.H, hit.InContent, hit.Key = x, ry, colW, rh, true, true
			L.Hits = append(L.Hits, hit)
		}
		n := (len(rows) + cols - 1) / cols
		cy += float64(n)*(rh+10) + 14
	}

	// The query names a game AFKed doesn't have: say so before showing
	// another game in its series (founder, 2026-12-17).
	if q != "" {
		if note := NotInAFKed(st.Query, SearchGames(st.Query, 6)); note != "" {
			for _, ln := range Wrap(m, note, FontSmallB, inner, 2) {
				O = append(O, Op{Kind: OpText, X: pad, Y: cy, Text: ln, Font: FontSmallB, Color: T.Text2})
				cy += lineH(FontSmallB)
			}
			cy += 10
		}
	}
	var mine []row
	shown := map[string]bool{}
	for i, g := range b.MyGames {
		// The open game stays off the list, except when it's what the
		// search asks for (QA v0.94.7-RC1: "dark souls iii" with Dark Souls
		// III open listed only Dark Souls Remastered).
		if (g.Key == b.GameKey && q == "") || !matches(g.Name) {
			continue
		}
		shown[g.Key] = true
		sub := "Installed · not played with AFKed yet"
		if !g.LastPlayed.IsZero() {
			sub = briefing.LastPlayed(g.LastPlayed, now)
		}
		if g.Current {
			sub = "Playing now"
		} else if g.Key == b.GameKey {
			sub = "Open now"
		}
		art := g.Art
		if art == "" {
			art = g.Logo
		}
		mine = append(mine, row{g.Name, sub, art, Hit{Action: ActGame, Index: i, Tip: "Open the " + g.Name + " briefing"}, i, g.Favorite})
	}
	if len(mine) > 0 {
		section("Your games")
		grid(mine)
	}
	var sug []row
	for i, s := range b.Discover {
		if !matches(s.Name) {
			continue
		}
		shown[s.GameID] = true
		art := s.Image
		if art == "" {
			art = sources.SteamHeader(s.SteamAppID)
		}
		sub := s.Reason
		if sub == "" {
			sub = s.Blurb
		}
		sug = append(sug, row{s.Name, sub, art, Hit{Action: ActDiscoverGame, Index: i, URL: s.GameID, Tip: "Open the " + s.Name + " briefing"}, -1, false})
	}
	if len(sug) > 0 {
		section("Worth a look, if you like " + briefing.ShortName(b.GameName))
		grid(sug)
	}
	// Any other game AFKed knows, when searching.
	var more []row
	if q != "" {
		for k, g := range SearchGames(st.Query, 12) {
			if shown[g.Key] {
				continue
			}
			sub := "Open its briefing"
			if g.Key == b.GameKey || strings.HasPrefix(b.GameKey, g.Key+"@") {
				sub = "Open now"
			}
			more = append(more, row{g.Name, sub, sources.SteamHeader(g.SteamAppID), Hit{Action: ActDiscoverGame, Index: 1000 + k, URL: g.Key, Tip: "Open the " + g.Name + " briefing"}, -1, false})
		}
	}
	if len(more) > 0 {
		section("More games")
		grid(more)
	}
	switch {
	case q != "" && len(mine)+len(sug)+len(more) == 0:
		O = append(O, Op{Kind: OpText, X: pad, Y: cy, Text: Wrap(m, "No game matches “"+strings.TrimSpace(st.Query)+"”.", FontBody, inner, 1)[0], Font: FontBody, Color: T.Text2})
		cy += lineH(FontBody) + 12
		// Ask for it, as header search does (QA v0.95.2-RC1: Discover's
		// games search had no request chip).
		if len([]rune(strings.TrimSpace(st.Query))) >= 3 {
			l := "Request \"" + trimTo(m, strings.TrimSpace(st.Query), FontSmallB, inner*0.5) + "\" in AFKed →"
			cw := m.Width(l, FontSmallB) + 28
			fill := Mix(actionPurple, T.CardBg, 0.22)
			if st.Hover.Action == ActRequestGame {
				fill = Mix(actionPurple, T.CardBg, 0.4)
			}
			O = append(O, Op{Kind: OpRoundRect, X: pad, Y: cy, W: cw, H: 34, Radius: 8, Fill: fill, Border: actionPurple, HasBorder: true},
				Op{Kind: OpText, X: pad + 14, Y: cy + (34-lineH(FontSmallB))/2, Text: l, Font: FontSmallB, Color: T.Text})
			L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: cw, H: 34, Action: ActRequestGame, URL: strings.TrimSpace(st.Query), InContent: true, Key: true, Tip: "Request a game: opens your email app to the founder"})
			cy += 34 + 6
			O = append(O, Op{Kind: OpText, X: pad, Y: cy, Text: RequestFallback, Font: FontSmall, Color: T.Text3})
			cy += lineH(FontSmall) + 12
		}
	case len(mine) == 0 && len(sug) == 0 && q == "":
		O = append(O, Op{Kind: OpText, X: pad, Y: cy, Text: "Play a few games with AFKed running and they'll show up here.", Font: FontBody, Color: T.Text2})
		cy += lineH(FontBody) + 12
	}
	L.Content = O
	L.ContentH = cy + 8
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// lockIcon: a padlock; the shackle opens when unlocked.
func lockIcon(cx, cy float64, c Color, open bool) []Op {
	var arc []float64
	ox := 0.0
	if open {
		ox = 3.5
	}
	for i := 0; i <= 16; i++ {
		a := math.Pi + math.Pi*float64(i)/16
		arc = append(arc, cx+ox+3.6*math.Cos(a), cy-2+3.6*math.Sin(a))
	}
	if open {
		arc = append([]float64{cx + ox - 3.6, cy - 2}, arc...) // left leg short: open
	} else {
		arc = append([]float64{cx - 3.6, cy + 1}, arc...)
		arc = append(arc, cx+3.6, cy+1)
	}
	return []Op{{Kind: OpStroke, Pts: arc, Color: c, W: 1.8},
		{Kind: OpRoundRect, X: cx - 5.5, Y: cy, W: 11, H: 8, Radius: 2, Fill: c}}
}

// searchIcon: a magnifier drawn as strokes.
func searchIcon(cx, cy float64, c Color) []Op {
	var ring []float64
	for i := 0; i <= 32; i++ {
		a := 2 * math.Pi * float64(i) / 32
		ring = append(ring, cx-1.5+5.2*math.Cos(a), cy-1.5+5.2*math.Sin(a))
	}
	return []Op{{Kind: OpStroke, Pts: ring, Color: c, W: 1.8},
		{Kind: OpStroke, Pts: []float64{cx + 2.3, cy + 2.3, cx + 6.5, cy + 6.5}, Color: c, W: 2}}
}

// refreshIcon: a circular arrow drawn as strokes.
func refreshIcon(cx, cy float64, c Color) []Op {
	var arc []float64
	for i := 0; i <= 30; i++ {
		a := -math.Pi/2 + 0.35 + (2*math.Pi-0.9)*float64(i)/30
		arc = append(arc, cx+6.5*math.Cos(a), cy+6.5*math.Sin(a))
	}
	ex, ey := arc[len(arc)-2], arc[len(arc)-1]
	return []Op{{Kind: OpStroke, Pts: arc, Color: c, W: 1.8},
		{Kind: OpStroke, Pts: []float64{ex - 4.2, ey - 1.2, ex, ey, ex + 0.6, ey - 4.4}, Color: c, W: 1.8}}
}

// monogramTile: a game's initials on a quiet tile (no art or logo known).
func monogramTile(m Measurer, name string, x, y, w, h float64) []Op {
	T := Theme
	var ini []rune
	for _, f := range strings.FieldsFunc(name, func(r rune) bool { return r == ' ' || r == ':' || r == '-' }) {
		r := []rune(f)
		if len(r) > 0 && (r[0] >= 'A' && r[0] <= 'Z' || r[0] >= '0' && r[0] <= '9') {
			ini = append(ini, r[0])
		}
		if len(ini) == 2 {
			break
		}
	}
	if len(ini) == 0 && len([]rune(name)) > 0 {
		ini = []rune(strings.ToUpper(string([]rune(name)[:1])))
	}
	f := Font{Size: 22, Line: 28, Weight: 800}
	t := string(ini)
	return []Op{
		{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 8, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.18)},
		{Kind: OpText, X: x + (w-m.Width(t, f))/2, Y: y + (h-lineH(f))/2, Text: t, Font: f, Color: Mix(TokBrandAfkPurple, T.Text, 0.55)},
	}
}

// RequestFallback sits under every "Request a game" chip (QA v0.95.2-RC3:
// on a PC whose email links open another app, the chip seemed to do
// nothing).
const RequestFallback = "No email app? Write to feedback@afked.ai."
