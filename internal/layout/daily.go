package layout

import (
	"fmt"
	"time"

	"afked/internal/xp"
)

// Daily challenges and the day streak in the UI (founder, 2026-12-12):
// the progression panel and Your Journey list today's three with their
// progress and XP, when they reset, and the streak with its next reward.

// dailyOps draws the challenges block at (x, y) in width w; returns its height.
func dailyOps(m Measurer, s xp.State, x, y, w float64, now time.Time) ([]Op, float64) {
	T := Theme
	var O []Op
	y0 := y
	cs := s.TodayChallenges(now)
	done := 0
	for _, c := range cs {
		if c.Done {
			done++
		}
	}
	O = append(O, Op{Kind: OpText, X: x, Y: y, Text: fmt.Sprintf("Daily challenges · %d of %d", done, len(cs)), Font: FontSmallB, Color: T.Text})
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	left := midnight.Sub(now)
	rs := fmt.Sprintf("New ones in %dh %02dm", int(left.Hours()), int(left.Minutes())%60)
	O = append(O, Op{Kind: OpText, X: x + w - m.Width(rs, FontBadge), Y: y + 2, Text: rs, Font: FontBadge, Color: T.Text3})
	y += lineH(FontSmallB) + 8
	for _, c := range cs {
		col, amt := T.Text2, fmt.Sprintf("+%d XP", c.XP)
		if c.Done {
			col = T.Text3
		}
		aw := m.Width(amt, FontSmallB)
		// Check box.
		box := Op{Kind: OpRoundRect, X: x, Y: y + 1, W: 16, H: 16, Radius: 5, Fill: Mix(0x000000, T.CardBg, 0.4), Border: Mix(T.Text3, T.CardBg, 0.6), HasBorder: true}
		if c.Done {
			box.Fill, box.Border = Mix(0x22C55E, T.CardBg, 0.5), 0x22C55E
		}
		O = append(O, box)
		if c.Done {
			O = append(O, Op{Kind: OpCheck, X: x + 3, Y: y + 5, W: 10, H: 8, Color: 0xFFFFFF})
		}
		O = append(O, Op{Kind: OpText, X: x + 24, Y: y, Text: trimTo(m, c.Title, FontSmall, w-24-aw-56), Font: FontSmall, Color: col})
		prog := fmt.Sprintf("%d/%d", c.Have, c.Need)
		O = append(O, Op{Kind: OpText, X: x + w - aw - 12 - m.Width(prog, FontBadge), Y: y + 2, Text: prog, Font: FontBadge, Color: T.Text3},
			Op{Kind: OpText, X: x + w - aw, Y: y, Text: amt, Font: FontSmallB, Color: map[bool]Color{true: T.Text3, false: 0x86EFAC}[c.Done]})
		y += lineH(FontSmall) + 4
		if !c.Done && c.Need > 1 {
			O = append(O, xpTrack(x+24, y, w-24-aw-12, 4, float64(c.Have)/float64(c.Need), "", 0, 0)...)
			y += 8
		}
		y += 4
	}
	if done < len(cs) {
		O = append(O, Op{Kind: OpText, X: x + 24, Y: y, Text: fmt.Sprintf("All three: +%d XP bonus", xp.AllDailyBonus), Font: FontBadge, Color: T.Text3})
		y += lineH(FontBadge) + 6
	}
	// This week's challenge (rule 3, v0.71 P0.4).
	if wc, wk := s.WeeklyNow(now); wc.ID != "" {
		y += 2
		col, amt := T.Text2, fmt.Sprintf("+%d XP", wc.XP)
		if wk.Done {
			col = T.Text3
		}
		aw := m.Width(amt, FontSmallB)
		prog := fmt.Sprintf("%d/%d", min(wk.Prog, wc.Need), wc.Need)
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: "This week", Font: FontBadge, Color: T.Text3})
		y += lineH(FontBadge) + 2
		O = append(O, Op{Kind: OpText, X: x + 24, Y: y, Text: trimTo(m, wc.Title, FontSmall, w-24-aw-56), Font: FontSmall, Color: col},
			Op{Kind: OpText, X: x + w - aw - 12 - m.Width(prog, FontBadge), Y: y + 2, Text: prog, Font: FontBadge, Color: T.Text3},
			Op{Kind: OpText, X: x + w - aw, Y: y, Text: amt, Font: FontSmallB, Color: map[bool]Color{true: T.Text3, false: 0x86EFAC}[wk.Done]})
		y += lineH(FontSmall) + 8
	}
	// Streak.
	st := s.StreakNow(now)
	y += 4
	O = append(O, flameIcon(x+8, y+lineH(FontSmallB)/2, 15)...)
	line := "Start a streak: open a briefing or finish a challenge today"
	if st > 0 {
		line = fmt.Sprintf("%d-day streak · best %d", st, max(s.Streak.Best, st))
		if s.Streak.Last != now.Format("2006-01-02") {
			line += " · a briefing or a challenge today keeps it"
		}
	}
	O = append(O, Op{Kind: OpText, X: x + 24, Y: y, Text: trimTo(m, line, FontSmallB, w-24), Font: FontSmallB, Color: Mix(0xFDBA74, T.Text, 0.4)})
	y += lineH(FontSmallB) + 2
	if days, bx, rid := xp.NextStreakReward(st); days > 0 {
		nm := ""
		if r, ok := xp.RewardByID(rid); ok {
			nm = " and " + r.Name
		}
		O = append(O, Op{Kind: OpText, X: x + 24, Y: y, Text: trimTo(m, fmt.Sprintf("Day %d: +%d XP%s", days, bx, nm), FontBadge, w-24), Font: FontBadge, Color: T.Text3})
		y += lineH(FontBadge) + 2
	}
	return O, y - y0
}

// dailySummaryOps: the compact daily block for the XP popover (v0.71 P0.6:
// at most 40% of the overlay): the count, the next challenge to do and the
// streak. The full list is in Your Journey.
func dailySummaryOps(m Measurer, s xp.State, x, y, w float64, now time.Time, withNext bool) ([]Op, float64) {
	T := Theme
	var O []Op
	y0 := y
	cs := s.TodayChallenges(now)
	done := 0
	var next *xp.ChallengeProgress
	for i, c := range cs {
		if c.Done {
			done++
		} else if next == nil {
			next = &cs[i]
		}
	}
	O = append(O, Op{Kind: OpText, X: x, Y: y, Text: fmt.Sprintf("Daily challenges · %d of %d", done, len(cs)), Font: FontSmallB, Color: T.Text})
	y += lineH(FontSmallB) + 4
	if next != nil && withNext {
		amt := fmt.Sprintf("+%d XP", next.XP)
		aw := m.Width(amt, FontSmallB)
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: trimTo(m, next.Title, FontSmall, w-aw-12), Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: x + w - aw, Y: y, Text: amt, Font: FontSmallB, Color: 0x86EFAC})
		y += lineH(FontSmall) + 6
	}
	st := s.StreakNow(now)
	line := "Start a streak: open a briefing or finish a challenge today"
	if st > 0 {
		line = fmt.Sprintf("%d-day streak · best %d", st, max(s.Streak.Best, st))
	}
	O = append(O, flameIcon(x+8, y+lineH(FontSmallB)/2, 15)...)
	O = append(O, Op{Kind: OpText, X: x + 24, Y: y, Text: trimTo(m, line, FontSmallB, w-24), Font: FontSmallB, Color: Mix(0xFDBA74, T.Text, 0.4)})
	y += lineH(FontSmallB) + 2
	return O, y - y0
}
