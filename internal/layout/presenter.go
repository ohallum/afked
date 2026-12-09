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

// Mark heights (founder 2026-12-09: logo in, "a little more visible").
const (
	presenterHeaderH  = 24.0 // header logo height
	presenterLoadingH = 30.0
	presenterClosingH = 26.0
)

var (
	presenterLabelFont = Font{Size: 12, Line: 16, Weight: 500}
	presenterNameFont  = Font{Size: 14, Line: 18, Weight: 700}
)

func presenterAspect(p *briefing.Presenter) float64 {
	if p.LogoAspect > 0.5 {
		return p.LogoAspect
	}
	return 3.6
}

// presenterMark returns the partner's mark (its official logo if cached,
// else an uppercase text wordmark) at x, vertically centred on cy.
func presenterMark(p *briefing.Presenter, st UIState, m Measurer, x, cy, h float64, col Color, alpha float64) ([]Op, float64) {
	if p.Logo != "" && st.img(p.Logo) {
		w := h * presenterAspect(p)
		op := Op{Kind: OpImage, X: x, Y: cy - h/2, W: w, H: h, Text: p.Logo, Contain: true}
		if alpha < 0.999 {
			op.Alpha = alpha
		}
		return []Op{op}, w
	}
	name := strings.ToUpper(p.Name)
	w := m.Width(name, presenterNameFont)
	return []Op{{Kind: OpText, X: x, Y: cy - lineH(presenterNameFont)/2, Text: name, Font: presenterNameFont, Color: col}}, w
}

// presenterWidth: the full "Presented by <mark>" width at mark height h.
func presenterWidth(p *briefing.Presenter, st UIState, m Measurer, h float64) float64 {
	_, mw := presenterMark(p, st, m, 0, 0, h, 0, 1)
	return m.Width(p.Label, presenterLabelFont) + 8 + mw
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
	h := presenterHeaderH
	w := presenterWidth(p, st, m, h)
	if x+gap*2+1+w > limit {
		h = 20 // tighter overlays: a smaller mark before giving up
		if w = presenterWidth(p, st, m, h); x+gap*2+1+w > limit {
			return x // narrow overlay: AFKed's own header comes first
		}
	}
	hover := st.Hover.Action == ActPresenter && st.Hover.Index == 0
	lc, nc := T.Text2, Mix(TokBrandCloudWhite, T.PanelBg, 0.92)
	if hover {
		lc, nc = T.Text, TokBrandCloudWhite
	}
	// Hairline divider: afked. | Presented by <logo>
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x + gap, Y: cy - 10, W: 1, H: 20, Fill: Mix(T.Text3, T.PanelBg, 0.6)})
	lx := x + gap + 1 + gap
	L.Header = append(L.Header, Op{Kind: OpText, X: lx, Y: cy - lineH(presenterLabelFont)/2, Text: p.Label, Font: presenterLabelFont, Color: lc})
	mx := lx + m.Width(p.Label, presenterLabelFont) + 8
	ops, mw := presenterMark(p, st, m, mx, cy, h, nc, 1)
	L.Header = append(L.Header, ops...)
	if hover {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: mx, Y: cy + h/2 + 2, W: mw, H: 1.5, Fill: TokBrandAfkPurple})
	}
	L.Hits = append(L.Hits, Hit{X: lx - 4, Y: cy - 16, W: mx + mw - lx + 8, H: 32, Action: ActPresenter, URL: p.URL, Key: true, Tip: p.Name + " — " + strings.TrimPrefix(strings.TrimPrefix(p.URL, "https://"), "www.")})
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
	h := presenterLoadingH
	w := presenterWidth(p, st, m, h)
	x := (width - w) / 2
	cy := height - 52
	lc := Mix(msgGrey, bg, 0.95*alpha)
	ops := []Op{{Kind: OpText, X: x, Y: cy - lineH(presenterLabelFont)/2, Text: p.Label, Font: presenterLabelFont, Color: lc}}
	mark, _ := presenterMark(p, st, m, x+m.Width(p.Label, presenterLabelFont)+8, cy, h, Mix(TokBrandCloudWhite, bg, alpha), alpha)
	return append(ops, mark...)
}

// presenterClosing: "AFKed × <partner>" and "Time to play." under the
// collapsing wordmark, sharing its opacity so they vanish with it.
func presenterClosing(b briefing.Briefing, st UIState, m Measurer, width, cy, alpha float64) []Op {
	p := b.Presenter
	if p == nil || !p.ClosingOn || alpha <= 0.01 {
		return nil
	}
	bg := Color(TokCanvas)
	f1 := Font{Size: 15, Line: 20, Weight: 600}
	f2 := Font{Size: 13, Line: 18, Weight: 500}
	y := cy + 140 // below the ring (radius ≈ 119 at its largest)
	var ops []Op
	if p.Logo != "" && st.img(p.Logo) {
		// "AFKed ×" then the partner's logo, centred as one line.
		pre := "AFKed ×"
		h := presenterClosingH
		lw := h * presenterAspect(p)
		tw := m.Width(pre, f1) + 10 + lw
		x := (width - tw) / 2
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + h/2 - lineH(f1)/2, Text: pre, Font: f1, Color: Mix(TokBrandCloudWhite, bg, alpha)})
		mark, _ := presenterMark(p, st, m, x+m.Width(pre, f1)+10, y+h/2, h, TokBrandCloudWhite, alpha)
		ops = append(ops, mark...)
		y += h + 6
	} else {
		l1 := p.Closing
		if l1 == "" {
			l1 = "AFKed × " + p.Name
		}
		ops = append(ops, Op{Kind: OpText, X: (width - m.Width(l1, f1)) / 2, Y: y, Text: l1, Font: f1, Color: Mix(TokBrandCloudWhite, bg, alpha)})
		y += lineH(f1) + 2
	}
	l2 := "Time to play."
	return append(ops, Op{Kind: OpText, X: (width - m.Width(l2, f2)) / 2, Y: y, Text: l2, Font: f2, Color: Mix(TokBrandAfkPurple, bg, alpha)})
}

// partnerPage is the Partners tab: the presenting partner's mark, who they
// are, and links to their site (each opens the browser and counts a click).
func partnerPage(b briefing.Briefing, st UIState, m Measurer, w float64) ([]Op, []Hit, float64) {
	p := b.Presenter
	if p == nil {
		return nil, nil, 0
	}
	T := Theme
	var ops []Op
	var hits []Hit
	pad := 20.0
	y := pad
	small := FontSmall
	ops = append(ops, Op{Kind: OpText, X: pad, Y: y, Text: "Presenting partner", Font: FontSmallB, Color: TokBrandAfkPurple})
	y += lineH(FontSmallB) + 12
	mark, mw := presenterMark(p, st, m, pad, y+22, 44, TokBrandCloudWhite, 1)
	if len(mark) == 1 && mark[0].Kind == OpText {
		big := Font{Size: 26, Line: 32, Weight: 700}
		mark[0].Font, mark[0].Y = big, y+22-lineH(big)/2
		mw = m.Width(mark[0].Text, big)
	}
	ops = append(ops, mark...)
	hits = append(hits, Hit{X: pad - 4, Y: y - 4, W: mw + 8, H: 52, Action: ActPresenter, Index: 1, URL: p.URL, Tip: p.URL})
	y += 44 + 16
	if p.About != "" {
		for _, ln := range Wrap(m, p.About, FontBody, w-2*pad, 8) {
			ops = append(ops, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontBody, Color: T.Text})
			y += lineH(FontBody)
		}
		y += 14
	}
	links := p.Links
	if len(links) == 0 {
		links = []briefing.Link{{Label: "Visit " + p.Name, URL: p.URL}}
	}
	for i, l := range links {
		rh := 44.0
		hover := st.Hover.Action == ActPresenter && st.Hover.Index == 10+i
		fill := Mix(TokBrandAfkPurple, T.PanelBg, 0.10)
		if hover {
			fill = Mix(TokBrandAfkPurple, T.PanelBg, 0.22)
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: pad, Y: y, W: w - 2*pad, H: rh, Radius: 8, Fill: fill})
		ops = append(ops, Op{Kind: OpText, X: pad + 14, Y: y + (rh-lineH(FontTitle))/2, Text: l.Label, Font: FontTitle, Color: T.Text})
		host := strings.TrimPrefix(strings.TrimPrefix(l.URL, "https://"), "www.")
		if i := strings.IndexByte(host, '/'); i > 0 && strings.Count(host, "/") == 1 && strings.HasSuffix(host, "/") {
			host = host[:i]
		}
		hw := m.Width(host+"  →", small)
		ops = append(ops, Op{Kind: OpText, X: w - pad - 14 - hw, Y: y + (rh-lineH(small))/2, Text: host + "  →", Font: small, Color: TokBrandAfkPurple})
		hits = append(hits, Hit{X: pad, Y: y, W: w - 2*pad, H: rh, Action: ActPresenter, Index: 10 + i, URL: l.URL, Key: true, Tip: l.URL})
		y += rh + 8
	}
	y += 8
	ops = append(ops, Op{Kind: OpText, X: pad, Y: y, Text: "Links open in your browser.", Font: small, Color: T.Text3})
	y += lineH(small) + pad
	return ops, hits, y
}
