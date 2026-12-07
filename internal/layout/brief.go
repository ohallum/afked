package layout

import (
	"fmt"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// The launch overlay (visual handoff v1.1 §05): a curated 30–60 second
// briefing. Game banner, one AFKed Edge, up to three Before You Play
// takeaways, up to three compact modules chosen by value, slim footer.
// Depth lives in the full view ("Open AFKed", UIState.Full).

const actionPurple Color = 0x6944CC

func buildBrief(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := 20.0
	if width < 520 {
		pad = 14
	}
	inner := width - 2*pad
	wide := width >= 620

	// ---- Header: wordmark, tagline, close -----------------------------
	y := 14.0
	wmH := 20.0
	wmScale := wmH / (WordmarkBottom - WordmarkTop)
	wmBase := -WordmarkTop*wmScale + 2
	L.Header = append(L.Header,
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple},
	)
	if width >= 440 {
		tx := pad + WordmarkWidth*wmScale + 14
		L.Header = append(L.Header, Op{Kind: OpLine, X: tx - 7, Y: y + 2, W: 1, H: 18, Fill: T.Divider},
			Op{Kind: OpText, X: tx, Y: y + 3, Text: "Your gaming intelligence agent", Font: FontSmall, Color: T.Text2})
	}
	cs := 30.0
	cx := width - pad - cs + 6
	closeFill := T.PanelBg
	if st.Hover.Action == ActClose {
		closeFill = T.CardHover
	}
	L.Header = append(L.Header,
		Op{Kind: OpRoundRect, X: cx, Y: y - 4, W: cs, H: cs, Radius: 8, Fill: closeFill},
		Op{Kind: OpText, X: cx + (cs-m.Width("×", FontClose))/2, Y: y - 4 + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: T.Text2})
	L.Hits = append(L.Hits, Hit{X: cx, Y: y - 4, W: cs, H: cs, Action: ActClose})
	y += 34
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	headerH := y + 1

	// ---- Content (scrolls) --------------------------------------------
	var C []Op
	cy := 16.0
	add := func(ops []Op, dx, dy float64) {
		for _, op := range ops {
			op.X += dx
			op.Y += dy
			C = append(C, op)
		}
	}
	addHit := func(h Hit, dx, dy float64) {
		h.X += dx
		h.Y += dy
		h.InContent = true
		L.Hits = append(L.Hits, h)
	}

	// Banner: game identity, version, last session, truthful status; art
	// on the right fading into the panel.
	bh := 112.0
	if wide {
		bh = 128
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
		meta = append(meta, briefing.AwayFor(b.AwayFrom, now)+" since last played")
	}
	if len(meta) > 0 {
		for _, ln := range Wrap(m, strings.Join(meta, " · "), FontSmall, textW, 2) {
			add([]Op{{Kind: OpText, X: 0, Y: ty + 2, Text: ln, Font: FontSmall, Color: T.Text2}}, pad, cy)
			ty += lineH(FontSmall)
		}
	}
	ty += 10
	pill, pc := b.Status, T.Text2
	switch {
	case b.Complete:
		pill, pc = "✓ "+briefing.CompleteLabel, T.Success
	case b.State == briefing.StateCached || b.State == briefing.StateUnavailable:
		pc = T.Warning
	}
	if pill != "" && ty+24 <= bh+8 {
		pw := m.Width(pill, FontSmallB) + 20
		add([]Op{{Kind: OpRoundRect, X: 0, Y: ty, W: pw, H: 24, Radius: 12, Fill: Mix(pc, T.PanelBg, 0.16)},
			{Kind: OpText, X: 10, Y: ty + 3, Text: pill, Font: FontSmallB, Color: pc}}, pad, cy)
		ty += 24
	}
	if ty > bh {
		bh = ty
	}
	cy += bh + 16

	// Nothing to brief: say so honestly, still show where the game stands.
	if b.NewsCount() == 0 && b.Edge == nil && len(b.Stories) == 0 {
		msg := b.Subtitle
		lines := Wrap(m, msg, Font{Size: 16, Line: 24, Weight: 600}, inner-32, 3)
		h := float64(len(lines))*24 + 32
		add([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: 12, Fill: T.CardBg}}, pad, cy)
		for k, ln := range lines {
			add([]Op{{Kind: OpText, X: 16, Y: 16 + float64(k)*24, Text: ln, Font: Font{Size: 16, Line: 24, Weight: 600}, Color: T.Text}}, pad, cy)
		}
		cy += h + 14
	} else {
		// Primary area: Edge + Before You Play.
		takeaways := briefTakeaways(b)
		if wide && b.Edge != nil && len(takeaways) > 0 {
			ew := inner*0.58 - 6
			bw := inner - ew - 12
			eops, eh, ehits := edgeCard(m, b, st, ew, now)
			bops, bh2, bhits := bypCard(m, b, takeaways, st, bw)
			h := eh
			if bh2 > h {
				h = bh2
			}
			eops[0].H, bops[0].H = h, h
			add(eops, pad, cy)
			add(bops, pad+ew+12, cy)
			for _, x := range ehits {
				addHit(x, pad, cy)
			}
			for _, x := range bhits {
				addHit(x, pad+ew+12, cy)
			}
			cy += h + 14
		} else {
			if b.Edge != nil {
				ops, h, hits := edgeCard(m, b, st, inner, now)
				add(ops, pad, cy)
				for _, x := range hits {
					addHit(x, pad, cy)
				}
				cy += h + 14
			}
			if len(takeaways) > 0 {
				ops, h, hits := bypCard(m, b, takeaways, st, inner)
				add(ops, pad, cy)
				for _, x := range hits {
					addHit(x, pad, cy)
				}
				cy += h + 14
			}
		}
		// Supporting modules: up to three, chosen by value.
		mods := pickModules(b, st)
		if len(mods) > 0 {
			cols := len(mods)
			if !wide {
				cols = 1
			}
			gap := 12.0
			mw := (inner - gap*float64(cols-1)) / float64(cols)
			var built [][]Op
			var hitsAll [][]Hit
			rowH := 0.0
			for _, md := range mods {
				ops, h, hits := md(m, b, st, mw, now)
				built = append(built, ops)
				hitsAll = append(hitsAll, hits)
				if h > rowH {
					rowH = h
				}
			}
			for k := range built {
				x := pad
				yy := cy
				if cols > 1 {
					x = pad + float64(k)*(mw+gap)
					built[k][0].H = rowH
				}
				add(built[k], x, yy)
				for _, hh := range hitsAll[k] {
					addHit(hh, x, yy)
				}
				if cols == 1 {
					cy += built[k][0].H + 12
				}
			}
			if cols > 1 {
				cy += rowH + 12
			}
		}
	}
	// Everything else, already open (founder: no need to click "Open
	// AFKed"): the full overview's sections follow the curated top.
	if wide && (len(b.Stories) > 0 || b.LatestPatch != nil || len(b.TopVideos) > 0 || b.YouTubeTrending != "") {
		hd := "Everything else for " + briefing.ShortName(b.GameName)
		add([]Op{{Kind: OpText, X: 0, Y: 4, Text: hd, Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text},
			{Kind: OpLine, X: 0, Y: 36, W: inner, H: 1, Fill: T.Divider}}, pad, cy)
		cy += 48
		gst := st
		gst.Full, gst.SkipTop, gst.Tab, gst.Scroll = true, true, 0, 0
		g := buildGrid(b, gst, m, width, 1e9, now)
		for _, op := range g.Content {
			op.Y += cy
			C = append(C, op)
		}
		for _, h := range g.Hits {
			if h.InContent {
				h.Y += cy
				L.Hits = append(L.Hits, h)
			}
		}
		cy += g.ContentH
	}
	L.Content = C
	L.ContentH = cy + 4

	// ---- Footer (slim, §05) -------------------------------------------
	fh := 60.0
	var F []Op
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
			Op{Kind: OpRoundRect, X: sx, Y: fy + 36, W: barW * frac, H: 4, Radius: 2, Fill: TokBrandAfkPurple},
			Op{Kind: OpText, X: sx + barW + 8, Y: fy + 29, Text: fmt.Sprintf("%d%%", int(frac*100)), Font: FontSmall, Color: T.Text2})
		sx += barW + 48
	} else if b.Complete {
		lbl := briefing.CompleteLabel
		F = append(F, Op{Kind: OpText, X: sx, Y: fy + 12, Text: lbl, Font: FontSmallB, Color: T.Text})
		bx := sx
		F = append(F, Op{Kind: OpRoundRect, X: bx, Y: fy + 36, W: 72, H: 4, Radius: 2, Fill: TokBrandAfkPurple},
			Op{Kind: OpText, X: bx + 80, Y: fy + 29, Text: "100%", Font: FontSmall, Color: T.Text2})
		sx += m.Width(lbl, FontSmallB) + 28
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
	// No "Open AFKed": the whole briefing is always open (founder, 2026-12-07).
	total := headerH + L.ContentH + fh
	if total > maxH {
		total = maxH
	}
	L.H = total
	L.ViewY = headerH
	L.ViewH = total - headerH - fh
	if L.ViewH < 0 {
		L.ViewH = 0
	}
	L.MaxScroll = L.ContentH - L.ViewH
	if L.MaxScroll < 0 {
		L.MaxScroll = 0
	}
	footY := total - fh
	for _, op := range F {
		op.Y += footY
		L.Footer = append(L.Footer, op)
	}
	L.Hits = append(L.Hits, Hit{X: btnX, Y: btnY + footY, W: btnW, H: btnH, Action: ActDismiss})
	if L.MaxScroll > 0 && L.ViewH > 0 {
		L.BarH = maxf(24, L.ViewH*L.ViewH/L.ContentH)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(clamp(st.Scroll, 0, L.MaxScroll)/L.MaxScroll)
		L.ScrollbarX = width - 7
	}
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// briefTakeaways: Before You Play without the Edge's own story, max 3.
func briefTakeaways(b briefing.Briefing) []briefing.Takeaway {
	var out []briefing.Takeaway
	for _, t := range b.BeforeYouPlay {
		if b.Edge != nil && t.Index == b.Edge.Index {
			continue
		}
		out = append(out, t)
		if len(out) == 3 {
			break
		}
	}
	return out
}

func edgeCard(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	e := b.Edge
	ip := 18.0
	bg := T.CardHighlight
	var ops []Op
	y := ip
	chip := "⚡ THE AFKED EDGE"
	cw := m.Width(chip, FontBadge) + 16
	ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y, W: cw, H: 22, Radius: 11, Fill: Mix(TokAccent, bg, 0.24)},
		Op{Kind: OpText, X: ip + 8, Y: y + 3, Text: chip, Font: FontBadge, Color: T.AccentSoft})
	if e.Timing != "" {
		tw := m.Width(e.Timing, FontSmallB)
		col := T.Success
		if strings.HasPrefix(e.Timing, "Ends") {
			col = T.Warning
		}
		ops = append(ops, Op{Kind: OpText, X: w - ip - tw, Y: y + 3, Text: e.Timing, Font: FontSmallB, Color: col})
	}
	y += 32
	hf := Font{Size: 20, Line: 26, Weight: 700}
	for _, ln := range Wrap(m, e.Headline, hf, w-2*ip, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: hf, Color: T.Text})
		y += lineH(hf)
	}
	y += 4
	if e.What != "" && !strings.EqualFold(e.What, e.Headline) {
		for _, ln := range Wrap(m, e.What, FontBody, w-2*ip, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text})
			y += lineH(FontBody)
		}
		y += 2
	}
	if e.Why != "" {
		for _, ln := range Wrap(m, "Why it matters: "+e.Why, FontSmall, w-2*ip, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
	}
	// Loadout preview when the Edge is an actual build.
	if lo := e.Story.Loadout; len(lo) > 0 {
		y += 8
		n := len(lo)
		if n > 5 {
			n = 5
		}
		gap := 6.0
		tw := (w - 2*ip - gap*float64(n-1)) / float64(n)
		for k := 0; k < n; k++ {
			x := ip + float64(k)*(tw+gap)
			ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: 44, Radius: 8, Fill: Mix(0xFFFFFF, bg, 0.05)})
			for j, ln := range Wrap(m, lo[k].Name, FontBadge, tw-10, 1) {
				ops = append(ops, Op{Kind: OpText, X: x + 6, Y: y + 4 + float64(j)*14, Text: ln, Font: FontBadge, Color: T.Text2})
			}
			for _, ln := range Wrap(m, lo[k].Value, FontSmall, tw-10, 1) {
				ops = append(ops, Op{Kind: OpText, X: x + 6, Y: y + 22, Text: ln, Font: FontSmall, Color: T.Text})
			}
		}
		y += 44
	}
	y += 12
	// Action + supporting numbers (only real ones).
	var hits []Hit
	act := e.Do
	if len(act) > 34 {
		act = "Open the source"
	}
	act += " →"
	aw := m.Width(act, FontSmallB) + 28
	af := actionPurple
	if st.Hover.Action == ActOpen && st.Hover.Index == e.Index {
		af = Mix(0xFFFFFF, actionPurple, 0.1)
	}
	ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y, W: aw, H: 36, Radius: 8, Fill: af},
		Op{Kind: OpText, X: ip + 14, Y: y + 8, Text: act, Font: FontSmallB, Color: 0xFFFFFF})
	hits = append(hits, Hit{X: ip, Y: y, W: aw, H: 36, Action: ActOpen, Index: e.Index})
	sx := ip + aw + 16
	for _, s := range e.Stats {
		sw := m.Width(s[0], FontTitle)
		lw := m.Width(s[1], FontSmall)
		cw := maxf(sw, lw)
		if sx+cw > w-ip {
			break
		}
		ops = append(ops, Op{Kind: OpText, X: sx, Y: y - 2, Text: s[0], Font: FontTitle, Color: T.Text},
			Op{Kind: OpText, X: sx, Y: y + 18, Text: s[1], Font: FontSmall, Color: T.Text2})
		sx += cw + 18
	}
	y += 36 + 10
	// Confidence and evidence trail.
	var ev []string
	cnt := map[string]int{}
	for _, x := range e.Evidence {
		cnt[x.Kind]++
	}
	for _, k := range []string{"official", "report", "discussion", "video", "limitation", "contradiction"} {
		if n := cnt[k]; n > 0 {
			ev = append(ev, count(n, evName[k][0], evName[k][1]))
		}
	}
	line := e.Confidence
	if e.Version != "" {
		line += " · " + e.Version
	}
	if len(ev) > 0 {
		line += " · Evidence: " + strings.Join(ev, ", ")
	}
	for _, ln := range Wrap(m, line, FontSmall, w-2*ip, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	// The evidence trail itself (Collective Intelligence): who said what.
	shown := 0
	for _, x := range e.Evidence {
		if shown == 3 {
			break
		}
		if x.URL == e.Story.URL && x.Kind != "limitation" && x.Kind != "contradiction" {
			continue // the lead itself
		}
		shown++
		if shown == 1 {
			y += 6
		}
		lbl := evName[x.Kind][0]
		col := T.Text2
		switch x.Kind {
		case "limitation":
			lbl, col = "limitation", T.Warning
		case "contradiction":
			lbl, col = "counterpoint", T.Danger
		}
		head := strings.ToUpper(lbl[:1]) + lbl[1:] + " · " + x.Source
		if x.Votes > 0 {
			head += " · " + compact(x.Votes)
		}
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: head, Font: FontBadge, Color: col})
		y += 15
		for _, ln := range Wrap(m, x.Text, FontSmall, w-2*ip, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text})
			y += lineH(FontSmall) + 4
		}
	}
	y += ip - 4
	bgOp := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: bg, Border: Mix(TokAccent, bg, 0.5), HasBorder: true}
	return append([]Op{bgOp}, ops...), y, hits
}

var evName = map[string][2]string{
	"official": {"official post", "official posts"}, "report": {"report", "reports"}, "discussion": {"Reddit thread", "Reddit threads"},
	"video": {"video", "videos"}, "limitation": {"limitation", "limitations"}, "contradiction": {"counterpoint", "counterpoints"},
}

func bypCard(m Measurer, b briefing.Briefing, tks []briefing.Takeaway, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	ip := 16.0
	var ops []Op
	var hits []Hit
	y := ip
	title := "Before You Play"
	if b.Mode == briefing.ModeShort {
		title = "Since you last played"
	} else if b.Mode == briefing.ModeReturning {
		title = "Welcome back"
	}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: title, Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text})
	y += 34
	for i, tk := range tks {
		rowY := y
		chip := sectionChip[tk.Section]
		cc := chipColor(tk.Section)
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: chip, Font: FontBadge, Color: cc})
		y += 16
		bold := Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}
		for _, ln := range Wrap(m, tk.Text, bold, w-2*ip-14, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: bold, Color: T.Text})
			y += lineH(bold)
		}
		for _, ln := range Wrap(m, tk.Source, FontSmall, w-2*ip-14, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width("›", FontTitle), Y: rowY + 18, Text: "›", Font: FontTitle, Color: T.Text2})
		hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY + 8, Action: ActOpen, Index: tk.Index})
		y += 10
		if i < len(tks)-1 {
			ops = append(ops, Op{Kind: OpLine, X: ip, Y: y - 5, W: w - 2*ip, H: 1, Fill: T.Divider})
			y += 6
		}
	}
	y += ip - 10
	bg := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true}
	return append([]Op{bg}, ops...), y, hits
}

type module func(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit)

// pickModules selects up to three supporting modules by value (§05).
func pickModules(b briefing.Briefing, st UIState) []module {
	var mods []module
	addIf := func(ok bool, md module) {
		if ok && len(mods) < 3 {
			mods = append(mods, md)
		}
	}
	lo := featuredLoadout(b)
	addIf(lo >= 0 && (b.Edge == nil || b.Edge.Index != lo), func(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
		return loadoutModule(m, b, lo, st, w)
	})
	addIf(len(b.Warnings) > 0, warningsModule)
	addIf(len(redditTop(b)) > 0, communityModule)
	addIf(len(b.TopVideos) > 0 || b.YouTubeTrending != "", videoModule)
	addIf(len(rewardsList(b)) > 0, rewardsModule)
	addIf(len(b.Opportunities) > 0, opportunitiesModule)
	return mods
}

func moduleFrame(m Measurer, title, link string, w float64, linkTab int) ([]Op, float64, []Hit) {
	T := Theme
	ip := 14.0
	ops := []Op{{Kind: OpText, X: ip, Y: ip, Text: title, Font: FontTitle, Color: T.Text}}
	var hits []Hit
	if link != "" {
		lw := m.Width(link, FontSmallB)
		if m.Width(title, FontTitle)+lw+24 < w-2*ip {
			ops = append(ops, Op{Kind: OpText, X: w - ip - lw, Y: ip + 2, Text: link, Font: FontSmallB, Color: T.AccentSoft})
			hits = append(hits, Hit{X: w - ip - lw - 6, Y: ip - 4, W: lw + 12, H: 26, Action: ActTab, Index: linkTab})
		}
	}
	return ops, ip + lineH(FontTitle) + 10, hits
}

func finish(ops []Op, y, w float64) ([]Op, float64) {
	T := Theme
	y += 6
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y
}

func tabOf(id string) int { return secIndex(id) + 1 }

func featuredLoadout(b briefing.Briefing) int {
	for i, s := range b.Stories {
		if len(s.Loadout) > 0 {
			return i
		}
	}
	return -1
}

func loadoutModule(m Measurer, b briefing.Briefing, idx int, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	s := b.Stories[idx]
	ops, y, hits := moduleFrame(m, "Featured Loadout", "Open →", w, 0)
	hits = nil
	ip := 14.0
	name := func() string {
		if s.LoadoutName != "" {
			return s.LoadoutName
		}
		return "Build"
	}()
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: name, Font: Font{Size: 17, Line: 22, Weight: 700}, Color: T.Text})
	y += 24
	for _, ln := range Wrap(m, attributionShort(s)+" · "+s.Claim.Label(), FontSmall, w-2*ip, 1) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
	}
	y += lineH(FontSmall) + 8
	for k, sl := range s.Loadout {
		if k == 6 {
			break
		}
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: sl.Name, Font: FontSmall, Color: T.Text2})
		for _, ln := range Wrap(m, sl.Value, FontSmallB, w-2*ip-92, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip + 92, Y: y, Text: ln, Font: FontSmallB, Color: T.Text})
		}
		y += lineH(FontSmall) + 4
	}
	hits = append(hits, Hit{X: 0, Y: 0, W: w, H: y, Action: ActOpen, Index: idx})
	ops, y = finish(ops, y+ip-6, w)
	return ops, y, hits
}

func warningsModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Don't Waste Your Time", "", w, 0)
	ip := 14.0
	for k, wn := range b.Warnings {
		if k == 3 {
			break
		}
		rowY := y
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "!", Font: FontSmallB, Color: T.Warning})
		for _, ln := range Wrap(m, wn.Text, Font{Size: FontSmall.Size, Line: FontSmall.Line, Weight: 600}, w-2*ip-14, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y, Text: ln, Font: Font{Size: FontSmall.Size, Line: FontSmall.Line, Weight: 600}, Color: T.Text})
			y += lineH(FontSmall)
		}
		for _, ln := range Wrap(m, wn.Why, FontSmall, w-2*ip-14, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		if wn.Index >= -1 {
			hits = append(hits, Hit{X: 0, Y: rowY - 2, W: w, H: y - rowY + 4, Action: ActOpen, Index: wn.Index})
		}
		y += 8
	}
	ops, y = finish(ops, y+6, w)
	return ops, y, hits
}

func redditTop(b briefing.Briefing) []int {
	var idx []int
	for i, s := range b.Stories {
		if s.Kind == "community" && s.Engagement > 0 {
			idx = append(idx, i)
		}
	}
	for i := 0; i < len(idx); i++ {
		for j := i + 1; j < len(idx); j++ {
			if b.Stories[idx[j]].Engagement > b.Stories[idx[i]].Engagement {
				idx[i], idx[j] = idx[j], idx[i]
			}
		}
	}
	if len(idx) > 3 {
		idx = idx[:3]
	}
	return idx
}

func communityModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Trending in the Community", "View all →", w, tabOf("reddit"))
	ip := 14.0
	for _, i := range redditTop(b) {
		s := b.Stories[i]
		rowY := y
		head := s.Source + " · " + briefing.Ago(s.Published, now)
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: head, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
		for _, ln := range Wrap(m, s.Title, Font{Size: FontSmall.Size + 1, Line: FontSmall.Line + 2, Weight: 600}, w-2*ip, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: Font{Size: FontSmall.Size + 1, Line: FontSmall.Line + 2, Weight: 600}, Color: T.Text})
			y += lineH(FontSmall) + 2
		}
		st := "▲ " + compact(s.Engagement)
		if s.Comments > 0 {
			st += "   " + compact(s.Comments) + " comments"
		}
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: st, Font: FontSmallB, Color: T.Warning})
		y += lineH(FontSmall) + 8
		hits = append(hits, Hit{X: 0, Y: rowY - 2, W: w, H: y - rowY, Action: ActOpen, Index: i})
	}
	ops, y = finish(ops, y, w)
	return ops, y, hits
}

func videoModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Worth Watching", "View all →", w, tabOf("media"))
	ip := 14.0
	if len(b.TopVideos) == 0 {
		yb, h, hb := youtubeButton(m, b, ip, y, w-2*ip)
		ops = append(ops, yb...)
		hits = append(hits, hb...)
		ops, y = finish(ops, y+h+14, w)
		return ops, y, hits
	}
	v := b.TopVideos[0]
	base := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
	tw := w - 2*ip
	th := tw * 9 / 16
	if th > 150 {
		th = 150
		tw = th * 16 / 9
	}
	if st.img(v.Image) {
		ops = append(ops, Op{Kind: OpImage, X: ip, Y: y, W: tw, H: th, Radius: 8, Text: v.Image})
		ops = append(ops, playBadge(ip+tw/2, y+th/2)...)
		y += th + 8
	}
	bold := Font{Size: FontSmall.Size + 1, Line: FontSmall.Line + 2, Weight: 600}
	for _, ln := range Wrap(m, v.Title, bold, w-2*ip, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: bold, Color: T.Text})
		y += lineH(bold)
	}
	for _, ln := range Wrap(m, v.Source+" · "+views(v.Views)+" · "+briefing.Ago(v.Published, now), FontSmall, w-2*ip, 1) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	hits = append(hits, Hit{X: 0, Y: 40, W: w, H: y - 40, Action: ActOpen, Index: base})
	if yb, h, hb := youtubeButton(m, b, ip, y+8, w-2*ip); h > 0 {
		ops = append(ops, yb...)
		hits = append(hits, hb...)
		y += h + 8
	}
	ops, y = finish(ops, y+8, w)
	return ops, y, hits
}

func rewardsList(b briefing.Briefing) []int {
	var out []int
	for i, s := range b.Stories {
		if s.Section == intel.Events {
			out = append(out, i)
		}
	}
	return out
}

func rewardsModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Don't Miss Out", "View all →", w, tabOf("rewards"))
	ip := 14.0
	for k, i := range rewardsList(b) {
		if k == 3 {
			break
		}
		s := b.Stories[i]
		rowY := y
		bold := Font{Size: FontSmall.Size + 1, Line: FontSmall.Line + 2, Weight: 600}
		for _, ln := range Wrap(m, s.Title, bold, w-2*ip, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: bold, Color: T.Text})
			y += lineH(bold)
		}
		when := "End date not stated"
		col := T.Text2
		if e := s.EndsIn(now); e != "" {
			when, col = e, T.Warning
		}
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: when + " · " + s.Source, Font: FontSmall, Color: col})
		y += lineH(FontSmall) + 8
		hits = append(hits, Hit{X: 0, Y: rowY - 2, W: w, H: y - rowY, Action: ActOpen, Index: i})
	}
	ops, y = finish(ops, y, w)
	return ops, y, hits
}

func opportunitiesModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Opportunity Radar", "", w, 0)
	ip := 14.0
	for k, o := range b.Opportunities {
		if k == 3 {
			break
		}
		rowY := y
		vw := m.Width(o.Kind, FontBadge) + 12
		ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y + 1, W: vw, H: 18, Radius: 9, Fill: Mix(T.Success, T.CardBg, 0.2)},
			Op{Kind: OpText, X: ip + 6, Y: y + 2, Text: o.Kind, Font: FontBadge, Color: T.Success})
		for _, ln := range Wrap(m, o.Text, FontSmall, w-2*ip-vw-8, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip + vw + 8, Y: y, Text: ln, Font: FontSmall, Color: T.Text})
			y += lineH(FontSmall)
		}
		ops = append(ops, Op{Kind: OpText, X: ip + vw + 8, Y: y, Text: o.Source, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 8
		if o.Index >= -1 {
			hits = append(hits, Hit{X: 0, Y: rowY - 2, W: w, H: y - rowY, Action: ActOpen, Index: o.Index})
		}
	}
	ops, y = finish(ops, y, w)
	return ops, y, hits
}

var _ = fmt.Sprintf
var _ = sources.CatPatch

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
