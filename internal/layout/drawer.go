package layout

import (
	"math"
	"strings"
	"time"

	"afked/internal/briefing"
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
)

type navItem struct {
	id    int
	label string
}

// navItems: the drawer is global navigation only (founder, 2026-12-07);
// game categories live in the tab bar under the banner.
func navItems(b briefing.Briefing) []navItem {
	items := []navItem{{NavHome, "Home"}}
	if len(b.MyGames) > 0 {
		items = append(items, navItem{NavGames, "My Games"})
	}
	if len(b.Discover) > 0 {
		items = append(items, navItem{NavDiscover, "Discover games"})
	}
	return append(items, navItem{NavSettings, "Settings"})
}

// navActive is the destination for the current view.
func navActive(b briefing.Briefing, st UIState) int {
	switch st.Page {
	case PageSettings:
		return NavSettings
	case PageGames:
		return NavGames
	case PageDiscover:
		return NavDiscover
	}
	return NavHome
}

// Pages beyond the briefing tabs.
const (
	PageGames    = "games"
	PageDiscover = "discover"
	PageSettings = "settings"
	PageSearch   = "search"
)

// headerBar draws the compact header (§15): menu, wordmark, "Your Gaming
// Intelligence Agent", settings, close. Returns the bottom edge.
func headerBar(L *Layout, st UIState, m Measurer, width, pad, y, reserve float64) float64 {
	T := Theme
	// Menu icon.
	mb := 30.0
	mx, my := pad-6, y-5
	if st.Hover.Action == ActMenu || st.DrawerT > 0 {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: mx, Y: my, W: mb, H: mb, Radius: 8, Fill: T.CardHover})
	}
	for k := 0; k < 3; k++ {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: mx + 8, Y: my + 9 + float64(k)*5.5, W: 14, H: 2, Radius: 1, Fill: T.Text2})
	}
	L.Hits = append(L.Hits, Hit{X: mx, Y: my, W: mb, H: mb, Action: ActMenu})
	x := mx + mb + 8
	wmH := 20.0
	wmScale := wmH / (WordmarkBottom - WordmarkTop)
	wmBase := -WordmarkTop*wmScale + 2
	L.Header = append(L.Header,
		Op{Kind: OpPath, X: x, Y: y + wmBase, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: x, Y: y + wmBase, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: x, Y: y + wmBase, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple},
	)
	cs := 30.0
	cx := width - pad - cs + 6
	gx := cx - cs - 4
	rx := gx - cs - 4 // refresh
	sx := rx - cs - 4 // search
	lx := sx - cs - 4 // lock
	if tx := x + WordmarkWidth*wmScale + 14; tx+m.Width(Tagline, FontSmall) < lx-8-reserve {
		tag, col := Tagline, T.Text2
		if st.Unlocked {
			tag, col = "Unlocked: drag here to move", TokBrandAfkPurple
		}
		L.Header = append(L.Header, Op{Kind: OpLine, X: tx - 7, Y: y + 2, W: 1, H: 18, Fill: T.Divider},
			Op{Kind: OpText, X: tx, Y: y + 3, Text: tag, Font: FontSmall, Color: col})
	}
	// Lock: the overlay stays put until the player unlocks it.
	lc := T.Text2
	if st.Unlocked {
		lc = TokBrandAfkPurple
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: lx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.16)})
	} else if st.Hover.Action == ActLock {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: lx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: T.CardHover})
	}
	L.Header = append(L.Header, lockIcon(lx+cs/2, y-4+cs/2, lc, st.Unlocked)...)
	L.Hits = append(L.Hits, Hit{X: lx, Y: y - 4, W: cs, H: cs, Action: ActLock})
	// Search, refresh (a real refresh of this game's intelligence), settings, close.
	if st.Hover.Action == ActSearch || st.Page == PageSearch {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: sx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: T.CardHover})
	}
	L.Header = append(L.Header, searchIcon(sx+cs/2, y-4+cs/2, T.Text2)...)
	L.Hits = append(L.Hits, Hit{X: sx, Y: y - 4, W: cs, H: cs, Action: ActSearch})
	if st.Hover.Action == ActRefresh {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: rx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: T.CardHover})
	}
	L.Header = append(L.Header, refreshIcon(rx+cs/2, y-4+cs/2, T.Text2)...)
	L.Hits = append(L.Hits, Hit{X: rx, Y: y - 4, W: cs, H: cs, Action: ActRefresh})
	if st.Hover.Action == ActSettings {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: gx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: T.CardHover})
	}
	L.Header = append(L.Header, gear(gx+cs/2, y-4+cs/2, T.Text2)...)
	L.Hits = append(L.Hits, Hit{X: gx, Y: y - 4, W: cs, H: cs, Action: ActSettings})
	closeFill := T.PanelBg
	if st.Hover.Action == ActClose {
		closeFill = T.CardHover
	}
	L.Header = append(L.Header,
		Op{Kind: OpRoundRect, X: cx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: closeFill},
		Op{Kind: OpText, X: cx + (cs-m.Width("×", FontClose))/2, Y: y - 4 + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: T.Text2})
	L.Hits = append(L.Hits, Hit{X: cx, Y: y - 4, W: cs, H: cs, Action: ActClose})
	return y + 34
}

// Tagline is the application descriptor beside the wordmark (§5, §15).
const Tagline = "Your Gaming Intelligence Agent"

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

// addDrawer layers the navigation drawer over a built layout. st.DrawerT
// (0..1, eased by the overlay) slides it in. Its hits come first; any other
// click closes it.
func addDrawer(L *Layout, b briefing.Briefing, st UIState, m Measurer) {
	if st.DrawerT <= 0 {
		return
	}
	T := Theme
	t := easeOut(st.DrawerT)
	dw := math.Min(248, L.W*0.72)
	x0 := -dw + dw*t
	var O []Op
	O = append(O, Op{Kind: OpRoundRect, X: 0, Y: 0, W: L.W, H: L.H, Radius: T.Radius, Fill: 0x000000, Alpha: 0.45 * t})
	O = append(O, Op{Kind: OpRoundRect, X: x0, Y: 0, W: dw, H: L.H, Radius: T.Radius, Fill: TokBrandGraphite, Border: T.PanelBorder, HasBorder: true})
	var hits []Hit
	// Drawer header: menu icon (closes) + wordmark.
	y := 14.0
	mx := x0 + 10
	for k := 0; k < 3; k++ {
		O = append(O, Op{Kind: OpRoundRect, X: mx + 8, Y: y - 5 + 9 + float64(k)*5.5, W: 14, H: 2, Radius: 1, Fill: T.Text})
	}
	hits = append(hits, Hit{X: mx, Y: y - 5, W: 30, H: 30, Action: ActMenu})
	wmScale := 18 / (WordmarkBottom - WordmarkTop)
	wx := mx + 38
	wb := -WordmarkTop*wmScale + 3
	O = append(O,
		Op{Kind: OpPath, X: wx, Y: y + wb, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: wx, Y: y + wb, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: wx, Y: y + wb, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple})
	y += 44
	active := navActive(b, st)
	f := Font{Size: 14, Line: 20, Weight: 600}
	for _, it := range navItems(b) {
		if it.id == NavSettings {
			O = append(O, Op{Kind: OpLine, X: x0 + 16, Y: y + 4, W: dw - 32, H: 1, Fill: T.Divider})
			y += 10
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
		O = append(O, Op{Kind: OpRoundRect, X: x0 + 10, Y: y, W: dw - 20, H: rh, Radius: 8, Fill: fill})
		if it.id == active {
			O = append(O, Op{Kind: OpRoundRect, X: x0 + 10, Y: y + 9, W: 3, H: rh - 18, Radius: 1.5, Fill: TokBrandAfkPurple})
		}
		O = append(O, Op{Kind: OpText, X: x0 + 26, Y: y + (rh-lineH(f))/2, Text: it.label, Font: f, Color: col})
		hits = append(hits, Hit{X: x0 + 10, Y: y, W: dw - 20, H: rh, Action: ActNav, Index: it.id})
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
	y := headerBar(&L, st, m, width, pad, pad-4, 0)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "My Games", Font: Font{Size: 22, Line: 28, Weight: 700}, Color: T.Text})
	y += 30
	sub := count(len(b.MyGames), "game AFKed keeps up with", "games AFKed keeps up with")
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
	for i, g := range b.MyGames {
		x := pad + float64(i%cols)*(cw+gap)
		if i > 0 && i%cols == 0 {
			cy += ch + gap
		}
		fill := T.CardBg
		if st.Hover.Action == ActGame && st.Hover.Index == i {
			fill = T.CardHover
		}
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: x, Y: cy, W: cw, H: ch, Radius: T.CardRadius, Fill: fill})
		tx := x + 14
		if st.img(g.Art) {
			L.Content = append(L.Content, Op{Kind: OpImage, X: x + 10, Y: cy + 10, W: 120, H: ch - 20, Radius: 8, Text: g.Art})
			tx = x + 142
		}
		for _, ln := range Wrap(m, g.Name, FontSmallB, x+cw-tx-12, 1) {
			L.Content = append(L.Content, Op{Kind: OpText, X: tx, Y: cy + 16, Text: ln, Font: FontSmallB, Color: T.Text})
		}
		meta := "Not played yet"
		if !g.LastPlayed.IsZero() {
			meta = "Played " + strings.TrimSuffix(briefing.AwayFor(g.LastPlayed, now), " ago") + " ago"
		}
		if g.Current {
			meta = "Playing now"
		}
		L.Content = append(L.Content, Op{Kind: OpText, X: tx, Y: cy + 40, Text: meta, Font: FontSmall, Color: T.Text2})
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
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, st, m, width, pad, pad-4, 0)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Discover games", Font: Font{Size: 22, Line: 28, Weight: 700}, Color: T.Text})
	y += 30
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "If you like " + briefing.ShortName(b.GameName) + ", these are worth a look", Font: FontSmall, Color: T.Text2})
	headerH := y + 28
	ops, h := discoveryCard(m, b.Discover, inner, st)
	for _, op := range ops {
		op.X += pad
		L.Content = append(L.Content, op)
	}
	L.ContentH = h + 16
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	_ = now
	return L
}

// iconsLeft is the left edge of the header's icon cluster (refresh,
// settings, close); anything right-aligned in the header sits left of it.
func iconsLeft(width, pad float64) float64 { return width - pad - 30 + 6 - 4*(30+4) }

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
