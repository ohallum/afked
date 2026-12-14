package layout

import (
	"time"

	"afked/internal/brand"
	"afked/internal/briefing"
)

// buildAbout: About AFKed (sidebar). Version, the brand lines, what AFKed
// does with data, and links that open the website.
func buildAbout(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	headerH := y + 1
	cy := 20.0
	text := func(s string, f Font, c Color) {
		for _, ln := range Wrap(m, s, f, inner, 4) {
			L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy, Text: ln, Font: f, Color: c})
			cy += lineH(f)
		}
	}
	text("About AFKed", Font{Size: 20, Line: 26, Weight: 700}, T.Text)
	cy += 4
	if st.AppVersion != "" {
		text("Version "+st.AppVersion, FontSmall, T.Text2)
	}
	cy += 12
	text(brand.Slogan, FontHeadline, T.Text)
	text(brand.Support, FontSmallB, T.Text2)
	text(brand.Tagline, FontSmallB, TokBrandAfkPurple)
	cy += 14
	text("AFKed is free and runs on this PC. It reads public game news, patch notes and creator feeds, and briefs you when you launch a game. No account. Sponsored picks are always labeled, and you can turn them off in Settings. Nothing about you leaves this PC unless you send feedback.", FontBody, T.Text2)
	cy += 16
	links := [][2]string{{"AFKed.ai", "https://afked.ai/"}, {"What's new", "https://afked.ai/whats-new/"}, {"Privacy", "https://afked.ai/privacy/"}, {"Terms", "https://afked.ai/terms/"}}
	cx := pad
	for k, l := range links {
		lw := m.Width(l[0], FontSmallB) + 24
		if cx+lw > pad+inner {
			cx = pad
			cy += 36
		}
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: cx, Y: cy, W: lw, H: 28, Radius: 14, Fill: T.CardBg, Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: cx + 12, Y: cy + (28-lineH(FontSmallB))/2, Text: l[0], Font: FontSmallB, Color: T.Text})
		L.Hits = append(L.Hits, Hit{X: cx, Y: cy, W: lw, H: 28, Action: ActOpen, Index: -5 - k, URL: l[1], InContent: true, Key: true, Tip: "Open " + l[0]})
		cx += lw + 8
	}
	cy += 44
	return finishTextPage(L, st, headerH, cy, width, maxH)
}
