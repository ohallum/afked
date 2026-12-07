package layout

import (
	"fmt"
	"time"

	"afked/internal/briefing"
)

// IsLoading: the briefing is being gathered; the overlay shows the loading
// screen (game logo + filling bar) until it's ready, then fades it in.
func IsLoading(b briefing.Briefing) bool {
	return b.State == briefing.StateLoading || b.State == briefing.StateRefreshing
}

// buildLoading: the launch loading screen (founder: "the logo loading … you
// can't see anything and then it fades in"). The bar shows real progress:
// st.LoadFrac eases toward sources checked / total in the overlay.
func buildLoading(b briefing.Briefing, st UIState, m Measurer, width float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := 20.0
	inner := width - 2*pad
	var H []Op
	// Wordmark, top-left (brand stays visible while loading).
	wmH := 20.0
	wmScale := wmH / (WordmarkBottom - WordmarkTop)
	y := 14.0
	wmBase := -WordmarkTop*wmScale + 2
	H = append(H,
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple},
	)
	cs := 30.0
	cx := width - pad - cs + 6
	H = append(H, Op{Kind: OpText, X: cx + (cs-m.Width("×", FontClose))/2, Y: y - 4 + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: T.Text2})
	L.Hits = append(L.Hits, Hit{X: cx, Y: y - 4, W: cs, H: cs, Action: ActClose})
	y = 70

	// Game logo (or name), centred.
	logoH := 96.0
	if st.img(b.Logo) {
		lw := inner * 0.6
		H = append(H, Op{Kind: OpImage, X: pad + (inner-lw)/2, Y: y, W: lw, H: logoH, Text: b.Logo, Contain: true, Center: true})
		y += logoH + 22
	} else {
		gf := Font{Size: 26, Line: 32, Weight: 700}
		for _, ln := range Wrap(m, b.GameName, gf, inner, 2) {
			H = append(H, Op{Kind: OpText, X: pad + (inner-m.Width(ln, gf))/2, Y: y + 20, Text: ln, Font: gf, Color: T.Text})
			y += lineH(gf)
		}
		y += 52
	}
	msg := "Getting your briefing ready"
	H = append(H, Op{Kind: OpText, X: pad + (inner-m.Width(msg, FontTitle))/2, Y: y, Text: msg, Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 14
	// The bar.
	bw := inner * 0.62
	if bw > 420 {
		bw = 420
	}
	bx := pad + (inner-bw)/2
	f := st.LoadFrac
	if f < 0.02 {
		f = 0.02
	}
	if f > 1 {
		f = 1
	}
	H = append(H,
		Op{Kind: OpRoundRect, X: bx, Y: y, W: bw, H: 8, Radius: 4, Fill: T.Divider},
		Op{Kind: OpRoundRect, X: bx, Y: y, W: bw * f, H: 8, Radius: 4, Fill: TokBrandAfkPurple},
	)
	y += 20
	sub := "Checking sources…"
	if st.ProgTotal > 0 {
		sub = fmt.Sprintf("Checking sources… %d of %d", st.ProgDone, st.ProgTotal)
	}
	if f >= 1 {
		sub = briefing.CompleteLabel
	}
	sub += fmt.Sprintf("   %d%%", int(f*100+0.5))
	H = append(H, Op{Kind: OpText, X: pad + (inner-m.Width(sub, FontSmall))/2, Y: y, Text: sub, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 40
	L.Header = H
	L.H = y
	L.ViewY, L.ViewH = y, 0
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: y, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	_ = now
	return L
}
