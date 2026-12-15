package layout

import (
	"fmt"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
)

// Section chips used on Before You Play rows.
var sectionChip = map[intel.Section]string{
	intel.Meta: "META", intel.Events: "DON'T MISS", intel.Discoveries: "DISCOVERY", intel.Guides: "GET AHEAD",
	intel.Community: "REDDIT", intel.Media: "VIDEO", intel.Viral: "CULTURE", intel.Updates: "PATCH",
	intel.Dev: "DEV", intel.ComingSoon: "COMING SOON", intel.Health: "GAME HEALTH",
}

func chipColor(s intel.Section) Color {
	T := Theme
	switch s {
	case intel.Events:
		return T.Warning
	case intel.Health:
		return T.Danger
	case intel.Discoveries, intel.Guides:
		return T.Success
	}
	return T.AccentSoft
}

// beforeYouPlayCard: the 3–5 most valuable things to know today (§5),
// adapted to time away (§24). Each row is attributed and explains its value.
func beforeYouPlayCard(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	ip := float64(TokOverlayCardPadding) + 4
	bg := T.CardHighlight
	title, sub := "Before You Play", "The most valuable things to know today."
	switch b.Mode {
	case briefing.ModeShort:
		title, sub = "Since you last played", "Only what's new since earlier today."
	case briefing.ModeReturning:
		title = "Welcome back. Before you play"
		if !b.AwayFrom.IsZero() {
			sub = "You've been away " + briefing.AwayFor(b.AwayFrom, time.Now()) + ". Here's what matters now."
		} else {
			sub = "Here's what matters now."
		}
	}
	var ops []Op
	var hits []Hit
	y := ip
	big := Font{Size: 18, Line: 24, Weight: 700}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: title, Font: big, Color: T.Text})
	y += lineH(big)
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: sub, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 12
	for i, tk := range b.BeforeYouPlay {
		chip := sectionChip[tk.Section]
		cc := chipColor(tk.Section)
		cw := m.Width(chip, FontBadge) + 12
		rowY := y
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ip, Y: y + 2, W: cw, H: 20, Radius: 4, Fill: Mix(cc, bg, 0.2)},
			Op{Kind: OpText, X: ip + 6, Y: y + 4, Text: chip, Font: FontBadge, Color: cc})
		tx := ip + 112
		bold := Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}
		for _, ln := range Wrap(m, tk.Text, bold, w-tx-ip, 2) {
			ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: ln, Font: bold, Color: T.Text})
			y += lineH(bold)
		}
		meta := tk.Source
		if tk.Why != "" {
			meta += " · " + tk.Why
		}
		ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: meta, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 10
		hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY, Action: ActOpen, Index: tk.Index})
		if i < len(b.BeforeYouPlay)-1 {
			ops = append(ops, Op{Kind: OpLine, X: tx, Y: y - 5, W: w - tx - ip, H: 1, Fill: T.Divider})
			y += 4
		}
	}
	y += ip - 6
	bgOp := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bg, Border: Mix(TokAccent, bg, 0.45), HasBorder: true}
	return append([]Op{bgOp}, ops...), y, hits
}

// tryTodayCard: a few optional ideas grounded in real stories (§21).
func tryTodayCard(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	ip := float64(TokOverlayCardPadding) + 2
	var ops []Op
	var hits []Hit
	y := ip
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y + 4, W: 4, H: 14, Radius: 2, Fill: T.Success},
		Op{Kind: OpText, X: ip + 12, Y: y, Text: "What to Try Today", Font: FontTitle, Color: T.Text})
	note := "Optional ideas from today's intel"
	ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width(note, FontSmall), Y: y + 3, Text: note, Font: FontSmall, Color: T.Text2})
	y += lineH(FontTitle) + 10
	n := len(b.TryToday)
	colW := (w - 2*ip - float64(n-1)*10) / float64(n)
	maxH := 0.0
	for i, t := range b.TryToday {
		x := ip + float64(i)*(colW+10)
		cy := y + 10
		vw := m.Width(t.Verb, FontSmallB) + 16
		ops = append(ops,
			Op{Kind: OpRoundRect, X: x + 10, Y: cy, W: vw, H: 22, Radius: 11, Fill: Mix(T.Success, T.CardBg, 0.2)},
			Op{Kind: OpText, X: x + 18, Y: cy + 2, Text: t.Verb, Font: FontSmallB, Color: T.Success})
		cy += 30
		for _, ln := range Wrap(m, t.Text, FontBody, colW-20, 3) {
			ops = append(ops, Op{Kind: OpText, X: x + 10, Y: cy, Text: ln, Font: FontBody, Color: T.Text})
			cy += lineH(FontBody)
		}
		ops = append(ops, Op{Kind: OpText, X: x + 10, Y: cy + 2, Text: t.Source, Font: FontSmall, Color: T.Text2})
		cy += lineH(FontSmall) + 12
		if cy-y > maxH {
			maxH = cy - y
		}
		hits = append(hits, Hit{X: x, Y: y, W: colW, H: 0, Action: ActOpen, Index: t.Index})
	}
	for i := range b.TryToday {
		x := ip + float64(i)*(colW+10)
		ops = append([]Op{{Kind: OpRoundRect, X: x, Y: y, W: colW, H: maxH, Radius: 8, Fill: Mix(0xFFFFFF, T.CardBg, 0.04)}}, ops...)
		hits[i].H = maxH
	}
	y += maxH + ip
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y, hits
}

// sinceYouLeftCard: for returning players, every patch since they left.
func sinceYouLeftCard(m Measurer, b briefing.Briefing, w float64, now time.Time) ([]Op, float64) {
	T := Theme
	ip := float64(TokOverlayCardPadding) + 2
	var ops []Op
	y := ip
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y + 4, W: 4, H: 14, Radius: 2, Fill: T.AccentSoft},
		Op{Kind: OpText, X: ip + 12, Y: y, Text: fmt.Sprintf("Since you left: %d patches", len(b.SincePatches)), Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 8
	for _, p := range b.SincePatches {
		when := briefing.DayLabel(p.Published, now)
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: when, Font: FontSmallB, Color: T.Text2})
		bold := Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}
		for _, ln := range Wrap(m, p.Title, bold, w-2*ip-70, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip + 70, Y: y - 2, Text: ln, Font: bold, Color: T.Text})
		}
		y += lineH(bold)
		if len(p.Facts) > 0 {
			mk, mc := factMark(p.Facts[0].Kind)
			ops = append(ops, Op{Kind: OpText, X: ip + 70, Y: y, Text: mk, Font: FontSmall, Color: mc})
			for _, ln := range Wrap(m, p.Facts[0].Text, FontSmall, w-2*ip-92, 1) {
				ops = append(ops, Op{Kind: OpText, X: ip + 88, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			}
			y += lineH(FontSmall)
		}
		y += 8
	}
	y += ip - 8
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y
}
