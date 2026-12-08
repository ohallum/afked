package layout

import (
	"time"

	"afked/internal/briefing"
)

// buildFix is "Which game is this?" (founder, 2026-12-07: "we need a
// solution to finding all games"): the player searches Steam and AFKed's
// catalog and picks the right game. AFKed remembers it on this PC.
func buildFix(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	hf := Font{Size: 20, Line: 26, Weight: 700}
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Which game is this?", Font: hf, Color: T.Text})
	y += lineH(hf) + 4
	for _, ln := range Wrap(m, "AFKed detected “"+b.GameName+"”. Pick the right game and AFKed will remember it on this PC.", FontSmall, inner, 2) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 12
	y = searchBox(&L, st, m, pad, inner, y, "Type the game's name, then press Enter")
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	headerH := y + 1

	cy := 12.0
	fx := b.Fix
	msg := ""
	switch {
	case fx.Searching:
		msg = "Searching Steam and AFKed's game list…"
	case fx.Failed:
		msg = "Couldn't reach Steam right now. Try again in a moment."
	case fx.Query != "" && len(fx.Results) == 0:
		msg = "No games found for “" + fx.Query + "”. Try a shorter or different name."
	}
	if msg != "" {
		for _, ln := range Wrap(m, msg, FontBody, inner, 3) {
			L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy, Text: ln, Font: FontBody, Color: T.Text2})
			cy += lineH(FontBody)
		}
		cy += 10
	}
	rh := 58.0
	for i, g := range fx.Results {
		hov := st.Hover.Action == ActFixPick && st.Hover.Index == i
		fill := T.CardBg
		if hov {
			fill = T.CardHover
		}
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: rh, Radius: 10, Fill: fill})
		tx := pad + 14
		if st.img(g.Art) {
			L.Content = append(L.Content, Op{Kind: OpImage, X: pad + 8, Y: cy + 8, W: 112, H: rh - 16, Radius: 6, Text: g.Art})
			tx = pad + 132
		} else {
			L.Content = append(L.Content, monogramTile(m, g.Name, pad+8, cy+8, 112, rh-16)...)
			tx = pad + 132
		}
		nl := Wrap(m, g.Name, FontHeadline, inner-(tx-pad)-90, 1)[0]
		L.Content = append(L.Content, Op{Kind: OpText, X: tx, Y: cy + (rh-lineH(FontHeadline))/2, Text: nl, Font: FontHeadline, Color: T.Text})
		pick := "This one"
		pw := m.Width(pick, FontSmallB) + 20
		L.Content = append(L.Content,
			Op{Kind: OpRoundRect, X: pad + inner - pw - 12, Y: cy + (rh-28)/2, W: pw, H: 28, Radius: 14, Fill: TokBrandAfkPurple, Alpha: map[bool]float64{true: 1, false: 0.85}[hov]},
			Op{Kind: OpText, X: pad + inner - pw - 2, Y: cy + (rh-lineH(FontSmallB))/2, Text: pick, Font: FontSmallB, Color: TokBrandCloudWhite})
		L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: inner, H: rh, Action: ActFixPick, Index: i, InContent: true, Key: true, Tip: "This is " + g.Name})
		cy += rh + 8
	}
	return finishTextPage(L, st, headerH, cy, width, maxH)
}
