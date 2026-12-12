package layout

import (
	"fmt"
	"math"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/xp"
)

// AFKed XP UI (ADR-0022): the header's level pill and the "Your Journey"
// page (Overview, Locker, Achievements, Passport), plus level-up
// celebrations. Original art from emblem.go; AFKed tokens throughout.

// PageJourney is the progression page.
const PageJourney = "journey"

// Journey tabs.
var JourneyTabs = []string{"Overview", "Locker", "Achievements", "Passport"}

// xpPill: emblem, level and a thin bar in the header (right group). It
// returns the width used (0 when XP is off or there's no room).
func xpPill(L *Layout, st UIState, m Measurer, right, top float64, c Chrome) float64 {
	s := st.XP
	if s == nil || !s.Enabled {
		return 0
	}
	T := Theme
	h := c.Hit
	lvl := fmt.Sprintf("Lv %d", s.Level)
	if s.Prestige > xp.PrestigeMax {
		lvl = fmt.Sprintf("PM %d", s.MasterLevel)
	}
	f := FontSmallB
	tw := m.Width(lvl, f)
	barW := math.Max(tw, 44)
	w := 6 + 24 + 6 + barW + 10
	x := right - w
	hover := st.Hover.Action == ActJourney && st.Hover.Index == -1
	acc, _ := themeColor(*s) // the equipped theme tints the pill
	fill := Mix(acc, T.PanelBg, 0.12)
	if hover || st.Page == PageJourney {
		fill = Mix(acc, T.PanelBg, 0.24)
	}
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x, Y: top, W: w, H: h, Radius: c.BtnR, Fill: fill})
	L.Header = append(L.Header, EmblemOps(x+5, top+(h-26)/2, 26, s.Level, s.Prestige)...)
	tx := x + 6 + 24 + 6
	L.Header = append(L.Header, Op{Kind: OpText, X: tx, Y: top + 4, Text: lvl, Font: f, Color: T.Text})
	have, need := s.Progress()
	p := 1.0
	if need > 0 {
		p = float64(have) / float64(need)
	}
	L.Header = append(L.Header, BarOps(tx, top+h-11, barW, 4, p, s.EquippedIn("bar"))...)
	// "+XP" float (coalesced by the app; fades out).
	if st.XPGain > 0 && st.XPGainT > 0 {
		g := fmt.Sprintf("+%d XP", st.XPGain)
		gw := m.Width(g, FontBadge) + 12
		a := st.XPGainT
		gy := top + h + 4 - 8*(1-a)
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x + (w-gw)/2, Y: gy, W: gw, H: 18, Radius: 9, Fill: Mix(T.Success, T.PanelBg, 0.25*a+0.05)},
			Op{Kind: OpText, X: x + (w-gw)/2 + 6, Y: gy + 1, Text: g, Font: FontBadge, Color: Mix(0xFFFFFF, T.PanelBg, a)})
	}
	tip := xpTip(*s)
	L.Hits = append(L.Hits, Hit{X: x, Y: top, W: w, H: h, Action: ActJourney, Index: -1, Tip: tip, Key: true})
	L.XPPill = [4]float64{x, top, w, h}
	return w
}

// xpTip: exact progress on hover or keyboard focus.
func xpTip(s xp.State) string {
	have, need := s.Progress()
	rk := xp.RankAt(s.Level)
	switch {
	case s.Prestige > xp.PrestigeMax:
		return fmt.Sprintf("Prestige Master %d · %s / %s XP · Your Journey", s.MasterLevel, comma(have), comma(need))
	case need == 0:
		return fmt.Sprintf("Level %d · %s · Prestige ready · Your Journey", s.Level, rk.Name)
	}
	return fmt.Sprintf("Level %d · %s · %s / %s XP · Your Journey", s.Level, rk.Name, comma(have), comma(need))
}

func comma(n int) string {
	s := fmt.Sprint(n)
	if n < 1000 && n > -1000 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func rarityColor(r string) Color {
	switch r {
	case "Uncommon":
		return 0x4ADE80
	case "Rare":
		return 0x60A5FA
	case "Epic":
		return 0xA78BFA
	case "Legendary":
		return 0xF59E0B
	case "Mythic":
		return 0xF472B6
	case "Exotic":
		return 0xFDE047
	case "Legacy":
		return 0xF5F3FF
	}
	return 0x9CA3AF
}

// buildJourney: the progression page.
func buildJourney(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 14
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Your Journey", Font: Font{Size: 22, Line: 28, Weight: 800}, Color: T.Text})
	sub := "Every game. One legacy."
	L.Header = append(L.Header, Op{Kind: OpText, X: pad + m.Width("Your Journey", Font{Size: 22, Line: 28, Weight: 800}) + 12, Y: y + 7, Text: sub, Font: FontSmall, Color: T.Text2})
	y += 36
	// Tabs.
	tx := pad
	for i, t := range JourneyTabs {
		f := FontSmallB
		tw := m.Width(t, f) + 24
		sel := st.JourneyTab == i
		col := T.Text2
		if sel {
			col = T.Text
			L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: 30, Radius: 15, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.45)})
		} else if st.Hover.Action == ActJourney && st.Hover.Index == i {
			col = T.Text
		}
		L.Header = append(L.Header, Op{Kind: OpText, X: tx + 12, Y: y + (30-lineH(f))/2, Text: t, Font: f, Color: col})
		L.Hits = append(L.Hits, Hit{X: tx, Y: y, W: tw, H: 30, Action: ActJourney, Index: i, Key: true, Tip: t})
		tx += tw + 6
	}
	y += 42
	headerH := y
	var O []Op
	var H []Hit
	s := xp.New(now)
	if st.XP != nil {
		s = *st.XP
	}
	var h float64
	switch st.JourneyTab {
	case 1:
		O, H, h = lockerView(m, s, st, pad, inner)
	case 2:
		O, H, h = achievementsView(m, s, st, pad, inner)
	case 3:
		O, H, h = passportView(m, b, s, st, pad, inner)
	default:
		O, H, h = journeyOverview(m, s, st, pad, inner, now)
	}
	for i := range H {
		H[i].InContent = true
	}
	L.Content = O
	L.Hits = append(L.Hits, H...)
	L.ContentH = h + 12
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// themeColor: the equipped theme's accent (progression surfaces only; the
// AFKed logo and the rest of the app keep the brand colors).
func themeColor(s xp.State) (Color, Color) {
	r, ok := xp.RewardByID(s.EquippedIn("theme"))
	if !ok {
		return TokBrandAfkPurple, 0x1A1A26
	}
	return Color(r.Colors[0]), Color(r.Colors[1])
}

func xcard(x, y, w, h float64, fill, border Color) Op {
	return Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: fill, Border: border, HasBorder: true}
}

// journeyOverview: the hero (emblem, frame, level, title, bar), next
// unlock, stats, today's XP and how XP is earned, prestige.
func journeyOverview(m Measurer, s xp.State, st UIState, pad, w float64, now time.Time) ([]Op, []Hit, float64) {
	T := Theme
	acc, deep := themeColor(s)
	var O []Op
	var H []Hit
	y := 0.0
	// Hero card with the equipped calling card as its banner.
	heroH := 200.0
	O = append(O, xcard(pad, y, w, heroH, Mix(deep, T.CardBg, 0.55), Mix(acc, T.CardBg, 0.45)))
	O = append(O, BackgroundOps(pad, y+64, w, heroH-64, s.EquippedIn("background"))...)
	banner := CardOps(m, pad+1, y+1, w-2, 64, s.EquippedIn("card"))
	if k := len(banner) - 1; k > 0 { // the card's name goes right, clear of the portrait
		nm := banner[k]
		nm.X = pad + w - 16 - m.Width(nm.Text, nm.Font)
		nm.Y = y + 12
		banner[k] = nm
	}
	O = append(O, banner...)
	// Portrait: frame + emblem as the avatar.
	O = append(O, FrameOps(pad+22, y+40, 104, s.EquippedIn("frame"))...)
	O = append(O, Op{Kind: OpRoundRect, X: pad + 30, Y: y + 48, W: 88, H: 88, Radius: 44, Fill: 0x0B0B12})
	O = append(O, EmblemOps(pad+34, y+52, 80, s.Level, s.Prestige)...)
	tx := pad + 148
	rk := xp.RankAt(s.Level)
	big := Font{Size: 30, Line: 36, Weight: 800}
	lv := fmt.Sprintf("Level %d", s.Level)
	if s.Prestige > xp.PrestigeMax {
		lv = fmt.Sprintf("Prestige Master %d", s.MasterLevel)
	}
	O = append(O, Op{Kind: OpText, X: tx, Y: y + 76, Text: lv, Font: big, Color: T.Text})
	lx := tx + m.Width(lv, big) + 12
	if s.Prestige > 0 && s.Prestige <= xp.PrestigeMax {
		O = append(O, InsigniaOps(lx, y+80, 28, s.Prestige)...)
		O = append(O, Op{Kind: OpText, X: lx + 34, Y: y + 84, Text: "Prestige " + xp.Roman(s.Prestige), Font: FontSmallB, Color: 0xF5B83D})
	}
	title := s.EquippedIn("title")
	tr, _ := xp.RewardByID(title)
	O = append(O, Op{Kind: OpText, X: tx, Y: y + 114, Text: rk.Name + "  ·  “" + tr.Name + "”", Font: FontBodyB(), Color: Mix(acc, 0xFFFFFF, 0.35)})
	have, need := s.Progress()
	bw := w - (tx - pad) - 22
	p := 1.0
	if need > 0 {
		p = float64(have) / float64(need)
	}
	O = append(O, BarOps(tx, y+144, bw, 10, p, s.EquippedIn("bar"))...)
	prog := fmt.Sprintf("%s / %s XP", comma(have), comma(need))
	if need == 0 {
		prog = fmt.Sprintf("Level 100 · %s XP banked for your next prestige", comma(s.Banked))
	}
	O = append(O, Op{Kind: OpText, X: tx, Y: y + 160, Text: prog, Font: FontSmall, Color: T.Text2})
	if nx, ok := xp.NextRank(s.Level); ok {
		t := fmt.Sprintf("Next rank: %s at level %d", nx.Name, nx.Level)
		O = append(O, Op{Kind: OpText, X: pad + w - 18 - m.Width(t, FontSmall), Y: y + 160, Text: t, Font: FontSmall, Color: T.Text2})
	}
	y += heroH + 12
	// Next unlock.
	if id, lvl := nextUnlock(s); id != "" {
		r, _ := xp.RewardByID(id)
		O = append(O, xcard(pad, y, w, 64, T.CardBg, T.Divider))
		O = append(O, previewOps(m, r, pad+12, y+8, 48)...)
		O = append(O, Op{Kind: OpText, X: pad + 72, Y: y + 12, Text: "Next unlock · level " + fmt.Sprint(lvl), Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: pad + 72, Y: y + 30, Text: r.Name + "  (" + slotName(r.Slot) + ", " + r.Rarity + ")", Font: FontBodyB(), Color: rarityColor(r.Rarity)})
		y += 76
	}
	// Stats.
	ach := 0
	for id := range s.Unlocked {
		if strings.HasPrefix(id, "ach:") {
			ach++
		}
	}
	mt := 0
	for _, v := range s.Mastery {
		mt += xp.MasteryTier(v)
	}
	stats := [][2]string{{comma(s.Lifetime), "Lifetime XP"}, {fmt.Sprint(s.ActiveDays), "Active days"}, {fmt.Sprint(len(s.Explored)), "Games explored"}, {fmt.Sprint(mt), "Mastery tiers"}, {fmt.Sprintf("%d/%d", ach, len(xp.AllAchievements())), "Achievements"}}
	cols := 5
	if w < 560 {
		cols = 3
	}
	cw := (w - float64(cols-1)*8) / float64(cols)
	for i, sv := range stats {
		cx := pad + float64(i%cols)*(cw+8)
		cy := y + float64(i/cols)*72
		O = append(O, xcard(cx, cy, cw, 64, T.CardBg, T.Divider),
			Op{Kind: OpText, X: cx + 12, Y: cy + 10, Text: sv[0], Font: Font{Size: 20, Line: 26, Weight: 800}, Color: T.Text},
			Op{Kind: OpText, X: cx + 12, Y: cy + 38, Text: sv[1], Font: FontSmall, Color: T.Text2})
	}
	y += float64((len(stats)+cols-1)/cols)*72 + 6
	// Prestige.
	if s.Level >= xp.MaxLevel {
		O = append(O, xcard(pad, y, w, 92, Mix(0xF5B83D, T.CardBg, 0.08), Mix(0xF5B83D, T.CardBg, 0.5)))
		O = append(O, InsigniaOps(pad+14, y+16, 60, min(s.Prestige+1, xp.PrestigeMax+1))...)
		next := "Prestige " + xp.Roman(s.Prestige+1) + " · " + prestigeName(s.Prestige+1)
		if s.Prestige == xp.PrestigeMax {
			next = "Prestige Master: uncapped levels"
		}
		O = append(O, Op{Kind: OpText, X: pad + 88, Y: y + 16, Text: next, Font: FontTitle, Color: T.Text},
			Op{Kind: OpText, X: pad + 88, Y: y + 42, Text: "Optional. Level goes back to 1; you keep every reward, title, mastery and your lifetime XP.", Font: FontSmall, Color: T.Text2})
		label := "Prestige…"
		if st.PrestigeAsk {
			label = "Confirm prestige"
		}
		bw := m.Width(label, FontSmallB) + 28
		O = append(O, Op{Kind: OpRoundRect, X: pad + w - bw - 14, Y: y + 56, W: bw, H: 28, Radius: 14, Fill: 0xF5B83D},
			Op{Kind: OpText, X: pad + w - bw, Y: y + 56 + (28-lineH(FontSmallB))/2, Text: label, Font: FontSmallB, Color: 0x1C1306})
		idx := 0
		if st.PrestigeAsk {
			idx = 1
		}
		H = append(H, Hit{X: pad + w - bw - 14, Y: y + 56, W: bw, H: 28, Action: ActPrestige, Index: idx, Key: true, Tip: "Prestige (you'll be asked to confirm)"})
		y += 104
	}
	// Today and how XP works.
	O = append(O, xcard(pad, y, w, 0, T.CardBg, T.Divider))
	ci := len(O) - 1
	cy := y + 14
	O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy, Text: "How you earn XP", Font: FontTitle, Color: T.Text})
	today := fmt.Sprintf("Today: %d / %d XP from everyday actions", s.DayXP, xp.DailyCap)
	O = append(O, Op{Kind: OpText, X: pad + w - 14 - m.Width(today, FontSmall), Y: cy + 3, Text: today, Font: FontSmall, Color: T.Text2})
	cy += 30
	O = append(O, BarOps(pad+14, cy, w-28, 6, float64(s.DayXP)/float64(xp.DailyCap), s.EquippedIn("bar"))...)
	cy += 16
	rows := [][2]string{
		{"Open AFKed", "+50 once a day"}, {"Launch a game", "+25, up to 3 games a day"}, {"Read a fresh briefing", "+50, up to 3 a day"},
		{"Time to Play", "+25, up to 3 a day"}, {"Open a build, guide or patch", "+15 each, up to 8 a day"}, {"Open a Toolkit or creator link", "+10 each, up to 5 a day"},
		{"Save something / favorite a creator", "+15 / +25"}, {"First look at a game · first launch", "+50 · +100, once per game"},
		{"Share AFKed with a friend", "+50 once a day"}, {"Achievements", "+100 to +5,000"},
	}
	for _, r := range rows {
		O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy, Text: r[0], Font: FontSmall, Color: T.Text},
			Op{Kind: OpText, X: pad + w - 14 - m.Width(r[1], FontSmall), Y: cy, Text: r[1], Font: FontSmall, Color: T.Text2})
		cy += lineH(FontSmall) + 6
	}
	note := fmt.Sprintf("Everyday XP stops at %d a day, and unlocks add up to %d more, so level 100 takes about a year and AFKed never competes with your games. Nothing is ever locked behind a level.", xp.DailyCap, xp.ExtraCap)
	for _, ln := range Wrap(m, note, FontSmall, w-28, 2) {
		O = append(O, Op{Kind: OpText, X: pad + 14, Y: cy + 4, Text: ln, Font: FontSmall, Color: Mix(acc, T.Text2, 0.5)})
		cy += lineH(FontSmall)
	}
	cy += 18
	O[ci].H = cy - y
	return O, H, cy
}

func prestigeName(p int) string {
	if p >= 1 && p <= len(xp.PrestigeNames) {
		return xp.PrestigeNames[p-1]
	}
	return "Master"
}

// FontBodyB: body text, semibold.
func FontBodyB() Font { return Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 650} }

func slotName(slot string) string {
	for _, s := range xp.Slots {
		if s.ID == slot {
			return s.Name
		}
	}
	return slot
}

// nextUnlock: the next level reward not yet owned.
func nextUnlock(s xp.State) (string, int) {
	for l := s.Level + 1; l <= xp.MaxLevel; l++ {
		for _, id := range xp.RewardsAtLevel(l, s.Prestige) {
			if _, ok := s.Unlocked[id]; !ok {
				return id, l
			}
		}
	}
	return "", 0
}

// previewOps: a reward's thumbnail (size×size).
func previewOps(m Measurer, r xp.Reward, x, y, size float64) []Op {
	T := Theme
	ops := []Op{{Kind: OpRoundRect, X: x, Y: y, W: size, H: size, Radius: 10, Fill: Mix(Color(r.Colors[1]), T.CardBg, 0.6)}}
	switch r.Slot {
	case "frame":
		ops = append(ops, FrameOps(x+size*0.14, y+size*0.14, size*0.72, r.ID)...)
		ops = append(ops, Op{Kind: OpRoundRect, X: x + size*0.24, Y: y + size*0.24, W: size * 0.52, H: size * 0.52, Radius: size * 0.26, Fill: Mix(Color(r.Colors[0]), 0x0B0B12, 0.75)})
	case "card":
		ops = append(ops, CardOps(m, x+2, y+size*0.3, size-4, size*0.4, r.ID)[:1]...)
		ops = append(ops, CardOps(m, x+2, y+size*0.3, size-4, size*0.4, r.ID)[1:len(CardOps(m, x+2, y+size*0.3, size-4, size*0.4, r.ID))-1]...)
	case "bar":
		ops = append(ops, BarOps(x+6, y+size/2-4, size-12, 8, 0.7, r.ID)...)
	case "theme", "background":
		ops = append(ops, Op{Kind: OpRoundRect, X: x + 6, Y: y + 6, W: size - 12, H: size - 12, Radius: 8, Fill: Color(r.Colors[1])},
			Op{Kind: OpRoundRect, X: x + 6, Y: y + size - 18, W: size - 12, H: 12, Radius: 6, Fill: Color(r.Colors[0])},
			Op{Kind: OpRoundRect, X: x + 12, Y: y + 12, W: size * 0.35, H: 6, Radius: 3, Fill: Color(r.Colors[2])})
	case "effect":
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: size / 100, Text: pathOf(poly(50+30*math.Cos(a), 50+30*math.Sin(a), 7, 4, a, 3)), Fill: Color(r.Colors[i%2*2])})
		}
		ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: size / 100, Text: pathOf(poly(50, 50, 16, 5, 0, 7)), Fill: Color(r.Colors[0])})
	case "title":
		// A nameplate: two rails and a gem.
		ops = append(ops, Op{Kind: OpRoundRect, X: x + size*0.12, Y: y + size*0.38, W: size * 0.76, H: size * 0.24, Radius: 4, Fill: Color(r.Colors[0])},
			Op{Kind: OpRoundRect, X: x + size*0.2, Y: y + size*0.46, W: size * 0.6, H: size * 0.08, Radius: 2, Fill: Color(r.Colors[2])},
			Op{Kind: OpPath, X: x, Y: y, W: size / 100, Text: pathOf(poly(50, 32, 9, 4, 0, 0)), Fill: Color(r.Colors[2])})
	case "logo":
		sc := (size - 16) / WordmarkWidth
		wh := (WordmarkBottom - WordmarkTop) * sc
		wy := y + size/2 + wh/2 - WordmarkBottom*sc
		if r.ID == "logo:inferno" {
			ops = append(ops, InfernoOps(x+8, y+size/2-wh/2, size-16, wh, 0.6)...)
		}
		ops = append(ops, Op{Kind: OpPath, X: x + 8, Y: wy, W: sc, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
			Op{Kind: OpPath, X: x + 8, Y: wy, W: sc, Text: WordmarkEd, Fill: TokBrandCloudWhite},
			Op{Kind: OpPath, X: x + 8, Y: wy, W: sc, Text: WordmarkDot, Fill: TokBrandAfkPurple})
	case "badge":
		if strings.HasPrefix(r.ID, "insignia:") {
			n := 0
			fmt.Sscanf(r.ID, "insignia:p%d", &n)
			ops = append(ops, InsigniaOps(x+size*0.12, y+size*0.12, size*0.76, n)...)
		} else {
			ops = append(ops, masteryBadge(x+size*0.12, y+size*0.12, size*0.76, r)...)
		}
	}
	return ops
}

// masteryBadge: a game mastery tier badge.
func masteryBadge(x, y, size float64, r xp.Reward) []Op {
	k := size / 100
	var ops []Op
	add := func(ps []pt, c uint32) {
		ops = append(ops, Op{Kind: OpPath, X: x, Y: y, W: k, Text: pathOf(ps), Fill: Color(c)})
	}
	add(poly(50, 50, 48, 6, 0, 0), r.Colors[1])
	add(poly(50, 50, 42, 6, 0, 0), r.Colors[0])
	add(poly(50, 50, 22, 5, 0, 10), r.Colors[2])
	return ops
}

// lockerView: slot chips, then every cosmetic for the slot with preview,
// rarity, locked state and its unlock condition; equip or restore default.
func lockerView(m Measurer, s xp.State, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y := 0.0
	slot := st.LockerSlot
	if slot == "" {
		slot = "frame"
	}
	x := pad
	for _, sl := range xp.Slots {
		f := FontSmallB
		tw := m.Width(sl.Name, f) + 20
		if x+tw > pad+w {
			x = pad
			y += 34
		}
		sel := sl.ID == slot
		fill, col := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
		if sel {
			fill, col = Mix(TokBrandAfkPurple, T.CardBg, 0.45), T.Text
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: 28, Radius: 14, Fill: fill, Border: T.Divider, HasBorder: !sel},
			Op{Kind: OpText, X: x + 10, Y: y + (28-lineH(f))/2, Text: sl.Name, Font: f, Color: col})
		H = append(H, Hit{X: x, Y: y, W: tw, H: 28, Action: ActLockerSlot, URL: sl.ID, Key: true, Tip: sl.Name})
		x += tw + 6
	}
	y += 42
	var items []xp.Reward
	if slot == "badge" {
		for id := range s.Unlocked {
			if strings.HasPrefix(id, "mastery:") {
				r, _ := xp.RewardByID(id)
				items = append(items, r)
			}
		}
	}
	for _, r := range xp.AllRewards() {
		if r.Slot == slot {
			items = append(items, r)
		}
	}
	owned := 0
	for _, r := range items {
		if _, ok := s.Unlocked[r.ID]; ok {
			owned++
		}
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("%d of %d %s unlocked · every reward is cosmetic and earned by playing any game", owned, len(items), strings.ToLower(slotName(slot))), Font: FontSmall, Color: T.Text2})
	y += 24
	cols := int(math.Max(1, math.Floor((w+10)/170)))
	cw := (w - float64(cols-1)*10) / float64(cols)
	ch := 172.0
	equipped := s.EquippedIn(slot)
	badges := map[string]bool{}
	for _, b := range s.Badges() {
		badges[b] = true
	}
	for i, r := range items {
		cx := pad + float64(i%cols)*(cw+10)
		cy := y + float64(i/cols)*(ch+10)
		_, have := s.Unlocked[r.ID]
		isEq := r.ID == equipped || badges[r.ID]
		border := T.Divider
		if isEq {
			border = TokBrandAfkPurple
		}
		O = append(O, xcard(cx, cy, cw, ch, T.CardBg, border))
		pv := previewOps(m, r, cx+(cw-84)/2, cy+12, 84)
		if !have {
			for k := range pv {
				pv[k].Fill = Mix(pv[k].Fill, T.CardBg, 0.72)
				pv[k].Color = Mix(pv[k].Color, T.CardBg, 0.6)
			}
		}
		O = append(O, pv...)
		if !have {
			O = append(O, lockGlyph(cx+cw/2, cy+54)...)
		}
		name := r.Name
		O = append(O, Op{Kind: OpText, X: cx + 12, Y: cy + 104, Text: trimTo(m, name, FontBodyB(), cw-24), Font: FontBodyB(), Color: T.Text},
			Op{Kind: OpText, X: cx + 12, Y: cy + 124, Text: r.Rarity + " · " + collName(r.Collection), Font: FontBadge, Color: rarityColor(r.Rarity)})
		switch {
		case isEq:
			O = append(O, Op{Kind: OpText, X: cx + 12, Y: cy + 146, Text: "Equipped", Font: FontSmallB, Color: TokBrandAfkPurple})
			if slot == "badge" || !strings.HasSuffix(r.ID, ":original") {
				lbl := "Reset"
				if slot == "badge" {
					lbl = "Remove"
				}
				lw := m.Width(lbl, FontSmall)
				O = append(O, Op{Kind: OpText, X: cx + cw - 12 - lw, Y: cy + 147, Text: lbl, Font: FontSmall, Color: T.Text2})
				H = append(H, Hit{X: cx + cw - 18 - lw, Y: cy + 140, W: lw + 12, H: 26, Action: ActUnequip, URL: slot + "|" + r.ID, Key: true, Tip: lbl})
			}
		case have:
			O = append(O, Op{Kind: OpRoundRect, X: cx + 12, Y: cy + 140, W: 64, H: 24, Radius: 12, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.5)},
				Op{Kind: OpText, X: cx + 24, Y: cy + 140 + (24-lineH(FontSmallB))/2, Text: "Equip", Font: FontSmallB, Color: T.Text})
			H = append(H, Hit{X: cx, Y: cy, W: cw, H: ch, Action: ActEquip, URL: r.ID, Key: true, Tip: "Equip " + r.Name})
		default:
			O = append(O, Op{Kind: OpText, X: cx + 12, Y: cy + 146, Text: trimTo(m, "Unlock: "+r.Unlock, FontSmall, cw-24), Font: FontSmall, Color: T.Text2})
		}
	}
	rowsN := (len(items) + cols - 1) / cols
	return O, H, y + float64(rowsN)*(ch+10)
}

func lockGlyph(cx, cy float64) []Op {
	return []Op{{Kind: OpRoundRect, X: cx - 9, Y: cy - 2, W: 18, H: 14, Radius: 3, Fill: 0xD4D4DE},
		{Kind: OpStroke, X: cx, Y: cy - 2, Pts: []float64{-5, 0, -5, -5, -3, -8, 3, -8, 5, -5, 5, 0}, Color: 0xD4D4DE, W: 2.4}}
}

func trimTo(m Measurer, s string, f Font, w float64) string {
	if m.Width(s, f) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && m.Width(string(r)+"…", f) > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

func collName(id string) string {
	for _, c := range xp.Collections {
		if c.ID == id {
			return c.Name
		}
	}
	if id == "mastery" {
		return "Mastery"
	}
	return id
}

// achievementsView: by category, earned first; hidden ones stay hidden
// until earned (or nearly there).
func achievementsView(m Measurer, s xp.State, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	y := 0.0
	all := xp.AllAchievements()
	got := 0
	for _, a := range all {
		if _, ok := s.Unlocked[a.ID]; ok {
			got++
		}
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("%d of %d earned", got, len(all)), Font: FontTitle, Color: T.Text})
	O = append(O, BarOps(pad+180, y+8, w-180, 8, float64(got)/float64(len(all)), s.EquippedIn("bar"))...)
	y += 34
	cat := ""
	cols := 1
	if w >= 600 {
		cols = 2
	}
	cw := (w - float64(cols-1)*10) / float64(cols)
	col := 0
	rowY := y
	for _, a := range all {
		if a.Category != cat {
			if col != 0 {
				rowY += 82
				col = 0
			}
			cat = a.Category
			O = append(O, Op{Kind: OpText, X: pad, Y: rowY + 6, Text: cat, Font: FontSmallB, Color: T.Text2})
			rowY += 30
		}
		cx := pad + float64(col)*(cw+10)
		_, done := s.Unlocked[a.ID]
		have, need := s.AchievementProgress(a)
		hidden := a.Hidden && !done && float64(have) < float64(need)*0.8
		border := T.Divider
		if done {
			border = Mix(0xF5B83D, T.CardBg, 0.5)
		}
		O = append(O, xcard(cx, rowY, cw, 72, T.CardBg, border))
		medal := poly(50, 50, 44, 8, math.Pi/8, 0)
		mc := Color(0x3A3A4A)
		if done {
			mc = 0xF5B83D
		}
		O = append(O, Op{Kind: OpPath, X: cx + 12, Y: rowY + 14, W: 0.44, Text: pathOf(medal), Fill: mc},
			Op{Kind: OpPath, X: cx + 12, Y: rowY + 14, W: 0.44, Text: pathOf(poly(50, 50, 22, 5, 0, 10)), Fill: Mix(0xFFFFFF, mc, 0.4)})
		name, desc := a.Name, a.Desc
		if hidden {
			name, desc = "Hidden achievement", "Keep playing. It reveals itself."
		}
		nc := T.Text
		if !done {
			nc = Mix(T.Text, T.CardBg, 0.25)
		}
		O = append(O, Op{Kind: OpText, X: cx + 66, Y: rowY + 10, Text: trimTo(m, name, FontBodyB(), cw-150), Font: FontBodyB(), Color: nc},
			Op{Kind: OpText, X: cx + 66, Y: rowY + 30, Text: trimTo(m, desc, FontSmall, cw-80), Font: FontSmall, Color: T.Text2})
		xpS := fmt.Sprintf("+%s XP", comma(a.XP))
		O = append(O, Op{Kind: OpText, X: cx + cw - 12 - m.Width(xpS, FontBadge), Y: rowY + 12, Text: xpS, Font: FontBadge, Color: Mix(0xF5B83D, T.Text2, 0.3)})
		if !done && !hidden && need > 1 {
			O = append(O, BarOps(cx+66, rowY+54, cw-130, 5, float64(have)/float64(need), s.EquippedIn("bar"))...)
			ps := fmt.Sprintf("%d/%d", have, need)
			O = append(O, Op{Kind: OpText, X: cx + cw - 12 - m.Width(ps, FontBadge), Y: rowY + 48, Text: ps, Font: FontBadge, Color: T.Text2})
		} else if done {
			O = append(O, Op{Kind: OpText, X: cx + 66, Y: rowY + 50, Text: "Earned", Font: FontBadge, Color: 0xF5B83D})
		}
		col++
		if col == cols {
			col = 0
			rowY += 82
		}
	}
	if col != 0 {
		rowY += 82
	}
	return O, nil, rowY
}

// passportView: games explored and launched, genre coverage, mastery.
func passportView(m Measurer, b briefing.Briefing, s xp.State, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	acc, deep := themeColor(s)
	var O []Op
	y := 0.0
	// Passport cover.
	O = append(O, xcard(pad, y, w, 150, Mix(deep, T.CardBg, 0.4), Mix(acc, T.CardBg, 0.5)))
	O = append(O, BackgroundOps(pad, y, w, 150, s.EquippedIn("background"))...)
	O = append(O, Op{Kind: OpText, X: pad + 18, Y: y + 16, Text: "GAMING PASSPORT", Font: Font{Size: 12, Line: 16, Weight: 800, Tracking: 2}, Color: Mix(acc, 0xFFFFFF, 0.4)})
	O = append(O, FrameOps(pad+18, y+42, 84, s.EquippedIn("frame"))...)
	O = append(O, Op{Kind: OpRoundRect, X: pad + 25, Y: y + 49, W: 70, H: 70, Radius: 35, Fill: 0x0B0B12})
	O = append(O, EmblemOps(pad+28, y+52, 64, s.Level, s.Prestige)...)
	name := b.Profile.Name
	if name == "" {
		name = "Player"
	}
	tr, _ := xp.RewardByID(s.EquippedIn("title"))
	O = append(O, Op{Kind: OpText, X: pad + 122, Y: y + 46, Text: name, Font: Font{Size: 22, Line: 28, Weight: 800}, Color: T.Text},
		Op{Kind: OpText, X: pad + 122, Y: y + 76, Text: fmt.Sprintf("Level %d · %s · “%s”", s.Level, xp.RankAt(s.Level).Name, tr.Name), Font: FontSmall, Color: T.Text2},
		Op{Kind: OpText, X: pad + 122, Y: y + 98, Text: fmt.Sprintf("%d games explored · %d launched · since %s", len(s.Explored), len(s.Launched), s.Started), Font: FontSmall, Color: T.Text2})
	bx := pad + 122
	for _, id := range s.Badges() {
		r, _ := xp.RewardByID(id)
		O = append(O, previewOps(m, r, bx, y+118, 26)...)
		bx += 30
	}
	y += 164
	// Genre coverage.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Genres explored", Font: FontTitle, Color: T.Text})
	y += 30
	genres := []string{"shooter", "rpg", "strategy", "survival", "sandbox", "mmo", "moba", "racing", "sports", "fighting", "card game", "cozy", "roguelike", "horror", "story", "co-op"}
	cols := 2
	if w < 520 {
		cols = 1
	}
	cw := (w - float64(cols-1)*16) / float64(cols)
	for i, g := range genres {
		cx := pad + float64(i%cols)*(cw+16)
		cy := y + float64(i/cols)*28
		n := s.Counters["explored_genre:"+g]
		lbl := map[string]string{"rpg": "RPG", "mmo": "MMO", "moba": "MOBA", "card game": "Card games", "co-op": "Co-op"}[g]
		if lbl == "" {
			lbl = strings.ToUpper(g[:1]) + g[1:]
		}
		O = append(O, Op{Kind: OpText, X: cx, Y: cy, Text: lbl, Font: FontSmall, Color: T.Text})
		O = append(O, BarOps(cx+110, cy+6, cw-150, 6, math.Min(1, float64(n)/5), s.EquippedIn("bar"))...)
		O = append(O, Op{Kind: OpText, X: cx + cw - 30, Y: cy, Text: fmt.Sprint(n), Font: FontSmallB, Color: T.Text2})
	}
	y += float64((len(genres)+cols-1)/cols)*28 + 12
	// Mastery by game.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Game mastery", Font: FontTitle, Color: T.Text})
	y += 26
	for _, ln := range Wrap(m, "How much you've used AFKed for each game (not your in-game skill). Bronze 100 · Silver 500 · Gold 1,500 · Platinum 4,000 · Legendary 10,000 game XP.", FontSmall, w, 2) {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 10
	type gm struct {
		key string
		x   int
	}
	var games []gm
	for k, v := range s.Mastery {
		games = append(games, gm{k, v})
	}
	for i := 0; i < len(games); i++ {
		for j := i + 1; j < len(games); j++ {
			if games[j].x > games[i].x {
				games[i], games[j] = games[j], games[i]
			}
		}
	}
	names := map[string]string{}
	for k, v := range s.Names {
		names[k] = v
	}
	for _, g := range b.MyGames {
		names[g.Key] = g.Name
	}
	if len(games) == 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Launch a game with AFKed running to start its mastery.", Font: FontSmall, Color: T.Text2})
		y += 24
	}
	for _, g := range games {
		t := xp.MasteryTier(g.x)
		nm := names[g.key]
		if nm == "" {
			nm = g.key
		}
		O = append(O, xcard(pad, y, w, 52, T.CardBg, T.Divider))
		if t > 0 {
			r, _ := xp.RewardByID(fmt.Sprintf("mastery:%s:%d", g.key, t))
			O = append(O, masteryBadge(pad+10, y+8, 36, r)...)
		}
		O = append(O, Op{Kind: OpText, X: pad + 56, Y: y + 8, Text: trimTo(m, nm, FontBodyB(), w-240), Font: FontBodyB(), Color: T.Text})
		next := ""
		frac := 1.0
		if t < len(xp.MasteryThresholds) {
			lo := 0
			if t > 0 {
				lo = xp.MasteryThresholds[t-1]
			}
			hi := xp.MasteryThresholds[t]
			frac = float64(g.x-lo) / float64(hi-lo)
			next = fmt.Sprintf("%s / %s to %s", comma(g.x), comma(hi), xp.MasteryNames[t])
		} else {
			next = comma(g.x) + " game XP · Legendary"
		}
		tier := "No tier yet"
		if t > 0 {
			tier = xp.MasteryNames[t-1]
		}
		O = append(O, Op{Kind: OpText, X: pad + 56, Y: y + 28, Text: tier + " · " + next, Font: FontSmall, Color: T.Text2})
		O = append(O, BarOps(pad+w-160, y+22, 146, 6, frac, s.EquippedIn("bar"))...)
		y += 60
	}
	y += 8
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Your Passport lives on this PC. Legacy rewards reflect local history, not a verified identity.", Font: FontSmall, Color: T.Text2})
	return O, nil, y + 24
}

// celebrate: a level-up, unlock or achievement as a small notice that drops
// down beneath the header's level pill (founder, 2026-12-12: small, no
// clicking out). It says what you got; a reward gets "Equip now". It fades
// on its own (st.CelebrateT: 0..1 entrance, CelebrateOut: 0..1 exit);
// clicking it elsewhere dismisses it. Nothing behind it is dimmed.
func celebrate(L *Layout, m Measurer, s xp.State, c xp.Celebration, st UIState, width, total float64) {
	T := Theme
	acc, deep := themeColor(s)
	w := math.Min(width-24, 340)
	px, py, pw, ph := L.XPPill[0], L.XPPill[1], L.XPPill[2], L.XPPill[3]
	x := width - 12 - w
	if pw > 0 {
		x = math.Min(math.Max(px+pw-w, 12), width-12-w) // right edge under the pill
	}
	y := py + ph + 8
	if pw == 0 {
		y = 56
	}
	in := st.CelebrateT
	if in <= 0 {
		in = 1
	}
	ease := 1 - math.Pow(1-in, 3)
	a := ease * (1 - st.CelebrateOut)
	y -= 14*(1-ease) + 10*st.CelebrateOut
	head := map[string]string{"level": "Level up", "milestone": "New reward", "achievement": "Achievement unlocked", "prestige": "Prestige", "mastery": "Game mastery"}[c.Kind]
	title := c.Title
	detail := c.Detail
	var reward *xp.Reward
	if len(c.Reward) > 0 {
		if r, ok := xp.RewardByID(c.Reward[0]); ok {
			reward = &r
			detail = "You got: " + r.Name
			if n := len(c.Reward) - 1; n > 0 {
				detail += fmt.Sprintf(" +%d more", n)
			}
		}
	}
	h := 64.0
	icon := 40.0
	var O []Op
	O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 14, Fill: Mix(deep, T.CardBg, 0.25), Border: Mix(acc, T.CardBg, 0.55), HasBorder: true})
	ix, iy := x+12, y+(h-icon)/2
	// The equipped level-up effect plays around the icon.
	O = append(O, EffectOps(ix+icon/2, iy+icon/2, icon/2+2, s.EquippedIn("effect"), in)...)
	switch {
	case reward != nil:
		O = append(O, previewOps(m, *reward, ix, iy, icon)...)
	case c.Kind == "prestige":
		O = append(O, InsigniaOps(ix, iy, icon, s.Prestige)...)
	default:
		O = append(O, EmblemOps(ix, iy, icon, max(s.Level, c.Level), s.Prestige)...)
	}
	tx := ix + icon + 10
	btnW := 0.0
	if reward != nil {
		btnW = m.Width("Equip now", FontSmallB) + 22
	}
	tw := x + w - tx - 12 - btnW - 6
	line := head + " · " + title
	if strings.HasPrefix(title, "Level ") && c.Kind == "level" {
		line = title // "Level 13" says it
	}
	O = append(O, Op{Kind: OpText, X: tx, Y: y + 10, Text: trimTo(m, line, FontSmallB, tw), Font: FontSmallB, Color: T.Text},
		Op{Kind: OpText, X: tx, Y: y + 32, Text: trimTo(m, detail, FontSmall, tw), Font: FontSmall, Color: Mix(acc, T.Text2, 0.35)})
	var hits []Hit
	if reward != nil {
		bx, by := x+w-12-btnW, y+(h-28)/2
		O = append(O, Op{Kind: OpRoundRect, X: bx, Y: by, W: btnW, H: 28, Radius: 14, Fill: TokBrandAfkPurple},
			Op{Kind: OpText, X: bx + 11, Y: by + (28-lineH(FontSmallB))/2, Text: "Equip now", Font: FontSmallB, Color: TokBrandCloudWhite})
		hits = append(hits, Hit{X: bx, Y: by, W: btnW, H: 28, Action: ActCelebrate, Index: 1, Key: true, Tip: "Equip " + reward.Name})
	}
	hits = append(hits, Hit{X: x, Y: y, W: w, H: h, Action: ActCelebrate, Index: 0, Tip: head + ": " + title})
	if a < 1 { // text has no opacity: fade by mixing toward the panel
		fade := func(c *Color) {
			if *c != 0 { // 0 = none
				*c = Mix(*c, T.PanelBg, a)
			}
		}
		for i := range O {
			fade(&O[i].Color)
			fade(&O[i].Fill)
			fade(&O[i].Border)
		}
	}
	L.Top = append(L.Top, O...)
	// The notice's hits come first (it sits on top).
	L.Hits = append(hits, L.Hits...)
}
