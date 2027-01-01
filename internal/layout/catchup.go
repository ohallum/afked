package layout

import (
	"afked/internal/catalog"
	"regexp"
	"strings"
	"time"

	"afked/internal/briefing"
)

// Intelligence Engine 2.0, Phase 1: the top of the Overview from
// briefing.Compose. A critical alert (only when confirmed), the 30-second
// catch-up (top development first, larger), and Your Next Move. Rows expand
// in place: conclusion first, then details, what to do and the source.

// Depth: how much of the briefing shows. Same cached data at every depth;
// switching never fetches (Intelligence 2.0 §Discover).
const (
	DepthQuick  = "quick"
	DepthFull   = "full" // default ("" too)
	DepthNew    = "new"  // Catch Up › Since Last Played: only what's new
	DepthSweaty = "sweaty"
)

// Depths in control order, with their labels.
var Depths = []struct{ ID, Label, Tip string }{
	{DepthQuick, "Quick", "Quick: the 30-second catch-up and your next move"},
	{DepthFull, "Full", "Full: everything AFKed found, each story once"},
	{DepthSweaty, "Sweaty", "Sweaty: every detail opened"},
}

func depthOf(st UIState) string {
	switch st.Depth {
	case "", DepthSweaty: // Sweaty was retired 2026-12-10: All with rows closed
		return DepthFull
	}
	return st.Depth
}

// impactColor: green favourable, red unfavourable, amber urgent, purple
// confirmed (the design system's accent; no new colours), grey otherwise.
// Every chip also carries a text label.
func impactColor(i briefing.Impact) Color {
	T := Theme
	switch i {
	case briefing.ImpactFavorable:
		return T.Success
	case briefing.ImpactUnfavorable:
		return T.Danger
	case briefing.ImpactUrgent:
		return T.Warning
	case briefing.ImpactConfirmed:
		return T.AccentSoft
	}
	return T.Text2
}

// depthControl: Quick | Full | Sweaty, right-aligned ending at x+w.
func depthControl(m Measurer, st UIState, x, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	f := FontSmallB
	h := 28.0
	var widths []float64
	total := 4.0
	for _, d := range Depths {
		dw := m.Width(d.Label, f) + 22
		widths = append(widths, dw)
		total += dw
	}
	cx := x + w - total
	ops := []Op{{Kind: OpRoundRect, X: cx, Y: y, W: total, H: h, Radius: h / 2, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}
	var hits []Hit
	cur := depthOf(st)
	px := cx + 2
	for i, d := range Depths {
		sel := d.ID == cur
		col := T.Text2
		if sel {
			ops = append(ops, Op{Kind: OpRoundRect, X: px, Y: y + 2, W: widths[i], H: h - 4, Radius: (h - 4) / 2, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.45)})
			col = T.Text
		} else if st.Hover.Action == ActDepth && st.Hover.Index == i {
			col = T.Text
		}
		ops = append(ops, Op{Kind: OpText, X: px + 11, Y: y + (h-lineH(f))/2, Text: d.Label, Font: f, Color: col})
		hits = append(hits, Hit{X: px, Y: y, W: widths[i], H: h, Action: ActDepth, Index: i, Tip: d.Tip, Key: true})
		px += widths[i]
	}
	return ops, hits, total
}

// chip draws an impact label; returns its width.
func chip(ops *[]Op, m Measurer, label string, col Color, bg Color, x, y float64) float64 {
	cw := m.Width(label, FontBadge) + 14
	*ops = append(*ops, Op{Kind: OpRoundRect, X: x, Y: y, W: cw, H: 20, Radius: 10, Fill: Mix(col, bg, 0.18)},
		Op{Kind: OpText, X: x + 7, Y: y + 2, Text: label, Font: FontBadge, Color: col})
	return cw
}

// reDistilled: a catch-up row that sums up changes ("Buffed: …").
var reDistilled = regexp.MustCompile(`(^|\. )((Buffed|Nerfed|Easier|Harder|Retuned): |[▲▼] )`)

// alertCard: a confirmed outage, maintenance or major issue.
func alertCard(m Measurer, r briefing.CatchRow, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	ip := 14.0
	bg := Mix(T.Warning, T.CardBg, 0.08)
	f := FontHeadline
	lines := Wrap(m, r.Text, f, w-2*ip-90, 2)
	h := float64(len(lines))*lineH(f) + 2*ip
	if r.Source != "" {
		h += lineH(FontSmall) + 4
	}
	ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: h, Radius: 12, Fill: bg, Border: Mix(T.Warning, T.CardBg, 0.45), HasBorder: true},
		{Kind: OpRoundRect, X: 0, Y: 10, W: 4, H: h - 20, Radius: 2, Fill: T.Warning}}
	chip(&ops, m, r.Label, T.Warning, bg, ip+4, ip)
	y := ip
	for _, ln := range lines {
		ops = append(ops, Op{Kind: OpText, X: ip + 86, Y: y, Text: ln, Font: f, Color: T.Text})
		y += lineH(f)
	}
	if r.Source != "" {
		ops = append(ops, Op{Kind: OpText, X: ip + 86, Y: y + 4, Text: r.Source, Font: FontSmall, Color: T.Text2})
	}
	return ops, h, []Hit{{X: 0, Y: 0, W: w, H: h, Action: ActOpen, Index: r.Index, Key: true, Tip: "Read it in AFKed"}}
}

// catchUpCard: "While you were AFK", the top 3 (D29, 2026-12-15; was "The
// 30-second catch-up"). Row 1 is the top development
// (larger type: unequal stories don't get equal prominence).
func catchUpCard(m Measurer, b briefing.Briefing, rows []briefing.CatchRow, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	ip := 16.0
	var ops []Op
	var hits []Hit
	y := ip
	title := CatchUpTitle
	if archiveRows(b, rows) {
		title = ArchiveTitle // nothing since the last session: the archive, said so (QA B114)
	}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: title, Font: FontTitle, Color: T.Text})
	// Only pins that choose what's shown (a game's titles) get a control;
	// classes all show, as if all pinned (founder, 2026-12-13).
	if b.Intel == nil || b.Intel.Pins == nil || !b.Intel.Pins.Filter {
	} else if po, ph, pHits := pinControl(m, b, st, ip, y, w-2*ip); ph >= 0 {
		ops = append(ops, po...)
		hits = append(hits, pHits...)
		y += ph
	}
	y += lineH(FontTitle) + 10
	for k, r := range rows {
		if k > 0 {
			ops = append(ops, Op{Kind: OpLine, X: ip, Y: y, W: w - 2*ip, H: 1, Fill: T.Divider})
			y += 10
		}
		rowY := y
		// Sweaty opens every row; a tap still closes it.
		open := st.Expanded[r.Index] != (depthOf(st) == DepthSweaty)
		col := impactColor(r.Impact)
		cw := chip(&ops, m, r.Label, col, T.CardBg, ip, y)
		f := FontHeadline
		if k == 0 {
			f = Font{Size: 17, Line: 23, Weight: 700}
		}
		tx := ip
		tw := w - 2*ip - 24
		if k == 0 || w < 440 {
			y += 26 // label above, full width (the top development; narrow overlays)
		} else {
			tx = ip + cw + 10
			tw = w - tx - ip - 24
		}
		maxL := 2
		if open {
			maxL = 4
		}
		// A change summary is the point of the row: shown whole, buffs and
		// nerfs on lines of their own (founder, 2026-12-12: the catch-up
		// must carry the details the patch section has; two lines cut it).
		parts := []string{r.Text}
		if reDistilled.MatchString(r.Text) {
			// "Buffed: … · Nerfed: … · Easier: …": a line each.
			parts = strings.Split(r.Text, " · ")
			maxL = 3
			if open {
				maxL = 4
			}
		} else if strings.HasPrefix(r.Text, "▲ ") || strings.HasPrefix(r.Text, "▼ ") || strings.Contains(r.Text, " is live: ▲") || strings.Contains(r.Text, " is live: ▼") {
			// One change a line: each part carries its own arrow (QA
			// v0.94.5); older rows joined a side's changes with commas.
			parts = nil
			for _, p := range strings.Split(r.Text, " · ") {
				if len(parts) > 0 && !strings.HasPrefix(p, "▲ ") && !strings.HasPrefix(p, "▼ ") {
					parts[len(parts)-1] += " · " + p
					continue
				}
				parts = append(parts, p)
			}
			maxL = 8 // whole: the summary is the row's point
			if open {
				maxL = 10
			}
		}
		for _, part := range parts {
			for _, ln := range Wrap(m, part, f, tw, maxL) {
				ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: ln, Font: f, Color: T.Text})
				y += lineH(f)
			}
		}
		if k > 0 && w >= 440 && y < rowY+22 {
			y = rowY + 22
		}
		// The top development shows its "why" without a tap (ten seconds).
		if k == 0 && !open && r.Why != "" {
			wc := T.Text2
			switch {
			case strings.HasPrefix(r.Why, "Biggest buff"):
				wc = T.Success
			case strings.HasPrefix(r.Why, "Biggest nerf"):
				wc = T.Danger
			}
			for _, ln := range Wrap(m, r.Why, FontBody, tw, factLines(r.Why)) {
				ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 2, Text: ln, Font: FontBody, Color: wc})
				y += lineH(FontBody)
			}
			y += 2
		}
		// A headline alone isn't a catch-up (tester P1, 2026-12-13: CS2,
		// OW2, PUBG, OSRS, D4, PoE 2 and Warframe rows were bare headlines):
		// a closed row that isn't a summary carries its first key line.
		sayOnce(st, r.Text)
		if d := strings.TrimPrefix(strings.TrimPrefix(firstOr(r.Detail), "▲ "), "▼ "); !open && r.Why == "" && len(r.Detail) > 0 && !reDistilled.MatchString(r.Text) && !strings.HasPrefix(r.Text, "▲") && !strings.HasPrefix(r.Text, "▼") && sayOnce(st, d) {
			for _, ln := range Wrap(m, d, FontBody, tw, factLines(d)) {
				ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 2, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
			y += 2
		}
		// Chevron: expand / collapse.
		cx, cyc := w-ip-6, rowY+10
		if open {
			ops = append(ops, Op{Kind: OpStroke, Pts: []float64{cx - 4, cyc + 2, cx, cyc - 2, cx + 4, cyc + 2}, Color: T.Text2, W: 1.6})
		} else {
			ops = append(ops, Op{Kind: OpStroke, Pts: []float64{cx - 4, cyc - 2, cx, cyc + 2, cx + 4, cyc - 2}, Color: T.Text2, W: 1.6})
		}
		if open {
			y += 4
			var more []string
			if r.Why != "" {
				more = append(more, r.Why)
			}
			more = append(more, r.Detail...)
			for _, d := range more {
				if !sayOnce(st, d) {
					continue // said already on this screen (R6)
				}
				// A sized change carries its own ▲ / ▼, in colour.
				mark := ""
				if strings.HasPrefix(d, "▲ ") || strings.HasPrefix(d, "▼ ") {
					mark, d = d[:len("▲")], d[len("▲ "):]
				}
				ls := Wrap(m, d, FontBody, w-tx-ip-14, 3)
				if mark != "" {
					mk, mc := factMark(map[string]string{"▲": "buff", "▼": "nerf"}[mark])
					ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: mk, Font: FontSmall, Color: mc})
				} else {
					ops = append(ops, Op{Kind: OpRoundRect, X: tx + 1, Y: y + 8, W: 4, H: 4, Radius: 2, Fill: col})
				}
				for _, ln := range ls {
					ops = append(ops, Op{Kind: OpText, X: tx + 12, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
					y += lineH(FontBody)
				}
				y += 2
			}
			if r.Do != "" {
				for _, ln := range Wrap(m, "Do: "+r.Do, FontSmallB, w-tx-ip, 2) {
					ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 2, Text: ln, Font: FontSmallB, Color: T.Success})
					y += lineH(FontSmallB)
				}
				y += 4
			}
			lk := "Read it in AFKed →"
			switch {
			case r.Article && r.Source != "":
				lk = "Read on " + strings.SplitN(r.Source, " + ", 2)[0] + " →" // the outlet's own page
			case r.Index == briefing.PatchIndex:
				lk = "Full patch notes →"
			}
			if r.Source != "" {
				ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 4, Text: r.Source, Font: FontSmall, Color: T.Text2})
			}
			lw := m.Width(lk, FontSmallB)
			ops = append(ops, Op{Kind: OpText, X: w - ip - lw, Y: y + 4, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
			hits = append(hits, Hit{X: w - ip - lw - 6, Y: y, W: lw + 12, H: 24, Action: ActOpen, Index: r.Index, Key: true, Tip: lk})
			y += lineH(FontSmall) + 8
		} else if r.Source != "" {
			ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 2, Text: r.Source, Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall) + 6
		} else {
			y += 6
		}
		tip := "Show details"
		if open {
			tip = "Hide details"
		}
		hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY + 4, Action: ActToggle, Index: r.Index, Key: true, Tip: tip})
		y += 2
	}
	y += ip - 6
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y, hits
}

// nextMoveCard: "Your Next Move", ranked. A countdown only with a verified
// end date.
func nextMoveCard(m Measurer, moves []briefing.Action, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ip := 16.0
	var ops []Op
	var hits []Hit
	y := ip
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "Your Next Move", Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 10
	vw := 0.0
	for _, a := range moves {
		if x := m.Width(a.Verb, FontBadge) + 14; x > vw {
			vw = x
		}
	}
	for k, a := range moves {
		rowY := y
		hov := st.Hover.Action == ActOpen && st.Hover.Index == a.Index
		if hov {
			ops = append(ops, Op{Kind: OpRoundRect, X: 6, Y: y - 6, W: w - 12, H: 0, Radius: 8, Fill: T.CardHover}) // height set below
		}
		hovOp := len(ops) - 1
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 1, Text: string(rune('1' + k)), Font: FontSmallB, Color: T.Text3})
		chip(&ops, m, a.Verb, T.Success, T.CardBg, ip+16, y)
		tx := ip + 16 + vw + 10
		when := ""
		if !a.Ends.IsZero() && a.Ends.After(now) {
			when = strings.TrimSpace(briefing.Story{Ends: a.Ends}.EndsIn(now))
		}
		ww := 0.0
		narrow := w < 440
		if when != "" && !narrow {
			ww = m.Width(when, FontSmallB) + 12
		}
		for _, ln := range Wrap(m, a.Text, FontHeadline, w-tx-ip-ww, 2) {
			ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: ln, Font: FontHeadline, Color: T.Text})
			y += lineH(FontHeadline)
		}
		if when != "" && !narrow {
			ops = append(ops, Op{Kind: OpText, X: w - ip - ww + 12, Y: rowY + 1, Text: when, Font: FontSmallB, Color: T.Warning})
		}
		switch {
		case when != "" && narrow:
			ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 1, Text: when, Font: FontSmallB, Color: T.Warning})
			if a.Source != "" {
				ops = append(ops, Op{Kind: OpText, X: tx + m.Width(when, FontSmallB), Y: y + 1, Text: " · " + a.Source, Font: FontSmall, Color: T.Text3})
			}
			y += lineH(FontSmall) + 2
		case a.Source != "":
			ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 1, Text: a.Source, Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall) + 2
		}
		if hov {
			ops[hovOp].H = y - rowY + 10
		}
		hits = append(hits, Hit{X: 0, Y: rowY - 6, W: w, H: y - rowY + 10, Action: ActOpen, Index: a.Index, Key: true, Tip: "Read it in AFKed"})
		y += 12
	}
	y += ip - 12
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y, hits
}

// pinControl: "Pin classes" (or "Pinned: Mage, Priest") beside the
// catch-up's title; open, the game's values as chips that toggle. Pinned
// changes lead; nothing else is hidden. Returns extra height below the
// title (0 closed), or -1 when the game has nothing to pin.
func pinControl(m Measurer, b briefing.Briefing, st UIState, x, y, w float64) ([]Op, float64, []Hit) {
	if b.Intel == nil || b.Intel.Pins == nil || len(b.Intel.Pins.Values) == 0 || b.Intel.Pins.Filter {
		return nil, -1, nil // a hub's titles are the chips now (intel.go titleChips)
	}
	T := Theme
	ps := b.Intel.Pins
	pinned := map[string]bool{}
	for _, p := range b.IntelPrefs.Pins {
		pinned[strings.ToLower(p)] = true
	}
	lbl := "Pin " + strings.ToLower(ps.Label)
	if len(b.IntelPrefs.Pins) > 0 {
		lbl = "Pinned: " + strings.Join(b.IntelPrefs.Pins, ", ")
	}
	if ps.Filter { // a hub's titles: what shows, not what comes first
		lbl = "Your " + strings.ToLower(ps.Label) + ": all"
		if len(b.IntelPrefs.Pins) > 0 {
			lbl = "Your " + strings.ToLower(ps.Label) + ": " + strings.Join(b.IntelPrefs.Pins, ", ")
		}
	}
	lbl = line1(m, lbl, FontSmallB, w*0.5)
	lw := m.Width(lbl, FontSmallB)
	ly := y + (lineH(FontTitle)-lineH(FontSmallB))/2
	ops := []Op{{Kind: OpText, X: x + w - lw, Y: ly, Text: lbl, Font: FontSmallB, Color: T.AccentSoft}}
	hits := []Hit{{X: x + w - lw - 6, Y: ly - 4, W: lw + 12, H: lineH(FontSmallB) + 8, Action: ActIntelPinMenu, Key: true, Tip: map[bool]string{false: "Pin " + strings.ToLower(ps.Label) + " to see their changes first", true: "Choose the " + strings.ToLower(ps.Label) + " you play"}[ps.Filter]}}
	if !st.PinOpen {
		return ops, 0, hits
	}
	cy := y + lineH(FontTitle) + 8
	cx := x
	h := 26.0
	for _, v := range ps.Values {
		cw := m.Width(v, FontSmallB) + 20
		if cx > x && cx+cw > x+w {
			cx = x
			cy += h + 6
		}
		on := pinned[strings.ToLower(v)]
		fill, col := T.CardBg, T.Text2
		if on {
			fill, col = Mix(TokBrandAfkPurple, T.CardBg, 0.45), T.Text
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: cx, Y: cy, W: cw, H: h, Radius: h / 2, Fill: fill, Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: cx + 10, Y: cy + (h-lineH(FontSmallB))/2, Text: v, Font: FontSmallB, Color: col})
		tip := "Pin " + v + ": its changes come first"
		if on {
			tip = "Unpin " + v
		}
		if ps.Filter {
			tip = "Show news for " + v
			if on {
				tip = "Stop showing " + v + " news"
			}
		}
		hits = append(hits, Hit{X: cx, Y: cy, W: cw, H: h, Action: ActIntelPin, URL: v, Key: true, Tip: tip})
		cx += cw + 6
	}
	note := "Pinned changes come first. Everything else still shows."
	ops = append(ops, Op{Kind: OpText, X: x, Y: cy + h + 6, Text: line1(m, note, FontSmall, w), Font: FontSmall, Color: T.Text3})
	return ops, cy + h + 6 + lineH(FontSmall) + 4 - (y + lineH(FontTitle) + 10) + 10, hits
}

// TogglePin adds or removes a pinned value (case-insensitive), keeping order.
func TogglePin(pins []string, v string) []string {
	var out []string
	found := false
	for _, p := range pins {
		if strings.EqualFold(p, v) {
			found = true
			continue
		}
		out = append(out, p)
	}
	if !found && v != "" {
		out = append(out, v)
	}
	return out
}

// ToggleTitle: a hub's title chip clicked (Warzone, BO7…). effective is
// what shows now (nil = every title). Switching the last one off shows
// every title again, never nothing and never the install's defaults.
func ToggleTitle(effective, values []string, v string) []string {
	cur := effective
	if len(cur) == 0 {
		cur = values // all were showing
	}
	out := TogglePin(cur, v)
	if len(out) == 0 || len(out) == len(values) {
		return []string{catalog.AllTitles}
	}
	return out
}

// NoGameplayLine: what the card says instead of showing, when news came in
// but none of it changes how the game plays (founder spec, v0.90/v0.91
// audits: "hidden when there are no gameplay changes").
const NoGameplayLine = "No balance changes since you last played."

func noGameplayNews(b briefing.Briefing, plan briefing.Plan, now time.Time) bool {
	q, _ := b.QuietState(plan, now)
	return q != briefing.QuietNone
}

// quietLine: the typed state, in words. Only QuietNoBalance says nothing
// changed how the game plays; new content is named, and a failed check
// says so.
func quietLine(b briefing.Briefing, plan briefing.Plan, now time.Time) string {
	l := quietLine1(b, plan, now)
	if q, _ := b.QuietState(plan, now); q == briefing.QuietUnavailable || !topCardShown(b) {
		return l
	}
	// The latest-update card on top already says what changed, or that
	// there's no patch feed: no second line about balance under it (QA
	// v0.93.9 B129 Diablo IV; v0.94.0: TFT, VALORANT, Fortnite, PUBG).
	return ""
}

// topCardShown: Discover leads with the latest-update card (latestPatchTop).
func topCardShown(b briefing.Briefing) bool {
	return b.TopPatch() != nil || (b.GameName != "" && len(b.Stories)+len(b.Announced) > 0)
}

// topCardHasChanges: Discover's top card names changes.
func topCardHasChanges(b briefing.Briefing) bool {
	p := b.TopPatch()
	return p != nil && len(briefing.PatchFirstLines(p, 1)) > 0
}

func quietLine1(b briefing.Briefing, plan briefing.Plan, now time.Time) string {
	q, s := b.QuietState(plan, now)
	if q == briefing.QuietNewContent || q == briefing.QuietOfficial {
		// Named once per screen: "While you were AFK" already shows it.
		for _, r := range briefing.TopRows(b, plan) {
			if r.Index >= 0 && r.Index < len(b.Stories) && b.Stories[r.Index].ID == s.ID {
				return NoGameplayLine
			}
		}
		// Named once per screen (D29): Coming up already shows it.
		for _, u := range briefing.ComingUp(b, now) {
			if u.Index >= 0 && b.Stories[u.Index].ID == s.ID {
				return NoGameplayLine
			}
		}
	}
	switch q {
	case briefing.QuietNewContent:
		return "New: " + briefing.TidyHeadline(s.Title, b.GameName) + " (" + briefing.Ago(s.Published, now) + "). No balance changes."
	case briefing.QuietOfficial:
		return "New from the developers: " + briefing.TidyHeadline(s.Title, b.GameName) + " (" + briefing.Ago(s.Published, now) + ")."
	case briefing.QuietUnavailable:
		return "Couldn't check for news just now, so this may be out of date."
	}
	return NoGameplayLine
}

// noChangeNote: one quiet line where the card would be.
func noChangeNote(m Measurer, line string, w float64) ([]Op, float64) {
	T := Theme
	var ops []Op
	y := 4.0
	for _, ln := range Wrap(m, line, FontBody, w, 3) {
		ops = append(ops, Op{Kind: OpText, X: 0, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
		y += lineH(FontBody)
	}
	return ops, y + 4
}

// sayOnce records a line as said on this screen and reports whether it's
// new (R6: no sentence twice on one screen). Short lines always pass.
func sayOnce(st UIState, t string) bool {
	k := lineKey(strings.TrimPrefix(strings.TrimPrefix(t, "▲ "), "▼ "))
	if st.said == nil || len(strings.Fields(k)) < 7 { // a sentence, not a label ("Ends in 4 days (Dec 18)")
		return true
	}
	if st.said[k] {
		return false
	}
	st.said[k] = true
	return true
}

func firstOr(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// saySentences keeps a paragraph's sentences not yet said on this screen,
// recording them (R6).
func saySentences(st UIState, text string) string {
	var keep []string
	for _, sn := range splitSentences(text) {
		if sayOnce(st, sn) {
			keep = append(keep, sn)
		}
	}
	return strings.Join(keep, " ")
}

// ArchiveTitle: the card's heading when nothing is new since the last
// session and a quiet game shows its latest from the archive instead.
const ArchiveTitle = "From the archive"

// archiveRows: every row is older than the last session.
func archiveRows(b briefing.Briefing, rows []briefing.CatchRow) bool {
	return len(rows) > 0 && len(briefing.SinceAway(b, rows)) == 0
}
