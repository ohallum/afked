package layout

import (
	"math"

	"afked/internal/briefing"
	"afked/internal/personality"
)

// Organic sharing (founder handoff, 2026-12-11): one click copies AFKed's
// address so a player can paste it to their squad. No browser, no share
// window, no account, no referral code, no tracking, no sound. Two places:
// the side menu, just above Settings, and the end of the briefing.

// ShareURL is exactly what is copied.
// The download page (founder, 2026-12-11: "update the copy link to this
// https://afked.ai/download/ for sharing it with friends").
const ShareURL = "https://afked.ai/download/"

// Approved copy. The end of the briefing speaks the game's language
// (Personality Engine V2, personality/footer.json via Briefing.Footer);
// these are the side menu's and the fallback's.
const (
	ShareHeadline     = "Don't let your squad be clueless."
	ShareSupport      = "Good teammates share the good stuff."
	ShareSidebarLabel = "Share AFKed"
	ShareEndLabel     = "Share AFKed with your squad"
	ShareCopiedLabel  = "Link copied."
	ShareTip          = "Share AFKed with your squad"
	ShareXPBadge      = "+50 XP"
)

// Share success timing: 180 ms into the copied state, held, back to the
// button at two seconds (handoff default).
const (
	ShareFadeMs = 180.0
	ShareHoldMs = 2000.0
)

// shareCopied: the confirmation text while copied.
func shareCopied(st UIState) string {
	c := st.ShareConfirm
	if c == "" {
		c = ShareCopiedLabel
	}
	if st.ShareXPNew {
		c += " " + ShareXPBadge
	}
	return c
}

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
func shareButtonWidth(m Measurer, label, copied string) float64 {
	return math.Max(m.Width(label, FontSmallB), m.Width(copied, FontSmallB)) + 26 + 28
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
	copied := shareCopied(st)
	cw := 18 + 8 + math.Max(m.Width(label, FontSmallB)*(1-t), 0)
	if t > 0 {
		cw = 18 + 8 + m.Width(label, FontSmallB)*(1-t) + m.Width(copied, FontSmallB)*t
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
		ops = append(ops, Op{Kind: OpText, X: ix + 17, Y: ty, Text: copied, Font: FontSmallB, Color: Mix(txt, fill, t)})
	}
	tip := ShareTip
	if end && label != ShareEndLabel {
		tip = label
	}
	if t > 0 {
		tip = copied // announced by screen readers (the hit's name)
	}
	return ops, Hit{X: x, Y: y, W: w, H: h, Action: ActShareAFKed, Key: true, Tip: tip}
}

// shareEnd: the end of the briefing. The game's closing pair (with the
// honest freshness line: "All caught up" only after a successful check),
// then the game's share pair, its AFKed button, the helper line and, while
// today's share XP is available, "+50 XP" beside the button.
func shareEnd(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	f := b.Footer
	if !f.Resolved {
		f = personality.Footers().UniversalFooter()
	}
	var ops []Op
	var endHits []Hit
	y := 8.0
	ops = append(ops, Op{Kind: OpLine, X: 0, Y: y, W: w, H: 1, Fill: T.Divider})
	y += 22
	center := func(text string, font Font, c Color, maxLines int) {
		for _, ln := range Wrap(m, text, font, w-24, maxLines) {
			ops = append(ops, Op{Kind: OpText, X: (w - m.Width(ln, font)) / 2, Y: y, Text: ln, Font: font, Color: c})
			y += lineH(font)
		}
	}
	if b.NewsCount() > 0 { // a nothing-new briefing already says it's caught up, up top
		var o []Op
		var eh []Hit
		o, y, eh = caughtUpEnd(m, b, f, w, y, st.MoreLinked)
		ops = append(ops, o...)
		endHits = append(endHits, eh...)
	}
	// The share card closes one game's briefing a day (QA v0.95.2-RC3/RC4:
	// it closed every briefing); the caught-up ending stays on all.
	if b.HideShareEnd {
		if b.NewsCount() == 0 {
			return nil, 0, nil
		}
		return ops, y + 8, endHits
	}
	center(f.Share.Headline, FontHeadline, T.Text, 2)
	y += 2
	center(f.Share.Subtitle, FontSmall, T.Text2, 2)
	y += 14
	label := f.Button
	if label == "" {
		label = ShareEndLabel
	}
	copied := shareCopied(st)
	if st.ShareConfirm == "" {
		st.ShareConfirm = f.Confirm
		copied = shareCopied(st)
	}
	bw := math.Min(shareButtonWidth(m, label, copied+" "+ShareXPBadge), w)
	badge := st.ShareXPEligible && st.ShareT == 0
	bx := (w - bw) / 2
	bo, hit := shareButton(m, bx, y, bw, label, true, T.PanelBg, st)
	ops = append(ops, bo...)
	if badge && bx+bw+8+m.Width(ShareXPBadge, FontBadge)+12 <= w {
		ops = append(ops, xpBadgeOps(m, bx+bw+8, y+(36-20)/2)...)
	}
	y += 36 + 8
	if st.ShareFail {
		center(f.Failure, FontSmall, T.Warning, 1)
	} else {
		center(f.Helper, FontSmall, T.Text3, 1)
	}
	y += 14
	return ops, y, append(endHits, hit)
}

// xpBadgeOps: the small "+50 XP" pill beside the share button.
func xpBadgeOps(m Measurer, x, y float64) []Op {
	tw := m.Width(ShareXPBadge, FontBadge)
	return []Op{
		{Kind: OpRoundRect, X: x, Y: y, W: tw + 12, H: 20, Radius: 10, Fill: Mix(TokBrandAfkPurple, Theme.PanelBg, 0.25)},
		{Kind: OpText, X: x + 6, Y: y + (20-lineH(FontBadge))/2, Text: ShareXPBadge, Font: FontBadge, Color: Theme.AccentSoft},
	}
}

// caughtUpEnd: "✓ You're all caught up." / "Less scrolling. More gaming."
// and a short rule, from y. Returns the ops and the y below.
func caughtUpEnd(m Measurer, b briefing.Briefing, f personality.FooterCopy, w, y float64, moreLinked bool) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	rest := ""
	// The freshness line stays honest: "All caught up" only after a
	// successful check.
	status, sc := "That's everything AFKed has right now.", T.Text3
	if b.State == briefing.StateFresh {
		status, sc = "All caught up", T.Success
		// Never "All caught up" under unread news (tester P1, 2026-12-13):
		// at the end of a list of new stories, the list has ended.
		if n, _ := unreadSummary(b); n > 0 {
			status = "That's everything new"
			if moreLinked {
				status = "That's the catch-up" // the rest is one tap above
				if !hasUpdatesTab(b) {
					// D29: What's New is on Discover above; what's left
					// unread is in the game's other tabs.
					status = "You're caught up on what matters"
				}
			}
			// The catch-up read, the rest waits in What's New (founder,
			// 2026-12-14: "it needs to say you're all caught up, take a
			// look at whats new tab"). Honest: caught up on what matters,
			// not on every unread story.
			for _, td := range gameTabs(b) {
				if td.label == "What's New" {
					status, rest = "You're caught up on what matters", "See the rest in What's New ›"
					hits = append(hits, Hit{Action: ActTab, Index: td.id, Key: true, Tip: "Open What's New"})
				}
			}
		}
	}
	sw := m.Width(status, FontSmall)
	sx := (w - sw) / 2
	if b.State == briefing.StateFresh {
		sx += 10
		ops = append(ops, Op{Kind: OpCheck, X: sx - 20, Y: y + 3, W: 12, H: 9, Color: T.Success})
	}
	ops = append(ops, Op{Kind: OpText, X: sx, Y: y, Text: status, Font: FontSmall, Color: sc})
	y += lineH(FontSmall) + 6
	if rest != "" {
		rw := m.Width(rest, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: (w - rw) / 2, Y: y, Text: rest, Font: FontSmallB, Color: T.AccentSoft})
		hits[0].X, hits[0].Y, hits[0].W, hits[0].H = (w-rw)/2-8, y-6, rw+16, lineH(FontSmallB)+12
		y += lineH(FontSmallB) + 10
	}
	head, sub := f.Brief.Headline, f.Brief.Subtitle
	if head == "" {
		head, sub = "That's the briefing.", "Less scrolling. More gaming."
	}
	for _, ln := range Wrap(m, head, FontHeadline, w-24, 2) {
		ops = append(ops, Op{Kind: OpText, X: (w - m.Width(ln, FontHeadline)) / 2, Y: y, Text: ln, Font: FontHeadline, Color: T.Text})
		y += lineH(FontHeadline)
	}
	y += 2
	for _, ln := range Wrap(m, sub, FontSmall, w-24, 2) {
		ops = append(ops, Op{Kind: OpText, X: (w - m.Width(ln, FontSmall)) / 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 22
	ops = append(ops, Op{Kind: OpLine, X: w * 0.3, Y: y, W: w * 0.4, H: 1, Fill: T.Divider})
	y += 22
	return ops, y, hits
}
