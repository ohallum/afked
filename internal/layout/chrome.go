package layout

import (
	"math"
	"strconv"
	"strings"
	"time"

	"afked/internal/briefing"
)

// Shared application chrome (Header, Footer & Global Control Layout
// Refinement, 2026-12-07). Every page builds its header and footer here, so
// future features follow the same rules. Values come from the design tokens
// (design-tokens/tokens.json "chrome").
//
//	Header  left: menu, logo (Home)       right: search, settings, profile, close
//	Footer  left: status + last checked   right: refresh, Time to Play

// Chrome holds the layout metrics for one overlay width.
type Chrome struct {
	PadX, HeaderH, FooterH, Hit, Icon, Gap, BtnH, BtnR, TabH float64
}

// ChromeFor adapts the shared metrics to the compact, standard and large
// overlay sizes. Hit areas never shrink below 36 px.
func ChromeFor(width float64) Chrome {
	c := Chrome{
		PadX: TokChromePadX, HeaderH: TokChromeHeaderHeight, FooterH: TokChromeFooterHeight,
		Hit: TokChromeHitArea, Icon: TokChromeIconSize, Gap: TokChromeGap,
		BtnH: TokChromeButtonHeight, BtnR: TokChromeButtonRadius, TabH: TokChromeTabHeight,
	}
	switch {
	case width < 520: // compact
		c.PadX = TokChromeCompactPadX
	case width >= 880: // large
		c.PadX = TokChromeLargePadX
		c.Icon = TokChromeIconSize + 2
		c.BtnH = TokChromeButtonHeight + 2
	}
	return c
}

// iconButton draws a neutral utility button: an icon centred in a 36 px hit
// area, a subtle fill on hover, and a tooltip.
func iconButton(ops *[]Op, hits *[]Hit, st UIState, x, y float64, c Chrome, act Action, idx int, tip string, active bool, icon func(cx, cy float64, col Color) []Op) {
	T := Theme
	col := T.Text2
	hov := st.Hover.Action == act && st.Hover.Index == idx
	switch {
	case active:
		*ops = append(*ops, Op{Kind: OpRoundRect, X: x, Y: y, W: c.Hit, H: c.Hit, Radius: c.BtnR, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.16)})
		col = TokBrandAfkPurple
	case hov:
		*ops = append(*ops, Op{Kind: OpRoundRect, X: x, Y: y, W: c.Hit, H: c.Hit, Radius: c.BtnR, Fill: T.CardHover})
		col = T.Text
	}
	*ops = append(*ops, icon(x+c.Hit/2, y+c.Hit/2, col)...)
	*hits = append(*hits, Hit{X: x, Y: y, W: c.Hit, H: c.Hit, Action: act, Index: idx, Tip: tip, Key: true})
}

// headerBar draws the permanent application header at the top of the
// panel and returns its bottom edge.
func headerBar(L *Layout, b briefing.Briefing, st UIState, m Measurer, width float64) float64 {
	c := ChromeFor(width)
	if width < 600 {
		// Compact and narrow standard: icons sit closer (their 36 px targets touch, the icons
		// keep 18 px between them) so settings and lock fit beside
		// minimize (founder, 2026-12-14).
		c.Gap = 0
	}
	T := Theme
	top := (c.HeaderH - c.Hit) / 2
	inset := (c.Hit - c.Icon) / 2 // icons line up visually with the padding

	// Left: menu, then the logo (refreshes, back to Catch Up).
	x := c.PadX - inset
	iconButton(&L.Header, &L.Hits, st, x, top, c, ActMenu, 0, "Menu", st.DrawerT > 0, menuIcon)
	x += c.Hit + 2 // logo's own hit area starts where the menu's ends
	wmH := 20.0
	if c.Icon > TokChromeIconSize {
		wmH = 22
	}
	wmScale := wmH / (WordmarkBottom - WordmarkTop)
	wmW := WordmarkWidth * wmScale
	wy := (c.HeaderH-wmH)/2 - WordmarkTop*wmScale
	// The logo theme (seasonal, picked in the Locker, or level 100's AFKed
	// Inferno): animated by the FireT clock, inside the logo's own space.
	slot := &LogoSlot{Theme: logoOf(st), At: len(L.Header), X: x + 2, Y: (c.HeaderH - wmH) / 2, W: wmW, H: wmH, BX: x - 4, BY: 2, BW: wmW + 12, BH: c.HeaderH - 4}
	back, front := slot.fx(st.FireT)
	slot.NBack, slot.NFront = len(back), len(front)
	L.Header = append(L.Header, back...)
	L.Header = append(L.Header,
		Op{Kind: OpPath, X: x + 2, Y: wy, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: x + 2, Y: wy, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: x + 2, Y: wy, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple})
	L.Header = append(L.Header, front...)
	L.Logo = slot
	// Founder (2026-12-10): the logo refreshes, like the refresh button
	// (and returns to Catch Up). Index 1 = "from the logo".
	logo := Hit{X: x, Y: top, W: wmW + 4, H: c.Hit, Action: ActRefresh, Index: 1, Tip: "Refresh", Key: true}
	if (b.State == briefing.StateRefreshing && !b.Complete) || b.GameKey == "" || IsLoading(b) {
		logo.Action, logo.Index, logo.Tip = ActNav, NavHome, "Home" // never a second refresh while one runs
	}
	L.Hits = append(L.Hits, logo)
	x += 2
	leftEnd := x + wmW + 4
	// Search sits next to the logo (XP bar handoff: logo → search → XP
	// bar → controls → avatar → window controls).
	iconButton(&L.Header, &L.Hits, st, leftEnd+c.Gap, top, c, ActSearch, 0, "Search (Ctrl+K)", st.Page == PageSearch, searchIcon)
	leftEnd += c.Gap + c.Hit

	// Right, in three groups (founder, 2026-12-11: "make that more
	// orderly"), from the edge inwards:
	//   window: close, minimize, lock  |  you: profile, settings  |
	//   tools: Discord, search  (then Make AFKed Better).
	rx := width - c.PadX + inset - c.Hit
	divider := func() {
		gx := rx + c.Hit + c.Gap/2 + 3 // centred in the widened gap
		L.Header = append(L.Header, Op{Kind: OpLine, X: gx, Y: top + c.Hit*0.25, W: 1, H: c.Hit * 0.5, Fill: T.Divider})
		rx -= 6
	}
	// Which buttons fit (founder, 2026-12-14: "discord minimize, settings
	// are gone… and lock button"): close, profile and the Pulse sparkle
	// always; then minimize, settings, lock and Discord, in that order,
	// while there's room. Fixed width cut-offs hid them with room to spare.
	step := c.Hit + c.Gap
	room := rx - (leftEnd + c.Gap) - 3*step // close, profile, Pulse (rx: the close button's left edge)
	fits := func(want bool) bool {
		if want && room >= step {
			room -= step
			return true
		}
		return false
	}
	showMin := fits(b.GameKey != "")
	showToolkit := fits(b.GameKey != "" && st.Page == "") // Toolkit isn't a tab on any game (founder, 2026-12-16: Oblivion matches the others)
	showSettings := fits(true)
	showLock := fits(true)
	showDiscord := fits(st.HasDiscord)
	showDivider := room >= 6 && (showMin || showLock)

	iconButton(&L.Header, &L.Hits, st, rx, top, c, ActClose, 0, "Close (Esc)", false, closeIcon)
	rx -= c.Hit + c.Gap
	// Minimize (founder, 2026-12-10): a small icon stays on screen; click
	// it to open the briefing again, no shortcut needed.
	if showMin {
		iconButton(&L.Header, &L.Hits, st, rx, top, c, ActMinimize, 0, "Minimize", false, minimizeIcon)
		rx -= c.Hit + c.Gap
	}
	// Lock / unlock moving the overlay (also in the profile menu).
	if showLock {
		lockTip := "Unlock to move the overlay (or hold " + MoveKeyLabel(st.MoveKey) + " and drag it)"
		if st.Unlocked {
			lockTip = "Lock overlay position"
		}
		iconButton(&L.Header, &L.Hits, st, rx, top, c, ActLock, 1, lockTip, st.Unlocked, func(cx, cy float64, col Color) []Op { return lockIcon(cx, cy, col, st.Unlocked) })
		rx -= c.Hit + c.Gap
	}
	if showDivider {
		divider()
	}
	profileButton(L, b, st, m, rx, top, c)
	rx -= c.Hit + c.Gap
	if showToolkit {
		iconButton(&L.Header, &L.Hits, st, rx, top, c, ActTab, TabToolkit, "Toolkit: sites, tools and communities", st.Tab == TabToolkit, toolboxIcon)
		rx -= c.Hit + c.Gap
	}
	// Settings (also in the profile menu).
	if showSettings {
		iconButton(&L.Header, &L.Hits, st, rx, top, c, ActSettings, 0, "Settings", st.Page == PageSettings, gear)
		rx -= c.Hit + c.Gap
	}
	// Discord (founder, 2026-12-11): open the player's Discord without
	// Alt+Tab. Only when Discord is installed.
	if showDiscord {
		dtip := "Open Discord"
		if st.DiscordUp {
			dtip = "Minimize Discord"
		}
		iconButton(&L.Header, &L.Hits, st, rx, top, c, ActOpenDiscord, 0, dtip, st.DiscordUp, discordIcon) // lit while Discord is in front
		rx -= c.Hit + c.Gap
	}
	// AFKed Pulse: "Make AFKed Better" (handoff §2). Always shown when it
	// fits, locked or not (founder, 2026-12-11).
	rx = pulseButton(L, b, st, m, rx, leftEnd, top, c)

	// Presenting partner (only when the briefing has one).
	if !st.Unlocked {
		presenterHeader(L, b, st, m, leftEnd, rx-c.Gap, c.HeaderH/2)
	}

	// Unlocked: a quiet reminder that the header drags the overlay, which
	// also locks it again. Locked (the default) shows nothing.
	if st.Unlocked {
		lbl := "Drag to move"
		lw := m.Width(lbl, FontSmallB) + 34
		if leftEnd+c.Gap+lw < rx-c.Gap {
			lx := leftEnd + c.Gap
			ly := (c.HeaderH - 28) / 2
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: lx, Y: ly, W: lw, H: 28, Radius: c.BtnR, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.14)})
			L.Header = append(L.Header, lockIcon(lx+14, ly+14, TokBrandAfkPurple, true)...)
			L.Header = append(L.Header, Op{Kind: OpText, X: lx + 26, Y: ly + (28-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: TokBrandAfkPurple})
			L.Hits = append(L.Hits, Hit{X: lx, Y: ly, W: lw, H: 28, Action: ActLock, Tip: "Lock overlay position", Key: true})
		}
	}
	// Row 2: the progression strip, full width under the toolbar (Full-
	// Width XP & Progression Strip handoff, 2026-12-12).
	if st.XP != nil && st.XP.Enabled {
		xpStrip(L, st, m, c.PadX, c.HeaderH+XPStripGapTop, width-2*c.PadX)
		return c.HeaderH + XPStripSpace()
	}
	return c.HeaderH
}

// profileButton: the player's avatar; opens the profile menu (name, overlay
// position lock, My Games, Settings).
func profileButton(L *Layout, b briefing.Briefing, st UIState, m Measurer, x, y float64, c Chrome) {
	T := Theme
	if st.Hover.Action == ActProfile || st.ProfileOpen {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x, Y: y, W: c.Hit, H: c.Hit, Radius: c.BtnR, Fill: T.CardHover})
	}
	av := c.Hit - 8
	ax, ay := x+4, y+4
	pr := b.Profile
	switch {
	case st.img(pr.Avatar):
		L.Header = append(L.Header, Op{Kind: OpImage, X: ax, Y: ay, W: av, H: av, Radius: av / 2, Text: pr.Avatar})
	case pr.Name != "":
		ini := strings.ToUpper(string([]rune(pr.Name)[0]))
		L.Header = append(L.Header,
			Op{Kind: OpRoundRect, X: ax, Y: ay, W: av, H: av, Radius: av / 2, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.55)},
			Op{Kind: OpText, X: ax + (av-m.Width(ini, FontSmallB))/2, Y: ay + (av-lineH(FontSmallB))/2, Text: ini, Font: FontSmallB, Color: 0xFFFFFF})
	default:
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: ax, Y: ay, W: av, H: av, Radius: av / 2, Fill: T.CardBg})
		L.Header = append(L.Header, personIcon(x+c.Hit/2, y+c.Hit/2, T.Text2)...)
	}
	L.Hits = append(L.Hits, Hit{X: x, Y: y, W: c.Hit, H: c.Hit, Action: ActProfile, Tip: "Profile & overlay position", Key: true})
	if st.ProfileOpen {
		profileMenu(L, b, st, m, x+c.Hit, y+c.Hit+6, c)
	}
}

// profileMenu is a small dropdown under the avatar. Its hits come first and
// it absorbs clicks on its own area; any click closes it (overlay).
func profileMenu(L *Layout, b briefing.Briefing, st UIState, m Measurer, right, y float64, c Chrome) {
	T := Theme
	w := 264.0
	x := right - w
	if x < 8 {
		x = 8
	}
	name := b.Profile.Name
	if name == "" {
		name = "Player"
	}
	type row struct {
		label string
		act   Action
		idx   int
		lock  bool
	}
	lockLbl := "Lock overlay position"
	if !st.Unlocked {
		lockLbl = "Unlock to move (or Ctrl+drag)"
	}
	rows := []row{{lockLbl, ActLock, 0, true}}
	if len(b.MyGames) > 0 {
		rows = append(rows, row{"My Games", ActNav, NavGames, false})
	}
	rows = append(rows, row{"Settings", ActSettings, 0, false})
	rh := 36.0
	sizeH := 8 + lineH(FontSmall) + 6 + 30 + 12 // "Overlay size" + Compact / Standard / Large
	h := 12 + lineH(FontSmallB) + lineH(FontSmall) + 12 + 1 + 4 + float64(len(rows))*rh + 4 + 1 + sizeH
	var O []Op
	var hits []Hit
	O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 10, Fill: TokBrandGraphite, Border: T.PanelBorder, HasBorder: true})
	ty := y + 12
	for _, ln := range Wrap(m, name, FontSmallB, w-28, 1) {
		O = append(O, Op{Kind: OpText, X: x + 14, Y: ty, Text: ln, Font: FontSmallB, Color: T.Text})
	}
	ty += lineH(FontSmallB)
	O = append(O, Op{Kind: OpText, X: x + 14, Y: ty, Text: "Local profile · stays on this PC", Font: FontSmall, Color: T.Text2})
	ty += lineH(FontSmall) + 12
	O = append(O, Op{Kind: OpLine, X: x, Y: ty, W: w, H: 1, Fill: T.Divider})
	ty += 5
	for _, r := range rows {
		hov := st.Hover.Action == r.act && st.Hover.Index == r.idx
		if hov {
			O = append(O, Op{Kind: OpRoundRect, X: x + 4, Y: ty, W: w - 8, H: rh, Radius: 6, Fill: T.CardHover})
		}
		tx := x + 14
		if r.lock {
			col := T.Text2
			if st.Unlocked {
				col = TokBrandAfkPurple
			}
			O = append(O, lockIcon(x+22, ty+rh/2, col, st.Unlocked)...)
			tx = x + 38
		}
		O = append(O, Op{Kind: OpText, X: tx, Y: ty + (rh-lineH(FontBody))/2, Text: r.label, Font: FontBody, Color: T.Text})
		hits = append(hits, Hit{X: x + 4, Y: ty, W: w - 8, H: rh, Action: r.act, Index: r.idx, Key: true})
		ty += rh
	}
	// Overlay size: one click, no trip to Settings. Dragging the edge
	// works too (the hint says so).
	ty += 4
	O = append(O, Op{Kind: OpLine, X: x, Y: ty, W: w, H: 1, Fill: T.Divider})
	ty += 9
	O = append(O, Op{Kind: OpText, X: x + 14, Y: ty, Text: "Overlay size · or drag the edge", Font: FontSmall, Color: T.Text2})
	ty += lineH(FontSmall) + 6
	cur := -1
	if st.OverlayWidth > 0 {
		cur = SizeIndex(st.OverlayWidth)
	}
	segW := (w - 28 - 8) / float64(len(OverlaySizes))
	for i, sz := range OverlaySizes {
		sx := x + 14 + float64(i)*(segW+4)
		on := i == cur
		fill, col := T.CardBg, T.Text
		if on {
			fill, col = TokBrandActionPurple, TokBrandCloudWhite
		} else if st.Hover.Action == ActSize && st.Hover.Index == i {
			fill = T.CardHover
		}
		O = append(O, Op{Kind: OpRoundRect, X: sx, Y: ty, W: segW, H: 30, Radius: 7, Fill: fill, Border: T.PanelBorder, HasBorder: !on})
		lw := m.Width(sz.Label, FontSmallB)
		O = append(O, Op{Kind: OpText, X: sx + (segW-lw)/2, Y: ty + (30-lineH(FontSmallB))/2, Text: sz.Label, Font: FontSmallB, Color: col})
		hits = append(hits, Hit{X: sx, Y: ty, W: segW, H: 30, Action: ActSize, Index: i, Key: true, Tip: sz.Label + " overlay"})
	}
	hits = append(hits, Hit{X: x, Y: y, W: w, H: h, Action: ActNone})
	L.Top = append(L.Top, O...)
	L.Hits = append(hits, L.Hits...)
}

// gameFooter: the fixed footer on game pages. Left: what AFKed knows and
// when it last checked; right: refresh and the primary Time to Play. Ops
// are relative to the footer top.
func gameFooter(b briefing.Briefing, st UIState, m Measurer, width, pad float64, now time.Time) (F []Op, fh float64, btn Hit, refreshHit Hit) {
	T := Theme
	c := ChromeFor(width)
	pad = c.PadX
	fh = c.FooterH
	F = append(F, Op{Kind: OpLine, X: 0, Y: 0, W: width, H: 1, Fill: T.Divider})

	// Right: Time to Play (primary), refresh (utility) to its left.
	lbl := briefing.DismissLabel
	btnW := math.Max(120, m.Width(lbl, FontSmallB)+32)
	if width < 520 {
		btnW = m.Width(lbl, FontSmallB) + 28 // compact: room for the status
	}
	btnX := width - pad - btnW
	btnY := (fh - c.BtnH) / 2
	bf := actionPurple
	if st.Hover.Action == ActDismiss {
		bf = Mix(0xFFFFFF, actionPurple, 0.1)
	}
	F = append(F, Op{Kind: OpRoundRect, X: btnX, Y: btnY, W: btnW, H: c.BtnH, Radius: c.BtnR, Fill: bf},
		Op{Kind: OpText, X: btnX + (btnW-m.Width(lbl, FontSmallB))/2, Y: btnY + (c.BtnH-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: 0xFFFFFF})
	btn = Hit{X: btnX, Y: btnY, W: btnW, H: c.BtnH, Action: ActDismiss, Key: true}

	title, sub, kind := b.FooterStatus(now)
	busy := kind == briefing.StatusRefreshing
	if !busy && b.NoteKind == "" {
		// A manual refresh's own result ("1 new", "Couldn't refresh") still
		// shows; it is feedback on the click, not the state.
		// v0.71 P0.3: the footer never repeats the briefing's state (the
		// body says it, once); it says when it was updated. The dot keeps
		// the state's colour.
		title, sub = briefing.UpdatedLabel(b.CachedAt, now), ""
	}
	rx := btnX - c.Gap - c.Hit
	ry := (fh - c.Hit) / 2
	var rh []Hit
	if busy {
		// One check at a time: the button is shown, dimmed, and inert.
		F = append(F, refreshIcon(rx+c.Hit/2, ry+c.Hit/2, Mix(T.Text2, T.PanelBg, 0.45))...)
	} else {
		iconButton(&F, &rh, st, rx, ry, c, ActRefresh, 0, "Refresh briefing", false, refreshIcon)
		refreshHit = rh[0]
	}
	rightEdge := rx - c.Gap
	if st.HotkeyHint != "" && width >= 760 {
		// Subtle reminder of the reopen shortcut.
		hw := m.Width(st.HotkeyHint, FontSmall)
		F = append(F, Op{Kind: OpText, X: rightEdge - hw, Y: (fh - lineH(FontSmall)) / 2, Text: st.HotkeyHint, Font: FontSmall, Color: Mix(T.Text2, T.PanelBg, 0.75)})
		rightEdge -= hw + 2*c.Gap
	}

	// Left: status dot, title, then the timestamp (or real progress).
	dot := map[briefing.StatusKind]Color{
		briefing.StatusCurrent: T.Success, briefing.StatusNew: TokBrandAfkPurple,
		briefing.StatusRefreshing: T.AccentSoft, briefing.StatusCached: T.Warning,
		briefing.StatusOffline: T.Warning, briefing.StatusUnavailable: T.Danger,
		briefing.StatusNoSource: T.Text2,
	}[kind]
	tw := rightEdge - pad - 16
	if kind == briefing.StatusNew && m.Width(title, FontSmallB) > tw {
		title = strings.SplitN(title, " since", 2)[0] // narrow: "16 new"
	}
	lines := 1.0
	if sub != "" || (busy && st.ProgTotal > 0) {
		lines = 2
	}
	blockH := lineH(FontSmallB) + (lines-1)*(lineH(FontSmall)+2)
	ty := (fh - blockH) / 2
	F = append(F, Op{Kind: OpRoundRect, X: pad, Y: ty + lineH(FontSmallB)/2 - 4, W: 8, H: 8, Radius: 4, Fill: dot})
	for _, ln := range Wrap(m, title, FontSmallB, tw, 1) {
		F = append(F, Op{Kind: OpText, X: pad + 16, Y: ty, Text: ln, Font: FontSmallB, Color: T.Text})
	}
	sy := ty + lineH(FontSmallB) + 2
	if busy && st.ProgTotal > 0 {
		// Real progress only: sources answered so far; no percentage.
		frac := math.Min(1, float64(st.ProgDone)/float64(st.ProgTotal))
		cnt := strconv.Itoa(st.ProgDone) + " of " + strconv.Itoa(st.ProgTotal) + " sources"
		bw := math.Min(120, tw-m.Width(cnt, FontSmall)-10)
		if bw >= 40 {
			by := sy + lineH(FontSmall)/2 - 2
			F = append(F, Op{Kind: OpRoundRect, X: pad + 16, Y: by, W: bw, H: 4, Radius: 2, Fill: T.Divider},
				Op{Kind: OpRoundRect, X: pad + 16, Y: by, W: bw * frac, H: 4, Radius: 2, Fill: TokBrandAfkPurple},
				Op{Kind: OpText, X: pad + 16 + bw + 10, Y: sy, Text: cnt, Font: FontSmall, Color: T.Text2})
		} else {
			F = append(F, Op{Kind: OpText, X: pad + 16, Y: sy, Text: cnt, Font: FontSmall, Color: T.Text2})
		}
	} else if sub != "" {
		for _, ln := range Wrap(m, sub, FontSmall, tw, 1) {
			F = append(F, Op{Kind: OpText, X: pad + 16, Y: sy, Text: ln, Font: FontSmall, Color: T.Text2})
		}
	}
	return F, fh, btn, refreshHit
}

// finishChrome adds the keyboard focus ring and the tooltip of the hovered
// (or focused) icon control, above everything else.
func finishChrome(L *Layout, st UIState, m Measurer) {
	T := Theme
	find := func(k HoverKey) (Hit, bool) {
		for _, h := range L.Hits {
			if h.Action != ActNone && h.Action == k.Action && h.Index == k.Index && !h.InContent {
				return h, true
			}
		}
		return Hit{}, false
	}
	var tipHit Hit
	haveTip := false
	if st.FocusOn && st.Focus.Action != ActNone {
		if h, ok := find(st.Focus); ok {
			x0, y0, x1, y1 := h.X-1, h.Y-1, h.X+h.W+1, h.Y+h.H+1
			L.Top = append(L.Top, Op{Kind: OpStroke, Pts: []float64{x0, y0, x1, y0, x1, y1, x0, y1, x0, y0}, Color: T.AccentSoft, W: 2})
			if h.Tip != "" {
				tipHit, haveTip = h, true
			}
		}
	}
	if !haveTip && st.Hover.Action != ActNone {
		if h, ok := find(st.Hover); ok && h.Tip != "" {
			tipHit, haveTip = h, true
		}
	}
	if !haveTip && !st.NoTip && st.Hover.Action != ActNone {
		contentTip(L, st, m)
		return
	}
	if !haveTip || st.NoTip {
		return
	}
	f := FontSmall
	tw := m.Width(tipHit.Tip, f) + 16
	th := lineH(f) + 10
	x := tipHit.X + tipHit.W/2 - tw/2
	x = math.Max(6, math.Min(x, L.W-tw-6))
	y := tipHit.Y + tipHit.H + 6
	if tipHit.Y > L.H/2 { // footer controls: above
		y = tipHit.Y - th - 6
	}
	L.Top = append(L.Top,
		Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: th, Radius: 6, Fill: TokBrandGraphite, Border: T.PanelBorder, HasBorder: true},
		Op{Kind: OpText, X: x + 8, Y: y + 5, Text: tipHit.Tip, Font: f, Color: T.Text})
}

// contentTip: the tooltip of a hovered content hit that has one
// (ContentTip), placed under it where it is on screen (above it in the
// lower half), wrapped to at most 460 px.
func contentTip(L *Layout, st UIState, m Measurer) {
	T := Theme
	var h Hit
	ok := false
	for _, c := range L.Hits {
		if c.InContent && c.ContentTip && c.Tip != "" && c.Action == st.Hover.Action && c.Index == st.Hover.Index {
			h, ok = c, true
			break
		}
	}
	if !ok {
		return
	}
	scroll := math.Max(0, math.Min(st.Scroll, L.MaxScroll))
	top := h.Y + L.ViewY - scroll
	if top+h.H <= L.ViewY || top >= L.ViewY+L.ViewH {
		return // scrolled out of view
	}
	f := FontSmall
	maxW := math.Min(460, L.W-12)
	var lines []string
	for i, part := range strings.Split(h.Tip, "\n") {
		n := 3
		if i > 0 {
			n = 1
		}
		lines = append(lines, Wrap(m, part, f, maxW-16, n)...)
	}
	tw := 0.0
	for _, ln := range lines {
		tw = math.Max(tw, m.Width(ln, f))
	}
	tw += 16
	th := float64(len(lines))*lineH(f) + 10
	x := h.X + 12
	x = math.Max(6, math.Min(x, L.W-tw-6))
	y := top + h.H + 4
	if top > L.ViewY+L.ViewH/2 {
		y = top - th - 4
	}
	L.Top = append(L.Top, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: th, Radius: 6, Fill: TokBrandGraphite, Border: T.PanelBorder, HasBorder: true})
	for i, ln := range lines {
		L.Top = append(L.Top, Op{Kind: OpText, X: x + 8, Y: y + 5 + float64(i)*lineH(f), Text: ln, Font: f, Color: T.Text})
	}
}

// FocusOrder lists the keyboard-reachable controls in reading order
// (top to bottom, left to right). Used by the overlay for Tab / Shift+Tab.
func (L Layout) FocusOrder() []Hit {
	var out []Hit
	seen := map[HoverKey]bool{}
	for _, h := range L.Hits {
		k := HoverKey{h.Action, h.Index}
		if !h.Key || h.InContent || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, h)
	}
	for i := 1; i < len(out); i++ { // stable insertion sort by row, then x
		for j := i; j > 0; j-- {
			a, b := out[j-1], out[j]
			ra, rb := math.Round(a.Y/12), math.Round(b.Y/12)
			if ra > rb || (ra == rb && a.X > b.X) {
				out[j-1], out[j] = b, a
			} else {
				break
			}
		}
	}
	return out
}

// Icons (stroke-drawn, ~18 px, no icon font needed).

func menuIcon(cx, cy float64, c Color) []Op {
	var ops []Op
	for k := -1; k <= 1; k++ {
		y := cy + float64(k)*5.5
		ops = append(ops, Op{Kind: OpStroke, Pts: []float64{cx - 7, y, cx + 7, y}, Color: c, W: 2})
	}
	return ops
}

// maximizeIcon: "open full size": two arrows pointing out to opposite
// corners (founder, 2026-12-11: "a better maximize button… with an arrow").
func maximizeIcon(cx, cy float64, c Color) []Op {
	return []Op{
		{Kind: OpStroke, Pts: []float64{cx + 1.5, cy - 1.5, cx + 6.5, cy - 6.5}, Color: c, W: 2},
		{Kind: OpStroke, Pts: []float64{cx + 1.5, cy - 6.5, cx + 6.5, cy - 6.5, cx + 6.5, cy - 1.5}, Color: c, W: 2},
		{Kind: OpStroke, Pts: []float64{cx - 1.5, cy + 1.5, cx - 6.5, cy + 6.5}, Color: c, W: 2},
		{Kind: OpStroke, Pts: []float64{cx - 1.5, cy + 6.5, cx - 6.5, cy + 6.5, cx - 6.5, cy + 1.5}, Color: c, W: 2},
	}
}

func minimizeIcon(cx, cy float64, c Color) []Op {
	return []Op{{Kind: OpStroke, Pts: []float64{cx - 6, cy + 1, cx + 6, cy + 1}, Color: c, W: 2}}
}

func closeIcon(cx, cy float64, c Color) []Op {
	return []Op{
		{Kind: OpStroke, Pts: []float64{cx - 5.5, cy - 5.5, cx + 5.5, cy + 5.5}, Color: c, W: 2},
		{Kind: OpStroke, Pts: []float64{cx + 5.5, cy - 5.5, cx - 5.5, cy + 5.5}, Color: c, W: 2},
	}
}

func personIcon(cx, cy float64, c Color) []Op {
	var head, body []float64
	for i := 0; i <= 24; i++ {
		a := 2 * math.Pi * float64(i) / 24
		head = append(head, cx+3.2*math.Cos(a), cy-2.5+3.2*math.Sin(a))
	}
	for i := 0; i <= 16; i++ {
		a := math.Pi + math.Pi*float64(i)/16
		body = append(body, cx+6*math.Cos(a), cy+8.5+5*math.Sin(a))
	}
	return []Op{{Kind: OpStroke, Pts: head, Color: c, W: 1.8}, {Kind: OpStroke, Pts: body, Color: c, W: 1.8}}
}

// MoveKeyVK / MoveKeyLabel: the key held to drag the locked overlay
// (founder, 2026-12-11: "custom hotkey for locked move, default is ctrl").
func MoveKeyVK(k string) int {
	switch k {
	case "alt":
		return 0x12
	case "shift":
		return 0x10
	}
	return 0x11
}

func MoveKeyLabel(k string) string {
	switch k {
	case "alt":
		return "Alt"
	case "shift":
		return "Shift"
	}
	return "Ctrl"
}

// toolboxIcon: a small toolbox (Toolkit in the header).
func toolboxIcon(cx, cy float64, c Color) []Op {
	return []Op{
		{Kind: OpStroke, Pts: []float64{cx - 7, cy - 2, cx + 7, cy - 2, cx + 7, cy + 6, cx - 7, cy + 6, cx - 7, cy - 2}, Color: c, W: 1.8},
		{Kind: OpStroke, Pts: []float64{cx - 3, cy - 2, cx - 3, cy - 5, cx + 3, cy - 5, cx + 3, cy - 2}, Color: c, W: 1.8},
		{Kind: OpStroke, Pts: []float64{cx - 7, cy + 1.5, cx + 7, cy + 1.5}, Color: c, W: 1.4},
	}
}
