package layout

import (
	"fmt"
	"math"
	"time"

	"afked/internal/xp"
)

// The XP bar (founder handoff "XP Bar & Leveling UI Redesign",
// 2026-12-12): a large horizontal progression component in the toolbar
// (emblem spanning two rows; level, prestige and XP counter on top; a big
// bar with the percentage below). Clicking it opens a floating panel with
// the details. Visual only: XP rules, levels and rewards are unchanged.

// XP bar geometry.
const (
	XPBarMaxW  = 400.0
	XPBarMinW  = 96.0 // compact below xpCompactW: emblem, level and bar only
	xpCompactW = 150.0
	XPBarH     = 46.0
)

// xpBarShown: the bar's drawn fraction and level (an animation in flight
// draws the old level filling up, then the new one).
func xpBarShown(st UIState) (level int, frac float64) {
	s := st.XP
	have, need := s.Progress()
	frac = 1
	if need > 0 {
		frac = float64(have) / float64(need)
	}
	level = s.Level
	if s.Prestige > xp.PrestigeMax {
		level = s.MasterLevel
	}
	if st.XPAnim {
		return st.XPShownLevel, math.Max(0, math.Min(1, st.XPShownFrac))
	}
	return level, frac
}

// xpBar draws the component in [x, x+w) and returns its width (0 = none).
func xpBar(L *Layout, st UIState, m Measurer, x, top, w float64) float64 {
	s := st.XP
	if s == nil || !s.Enabled || w < XPBarMinW {
		return 0
	}
	T := Theme
	acc, _ := themeColor(*s)
	h := XPBarH
	y := top
	level, frac := xpBarShown(st)
	glow := st.XPGlow // 0..1 level-up illumination
	open := st.XPPanel
	hover := st.Hover.Action == ActXPPanel && st.Hover.Index == 0
	// Container: near-black, subtle purple outline (brighter when open,
	// hovered or glowing).
	edge := Mix(acc, T.PanelBg, 0.38+0.3*glow)
	if open || hover {
		edge = Mix(acc, T.PanelBg, 0.7)
	}
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 11, Fill: Mix(0x05050A, Mix(acc, T.PanelBg, 0.25), 0.82-0.1*glow), Border: edge, HasBorder: true})
	// Compact: emblem, level number and the bar (no counter, prestige
	// chip or percentage).
	if w < xpCompactW {
		es := 30.0 * (1 + 0.12*glow)
		L.Header = append(L.Header, EmblemOps(x+5+(30-es)/2, y+(h-es)/2, es, level, s.Prestige)...)
		cx := x + 5 + 30 + 6
		lf := Font{Size: 16, Line: 20, Weight: 800}
		L.Header = append(L.Header, Op{Kind: OpText, X: cx, Y: y + 4, Text: fmt.Sprint(level), Font: lf, Color: 0xFFFFFF})
		L.Header = append(L.Header, xpTrack(cx, y+h-16, x+w-8-cx, 9, frac, s.EquippedIn("bar"), glow, st.XPEdge)...)
		L.Hits = append(L.Hits, Hit{X: x, Y: y, W: w, H: h, Action: ActXPPanel, Index: 0, Tip: xpTip(*s), Key: true})
		L.XPPill = [4]float64{x, y, w, h}
		return w
	}
	// Emblem spanning both rows (pulses on level-up).
	es := 38.0 * (1 + 0.12*glow)
	L.Header = append(L.Header, EmblemOps(x+6+(38-es)/2, y+(h-es)/2, es, level, s.Prestige)...)
	cx := x + 6 + 38 + 8
	right := x + w - 10
	// Upper row: level (big), prestige chip, XP counter (right).
	lf := Font{Size: 18, Line: 22, Weight: 800}
	lv := fmt.Sprintf("Lv %d", level)
	if s.Prestige > xp.PrestigeMax {
		lv = fmt.Sprintf("PM %d", level)
	}
	if w < 200 { // tight: a smaller level number keeps the bar readable
		lf = Font{Size: 16, Line: 20, Weight: 800}
	}
	L.Header = append(L.Header, Op{Kind: OpText, X: cx, Y: y + 3, Text: lv, Font: lf, Color: 0xFFFFFF})
	tx := cx + m.Width(lv, lf) + 8
	// Day streak: a small flame and the count.
	if n := s.StreakNow(st.Now); n > 1 && w >= 250 {
		L.Header = append(L.Header, flameIcon(tx+5, y+13, 14)...)
		sn := fmt.Sprint(n)
		L.Header = append(L.Header, Op{Kind: OpText, X: tx + 14, Y: y + 6, Text: sn, Font: FontSmallB, Color: 0xFDBA74})
		tx += 14 + m.Width(sn, FontSmallB) + 8
	}
	if s.Prestige > 0 && s.Prestige <= xp.PrestigeMax && w >= 230 {
		pc := "Prestige " + xp.Roman(s.Prestige)
		pw := m.Width(pc, FontBadge) + 12
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx, Y: y + 6, W: pw, H: 17, Radius: 8.5, Fill: Mix(acc, T.PanelBg, 0.3), Border: Mix(acc, T.PanelBg, 0.6), HasBorder: true},
			Op{Kind: OpText, X: tx + 6, Y: y + 6 + (17-lineH(FontBadge))/2, Text: pc, Font: FontBadge, Color: Mix(acc, 0xFFFFFF, 0.25)})
		tx += pw + 6
	}
	have, need := s.Progress()
	counter := ""
	if need > 0 {
		counter = fmt.Sprintf("%s / %s XP", comma(have), comma(need))
	} else if s.Prestige <= xp.PrestigeMax {
		counter = "Prestige ready"
	}
	// "+25 XP": the earned amount, briefly, then it fades.
	gain := ""
	if st.XPGain > 0 && st.XPGainT > 0 {
		gain = fmt.Sprintf("+%d XP", st.XPGain)
	}
	cf := Font{Size: 11.5, Line: 15, Weight: 600}
	cw := m.Width(counter, cf)
	showCounter := counter != "" && w >= 260 && right-cw > tx+m.Width(gain, cf)+8
	if showCounter {
		L.Header = append(L.Header, Op{Kind: OpText, X: right - cw, Y: y + 7, Text: counter, Font: cf, Color: Mix(0xC4B5FD, T.PanelBg, 0.85)})
	}
	if gain != "" {
		a := st.XPGainT
		gw := m.Width(gain, cf)
		gx := tx
		if gx+gw > right-(map[bool]float64{true: cw + 8}[showCounter]) {
			gx = math.NaN() // no room: skip
		}
		if !math.IsNaN(gx) {
			L.Header = append(L.Header, Op{Kind: OpText, X: gx, Y: y + 7 - 3*(1-a), Text: gain, Font: cf, Color: Mix(0x86EFAC, T.PanelBg, a)})
		}
	}
	// Lower row: the big bar and its percentage.
	pct := fmt.Sprintf("%d%%", int(frac*100+0.5)/1)
	if need == 0 && !st.XPAnim {
		pct = "MAX"
	}
	pf := Font{Size: 11, Line: 14, Weight: 700}
	pw := m.Width(pct, pf) + 10
	bx, by := cx, y+h-17
	bw := right - pw - 4 - bx
	bh := 11.0
	O := xpTrack(bx, by, bw, bh, frac, s.EquippedIn("bar"), glow, st.XPEdge)
	L.Header = append(L.Header, O...)
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: right - pw, Y: by - 2, W: pw, H: 15, Radius: 7.5, Fill: Mix(acc, T.PanelBg, 0.16)},
		Op{Kind: OpText, X: right - pw + 5, Y: by - 2 + (15-lineH(pf))/2, Text: pct, Font: pf, Color: Mix(0xC4B5FD, 0xFFFFFF, 0.3)})
	L.Hits = append(L.Hits, Hit{X: x, Y: y, W: w, H: h, Action: ActXPPanel, Index: 0, Tip: xpTip(*s), Key: true})
	L.XPPill = [4]float64{x, y, w, h}
	return w
}

// xpTrack: the big bar. Dark track, rich purple fill with a lavender top
// light, a soft highlight at the leading edge (brighter while XP lands:
// edge 0..1), rounded ends. The equipped bar cosmetic draws over it.
func xpTrack(x, y, w, h, p float64, barID string, glow, edge float64) []Op {
	T := Theme
	p = math.Max(0, math.Min(1, p))
	O := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: h / 2, Fill: Mix(0x000000, T.PanelBg, 0.55)}}
	fw := w * p
	if fw <= 0 {
		return O
	}
	fw = math.Max(fw, h)
	r, _ := xp.RewardByID(barID)
	base := Color(0x6944CC)
	if r.Slot == "bar" && r.ID != "bar:original" {
		base = Color(r.Colors[0])
	}
	// A smooth gradient (fine slices; the renderer has no gradients):
	// deep purple at the start, rich toward the leading edge.
	deepC, richC := Mix(base, 0x000000, 0.72), Mix(base, 0xFFFFFF, 0.88)
	O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: fw, H: h, Radius: h / 2, Fill: deepC})
	inner := fw - h // slices between the rounded ends
	n := int(math.Max(1, math.Min(48, inner/3)))
	for i := 0; i < n; i++ {
		f := float64(i) / float64(n)
		O = append(O, Op{Kind: OpRoundRect, X: x + h/2 + inner*f, Y: y, W: inner/float64(n) + 0.6, H: h, Fill: Mix(richC, deepC, f)})
	}
	O = append(O, Op{Kind: OpRoundRect, X: x + fw - h, Y: y, W: h, H: h, Radius: h / 2, Fill: richC})
	// Top light.
	O = append(O, Op{Kind: OpRoundRect, X: x + 3, Y: y + 1.5, W: math.Max(fw-6, 1), H: h * 0.3, Radius: h * 0.15, Fill: Mix(0xE9D5FF, base, 0.35)})
	// Leading-edge highlight (lavender), stronger while XP lands.
	lw := math.Min(fw, h*2.2)
	O = append(O, Op{Kind: OpRoundRect, X: x + fw - lw, Y: y, W: lw, H: h, Radius: h / 2, Fill: Mix(0xC4B5FD, base, 0.45+0.4*math.Max(edge, glow))})
	// The equipped bar's own marks.
	if r.Slot == "bar" && r.ID != "bar:original" {
		marks := BarOps(x, y, w, h, p, barID)
		if len(marks) > 2 {
			O = append(O, marks[2:]...)
		}
	}
	return O
}

// xpPanel: the floating progression panel beneath the XP bar. Overlays
// the content (L.Top); click outside or Esc closes it.
func xpPanel(L *Layout, st UIState, m Measurer, width, total float64, now time.Time) {
	s := st.XP
	if s == nil || !st.XPPanel || L.XPPill[2] == 0 {
		return
	}
	T := Theme
	acc, deep := themeColor(*s)
	w := math.Min(380, width-24)
	x := math.Min(math.Max(L.XPPill[0]+L.XPPill[2]-w, 12), width-12-w)
	y := L.XPPill[1] + L.XPPill[3] + 10
	var O []Op
	var H []Hit
	// Outside click closes (below everything else in this layer).
	H = append(H, Hit{X: 0, Y: 0, W: width, H: total, Action: ActXPPanel, Index: 1})
	pad := 18.0
	cy := y + pad
	have, need := s.Progress()
	rk := xp.RankAt(s.Level)
	// Header: emblem, "Your progression", level, prestige, rank.
	O = append(O, EmblemOps(x+pad, cy, 58, s.Level, s.Prestige)...)
	hx := x + pad + 72
	O = append(O, Op{Kind: OpText, X: hx, Y: cy + 2, Text: "Your progression", Font: FontSmallB, Color: Mix(acc, 0xFFFFFF, 0.45)})
	lf := Font{Size: 24, Line: 30, Weight: 800}
	lv := fmt.Sprintf("Level %d", s.Level)
	if s.Prestige > xp.PrestigeMax {
		lv = fmt.Sprintf("Prestige Master %d", s.MasterLevel)
	}
	O = append(O, Op{Kind: OpText, X: hx, Y: cy + 20, Text: lv, Font: lf, Color: 0xFFFFFF})
	if s.Prestige > 0 && s.Prestige <= xp.PrestigeMax {
		pc := "Prestige " + xp.Roman(s.Prestige)
		px := hx + m.Width(lv, lf) + 10
		pw := m.Width(pc, FontSmallB) + 16
		O = append(O, Op{Kind: OpRoundRect, X: px, Y: cy + 25, W: pw, H: 22, Radius: 11, Fill: Mix(acc, T.CardBg, 0.3), Border: Mix(acc, T.CardBg, 0.6), HasBorder: true},
			Op{Kind: OpText, X: px + 8, Y: cy + 25 + (22-lineH(FontSmallB))/2, Text: pc, Font: FontSmallB, Color: T.Text})
	}
	O = append(O, Op{Kind: OpText, X: hx, Y: cy + 50, Text: rk.Name, Font: FontSmall, Color: T.Text2})
	cy += 78
	// Full progress.
	frac := 1.0
	if need > 0 {
		frac = float64(have) / float64(need)
	}
	O = append(O, xpTrack(x+pad, cy, w-2*pad, 14, frac, s.EquippedIn("bar"), 0, 0)...)
	cy += 22
	if need > 0 {
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: fmt.Sprintf("%s / %s XP", comma(have), comma(need)), Font: FontSmall, Color: T.Text2})
		p := fmt.Sprintf("%d%%", int(frac*100))
		O = append(O, Op{Kind: OpText, X: x + w - pad - m.Width(p, FontSmallB), Y: cy, Text: p, Font: FontSmallB, Color: T.Text})
		cy += lineH(FontSmall) + 6
		next := s.Level + 1
		lbl := fmt.Sprintf("%s XP until level %d", comma(need-have), next)
		if s.Prestige > xp.PrestigeMax {
			lbl = fmt.Sprintf("%s XP until Prestige Master %d", comma(need-have), s.MasterLevel+1)
		}
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: lbl, Font: FontSmallB, Color: T.Text})
	} else {
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Level 100 reached: prestige is ready in Your Journey", Font: FontSmallB, Color: T.Text})
	}
	cy += lineH(FontSmallB) + 14
	O = append(O, Op{Kind: OpLine, X: x + pad, Y: cy, W: w - 2*pad, H: 1, Fill: T.Divider})
	cy += 14
	// Next reward.
	if id, lvl := nextUnlock(*s); id != "" {
		if r, ok := xp.RewardByID(id); ok {
			O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: fmt.Sprintf("Next reward · level %d", lvl), Font: FontSmallB, Color: T.Text})
			cy += lineH(FontSmallB) + 8
			O = append(O, previewOps(m, r, x+pad, cy, 56)...)
			O = append(O, Op{Kind: OpText, X: x + pad + 68, Y: cy + 8, Text: trimTo(m, r.Name, FontBodyB(), w-2*pad-90), Font: FontBodyB(), Color: rarityColor(r.Rarity)},
				Op{Kind: OpText, X: x + pad + 68, Y: cy + 32, Text: trimTo(m, r.Rarity+" "+slotName(r.Slot), FontSmall, w-2*pad-90), Font: FontSmall, Color: T.Text2})
			O = append(O, lockIconOps(x+w-pad-12, cy+28, T.Text3)...)
			cy += 56 + 14
			O = append(O, Op{Kind: OpLine, X: x + pad, Y: cy, W: w - 2*pad, H: 1, Fill: T.Divider})
			cy += 14
		}
	}
	// Daily challenges and the streak.
	do, dh := dailyOps(m, *s, x+pad, cy, w-2*pad, now)
	O = append(O, do...)
	cy += dh + 10
	O = append(O, Op{Kind: OpLine, X: x + pad, Y: cy, W: w - 2*pad, H: 1, Fill: T.Divider})
	cy += 14
	// Recent XP earned.
	O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Recent XP earned", Font: FontSmallB, Color: T.Text})
	cy += lineH(FontSmallB) + 6
	if len(s.History) == 0 {
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Nothing yet today. Launch a game or read a briefing.", Font: FontSmall, Color: T.Text3})
		cy += lineH(FontSmall) + 6
	}
	for i, g := range s.History {
		if i == 4 {
			break
		}
		lbl := xp.KindLabels[g.Kind]
		switch {
		case g.Kind == "challenge" || g.Kind == "streak":
			lbl = g.Note
		case g.Note != "":
			lbl = "Achievement: " + g.Note
		}
		if lbl == "" {
			lbl = "XP"
		}
		amt := fmt.Sprintf("+%d XP", g.XP)
		aw := m.Width(amt, FontSmallB)
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: trimTo(m, lbl, FontSmall, w-2*pad-aw-70), Font: FontSmall, Color: T.Text2})
		ago := agoShort(now, time.Unix(g.At, 0))
		O = append(O, Op{Kind: OpText, X: x + w - pad - aw - 10 - m.Width(ago, FontBadge), Y: cy + 1, Text: ago, Font: FontBadge, Color: T.Text3},
			Op{Kind: OpText, X: x + w - pad - aw, Y: cy, Text: amt, Font: FontSmallB, Color: 0x86EFAC})
		cy += lineH(FontSmall) + 8
	}
	cy += 8
	// View all rewards.
	bh := 38.0
	O = append(O, Op{Kind: OpRoundRect, X: x + pad, Y: cy, W: w - 2*pad, H: bh, Radius: 12, Fill: TokBrandAfkPurple})
	lb := "View all rewards"
	O = append(O, Op{Kind: OpText, X: x + (w-m.Width(lb, FontBodyB()))/2, Y: cy + (bh-lineH(FontBodyB()))/2, Text: lb, Font: FontBodyB(), Color: 0xFFFFFF})
	H = append(H, Hit{X: x + pad, Y: cy, W: w - 2*pad, H: bh, Action: ActXPPanel, Index: 2, Key: true, Tip: "Open your rewards (Your Journey)"})
	cy += bh + pad
	// The panel card itself, under its content, and a pointer to the bar.
	ph := cy - y
	card := []Op{
		{Kind: OpRoundRect, X: x - 1, Y: y - 1, W: w + 2, H: ph + 2, Radius: 17, Fill: Mix(acc, T.PanelBg, 0.45)},
		{Kind: OpRoundRect, X: x, Y: y, W: w, H: ph, Radius: 16, Fill: Mix(deep, Mix(0x05050A, T.PanelBg, 0.5), 0.25)},
	}
	tipX := L.XPPill[0] + L.XPPill[2]/2
	card = append(card, Op{Kind: OpPath, W: 1, Text: fmt.Sprintf("M%.1f %.1f L%.1f %.1f L%.1f %.1f Z", tipX-8, y+0.5, tipX, y-7, tipX+8, y+0.5), Fill: Mix(acc, T.PanelBg, 0.45)})
	L.Top = append(L.Top, append(card, O...)...)
	// Inside the panel: a no-op catch so clicks there don't close it.
	inside := Hit{X: x, Y: y, W: w, H: ph, Action: ActXPPanel, Index: 3}
	H = append([]Hit{inside}, H...)
	// Buttons first, then the inside catch, then the outside close.
	ordered := []Hit{}
	for _, h := range H {
		if h.Index == 2 {
			ordered = append(ordered, h)
		}
	}
	for _, h := range H {
		if h.Index != 2 {
			ordered = append(ordered, h)
		}
	}
	L.Hits = append(ordered, L.Hits...)
}

// agoShort: "now", "5m", "3h", "2d".
func agoShort(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// lockIconOps: a small padlock (locked reward).
func lockIconOps(cx, cy float64, col Color) []Op {
	return lockIcon(cx, cy, col, false)
}
