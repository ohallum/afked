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
	// The talent under the pointer (or last clicked): what it does at each
	// rank and what it needs.
	focus := s.TalFocus
	if st.Hover.Action == ActLab && d.Nodes[st.Hover.Index] != nil {
		focus = st.Hover.Index
	}
	do, dh := talentDetail(m, d, cl, a, focus, pad, y, w)
	O = append(O, do...)
	y += dh + 10
	// Three trees side by side.
	// Rows are shared; columns are per tree (the API numbers them across
	// the whole window).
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
	gap := 10.0
	tw := (w - 2*gap) / 3
	cols := float64(span)
	cell := math.Min(52, tw/cols)
	node := math.Min(34, cell*0.74)
	rowH := math.Max(cell, 48)
	treeH := 34 + float64(maxR-minR+1)*rowH + 8
	for ti, t := range cl.Trees {
		tx := pad + float64(ti)*(tw+gap)
		spent := d.TreeSpent(t, a, -1)
		O = append(O, Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: treeH, Radius: 12, Fill: Mix(0x000000, T.CardBg, 0.25), Border: T.Divider, HasBorder: true})
		hd := fmt.Sprintf("%s  %d", t.Name, spent)
		O = append(O, Op{Kind: OpText, X: tx + 12, Y: y + 9, Text: trimTo(m, hd, FontSmallB, tw-24), Font: FontSmallB, Color: T.Text})
		ox := tx + (tw-cols*cell)/2
		minC := treeMin[ti]
		pos := func(n *buildlab.RNode) (float64, float64) {
			return ox + (float64(n.Col-minC)+0.5)*cell, y + 34 + (float64(n.Row-minR)+0.5)*rowH
		}
		// Arrows.
		for _, id := range t.Nodes {
			n := d.Nodes[id]
			for _, p := range n.After {
				pn := d.Nodes[p]
				if pn == nil {
					continue
				}
				ax, ay := pos(pn)
				bx, by := pos(n)
				col := Mix(T.Text3, T.CardBg, 0.5)
				if a.Rank[p] >= pn.Max {
					col = TokBrandAfkPurple
				}
				O = append(O, Op{Kind: OpStroke, W: 2.5, Color: col, Pts: []float64{ax, ay + node/2, bx, by - node/2}})
				O = append(O, Op{Kind: OpPath, W: 1, Text: pathOf(poly(bx, by-node/2-3, 4, 3, math.Pi/2, 0)), Fill: col})
			}
		}
		// Talents.
		for _, id := range t.Nodes {
			n := d.Nodes[id]
			cx, cy := pos(n)
			r := a.Rank[id]
			need := d.RowNeed(t, n.Row)
			open := d.TreeSpent(t, a, n.Row) >= need
			fill, border, txt := Mix(0x000000, T.CardBg, 0.4), Mix(T.Text3, T.CardBg, 0.45), T.Text3
			switch {
			case r >= n.Max:
				fill, border, txt = Mix(0xF59E0B, T.CardBg, 0.35), 0xF59E0B, T.Text // maxed: gold, like the game
			case r > 0:
				fill, border, txt = Mix(0x22C55E, T.CardBg, 0.3), 0x22C55E, T.Text // partly ranked: green
			case open:
				fill, border, txt = Mix(0xFFFFFF, T.CardBg, 0.06), Mix(0x22C55E, T.CardBg, 0.6), T.Text
			}
			nx, ny := cx-node/2, cy-node/2
			icon := ""
			if len(n.Opts) > 0 {
				icon = n.Opts[0].Icon
			}
			hov := st.Hover.Action == ActLab && st.Hover.Index == id
			if hov || id == focus {
				border = 0xFFFFFF
			}
			if st.img(icon) {
				// The talent's icon (Blizzard's image server, cached ≤30
				// days); dimmed while out of reach, framed by its state.
				O = append(O, Op{Kind: OpRoundRect, X: nx - 1, Y: ny - 1, W: node + 2, H: node + 2, Radius: 8, Fill: border},
					Op{Kind: OpImage, X: nx + 1.5, Y: ny + 1.5, W: node - 3, H: node - 3, Radius: 6, Text: icon})
				if r == 0 && !open {
					O = append(O, Op{Kind: OpRoundRect, X: nx + 1.5, Y: ny + 1.5, W: node - 3, H: node - 3, Radius: 6, Fill: 0x000000, Alpha: 0.6})
				} else if r == 0 {
					O = append(O, Op{Kind: OpRoundRect, X: nx + 1.5, Y: ny + 1.5, W: node - 3, H: node - 3, Radius: 6, Fill: 0x000000, Alpha: 0.25})
				}
			} else {
				O = append(O, Op{Kind: OpRoundRect, X: nx, Y: ny, W: node, H: node, Radius: 7, Fill: fill, Border: border, HasBorder: true})
				lbl := initials(nodeLabel(n))
				O = append(O, Op{Kind: OpText, X: cx - m.Width(lbl, FontBadge)/2, Y: cy - lineH(FontBadge)/2, Text: lbl, Font: FontBadge, Color: txt})
			}
			rl := fmt.Sprintf("%d/%d", r, n.Max)
			rw := m.Width(rl, FontBadge) + 8
			O = append(O, Op{Kind: OpRoundRect, X: nx + node - rw + 6, Y: ny + node - 8, W: rw, H: 14, Radius: 7, Fill: T.CardBg, Border: border, HasBorder: true},
				Op{Kind: OpText, X: nx + node - rw + 10, Y: ny + node - 8 + (14-lineH(FontBadge))/2, Text: rl, Font: FontBadge, Color: txt})
			desc := ""
			if len(n.Opts) > 0 && len(n.Opts[0].Desc) > 0 {
				desc = n.Opts[0].Desc[min(max(r-1, 0), len(n.Opts[0].Desc)-1)]
			}
			tip := strings.TrimSpace(fmt.Sprintf("%s (%d/%d). %s", nodeLabel(n), r, n.Max, desc))
			if !open {
				tip += fmt.Sprintf(" Needs %d points in %s.", need, t.Name)
			}
			H = append(H, Hit{X: nx, Y: ny, W: node, H: node, Action: ActLab, Index: id, URL: "ftal:" + strconv.Itoa(id), Key: true, Tip: tip})
		}
	}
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

// talentDetail: the focused talent's card (fixed height, so the trees
// don't jump): name and rank, what the current rank does, what the next
// rank does, and what it still needs.
func talentDetail(m Measurer, d *buildlab.ClassicData, cl *buildlab.CClass, a buildlab.CAlloc, id int, x, y, w float64) ([]Op, float64) {
	T := Theme
	const h = 112.0
	O := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: Mix(0x000000, T.CardBg, 0.2), Border: T.Divider, HasBorder: true}}
	n := d.Nodes[id]
	if n == nil || len(n.Opts) == 0 {
		O = append(O, Op{Kind: OpText, X: x + 14, Y: y + (h-lineH(FontSmall))/2, Text: "Point at a talent to see what it does at each rank. Click to add a point.", Font: FontSmall, Color: T.Text3})
		return O, h
	}
	op := n.Opts[0]
	r := a.Rank[id]
	ix := x + 14
	O = append(O, Op{Kind: OpText, X: ix, Y: y + 10, Text: op.Name, Font: FontBodyB(), Color: T.Text})
	rk := fmt.Sprintf("Rank %d/%d", r, n.Max)
	if op.Cast != "" {
		rk = op.Cast + " · " + rk
	}
	O = append(O, Op{Kind: OpText, X: x + w - 14 - m.Width(rk, FontSmallB), Y: y + 12, Text: rk, Font: FontSmallB, Color: map[bool]Color{true: 0xF59E0B, false: T.Text2}[r >= n.Max]})
	ty := y + 34
	line := func(label, text string, col Color, lines int) {
		if text == "" {
			text = "No description in Blizzard's data for this rank."
		}
		lw := m.Width(label, FontSmallB)
		O = append(O, Op{Kind: OpText, X: ix, Y: ty, Text: label, Font: FontSmallB, Color: col})
		for i, ln := range Wrap(m, text, FontSmall, w-28-lw-6, lines) {
			O = append(O, Op{Kind: OpText, X: ix + lw + 6, Y: ty, Text: ln, Font: FontSmall, Color: T.Text2})
			if i < lines-1 {
				ty += lineH(FontSmall)
			}
		}
		ty += lineH(FontSmall) + 4
	}
	desc := func(rank int) string {
		if rank < 1 || rank > len(op.Desc) {
			return ""
		}
		return op.Desc[rank-1]
	}
	switch {
	case r == 0:
		line("Rank 1:", desc(1), T.Text, 2)
	case r < n.Max:
		line("Now:", desc(r), 0x86EFAC, 1)
		line(fmt.Sprintf("Rank %d:", r+1), desc(r+1), T.Text, 1)
	default:
		line("Maxed:", desc(r), 0xF59E0B, 2)
	}
	// What it still needs.
	var tree buildlab.CTree
	for _, t := range cl.Trees {
		for _, nid := range t.Nodes {
			if nid == id {
				tree = t
			}
		}
	}
	var need []string
	if got, want := d.TreeSpent(tree, a, n.Row), d.RowNeed(tree, n.Row); got < want {
		need = append(need, fmt.Sprintf("%d more points in %s", want-got, tree.Name))
	}
	for _, p := range n.After {
		if pn := d.Nodes[p]; pn != nil && a.Rank[p] < pn.Max {
			need = append(need, nodeLabel(pn)+" maxed")
		}
	}
	if len(need) > 0 && r < n.Max {
		O = append(O, Op{Kind: OpText, X: ix, Y: y + h - 22, Text: trimTo(m, "Needs "+strings.Join(need, " and "), FontSmall, w-28), Font: FontSmall, Color: 0xFCA5A5})
	}
	return O, h
}
