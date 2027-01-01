package layout

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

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
	videosShown := false

	// ---- Header (§15): menu, wordmark, descriptor, settings, close ----
	y := headerBar(&L, b, st, m, width)
	y = gameHeader(&L, b, st, m, width, pad, y+4, 0, now)
	headerH := y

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
		// The latest update on top of every game, caught up or not
		// (founder, 2026-12-16; QA v0.93.8: Diablo III had none).
		if b.State != briefing.StateNoSource {
			if pops, ph, phits := latestPatchTop(m, b, inner, now); ph > 0 {
				add(pops, pad, cy)
				for _, x := range phits {
					addHit(x, pad, cy)
				}
				cy += ph + 12
			}
		}
		// Coming up still shows with nothing new: an announcement from
		// before the time away (Diablo III's Season 41, B93).
		if ups := briefing.ComingUp(b, now); len(ups) > 0 {
			ops, ch, hits := comingUpCard(m, ups, inner, now)
			add(ops, pad, cy)
			for _, x := range hits {
				addHit(x, pad, cy)
			}
			cy += ch + 12
		}
		if b.State == briefing.StateNoSource {
			// E4 (v0.71 P0.3): "Here's what we've got:" — the game's Toolkit,
			// with its "Suggest a resource" button, right here.
			ops, th, hits := toolkitTab(m, b, st, inner, now)
			add(ops, pad, cy)
			for _, h := range hits {
				addHit(h, pad, cy)
			}
			cy += th + 10
		}
	} else {
		// Intelligence 2.0 Phase 1: one plan for the top; each story once.

		plan := briefing.Compose(b, now)
		depth := depthOf(st)
		// Founder 2026-12-07: the very first thing is "While you were AFK".
		{
			ops, h := awayHeader(m, b, inner, now)
			add(ops, pad, cy)
			cy += h + 10
			if tops, th, thits := titleBar(m, b, inner); th > 0 {
				add(tops, pad, cy)
				for _, x := range thits {
					addHit(x, pad, cy)
				}
				cy += th + 12
			}
			// The latest update's changes come first on every game, even
			// when it's older than the last session (founder, 2026-12-16).
			if pops, ph, phits := latestPatchTop(m, b, inner, now); ph > 0 {
				add(pops, pad, cy)
				for _, x := range phits {
					addHit(x, pad, cy)
				}
				cy += ph + 12
				plan.CatchUp = withoutPatch(b, plan.CatchUp)
				if plan.Used == nil {
					plan.Used = map[int]bool{}
				}
				tp := b.TopPatch()
				for i, s := range b.Stories {
					if tp != nil && (s.ID == tp.ID || s.URL == tp.URL) {
						plan.Used[i] = true // said once
					}
				}
				plan.Used[briefing.PatchIndex] = true
			}
			if fops, fh, fhits := freshStrip(m, b, st, inner); fh > 0 {
				add(fops, pad, cy)
				for _, x := range fhits {
					addHit(x, pad, cy)
				}
				cy += fh + 12
			}
			// Catch Up filters (navigation handoff): All, Since Last
			// Played, Important. Same cached data; no fetch.
			fst := st
			fst.Tab = 0
			cops, chits, ch := chipBar(m, TabFilters(b, fst), depthOf(st), inner)
			add(cops, pad, cy)
			for _, x := range chits {
				addHit(x, pad, cy)
			}
			if ch > 0 {
				cy += ch + 14
			}
		}
		place1 := func(ops []Op, h float64, hits []Hit) {
			add(ops, pad, cy)
			for _, x := range hits {
				addHit(x, pad, cy)
			}
			cy += h + 12
		}
		// Coming up (D29): announced and dated, right under "Back from
		// AFK". A story shown here isn't a catch-up row too (once per screen).
		if ups := briefing.ComingUp(b, now); len(ups) > 0 {
			place1(comingUpCard(m, ups, inner, now))
			up := map[int]bool{}
			for _, u := range ups {
				up[u.Index] = true
				if plan.Used == nil {
					plan.Used = map[int]bool{}
				}
				plan.Used[u.Index] = true
			}
			rows := plan.CatchUp[:0:0]
			for _, r := range plan.CatchUp {
				if !up[r.Index] {
					rows = append(rows, r)
				}
			}
			plan.CatchUp = rows
		}
		if plan.Alert != nil {
			place1(alertCard(m, *plan.Alert, st, inner))
		}
		if inner >= WideCatchUp {
			// Wide (founder's mockup, 2026-12-11): a stat strip, then Top
			// updates and Worth watching side by side.
			sops, sh := statStrip(m, b, plan, inner, now)
			add(sops, pad, cy)
			cy += sh + 14
			leftW := math.Round(inner * 0.6)
			if !videosOnDiscover {
				leftW = inner
			}
			rightW := inner - leftW - 14
			lh, rh := 0.0, 0.0
			if len(afkRows(b, plan.CatchUp)) > 0 {
				ops, h, hits := catchUpCard(m, b, afkRows(b, append(append([]briefing.CatchRow(nil), plan.CatchUp...), topRows(b, &plan)...)), st, leftW)
				add(ops, pad, cy)
				for _, x := range hits {
					addHit(x, pad, cy)
				}
				lh = h
			} else {
				quiet := noGameplayNews(b, plan, now)
				if ln := quietLine(b, plan, now); quiet && ln != "" {
					ops, h := noChangeNote(m, ln, leftW)
					add(ops, pad, cy)
					lh = h + 10
				}
				if top := topRows(b, &plan); len(top) > 0 {
					ops, h, hits := catchUpCard(m, b, top, st, leftW)
					add(ops, pad, cy+lh)
					for _, x := range hits {
						addHit(x, pad, cy+lh)
					}
					lh += h
				} else if !quiet && len(b.Stories) > 0 {
					ops, h := noChangeNote(m, NothingSinceLine, leftW)
					add(ops, pad, cy)
					lh = h + 10
				}
			}
			if rows := watchRows(b, "top", now, favSet(st)); videosOnDiscover && len(rows) > 0 {
				total := len(rows)
				if len(rows) > 3 {
					rows = rows[:3]
				}
				videosShown = true
				ops, h, hits := videoSection(m, b, st, rightW, now, "Worth watching", "top", rows, total, favSet(st))
				add(ops, pad+leftW+14, cy)
				for _, x := range hits {
					addHit(x, pad+leftW+14, cy)
				}
				rh = h
			}
			if lh > 0 || rh > 0 {
				cy += math.Max(lh, rh) + 12
			}
		} else if len(afkRows(b, plan.CatchUp)) > 0 {
			// Gameplay rows first, then up to three in all (RB-1: the top 3).
			place1(catchUpCard(m, b, afkRows(b, append(append([]briefing.CatchRow(nil), plan.CatchUp...), topRows(b, &plan)...)), st, inner))
		} else {
			quiet := noGameplayNews(b, plan, now)
			if ln := quietLine(b, plan, now); quiet && ln != "" {
				ops, h := noChangeNote(m, ln, inner)
				place1(ops, h, nil)
			}
			// Nothing gameplay is new: "While you were AFK" still leads with
			// the top 3 (news, events, content; founder, 2026-12-15).
			if top := topRows(b, &plan); len(top) > 0 {
				place1(catchUpCard(m, b, top, st, inner))
			} else if !quiet && len(b.Stories) > 0 {
				// Nothing qualifies: said in one line (QA v0.93.5 B113).
				ops, h := noChangeNote(m, NothingSinceLine, inner)
				place1(ops, h, nil)
			}
		}
		// The game's own primary intelligence (ADR-0021), right after what
		// changed: what this game's players check before they play.
		intelShown := false
		if depth != DepthQuick {
			skip := map[int]bool{}
			for i := range plan.Used {
				skip[i] = true
			}
			if ops, h, hits := intelModule(m, b, st, skip, inner, now); h > 0 {
				place1(ops, h, hits)
				intelShown = true
				// Rows on screen aren't repeated below (each story once).
				if ts := b.IntelTopics(skip, b.IntelPrefs.Mode, now); len(ts) > 0 {
					if len(ts) > 6 {
						ts = ts[:6]
					}
					shown, rowsMax := intelShownTopics(b, ts)
					for _, ti := range shown {
						for k, r := range ts[ti].Rows {
							if k < rowsMax && r.Story != nil && !r.Established {
								plan.Used[r.Index] = true
							}
						}
					}
				}
			}
		}
		if len(plan.NextMove) > 0 {
			place1(nextMoveCard(m, plan.NextMove, st, inner, now))
		}
		ex := map[int]bool{}
		for i := range st.Exclude {
			ex[i] = true
		}
		if depth == DepthNew {
			for i, s := range b.Stories {
				if s.Earlier || s.Older {
					ex[i] = true
				}
			}
		}
		for i := range plan.Used {
			ex[i] = true
		}
		st.Exclude = ex
		if depth != DepthQuick {
			// What's Meta: top picks with real builds (Meta V2 §03).
			if mb := briefing.MetaFor(b); hasActionablePicks(mb) && !(intelShown && intelHasPicks(b, now)) {
				ops, h, hits := topPicksModule(m, b, mb, st, inner, now)
				place1(ops, h+4, hits)
			}
			// Specialised modules, minus anything already shown above.
			fb := b
			fb.Warnings = nil
			for _, wn := range b.Warnings {
				if !plan.Has(wn.Index) {
					fb.Warnings = append(fb.Warnings, wn)
				}
			}
			mods := pickModules(fb, st)
			if len(b.TopVideos) > 0 || b.YouTubeTrending != "" {
				videosShown = true // pickModules includes Worth Watching then
			}
			if wide && len(mods) > 1 {
				gap := 12.0
				cw := (inner - gap) / 2
				colX := [2]float64{pad, pad + cw + gap}
				colY := [2]float64{cy, cy}
				for _, md := range mods {
					k := 0
					if colY[1] < colY[0] {
						k = 1
					}
					ops, h, hits := md(m, fb, st, cw, now)
					add(ops, colX[k], colY[k])
					for _, x := range hits {
						addHit(x, colX[k], colY[k])
					}
					colY[k] += h + gap
				}
				cy = colY[0]
				if colY[1] > cy {
					cy = colY[1]
				}
				cy += 2
			} else {
				for _, md := range mods {
					place1(md(m, fb, st, inner, now))
				}
			}
		}
	}
	// Older or quiet games (little new): the existing evergreen library —
	// established guides, builds, settings, mods — on the Overview, each
	// dated "Older · date" and never counted as new.
	if lib := append(append([]briefing.Story{}, b.Library[intel.Meta]...), b.Library[intel.Guides]...); b.NewsCount() < 3 && len(ownTitles(lib)) > 0 && depthOf(st) != DepthNew {
		hd := "Still useful for " + briefing.ShortName(b.GameName)
		add([]Op{{Kind: OpText, X: 0, Y: 4, Text: hd, Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text},
			{Kind: OpText, X: 0, Y: 30, Text: "Established guides and builds. Older material, not new: check the date on each.", Font: FontSmall, Color: T.Text2}}, pad, cy)
		cy += 56
		shown := 0
		for k, s := range lib {
			if shown == 4 {
				break
			}
			if s.OtherTitle {
				continue
			}
			shown++
			idx := len(b.Stories) + k
			if k >= len(b.Library[intel.Meta]) {
				idx = len(b.Stories) + len(b.Library[intel.Meta]) + (k - len(b.Library[intel.Meta]))
			}
			ops, h, hits := card(m, s, idx, st, inner, now)
			add(ops, pad, cy)
			for _, x := range hits {
				addHit(x, pad, cy)
			}
			cy += h + 10
		}
		cy += 6
	}
	// Everything else, already open (founder: no need to click "Open
	// AFKed"): the full overview's sections follow the curated top.
	if wide && depthOf(st) != DepthQuick && (len(b.Stories) > 0 || b.LatestPatch != nil || len(b.TopVideos) > 0 || b.YouTubeTrending != "") {
		hd := "Everything else for " + briefing.ShortName(b.GameName)
		gst := st
		gst.Full, gst.SkipTop, gst.Tab, gst.Scroll = true, true, 0, 0
		gst.SkipVideos = videosShown || !videosOnDiscover
		// No duplicates: stories already in the curated top are left out below.
		gst.Exclude = map[int]bool{}
		for i := range st.Exclude {
			if i >= 0 {
				gst.Exclude[i] = true
			}
		}
		for _, h := range L.Hits {
			if h.InContent && (h.Action == ActOpen || h.Action == ActToggle) && h.Index >= 0 && h.Index < len(b.Stories) && h.URL == "" {
				gst.Exclude[h.Index] = true
			}
		}
		if b.Edge != nil {
			gst.Exclude[b.Edge.Index] = true
		}
		// Catch Up ends with a link, not the cards again (handoff §3.7;
		// tester audit 2026-12-12: the same cards repeated on Catch Up and
		// What's New). "N more in What's New ›".
		// Unread only, as every other count (tester P1, 2026-12-13: "1 new
		// update" beside "9 more in What's New").
		more, rest := 0, 0
		counted := map[string]bool{}
		for i, sx := range b.Stories {
			if gst.Exclude[i] {
				counted[storyKey(sx)] = true // shown above already
			}
		}
		for i, sx := range b.Stories {
			if sx.Sponsored || gst.Exclude[i] {
				continue
			}
			rest++
			if k := storyKey(sx); isNewIntel(sx) && !b.IsViewed(sx) && !counted[k] {
				counted[k] = true // one per story, as the header counts
				more++
			}
		}
		wn := -1
		for _, td := range gameTabs(b) {
			if td.label == "What's New" {
				wn = td.id
			}
		}
		if wn >= 0 && rest > 0 {
			lbl := fmt.Sprintf("%d more in What's New ›", more)
			if more == 0 {
				lbl = "See What's New ›" // what's left there has been read
			}
			lw := m.Width(lbl, FontBodyB()) + 32
			add([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: lw, H: 40, Radius: 20, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.2), Border: T.Divider, HasBorder: true},
				{Kind: OpText, X: 16, Y: (40 - lineH(FontBodyB())) / 2, Text: lbl, Font: FontBodyB(), Color: T.Text}}, pad, cy)
			addHit(Hit{X: 0, Y: 0, W: lw, H: 40, Action: ActTab, Index: wn, Key: true, Tip: "Open What's New"}, pad, cy)
			cy += 56
		}
		g := Layout{}           // the cards themselves live in What's New
		if hasText(g.Content) { // never a heading over nothing (v0.71 P0.3)
			add([]Op{{Kind: OpText, X: 0, Y: 4, Text: hd, Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text},
				{Kind: OpLine, X: 0, Y: 36, W: inner, H: 1, Fill: T.Divider}}, pad, cy)
			cy += 48
		} else {
			g = Layout{}
		}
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
	// Narrow overlays (the default 400 px) have no "Everything else"
	// section: unread stories not shown above are one tap away, never
	// "That's everything new" over them (audit 2026-12-14 v0.81.1: HSR
	// said 5 new stories, showed 2 and called it everything).
	if !wide && depthOf(st) != DepthQuick { // Important view trims it, as on wide
		shown := map[string]bool{}
		for _, h := range L.Hits {
			if h.InContent && h.Index >= 0 && h.Index < len(b.Stories) {
				shown[storyKey(b.Stories[h.Index])] = true
			}
		}
		if b.Edge != nil && b.Edge.Index >= 0 && b.Edge.Index < len(b.Stories) {
			shown[storyKey(b.Stories[b.Edge.Index])] = true
		}
		more := 0
		for _, sx := range b.Stories {
			if k := storyKey(sx); !sx.Sponsored && isNewIntel(sx) && !b.IsViewed(sx) && !shown[k] {
				shown[k] = true
				more++
			}
		}
		wn := -1
		for _, td := range gameTabs(b) {
			if td.label == "What's New" {
				wn = td.id
			}
		}
		if wn >= 0 && more > 0 {
			lbl := fmt.Sprintf("%d more in What's New ›", more)
			lw := m.Width(lbl, FontBodyB()) + 32
			add([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: lw, H: 40, Radius: 20, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.2), Border: T.Divider, HasBorder: true},
				{Kind: OpText, X: 16, Y: (40 - lineH(FontBodyB())) / 2, Text: lbl, Font: FontBodyB(), Color: T.Text}}, pad, cy)
			addHit(Hit{X: 0, Y: 0, W: lw, H: 40, Action: ActTab, Index: wn, Key: true, Tip: "Open What's New"}, pad, cy)
			cy += 56
			st.MoreLinked = true
		}
	}
	// What's New on Discover (D29): a game without a tab for it gets its
	// patches and developer posts here, after everything above.
	if depthOf(st) != DepthQuick && !hasUpdatesTab(b) {
		shown := map[int]bool{}
		for _, h := range L.Hits {
			if h.InContent && (h.Action == ActOpen || h.Action == ActToggle) && h.URL == "" && h.Index < len(b.Stories) {
				shown[h.Index] = true
			}
		}
		if b.Edge != nil {
			shown[b.Edge.Index] = true
		}
		if b.LatestPatch != nil {
			shown[briefing.PatchIndex] = true // the first block already
		}
		if fo, fh, fhits := discoverFold(m, b, st, shown, inner, now); fh > 0 {
			cy += 6
			add(fo, pad, cy)
			for _, h := range fhits {
				addHit(h, pad, cy)
			}
			cy += fh + 2
		}
		// Unread stories still not on this screen live in the other tabs:
		// never "That's everything new" over them.
		on := map[string]bool{}
		for _, h := range L.Hits {
			if h.InContent && h.Index >= 0 && h.Index < len(b.Stories) {
				on[storyKey(b.Stories[h.Index])] = true
			}
		}
		if b.Edge != nil && b.Edge.Index >= 0 && b.Edge.Index < len(b.Stories) {
			on[storyKey(b.Stories[b.Edge.Index])] = true
		}
		for _, sx := range b.Stories {
			if !sx.Sponsored && isNewIntel(sx) && !b.IsViewed(sx) && !on[storyKey(sx)] {
				st.MoreLinked = true
			}
		}
	}
	// The end of the briefing: caught up, then share (founder handoff,
	// 2026-12-11).
	if eo, eh, eh2 := shareEnd(m, b, st, inner); eh > 0 {
		add(eo, pad, cy)
		for _, h := range eh2 {
			addHit(h, pad, cy)
		}
		cy += eh
	}
	L.Content = C
	L.ContentH = cy + 4

	F, fh, btn, rbtn := gameFooter(b, st, m, width, pad, now)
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
	btn.Y += footY
	L.Hits = append(L.Hits, btn)
	if rbtn.Action == ActRefresh {
		rbtn.Y += footY
		L.Hits = append(L.Hits, rbtn)
	}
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
		for _, ln := range Wrap(m, e.What, FontBody, w-2*ip, factLines(e.What)) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text})
			y += lineH(FontBody)
		}
		y += 2
	}
	// No "Why it matters" line (founder, 2026-12-07): the finding speaks
	// for itself; sized changes show as stats below.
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
	// Read inside AFKed (In-App Content Mandate); the reader holds what to
	// do and the link to the original.
	act := "Read more →"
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
		if ok && len(mods) < 4 { // masonry: a 4th card fills the shorter column
			mods = append(mods, md)
		}
	}
	lo := featuredLoadout(b)
	// Meta V2: when Top picks show the builds, no separate Featured Loadout.
	addIf(lo >= 0 && (b.Edge == nil || b.Edge.Index != lo) && !hasActionablePicks(briefing.MetaFor(b)), func(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
		return loadoutModule(m, b, lo, st, w)
	})
	addIf(len(b.Warnings) > 0, warningsModule)
	// Community (links only) lives in its own tab, not the Overview
	// (founder, 2026-12-07: "takes up too much room and is just links").
	addIf(videosOnDiscover && (len(b.TopVideos) > 0 || b.YouTubeTrending != ""), videoModule)
	addIf(len(rewardsShown(b, st)) > 0, rewardsModule)
	// Opportunity Radar is now Your Next Move (Intelligence 2.0).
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
	title := "Featured Build"
	if b.BuildWord() == "loadouts" {
		title = "Featured Loadout"
	}
	ops, y, hits := moduleFrame(m, title, "Open →", w, 0)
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

// redditLinksModule: "On Reddit" with the most useful game-specific links
// (link-out only, Founder Cost Mandate §9).
func redditLinksModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Community", "All links →", w, tabOf("reddit"))
	ip := 14.0
	n := 0
	var picks []briefing.Link
	for i, l := range b.Communities {
		if i < 2 {
			picks = append(picks, l)
		}
	}
	for _, l := range b.RedditLinks {
		picks = append(picks, l)
	}
	for _, l := range picks {
		if l.Group == "Discord" {
			lbl := "Discord: " + l.Label + "  →"
			for _, ln := range Wrap(m, lbl, FontSmallB, w-2*ip, 1) {
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmallB, Color: T.AccentSoft})
			}
			hits = append(hits, Hit{X: 0, Y: y - 4, W: w, H: lineH(FontSmallB) + 10, Action: ActOpen, Index: -4, URL: l.URL})
			y += lineH(FontSmallB) + 10
			continue
		}
		if !(strings.Contains(l.Label, "Top today") || l.Label == "Meta & builds" || l.Label == "Tips & discoveries" || l.Label == "Bugs & known issues") {
			continue
		}
		lbl := l.Label + "  →"
		for _, ln := range Wrap(m, lbl, FontSmallB, w-2*ip, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmallB, Color: T.AccentSoft})
		}
		hits = append(hits, Hit{X: 0, Y: y - 4, W: w, H: lineH(FontSmallB) + 10, Action: ActOpen, Index: -4, URL: l.URL})
		y += lineH(FontSmallB) + 10
		n++
	}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "Opens in your browser", Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 4
	_ = n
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
	var keys []string
	for i, s := range b.Stories {
		if s.Section != intel.Events || intel.IsOver(s.Title) { // what's over can't be missed
			continue
		}
		if !briefing.TimeBound(s, rewardsNow(b)) {
			continue // a trailer, or no end date: it's in Events, not Don't Miss Out (v0.92 QA: Valorant's trailer)
		}
		// One row per event: "X Event" and "X Event Trailer" are the same
		// thing (founder, 2026-12-10: no redundancy).
		k := eventKey(s.Title)
		dup := false
		for _, o := range keys {
			if k == o || (len(k) >= 10 && len(o) >= 10 && (strings.HasPrefix(k, o) || strings.HasPrefix(o, k))) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		keys = append(keys, k)
		out = append(out, i)
	}
	return out
}

// eventKey normalises an event title for duplicate detection: lower case,
// letters and digits only, without trailer/announcement words.
func eventKey(t string) string {
	var b strings.Builder
	for _, w := range strings.Fields(strings.ToLower(t)) {
		w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		switch w {
		case "", "trailer", "official", "announcement", "announced", "reveal", "revealed", "now", "live", "is", "the", "event", "gameplay", "teaser":
			continue
		}
		for _, r := range w {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
		b.WriteByte(' ')
	}
	return strings.TrimSpace(b.String())
}

func rewardsModule(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ops, y, hits := moduleFrame(m, "Don't Miss Out", "View all →", w, tabOf("rewards"))
	ip := 14.0
	for k, i := range rewardsShown(b, st) {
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

// awayHeader: "Back from AFK: N days", with what changed since the player
// last played, in one line (Meta V2 §01: understand it in seconds). Never
// claims "nothing changed" without a successful check.
func awayHeader(m Measurer, b briefing.Briefing, w float64, now time.Time) ([]Op, float64) {
	T := Theme
	title := Font{Size: 22, Line: 28, Weight: 700}
	// D29 (founder, 2026-12-15): how long the player was away leads.
	ops := []Op{{Kind: OpText, X: 2, Y: 0, Text: line1(m, awayTitle(b, now), title, w-4), Font: title, Color: T.Text}}
	var parts []string
	// One count everywhere (tester P1, 2026-12-13: "N new stories", "N new
	// updates" and the tab badge disagreed in 10 of 16 games): the header's
	// unread list, the new patch included.
	if n, _ := unreadSummary(b); n > 0 {
		parts = append(parts, count(n, "new update", "new updates"))
	}
	// The count is Coming up's live rows, so the two always agree (QA
	// v0.94.7-RC2: Roblox and Tarkov said "1 event running" over no Coming
	// up row).
	ev := 0
	for _, u := range briefing.ComingUp(b, now) {
		if strings.HasPrefix(u.When(now), "Live") {
			ev++
		}
	}
	if ev > 0 {
		parts = append(parts, count(ev, "event running", "events running"))
	}
	if mb := briefing.MetaFor(b); len(mb.Picks) > 0 {
		parts = append(parts, "fresh meta picks")
	}
	line := ""
	stale := b.State == briefing.StateCached // the check failed; this is saved
	switch {
	case len(parts) > 0:
		line = strings.Join(parts, " · ")
		line = strings.ToUpper(line[:1]) + line[1:]
	case stale:
		line = "Here's where the game stood when AFKed last checked."
	case (b.State == briefing.StateLoading || b.State == briefing.StateRefreshing) && len(b.Stories) > 0:
		// One state (B23, v0.90: GTA and Hearthstone kept "Checking what
		// changed…" above stories already shown).
		line = "Here's what AFKed has. Checking for anything newer…"
	case b.State == briefing.StateLoading || b.State == briefing.StateRefreshing:
		line = "Checking what changed…"
	case b.NoteKind == "new" && b.Note != "":
		// A refresh just brought stories: never "All caught up" beside
		// "5 new since you last looked" (tester audit 2026-12-12).
		line = strings.ToUpper(b.Note[:1]) + b.Note[1:] + "."
	case b.Recap && b.Archive && b.Subtitle != "":
		line = b.Subtitle // "All caught up. Nothing new lately, so here's the latest from the archive."
	case b.Recap:
		line = "All caught up since your last session. Here's where the game stands right now."
	case b.State == briefing.StateUnavailable:
		// Audit 2026-12-14 P1-6: a failed check says so, never "checking".
		line = "Couldn't reach this game's sources just now. AFKed tries again next launch."
	case b.State == briefing.StateNoSource:
		line = "AFKed has no news source for this game yet."
	case !b.CachedAt.IsZero():
		// v0.71 P0.3: said once, only after a successful check.
		line = "All caught up since your last session. Time to play."
	case len(b.Stories) > 0:
		line = "Here's where the game stands."
	default:
		line = "Checking what changed…"
	}
	y := lineH(title) + 2
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: line1(m, "Everything worth knowing before you play.", FontSmall, w-4), Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 8
	// Where the game stands, when that's what matters most (live service
	// ended…): curated, in AFKed's words, credited to the developer.
	if st := b.GameStatus; st != nil && st.Text != "" {
		msg := st.Text + " (" + st.Source + ")"
		for _, ln := range Wrap(m, msg, FontSmallB, w-4, 3) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmallB, Color: T.Warning})
			y += lineH(FontSmallB)
		}
		y += 6
	}
	// Your session brief: what's new, and how long catching up takes.
	// Only with more than three real rows, and never beside "All caught up"
	// (content audit 2026-12-14 §7: "All caught up … You're 1 minute away").
	// Never beside "Checking what changed…" (PQ-04, 2026-12-14: GTA showed
	// "Checking what changed.... You're 1 minute away").
	if n := b.NewsCount(); n > 3 && !b.CaughtUp && !strings.HasPrefix(line, "Checking") && !strings.HasPrefix(line, "All caught up") {
		// The same figure as the header's "N min read" (audit 2026-12-14
		// P2: "3 min read" above "4 minutes away").
		_, mins := unreadSummary(b)
		if mins < 1 {
			mins = 1
		}
		line += fmt.Sprintf(". You're %s away from being caught up.", count(mins, "minute", "minutes"))
	}
	for _, ln := range Wrap(m, line, FontBody, w-4, 3) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text})
		y += lineH(FontBody)
	}
	if stale {
		// The one E7 banner over a saved briefing (v0.71 P0.3).
		y += 4
		msg := fmt.Sprintf(briefing.SubtitleStale, briefing.Ago(b.CachedAt, now))
		for _, ln := range Wrap(m, msg, FontSmallB, w-4, 2) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmallB, Color: T.Warning})
			y += lineH(FontSmallB)
		}
	}
	return ops, y
}

// rewardsShown: Don't Miss Out without events already shown above.
func rewardsShown(b briefing.Briefing, st UIState) []int {
	var out []int
	for _, i := range rewardsList(b) {
		if !st.Exclude[i] {
			out = append(out, i)
		}
	}
	return out
}

// freshStrip: "New while minimized", the stories that arrived while AFKed
// sat minimized, at the top until opened or dismissed (founder,
// 2026-12-11: "it'll kinda show it at the top until you click it").
func freshStrip(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	if len(st.Fresh) == 0 {
		return nil, 0, nil
	}
	T := Theme
	var ops []Op
	var hits []Hit
	ip := 14.0
	y := ip
	ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: 0, Radius: T.CardRadius, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.16), Border: TokBrandAfkPurple, HasBorder: true})
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: fmt.Sprintf("New while minimized · %d", len(st.Fresh)), Font: FontSmallB, Color: T.AccentSoft})
	ops = append(ops, closeIcon(w-ip-6, y+lineH(FontSmallB)/2, T.Text2)...)
	hits = append(hits, Hit{X: w - ip - 24, Y: y - 8, W: 36, H: 36, Action: ActDismissFresh, Key: true, Tip: "Dismiss"})
	y += lineH(FontSmallB) + 6
	shown := 0
	for _, i := range st.Fresh {
		s, ok := b.StoryAt(i)
		if !ok {
			continue
		}
		if shown == 3 {
			break
		}
		shown++
		col := T.Text
		if st.Hover.Action == ActOpen && st.Hover.Index == i {
			col = T.AccentSoft
		}
		ln := line1(m, "• "+s.Line(), FontBody, w-2*ip)
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: col})
		hits = append(hits, Hit{X: ip - 4, Y: y - 2, W: w - 2*ip - 30, H: lineH(FontBody) + 4, Action: ActOpen, Index: i, Key: true, Tip: "Open"})
		y += lineH(FontBody) + 2
	}
	if more := len(st.Fresh) - shown; more > 0 {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 2, Text: fmt.Sprintf("+%d more below", more), Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 4
	}
	h := y + ip - 2
	ops[0].H = h
	return ops, h, hits
}

// FreshSince: indexes of stories not among those known when minimized
// (nil when nothing was remembered).
func FreshSince(b briefing.Briefing, known map[string]bool) []int {
	if known == nil {
		return nil
	}
	var out []int
	for i, s := range b.Stories {
		if !known[s.URL+"|"+s.Title] {
			out = append(out, i)
		}
	}
	return out
}

// WideCatchUp: from this content width Catch Up uses the wide layout.
const WideCatchUp = 1000.0

// statStrip: four tiles with real counts (key updates, next moves, live
// events, minutes to read).
func statStrip(m Measurer, b briefing.Briefing, plan briefing.Plan, w float64, now time.Time) ([]Op, float64) {
	T := Theme
	events := 0
	for _, s := range b.Stories {
		if s.Category == sources.CatEvent && (s.Ends.IsZero() || s.Ends.After(now)) {
			events++
		}
	}
	_, mins := unreadSummary(b)
	tiles := []struct {
		n   int
		lbl string
	}{{len(plan.CatchUp), "Key updates"}, {len(plan.NextMove), "Next moves"}, {events, "Events"}, {mins, "Min read"}}
	gap := 12.0
	tw := (w - 3*gap) / 4
	th := 78.0
	big := Font{Size: 28, Line: 34, Weight: 700}
	var ops []Op
	for k, t := range tiles {
		x := float64(k) * (tw + gap)
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: 0, W: tw, H: th, Radius: T.CardRadius, Fill: T.CardBg},
			Op{Kind: OpText, X: x + 18, Y: 12, Text: fmt.Sprint(t.n), Font: big, Color: T.Text},
			Op{Kind: OpText, X: x + 18, Y: 12 + lineH(big), Text: t.lbl, Font: FontSmallB, Color: T.Text2})
	}
	return ops, th
}

// hasText: the ops draw some text.
func hasText(ops []Op) bool {
	for _, op := range ops {
		if op.Kind == OpText && strings.TrimSpace(op.Text) != "" {
			return true
		}
	}
	return false
}

// rewardsNow: the briefing's own "now" (when its data was fetched), so a
// replayed or cached briefing judges end dates against its time.
func rewardsNow(b briefing.Briefing) time.Time {
	if !b.CachedAt.IsZero() {
		return b.CachedAt
	}
	return time.Now()
}

// topRows: the fallback top 3, marked as shown so nothing below repeats them.
func topRows(b briefing.Briefing, plan *briefing.Plan) []briefing.CatchRow {
	// The fallback top 3 is "While you were AFK" too: no video in it (QA
	// v0.94.3, TFT's "Patch 19.2 Rundown" still listed, 3 builds: only
	// the catch-up rows were filtered, not this fallback).
	top := noVideoRows(b, briefing.TopRows(b, *plan))
	if len(top) > 0 && plan.Used == nil {
		plan.Used = map[int]bool{}
	}
	for _, r := range top {
		plan.Used[r.Index] = true
	}
	return top
}

// afkRows: the rows since the last session; with none, a quiet game's
// archive rows stay, under "From the archive" (catchUpCard), never as
// "While you were AFK" (QA v0.93.5 B114).
func afkRows(b briefing.Briefing, rows []briefing.CatchRow) []briefing.CatchRow {
	rows = noVideoRows(b, rows)
	if fresh := briefing.SinceAway(b, rows); len(fresh) > 0 || !b.Archive {
		return fresh
	}
	return rows
}

// ownTitles: without another title's posts (the player chose titles; those
// stay for Patch Notes and the menu, D27; QA v0.94.3).
func ownTitles(ss []briefing.Story) []briefing.Story {
	out := ss[:0:0]
	for _, s := range ss {
		if !s.OtherTitle {
			out = append(out, s)
		}
	}
	return out
}

// videosOnDiscover: Discover shows no video cards; videos live behind the
// Watch button (founder, QA v0.94.4, 2026-12-17: "Remove the Worth Watching
// video card from Discover on every game", overriding D28 for this card).
const videosOnDiscover = false

// noVideoRows: no video and no developer-platform post in the AFK rows
// (B138, B127): a row opens an article, never YouTube.
func noVideoRows(b briefing.Briefing, rows []briefing.CatchRow) []briefing.CatchRow {
	kept := rows[:0:0]
	for _, r := range rows {
		dev := r.Index >= 0 && r.Index < len(b.Stories) && devAnnouncementVideo(b.Stories[r.Index])
		if r.Kind == "video" && !dev {
			continue
		}
		if r.Index >= 0 && r.Index < len(b.Stories) && ((isVideoStory(b.Stories[r.Index]) && !dev) || briefing.Junk(b.Stories[r.Index])) {
			continue
		}
		kept = append(kept, r)
	}
	return kept
}

// devAnnouncementVideo: the developer's own release or announcement video
// stays in "While you were AFK" (briefing.DevNewsVideo); Shorts never.
func devAnnouncementVideo(s briefing.Story) bool {
	return briefing.DevNewsVideo(s) && !IsShort(s)
}

// NothingSinceLine: nothing to catch up on since the last session (the
// stories are videos, guides or older).
const NothingSinceLine = "Nothing to catch up on since you last played."

// withoutPatch drops the catch-up rows about the latest patch: it's
// already the first block.
func withoutPatch(b briefing.Briefing, rows []briefing.CatchRow) []briefing.CatchRow {
	out := rows[:0:0]
	for _, r := range rows {
		if r.Index == briefing.PatchIndex {
			continue
		}
		if tp := b.TopPatch(); r.Index >= 0 && r.Index < len(b.Stories) && tp != nil && (b.Stories[r.Index].ID == tp.ID || b.Stories[r.Index].URL == tp.URL) {
			continue
		}
		// No video and no developer-platform post in the AFK rows, plan
		// rows included (QA v0.94.0 B138: TFT's "Patch" row opened the
		// Patch Rundown video; B127: Roblox's DevForum post sat under "No
		// patch feed").
		if r.Index >= 0 && r.Index < len(b.Stories) && (isVideoStory(b.Stories[r.Index]) || briefing.Junk(b.Stories[r.Index])) {
			continue
		}
		out = append(out, r)
	}
	return out
}
