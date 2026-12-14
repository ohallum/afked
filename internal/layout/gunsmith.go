package layout

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/buildlab"
)

// The Call of Duty Gunsmith (founder, 2026-12-12): "build them exactly
// like I'm building them in the game … compare them and see which ones are
// better for long or mid range". The weapon in the middle, its attachment
// slots around it as the game lays them out, the range it leans to, the
// top loadouts ranked by AFKed, and a side-by-side compare.

// gunsmithPicks: the briefing's published loadouts, ranked.
func gunsmithPicks(b briefing.Briefing, now time.Time) []buildlab.LoadoutPick {
	mb := briefing.MetaFor(b)
	var in []buildlab.LoadoutPick
	for _, p := range mb.Picks {
		if p.Evidence == briefing.EvStatistical {
			continue
		}
		lp := buildlab.LoadoutPick{Weapon: p.Name, UseCase: p.UseCase, Source: p.Source, URL: p.URL, Published: p.Published, Slots: map[string]string{}}
		for _, sl := range p.Slots {
			n := strings.ToLower(sl.Name)
			if n == "weapon" || n == "primary" || n == "gun" {
				lp.Weapon = sl.Value
				continue
			}
			if g := buildlab.GunsmithSlot(sl.Name); g != "" && lp.Slots[g] == "" {
				lp.Slots[g] = sl.Value
			} else {
				lp.Extra = append(lp.Extra, sl.Name+": "+sl.Value)
			}
		}
		// A gun a creator named without its attachments still ranks
		// (founder, 2026-12-13: "I cant see any COD guns"); its build is
		// at the linked moment of the video.
		in = append(in, lp)
	}
	var up, down []string
	for _, m := range mb.Rising {
		up = append(up, m.Subject)
	}
	for _, m := range mb.Falling {
		down = append(down, m.Subject)
	}
	return buildlab.RankLoadouts(in, up, down, now)
}

// gunsmithRows: the Gunsmith's two rows of slots (above and below the gun).
var gunsmithRows = [2][]string{buildlab.GunsmithSlots[:5], buildlab.GunsmithSlots[5:]}

func labGunsmith(m Measurer, s *LabState, st UIState, pad, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	ops, hit, hh := labInput(m, s, st, "weapon", "Weapon", s.Draft.Config["weapon"], "Which gun? (e.g. XM4)", "", pad, y, w)
	O = append(O, ops...)
	H = append(H, hit)
	y += hh + 12
	// Suggestions while typing: the weapons in published loadouts (audit
	// 2026-12-14 P2: the field was free text with no suggestions). AFKed
	// bundles no weapon list, so these are the ones its sources name.
	if s.Field == "weapon" {
		if sug := WeaponSuggestions(s, s.Draft.Config["weapon"]); len(sug) > 0 {
			cx := pad
			for i, wn := range sug {
				cw := m.Width(wn, FontSmallB) + 22
				if cx+cw > pad+w {
					break
				}
				fill, border := Mix(TokBrandAfkPurple, T.CardBg, 0.3), Color(0)
				if i == s.SugIdx {
					fill, border = Mix(TokBrandAfkPurple, T.CardBg, 0.6), Color(0xA78BFA) // Enter takes this one
				}
				O = append(O, Op{Kind: OpRoundRect, X: cx, Y: y - 6, W: cw, H: 26, Radius: 13, Fill: fill, Border: border, HasBorder: border != 0},
					Op{Kind: OpText, X: cx + 11, Y: y - 6 + (26-lineH(FontSmallB))/2, Text: wn, Font: FontSmallB, Color: T.Text})
				H = append(H, Hit{X: cx, Y: y - 6, W: cw, H: 26, Action: ActLab, URL: "gsweapon:" + wn, Key: true, Tip: "Use the " + wn})
				cx += cw + 6
			}
			y += 30
		}
	}

	// The bench: a dark panel, the weapon's name across the middle and a
	// slot box for each attachment above and below, joined to it.
	slots := buildlab.GunsmithOf(s.Draft.Config)
	n := len(slots)
	gap := 8.0
	bw := (w - 28 - 4*gap) / 5
	bh := 52.0
	panelH := 14 + bh + 22 + 44 + 22 + bh + 14
	bench := Mix(0x000000, T.CardBg, 0.45)
	O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: w, H: panelH, Radius: 12, Fill: bench, Border: T.Divider, HasBorder: true})
	midY := y + 14 + bh + 22
	weapon := strings.TrimSpace(s.Draft.Config["weapon"])
	wf := Font{Size: 24, Line: 30, Weight: 800}
	wt := weapon
	wc := T.Text
	if wt == "" {
		wt, wc = "No weapon yet", T.Text3
	}
	wt = trimTo(m, wt, wf, w-40)
	O = append(O, Op{Kind: OpLine, X: pad + 14, Y: midY + 22, W: w - 28, H: 1, Fill: Mix(T.Text3, bench, 0.35)},
		Op{Kind: OpRoundRect, X: pad + (w-m.Width(wt, wf))/2 - 14, Y: midY + 7, W: m.Width(wt, wf) + 28, H: 30, Radius: 6, Fill: bench},
		Op{Kind: OpText, X: pad + (w-m.Width(wt, wf))/2, Y: midY + 22 - lineH(wf)/2, Text: wt, Font: wf, Color: wc})
	for r, row := range gunsmithRows {
		by := y + 14
		if r == 1 {
			by = midY + 44 + 22
		}
		for i, sl := range row {
			bx := pad + 14 + float64(i)*(bw+gap)
			v := slots[sl]
			id := "gs." + sl
			focus := s.Field == id && st.SearchFocus
			fill, border := Mix(0xFFFFFF, bench, 0.03), Mix(T.Text3, bench, 0.4)
			if v != "" {
				fill, border = Mix(TokBrandAfkPurple, bench, 0.22), Mix(TokBrandAfkPurple, bench, 0.7)
			}
			if focus {
				border = TokBrandAfkPurple
			}
			// The joint to the gun.
			jx := bx + bw/2
			if r == 0 {
				O = append(O, Op{Kind: OpLine, X: jx, Y: by + bh, W: 1, H: midY + 22 - (by + bh), Fill: Mix(border, bench, 0.6)})
			} else {
				O = append(O, Op{Kind: OpLine, X: jx, Y: midY + 22, W: 1, H: by - (midY + 22), Fill: Mix(border, bench, 0.6)})
			}
			O = append(O, Op{Kind: OpRoundRect, X: bx, Y: by, W: bw, H: bh, Radius: 6, Fill: fill, Border: border, HasBorder: true},
				Op{Kind: OpText, X: bx + 8, Y: by + 6, Text: trimTo(m, sl, FontBadge, bw-16), Font: FontBadge, Color: T.Text3})
			vf := FontSmallB
			vy := by + 24
			switch {
			case focus:
				O = append(O, editLines(m, v, []string{trimTo(m, v, vf, bw-20)}, []int{0}, bx+8, vy, vf, st.Sel, true, fill)...)
				if v == "" {
					O = append(O, Op{Kind: OpRoundRect, X: bx + 9, Y: vy, W: 1.5, H: lineH(vf), Fill: TokBrandAfkPurple})
				}
			case v == "":
				O = append(O, Op{Kind: OpText, X: bx + 8, Y: vy, Text: "Empty", Font: FontSmall, Color: Mix(T.Text3, bench, 0.7)})
			default:
				O = append(O, Op{Kind: OpText, X: bx + 8, Y: vy, Text: trimTo(m, v, vf, bw-16), Font: vf, Color: T.Text})
			}
			tip := "Type the " + strings.ToLower(sl) + " attachment"
			if v != "" {
				tip = sl + ": " + v
			}
			H = append(H, Hit{X: bx, Y: by, W: bw, H: bh, Action: ActLabField, URL: id, Key: true, Tip: tip})
		}
	}
	y += panelH + 10

	// Attachments used, like the game's pips.
	lbl := fmt.Sprintf("%d of %d attachments", n, buildlab.GunsmithLimit)
	col := T.Text2
	if n > buildlab.GunsmithLimit {
		lbl = fmt.Sprintf("%d attachments: more than %d needs the Gunfighter wildcard", n, buildlab.GunsmithLimit)
		col = T.Warning
	}
	for i := 0; i < buildlab.GunsmithLimit; i++ {
		f := Mix(T.Text3, T.CardBg, 0.35)
		if i < n {
			f = TokBrandAfkPurple
		}
		O = append(O, Op{Kind: OpRoundRect, X: pad + float64(i)*16, Y: y + 4, W: 12, H: 12, Radius: 3, Fill: f})
	}
	O = append(O, Op{Kind: OpText, X: pad + float64(buildlab.GunsmithLimit)*16 + 6, Y: y + 10 - lineH(FontSmall)/2, Text: lbl, Font: FontSmall, Color: col})
	y += 28

	// Range: where this build fights, and why AFKed says so.
	mine := buildlab.LoadoutRange(weapon, s.Draft.Config["range"], slots)
	if weapon != "" || n > 0 {
		ro, rh := rangeMeter(m, "Best range", mine, pad, y, w)
		O = append(O, ro...)
		y += rh + 12
	}

	// Compare with a top loadout.
	if s.GsCmp > 0 && s.GsCmp <= len(s.Picks) {
		co, ch, cH := gunsmithCompare(m, s, mine, s.Picks[s.GsCmp-1], pad, y, w)
		O = append(O, co...)
		H = append(H, ch...)
		y += cH + 12
	}

	// The ranking.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Top loadouts right now", Font: FontBodyB(), Color: T.Text})
	y += lineH(FontBodyB()) + 2
	for _, ln := range Wrap(m, "AFKed's ranking: how many sources name the weapon, the latest patch's buffs and nerfs, and how recent. Range comes from the source, or from the attachments' names. No weapon stats are bundled.", FontSmall, w, 3) {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text3})
		y += lineH(FontSmall)
	}
	y += 8
	if len(s.Picks) == 0 {
		msg := "No published loadouts in your sources yet. They appear here as guides and creators post them."
		if s.Src == nil && s.Game.Key != "" && s.OnScreen != "" && !SameGame(s.OnScreen, s.Game.Key) {
			msg = "Loading " + s.Game.Name + "'s loadouts… (open its briefing once if this stays empty)"
		}
		for _, ln := range Wrap(m, msg, FontSmall, w, 2) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 8
	}
	for i, p := range s.Picks {
		if i == 10 {
			break
		}
		rh := 58.0
		O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: w, H: rh, Radius: 10, Fill: Mix(0xFFFFFF, T.CardBg, 0.03), Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: pad + 12, Y: y + 10, Text: fmt.Sprintf("#%d", p.Rank), Font: Font{Size: 18, Line: 22, Weight: 800}, Color: Mix(TokBrandAfkPurple, T.Text, 0.4)})
		nx := pad + 54
		name := p.Weapon
		if p.Trend > 0 {
			name = "▲ " + name
		} else if p.Trend < 0 {
			name = "▼ " + name
		}
		btnW := 150.0
		O = append(O, Op{Kind: OpText, X: nx, Y: y + 9, Text: trimTo(m, name, FontBodyB(), w-nx+pad-btnW-80), Font: FontBodyB(), Color: T.Text})
		meta := fmt.Sprintf("%s range · %d attachments", p.Range.Range, len(p.Slots))
		if len(p.Slots) == 0 {
			meta = "Attachments in the video ↗"
		}
		if p.Sources > 1 {
			meta += fmt.Sprintf(" · named by %d sources", p.Sources)
		}
		if p.Source != "" {
			meta += " · " + p.Source
		}
		O = append(O, Op{Kind: OpText, X: nx, Y: y + 32, Text: trimTo(m, meta, FontSmall, w-nx+pad-btnW-12), Font: FontSmall, Color: T.Text2})
		bx := pad + w - btnW - 10
		cmpSel := s.GsCmp == p.Rank
		cl := "Compare"
		if cmpSel {
			cl = "Comparing"
		}
		for j, b := range []struct{ l, cmd, tip string }{{"Use", fmt.Sprintf("gsuse:%d", p.Rank), "Put this loadout in the Gunsmith"}, {cl, fmt.Sprintf("gscmp:%d", p.Rank), "Compare it with yours, slot by slot"}} {
			bwj := 56.0
			if j == 1 {
				bwj = 86
			}
			fill := Mix(0xFFFFFF, T.CardBg, 0.06)
			if j == 0 || (j == 1 && cmpSel) {
				fill = Mix(TokBrandAfkPurple, T.CardBg, 0.5)
			}
			O = append(O, Op{Kind: OpRoundRect, X: bx, Y: y + 15, W: bwj, H: 28, Radius: 14, Fill: fill},
				Op{Kind: OpText, X: bx + (bwj-m.Width(b.l, FontSmallB))/2, Y: y + 15 + (28-lineH(FontSmallB))/2, Text: b.l, Font: FontSmallB, Color: T.Text})
			H = append(H, Hit{X: bx, Y: y + 15, W: bwj, H: 28, Action: ActLab, URL: b.cmd, Key: true, Tip: b.tip})
			bx += bwj + 8
		}
		if p.URL != "" {
			H = append(H, Hit{X: nx, Y: y + 30, W: 200, H: 20, Action: ActOpen, URL: p.URL, Tip: "Open the source"})
		}
		y += rh + 8
	}
	return O, H, y
}

// rangeMeter: Close | Mid | Long with this build's range lit, and why.
func rangeMeter(m Measurer, label string, r buildlab.RangeRead, x, y, w float64) ([]Op, float64) {
	T := Theme
	var O []Op
	O = append(O, Op{Kind: OpText, X: x, Y: y, Text: label, Font: FontSmall, Color: T.Text2})
	y0 := y
	y += lineH(FontSmall) + 4
	segW := (w - 8) / 3
	for i, rg := range []string{buildlab.RangeClose, buildlab.RangeMid, buildlab.RangeLong} {
		sx := x + float64(i)*(segW+4)
		fill, col := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text3
		if rg == r.Range {
			fill, col = Mix(TokBrandAfkPurple, T.CardBg, 0.55), T.Text
		}
		O = append(O, Op{Kind: OpRoundRect, X: sx, Y: y, W: segW, H: 26, Radius: 6, Fill: fill},
			Op{Kind: OpText, X: sx + (segW-m.Width(rg, FontSmallB))/2, Y: y + (26-lineH(FontSmallB))/2, Text: rg, Font: FontSmallB, Color: col})
	}
	y += 32
	why := r.Reasons
	if len(why) > 3 {
		why = why[:3]
	}
	for _, ln := range why {
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: trimTo(m, ln, FontSmall, w), Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	return O, y - y0
}

// gunsmithCompare: yours and a top loadout, slot by slot, with each one's
// range and which suits long, mid and close range better.
func gunsmithCompare(m Measurer, s *LabState, mine buildlab.RangeRead, p buildlab.LoadoutPick, x, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	y0 := y
	slots := buildlab.GunsmithOf(s.Draft.Config)
	yours := strings.TrimSpace(s.Draft.Config["weapon"])
	if yours == "" {
		yours = "Yours"
	}
	noAtt := len(p.Slots) == 0 // the creator named the gun; the rest is in the video
	rows := 0
	for _, sl := range buildlab.GunsmithSlots {
		if slots[sl] != "" || p.Slots[sl] != "" {
			rows++
		}
	}
	rowH := lineH(FontSmall) + 8
	h := 40 + float64(rows+2)*rowH + 54
	O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: Mix(0xFFFFFF, T.CardBg, 0.03), Border: T.Divider, HasBorder: true})
	c0, c1, c2 := x+14, x+14+w*0.22, x+14+w*0.6
	cw1, cw2 := w*0.38-10, w*0.4-24
	y += 12
	O = append(O, Op{Kind: OpText, X: c0, Y: y, Text: "Compare", Font: FontBodyB(), Color: T.Text},
		Op{Kind: OpText, X: c1, Y: y, Text: trimTo(m, yours, FontSmallB, cw1), Font: FontSmallB, Color: Mix(TokBrandAfkPurple, T.Text, 0.4)},
		Op{Kind: OpText, X: c2, Y: y, Text: trimTo(m, fmt.Sprintf("#%d %s", p.Rank, p.Weapon), FontSmallB, cw2), Font: FontSmallB, Color: T.Text})
	y += 28
	line := func(label, a, b string, diff bool) {
		ca, cb := T.Text, T.Text
		if diff {
			ca, cb = Mix(TokBrandAfkPurple, T.Text, 0.4), T.Text
		}
		if a == "" {
			a, ca = "Empty", T.Text3
		}
		if b == "" {
			b, cb = "Empty", T.Text3
			if noAtt {
				b = "In the video" // not published, not empty (audit v0.81.1)
			}
		}
		O = append(O, Op{Kind: OpText, X: c0, Y: y, Text: label, Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: c1, Y: y, Text: trimTo(m, a, FontSmall, cw1), Font: FontSmall, Color: ca},
			Op{Kind: OpText, X: c2, Y: y, Text: trimTo(m, b, FontSmall, cw2), Font: FontSmall, Color: cb})
		y += rowH
	}
	for _, sl := range buildlab.GunsmithSlots {
		a, b := slots[sl], p.Slots[sl]
		if a == "" && b == "" {
			continue
		}
		line(sl, a, b, !strings.EqualFold(a, b))
	}
	if noAtt {
		line("Attachments", fmt.Sprint(len(slots)), "", false)
		line("Best range", mine.Range, "", false)
	} else {
		line("Attachments", fmt.Sprint(len(slots)), fmt.Sprint(len(p.Slots)), len(slots) != len(p.Slots))
		line("Best range", mine.Range, p.Range.Range, mine.Range != p.Range.Range)
	}
	// The verdict per range: the one leaning further that way suits it.
	var verdict []string
	switch {
	case mine.Lean > p.Range.Lean:
		verdict = append(verdict, "Longer fights: yours", "Close fights: "+p.Weapon)
	case mine.Lean < p.Range.Lean:
		verdict = append(verdict, "Longer fights: "+p.Weapon, "Close fights: yours")
	default:
		verdict = append(verdict, "They lean the same way")
	}
	if mine.Range == buildlab.RangeMid || p.Range.Range == buildlab.RangeMid {
		mid := "yours"
		if p.Range.Range == buildlab.RangeMid && mine.Range != buildlab.RangeMid {
			mid = p.Weapon
		} else if p.Range.Range == buildlab.RangeMid && mine.Range == buildlab.RangeMid {
			mid = "both"
		}
		verdict = append(verdict, "Mid range: "+mid)
	}
	if noAtt {
		verdict = []string{p.Weapon + "'s attachments are only in the creator's video: open it from the list"}
	}
	y += 4
	O = append(O, Op{Kind: OpText, X: c0, Y: y, Text: trimTo(m, strings.Join(verdict, " · "), FontSmallB, w-28), Font: FontSmallB, Color: T.Text})
	y += lineH(FontSmallB) + 2
	O = append(O, Op{Kind: OpText, X: c0, Y: y, Text: trimTo(m, "From the attachments' names and what each source says, not game stats.", FontBadge, w-28), Font: FontBadge, Color: T.Text3})
	return O, H, h + (y0 - y0)
}

// WeaponSuggestions: weapons matching what's typed (all of them when
// nothing is), at most six: the published loadouts' weapons first, then
// every launch weapon of the current titles.
func WeaponSuggestions(s *LabState, typed string) []string {
	q := buildlab.WeaponKey(typed)
	seen := map[string]bool{}
	var out []string
	add := func(wn string) bool {
		wn = strings.TrimSpace(wn)
		k := buildlab.WeaponKey(wn)
		if wn == "" || seen[k] || (q != "" && !strings.Contains(k, q)) {
			return false
		}
		seen[k] = true
		out = append(out, wn)
		return false
	}
	for _, p := range s.Picks {
		if add(p.Weapon) {
			return out
		}
	}
	for _, wn := range buildlab.CoDLaunchWeapons {
		if add(wn) {
			return out
		}
	}
	// Best first.
	rank := func(wn string) int { // exact, then starts-with (shortest first), then contains
		k := buildlab.WeaponKey(wn)
		switch {
		case k == q:
			return 0
		case strings.HasPrefix(k, q):
			return 1 + len(k)
		}
		return 100
	}
	if q != "" {
		sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	}
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}
