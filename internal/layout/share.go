package layout

import (
	"math"

	"afked/internal/briefing"
)

// Organic sharing (founder handoff, 2026-12-11): one click copies AFKed's
// address so a player can paste it to their squad. No browser, no share
// window, no account, no referral code, no tracking, no sound. Two places:
// the side menu, just above Settings, and the end of the briefing.

// ShareURL is exactly what is copied.
// The download page (founder, 2026-12-11: "update the copy link to this
// https://afked.ai/download/ for sharing it with friends").
const ShareURL = "https://afked.ai/download/"

// Approved copy.
const (
	ShareHeadline     = "Don't let your squad be clueless."
	ShareSupport      = "Good teammates share the good stuff."
	ShareSidebarLabel = "Share AFKed"
	ShareEndLabel     = "Share AFKed with your squad"
	ShareCopiedLabel  = "Link copied. +10 friendship XP."
	ShareTip          = "Share AFKed with your squad"
)

// Share success timing: 180 ms into the copied state, held, back to the
// button at three seconds.
const (
	ShareFadeMs = 180.0
	ShareHoldMs = 3000.0
)

// ShareT: how far the button shows its copied state (0 = normal, 1 =
// copied), ms after a successful copy. Done (and 0) after ShareHoldMs +
// ShareFadeMs.
func ShareT(ms float64) float64 {
	switch {
	case ms <= 0:
		return 0
	case ms < ShareFadeMs:
		return smooth(ms / ShareFadeMs)
	case ms < ShareHoldMs:
		return 1
	case ms < ShareHoldMs+ShareFadeMs:
		return 1 - smooth((ms-ShareHoldMs)/ShareFadeMs)
	}
	return 0
}

func smooth(t float64) float64 { t = Clamp(t, 0, 1); return t * t * (3 - 2*t) }

// shareIcon: three linked nodes (the familiar share glyph), centred.
func shareIcon(cx, cy float64, c Color) []Op {
	node := func(x, y float64) Op {
		return Op{Kind: OpRoundRect, X: x - 2.6, Y: y - 2.6, W: 5.2, H: 5.2, Radius: 2.6, Fill: c}
	}
	return []Op{
		{Kind: OpStroke, X: cx, Y: cy, W: 1.6, Color: c, Pts: []float64{4.5, -5, -4.5, 0, 4.5, 5}},
		node(cx+4.5, cy-5), node(cx-4.5, cy), node(cx+4.5, cy+5),
	}
}

// shareButtonWidth: wide enough for both states, so nothing shifts.
func shareButtonWidth(m Measurer, label string) float64 {
	return math.Max(m.Width(label, FontSmallB), m.Width(ShareCopiedLabel, FontSmallB)) + 26 + 28
}

// shareButton: the one share control. end=false: the side menu's
// restrained purple fill; end=true: the end of the briefing's tinted,
// outlined version (Time to Play stays the primary action). bg is the
// surface it sits on. While st.ShareT > 0 it crossfades to a check and
// "Link copied. +10 friendship XP." with a soft purple glow, same size.
func shareButton(m Measurer, x, y, w float64, label string, end bool, bg Color, st UIState) ([]Op, Hit) {
	T := Theme
	h := 36.0
	t := st.ShareT
	hov := st.Hover.Action == ActShareAFKed
	fill := Mix(TokBrandAfkPurple, bg, 0.30)
	border, hasBorder := Color(0), false
	txt := Color(TokBrandCloudWhite)
	if end {
		fill = Mix(TokBrandAfkPurple, bg, 0.12)
		border, hasBorder = Mix(TokBrandAfkPurple, bg, 0.55), true
		txt = T.Text
	}
	if hov {
		fill = Mix(TokBrandAfkPurple, fill, 0.14)
	}
	var ops []Op
	if t > 0 { // soft purple glow around the button
		ops = append(ops, Op{Kind: OpRoundRect, X: x - 3, Y: y - 3, W: w + 6, H: h + 6, Radius: h/2 + 3, Fill: TokBrandAfkPurple, Alpha: math.Max(0.01, 0.22*t)})
	}
	ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: h / 2, Fill: fill, Border: border, HasBorder: hasBorder})
	// Icon and label for both states, mixed toward the button's fill.
	cw := 18 + 8 + math.Max(m.Width(label, FontSmallB)*(1-t), 0)
	if t > 0 {
		cw = 18 + 8 + m.Width(label, FontSmallB)*(1-t) + m.Width(ShareCopiedLabel, FontSmallB)*t
	}
	ix := x + (w-cw)/2 + 9
	cy := y + h/2
	ty := y + (h-lineH(FontSmallB))/2
	if t < 1 {
		ops = append(ops, shareIcon(ix, cy, Mix(txt, fill, 1-t))...)
		ops = append(ops, Op{Kind: OpText, X: ix + 17, Y: ty, Text: label, Font: FontSmallB, Color: Mix(txt, fill, 1-t)})
	}
	if t > 0 {
		ops = append(ops, Op{Kind: OpCheck, X: ix - 6, Y: cy - 5, W: 12, H: 10, Color: Mix(T.AccentSoft, fill, t)})
		ops = append(ops, Op{Kind: OpText, X: ix + 17, Y: ty, Text: ShareCopiedLabel, Font: FontSmallB, Color: Mix(txt, fill, t)})
	}
	return ops, Hit{X: x, Y: y, W: w, H: h, Action: ActShareAFKed, Key: true, Tip: ShareTip}
}

// shareEnd: the end of the briefing: "You're all caught up." (only after a
// successful check: never invent freshness), then the share block.
func shareEnd(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	y := 8.0
	ops = append(ops, Op{Kind: OpLine, X: 0, Y: y, W: w, H: 1, Fill: T.Divider})
	y += 22
	if b.NewsCount() > 0 { // a nothing-new briefing already says it's caught up, up top
		var o []Op
		o, y = caughtUpEnd(m, b, w, y)
		ops = append(ops, o...)
	}
	ops = append(ops, Op{Kind: OpText, X: (w - m.Width(ShareHeadline, FontHeadline)) / 2, Y: y, Text: ShareHeadline, Font: FontHeadline, Color: T.Text})
	y += lineH(FontHeadline) + 2
	ops = append(ops, Op{Kind: OpText, X: (w - m.Width(ShareSupport, FontSmall)) / 2, Y: y, Text: ShareSupport, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 14
	bw := math.Min(shareButtonWidth(m, ShareEndLabel), w)
	bo, hit := shareButton(m, (w-bw)/2, y, bw, ShareEndLabel, true, T.PanelBg, st)
	ops = append(ops, bo...)
	y += 36 + 20
	return ops, y, []Hit{hit}
}

// caughtUpEnd: "✓ You're all caught up." / "Less scrolling. More gaming."
// and a short rule, from y. Returns the ops and the y below.
func caughtUpEnd(m Measurer, b briefing.Briefing, w, y float64) ([]Op, float64) {
	T := Theme
	var ops []Op
	head := "That's everything AFKed has right now."
	if b.State == briefing.StateFresh {
		head = "You're all caught up."
		ops = append(ops, Op{Kind: OpCheck, X: w/2 - m.Width(head, FontHeadline)/2 - 22, Y: y + 4, W: 14, H: 11, Color: T.Success})
	}
	ops = append(ops, Op{Kind: OpText, X: (w - m.Width(head, FontHeadline)) / 2, Y: y, Text: head, Font: FontHeadline, Color: T.Text})
	y += lineH(FontHeadline) + 2
	sub := "Less scrolling. More gaming."
	ops = append(ops, Op{Kind: OpText, X: (w - m.Width(sub, FontSmall)) / 2, Y: y, Text: sub, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 22
	ops = append(ops, Op{Kind: OpLine, X: w * 0.3, Y: y, W: w * 0.4, H: 1, Fill: T.Divider})
	y += 22
	return ops, y
}
