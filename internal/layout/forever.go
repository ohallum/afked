package layout

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"afked/internal/buildlab"
)

// labForever: the WoW Forever talent calculator. Pick a class, then click
// talents in across its three trees, side by side like the game's talent
// window: each tree's points in its header, row locks shown, arrows drawn,
// remove mode for taking points back. Share as a link from the action bar.
func labForever(m Measurer, s *LabState, st UIState, pad, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	d := buildlab.Classic()
	if d == nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Talent data isn't available right now. Try again later.", Font: FontSmall, Color: T.Text2})
		return O, H, y + 30
	}
	a := buildlab.ReadCAlloc(s.Draft.Config)
	chip := func(x, y float64, label, cmd string, sel bool, f Font) float64 {
		tw := m.Width(label, f) + 20
		fill, col := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
		if sel {
			fill, col = Mix(TokBrandAfkPurple, T.CardBg, 0.45), T.Text
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: 26, Radius: 13, Fill: fill, Border: T.Divider, HasBorder: !sel},
			Op{Kind: OpText, X: x + 10, Y: y + (26-lineH(f))/2, Text: label, Font: f, Color: col})
		H = append(H, Hit{X: x, Y: y, W: tw, H: 26, Action: ActLab, URL: cmd, Key: true, Tip: label})
		return tw
	}
	// Classes.
	x := pad
	for _, c := range d.Classes {
		tw := m.Width(c.Name, FontSmall) + 20
		if x+tw > pad+w {
			x = pad
			y += 32
		}
		x += chip(x, y, c.Name, "fclass:"+strconv.Itoa(c.ID), c.ID == a.Class, FontSmall) + 6
	}
	y += 36
	cl := d.Class(a.Class)
	if cl == nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Pick your class to see its three talent trees.", Font: FontSmall, Color: T.Text2})
		return O, H, y + 28
	}
	// Points line and remove mode.
	sp := d.Spent(a)
	line := fmt.Sprintf("%s · %d of %d points", d.TreeSplit(a), sp, buildlab.ForeverPoints)
	if sp > 0 {
		line += fmt.Sprintf(" · needs level %d", 9+sp)
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y + 4, Text: line, Font: FontSmallB, Color: T.Text})
	ml := "Add points"
	if s.TalRemove {
		ml = "Removing points"
	}
	chip(pad+w-m.Width(ml, FontSmallB)-20, y, ml, "talmode", s.TalRemove, FontSmallB)
	y += 36
	// Talents or the character panel (founder, 2026-12-12: gear "exactly
	// like in the game"); the stats panel adds both up.
	vx := pad
	vx += chip(vx, y, "Talents", "fview:", s.ForeverView == "", FontSmallB) + 6
	chip(vx, y, "Character", "fview:char", s.ForeverView == "char", FontSmallB)
	y += 38
	// The talent under the pointer (or, with the keyboard, the last one
	// clicked): its tooltip, as the game shows it.
	focus := s.TalFocus
	hovering := st.Hover.Action == ActLab && d.Nodes[st.Hover.Index] != nil
	if hovering {
		focus = st.Hover.Index
	}
	// Trees on the left, the build's stats on the right (founder,
	// 2026-12-12); stacked when there isn't room.
	side := w >= 640
	treesW := w
	statsW := w
	if side {
		statsW = math.Min(300, w*0.38)
		treesW = w - statsW - 12
	}
	treesStart, hitsStart := len(O), len(H)
	var charTip []Op
	// Three trees side by side, like the game's talent frame.
	minR, maxR, span := math.MaxInt32, -1, 1
	treeMin := map[int]int{} // by tree position (the three share one API tree ID)
	for ti, t := range cl.Trees {
		lo, hi := math.MaxInt32, -1
		for _, id := range t.Nodes {
			n := d.Nodes[id]
			lo, hi = min(lo, n.Col), max(hi, n.Col)
			minR, maxR = min(minR, n.Row), max(maxR, n.Row)
		}
		treeMin[ti] = lo
		span = max(span, hi-lo+1)
	}
	gap := 8.0
	tw := (treesW - 2*gap) / 3
	cols := float64(span)
	cell := math.Min(50, tw/cols)
	node := math.Min(36, cell*0.8)
	rowH := math.Max(cell, 46)
	treeH := 36 + float64(maxR-minR+1)*rowH + 10
	type tipAt struct{ x, y float64 }
	var tip *tipAt
	gold, green, grey := Color(0xFFD100), Color(0x1EFF00), Color(0x7A7A7A)
	for ti, t := range cl.Trees {
		tx := pad + float64(ti)*(tw+gap)
		spent := d.TreeSpent(t, a, -1)
		// The frame: dark stone panel, the tree's name and its points.
		O = append(O, Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: treeH, Radius: 4, Fill: Mix(0x000000, T.CardBg, 0.45), Border: Mix(gold, T.CardBg, 0.25), HasBorder: true},
			Op{Kind: OpRoundRect, X: tx + 3, Y: y + 3, W: tw - 6, H: 26, Radius: 3, Fill: Mix(0x000000, T.CardBg, 0.6)})
		O = append(O, Op{Kind: OpText, X: tx + 10, Y: y + 3 + (26-lineH(FontSmallB))/2, Text: trimTo(m, t.Name, FontSmallB, tw-50), Font: FontSmallB, Color: gold})
		pts := strconv.Itoa(spent)
		O = append(O, Op{Kind: OpText, X: tx + tw - 10 - m.Width(pts, FontSmallB), Y: y + 3 + (26-lineH(FontSmallB))/2, Text: pts, Font: FontSmallB, Color: T.Text})
		ox := tx + (tw-cols*cell)/2
		minC := treeMin[ti]
		pos := func(n *buildlab.RNode) (float64, float64) {
			return ox + (float64(n.Col-minC)+0.5)*cell, y + 36 + (float64(n.Row-minR)+0.5)*rowH
		}
		// Arrows: gold once the talent they come from is maxed.
		for _, id := range t.Nodes {
			n := d.Nodes[id]
			for _, p := range n.After {
				pn := d.Nodes[p]
				if pn == nil {
					continue
				}
				ax, ay := pos(pn)
				bx, by := pos(n)
				col := Mix(grey, T.CardBg, 0.3)
				if a.Rank[p] >= pn.Max {
					col = gold
				}
				if ax == bx {
					O = append(O, Op{Kind: OpStroke, W: 3, Color: col, Pts: []float64{ax, ay + node/2, bx, by - node/2 - 4}})
				} else { // across then down, like the game's bent arrows
					O = append(O, Op{Kind: OpStroke, W: 3, Color: col, Pts: []float64{ax + math.Copysign(node/2, bx-ax), ay, bx, ay, bx, by - node/2 - 4}})
				}
				O = append(O, Op{Kind: OpPath, W: 1, Text: pathOf(poly(bx, by-node/2-3, 5, 3, math.Pi/2, 0)), Fill: col})
			}
		}
		// Talents: square icons, grey until reachable, the rank in the
		// corner (green while learnable, gold when maxed).
		for _, id := range t.Nodes {
			n := d.Nodes[id]
			cx, cy := pos(n)
			r := a.Rank[id]
			need := d.RowNeed(t, n.Row)
			open := d.TreeSpent(t, a, n.Row) >= need && prereqsMaxed(d, n, a)
			border, rcol := Mix(grey, T.CardBg, 0.2), grey
			switch {
			case r >= n.Max:
				border, rcol = gold, gold
			case open:
				border, rcol = green, green
			}
			nx, ny := cx-node/2, cy-node/2
			icon := ""
			if len(n.Opts) > 0 {
				icon = n.Opts[0].Icon
			}
			hov := st.Hover.Action == ActLab && st.Hover.Index == id
			if hov || (!hovering && id == focus) {
				border = 0xFFFFFF
			}
			O = append(O, Op{Kind: OpRoundRect, X: nx - 2, Y: ny - 2, W: node + 4, H: node + 4, Radius: 3, Fill: border})
			if st.img(icon) {
				O = append(O, Op{Kind: OpImage, X: nx, Y: ny, W: node, H: node, Radius: 2, Text: icon})
			} else {
				O = append(O, Op{Kind: OpRoundRect, X: nx, Y: ny, W: node, H: node, Radius: 2, Fill: Mix(0x000000, T.CardBg, 0.5)})
				lbl := initials(nodeLabel(n))
				O = append(O, Op{Kind: OpText, X: cx - m.Width(lbl, FontBadge)/2, Y: cy - lineH(FontBadge)/2, Text: lbl, Font: FontBadge, Color: T.Text2})
			}
			if r == 0 && !open {
				O = append(O, Op{Kind: OpRoundRect, X: nx, Y: ny, W: node, H: node, Radius: 2, Fill: 0x000000, Alpha: 0.62}) // out of reach: dark, like the game's grey
			}
			rl := fmt.Sprintf("%d/%d", r, n.Max)
			rw := m.Width(rl, FontBadge) + 6
			O = append(O, Op{Kind: OpRoundRect, X: nx + node - rw + 4, Y: ny + node - 9, W: rw, H: 14, Radius: 2, Fill: 0x000000},
				Op{Kind: OpText, X: nx + node - rw + 7, Y: ny + node - 9 + (14-lineH(FontBadge))/2, Text: rl, Font: FontBadge, Color: rcol})
			if hov || (!hovering && id == focus && st.FocusOn) {
				tip = &tipAt{nx + node + 6, ny}
			}
			H = append(H, Hit{X: nx, Y: ny, W: node, H: node, Action: ActLab, Index: id, URL: "ftal:" + strconv.Itoa(id), Key: true})
		}
	}
	treesTop := y
	if s.ForeverView == "char" {
		// The character panel replaces the trees (the stats stay beside it).
		O, H = O[:treesStart], H[:hitsStart]
		co, ch, cH, ctip := charPanel(m, s, st, pad, y, treesW)
		O = append(O, co...)
		H = append(H, ch...)
		treeH = cH
		tip = nil
		charTip = ctip
	}
	// The build's stats beside the trees, and the comparison.
	sx, sy := pad+treesW+12, y
	if !side {
		sx, sy = pad, y+treeH+12
	}
	so, sh, sH := foreverStats(m, d, cl, a, s, st, sx, sy, statsW)
	O = append(O, so...)
	H = append(H, sh...)
	if tip != nil {
		to := gameTooltip(m, d, cl, a, focus, tip.x, tip.y, pad+w)
		O = append(O, to...)
	}
	O = append(O, charTip...)
	if side {
		treeH = math.Max(treeH, sH)
	} else {
		treeH += 12 + sH
	}
	_ = treesTop
	y += treeH + 10
	if names := d.TalentNames(a); len(names) > 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("Your talents (%d)", len(names)), Font: FontSmallB, Color: T.Text})
		y += lineH(FontSmallB) + 2
		for _, ln := range Wrap(m, strings.Join(names, " · "), FontSmall, w, 6) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 8
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: trimTo(m, "Share the build as a link with Share below. "+buildlab.ForeverSource+", icons included. Not affiliated with or endorsed by Blizzard.", FontBadge, w), Font: FontBadge, Color: T.Text3})
	return O, H, y + lineH(FontBadge) + 8
}

// prereqsMaxed: every talent an arrow comes from is maxed.
func prereqsMaxed(d *buildlab.ClassicData, n *buildlab.RNode, a buildlab.CAlloc) bool {
	for _, p := range n.After {
		if pn := d.Nodes[p]; pn != nil && a.Rank[p] < pn.Max {
			return false
		}
	}
	return true
}

// gameTooltip: the talent's tooltip as the game draws it (founder,
// 2026-12-12: "exactly like the talents in WoW where you hover over"):
// name, rank, what it does (gold), the next rank, what it needs (red),
// and "Click to learn" (green). Placed beside the icon, kept inside.
func gameTooltip(m Measurer, d *buildlab.ClassicData, cl *buildlab.CClass, a buildlab.CAlloc, id int, x, y, right float64) []Op {
	n := d.Nodes[id]
	if n == nil || len(n.Opts) == 0 {
		return nil
	}
	op := n.Opts[0]
	r := a.Rank[id]
	gold, green, red := Color(0xFFD100), Color(0x1EFF00), Color(0xFF2020)
	const w = 300.0
	in := w - 20
	type ln struct {
		text string
		f    Font
		c    Color
	}
	var lines []ln
	add := func(text string, f Font, c Color) {
		for _, l := range Wrap(m, text, f, in, 8) {
			lines = append(lines, ln{l, f, c})
		}
	}
	desc := func(rank int) string {
		if rank < 1 || rank > len(op.Desc) {
			return ""
		}
		return strings.Join(strings.Fields(op.Desc[rank-1]), " ")
	}
	add(op.Name, FontBodyB(), 0xFFFFFF)
	add(fmt.Sprintf("Rank %d/%d", r, n.Max), FontSmall, 0xFFFFFF)
	if op.Cast != "" {
		add(op.Cast, FontSmall, 0xFFFFFF)
	}
	// Requirements, as the game lists them.
	var tree buildlab.CTree
	for _, t := range cl.Trees {
		for _, nid := range t.Nodes {
			if nid == id {
				tree = t
			}
		}
	}
	if got, want := d.TreeSpent(tree, a, n.Row), d.RowNeed(tree, n.Row); got < want && r == 0 {
		add(fmt.Sprintf("Requires %d points in %s Talents", want, tree.Name), FontSmall, red)
	}
	for _, p := range n.After {
		if pn := d.Nodes[p]; pn != nil && a.Rank[p] < pn.Max {
			add(fmt.Sprintf("Requires %d point%s in %s", pn.Max, map[bool]string{true: "s"}[pn.Max > 1], nodeLabel(pn)), FontSmall, red)
		}
	}
	switch {
	case r == 0:
		add(desc(1), FontSmall, gold)
	default:
		add(desc(r), FontSmall, gold)
		if r < n.Max {
			lines = append(lines, ln{"", FontSmall, 0})
			add("Next rank:", FontSmall, 0xFFFFFF)
			add(desc(r+1), FontSmall, gold)
		}
	}
	if r < n.Max {
		learnable := prereqsMaxed(d, n, a) && d.TreeSpent(tree, a, n.Row) >= d.RowNeed(tree, n.Row) && d.Spent(a) < buildlab.ForeverPoints
		if learnable {
			add("Click to learn", FontSmall, green)
		}
	}
	h := 16.0
	for _, l := range lines {
		h += lineH(l.f)
	}
	if x+w > right {
		x = right - w // keep it inside the overlay
	}
	O := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 4, Fill: 0x0A0E1C, Border: 0x8C8C8C, HasBorder: true}}
	ty := y + 8
	for _, l := range lines {
		if l.text != "" {
			O = append(O, Op{Kind: OpText, X: x + 10, Y: ty, Text: l.text, Font: l.f, Color: l.c})
		}
		ty += lineH(l.f)
	}
	for i := range O {
		O[i].Float = 1 // kept inside the visible area (fitFloats)
	}
	return O
}

// foreverStats: what the build changes, from Blizzard's talent text at
// each held rank, added up by stat; with a comparison column when one is
// picked (top players' build for the spec, or a saved build).
func foreverStats(m Measurer, d *buildlab.ClassicData, cl *buildlab.CClass, a buildlab.CAlloc, s *LabState, st UIState, x, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y0 := y
	pad := 12.0
	in := w - 2*pad
	// What counts (founder, 2026-12-12: "compare the talents the same way
	// and together"): talents and gear together, or either alone.
	scope := s.StatScope
	statsOf := func(al buildlab.CAlloc, cfg buildlab.Config) []buildlab.StatLine {
		var t, g []buildlab.StatLine
		if scope != "gear" {
			t = d.TalentStats(al)
		}
		if scope != "talents" {
			g = buildlab.SetStats(cfg)
		}
		return buildlab.MergeStats(t, g)
	}
	mine := statsOf(a, s.Draft.Config)
	// What it can be compared with: saved builds, top players' talents,
	// and whole gear sets (worn with your talents).
	type cmp struct {
		id, label string
		alloc     buildlab.CAlloc
		cfg       buildlab.Config
		set       bool
	}
	var opts []cmp
	topNote := ""
	if st.LabTop != nil {
		for _, sp := range st.LabTop.Specs {
			if sp.Class != cl.Name || len(sp.Talents) == 0 {
				continue
			}
			tal := map[int]int{}
			for _, tp := range sp.Talents {
				tal[tp.ID] = tp.Rank
			}
			if ca, ok := d.AllocFromTalents(sp.Class, tal); ok {
				opts = append(opts, cmp{"top:" + sp.Spec, fmt.Sprintf("Top %s (%d players)", sp.Spec, sp.Sample), ca, buildlab.Config{}, false})
			}
		}
	}
	for _, b := range st.LabLibrary {
		if b.Tool != buildlab.ForeverTalentToolID || b.ID == s.Draft.ID {
			continue
		}
		if ca := buildlab.ReadCAlloc(b.Config); ca.Class == cl.ID {
			opts = append(opts, cmp{b.ID, b.Name, ca, b.Config, false})
		}
	}
	if len(opts) == 0 && st.LabTop != nil {
		for _, sp := range st.LabTop.Specs {
			if sp.Class == cl.Name && len(sp.Talents) > 0 {
				// Warcraft Logs numbers talents its own way; until those
				// numbers are matched to Blizzard's, say so rather than guess.
				opts = nil
				topNote = "Top players' " + cl.Name + " builds can't be lined up talent by talent yet. Save two builds to compare them."
				break
			}
		}
	}
	for _, gs := range buildlab.GearSets(cl.Name) {
		opts = append(opts, cmp{"set:" + gs.ID, gs.Label, a, buildlab.ApplySet(buildlab.Config{}, gs), true})
	}
	var other []buildlab.StatLine
	otherName := ""
	var otherCfg buildlab.Config
	var otherAlloc buildlab.CAlloc
	otherSet := false
	for _, o := range opts {
		if o.id == s.TalCmp {
			other, otherName, otherCfg, otherAlloc, otherSet = statsOf(o.alloc, o.cfg), o.label, o.cfg, o.alloc, o.set
		}
	}
	// Body first (to size the card), drawn over it after.
	var body []Op
	cy := y + pad
	body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Build stats", Font: FontBodyB(), Color: T.Text})
	cy += lineH(FontBodyB()) + 2
	sub := map[string]string{"": "From your talents, gear and enchants, on top of your base stats.", "talents": "From your talents.", "gear": "From your gear and enchants."}[scope]
	if otherName != "" {
		sub = "Yours vs " + otherName + "."
	}
	for _, l := range Wrap(m, sub, FontBadge, in, 2) {
		body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: l, Font: FontBadge, Color: T.Text3})
		cy += lineH(FontBadge)
	}
	cy += 6
	sx := x + pad
	for _, sc := range []struct{ id, label string }{{"", "Talents + gear"}, {"talents", "Talents"}, {"gear", "Gear"}} {
		cw := m.Width(sc.label, FontSmall) + 18
		sel := scope == sc.id
		fill := Mix(0xFFFFFF, T.CardBg, 0.04)
		if sel {
			fill = Mix(TokBrandAfkPurple, T.CardBg, 0.45)
		}
		body = append(body, Op{Kind: OpRoundRect, X: sx, Y: cy, W: cw, H: 22, Radius: 11, Fill: fill, Border: T.Divider, HasBorder: !sel},
			Op{Kind: OpText, X: sx + 9, Y: cy + (22-lineH(FontSmall))/2, Text: sc.label, Font: FontSmall, Color: T.Text})
		H = append(H, Hit{X: sx, Y: cy, W: cw, H: 22, Action: ActLab, URL: "fscope:" + sc.id, Key: true, Tip: "Count " + strings.ToLower(sc.label)})
		sx += cw + 4
	}
	cy += 30
	// Compare chips.
	if len(opts) > 0 {
		body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Compare with", Font: FontSmallB, Color: T.Text2})
		cy += lineH(FontSmallB) + 4
		for _, o := range opts {
			sel := o.id == s.TalCmp
			lbl := trimTo(m, o.label, FontSmall, in-20)
			cw := m.Width(lbl, FontSmall) + 20
			fill := Mix(0xFFFFFF, T.CardBg, 0.04)
			if sel {
				fill = Mix(TokBrandAfkPurple, T.CardBg, 0.45)
			}
			body = append(body, Op{Kind: OpRoundRect, X: x + pad, Y: cy, W: cw, H: 24, Radius: 12, Fill: fill, Border: T.Divider, HasBorder: !sel},
				Op{Kind: OpText, X: x + pad + 10, Y: cy + (24-lineH(FontSmall))/2, Text: lbl, Font: FontSmall, Color: T.Text})
			H = append(H, Hit{X: x + pad, Y: cy, W: cw, H: 24, Action: ActLab, URL: "fcmp:" + o.id, Key: true, Tip: "Compare with " + o.label})
			cy += 28
		}
		cy += 4
	}
	if topNote != "" && len(opts) == 0 {
		for _, l := range Wrap(m, topNote, FontBadge, in, 3) {
			body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: l, Font: FontBadge, Color: T.Text3})
			cy += lineH(FontBadge)
		}
		cy += 6
	}
	rows := buildlab.CompareStats(mine, other)
	if len(rows) == 0 {
		for _, l := range Wrap(m, "Spend points: what each talent adds to your stats shows here.", FontSmall, in, 3) {
			body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: l, Font: FontSmall, Color: T.Text3})
			cy += lineH(FontSmall)
		}
	}
	vw := 52.0
	for _, rw := range rows { // room for "+6% · +70"
		vw = math.Max(vw, math.Max(m.Width(rw.TA, FontSmallB), m.Width(rw.TB, FontSmallB))+10)
	}
	for _, rw := range rows {
		lw := in - vw
		if otherName != "" {
			lw -= 2 * vw
		}
		lab := rw.Label
		if rw.Detail != "" {
			lab += ", " + rw.Detail
		}
		ls := Wrap(m, lab, FontSmall, lw, 3)
		for i, l := range ls {
			body = append(body, Op{Kind: OpText, X: x + pad, Y: cy + float64(i)*lineH(FontSmall), Text: l, Font: FontSmall, Color: T.Text2})
		}
		val := func(t string, vx float64, col Color) {
			if t == "" {
				t = "—"
			}
			body = append(body, Op{Kind: OpText, X: vx - m.Width(t, FontSmallB), Y: cy, Text: t, Font: FontSmallB, Color: col})
		}
		if otherName == "" {
			val(rw.TA, x+w-pad, 0x86EFAC)
		} else {
			ca, cb := Color(T.Text), Color(T.Text)
			switch {
			case rw.Mixed:
			case better(rw.A, rw.B, rw.Label):
				ca = 0x86EFAC
			case better(rw.B, rw.A, rw.Label):
				cb = 0x86EFAC
			}
			val(rw.TA, x+w-pad-2*vw, ca)
			val(rw.TB, x+w-pad-vw, cb)
			// The difference, yours minus theirs: green when yours is better.
			if dlt := rw.A - rw.B; dlt != 0 && !rw.Mixed {
				t := buildlab.FormatStat(dlt, rw.Unit)
				if dlt > 0 && !strings.HasPrefix(t, "+") {
					t = "+" + t
				}
				col := Color(0xFCA5A5)
				if better(rw.A, rw.B, rw.Label) {
					col = 0x86EFAC
				}
				body = append(body, Op{Kind: OpText, X: x + w - pad - m.Width(t, FontSmallB), Y: cy, Text: t, Font: FontSmallB, Color: col})
			}
		}
		cy += float64(max(len(ls), 1))*lineH(FontSmall) + 4
	}
	if otherName != "" && len(rows) > 0 {
		cy += 2
		body = append(body, Op{Kind: OpText, X: x + w - pad - 2*vw - m.Width("Yours", FontBadge), Y: y0 + pad + 2, Text: "Yours", Font: FontBadge, Color: T.Text3},
			Op{Kind: OpText, X: x + w - pad - vw - m.Width("Theirs", FontBadge), Y: y0 + pad + 2, Text: "Theirs", Font: FontBadge, Color: T.Text3},
			Op{Kind: OpText, X: x + w - pad - m.Width("+/−", FontBadge), Y: y0 + pad + 2, Text: "+/−", Font: FontBadge, Color: T.Text3})
		// What's different, piece by piece and talent by talent.
		if scope != "talents" {
			if gd := buildlab.CompareGear(s.Draft.Config, otherCfg); len(gd) > 0 {
				cy += 4
				body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Different gear (yours → theirs)", Font: FontSmallB, Color: T.Text2})
				cy += lineH(FontSmallB) + 2
				for i, g := range gd {
					if i == 10 {
						body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: fmt.Sprintf("and %d more", len(gd)-10), Font: FontBadge, Color: T.Text3})
						cy += lineH(FontBadge)
						break
					}
					a, b := firstNonEmptyS(g.A, "empty"), firstNonEmptyS(g.B, "empty")
					label := g.Slot
					if g.ItemA == g.ItemB {
						// Same item, different enchant: say so (tester P3).
						a, b = firstNonEmptyS(g.EnchA, "no enchant"), firstNonEmptyS(g.EnchB, "no enchant")
						label = g.Slot + " enchant"
					}
					for _, l := range Wrap(m, label+": "+a+" → "+b, FontBadge, in, 2) {
						body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: l, Font: FontBadge, Color: T.Text2})
						cy += lineH(FontBadge)
					}
				}
			}
		}
		if scope != "gear" && !otherSet {
			if td := d.CompareTalents(a, otherAlloc); len(td) > 0 {
				cy += 4
				body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Different talents (yours / theirs)", Font: FontSmallB, Color: T.Text2})
				cy += lineH(FontSmallB) + 2
				for i, t := range td {
					if i == 10 {
						body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: fmt.Sprintf("and %d more", len(td)-10), Font: FontBadge, Color: T.Text3})
						cy += lineH(FontBadge)
						break
					}
					body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: trimTo(m, fmt.Sprintf("%s: %d/%d vs %d/%d", t.Name, t.A, t.Max, t.B, t.Max), FontBadge, in), Font: FontBadge, Color: T.Text2})
					cy += lineH(FontBadge)
				}
			}
		}
	}
	cy += 6
	for _, l := range Wrap(m, "Only what Blizzard's talent and item text states as a number, added on top of your base stats. Abilities and procs aren't counted.", FontBadge, in, 4) {
		body = append(body, Op{Kind: OpText, X: x + pad, Y: cy, Text: l, Font: FontBadge, Color: T.Text3})
		cy += lineH(FontBadge)
	}
	h := cy - y + pad
	O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 6, Fill: Mix(0x000000, T.CardBg, 0.3), Border: T.Divider, HasBorder: true})
	O = append(O, body...)
	return O, H, h
}

// better: whether a is the better value of a stat (costs, cooldowns,
// cast times and threat are better lower).
func better(a, b float64, label string) bool {
	if a == b {
		return false
	}
	l := strings.ToLower(label)
	if strings.Contains(l, "cost") || strings.Contains(l, "cooldown") || strings.Contains(l, "casting time") || strings.Contains(l, "threat") || strings.Contains(l, "inflicted on you") {
		return a < b
	}
	return a > b
}
