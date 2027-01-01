package layout

// Meta Intelligence V2 layout (docs/spec/meta-intelligence-v2.html): the
// Overview's "Top picks right now" and the Meta tab's build cards, patch
// movers and statistics. Essentials first; expanded builds show the full
// configuration with Copy build; every pick shows its evidence type,
// source and date (§04, §06).

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"afked/internal/briefing"
)

func evColor(kind string) Color {
	T := Theme
	switch kind {
	case briefing.EvOfficial:
		return T.AccentSoft
	case briefing.EvStatistical:
		return T.Success
	case briefing.EvCommunity:
		return TokWarning
	}
	return TokCatEvent
}

func chipOp(m Measurer, x, y float64, text string, col, bg Color) ([]Op, float64) {
	w := m.Width(text, FontBadge) + 12
	return []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: 20, Radius: 4, Fill: Mix(col, bg, 0.2)},
		{Kind: OpText, X: x + 6, Y: y + 2, Text: text, Font: FontBadge, Color: col}}, w
}

// MetaTabIndex is the Meta tab's position (deep links land there).
func MetaTabIndex() int { return tabOf("meta") }

// topPicksModule: the Overview's "Top picks right now" (§03: three to
// five actionable insights; each deep-links to its exact build).
func topPicksModule(m Measurer, b briefing.Briefing, mb briefing.MetaBrief, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	ops = append(ops, Op{Kind: OpText, X: 2, Y: 2, Text: "Top picks right now", Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text})
	y := 30.0
	if mb.Patch != "" {
		for _, ln := range Wrap(m, "For "+mb.Patch, FontSmall, w-4, 1) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		}
		y += lineH(FontSmall) + 8
	}
	n := len(mb.Picks)
	if n > 3 {
		n = 3
	}
	cols := 1
	if w >= 600 {
		cols = n
	}
	gap := 10.0
	cw := (w - gap*float64(cols-1)) / float64(cols)
	rowY, rowH := y, 0.0
	for i := 0; i < n; i++ {
		p := mb.Picks[i]
		c := i % cols
		if c == 0 && i > 0 {
			rowY += rowH + gap
			rowH = 0
		}
		x := float64(c) * (cw + gap)
		cops, ch := pickCard(m, p, cw, st.Hover.Action == ActBuild && st.Hover.Index == i, now)
		if cols > 1 {
			ch = 0 // equalised below
		}
		for _, op := range cops {
			op.X += x
			op.Y += rowY
			ops = append(ops, op)
		}
		_, natural := pickCard(m, p, cw, false, now)
		if natural > rowH {
			rowH = natural
		}
		if len(p.Slots) == 0 && p.Metric == "" && p.URL != "" {
			// Creator picks open the video at that moment; guides open the guide.
			hits = append(hits, Hit{X: x, Y: rowY, W: cw, H: natural, Action: ActOpen, Index: -4, URL: p.URL, Key: true})
		} else {
			hits = append(hits, Hit{X: x, Y: rowY, W: cw, H: natural, Action: ActBuild, Index: i, Key: true, Tip: "View in Meta"})
		}
		_ = ch
	}
	// Equal-height backgrounds in a row: redraw card frames at rowH.
	if cols > 1 {
		for k := range ops {
			if ops[k].Kind == OpRoundRect && ops[k].Radius == 10 && ops[k].Y == rowY {
				ops[k].H = rowH
			}
		}
	}
	y = rowY + rowH
	return ops, y, hits
}

// pickCard: collapsed pick (§04: asset, name, attributed label, use case,
// trend, one-sentence explanation, View Build).
func pickCard(m Measurer, p briefing.Pick, w float64, hover bool, now time.Time) ([]Op, float64) {
	T := Theme
	ip := 14.0
	bg := T.CardBg
	border := T.Divider
	if hover {
		border = Mix(TokAccent, bg, 0.55)
	}
	ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: 0, Radius: 10, Fill: bg, Border: border, HasBorder: true}}
	y := ip
	cops, cwid := chipOp(m, ip, y, strings.ToUpper(briefing.EvidenceLabel(p.Evidence)), evColor(p.Evidence), bg)
	ops = append(ops, cops...)
	if p.Trend != 0 {
		t, col := "▲", T.Success
		if p.Trend < 0 {
			t, col = "▼", T.Danger
		}
		ops = append(ops, Op{Kind: OpText, X: ip + cwid + 8, Y: y + 1, Text: t, Font: FontSmallB, Color: col})
	}
	y += 28
	name := Font{Size: 16, Line: 22, Weight: 700}
	for _, ln := range Wrap(m, p.Name, name, w-2*ip, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: name, Color: T.Text})
		y += lineH(name)
	}
	sub := p.UseCase
	if p.Metric != "" {
		sub = strings.Trim(p.Metric+" · "+p.UseCase, " ·")
	}
	if sub != "" {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 2, Text: sub, Font: FontSmallB, Color: T.Text2})
		y += lineH(FontSmallB) + 4
	}
	if p.Why != "" {
		for _, ln := range Wrap(m, p.Why, FontSmall, w-2*ip, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 2, Text: ln, Font: FontSmall, Color: T.Text})
			y += lineH(FontSmall)
		}
		y += 4
	}
	meta := p.Source
	if p.Sample != "" {
		meta = p.Sample
	} else if !p.Published.IsZero() {
		meta = strings.Trim(meta+" · "+briefing.Ago(p.Published, now), " ·")
	}
	for _, ln := range Wrap(m, meta, FontSmall, w-2*ip, 1) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 4, Text: ln, Font: FontSmall, Color: T.Text2})
	}
	y += lineH(FontSmall) + 10
	cta := pickCTA(p)
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: cta, Font: FontSmallB, Color: T.AccentSoft})
	y += lineH(FontSmallB) + ip
	ops[0].H = y
	return ops, y
}

// metaHeader: the top of the Meta tab (§03 Meta is execution): validation
// line, top builds (expandable), patch movers, statistics.
func metaHeader(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	mb := briefing.MetaFor(b)
	var ops []Op
	var hits []Hit
	y := 0.0
	if len(mb.Picks) == 0 && len(mb.Rising)+len(mb.Falling) == 0 && mb.Stats == nil {
		return nil, 0, nil
	}
	val := "Checked " + briefing.Ago(mb.Checked, now)
	if mb.Checked.IsZero() {
		val = "Not checked yet"
	}
	if mb.Patch != "" {
		val = mb.Patch + " · " + val
	}
	// Builds get cards; statistics have their own table below (no repeats).
	nBuilds := 0
	for _, p := range mb.Picks {
		if p.Metric == "" {
			nBuilds++
		}
	}
	title := "This patch"
	if nBuilds > 0 {
		title = "Top builds & picks"
	}
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: title, Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 2
	for _, ln := range Wrap(m, val, FontSmall, w-4, 1) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
	}
	y += lineH(FontSmall) + 10
	shown := 0
	// Picks without a configuration (creator picks, guides): a compact grid.
	var light []int
	for i, p := range mb.Picks {
		if p.Metric == "" && len(p.Slots) == 0 && len(light) < 8 {
			light = append(light, i)
		}
	}
	for i, p := range mb.Picks {
		if p.Metric != "" || len(p.Slots) == 0 {
			continue
		}
		if shown == 6 {
			break
		}
		shown++
		open := st.BuildOpen == i+1
		cops, ch, chits := buildCard(m, p, i, open, st, w, now)
		for _, op := range cops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h := range chits {
			h.Y += y
			hits = append(hits, h)
		}
		y += ch + 10
	}
	if len(light) > 0 {
		cols := 1
		if w >= 560 {
			cols = 2
		}
		gap := 10.0
		cw := (w - gap*float64(cols-1)) / float64(cols)
		rowY, rowH := y, 0.0
		for k, i := range light {
			if k%cols == 0 && k > 0 {
				rowY += rowH + gap
				rowH = 0
			}
			p := mb.Picks[i]
			x := float64(k%cols) * (cw + gap)
			cops, ch := pickCard(m, p, cw, false, now)
			for _, op := range cops {
				op.X += x
				op.Y += rowY
				ops = append(ops, op)
			}
			if ch > rowH {
				rowH = ch
			}
			if p.URL != "" {
				hits = append(hits, Hit{X: x, Y: rowY, W: cw, H: ch, Action: ActOpen, Index: -4, URL: p.URL, Key: true})
			}
		}
		y = rowY + rowH + 12
	}
	if len(mb.Rising)+len(mb.Falling) > 0 {
		y += 6
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "Patch movers", Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle) + 2
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "Official balance changes, not performance rankings.", Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 8
		cols := 2
		if w < 520 {
			cols = 1
		}
		cw := (w - 10*float64(cols-1)) / float64(cols)
		list := func(x, y0 float64, title string, mk string, col Color, mv []briefing.Mover) float64 {
			yy := y0
			ops = append(ops, Op{Kind: OpText, X: x, Y: yy, Text: title, Font: FontSmallB, Color: col})
			yy += lineH(FontSmallB) + 4
			if len(mv) == 0 {
				ops = append(ops, Op{Kind: OpText, X: x, Y: yy, Text: "None in this patch", Font: FontSmall, Color: T.Text2})
				return yy + lineH(FontSmall)
			}
			for _, v := range mv {
				chg := v.Change
				cwid := m.Width(chg, FontSmallB)
				tx := x + 18
				if st.img(v.Image) {
					ops = append(ops, Op{Kind: OpImage, X: x + 16, Y: yy - 1, W: 22, H: 22, Radius: 4, Text: v.Image})
					tx = x + 44
				} else {
					ops = append(ops, Op{Kind: OpText, X: x, Y: yy, Text: mk, Font: FontBody, Color: col})
				}
				if st.img(v.Image) {
					ops = append(ops, Op{Kind: OpText, X: x, Y: yy, Text: mk, Font: FontBody, Color: col})
				}
				for _, ln := range Wrap(m, v.Subject, FontBody, cw-cwid-(tx-x)-16, 1) {
					ops = append(ops, Op{Kind: OpText, X: tx, Y: yy, Text: ln, Font: FontBody, Color: T.Text})
				}
				ops = append(ops, Op{Kind: OpText, X: x + cw - cwid - 4, Y: yy + 1, Text: chg, Font: FontSmallB, Color: col})
				yy += lineH(FontBody) + 4
			}
			return yy
		}
		y1 := list(0, y, "▲ Buffed", "▲", T.Success, mb.Rising)
		var y2 float64
		if cols == 2 {
			y2 = list(cw+10, y, "▼ Nerfed", "▼", T.Danger, mb.Falling)
		} else {
			y2 = list(0, y1+10, "▼ Nerfed", "▼", T.Danger, mb.Falling)
		}
		if y2 > y1 {
			y1 = y2
		}
		y = y1 + 14
	}
	if s := mb.Stats; s != nil && len(s.Picks) > 0 {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "By the numbers", Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle) + 2
		note := fmt.Sprintf("%s · %s · %s · fetched %s", s.Source, s.Bracket, s.Window, briefing.Ago(s.Fetched, now))
		for _, ln := range Wrap(m, note, FontSmall, w-4, 2) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 8
		for i, sp := range s.Picks {
			if i == 10 {
				break
			}
			row := fmt.Sprintf("%.1f%%", sp.WinRate)
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: fmt.Sprint(i + 1), Font: FontSmallB, Color: T.Text2},
				Op{Kind: OpText, X: 30, Y: y, Text: sp.Name, Font: Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}, Color: T.Text})
			if sp.Role != "" && w >= 420 {
				ops = append(ops, Op{Kind: OpText, X: w * 0.45, Y: y + 1, Text: sp.Role, Font: FontSmall, Color: T.Text2})
			}
			ops = append(ops, Op{Kind: OpText, X: w - 150, Y: y + 1, Text: row + " win", Font: FontSmallB, Color: T.Success},
				Op{Kind: OpText, X: w - 70, Y: y + 1, Text: compactN(sp.Matches), Font: FontSmall, Color: T.Text2})
			y += lineH(FontBody) + 6
		}
		lbl := "Source: " + s.Source + " ↗"
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 2, Text: lbl, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: 0, Y: y - 4, W: m.Width(lbl, FontSmallB) + 10, H: lineH(FontSmallB) + 10, Action: ActOpen, Index: -4, URL: s.URL, Key: true})
		y += lineH(FontSmallB) + 16
	}
	ops = append(ops, Op{Kind: OpLine, X: 0, Y: y, W: w, H: 1, Fill: T.Divider})
	return ops, y + 14, hits
}

func compactN(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%dK", n/1000)
	}
	return fmt.Sprint(n)
}

// buildCard: a pick on the Meta tab; expanded it shows the complete
// configuration the source published, Copy build and the source.
func buildCard(m Measurer, p briefing.Pick, i int, open bool, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, h := pickCard(m, p, w, st.Hover.Action == ActBuild && st.Hover.Index == i, now)
	// Replace the CTA with the expand control.
	for k := len(ops) - 1; k >= 0; k-- {
		if ops[k].Kind == OpText && ops[k].Text == pickCTA(p) {
			if len(p.Slots) > 0 {
				if open {
					ops[k].Text = "Hide build ▴"
				} else {
					ops[k].Text = fmt.Sprintf("View build (%d) ▾", len(p.Slots))
				}
			}
			break
		}
	}
	var hits []Hit
	if len(p.Slots) > 0 {
		hits = append(hits, Hit{X: 0, Y: 0, W: w, H: h, Action: ActBuild, Index: i, Key: true})
	} else if p.URL != "" {
		hits = append(hits, Hit{X: 0, Y: 0, W: w, H: h, Action: ActOpen, Index: -4, URL: p.URL, Key: true})
	}
	if !open || len(p.Slots) == 0 {
		return ops, h, hits
	}
	ip := 14.0
	y := h - ip + 4
	cols := 3
	switch {
	case w < 320:
		cols = 1
	case w < 640:
		cols = 2
	}
	tw := (w - 2*ip - 8*float64(cols-1)) / float64(cols)
	tileH := 52.0
	for k, s := range p.Slots {
		x := ip + float64(k%cols)*(tw+8)
		ty := y + float64(k/cols)*(tileH+8)
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: ty, W: tw, H: tileH, Radius: 8, Fill: T.PanelBg, Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: x + 10, Y: ty + 7, Text: strings.ToUpper(s.Name), Font: FontBadge, Color: T.Text2})
		for _, ln := range Wrap(m, s.Value, FontSmallB, tw-20, 1) {
			ops = append(ops, Op{Kind: OpText, X: x + 10, Y: ty + 26, Text: ln, Font: FontSmallB, Color: T.Text})
		}
	}
	rows := (len(p.Slots) + cols - 1) / cols
	y += float64(rows)*(tileH+8) + 6
	copyLbl := "Copy build"
	if st.Copied == i+1 {
		copyLbl = "Copied ✓"
	}
	bw := m.Width(copyLbl, FontSmallB) + 28
	ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y, W: bw, H: 32, Radius: 8, Fill: TokAction},
		Op{Kind: OpText, X: ip + 14, Y: y + 7, Text: copyLbl, Font: FontSmallB, Color: 0xFFFFFF})
	hits = append(hits, Hit{X: ip, Y: y, W: bw, H: 32, Action: ActCopy, Index: i, URL: briefing.BuildText(p), Key: true, Tip: "Copy the build as text"})
	if p.URL != "" {
		sl := "Open source ↗"
		ops = append(ops, Op{Kind: OpText, X: ip + bw + 16, Y: y + 7, Text: sl, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: ip + bw + 10, Y: y, W: m.Width(sl, FontSmallB) + 12, H: 32, Action: ActOpen, Index: -4, URL: p.URL, Key: true})
	}
	y += 32 + ip
	ops[0].H = y
	// The card-wide toggle hit must not cover the buttons: limit it.
	hits[0].H = h - ip
	return ops, y, hits
}

// hasActionablePicks: the Overview shows picks only when they are builds
// or statistics (patch-buff fallbacks would repeat the patch card).
func hasActionablePicks(mb briefing.MetaBrief) bool {
	// MetaFor never pads picks with patch buffs, so any pick is real: a
	// build, a creator's current pick, a guide or a statistic.
	return len(mb.Picks) > 0
}

// pickCTA is the action label for a pick.
func pickCTA(p briefing.Pick) string {
	switch {
	case len(p.Slots) > 0:
		return "View complete build →"
	case p.Evidence == briefing.EvCreator:
		return "Watch the build ↗"
	case p.Metric != "":
		return "See in Meta →"
	case p.URL != "":
		return "Read the guide ↗"
	}
	return "See in Meta →"
}

// hasBuildPicks: at least one pick is a published build.
func hasBuildPicks(mb briefing.MetaBrief) bool {
	for _, p := range mb.Picks {
		if len(p.Slots) > 0 {
			return true
		}
	}
	return false
}

// classBuildsSection: WoW class builds for the exact edition (founder:
// "class builds on meta… needs to be for the game"). Statistical: the share
// of top players using the most common build, sample size, most-used gear
// and enchants, and a top log to see the talents.
func classBuildsSection(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	cb := b.ClassBuilds
	if cb == nil || len(cb.Specs) == 0 {
		return nil, 0, nil
	}
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "Class builds", Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 2
	win := cb.Window
	if win == "" {
		win = "logged players"
	}
	logs := fmt.Sprintf("%d logs", cb.Fights)
	if cb.Players > 0 {
		logs = fmt.Sprintf("%d players", cb.Players)
	}
	note := fmt.Sprintf("%s · most common in %s · %s, %s · updated %s", cb.Edition, win, cb.Source, logs, briefing.Ago(cb.Generated, now))
	for _, ln := range Wrap(m, note, FontSmall, w-4, 2) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 8
	cols := 1
	if w >= 560 {
		cols = 2
	}
	gap := 8.0
	cw := (w - gap*float64(cols-1)) / float64(cols)
	rowH := 58.0
	open := st.ClassOpen - 1
	i := 0
	for i < len(cb.Specs) {
		// One row of collapsed cards; an expanded spec takes the full width.
		if i == open {
			cops, ch, chits := classDetail(m, cb.Specs[i], i, w, st)
			for _, op := range cops {
				op.Y += y
				ops = append(ops, op)
			}
			for _, h := range chits {
				h.Y += y
				hits = append(hits, h)
			}
			y += ch + gap
			i++
			continue
		}
		for c := 0; c < cols && i < len(cb.Specs) && i != open; c++ {
			s := cb.Specs[i]
			x := float64(c) * (cw + gap)
			hov := st.Hover.Action == ActClass && st.Hover.Index == i
			border := T.Divider
			if hov {
				border = Mix(TokAccent, T.CardBg, 0.55)
			}
			ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: cw, H: rowH, Radius: 8, Fill: T.CardBg, Border: border, HasBorder: true},
				Op{Kind: OpText, X: x + 12, Y: y + 9, Text: specName(s.Spec) + " " + s.Class, Font: FontSmallB, Color: T.Text},
				Op{Kind: OpText, X: x + 12, Y: y + 9 + lineH(FontSmallB), Text: fmt.Sprintf("Top build: %.0f%% of %d players · %d pts", s.Share, s.Sample, s.Points), Font: FontSmall, Color: T.Text2},
				Op{Kind: OpText, X: x + cw - 22, Y: y + 18, Text: "▾", Font: FontSmallB, Color: T.AccentSoft})
			hits = append(hits, Hit{X: x, Y: y, W: cw, H: rowH, Action: ActClass, Index: i, Key: true, Tip: "Show gear and the top log"})
			i++
		}
		y += rowH + gap
	}
	// Founder 2026-12-09: "not seeing the other class builds". Say which
	// classes have no build yet and why, rather than leaving them out.
	if thin, none := cb.Missing(); len(thin) > 0 || len(none) > 0 {
		var parts []string
		if len(thin) > 0 {
			parts = append(parts, "Too few players logged yet: "+strings.Join(thin, ", ")+".")
		}
		if len(none) > 0 {
			parts = append(parts, "No logs yet: "+strings.Join(none, ", ")+".")
		}
		parts = append(parts, fmt.Sprintf("A build appears once %d players of a spec are logged; checked weekly.", briefing.MinClassSample))
		for _, ln := range Wrap(m, strings.Join(parts, " "), FontSmall, w-4, 6) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 6
	}
	ops = append(ops, Op{Kind: OpLine, X: 0, Y: y + 4, W: w, H: 1, Fill: T.Divider})
	return ops, y + 18, hits
}

func classDetail(m Measurer, s briefing.ClassBuild, i int, w float64, st UIState) ([]Op, float64, []Hit) {
	T := Theme
	ip := 14.0
	ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: 0, Radius: 10, Fill: T.CardBg, Border: Mix(TokAccent, T.CardBg, 0.45), HasBorder: true}}
	y := ip
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: specName(s.Spec) + " " + s.Class, Font: Font{Size: 16, Line: 22, Weight: 700}, Color: T.Text},
		Op{Kind: OpText, X: w - ip - 14, Y: y + 2, Text: "▴", Font: FontSmallB, Color: T.AccentSoft})
	hits := []Hit{{X: 0, Y: 0, W: w, H: 40, Action: ActClass, Index: i, Key: true}}
	y += 24
	line := fmt.Sprintf("%.0f%% of %d top players use the same %d-point build.", s.Share, s.Sample, s.Points)
	for _, ln := range Wrap(m, line, FontBody, w-2*ip, factLines(line)) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text})
		y += lineH(FontBody)
	}
	y += 8
	list := func(title string, rows []briefing.SlotPick) {
		if len(rows) == 0 {
			return
		}
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: title, Font: FontBadge, Color: T.Text2})
		y += 18
		cols := 1
		if w >= 560 {
			cols = 2
		}
		cw := (w - 2*ip - 12*float64(cols-1)) / float64(cols)
		for k, r := range rows {
			x := ip + float64(k%cols)*(cw+12)
			pct := fmt.Sprintf("%.0f%%", r.Share)
			pw := m.Width(pct, FontSmall)
			ops = append(ops, Op{Kind: OpText, X: x, Y: y, Text: r.Slot, Font: FontSmall, Color: T.Text2})
			for _, ln := range Wrap(m, r.Name, FontSmallB, cw-92-pw, 1) {
				ops = append(ops, Op{Kind: OpText, X: x + 80, Y: y, Text: ln, Font: FontSmallB, Color: T.Text})
			}
			ops = append(ops, Op{Kind: OpText, X: x + cw - pw, Y: y, Text: pct, Font: FontSmall, Color: T.Text2})
			if k%cols == cols-1 || k == len(rows)-1 {
				y += lineH(FontSmallB) + 4
			}
		}
		y += 10
	}
	list("MOST-USED GEAR", s.Gear)
	var ench []briefing.SlotPick
	for _, e := range s.Enchants {
		if e.Share >= 10 { // a handful of players is not a recommendation
			ench = append(ench, e)
		}
	}
	list("ENCHANTS", ench)
	if s.TopLog != "" {
		lbl := "See the talents in a top log ↗"
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: lbl, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: ip - 4, Y: y - 6, W: m.Width(lbl, FontSmallB) + 10, H: lineH(FontSmallB) + 12, Action: ActOpen, Index: -4, URL: s.TopLog, Key: true})
		y += lineH(FontSmallB) + 4
	}
	y += ip
	ops[0].H = y
	return ops, y, hits
}

var reCamel = regexp.MustCompile(`([a-z])([A-Z])`)

// specName: "BeastMastery" -> "Beast Mastery".
func specName(s string) string { return reCamel.ReplaceAllString(s, "$1 $2") }
