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
	gf := Font{Size: 26, Line: 32, Weight: 700}
	if !wide {
		gf = Font{Size: 21, Line: 27, Weight: 700}
	}
	ty := 14.0
	if st.img(b.Logo) {
		// The game's own logo (founder: show the game logo at the top).
		lh := 58.0
		if !wide {
			lh = 44
		}
		add([]Op{{Kind: OpImage, X: 0, Y: ty - 4, W: minf(textW, 260), H: lh, Text: b.Logo, Contain: true}}, pad, cy)
		ty += lh + 2
	} else {
		for _, ln := range Wrap(m, b.GameName, gf, textW, 2) {
			add([]Op{{Kind: OpText, X: 0, Y: ty, Text: ln, Font: gf, Color: T.Text}}, pad, cy)
			ty += lineH(gf)
		}
	}
	var meta []string
	if b.Version != "" {
		meta = append(meta, b.Version)
	}
	if !b.AwayFrom.IsZero() {
		meta = append(meta, briefing.LastPlayed(b.AwayFrom, now))
	}
	if len(meta) > 0 {
		for _, ln := range Wrap(m, strings.Join(meta, " · "), FontSmall, textW, 2) {
			add([]Op{{Kind: OpText, X: 0, Y: ty + 2, Text: ln, Font: FontSmall, Color: T.Text2}}, pad, cy)
			ty += lineH(FontSmall)
		}
	}
	ty += 10
	// Update Complete lives in the footer (§16); the banner only flags an
	// honest problem (cached, unavailable).
	pill, pc := "", T.Text2
	switch {
	case b.Complete:
	case b.State == briefing.StateCached || b.State == briefing.StateUnavailable:
		pill, pc = b.Status, T.Warning
	default:
		pill = b.Status
	}
	switch b.NoteKind { // result of a manual refresh
	case "new":
		pill, pc = b.Note, T.Success
	case "caughtup":
		pill, pc = b.Note, T.Text2
	case "failed":
		pill, pc = b.Note, T.Warning
	}
	if pill != "" && ty+24 <= bh+8 {
		pw := m.Width(pill, FontSmallB) + 20
		add([]Op{{Kind: OpRoundRect, X: 0, Y: ty, W: pw, H: 24, Radius: 12, Fill: Mix(pc, T.PanelBg, 0.16)},
			{Kind: OpText, X: 10, Y: ty + 3, Text: pill, Font: FontSmallB, Color: pc}}, pad, cy)
		ty += 24
	}
	if ty > bh || !st.img(art) {
		bh = ty // no art: the banner is only as tall as its text (§16)
	}
	y = cy + bh + 12

	// Tab bar.
	tf := Font{Size: 13, Line: 18, Weight: 600}
	tx := pad
	th := 30.0
	for _, t := range gameTabs(b) {
		tw := m.Width(t.label, tf) + 22
		if tx+tw > width-pad {
			tx = pad
			y += th + 6
		}
		fill, col := T.CardBg, T.Text2
		switch {
		case t.id == tab:
			fill, col = actionPurple, 0xFFFFFF
		case st.Hover.Action == ActTab && st.Hover.Index == t.id:
			fill, col = T.CardHover, T.Text
		}
		L.Header = append(L.Header,
			Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: th, Radius: 8, Fill: fill},
			Op{Kind: OpText, X: tx + 11, Y: y + (th-lineH(tf))/2, Text: t.label, Font: tf, Color: col})
		L.Hits = append(L.Hits, Hit{X: tx, Y: y, W: tw, H: th, Action: ActTab, Index: t.id})
		tx += tw + 6
	}
	y += th + 10
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	_ = strings.Join
	return y + 1
}

// gameFooter: the slim signature footer (§28): Update Complete. with a thin
// bar and 100% (only after a successful check) on the left, compact Time to
// Play on the right. Ops are relative to the footer top.
func gameFooter(b briefing.Briefing, st UIState, m Measurer, width, pad float64, now time.Time) (F []Op, fh float64, btn Hit, refreshHit Hit) {
	T := Theme
	inner := width - 2*pad
	// ---- Footer (slim, §05) -------------------------------------------
	fh = 60.0
	fy := 0.0
	F = append(F, Op{Kind: OpLine, X: 0, Y: fy, W: width, H: 1, Fill: T.Divider})
	sx := pad
	loading := b.State == briefing.StateLoading || b.State == briefing.StateRefreshing
	if loading {
		// Fills as each source is checked; never shows 100% before the
		// checks finish (Update Complete. replaces it on success).
		frac := 0.04
		lbl := "Checking sources…"
		if st.ProgTotal > 0 {
			frac = float64(st.ProgDone) / float64(st.ProgTotal)
			if frac > 0.97 {
				frac = 0.97
			}
			if frac < 0.04 {
				frac = 0.04
			}
			lbl = fmt.Sprintf("Checking sources… %d of %d", st.ProgDone, st.ProgTotal)
		}
		barW := 160.0
		F = append(F, Op{Kind: OpText, X: sx, Y: fy + 12, Text: lbl, Font: FontSmallB, Color: T.Text},
			Op{Kind: OpRoundRect, X: sx, Y: fy + 36, W: barW, H: 4, Radius: 2, Fill: T.Divider},
			Op{Kind: OpRoundRect, X: sx, Y: fy + 36, W: barW * frac, H: 4, Radius: 2, Fill: TokBrandAfkPurple})
		sx += barW + 48
	} else if b.Complete {
		// Unobtrusive last-checked status (upgrade §6); the full "Update
		// Complete. 100%" moment belongs to the animation.
		lbl := briefing.CompleteLabel
		chk := briefing.CheckedLabel(b.CachedAt, now)
		F = append(F, Op{Kind: OpRoundRect, X: sx, Y: fy + 25, W: 8, H: 8, Radius: 4, Fill: T.Success},
			Op{Kind: OpText, X: sx + 16, Y: fy + 13, Text: lbl, Font: FontSmallB, Color: T.Text})
		if chk != "" {
			F = append(F, Op{Kind: OpText, X: sx + 16, Y: fy + 13 + lineH(FontSmallB), Text: chk, Font: FontSmall, Color: T.Text2})
		}
		w1 := math.Max(m.Width(lbl, FontSmallB), m.Width(chk, FontSmall))
		sx += 16 + w1 + 20
	} else if b.Status != "" {
		for k, ln := range Wrap(m, b.Status, FontSmall, inner*0.45, 2) {
			F = append(F, Op{Kind: OpText, X: sx, Y: fy + 14 + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text2})
		}
		sx += inner * 0.45
	}
	btnW, btnH := 132.0, 38.0
	btnX := width - pad - btnW
	btnY := fy + (fh-btnH)/2
	bf := actionPurple
	if st.Hover.Action == ActDismiss {
		bf = Mix(0xFFFFFF, actionPurple, 0.1)
	}
	F = append(F, Op{Kind: OpRoundRect, X: btnX, Y: btnY, W: btnW, H: btnH, Radius: 8, Fill: bf},
		Op{Kind: OpText, X: btnX + (btnW-m.Width(briefing.DismissLabel, FontSmallB))/2, Y: btnY + (btnH-lineH(FontSmallB))/2, Text: briefing.DismissLabel, Font: FontSmallB, Color: 0xFFFFFF})
	// Refresh: beside the freshness status (founder: away from the window
	// controls). A real check with the signature animation.
	if !loading {
		lbl := "Refresh"
		rw := m.Width(lbl, FontSmallB) + 40
		rx, ry := sx, fy+(fh-30)/2
		fill := T.CardBg
		if st.Hover.Action == ActRefresh {
			fill = T.CardHover
		}
		F = append(F, Op{Kind: OpRoundRect, X: rx, Y: ry, W: rw, H: 30, Radius: 8, Fill: fill, Border: T.Divider, HasBorder: true})
		F = append(F, refreshIcon(rx+15, ry+15, T.Text2)...)
		F = append(F, Op{Kind: OpText, X: rx + 28, Y: ry + (30-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: T.Text})
		refreshHit = Hit{X: rx, Y: ry, W: rw, H: 30, Action: ActRefresh}
	}
	if st.HotkeyHint != "" && inner > 620 {
		// Subtle reminder of the reopen shortcut, beside Time to Play.
		hw := m.Width(st.HotkeyHint, FontSmall)
		F = append(F, Op{Kind: OpText, X: btnX - 14 - hw, Y: btnY + (btnH-lineH(FontSmall))/2, Text: st.HotkeyHint, Font: FontSmall, Color: Mix(T.Text2, T.PanelBg, 0.75)})
	}
	btn = Hit{X: btnX, Y: btnY, W: btnW, H: btnH, Action: ActDismiss}
	return F, fh, btn, refreshHit
}

// profileChip draws the player's profile left of the settings gear
// (founder: "their profile at the top"); returns the width it takes.
func profileChip(L *Layout, b briefing.Briefing, st UIState, m Measurer, gx, y float64) (reserve float64) {
	T := Theme
	// The player's profile, left of settings (founder: "their profile at the top").
	if pr := b.Profile; pr.Name != "" || pr.Games > 0 {
		name := pr.Name
		if name == "" {
			name = "You"
		}
		sub := ""
		if pr.Games > 0 {
			sub = count(pr.Games, "game tracked", "games tracked")
		}
		nf := FontSmallB
		nw := m.Width(name, nf)
		if sw := m.Width(sub, FontSmall); sw > nw {
			nw = sw
		}
		av := 32.0
		px := gx - 12 - nw - av - 10
		reserve = gx - px
		if st.img(pr.Avatar) {
			L.Header = append(L.Header, Op{Kind: OpImage, X: px, Y: y - 4, W: av, H: av, Radius: av / 2, Text: pr.Avatar})
		} else {
			ini := strings.ToUpper(string([]rune(name)[0]))
			L.Header = append(L.Header,
				Op{Kind: OpRoundRect, X: px, Y: y - 4, W: av, H: av, Radius: av / 2, Fill: TokBrandAfkPurple},
				Op{Kind: OpText, X: px + (av-m.Width(ini, FontSmallB))/2, Y: y + 2, Text: ini, Font: FontSmallB, Color: 0xFFFFFF})
		}
		L.Header = append(L.Header, Op{Kind: OpText, X: px + av + 10, Y: y - 5, Text: name, Font: nf, Color: T.Text})
		if sub != "" {
			L.Header = append(L.Header, Op{Kind: OpText, X: px + av + 10, Y: y + 12, Text: sub, Font: FontSmall, Color: T.Text2})
		}
	}
	return reserve
}
