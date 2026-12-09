package layout

import (
	"strings"

	"afked/internal/briefing"
)

// Presenting partner placements (founder directive, 2026-12-09): a quiet
// "Presented by <partner>" in the persistent header, under the loading
// animation, and "AFKed × <partner> / Time to play." in the Orbital
// Collapse. AFKed stays the dominant brand: muted label, partner mark at
// ~20 px, no card, no border, no extra vertical space, nothing flashing.
// Every placement is drawn only when b.Presenter enables it, so briefings
// without a presenter (every public build) look exactly as before.

// presenterMarkH is the partner mark's height (logo, or text cap height box).
const presenterMarkH = 20.0

var (
	presenterLabelFont = Font{Size: 11, Line: 14, Weight: 500}
	presenterNameFont  = Font{Size: 13, Line: 16, Weight: 700}
)

// presenterMark returns the partner's mark (logo image if cached, else an
// uppercase text wordmark) at (x, y-centre) and its width.
func presenterMark(p *briefing.Presenter, st UIState, m Measurer, x, cy float64, col Color) ([]Op, float64) {
	if p.Logo != "" && st.img(p.Logo) {
		w := presenterMarkH * 4.5 // monochrome wordmark logos are wide; Contain keeps the ratio
		return []Op{{Kind: OpImage, X: x, Y: cy - presenterMarkH/2, W: w, H: presenterMarkH, Text: p.Logo, Contain: true}}, w
	}
	name := strings.ToUpper(p.Name)
	w := m.Width(name, presenterNameFont)
	return []Op{{Kind: OpText, X: x, Y: cy - lineH(presenterNameFont)/2, Text: name, Font: presenterNameFont, Color: col}}, w
}

// presenterWidth: the full "Presented by <mark>" width.
func presenterWidth(p *briefing.Presenter, st UIState, m Measurer) float64 {
	_, mw := presenterMark(p, st, m, 0, 0, 0)
	return m.Width(p.Label, presenterLabelFont) + 7 + mw
}

// presenterHeader draws the header placement between the AFKed wordmark
// (left edge x) and the icons (right limit), vertically centred on cy.
// Returns the right edge used (x when there was no room).
func presenterHeader(L *Layout, b briefing.Briefing, st UIState, m Measurer, x, limit, cy float64) float64 {
	p := b.Presenter
	if p == nil || !p.Header || p.Name == "" {
		return x
	}
	T := Theme
	gap := 14.0
	w := presenterWidth(p, st, m)
	if x+gap*2+1+w > limit {
		return x // narrow overlay: AFKed's own header comes first
	}
	hover := st.Hover.Action == ActPresenter
	lc, nc := Mix(T.Text3, T.PanelBg, 0.85), Mix(TokBrandCloudWhite, T.PanelBg, 0.78)
	if hover {
		lc, nc = T.Text2, TokBrandCloudWhite
	}
	// Hairline divider: AFKed. | Presented by PARTNER
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x + gap, Y: cy - 8, W: 1, H: 16, Fill: Mix(T.Text3, T.PanelBg, 0.35)})
	lx := x + gap + 1 + gap
	L.Header = append(L.Header, Op{Kind: OpText, X: lx, Y: cy - lineH(presenterLabelFont)/2, Text: p.Label, Font: presenterLabelFont, Color: lc})
	mx := lx + m.Width(p.Label, presenterLabelFont) + 7
	ops, mw := presenterMark(p, st, m, mx, cy, nc)
	L.Header = append(L.Header, ops...)
	if hover {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: mx, Y: cy + 9, W: mw, H: 1, Fill: TokBrandAfkPurple, Alpha: 0.8})
	}
	L.Hits = append(L.Hits, Hit{X: lx - 4, Y: cy - 14, W: mx + mw - lx + 8, H: 28, Action: ActPresenter, URL: p.URL, Key: true, Tip: p.Name + " — " + strings.TrimPrefix(strings.TrimPrefix(p.URL, "https://"), "www.")})
	return mx + mw
}

// presenterLoading: "Presented by <partner>" near the bottom of the loading
// screen, fading in with the first second of the existing animation (no
// added time) and fading out with the collapse.
func presenterLoading(b briefing.Briefing, st UIState, m Measurer, width, height float64, alpha float64) []Op {
	p := b.Presenter
	if p == nil || !p.Loading || p.Name == "" || alpha <= 0.01 {
		return nil
	}
	bg := Color(TokCanvas)
	w := presenterWidth(p, st, m)
	x := (width - w) / 2
	cy := height - 44
	lc := Mix(msgGrey, bg, 0.75*alpha)
	ops := []Op{{Kind: OpText, X: x, Y: cy - lineH(presenterLabelFont)/2, Text: p.Label, Font: presenterLabelFont, Color: lc}}
	mark, _ := presenterMark(p, st, m, x+m.Width(p.Label, presenterLabelFont)+7, cy, Mix(TokBrandCloudWhite, bg, 0.85*alpha))
	for i := range mark {
		if mark[i].Kind == OpImage {
			mark[i].Alpha = alpha
		}
	}
	return append(ops, mark...)
}

// presenterClosing: "AFKed × <partner>" and "Time to play." under the
// collapsing wordmark, sharing its opacity so they vanish with it.
func presenterClosing(b briefing.Briefing, m Measurer, width, cy, alpha float64) []Op {
	p := b.Presenter
	if p == nil || !p.ClosingOn || alpha <= 0.01 {
		return nil
	}
	bg := Color(TokCanvas)
	l1 := p.Closing
	if l1 == "" {
		l1 = "AFKed × " + p.Name
	}
	f1 := Font{Size: 13, Line: 18, Weight: 600}
	f2 := Font{Size: 12, Line: 16, Weight: 400}
	l2 := "Time to play."
	y := cy + 136 // below the ring (radius ≈ 119 at its largest)
	return []Op{
		{Kind: OpText, X: (width - m.Width(l1, f1)) / 2, Y: y, Text: l1, Font: f1, Color: Mix(TokBrandCloudWhite, bg, 0.9*alpha)},
		{Kind: OpText, X: (width - m.Width(l2, f2)) / 2, Y: y + lineH(f1) + 2, Text: l2, Font: f2, Color: Mix(TokBrandAfkPurple, bg, 0.9*alpha)},
	}
}
