package layout

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"afked/internal/buildlab"
)

// labTalents: the Retail talent calculator (Blizzard data via CI,
// ADR-0023). Class and spec pickers, hero tree choice, one tree on screen
// at a time with its points and gates, nodes tappable to add (or, in
// remove mode, take back) a rank; choice nodes split into two halves.
func labTalents(m Measurer, s *LabState, st UIState, pad, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	d := buildlab.Retail()
	if d == nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Talent data isn't available right now. Try again later.", Font: FontSmall, Color: T.Text2})
		return O, H, y + 30
	}
	a := buildlab.ReadAlloc(s.Draft.Config)
	chip := func(x, y float64, label, cmd string, sel bool, f Font) float64 {
		tw := m.Width(label, f) + 20
		fill, c := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
		if sel {
			fill, c = Mix(TokBrandAfkPurple, T.CardBg, 0.45), T.Text
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: 26, Radius: 13, Fill: fill, Border: T.Divider, HasBorder: !sel},
			Op{Kind: OpText, X: x + 10, Y: y + (26-lineH(f))/2, Text: label, Font: f, Color: c})
		H = append(H, Hit{X: x, Y: y, W: tw, H: 26, Action: ActLab, URL: cmd, Key: true, Tip: label})
		return tw
	}
	wrapChips := func(items [][3]string, sel func(string) bool) {
		x := pad
		for _, it := range items {
			tw := m.Width(it[0], FontSmall) + 20
			if x+tw > pad+w {
				x = pad
				y += 32
			}
			x += chip(x, y, it[0], it[1], sel(it[2]), FontSmall) + 6
		}
		y += 36
	}
	// Class, then spec.
	sp := d.Spec(a.Spec)
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Class and specialization", Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 6
	var classes []string
	seen := map[string]bool{}
	for _, x := range d.Specs {
		if !seen[x.Class] {
			seen[x.Class] = true
			classes = append(classes, x.Class)
		}
	}
	sort.Strings(classes)
	open := s.TalClass
	if open == "" && sp == nil {
		open = "?"
	}
	if sp != nil && s.TalClass == "" {
		// Compact: the current spec, tap to change.
		x := pad
		x += chip(x, y, sp.Name+" "+sp.Class, "talclass:"+sp.Class, true, FontSmallB) + 8
		O = append(O, Op{Kind: OpText, X: x, Y: y + 5, Text: "Tap to change", Font: FontBadge, Color: T.Text3})
		y += 36
	} else {
		var items [][3]string
		for _, c := range classes {
			items = append(items, [3]string{c, "talclass:" + c, c})
		}
		wrapChips(items, func(c string) bool { return c == s.TalClass })
		if s.TalClass != "" {
			items = nil
			for _, x := range d.Specs {
				if x.Class == s.TalClass {
					items = append(items, [3]string{x.Name, "talspec:" + strconv.Itoa(x.ID), strconv.Itoa(x.ID)})
				}
			}
			wrapChips(items, func(id string) bool { return id == strconv.Itoa(a.Spec) })
		}
	}
	if sp == nil {
		return O, H, y
	}
	// Hero tree.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Hero tree", Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 6
	var heroes [][3]string
	for _, h := range sp.Hero {
		heroes = append(heroes, [3]string{h.Name, "talhero:" + strconv.Itoa(h.ID), strconv.Itoa(h.ID)})
	}
	wrapChips(heroes, func(id string) bool { return id == strconv.Itoa(a.Hero) })
	// Tree tabs with points.
	trees := d.Trees(sp, a)
	cur := s.TalTree
	if cur == "" {
		cur = "class"
	}
	x := pad
	var tree *buildlab.RTree
	for i := range trees {
		t := &trees[i]
		label := fmt.Sprintf("%s  %d/%d", t.Name, t.Spent(a, -1), t.Budget)
		x += chip(x, y, label, "taltree:"+t.Kind, t.Kind == cur, FontSmallB) + 6
		if t.Kind == cur {
			tree = t
		}
	}
	// Remove mode, right-aligned.
	ml := "Add points"
	if s.TalRemove {
		ml = "Removing points"
	}
	mw := m.Width(ml, FontSmallB) + 20
	if x+mw <= pad+w {
		chip(pad+w-mw, y, ml, "talmode", s.TalRemove, FontSmallB)
	}
	y += 40
	if tree == nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Pick a hero tree above to spend hero points.", Font: FontSmall, Color: T.Text2})
		return O, H, y + 30
	}
	o, h, th := talentTree(m, *tree, a, pad, y, w, st)
	O = append(O, o...)
	H = append(H, h...)
	y += th + 10
	// Chosen talents, readable (also what the share card lists).
	names := d.TalentNames(a)
	if len(names) > 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("Your talents (%d)", len(names)), Font: FontSmallB, Color: T.Text})
		y += lineH(FontSmallB) + 2
		for _, ln := range Wrap(m, strings.Join(names, " · "), FontSmall, w, 6) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 8
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: trimTo(m, buildlab.RetailSource+". Not affiliated with or endorsed by Blizzard.", FontBadge, w), Font: FontBadge, Color: T.Text3})
	y += lineH(FontBadge) + 8
	return O, H, y
}

// talentTree draws one tree: edges, gates, nodes.
func talentTree(m Measurer, t buildlab.RTree, a buildlab.RAlloc, x0, y0, w float64, st UIState) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	if len(t.Nodes) == 0 {
		return O, H, 0
	}
	minC, maxC, minR, maxR := math.MaxInt32, -1, math.MaxInt32, -1
	var shown []*buildlab.RNode
	for _, n := range t.Nodes {
		if len(n.Opts) > 0 { // nodes with no talent text belong to other specs
			shown = append(shown, n)
		}
	}
	t.Nodes = shown
	if len(t.Nodes) == 0 {
		return O, H, 0
	}
	for _, n := range t.Nodes {
		minC, maxC = min(minC, n.Col), max(maxC, n.Col)
		minR, maxR = min(minR, n.Row), max(maxR, n.Row)
	}
	cols := float64(maxC - minC + 1)
	cell := math.Min(56, (w-8)/cols)
	node := math.Min(36, cell*0.72)
	rowH := math.Max(cell, 50)
	ox := x0 + (w-cols*cell)/2
	// Rows below a gate get extra room for the gate's label.
	const gateGap = 24.0
	rowTop := func(row int) float64 {
		y := y0 + 16 + float64(row-minR)*rowH
		for _, g := range t.Gates {
			if g.Row >= minR && g.Row < maxR && row > g.Row {
				y += gateGap
			}
		}
		return y
	}
	pos := func(n *buildlab.RNode) (float64, float64) {
		return ox + (float64(n.Col-minC)+0.5)*cell, rowTop(n.Row) + rowH/2
	}
	byID := map[int]*buildlab.RNode{}
	for _, n := range t.Nodes {
		byID[n.ID] = n
	}
	full := func(n *buildlab.RNode) bool { return a.Rank[n.ID] >= n.Max }
	reach := func(n *buildlab.RNode) bool {
		in := 0
		for _, p := range n.After {
			if q := byID[p]; q != nil {
				in++
				if full(q) {
					return true
				}
			}
		}
		return in == 0
	}
	h := rowTop(maxR) + rowH + 8 - y0
	O = append(O, Op{Kind: OpRoundRect, X: x0, Y: y0, W: w, H: h, Radius: 14, Fill: Mix(0x000000, T.CardBg, 0.25), Border: T.Divider, HasBorder: true})
	// Gates: a dashed rule above the gated row with the points needed.
	for _, g := range t.Gates {
		if g.Row < minR || g.Row >= maxR {
			continue
		}
		gy := rowTop(g.Row+1) - gateGap/2 - 2
		got := t.Spent(a, g.Row+1)
		c := T.Text3
		if got >= g.Points {
			c = T.Success
		}
		for gx := x0 + 12; gx < x0+w-12; gx += 10 {
			O = append(O, Op{Kind: OpLine, X: gx, Y: gy, W: 5, H: 1, Fill: Mix(c, T.CardBg, 0.6)})
		}
		lbl := fmt.Sprintf("%d / %d points to unlock", min(got, g.Points), g.Points)
		lw := m.Width(lbl, FontBadge) + 12
		O = append(O, Op{Kind: OpRoundRect, X: x0 + (w-lw)/2, Y: gy - 9, W: lw, H: 18, Radius: 9, Fill: T.CardBg, Border: Mix(c, T.CardBg, 0.5), HasBorder: true},
			Op{Kind: OpText, X: x0 + (w-lw)/2 + 6, Y: gy - 9 + (18-lineH(FontBadge))/2, Text: lbl, Font: FontBadge, Color: c})
	}
	// Edges.
	for _, n := range t.Nodes {
		for _, u := range n.Unlocks {
			c := byID[u]
			if c == nil {
				continue
			}
			ax, ay := pos(n)
			bx, by := pos(c)
			col := Mix(T.Text3, T.CardBg, 0.5)
			if full(n) && a.Rank[c.ID] > 0 {
				col = TokBrandAfkPurple
			} else if full(n) {
				col = Mix(TokBrandAfkPurple, T.CardBg, 0.6)
			}
			O = append(O, Op{Kind: OpStroke, X: 0, Y: 0, W: 2, Color: col, Pts: []float64{ax, ay + node/2, bx, by - node/2}})
		}
	}
	// Nodes.
	for _, n := range t.Nodes {
		cx, cy := pos(n)
		r := a.Rank[n.ID]
		avail := reach(n) && r < n.Max
		gateOK := true
		for _, g := range t.Gates {
			if n.Row > g.Row && t.Spent(a, g.Row+1) < g.Points {
				gateOK = false
			}
		}
		fill, border, txt := Mix(0x000000, T.CardBg, 0.4), Mix(T.Text3, T.CardBg, 0.5), T.Text3
		switch {
		case r > 0 && r >= n.Max:
			fill, border, txt = Mix(TokBrandAfkPurple, T.CardBg, 0.75), TokBrandAfkPurple, TokBrandCloudWhite
		case r > 0:
			fill, border, txt = Mix(TokBrandAfkPurple, T.CardBg, 0.35), TokBrandAfkPurple, T.Text
		case avail && gateOK:
			fill, border, txt = Mix(0xFFFFFF, T.CardBg, 0.06), Mix(T.AccentSoft, T.CardBg, 0.7), T.Text
		}
		rad := node / 2 // passive: round
		if n.Type == "ACTIVE" {
			rad = 7
		} else if n.Type == "CHOICE" {
			rad = 11
		}
		nx, ny := cx-node/2, cy-node/2
		O = append(O, Op{Kind: OpRoundRect, X: nx, Y: ny, W: node, H: node, Radius: rad, Fill: fill, Border: border, HasBorder: true})
		tip := func(o int) string {
			if o >= len(n.Opts) {
				return fmt.Sprintf("Talent %d", n.ID)
			}
			op := n.Opts[o]
			desc := ""
			if len(op.Desc) > 0 {
				desc = op.Desc[min(max(r-1, 0), len(op.Desc)-1)]
			}
			return strings.TrimSpace(fmt.Sprintf("%s (%d/%d). %s", op.Name, r, n.Max, desc))
		}
		if n.Type == "CHOICE" && len(n.Opts) >= 2 {
			ch := a.Choice[n.ID]
			O = append(O, Op{Kind: OpLine, X: cx, Y: ny + 5, W: 1, H: node - 10, Fill: border})
			for side := 0; side < 2; side++ {
				hx := nx + float64(side)*node/2
				lbl := initials(n.Opts[side].Name)
				c := txt
				if r > 0 && ch != side {
					c = T.Text3
				}
				O = append(O, Op{Kind: OpText, X: hx + (node/2-m.Width(lbl, FontBadge))/2, Y: cy - lineH(FontBadge)/2, Text: lbl, Font: FontBadge, Color: c})
				H = append(H, Hit{X: hx, Y: ny, W: node / 2, H: node, Action: ActLab, URL: fmt.Sprintf("tal:%d:%d", n.ID, side), Key: true, Tip: tip(side)})
			}
		} else {
			lbl := initials(nodeLabel(n))
			O = append(O, Op{Kind: OpText, X: cx - m.Width(lbl, FontBadge)/2, Y: cy - lineH(FontBadge)/2, Text: lbl, Font: FontBadge, Color: txt})
			H = append(H, Hit{X: nx, Y: ny, W: node, H: node, Action: ActLab, URL: fmt.Sprintf("tal:%d:0", n.ID), Key: true, Tip: tip(0)})
		}
		if n.Max > 1 || r > 0 {
			rl := fmt.Sprintf("%d/%d", r, n.Max)
			rw := m.Width(rl, FontBadge) + 8
			O = append(O, Op{Kind: OpRoundRect, X: cx - rw/2, Y: ny + node - 6, W: rw, H: 14, Radius: 7, Fill: T.CardBg, Border: border, HasBorder: true},
				Op{Kind: OpText, X: cx - rw/2 + 4, Y: ny + node - 6 + (14-lineH(FontBadge))/2, Text: rl, Font: FontBadge, Color: txt})
		}
	}
	return O, H, h
}

func nodeLabel(n *buildlab.RNode) string {
	if len(n.Opts) > 0 {
		return n.Opts[0].Name
	}
	return "?"
}

// initials: "Rejuvenating Wind" -> "RW" (node faces; the full name and
// description are the node's tooltip).
func initials(name string) string {
	var b strings.Builder
	for _, f := range strings.Fields(name) {
		r := []rune(f)
		if len(r) > 0 && (r[0] >= 'A' && r[0] <= 'Z' || r[0] >= 'a' && r[0] <= 'z') {
			b.WriteRune(r[0])
		}
		if b.Len() >= 2 {
			break
		}
	}
	s := strings.ToUpper(b.String())
	if s == "" {
		return "•"
	}
	return s
}
