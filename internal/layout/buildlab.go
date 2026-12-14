package layout

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/buildlab"
)

// Build Lab page (ADR-0023): a workspace for the selected game's tools, My
// Builds across every game, compare, share and import. Discover it. Build
// it. Share it. Play it.

// LabViews in tab order.
var LabViews = []struct{ ID, Label string }{{"edit", "Workspace"}, {"library", "My Builds"}, {"creators", "Creator builds"}, {"import", "Import"}}

func buildBuildLab(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	s := st.Lab
	if s == nil {
		s = &LabState{}
	}
	if b.ClassBuilds != nil && (b.ClassBuilds.Edition == "WoW Forever" || b.GameKey == buildlab.ForeverKey) {
		st.LabTop = b.ClassBuilds
	}
	s.OnScreen = b.GameKey
	if s.Tool == "loadout" {
		// The picked game's own published loadouts (audit P0-2: another
		// game's briefing gave none).
		switch {
		case s.Src != nil && SameGame(s.Src.GameKey, s.Game.Key):
			s.Picks = gunsmithPicks(*s.Src, now)
		case s.Game.Key == "" || SameGame(b.GameKey, s.Game.Key):
			s.Picks = gunsmithPicks(b, now)
		default:
			s.Picks = nil
		}
	}
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 14
	tf := Font{Size: 22, Line: 28, Weight: 800}
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Build Lab", Font: tf, Color: T.Text})
	if inner > 520 {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad + m.Width("Build Lab", tf) + 12, Y: y + 7, Text: "Discover it. Build it. Share it. Play it.", Font: FontSmall, Color: T.Text2})
	}
	// Game selector (right).
	gname := s.Game.Name
	if gname == "" {
		gname = "Pick a game"
	}
	gl := trimTo(m, gname, FontSmallB, 220) + "  ▾"
	gw := m.Width(gl, FontSmallB) + 24
	gx := pad + inner - gw
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: gx, Y: y - 2, W: gw, H: 30, Radius: 15, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.18), Border: T.Divider, HasBorder: true},
		Op{Kind: OpText, X: gx + 12, Y: y - 2 + (30-lineH(FontSmallB))/2, Text: gl, Font: FontSmallB, Color: T.Text})
	L.Hits = append(L.Hits, Hit{X: gx, Y: y - 2, W: gw, H: 30, Action: ActLab, URL: "pickgame", Key: true, Tip: "Change game"})
	y += 38
	// View tabs.
	tx := pad
	for _, v := range LabViews {
		f := FontSmallB
		tw := m.Width(v.Label, f) + 24
		sel := s.View == v.ID || (v.ID == "library" && s.View == "compare") || (v.ID == "edit" && s.View == "share")
		col := T.Text2
		if sel {
			col = T.Text
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: 30, Radius: 15, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.45)})
		}
		L.Header = append(L.Header, Op{Kind: OpText, X: tx + 12, Y: y + (30-lineH(f))/2, Text: v.Label, Font: f, Color: col})
		L.Hits = append(L.Hits, Hit{X: tx, Y: y, W: tw, H: 30, Action: ActLab, URL: "view:" + v.ID, Key: true, Tip: v.Label})
		tx += tw + 6
	}
	nb := "+ New build"
	nw := m.Width(nb, FontSmallB) + 24
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: pad + inner - nw, Y: y, W: nw, H: 30, Radius: 15, Fill: TokBrandAfkPurple},
		Op{Kind: OpText, X: pad + inner - nw + 12, Y: y + (30-lineH(FontSmallB))/2, Text: nb, Font: FontSmallB, Color: 0xFFFFFF})
	L.Hits = append(L.Hits, Hit{X: pad + inner - nw, Y: y, W: nw, H: 30, Action: ActLab, URL: "new", Key: true, Tip: "Start a new build"})
	y += 42
	headerH := y
	var O []Op
	var H []Hit
	var h float64
	switch s.View {
	case "library":
		O, H, h = labLibrary(m, s, st, pad, inner, now)
	case "compare":
		O, H, h = labCompare(m, s, st, pad, inner)
	case "share":
		O, H, h = labShare(m, s, st, pad, inner)
	case "import":
		O, H, h = labImport(m, s, st, pad, inner)
	case "creators":
		O, H, h = labCreators(m, s, st, pad, inner)
	default:
		O, H, h = labWorkspace(m, s, st, pad, inner)
	}
	for i := range H {
		H[i].InContent = true
	}
	L.Content = O
	L.Hits = append(L.Hits, H...)
	L.ContentH = h + 16
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	if s.PickGame {
		labGamePicker(&L, m, s, gx+gw, headerH-80, width)
	}
	if s.Notice != "" {
		nw := m.Width(s.Notice, FontSmallB) + 28
		L.Top = append(L.Top, Op{Kind: OpRoundRect, X: (width - nw) / 2, Y: total - 52, W: nw, H: 32, Radius: 16, Fill: Mix(T.Success, T.PanelBg, 0.3)},
			Op{Kind: OpText, X: (width-nw)/2 + 14, Y: total - 52 + (32-lineH(FontSmallB))/2, Text: s.Notice, Font: FontSmallB, Color: T.Text})
	}
	return L
}

func labGamePicker(L *Layout, m Measurer, s *LabState, right, y, width float64) {
	T := Theme
	w := 280.0
	x := right - w
	n := len(s.Games)
	if n > 12 {
		n = 12
	}
	h := float64(n)*34 + 12
	L.Top = append(L.Top, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true})
	var hits []Hit
	for i, g := range s.Games[:n] {
		gy := y + 6 + float64(i)*34
		col := T.Text
		if g.Key == s.Game.Key {
			L.Top = append(L.Top, Op{Kind: OpRoundRect, X: x + 6, Y: gy, W: w - 12, H: 32, Radius: 8, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.35)})
		}
		nw := w - 40
		if g.Soon {
			col = T.Text2
			sw := m.Width("Coming soon", FontBadge)
			nw -= sw + 10
			L.Top = append(L.Top, Op{Kind: OpText, X: x + w - 16 - sw, Y: gy + (32-lineH(FontBadge))/2, Text: "Coming soon", Font: FontBadge, Color: T.Text3})
		}
		L.Top = append(L.Top, Op{Kind: OpText, X: x + 16, Y: gy + (32-lineH(FontSmall))/2, Text: trimTo(m, g.Name, FontSmall, nw), Font: FontSmall, Color: col})
		hits = append(hits, Hit{X: x + 6, Y: gy, W: w - 12, H: 32, Action: ActLab, URL: "game:" + g.Key, Key: true, Tip: g.Name})
	}
	L.Hits = append(hits, L.Hits...)
}

// field box: a text/number input (focused one is editable).
func labInput(m Measurer, s *LabState, st UIState, id, label, value, hint, unit string, x, y, w float64) ([]Op, Hit, float64) {
	T := Theme
	var O []Op
	O = append(O, Op{Kind: OpText, X: x, Y: y, Text: label, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 4
	bh := 34.0
	focus := s.Field == id && st.SearchFocus
	border := T.Divider
	if focus {
		border = TokBrandAfkPurple
	}
	O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: bh, Radius: 8, Fill: Mix(0x000000, T.CardBg, 0.25), Border: border, HasBorder: true})
	f := FontBody
	tx := x + 10
	switch {
	case value == "" && !focus:
		O = append(O, Op{Kind: OpText, X: tx, Y: y + (bh-lineH(f))/2, Text: trimTo(m, hint, f, w-20), Font: f, Color: T.Text3})
	case focus:
		O = append(O, editLines(m, value, []string{trimTo(m, value, f, w-50)}, []int{0}, tx, y+(bh-lineH(f))/2, f, st.Sel, true, T.CardBg)...)
		if value == "" {
			O = append(O, Op{Kind: OpRoundRect, X: tx + 1, Y: y + 9, W: 1.5, H: bh - 18, Fill: TokBrandAfkPurple})
		}
	default:
		O = append(O, Op{Kind: OpText, X: tx, Y: y + (bh-lineH(f))/2, Text: trimTo(m, value, f, w-50), Font: f, Color: T.Text})
	}
	if unit != "" {
		O = append(O, Op{Kind: OpText, X: x + w - 10 - m.Width(unit, FontSmall), Y: y + (bh-lineH(FontSmall))/2, Text: unit, Font: FontSmall, Color: T.Text2})
	}
	return O, Hit{X: x, Y: y, W: w, H: bh, Action: ActLabField, URL: id, Key: true, Tip: label}, lineH(FontSmall) + 4 + bh
}

func statusBadge(status string) (string, Color) {
	switch status {
	case buildlab.Valid:
		return "Ready to use", Theme.Success
	case buildlab.Incompatible:
		return "Needs a fix", Theme.Danger
	}
	return "Incomplete", Theme.Warning
}

// labWorkspace: tools for the game, the editor and the live results.
func labWorkspace(m Measurer, s *LabState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	if s.Game.Key == "" {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Pick a game (top right) to see its tools.", Font: FontBody, Color: T.Text2})
		return O, H, 30
	}
	if s.Game.Soon {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Build Lab for " + trimTo(m, s.Game.Name, FontHeadline, w-160) + " is coming soon.", Font: FontHeadline, Color: T.Text})
		O = append(O, Op{Kind: OpText, X: pad, Y: y + 28, Text: "For now it's ready for Call of Duty and WoW Forever.", Font: FontSmall, Color: T.Text2})
		return O, H, 60
	}
	tools := s.Tools()
	// Tool chips.
	x := pad
	for _, t := range tools {
		f := FontSmallB
		label := t.Name
		if t.Pending != "" {
			label += " · soon"
		}
		tw := m.Width(label, f) + 22
		if x+tw > pad+w {
			x = pad
			y += 34
		}
		sel := t.ID == s.Tool
		fill, col := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
		if sel {
			fill, col = Mix(TokBrandAfkPurple, T.CardBg, 0.45), T.Text
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: 28, Radius: 14, Fill: fill, Border: T.Divider, HasBorder: !sel},
			Op{Kind: OpText, X: x + 11, Y: y + (28-lineH(f))/2, Text: label, Font: f, Color: col})
		H = append(H, Hit{X: x, Y: y, W: tw, H: 28, Action: ActLab, URL: "tool:" + t.ID, Key: true, Tip: t.Desc})
		x += tw + 6
	}
	y += 40
	t := buildlab.Tools[s.Tool]
	if t == nil {
		return O, H, y
	}
	// Tool header.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: t.Name, Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 2
	for _, ln := range Wrap(m, t.Desc, FontSmall, w, 2) {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y + 2, Text: trimTo(m, "Data: "+t.Provenance, FontBadge, w), Font: FontBadge, Color: T.Text3})
	y += lineH(FontBadge) + 12
	if t.Pending != "" {
		ph := 0.0
		lines := Wrap(m, t.Pending, FontSmall, w-28, 3)
		ph = float64(len(lines))*lineH(FontSmall) + 20
		O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: w, H: ph, Radius: 10, Fill: Mix(T.Warning, T.CardBg, 0.1), Border: Mix(T.Warning, T.CardBg, 0.4), HasBorder: true})
		for i, ln := range lines {
			O = append(O, Op{Kind: OpText, X: pad + 14, Y: y + 10 + float64(i)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text})
		}
		y += ph + 12
	}
	// Two columns when wide: editor left, results right.
	wide := w >= 640 && t.ID != buildlab.RetailToolID && t.ID != buildlab.GearToolID && t.ID != buildlab.ForeverTalentToolID && t.ID != "loadout"
	ew := w
	if wide {
		ew = w*0.62 - 8
	}
	ey := y
	// Build name and mode.
	ops, hit, hh := labInput(m, s, st, "name", "Build name", s.Draft.Name, "Name your build", "", pad, ey, ew)
	O = append(O, ops...)
	H = append(H, hit)
	ey += hh + 10
	if len(s.Game.Modes) > 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: ey, Text: "Mode", Font: FontSmall, Color: T.Text2})
		ey += lineH(FontSmall) + 4
		mx := pad
		for _, md := range s.Game.Modes {
			tw := m.Width(md, FontSmallB) + 20
			sel := s.Draft.Mode == md
			fill := Mix(0xFFFFFF, T.CardBg, 0.04)
			if sel {
				fill = Mix(TokBrandAfkPurple, T.CardBg, 0.45)
			}
			O = append(O, Op{Kind: OpRoundRect, X: mx, Y: ey, W: tw, H: 26, Radius: 13, Fill: fill, Border: T.Divider, HasBorder: !sel},
				Op{Kind: OpText, X: mx + 10, Y: ey + (26-lineH(FontSmallB))/2, Text: md, Font: FontSmallB, Color: T.Text})
			H = append(H, Hit{X: mx, Y: ey, W: tw, H: 26, Action: ActLab, URL: "mode:" + md, Key: true, Tip: md})
			mx += tw + 6
		}
		ey += 36
	}
	if t.ID == buildlab.ForeverTalentToolID {
		to, th, ny := labForever(m, s, st, pad, ey, ew)
		O = append(O, to...)
		H = append(H, th...)
		ey = ny
	} else if t.ID == buildlab.GearToolID {
		to, th, ny := labGear(m, s, st, pad, ey, ew)
		O = append(O, to...)
		H = append(H, th...)
		ey = ny
	} else if t.ID == buildlab.RetailToolID {
		to, th, ny := labTalents(m, s, st, pad, ey, ew)
		O = append(O, to...)
		H = append(H, th...)
		ey = ny
	} else {
		fs := t.Fields(s.Game.Key, s.Draft.Config)
		if t.ID == "loadout" {
			// The Gunsmith for the gun; the rest of the loadout below it.
			to, th, ny := labGunsmith(m, s, st, pad, ey, ew)
			O = append(O, to...)
			H = append(H, th...)
			ey = ny + 8
			var rest []buildlab.Field
			for _, f := range fs {
				if f.ID != "weapon" && !strings.HasPrefix(f.ID, "gs.") {
					rest = append(rest, f)
				}
			}
			fs = rest
		}
		// Fields by group.
		group := ""
		col := 0
		half := (ew - 10) / 2
		rowH := 0.0
		flush := func() {
			if col != 0 {
				ey += rowH + 10
				col, rowH = 0, 0
			}
		}
		for _, f := range fs {
			if f.Group != group {
				flush()
				group = f.Group
				O = append(O, Op{Kind: OpText, X: pad, Y: ey + 4, Text: strings.ToUpper(group), Font: Font{Size: 11, Line: 14, Weight: 800, Tracking: 1.2}, Color: Mix(TokBrandAfkPurple, T.Text2, 0.35)})
				ey += 24
			}
			if f.Kind == "multi" {
				flush()
				O = append(O, Op{Kind: OpText, X: pad, Y: ey, Text: f.Label, Font: FontSmall, Color: T.Text2})
				ey += lineH(FontSmall) + 6
				// The picks, in order, as slots.
				n := int(f.Max)
				sw := (ew - float64(n-1)*8) / float64(n)
				picked := map[string]int{}
				for i := 1; i <= n; i++ {
					v := s.Draft.Config[fmt.Sprintf("%s.%d", f.ID, i)]
					sx := pad + float64(i-1)*(sw+8)
					fill, border := Mix(0x000000, T.CardBg, 0.25), T.Divider
					if v != "" {
						picked[v] = i
						fill, border = Mix(TokBrandAfkPurple, T.CardBg, 0.3), Mix(TokBrandAfkPurple, T.CardBg, 0.6)
					}
					O = append(O, Op{Kind: OpRoundRect, X: sx, Y: ey, W: sw, H: 48, Radius: 10, Fill: fill, Border: border, HasBorder: true},
						Op{Kind: OpText, X: sx + 10, Y: ey + 6, Text: fmt.Sprint(i), Font: FontBadge, Color: T.Text3})
					if v != "" {
						O = append(O, Op{Kind: OpText, X: sx + 10, Y: ey + 22, Text: trimTo(m, v, FontBodyB(), sw-20), Font: FontBodyB(), Color: T.Text})
						H = append(H, Hit{X: sx, Y: ey, W: sw, H: 48, Action: ActLab, URL: "multi:" + f.ID + "=" + v, Key: true, Tip: "Remove " + v})
					}
				}
				ey += 60
				cx := pad
				for _, opt := range f.Options {
					tw := m.Width(opt, FontSmall) + 18
					if cx+tw > pad+ew {
						cx = pad
						ey += 30
					}
					fill, c := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
					if picked[opt] > 0 {
						fill, c = Mix(TokBrandAfkPurple, T.CardBg, 0.5), T.Text
					}
					O = append(O, Op{Kind: OpRoundRect, X: cx, Y: ey, W: tw, H: 26, Radius: 13, Fill: fill, Border: T.Divider, HasBorder: picked[opt] == 0},
						Op{Kind: OpText, X: cx + 9, Y: ey + (26-lineH(FontSmall))/2, Text: opt, Font: FontSmall, Color: c})
					H = append(H, Hit{X: cx, Y: ey, W: tw, H: 26, Action: ActLab, URL: "multi:" + f.ID + "=" + opt, Key: true, Tip: opt})
					cx += tw + 6
				}
				ey += 38
				continue
			}
			if f.Kind == "choice" {
				flush()
				O = append(O, Op{Kind: OpText, X: pad, Y: ey, Text: f.Label, Font: FontSmall, Color: T.Text2})
				ey += lineH(FontSmall) + 4
				cx := pad
				for _, opt := range f.Options {
					tw := m.Width(opt, FontSmall) + 18
					if cx+tw > pad+ew {
						cx = pad
						ey += 30
					}
					sel := s.Draft.Config[f.ID] == opt
					fill, c := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
					if sel {
						fill, c = Mix(TokBrandAfkPurple, T.CardBg, 0.5), T.Text
					}
					O = append(O, Op{Kind: OpRoundRect, X: cx, Y: ey, W: tw, H: 26, Radius: 13, Fill: fill, Border: T.Divider, HasBorder: !sel},
						Op{Kind: OpText, X: cx + 9, Y: ey + (26-lineH(FontSmall))/2, Text: opt, Font: FontSmall, Color: c})
					H = append(H, Hit{X: cx, Y: ey, W: tw, H: 26, Action: ActLab, URL: "choice:" + f.ID + "=" + opt, Key: true, Tip: f.Label + ": " + opt})
					cx += tw + 6
				}
				ey += 36
				continue
			}
			fx := pad + float64(col)*(half+10)
			lbl := f.Label
			if f.Required {
				lbl += " *"
			}
			ops, hit, hh := labInput(m, s, st, f.ID, lbl, s.Draft.Config[f.ID], f.Hint, f.Unit, fx, ey, half)
			O = append(O, ops...)
			H = append(H, hit)
			rowH = math.Max(rowH, hh)
			col++
			if col == 2 {
				ey += rowH + 10
				col, rowH = 0, 0
			}
		}
		flush()
	}
	// Results / status card.
	ry := y
	rx := pad
	rw := w
	if wide {
		rx, rw = pad+ew+16, w-ew-16
	} else {
		ry = ey + 6
	}
	status, notes := t.Validate(s.Game.Key, s.Draft.Config)
	res := t.Results(s.Game.Key, s.Draft.Config)
	O = append(O, Op{Kind: OpRoundRect, X: rx, Y: ry, W: rw, H: 0, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true})
	ci := len(O) - 1
	cy := ry + 14
	lbl, sc := statusBadge(status)
	cw := m.Width(lbl, FontBadge) + 14
	O = append(O, Op{Kind: OpRoundRect, X: rx + 14, Y: cy, W: cw, H: 20, Radius: 10, Fill: Mix(sc, T.CardBg, 0.2)},
		Op{Kind: OpText, X: rx + 21, Y: cy + 2, Text: lbl, Font: FontBadge, Color: sc})
	cy += 30
	for _, r := range res {
		vf := FontBodyB()
		if r.Emph {
			vf = Font{Size: 20, Line: 26, Weight: 800}
		}
		O = append(O, Op{Kind: OpText, X: rx + 14, Y: cy, Text: r.Label, Font: FontSmall, Color: T.Text2})
		cy += lineH(FontSmall)
		for _, ln := range Wrap(m, r.Value, vf, rw-28, 2) {
			O = append(O, Op{Kind: OpText, X: rx + 14, Y: cy, Text: ln, Font: vf, Color: T.Text})
			cy += lineH(vf)
		}
		cy += 8
	}
	if len(res) == 0 && t.Pending == "" {
		for _, ln := range Wrap(m, "Results appear as you fill in the fields.", FontSmall, rw-28, 2) {
			O = append(O, Op{Kind: OpText, X: rx + 14, Y: cy, Text: ln, Font: FontSmall, Color: T.Text2})
			cy += lineH(FontSmall)
		}
		cy += 6
	}
	for _, n := range notes {
		for _, ln := range Wrap(m, n, FontSmall, rw-28, 3) {
			O = append(O, Op{Kind: OpText, X: rx + 14, Y: cy, Text: ln, Font: FontSmall, Color: sc})
			cy += lineH(FontSmall)
		}
		cy += 4
	}
	if s.Draft.Source != nil {
		src := "From " + firstNonEmptyS(s.Draft.Source.Creator, "a shared build")
		if s.Draft.Source.Kind == "recommended" {
			src = "From " + firstNonEmptyS(s.Draft.Source.Creator, "a guide") + " (recommended in AFKed)"
		}
		for _, ln := range Wrap(m, src+". Your changes save as your own copy.", FontSmall, rw-28, 3) {
			O = append(O, Op{Kind: OpText, X: rx + 14, Y: cy + 4, Text: ln, Font: FontSmall, Color: T.AccentSoft})
			cy += lineH(FontSmall)
		}
		if s.Draft.Source.URL != "" {
			O = append(O, Op{Kind: OpText, X: rx + 14, Y: cy + 6, Text: "Open the original →", Font: FontSmallB, Color: T.AccentSoft})
			H = append(H, Hit{X: rx + 10, Y: cy + 2, W: 150, H: 24, Action: ActOpen, Index: -1, URL: s.Draft.Source.URL, Tip: "Open the original"})
			cy += 26
		}
		cy += 8
	}
	cy += 6
	O[ci].H = cy - ry
	bottom := math.Max(ey, cy)
	if !wide {
		bottom = cy
	}
	bottom += 12
	// Action bar.
	acts := []struct{ cmd, label string }{{"save", "Save"}, {"share", "Share"}, {"dup", "Duplicate"}, {"undo", "Undo"}, {"redo", "Redo"}, {"reset", "Reset"}}
	ax := pad
	for i, a := range acts {
		tw := m.Width(a.label, FontSmallB) + 26
		fill, c := Mix(0xFFFFFF, T.CardBg, 0.05), T.Text
		if i == 0 {
			fill = TokBrandAfkPurple
		}
		dis := (a.cmd == "undo" && len(s.Undo) == 0) || (a.cmd == "redo" && len(s.Redo) == 0)
		if dis {
			c = T.Text3
		}
		O = append(O, Op{Kind: OpRoundRect, X: ax, Y: bottom, W: tw, H: 32, Radius: 16, Fill: fill},
			Op{Kind: OpText, X: ax + 13, Y: bottom + (32-lineH(FontSmallB))/2, Text: a.label, Font: FontSmallB, Color: c})
		if !dis {
			H = append(H, Hit{X: ax, Y: bottom, W: tw, H: 32, Action: ActLab, URL: a.cmd, Key: true, Tip: a.label})
		}
		ax += tw + 6
	}
	if s.Dirty {
		O = append(O, Op{Kind: OpText, X: ax + 6, Y: bottom + 8, Text: "Unsaved changes", Font: FontSmall, Color: T.Warning})
	}
	return O, H, bottom + 44
}

func firstNonEmptyS(xs ...string) string {
	for _, x := range xs {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

// labLibrary: My Builds, every game.
func labLibrary(m Measurer, s *LabState, st UIState, pad, w float64, now time.Time) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	lib := buildlab.Library{Builds: st.LabLibrary}
	game := s.Game.Key
	if s.LibAll || game == "" {
		game = ""
	}
	list := lib.Filter(s.LibQuery, game, s.FavOnly)
	// Filters.
	fx := pad
	for _, c := range []struct {
		cmd, label string
		on         bool
	}{{"lib:all", "All games", game == ""}, {"lib:fav", "★ Favorites", s.FavOnly}} {
		tw := m.Width(c.label, FontSmallB) + 22
		fill := Mix(0xFFFFFF, T.CardBg, 0.04)
		if c.on {
			fill = Mix(TokBrandAfkPurple, T.CardBg, 0.45)
		}
		O = append(O, Op{Kind: OpRoundRect, X: fx, Y: y, W: tw, H: 28, Radius: 14, Fill: fill, Border: T.Divider, HasBorder: !c.on},
			Op{Kind: OpText, X: fx + 11, Y: y + (28-lineH(FontSmallB))/2, Text: c.label, Font: FontSmallB, Color: T.Text})
		H = append(H, Hit{X: fx, Y: y, W: tw, H: 28, Action: ActLab, URL: c.cmd, Key: true, Tip: c.label})
		fx += tw + 6
	}
	ops, hit, _ := labInput(m, s, st, "libq", "", s.LibQuery, "Search your builds", "", fx+8, y-18, pad+w-fx-8)
	O = append(O, ops...)
	H = append(H, hit)
	y += 44
	if s.CmpA != "" {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Comparing: pick a second build (⇄).", Font: FontSmallB, Color: T.AccentSoft})
		y += 24
	}
	if len(list) == 0 {
		msg := "No builds yet. Make one in the Workspace, import a code, or open a recommended build from Catch Up."
		if s.LibQuery != "" {
			msg = "Nothing matches that search."
		}
		for _, ln := range Wrap(m, msg, FontBody, w, 3) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
		return O, H, y + 8
	}
	for _, b := range list {
		rh := 66.0
		border := T.Divider
		if b.ID == s.CmpA {
			border = TokBrandAfkPurple
		}
		O = append(O, xcard(pad, y, w, rh, T.CardBg, border))
		t := buildlab.Tools[b.Tool]
		tn := b.Tool
		if t != nil {
			tn = t.Name
		}
		O = append(O, buildIcon(pad+12, y+13, 40, b)...)
		O = append(O, Op{Kind: OpText, X: pad + 64, Y: y + 11, Text: trimTo(m, b.Name, FontBodyB(), w-340), Font: FontBodyB(), Color: T.Text})
		meta := firstNonEmptyS(b.GameName, b.Game) + " · " + tn
		if b.Mode != "" {
			meta += " · " + b.Mode
		}
		if b.Source != nil && b.Source.Creator != "" {
			meta += " · by " + b.Source.Creator
		}
		meta += " · " + briefing.Ago(b.Updated, now)
		O = append(O, Op{Kind: OpText, X: pad + 64, Y: y + 34, Text: trimTo(m, meta, FontSmall, w-340), Font: FontSmall, Color: T.Text2})
		lbl, sc := statusBadge(b.Status)
		bw := m.Width(lbl, FontBadge) + 14
		O = append(O, Op{Kind: OpRoundRect, X: pad + w - 250, Y: y + 22, W: bw, H: 20, Radius: 10, Fill: Mix(sc, T.CardBg, 0.2)},
			Op{Kind: OpText, X: pad + w - 243, Y: y + 24, Text: lbl, Font: FontBadge, Color: sc})
		// Actions: star, compare, duplicate, delete.
		ax := pad + w - 140
		star := "☆"
		if b.Favorite {
			star = "★"
		}
		for _, a := range []struct{ cmd, label, tip string }{{"fav:" + b.ID, star, "Favorite"}, {"cmp:" + b.ID, "⇄", "Compare"}, {"del:" + b.ID, "✕", "Delete"}} {
			col := T.Text2
			if a.label == "★" {
				col = 0xF5B83D
			}
			O = append(O, Op{Kind: OpText, X: ax + 8, Y: y + 22, Text: a.label, Font: FontBodyB(), Color: col})
			H = append(H, Hit{X: ax, Y: y + 14, W: 32, H: 36, Action: ActLab, URL: a.cmd, Key: true, Tip: a.tip})
			ax += 40
		}
		H = append(H, Hit{X: pad, Y: y, W: w - 150, H: rh, Action: ActLab, URL: "open:" + b.ID, Key: true, Tip: "Open in the Workspace"})
		y += rh + 8
		if s.ConfirmOpen == b.ID {
			O = append(O, xcard(pad, y-4, w, 68, Mix(TokAccent, T.CardBg, 0.1), Mix(TokAccent, T.CardBg, 0.5)),
				Op{Kind: OpText, X: pad + 14, Y: y + 8, Text: trimTo(m, "Your current build has unsaved changes. Save it first?", FontSmall, w-28), Font: FontSmall, Color: T.Text})
			// Save / Discard / Cancel (audit v0.86 P0-4), on their own row.
			bx := pad + 14
			by := y + 30
			for _, a := range []struct {
				label, cmd, tip string
				col             Color
			}{
				{"Save and open", "opensave:" + b.ID, "Save your changes to My Builds, then open " + b.Name, TokBrandAfkPurple},
				{"Discard and open", "openok:" + b.ID, "Your unsaved changes are lost", T.Danger},
				{"Keep editing", "openno", "Go back to your build", T.Text2},
			} {
				bw := m.Width(a.label, FontSmallB) + 20
				O = append(O, Op{Kind: OpRoundRect, X: bx, Y: by, W: bw, H: 28, Radius: 14, Fill: Mix(a.col, T.CardBg, 0.18)},
					Op{Kind: OpText, X: bx + 10, Y: by + (28-lineH(FontSmallB))/2, Text: a.label, Font: FontSmallB, Color: a.col})
				H = append(H, Hit{X: bx, Y: by, W: bw, H: 28, Action: ActLab, URL: a.cmd, Key: true, Tip: a.tip})
				bx += bw + 8
			}
			y += 72
		}
		if s.ConfirmDel == b.ID {
			O = append(O, xcard(pad, y-4, w, 44, Mix(T.Danger, T.CardBg, 0.1), Mix(T.Danger, T.CardBg, 0.5)),
				Op{Kind: OpText, X: pad + 14, Y: y + 8, Text: "Delete “" + trimTo(m, b.Name, FontSmall, 220) + "”? This can't be undone.", Font: FontSmall, Color: T.Text})
			O = append(O, Op{Kind: OpText, X: pad + w - 150, Y: y + 8, Text: "Delete", Font: FontSmallB, Color: T.Danger}, Op{Kind: OpText, X: pad + w - 80, Y: y + 8, Text: "Keep", Font: FontSmallB, Color: T.Text2})
			H = append(H, Hit{X: pad + w - 156, Y: y, W: 64, H: 32, Action: ActLab, URL: "delok:" + b.ID, Key: true, Tip: "Delete"}, Hit{X: pad + w - 86, Y: y, W: 60, H: 32, Action: ActLab, URL: "delno", Key: true, Tip: "Keep"})
			y += 48
		}
	}
	return O, H, y
}

// labToolIcon: a small original glyph per tool.
// buildIcon: a saved build's icon: its tool's shape, on its class's
// colour when it has one (audit 2026-12-14 P2: My Builds all looked alike).
func buildIcon(x, y, s float64, b buildlab.Build) []Op {
	ops := labToolIcon(x, y, s, b.Tool)
	cls := b.Config["class"]
	if d := buildlab.Classic(); d != nil && b.Tool == buildlab.ForeverTalentToolID {
		if c := d.Class(buildlab.ReadCAlloc(b.Config).Class); c != nil {
			cls = c.Name
		}
	}
	if col, ok := wowClassColor[cls]; ok && len(ops) > 0 {
		ops[0].Fill = Mix(col, Theme.CardBg, 0.35)
	}
	return ops
}

// wowClassColor: the classes' customary colours.
var wowClassColor = map[string]Color{
	"Druid": 0xFF7C0A, "Hunter": 0xAAD372, "Mage": 0x3FC7EB, "Paladin": 0xF48CBA, "Priest": 0xFFFFFF,
	"Rogue": 0xFFF468, "Shaman": 0x0070DD, "Warlock": 0x8788EE, "Warrior": 0xC69B6D,
	"Death Knight": 0xC41E3A, "Demon Hunter": 0xA330C9, "Monk": 0x00FF98, "Evoker": 0x33937F,
}

func labToolIcon(x, y, s float64, tool string) []Op {
	T := Theme
	ops := []Op{{Kind: OpRoundRect, X: x, Y: y, W: s, H: s, Radius: 10, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.25)}}
	k := s / 100
	add := func(ps []pt, c Color) {
		ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: k, Text: pathOf(ps), Fill: c})
	}
	acc := Color(0xC4B5FD)
	switch tool {
	case "loadout":
		add([]pt{{18, 44}, {70, 44}, {70, 38}, {84, 38}, {84, 50}, {70, 50}, {62, 50}, {56, 66}, {46, 66}, {50, 50}, {18, 50}}, acc)
	case "ttk":
		add(poly(50, 50, 30, 32, 0, 0), acc)
		add(poly(50, 50, 22, 32, 0, 0), Mix(TokBrandAfkPurple, T.CardBg, 0.25))
		add([]pt{{48, 28}, {53, 28}, {53, 52}, {48, 52}}, acc)
	case "osrs-xp":
		add([]pt{{20, 74}, {32, 74}, {32, 54}, {20, 54}}, acc)
		add([]pt{{44, 74}, {56, 74}, {56, 40}, {44, 40}}, acc)
		add([]pt{{68, 74}, {80, 74}, {80, 24}, {68, 24}}, acc)
	case "ratio":
		add(poly(38, 50, 18, 8, 0, 12), acc)
		add(poly(66, 40, 12, 8, 0.3, 8), acc)
	case "crop":
		add(poly(50, 40, 20, 2, 0.6, 8), acc)
		add([]pt{{48, 50}, {52, 50}, {52, 80}, {48, 80}}, acc)
	case "comp-valorant":
		for i := 0; i < 5; i++ {
			add(poly(22+float64(i)*14, 50, 7, 16, 0, 0), acc)
		}
	case "wow-talents", buildlab.ForeverTalentToolID, buildlab.RetailToolID:
		add(poly(50, 26, 9, 6, 0, 0), acc)
		add(poly(30, 60, 9, 6, 0, 0), acc)
		add(poly(70, 60, 9, 6, 0, 0), acc)
		add([]pt{{48, 34}, {52, 34}, {52, 52}, {48, 52}}, acc)
	case buildlab.GearToolID:
		// A helm (audit 2026-12-14 P2: gear lists had the generic icon).
		add([]pt{{28, 66}, {28, 44}, {34, 30}, {50, 24}, {66, 30}, {72, 44}, {72, 66}, {58, 66}, {58, 48}, {42, 48}, {42, 66}}, acc)
	default:
		add([]pt{{26, 24}, {74, 24}, {74, 30}, {26, 30}}, acc)
		add([]pt{{26, 42}, {74, 42}, {74, 48}, {26, 48}}, acc)
		add([]pt{{26, 60}, {60, 60}, {60, 66}, {26, 66}}, acc)
	}
	return ops
}

// labCompare: two builds side by side.
func labCompare(m Measurer, s *LabState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	var a, b *buildlab.Build
	for i := range st.LabLibrary {
		if st.LabLibrary[i].ID == s.CmpA {
			a = &st.LabLibrary[i]
		}
		if st.LabLibrary[i].ID == s.CmpB {
			b = &st.LabLibrary[i]
		}
	}
	if a == nil || b == nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Pick two builds in My Builds (⇄) to compare them.", Font: FontBody, Color: T.Text2})
		return O, H, 30
	}
	colW := (w - 160) / 2
	O = append(O, Op{Kind: OpText, X: pad + 160, Y: y, Text: trimTo(m, a.Name, FontTitle, colW-10), Font: FontTitle, Color: T.Text},
		Op{Kind: OpText, X: pad + 160 + colW, Y: y, Text: trimTo(m, b.Name, FontTitle, colW-10), Font: FontTitle, Color: T.Text})
	y += 34
	diffs := buildlab.Compare(*a, *b)
	if len(diffs) == 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "These two builds are identical.", Font: FontBody, Color: T.Text2})
		y += 30
	}
	for i, d := range diffs {
		// Long values (a talent list) wrap instead of being cut.
		la, lb := Wrap(m, d.A, FontSmall, colW-10, 8), Wrap(m, d.B, FontSmall, colW-10, 8)
		rows := max(1, max(len(la), len(lb)))
		rh := 30 + float64(rows-1)*lineH(FontSmall)
		if i%2 == 0 {
			O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y - 4, W: w, H: rh, Radius: 6, Fill: Mix(0xFFFFFF, T.PanelBg, 0.03)})
		}
		O = append(O, Op{Kind: OpText, X: pad + 8, Y: y, Text: trimTo(m, d.Label, FontSmallB, 150), Font: FontSmallB, Color: T.Text2})
		for k, ln := range la {
			O = append(O, Op{Kind: OpText, X: pad + 160, Y: y + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text})
		}
		for k, ln := range lb {
			O = append(O, Op{Kind: OpText, X: pad + 160 + colW, Y: y + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: TokBrandAfkPurple + 0})
		}
		y += rh
	}
	y += 10
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Done comparing", Font: FontSmallB, Color: T.AccentSoft})
	H = append(H, Hit{X: pad - 4, Y: y - 4, W: 130, H: 26, Action: ActLab, URL: "cmpclear", Key: true, Tip: "Back to My Builds"})
	return O, H, y + 30
}

// labShare: four ways to share, and exactly what's shared.
func labShare(m Measurer, s *LabState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	d := s.Draft
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Share “" + trimTo(m, d.Name, FontTitle, w-120) + "”", Font: FontTitle, Color: T.Text})
	y += 34
	code, err := buildlab.Encode(buildlab.PayloadOf(d))
	opts := []struct{ cmd, title, desc string }{
		{"copycode", "Copy build code", "A short code anyone with AFKed can paste into Build Lab › Import."},
		{"copylink", "Copy share link", "afked.ai/build shows the build in any browser, with the code to import it."},
		{"file", "Save build file", "A portable .afkedbuild file in Documents › AFKed Builds."},
		{"image", "Save share image", "A branded picture of the build for Discord or socials (Pictures › AFKed)."},
	}
	cols := 2
	if w < 560 {
		cols = 1
	}
	cw := (w - float64(cols-1)*10) / float64(cols)
	for i, o := range opts {
		cx := pad + float64(i%cols)*(cw+10)
		cy := y + float64(i/cols)*86
		O = append(O, xcard(cx, cy, cw, 76, T.CardBg, T.Divider),
			Op{Kind: OpText, X: cx + 14, Y: cy + 12, Text: o.title, Font: FontBodyB(), Color: T.Text})
		for k, ln := range Wrap(m, o.desc, FontSmall, cw-28, 2) {
			O = append(O, Op{Kind: OpText, X: cx + 14, Y: cy + 34 + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text2})
		}
		if err == nil || o.cmd == "file" || o.cmd == "image" {
			H = append(H, Hit{X: cx, Y: cy, W: cw, H: 76, Action: ActLab, URL: o.cmd, Key: true, Tip: o.title})
		}
	}
	y += float64((len(opts)+cols-1)/cols)*86 + 6
	if err != nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: err.Error(), Font: FontSmall, Color: T.Warning})
		y += 24
	} else {
		O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: w, H: 34, Radius: 8, Fill: Mix(0x000000, T.CardBg, 0.25)},
			Op{Kind: OpText, X: pad + 10, Y: y + 8, Text: trimTo(m, code, Font{Size: 13, Line: 18, Weight: 500}, w-20), Font: Font{Size: 13, Line: 18, Weight: 500}, Color: T.Text2})
		y += 46
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "What's shared", Font: FontSmallB, Color: T.Text})
	y += 22
	shared := "The build's name, game, tool, mode and every field"
	if d.Source != nil && d.Source.Creator != "" {
		shared += ", plus the credit to " + d.Source.Creator
	}
	shared += ". Never shared: your notes, your name, anything about your PC."
	for _, ln := range Wrap(m, shared, FontSmall, w, 3) {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 12
	// Preview of the share image.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Share image preview", Font: FontSmallB, Color: T.Text})
	y += 24
	card := ShareCardOps(m, d, pad, y, math.Min(w, 560), st)
	O = append(O, card...)
	y += card[0].H + 10
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "← Back to the build", Font: FontSmallB, Color: T.AccentSoft})
	H = append(H, Hit{X: pad - 4, Y: y - 4, W: 160, H: 26, Action: ActLab, URL: "view:edit", Key: true, Tip: "Back to the Workspace"})
	return O, H, y + 30
}

// ShareCardOps: the share image (also rendered to PNG by the overlay):
// the build's summary, AFKed branding, optional level and title.
func ShareCardOps(m Measurer, d buildlab.Build, x, y, w float64, st UIState) []Op {
	T := Theme
	// Every filled field shows (audit 2026-12-14: a weapon and six
	// attachments lost the sixth); the card grows to hold them.
	type kv struct{ k, v string }
	var rows, res []kv
	if t := buildlab.Tools[d.Tool]; t != nil {
		for _, f := range t.Fields(d.Game, d.Config) {
			if v := strings.TrimSpace(d.Config[f.ID]); v != "" && len(rows) < 12 {
				rows = append(rows, kv{f.Label, strings.TrimSpace(v + " " + f.Unit)})
			}
		}
		for _, r := range t.Results(d.Game, d.Config) {
			if r.Emph {
				res = append(res, kv{r.Label, r.Value})
			}
		}
	}
	h := math.Max(290, 118+22*float64(len(rows)+len(res))+60)
	ops := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 16, Fill: 0x0E0B1C, Border: Mix(TokBrandAfkPurple, 0x0E0B1C, 0.6), HasBorder: true},
		{Kind: OpRoundRect, X: x, Y: y, W: w, H: 6, Radius: 3, Fill: TokBrandAfkPurple}}
	// Wordmark.
	wmH := 18.0
	sc := wmH / (WordmarkBottom - WordmarkTop)
	ops = append(ops, Op{Kind: OpPath, X: x + 18, Y: y + 22 - WordmarkTop*sc, W: sc, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: x + 18, Y: y + 22 - WordmarkTop*sc, W: sc, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: x + 18, Y: y + 22 - WordmarkTop*sc, W: sc, Text: WordmarkDot, Fill: TokBrandAfkPurple})
	tag := "BUILD LAB"
	ops = append(ops, Op{Kind: OpText, X: x + w - 18 - m.Width(tag, Font{Size: 11, Line: 14, Weight: 800, Tracking: 2}), Y: y + 24, Text: tag, Font: Font{Size: 11, Line: 14, Weight: 800, Tracking: 2}, Color: Mix(TokBrandAfkPurple, 0xFFFFFF, 0.4)})
	ops = append(ops, labToolIcon(x+18, y+56, 44, d.Tool)...)
	ops = append(ops, Op{Kind: OpText, X: x + 74, Y: y + 54, Text: trimTo(m, d.Name, Font{Size: 20, Line: 26, Weight: 800}, w-100), Font: Font{Size: 20, Line: 26, Weight: 800}, Color: 0xFFFFFF})
	sub := firstNonEmptyS(d.GameName, d.Game)
	if t := buildlab.Tools[d.Tool]; t != nil {
		sub += " · " + t.Name
	}
	if d.Mode != "" {
		sub += " · " + d.Mode
	}
	ops = append(ops, Op{Kind: OpText, X: x + 74, Y: y + 82, Text: trimTo(m, sub, FontSmall, w-100), Font: FontSmall, Color: T.Text2})
	// Summary lines: the filled fields, then the key results.
	yy := y + 118
	for _, r := range rows {
		ops = append(ops, Op{Kind: OpText, X: x + 18, Y: yy, Text: trimTo(m, r.k, FontSmall, 140), Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: x + 160, Y: yy, Text: trimTo(m, r.v, FontSmallB, w-180), Font: FontSmallB, Color: 0xFFFFFF})
		yy += 22
	}
	for _, r := range res {
		ops = append(ops, Op{Kind: OpText, X: x + 18, Y: yy, Text: trimTo(m, r.k, FontSmall, 140), Font: FontSmall, Color: Mix(TokBrandAfkPurple, 0xFFFFFF, 0.5)},
			Op{Kind: OpText, X: x + 160, Y: yy, Text: trimTo(m, r.v, FontSmallB, w-180), Font: FontSmallB, Color: Mix(TokBrandAfkPurple, 0xFFFFFF, 0.6)})
		yy += 22
	}
	foot := "Import it: afked.ai/build"
	if d.Source != nil && d.Source.Creator != "" {
		foot = "Build by " + d.Source.Creator + " · " + foot
	}
	if st.XP != nil && st.XP.Enabled {
		ops = append(ops, EmblemOps(x+w-50, y+h-50, 34, st.XP.Level, st.XP.Prestige)...)
	}
	ops = append(ops, Op{Kind: OpText, X: x + 18, Y: y + h - 34, Text: trimTo(m, foot, FontSmall, w-90), Font: FontSmall, Color: T.Text2})
	return ops
}

// labImport: paste a code, link or file; preview; import as a new build.
func labImport(m Measurer, s *LabState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	for _, ln := range Wrap(m, "Paste a build code (AFK1-…), a share link or the contents of a .afkedbuild file. You'll see exactly what's in it before anything is saved.", FontSmall, w, 3) {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 10
	ops, hit, hh := labInput(m, s, st, "import", "Code or link", s.ImportText, "AFK1-…", "", pad, y, w)
	O = append(O, ops...)
	H = append(H, hit)
	y += hh + 12
	if s.ImportErr != "" {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: s.ImportErr, Font: FontSmall, Color: T.Danger})
		y += 24
	}
	if p := s.Preview; p != nil {
		O = append(O, xcard(pad, y, w, 0, T.CardBg, Mix(TokBrandAfkPurple, T.CardBg, 0.5)))
		ci := len(O) - 1
		cy := y + 14
		tn := p.Tool
		if t := buildlab.Tools[p.Tool]; t != nil {
			tn = t.Name
		}
		O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy, Text: trimTo(m, p.Name, FontTitle, w-28), Font: FontTitle, Color: T.Text})
		cy += 28
		gname := p.Game
		for _, g := range s.Games {
			if g.Key == p.Game {
				gname = g.Name
			}
		}
		O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy, Text: gname + " · " + tn, Font: FontSmall, Color: T.Text2})
		cy += 22
		if p.Source != nil && p.Source.Creator != "" {
			O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy, Text: "Credited to " + p.Source.Creator + " (as written in the build; not verified)", Font: FontSmall, Color: T.AccentSoft})
			cy += 22
		}
		for i, ln := range importRows(p) {
			if i == 10 {
				break
			}
			O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy, Text: trimTo(m, ln, FontSmall, w-28), Font: FontSmall, Color: T.Text})
			cy += lineH(FontSmall) + 2
		}
		cy += 10
		O[ci].H = cy - y
		y = cy + 10
	}
	lbl := "Check code"
	if s.Preview != nil {
		lbl = "Import as a new build"
	}
	bw := m.Width(lbl, FontSmallB) + 28
	O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: bw, H: 32, Radius: 16, Fill: TokBrandAfkPurple},
		Op{Kind: OpText, X: pad + 14, Y: y + (32-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: 0xFFFFFF})
	H = append(H, Hit{X: pad, Y: y, W: bw, H: 32, Action: ActLab, URL: "doimport", Key: true, Tip: lbl})
	if s.Preview != nil {
		O = append(O, Op{Kind: OpText, X: pad + bw + 16, Y: y + 8, Text: "Cancel", Font: FontSmallB, Color: T.Text2})
		H = append(H, Hit{X: pad + bw + 10, Y: y, W: 70, H: 32, Action: ActLab, URL: "importcancel", Key: true, Tip: "Cancel"})
	}
	return O, H, y + 44
}

// labCreators: approved creator builds (bundled manifest), with credit.
func labCreators(m Measurer, s *LabState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	list := st.LabCreators
	if len(list) == 0 {
		msg := "Creator builds appear here once a creator partner shares builds with AFKed. Until then, any creator can share their AFKed build codes and links in videos, Discord and posts, and their followers paste them into Import. Credit travels with the build."
		for _, ln := range Wrap(m, msg, FontBody, w, 5) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
		return O, H, y + 10
	}
	for i, c := range list {
		O = append(O, xcard(pad, y, w, 72, T.CardBg, T.Divider))
		O = append(O, labToolIcon(pad+12, y+16, 40, c.Tool)...)
		O = append(O, Op{Kind: OpText, X: pad + 64, Y: y + 12, Text: trimTo(m, c.Name, FontBodyB(), w-220), Font: FontBodyB(), Color: T.Text},
			Op{Kind: OpText, X: pad + 64, Y: y + 36, Text: trimTo(m, "by "+c.Source.Creator+" · "+c.GameName+" · "+c.Source.Published, FontSmall, w-220), Font: FontSmall, Color: T.Text2})
		O = append(O, Op{Kind: OpRoundRect, X: pad + w - 120, Y: y + 20, W: 106, H: 30, Radius: 15, Fill: TokBrandAfkPurple},
			Op{Kind: OpText, X: pad + w - 104, Y: y + 26, Text: "Customize", Font: FontSmallB, Color: 0xFFFFFF})
		H = append(H, Hit{X: pad + w - 120, Y: y + 20, W: 106, H: 30, Action: ActLab, URL: fmt.Sprintf("creator:%d", i), Key: true, Tip: "Make your own copy"})
		y += 82
	}
	return O, H, y
}

// importRows: what an import preview lists, in the tool's field order with
// its labels (talent builds: the spec and talents by name). Unknown keys
// follow, sorted, so nothing in the code is hidden.
func importRows(p *buildlab.Payload) []string {
	var out []string
	used := map[string]bool{}
	if p.Tool == buildlab.ForeverTalentToolID {
		if d := buildlab.Classic(); d != nil {
			a := buildlab.ReadCAlloc(p.Config)
			if c := d.Class(a.Class); c != nil {
				out = append(out, fmt.Sprintf("Class: %s · %s (%d points)", c.Name, d.TreeSplit(a), d.Spent(a)))
			}
			if names := d.TalentNames(a); len(names) > 0 {
				out = append(out, "Talents: "+strings.Join(names, ", "))
			}
			if bad := d.CheckCAlloc(a); len(bad) > 0 {
				out = append(out, "Problems: "+bad[0])
			}
			return out
		}
	}
	if p.Tool == buildlab.RetailToolID {
		if d := buildlab.Retail(); d != nil {
			a := buildlab.ReadAlloc(p.Config)
			if sp := d.Spec(a.Spec); sp != nil {
				out = append(out, "Specialization: "+sp.Name+" "+sp.Class)
			}
			if names := d.TalentNames(a); len(names) > 0 {
				out = append(out, fmt.Sprintf("Talents (%d): %s", len(names), strings.Join(names, ", ")))
			}
			if bad := d.RetailCheck(a); len(bad) > 0 {
				out = append(out, "Problems: "+bad[0])
			}
			return out
		}
	}
	if t := buildlab.Tools[p.Tool]; t != nil {
		for _, f := range t.Fields(p.Game, p.Config) {
			if f.Kind == "multi" {
				var picks []string
				for i := 1; i <= int(f.Max); i++ {
					k := fmt.Sprintf("%s.%d", f.ID, i)
					used[k] = true
					if v := p.Config[k]; v != "" {
						picks = append(picks, v)
					}
				}
				if len(picks) > 0 {
					out = append(out, f.Label+": "+strings.Join(picks, ", "))
				}
				continue
			}
			used[f.ID] = true
			if v := strings.TrimSpace(p.Config[f.ID]); v != "" {
				out = append(out, f.Label+": "+v)
			}
		}
	}
	var rest []string
	for k, v := range p.Config {
		if !used[k] && strings.TrimSpace(v) != "" {
			rest = append(rest, k+": "+v)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}
