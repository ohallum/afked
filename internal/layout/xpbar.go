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

// The progression strip (founder handoff "Full-Width XP & Progression
// Strip", 2026-12-12): its own row under the toolbar, across the whole
// content width. Left to right: rank emblem | level & prestige | the XP
// bar, which takes most of the width | counter over percentage. One click
// anywhere opens the progression panel. It belongs to the player: the
// same on every game, tab and page.

// Strip geometry (the reference, about 20% more compact vertically).
const (
	XPStripH      = 50.0 // container height
	XPStripGapTop = 6.0  // toolbar → strip
	XPStripGapBot = 8.0  // strip → page
)

// XPStripSpace: the vertical space the strip adds under the toolbar.
func XPStripSpace() float64 { return XPStripGapTop + XPStripH + XPStripGapBot }

// xpStrip draws the strip at y across [x, x+w).
func xpStrip(L *Layout, st UIState, m Measurer, x, y, w float64) {
	s := st.XP
	if s == nil || !s.Enabled {
		return
	}
	T := Theme
	acc, _ := themeColor(*s)
	h := XPStripH
	level, frac := xpBarShown(st)
	glow := st.XPGlow
	hover := st.Hover.Action == ActXPPanel && st.Hover.Index == 0
	// Sizes step down on narrow windows (never below readable).
	narrow, tiny := w < 520, w < 400
	es, lvSize, inPad := 40.0, 22.0, 14.0
	cf := Font{Size: 12.5, Line: 16, Weight: 600}
	if narrow {
		es, lvSize, inPad = 34, 19, 10
		cf = Font{Size: 11.5, Line: 15, Weight: 600}
	}
	// Container: near-black with a faint purple tint, thin muted border.
	edge := Mix(acc, T.PanelBg, 0.32+0.25*glow)
	if hover || st.XPPanel {
		edge = Mix(acc, T.PanelBg, 0.6)
	}
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 11, Fill: Mix(0x05050A, Mix(acc, T.PanelBg, 0.3), 0.86), Border: edge, HasBorder: true})
	// The equipped profile background behind it, dimmed so the level and
	// the bar stay readable (founder, 2026-12-13: "make sure you can see
	// your title and backgrounds, type of XP bar … at the top of AFKed").
	if bg := s.EquippedIn("background"); bg != "" && bg != "background:original" {
		L.Header = append(L.Header, BackgroundOps(x+1, y+1, w-2, h-2, bg)...)
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x + 1, Y: y + 1, W: w - 2, H: h - 2, Radius: 10, Fill: 0x05050A, Alpha: 0.42},
			Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 11, Fill: 0x000000, Alpha: 0.001, Border: edge, HasBorder: true})
	}
	// Rank emblem (lit briefly on a level-up).
	ex, ey := x+inPad, y+(h-es)/2
	if glow > 0 {
		L.Header = append(L.Header, Op{Kind: OpPath, W: 1, Text: pathOf(poly(ex+es/2, ey+es/2, es*0.62, 32, 0, 0)), Fill: Mix(acc, T.PanelBg, 0.35*glow)})
	}
	// The equipped portrait frame around the rank emblem.
	L.Header = append(L.Header, FrameOps(ex-3, ey-3, es+6, s.EquippedIn("frame"))...)
	g := es * 0.84 * (1 + 0.1*glow)
	L.Header = append(L.Header, EmblemOps(ex+(es-g)/2, ey+(es-g)/2, g, level, s.Prestige)...)
	cx := ex + es + 12
	L.Header = append(L.Header, Op{Kind: OpLine, X: cx, Y: y + 12, W: 1, H: h - 24, Fill: Mix(acc, T.PanelBg, 0.25)})
	cx += 12
	// Level, with prestige and the day streak beneath in a smaller style.
	lf := Font{Size: lvSize, Line: lvSize + 4, Weight: 800}
	lv := fmt.Sprintf("Lv %d", level)
	if s.Prestige > xp.PrestigeMax {
		lv = fmt.Sprintf("Prestige Master %d", level)
	}
	sub := ""
	if s.Prestige > 0 && s.Prestige <= xp.PrestigeMax {
		sub = "Prestige " + xp.Roman(s.Prestige)
		if narrow {
			sub = "P" + xp.Roman(s.Prestige)
		}
	}
	streak := s.StreakNow(st.Now)
	sf := Font{Size: 11.5, Line: 14, Weight: 600}
	// The equipped title under the level (prestige first when there is one).
	if t, ok := xp.RewardByID(s.EquippedIn("title")); ok && t.Name != "" && !tiny {
		tn := t.Name
		if narrow {
			tn = trimTo(m, tn, sf, 110)
		}
		if sub != "" {
			sub += " · " + tn
		} else {
			sub = tn
		}
	}
	colW := m.Width(lv, lf)
	if sub == "" && streak < 2 { // one line: center it
		L.Header = append(L.Header, Op{Kind: OpText, X: cx, Y: y + (h-lineH(lf))/2, Text: lv, Font: lf, Color: 0xFFFFFF})
	} else {
		ty := y + (h-lineH(lf)-lineH(sf))/2
		L.Header = append(L.Header, Op{Kind: OpText, X: cx, Y: ty, Text: lv, Font: lf, Color: 0xFFFFFF})
		sx := cx
		if sub != "" {
			L.Header = append(L.Header, Op{Kind: OpText, X: sx, Y: ty + lineH(lf), Text: sub, Font: sf, Color: Mix(acc, 0xFFFFFF, 0.3)})
			sx += m.Width(sub, sf) + 8
		}
		if streak >= 2 {
			L.Header = append(L.Header, flameIcon(sx+5, ty+lineH(lf)+lineH(sf)/2, 12)...)
			sn := fmt.Sprintf("%d days", streak)
			if narrow {
				sn = fmt.Sprint(streak)
			}
			L.Header = append(L.Header, Op{Kind: OpText, X: sx + 13, Y: ty + lineH(lf), Text: sn, Font: sf, Color: 0xFDBA74})
			sx += 13 + m.Width(sn, sf)
		}
		colW = math.Max(colW, sx-cx)
	}
	// Counter over percentage, right-aligned (hidden at the smallest
	// widths: the panel has them).
	right := x + w - inPad
	have, need := s.Progress()
	counter := ""
	if need > 0 {
		counter = fmt.Sprintf("%s / %s XP", comma(have), comma(need))
	} else if s.Prestige <= xp.PrestigeMax {
		counter = "Prestige ready"
	}
	pct := fmt.Sprintf("%d%%", int(frac*100))
	if need == 0 && !st.XPAnim {
		pct = "MAX"
	}
	pf := Font{Size: 11.5, Line: 14, Weight: 700}
	rw := 0.0
	if !tiny && counter != "" {
		rw = math.Max(m.Width(counter, cf), m.Width(pct, pf))
		ty := y + (h-lineH(cf)-lineH(pf))/2
		L.Header = append(L.Header, Op{Kind: OpText, X: right - m.Width(counter, cf), Y: ty, Text: counter, Font: cf, Color: T.Text},
			Op{Kind: OpText, X: right - m.Width(pct, pf), Y: ty + lineH(cf), Text: pct, Font: pf, Color: Mix(0xA78BFA, 0xFFFFFF, 0.2)})
	}
	// The bar takes everything in between.
	bx := cx + colW + 18
	bw := right - rw - 18 - bx
	if rw == 0 {
		bw = right - bx
	}
	bh := 13.0
	if narrow {
		bh = 11
	}
	by := y + (h-bh)/2
	L.Header = append(L.Header, xpTrack(bx, by, bw, bh, frac, s.EquippedIn("bar"), glow, st.XPEdge)...)
	// "+25 XP" at the bar's leading edge, briefly.
	if st.XPGain > 0 && st.XPGainT > 0 {
		gt := fmt.Sprintf("+%d XP", st.XPGain)
		gw := m.Width(gt, FontBadge)
		gx := math.Min(bx+bw*frac+6, bx+bw-gw)
		if gx < bx {
			gx = bx
		}
		a := st.XPGainT
		L.Header = append(L.Header, Op{Kind: OpText, X: gx, Y: by - lineH(FontBadge) - 1 - 3*(1-a), Text: gt, Font: FontBadge, Color: Mix(0x86EFAC, T.PanelBg, a)})
	}
	L.Hits = append(L.Hits, Hit{X: x, Y: y, W: w, H: h, Action: ActXPPanel, Index: 0, Tip: xpTip(*s), Key: true})
	L.XPPill = [4]float64{x, y, w, h}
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
		O = append(O, Op{Kind: OpRoundRect, X: x + h/2 + inner*f, Y: y, W: inner/float64(n) + 1.2, H: h, Fill: Mix(richC, deepC, f)})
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
	// v0.71 P0.6: at most 320 px wide and 40% of the overlay's height,
	// opened below the tab bar with the page pushed down beneath it, so it
	// never covers the tabs or the first Catch Up card. The full detail
	// (cosmetics, XP history) is in Your Journey.
	w := math.Min(320, width-24)
	x := math.Min(math.Max(L.XPPill[0]+L.XPPill[2]-w, 12), width-12-w)
	y := L.XPPill[1] + L.XPPill[3] + 10
	inline := L.ViewY > 0 && L.ViewH > 0
	if inline {
		y = L.ViewY + 8
	}
	budget := 0.4 * total
	var O []Op
	var H []Hit
	// Outside click closes (below everything else in this layer).
	H = append(H, Hit{X: 0, Y: 0, W: width, H: total, Action: ActXPPanel, Index: 1})
	pad := 18.0
	cy := y + pad
	have, need := s.Progress()
	rk := xp.RankAt(s.Level)
	// Header: emblem, "Your progression", level, prestige, rank.
	O = append(O, EmblemOps(x+pad, cy, 50, s.Level, s.Prestige)...)
	hx := x + pad + 62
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
	cy += 72
	// Full progress.
	frac := 1.0
	if need > 0 {
		frac = float64(have) / float64(need)
	}
	O = append(O, xpTrack(x+pad, cy, w-2*pad, 14, frac, s.EquippedIn("bar"), 0, 0)...)
	cy += 22
	if need > 0 {
		p := fmt.Sprintf("%d%%", int(frac*100))
		O = append(O, Op{Kind: OpText, X: x + w - pad - m.Width(p, FontSmallB), Y: cy, Text: p, Font: FontSmallB, Color: T.Text})
		next := s.Level + 1
		lbl := fmt.Sprintf("%s XP until level %d", comma(need-have), next)
		if s.Prestige > xp.PrestigeMax {
			lbl = fmt.Sprintf("%s XP until Prestige Master %d", comma(need-have), s.MasterLevel+1)
		}
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: lbl, Font: FontSmallB, Color: T.Text})
	} else {
		O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: "Level 100 reached: prestige is ready in Your Journey", Font: FontSmallB, Color: T.Text})
	}
	cy += lineH(FontSmallB) + 10
	O = append(O, Op{Kind: OpLine, X: x + pad, Y: cy, W: w - 2*pad, H: 1, Fill: T.Divider})
	cy += 12
	bh := 38.0
	fits := func(h float64) bool { return !inline || cy+h+bh+pad-y <= budget }
	// Next reward (the next level that has one).
	if id, lvl := nextUnlock(*s); id != "" && !fits(lineH(FontSmallB)+8+40+12+14) {
		if r, ok := xp.RewardByID(id); ok && fits(lineH(FontSmallB)+10) {
			O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: trimTo(m, fmt.Sprintf("Next reward · level %d: %s", lvl, r.Name), FontSmallB, w-2*pad), Font: FontSmallB, Color: T.Text})
			cy += lineH(FontSmallB) + 10
		}
	} else if id != "" {
		if r, ok := xp.RewardByID(id); ok {
			O = append(O, Op{Kind: OpText, X: x + pad, Y: cy, Text: fmt.Sprintf("Next reward · level %d", lvl), Font: FontSmallB, Color: T.Text})
			cy += lineH(FontSmallB) + 8
			O = append(O, previewOps(m, r, x+pad, cy, 40)...)
			O = append(O, Op{Kind: OpText, X: x + pad + 52, Y: cy, Text: trimTo(m, r.Name, FontBodyB(), w-2*pad-76), Font: FontBodyB(), Color: rarityColor(r.Rarity)},
				Op{Kind: OpText, X: x + pad + 52, Y: cy + 22, Text: trimTo(m, r.Rarity+" "+slotName(r.Slot), FontSmall, w-2*pad-76), Font: FontSmall, Color: T.Text2})
			if _, owned := s.Unlocked[id]; !owned {
				O = append(O, lockIconOps(x+w-pad-12, cy+20, T.Text3)...)
			}
			cy += 40 + 12
			O = append(O, Op{Kind: OpLine, X: x + pad, Y: cy, W: w - 2*pad, H: 1, Fill: T.Divider})
			cy += 14
		}
	}
	// Daily challenges and the streak, when they fit the 40% budget.
	if do, dh := dailyOps(m, *s, x+pad, cy, w-2*pad, now); cy+dh+10+bh+pad-y <= budget || !inline {
		O = append(O, do...)
		cy += dh + 10
	} else if do, dh := dailySummaryOps(m, *s, x+pad, cy, w-2*pad, now, true); cy+dh+10+bh+pad-y <= budget {
		O = append(O, do...)
		cy += dh + 10
	} else if do, dh := dailySummaryOps(m, *s, x+pad, cy, w-2*pad, now, false); cy+dh+10+bh+pad-y <= budget {
		O = append(O, do...)
		cy += dh + 10
	}
	// View all rewards.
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
	if !inline {
		tipX := math.Min(math.Max(L.XPPill[0]+L.XPPill[2]-60, x+24), x+w-24) // toward the counter
		card = append(card, Op{Kind: OpPath, W: 1, Text: fmt.Sprintf("M%.1f %.1f L%.1f %.1f L%.1f %.1f Z", tipX-8, y+0.5, tipX, y-7, tipX+8, y+0.5), Fill: Mix(acc, T.PanelBg, 0.45)})
	} else {
		// The page moves down under the panel (nothing hidden).
		push := ph + 16
		for i := range L.Content {
			L.Content[i].Y += push
		}
		for i := range L.Hits {
			if L.Hits[i].InContent {
				L.Hits[i].Y += push
			}
		}
		L.ContentH += push
		L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	}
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
