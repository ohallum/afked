package layout

import (
	"fmt"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// Wide, sectioned briefing — the founder's approved WoW concept
// (docs/design/approved-overlay-reference.png): header with time away and
// update count, tabs, "The Big Picture", then a two-column grid of sections.
// Founder decision 2026-12-06 supersedes the handoff's 400 px single column
// as the default; Compact (single column) remains in Settings › Size.

// Section groups stories in the wide layout.
type Section struct {
	ID, Title, Tab string
	Match          func(briefing.Story) bool
	Badge          func(stories []briefing.Story) string
}

func catIn(s briefing.Story, cs ...sources.Category) bool {
	for _, c := range cs {
		if s.Category == c {
			return true
		}
	}
	return false
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Sections in display order. A story appears in the first section it matches.
var Sections = []Section{
	{"updates", "Game Updates", "Updates",
		func(s briefing.Story) bool {
			return catIn(s, sources.CatPatch, sources.CatMaintenance, sources.CatUpdate)
		},
		func(ss []briefing.Story) string {
			major := 0
			for _, s := range ss {
				if s.Category == sources.CatPatch {
					major++
				}
			}
			if major > 0 {
				return count(major, "major update", "major updates")
			}
			return count(len(ss), "update", "updates")
		}},
	{"meta", "Meta Watch", "Meta",
		func(s briefing.Story) bool { return s.Category == sources.CatMeta },
		func(ss []briefing.Story) string { return count(len(ss), "shift", "shifts") }},
	{"community", "Community Buzz", "Community",
		func(s briefing.Story) bool {
			return s.Kind == "community" && !catIn(s, sources.CatGuide, sources.CatVideo)
		},
		func([]briefing.Story) string { return "Trending" }},
	{"media", "Today's Top Media", "Media",
		func(s briefing.Story) bool { return s.Category == sources.CatVideo },
		func(ss []briefing.Story) string { return count(len(ss), "pick", "picks") }},
	{"guides", "Discoveries & Guides", "Guides",
		func(s briefing.Story) bool { return s.Category == sources.CatGuide },
		func([]briefing.Story) string { return "New" }},
	{"events", "Events & Rewards", "Events",
		func(s briefing.Story) bool { return catIn(s, sources.CatEvent, sources.CatSale) },
		func([]briefing.Story) string { return "Live now" }},
	{"news", "In the News", "News",
		func(s briefing.Story) bool { return true },
		func(ss []briefing.Story) string { return count(len(ss), "story", "stories") }},
}

// GroupStories assigns each non-sponsored story (by index) to a section.
func GroupStories(b briefing.Briefing) [][]int {
	out := make([][]int, len(Sections))
	for i, s := range b.Stories {
		if s.Sponsored {
			continue
		}
		for si, sec := range Sections {
			if sec.Match(s) {
				out[si] = append(out[si], i)
				break
			}
		}
	}
	return out
}

// tabsFor lists the tabs shown: Overview plus every non-empty section.
// Returned values are section indexes (+1); 0 is Overview.
func tabsFor(groups [][]int) []int {
	tabs := []int{0}
	for i, g := range groups {
		if len(g) > 0 {
			tabs = append(tabs, i+1)
		}
	}
	return tabs
}

func dateRange(from, to time.Time) string {
	if from.IsZero() {
		return ""
	}
	f := "Jan 2"
	if from.Year() != to.Year() {
		f = "Jan 2, 2006"
	}
	return " (" + from.Format(f) + " – " + to.Format("Jan 2") + ")"
}

func buildGrid(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	groups := GroupStories(b)
	tabs := tabsFor(groups)
	tab := 0
	if st.Tab > 0 && st.Tab < len(Sections)+1 && len(groups[st.Tab-1]) > 0 {
		tab = st.Tab
	}

	// ---- Header -----------------------------------------------------
	y := pad - 4
	wmHeight := 20.0
	wmScale := wmHeight / (WordmarkBottom - WordmarkTop)
	wmBase := -WordmarkTop*wmScale + 2
	L.Header = append(L.Header,
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: pad, Y: y + wmBase, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple},
		Op{Kind: OpText, X: pad + WordmarkWidth*wmScale + 14, Y: y + 4, Text: "Your automatic gaming briefing", Font: FontMeta, Color: T.Text2},
	)
	cs := 32.0
	cx, cy := width-pad-cs+6, y-4
	closeFill := T.PanelBg
	if st.Hover.Action == ActClose {
		closeFill = T.CardHover
	}
	L.Header = append(L.Header,
		Op{Kind: OpRoundRect, X: cx, Y: cy, W: cs, H: cs, Radius: T.ButtonRadius, Fill: closeFill},
		Op{Kind: OpText, X: cx + (cs-m.Width("×", FontClose))/2, Y: cy + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: T.Text2},
	)
	L.Hits = append(L.Hits, Hit{X: cx, Y: cy, W: cs, H: cs, Action: ActClose})
	y += 34
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 14

	// Game title + status on the right.
	gameFont := Font{Size: 24, Line: 30, Weight: 700}
	status := ""
	statusColor := T.Text2
	switch {
	case b.Complete && b.NewsCount() > 0:
		status, statusColor = b.Status, T.Success
	case b.Complete:
		status, statusColor = briefing.CompleteLabel, T.Success
	case b.State == briefing.StateCached || b.State == briefing.StateUnavailable:
		status, statusColor = b.Status, T.Warning
	default:
		status = b.Status
	}
	sw := 0.0
	if status != "" {
		sw = m.Width(status, FontSmallB) + 14
		L.Header = append(L.Header,
			Op{Kind: OpRoundRect, X: width - pad - sw, Y: y + 11, W: 7, H: 7, Radius: 3.5, Fill: statusColor},
			Op{Kind: OpText, X: width - pad - sw + 14, Y: y + 7, Text: status, Font: FontSmallB, Color: statusColor},
		)
	}
	for _, ln := range Wrap(m, b.GameName, gameFont, inner-sw-16, 1) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: gameFont, Color: T.Text})
	}
	y += lineH(gameFont) + 2
	away := b.Headline + dateRange(b.AwayFrom, now)
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: away, Font: FontHeadline, Color: T.AccentSoft})
	if b.Complete {
		lbl := briefing.CompleteLabel
		lw := m.Width(lbl, FontSmallB)
		L.Header = append(L.Header,
			Op{Kind: OpRoundRect, X: width - pad - lw - 36, Y: y + 7, W: 28, H: 6, Radius: 3, Fill: TokBrandAfkPurple},
			Op{Kind: OpText, X: width - pad - lw, Y: y + 2, Text: lbl, Font: FontSmallB, Color: T.Text},
		)
	}
	y += lineH(FontHeadline) + 12

	// Tabs.
	if len(tabs) > 1 {
		tx := pad
		tabFont := Font{Size: 14, Line: 20, Weight: 600}
		for _, ti := range tabs {
			label := "Overview"
			if ti > 0 {
				label = Sections[ti-1].Tab
			}
			tw := m.Width(label, tabFont) + 28
			if tx+tw > width-pad {
				break
			}
			fill, col := T.CardBg, T.Text2
			if ti == tab {
				fill, col = T.Accent, 0xFFFFFF
			} else if st.Hover.Action == ActTab && st.Hover.Index == ti {
				fill, col = T.CardHover, T.Text
			}
			L.Header = append(L.Header,
				Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: 34, Radius: 17, Fill: fill},
				Op{Kind: OpText, X: tx + 14, Y: y + 7, Text: label, Font: tabFont, Color: col},
			)
			L.Hits = append(L.Hits, Hit{X: tx, Y: y, W: tw, H: 34, Action: ActTab, Index: ti})
			tx += tw + 8
		}
		y += 34 + 12
	}
	headerH := y

	// ---- Content ------------------------------------------------------
	cyy := 0.0
	addOps := func(ops []Op, dx, dy float64) {
		for _, op := range ops {
			op.X += dx
			op.Y += dy
			L.Content = append(L.Content, op)
		}
	}
	addHit := func(h Hit, dx, dy float64) {
		h.X += dx
		h.Y += dy
		h.InContent = true
		L.Hits = append(L.Hits, h)
	}
	switch {
	case b.NewsCount() == 0:
		// Caught up / loading / unavailable / no source: one clear message.
		msg := b.Subtitle
		lines := Wrap(m, msg, Font{Size: 16, Line: 24, Weight: 600}, inner-32, 3)
		h := float64(len(lines))*24 + 36
		addOps([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: T.CardRadius, Fill: T.CardBg}}, pad, cyy)
		ly := 18.0
		for _, ln := range lines {
			addOps([]Op{{Kind: OpText, X: 16, Y: ly, Text: ln, Font: Font{Size: 16, Line: 24, Weight: 600}, Color: T.Text}}, pad, cyy)
			ly += 24
		}
		cyy += h + 12
	case tab == 0:
		if len(b.BigPicture) > 0 {
			ops, h := bigPicture(m, b.BigPicture, inner)
			addOps(ops, pad, cyy)
			cyy += h + 12
		}
		colW := (inner - 12) / 2
		var cells []int
		for si, g := range groups {
			if len(g) > 0 {
				cells = append(cells, si)
			}
		}
		for i := 0; i < len(cells); i += 2 {
			rowH := 0.0
			type built struct {
				ops []Op
				h   float64
				si  int
			}
			var row []built
			for k := 0; k < 2 && i+k < len(cells); k++ {
				si := cells[i+k]
				ops, h := sectionCard(m, b, Sections[si], groups[si], colW, st.Hover.Action == ActTab && st.Hover.Index == si+1)
				row = append(row, built{ops, h, si})
				if h > rowH {
					rowH = h
				}
			}
			for k, c := range row {
				x := pad + float64(k)*(colW+12)
				c.ops[0].H = rowH // equal heights per row
				addOps(c.ops, x, cyy)
				addHit(Hit{X: 0, Y: 0, W: colW, H: rowH, Action: ActTab, Index: c.si + 1}, x, cyy)
			}
			cyy += rowH + 12
		}
	default:
		// A section tab: the full stories, one column.
		for _, idx := range groups[tab-1] {
			ops, h, hits := card(m, b.Stories[idx], idx, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 10
		}
	}
	L.ContentH = cyy + 4

	// ---- Footer + fit -------------------------------------------------
	foot, dismissHit, muteHit, footerH := buildFooter(b, st, m, width)
	total := headerH + L.ContentH + footerH
	if total > maxH {
		total = maxH
	}
	L.H = total
	L.ViewY = headerH
	L.ViewH = total - headerH - footerH
	if L.ViewH < 0 {
		L.ViewH = 0
	}
	L.MaxScroll = L.ContentH - L.ViewH
	if L.MaxScroll < 0 {
		L.MaxScroll = 0
	}
	footY := total - footerH
	for _, op := range foot {
		op.Y += footY
		L.Footer = append(L.Footer, op)
	}
	dismissHit.Y += footY
	muteHit.Y += footY
	L.Hits = append(L.Hits, dismissHit, muteHit)
	if L.MaxScroll > 0 && L.ViewH > 0 {
		L.BarH = maxf(24, L.ViewH*L.ViewH/L.ContentH)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(clamp(st.Scroll, 0, L.MaxScroll)/L.MaxScroll)
		L.ScrollbarX = width - 7
	}
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// sectionCard: title + badge, up to 3 one-line bullets (the concrete change
// when known, else the headline), and a chevron. Clicking opens the tab.
func sectionCard(m Measurer, b briefing.Briefing, sec Section, idx []int, w float64, hover bool) ([]Op, float64) {
	T := Theme
	ip := float64(TokOverlayCardPadding) + 2
	bg := T.CardBg
	if hover {
		bg = T.CardHover
	}
	var ops []Op
	y := ip
	stories := make([]briefing.Story, len(idx))
	for i, k := range idx {
		stories[i] = b.Stories[k]
	}
	badge := sec.Badge(stories)
	bf := FontBadge
	bw := m.Width(badge, bf) + 14
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y + 4, W: 4, H: 14, Radius: 2, Fill: T.AccentSoft},
		Op{Kind: OpText, X: ip + 12, Y: y, Text: sec.Title, Font: FontTitle, Color: T.Text},
		Op{Kind: OpRoundRect, X: w - ip - bw, Y: y + 1, W: bw, H: 20, Radius: 10, Fill: Mix(T.AccentSoft, bg, 0.18)},
		Op{Kind: OpText, X: w - ip - bw + 7, Y: y + 3, Text: badge, Font: bf, Color: T.AccentSoft},
	)
	y += lineH(FontTitle) + 6
	dot := m.Width("• ", FontBody)
	for i, s := range stories {
		if i == 3 {
			break
		}
		line := s.Title
		if len(s.Highlights) > 0 {
			line = s.Highlights[0]
		}
		for _, ln := range Wrap(m, line, FontBody, w-2*ip-dot-14, 1) {
			ops = append(ops,
				Op{Kind: OpText, X: ip, Y: y, Text: "•", Font: FontBody, Color: T.AccentSoft},
				Op{Kind: OpText, X: ip + dot, Y: y, Text: ln, Font: FontBody, Color: T.Text2},
			)
		}
		y += lineH(FontBody) + 2
	}
	ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width("›", FontTitle), Y: y - lineH(FontBody) - 2, Text: "›", Font: FontTitle, Color: T.Text2})
	y += ip - 2
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bg, Border: T.Divider, HasBorder: true}}, ops...), y
}
