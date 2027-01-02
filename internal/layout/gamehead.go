package layout

import (
	"fmt"
	"math"
	"strings"
	"time"

	"afked/internal/briefing"
)

// gameHeader draws the game banner and, directly beneath it, the persistent
// tab bar (founder, 2026-12-07). Both stay in place while the content
// scrolls. Returns the header's bottom edge.
func gameHeader(L *Layout, b briefing.Briefing, st UIState, m Measurer, width, pad, y float64, tab int, now time.Time) float64 {
	T := Theme
	inner := width - 2*pad
	wide := width >= 620
	cy := y
	add := func(ops []Op, dx, dy float64) {
		for _, op := range ops {
			op.X += dx
			op.Y += dy
			L.Header = append(L.Header, op)
		}
	}
	// Banner: game identity, version, last session, truthful status; art
	// on the right fading into the panel.
	bh := 96.0
	if wide {
		bh = 112
	}
	art := b.Hero
	if !st.img(art) {
		art = b.Art
	}
	if st.img(art) {
		ax := inner * 0.42
		if !wide {
			ax = inner * 0.5
		}
		add([]Op{{Kind: OpImage, X: ax, Y: 0, W: inner - ax, H: bh, Radius: 12, Text: art}}, pad, cy)
		for k := 0; k < 8; k++ { // fade the art's left edge into the panel
			add([]Op{{Kind: OpRoundRect, X: ax + float64(k)*9, Y: 0, W: 10, H: bh, Fill: T.PanelBg, Alpha: 0.92 - float64(k)*0.115}}, pad, cy)
		}
	}
	textW := inner * 0.6
	if !st.img(art) {
		textW = inner
	}
	// Pinned Toolkit sites (founder, 2026-12-11: "when you pin a tool kit
	// it also can show on the app… at the top below the top bar"): small
	// chips at the banner's top right, one click to the site.
	fullTextW := textW // lines below the chips can use the full width
	pinsBottom := 0.0
	if pins := PinnedTools(b, st); len(pins) > 0 && b.GameKey != "" {
		pinsBottom = 12 + 30 + 4
		const ch = 30.0
		named := width >= 620
		x := inner
		var chips []Op
		for k := len(pins) - 1; k >= 0; k-- {
			r := b.Resources[pins[k]]
			name := ""
			if named {
				name = line1(m, shortSiteName(r.Name), FontSmallB, 110)
			}
			cw := ch
			if name != "" {
				cw = 30 + m.Width(name, FontSmallB) + 12
			}
			x -= cw
			fill := Mix(T.PanelBg, T.CardBg, 0.5)
			if st.Hover.Action == ActResOpen && st.Hover.Index == pins[k] {
				fill = T.CardHover
			}
			letter := strings.ToUpper(string([]rune(r.Name + "?")[:1]))
			chips = append(chips, Op{Kind: OpRoundRect, X: x, Y: 12, W: cw, H: ch, Radius: ch / 2, Fill: fill, Alpha: 0.94, Border: T.Divider, HasBorder: true},
				Op{Kind: OpText, X: x + 15 - m.Width(letter, FontSmallB)/2, Y: 12 + (ch-lineH(FontSmallB))/2, Text: letter, Font: FontSmallB, Color: T.Text})
			chips = append(chips, siteIcon(r.URL, x+5, 17, 20, 5))
			if name != "" {
				chips = append(chips, Op{Kind: OpText, X: x + 30, Y: 12 + (ch-lineH(FontSmallB))/2, Text: name, Font: FontSmallB, Color: T.Text})
			}
			L.Hits = append(L.Hits, Hit{X: pad + x, Y: cy + 12, W: cw, H: ch, Action: ActResOpen, Index: pins[k], Key: true, Tip: "Open " + r.Name})
			x -= 6
		}
		if tw := x - 12; tw < textW {
			textW = tw
		}
		defer add(chips, pad, cy) // drawn over the art
	}
	gf := Font{Size: 26, Line: 32, Weight: 700}
	if !wide {
		gf = Font{Size: 21, Line: 27, Weight: 700}
	}
	ty := 14.0
	// The click area is exactly what's drawn (founder, 2026-12-11: "it's
	// refreshing in areas that aren't on the logo").
	var nameHit [4]float64 // x, y, w, h relative to the header's origin
	logo := b.Logo
	if !st.img(logo) && st.img(b.LogoAlt) {
		logo = b.LogoAlt // Steam has no logo image for this game
	}
	nameTip := "Refresh"
	if st.img(logo) {
		// The game's own logo (founder: show the game logo at the top).
		lh := 58.0
		if !wide {
			lh = 44
		}
		bw := minf(textW, 260)
		nameHit = [4]float64{0, ty - 4, bw, lh}
		fw, fh, fitted := logoFit(st, logo, bw, lh)
		if fitted { // Contain: left-aligned, centred vertically
			nameHit = [4]float64{0, ty - 4 + (lh-fh)/2, fw, fh}
		}
		if fitted && darkLogo(st, logo) {
			// A dark logo on the dark header gets a light plate behind it,
			// the logo itself unaltered (brand rules: "unaltered except
			// size"). QA v0.95.2-RC8: CS2's wordmark read at about 2.9:1.
			add([]Op{{Kind: OpRoundRect, X: nameHit[0] - 8, Y: nameHit[1] - 5, W: nameHit[2] + 16, H: nameHit[3] + 10, Radius: 8, Fill: T.Text, Alpha: 0.9}}, pad, cy)
		}
		add([]Op{{Kind: OpImage, X: 0, Y: ty - 4, W: bw, H: lh, Text: logo, Contain: true}}, pad, cy)
		ty += lh + 2
	} else {
		// One line, ellipsis, full name in the tooltip (v0.71 P0.6: the
		// Oblivion Remastered title wrapped to two lines under a toast).
		top := ty
		ln := trimTo(m, b.GameName, gf, textW)
		add([]Op{{Kind: OpText, X: 0, Y: ty, Text: ln, Font: gf, Color: T.Text}}, pad, cy)
		ty += lineH(gf)
		nameHit = [4]float64{0, top, m.Width(ln, gf), ty - top}
		if ln != b.GameName {
			nameTip = b.GameName + " · Refresh"
		}
	}
	// The game's name or logo refreshes, like the AFKed logo (founder,
	// 2026-12-11). Not while a check is already running.
	if b.GameKey != "" && !IsLoading(b) && !(b.State == briefing.StateRefreshing && !b.Complete) && nameHit[2] > 0 {
		L.Hits = append(L.Hits, Hit{X: pad + nameHit[0], Y: cy + nameHit[1], W: nameHit[2], H: nameHit[3], Action: ActRefresh, Index: 1, Key: true, Tip: nameTip})
	}
	var meta []string
	if b.Version != "" {
		meta = append(meta, b.Version)
	}
	if !b.AwayFrom.IsZero() {
		meta = append(meta, briefing.LastPlayed(b.AwayFrom, now))
	}
	if n, mins := unreadSummary(b); n > 0 && !b.HideReadTime {
		// Product Evolution §2: how much there is to catch up on.
		meta = append(meta, fmt.Sprintf("%s · %d min read", count(n, "new story", "new stories"), mins))
	}
	if len(meta) > 0 {
		mw := textW
		if ty >= pinsBottom {
			mw = fullTextW
		}
		for _, ln := range Wrap(m, strings.Join(meta, " · "), FontSmall, mw, 2) {
			add([]Op{{Kind: OpText, X: 0, Y: ty + 2, Text: ln, Font: FontSmall, Color: T.Text2}}, pad, cy)
			ty += lineH(FontSmall)
		}
	}
	if b.Unrecognised && b.GameKey != "" && b.State != briefing.StateLoading {
		lbl := "Not the right game?"
		col := TokBrandAfkPurple
		if st.Hover.Action == ActFix {
			col = T.Text
		}
		lw := m.Width(lbl, FontSmallB)
		add([]Op{{Kind: OpText, X: 0, Y: ty + 4, Text: lbl, Font: FontSmallB, Color: col}}, pad, cy)
		L.Hits = append(L.Hits, Hit{X: pad, Y: cy + ty + 2, W: lw + 4, H: lineH(FontSmallB) + 4, Action: ActFix, Key: true, Tip: "Tell AFKed which game this is"})
		ty += lineH(FontSmallB) + 4
	}
	ty += 10
	// Freshness and refresh results live in the footer (layout refinement
	// 2026-12-07), so the banner only identifies the game.
	if ty > bh || !st.img(art) {
		bh = ty // no art: the banner is only as tall as its text (§16)
	}
	y = cy + bh + 12

	// Tab bar: text tabs; the active one is underlined in purple (filled
	// purple is reserved for primary actions). One row always: on narrow
	// widths it scrolls sideways with ‹ › (navigation handoff: no "More",
	// no wrapping), and the active tab is always in view.
	c := ChromeFor(width)
	tf := Font{Size: 13, Line: 18, Weight: 600}
	th := c.TabH
	sigs := TabSignals(b, now)
	type tabCell struct {
		t      tabDef
		sig    TabSignal
		lw, tw float64
		ind    []Op
		pad    float64 // space each side of the label
	}
	var cells []tabCell
	total, active := 0.0, 0
	sigW := 0.0 // the indicators' width ("1", sparkle)
	for _, t := range gameTabs(b) {
		sig := sigs[t.id]
		if t.id == 0 && tab == 0 {
			sig = TabSignal{} // the Overview being read needs no sparkle
		}
		lw := m.Width(t.label, tf)
		ind, iw := indicatorOps(sig, 0, 0, m)
		tw := lw + 20
		if iw > 0 {
			tw += iw + 6
			sigW += iw + 6
		}
		if t.id == tab {
			active = len(cells)
		}
		cells = append(cells, tabCell{t, sig, lw, tw, ind, 10})
		total += tw
	}
	left, right := pad-10, width-pad+10
	// Watch (founder, 2026-12-16; QA v0.93.9 §4): one fixed button at the
	// end of the tab bar on every game, the same place every time. One
	// click opens the curated list; it isn't a tab.
	if b.GameKey != "" && watchOn(b) {
		lbl := "Watch"
		wf := Font{Size: 13, Line: 18, Weight: 700}
		ww := m.Width(lbl, wf) + 36
		wx := right - ww
		on := tab == TabWatch
		hov := st.Hover.Action == ActWatch
		fill := Mix(actionPurple, T.PanelBg, 0.18)
		if on || hov {
			fill = Mix(actionPurple, T.PanelBg, 0.34)
		}
		bh2 := th - 8
		by := y + 4
		L.Header = append(L.Header,
			Op{Kind: OpRoundRect, X: wx, Y: by, W: ww, H: bh2, Radius: bh2 / 2, Fill: fill, Border: actionPurple, HasBorder: on},
			Op{Kind: OpStroke, Pts: []float64{wx + 12, by + bh2/2 - 5, wx + 12, by + bh2/2 + 5, wx + 20, by + bh2/2, wx + 12, by + bh2/2 - 5}, Color: T.Text, W: 2},
			Op{Kind: OpText, X: wx + 26, Y: by + (bh2-lineH(wf))/2, Text: lbl, Font: wf, Color: T.Text})
		L.Hits = append(L.Hits, Hit{X: wx, Y: by, W: ww, H: bh2, Action: ActWatch, Index: TabWatch, Key: true, Tip: "Watch: the best current videos"})
		right = wx - 8
	}
	first, last := 0, len(cells)-1
	const arrowW = 26.0
	spent := 0.0 // spacing already taken from each tab
	tighten := func() {
		// At most 8 px a tab in all, so names stay 12 px apart (QA
		// v0.95.2-RC3/RC4: Warframe's eight tabs ran together when badges
		// let it take more): past that, short names, then scrolling.
		if over := total - (right - left); over > 0 && over/float64(len(cells))+spent <= 8 {
			// Still a little wide (a new badge, QA v0.94.7-RC4: WoW Forever's
			// Patch Notes "1" pushed The Tavern behind "›"): tighter spacing
			// keeps every tab in view, the same order, nothing hidden.
			cut := over / float64(len(cells))
			spent += cut
			for k := range cells {
				cells[k].tw -= cut
				cells[k].pad -= cut / 2
			}
			total -= over
		}
	}
	// Short names depend on the labels alone, never on a "1" badge or a
	// sparkle: the indicators are absorbed by tighter spacing (v0.95.1:
	// with The Tavern gone, WoW Forever's row fit at 738–834 px and a badge
	// turned "Raids & Dungeons" into "Raids").
	if total-sigW > right-left+float64(len(cells))*8 {
		// A row that doesn't fit, indicators aside, uses each tab's short name ("Raids"
		// for "Raids & Dungeons", "Patch Notes" for "Patch Notes · All
		// modes"), so every tab stays in view (QA v0.94.5: WoW Forever's
		// Patch Notes went behind "›").
		short := 0.0
		for k := range cells {
			if sl := shortTabLabel(cells[k].t.label); sl != cells[k].t.label {
				cells[k].t.label = sl
				lw := m.Width(sl, tf)
				cells[k].tw += lw - cells[k].lw
				cells[k].lw = lw
			}
			short += cells[k].tw
		}
		total = short
	}
	tighten()
	if total > right-left+0.5 {
		// Spacing is at its minimum (names never closer than 12 px, QA
		// v0.95.2-RC4: Warframe's row ran together): a count badge that
		// still doesn't fit becomes its small dot, so a badge never pushes
		// a tab out of view. The count is on the tab's page.
		total = 0
		for k := range cells {
			if cells[k].sig.Kind == SigCount {
				// A dot at the name's top-right corner, taking no width.
				ind, _ := indicatorOps(TabSignal{Kind: SigDot}, 0, 0, m)
				for i := range ind {
					ind[i].X -= 7
					ind[i].Y -= 8
					ind[i].Alpha = 0
				}
				_, old := indicatorOps(cells[k].sig, 0, 0, m)
				cells[k].ind = ind
				cells[k].tw -= old + 6
			}
			total += cells[k].tw
		}
		tighten()
	}
	if total > right-left+0.5 && len(cells) > 2 {
		// Patch Notes never scrolls out of view (QA v0.94.5: WoW Forever's
		// Events & Resets filled and pushed it behind "›"): on a row that
		// doesn't fit, it moves to just after Discover.
		pid := secIndex("updates") + 1
		for k := 2; k < len(cells); k++ {
			if cells[k].t.id == pid {
				pc := cells[k]
				copy(cells[2:k+1], cells[1:k])
				cells[1] = pc
				switch {
				case active == k:
					active = 1
				case active >= 1 && active < k:
					active++
				}
				break
			}
		}
	}
	if total > right-left+0.5 && len(cells) > 1 {
		viewW := right - left - 2*arrowW
		fits := func(a, b int) bool {
			w := 0.0
			for k := a; k <= b; k++ {
				w += cells[k].tw
			}
			return w <= viewW
		}
		first = 0
		if st.TabFirstSet {
			first = int(Clamp(float64(st.TabFirst), 0, float64(len(cells)-1)))
		}
		if !st.TabFirstSet || st.TabFirstFor != tab {
			if active < first {
				first = active
			}
			for first < active && !fits(first, active) {
				first++ // a newly opened tab is always in view
			}
		}
		for first > 0 && fits(first-1, len(cells)-1) {
			first-- // never scrolled past the end
		}
		last = first
		for last+1 < len(cells) && fits(first, last+1) {
			last++
		}
		arrow := func(x float64, glyph string, to int, tip string) {
			hov := st.Hover.Action == ActTabScroll && st.Hover.Index == to
			if hov {
				L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x + 2, Y: y + 6, W: arrowW - 4, H: th - 12, Radius: 6, Fill: T.CardHover})
			}
			gw := m.Width(glyph, FontButton)
			L.Header = append(L.Header, Op{Kind: OpText, X: x + (arrowW-gw)/2, Y: y + (th-lineH(FontButton))/2, Text: glyph, Font: FontButton, Color: T.Text})
			L.Hits = append(L.Hits, Hit{X: x, Y: y, W: arrowW, H: th, Action: ActTabScroll, Index: to, Key: true, Tip: tip})
		}
		if first > 0 {
			arrow(left, "‹", first-1, "More tabs")
		}
		if last < len(cells)-1 {
			arrow(right-arrowW, "›", first+1, "More tabs")
		}
		left += arrowW
	}
	tx := left
	for k := first; k <= last; k++ {
		cl := cells[k]
		t, tw := cl.t, cl.tw
		col := T.Text2
		switch {
		case t.id == tab:
			col = T.Text
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx + cl.pad - 2, Y: y + th - TokChromeTabUnderline, W: tw - 2*cl.pad + 4, H: TokChromeTabUnderline, Radius: 1, Fill: TokBrandAfkPurple})
		case st.Hover.Action == ActTab && st.Hover.Index == t.id:
			col = T.Text
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx + 2, Y: y + 4, W: tw - 4, H: th - 8, Radius: 6, Fill: T.CardHover})
		}
		L.Header = append(L.Header, Op{Kind: OpText, X: tx + cl.pad, Y: y + (th-lineH(tf))/2, Text: t.label, Font: tf, Color: col})
		for _, op := range cl.ind {
			op.X += tx + cl.pad + cl.lw + 6
			op.Y += y + th/2
			L.Header = append(L.Header, op)
		}
		L.Hits = append(L.Hits, Hit{X: tx, Y: y, W: tw, H: th, Action: ActTab, Index: t.id, Key: true, Tip: cl.sig.Tip})
		tx += tw
	}
	y += th
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	return y + 1
}

// shortSiteName: "Wowhead (WoW Forever)" → "Wowhead"; "Icy Veins: Forever
// Tier 1 sets" → "Icy Veins".
func shortSiteName(n string) string {
	for _, sep := range []string{" (", ": ", " - ", " — "} {
		if i := strings.Index(n, sep); i > 0 {
			n = n[:i]
		}
	}
	return n
}

// logoFit: the size a Contain-fitted image is drawn at inside w×h.
func logoFit(st UIState, url string, w, h float64) (float64, float64, bool) {
	if st.ImageSize == nil {
		return 0, 0, false
	}
	iw, ih, ok := st.ImageSize(url)
	if !ok || iw <= 0 || ih <= 0 {
		return 0, 0, false
	}
	sc := math.Min(w/float64(iw), h/float64(ih))
	return float64(iw) * sc, float64(ih) * sc, true
}

// shortTabLabel: a tab's name without its second half ("Builds &
// Talents" → "Builds", "Patch Notes · All modes" → "Patch Notes").
func shortTabLabel(s string) string {
	for _, sep := range []string{" · ", " & ", " and "} {
		if i := strings.Index(s, sep); i > 0 {
			s = s[:i]
		}
	}
	return s
}

// darkLogo: the logo's visible pixels are too dark to read on the header
// (under 3:1 against its near-black background).
func darkLogo(st UIState, url string) bool {
	if st.ImageLuma == nil {
		return false
	}
	l, ok := st.ImageLuma(url)
	return ok && LogoContrast(l) < 3
}

// LogoContrast: WCAG contrast of a logo of luminance l on the dark header.
func LogoContrast(l float64) float64 { return (l + 0.05) / (headerLuma + 0.05) }

// headerLuma: the header's darkest likely shade under a logo (the banner is
// dimmed towards the panel colour there).
const headerLuma = 0.012
