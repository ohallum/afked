package layout

import (
	"fmt"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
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

func sec(id intel.Section) func(briefing.Story) bool {
	return func(s briefing.Story) bool { return s.Section == id }
}

// Sections in display order (founder brief, 2026-12-06). Each story is in
// exactly one section, chosen by the intelligence engine.
var Sections = []Section{
	{"updates", "Game Updates", "Updates", sec(intel.Updates),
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
	{"meta", "Meta Watch", "Meta", sec(intel.Meta),
		func(ss []briefing.Story) string { return count(len(ss), "shift", "shifts") }},
	{"community", "Community Buzz", "Community", sec(intel.Community),
		func([]briefing.Story) string { return "Trending" }},
	{"viral", "Funny & Viral", "Viral", sec(intel.Viral),
		func(ss []briefing.Story) string { return count(len(ss), "pick", "picks") }},
	{"guides", "Discoveries & Guides", "Guides", sec(intel.Guides),
		func([]briefing.Story) string { return "New" }},
	{"events", "Events & Rewards", "Events", sec(intel.Events),
		func(ss []briefing.Story) string {
			for _, s := range ss {
				if !s.Ends.IsZero() {
					return "Limited time"
				}
			}
			return count(len(ss), "event", "events")
		}},
	{"dev", "Developer Watch", "Dev", sec(intel.Dev),
		func(ss []briefing.Story) string { return count(len(ss), "post", "posts") }},
}

// factMark is the bullet for a fact: ▲ buff, ▼ nerf, ✓ fix, • other.
func factMark(kind string) (string, Color) {
	T := Theme
	switch kind {
	case "buff":
		return "▲", T.Success
	case "nerf":
		return "▼", T.Danger
	case "fix":
		return "✓", T.Success
	case "deadline", "reward":
		return "◆", T.Warning
	}
	return "•", T.AccentSoft
}

// GroupStories assigns each non-sponsored story (by index) to a section.
func GroupStories(b briefing.Briefing) [][]int {
	out := make([][]int, len(Sections))
	for i, s := range b.Stories {
		if s.Sponsored || b.IsLatestPatch(s) {
			continue // the latest patch has its own pinned card
		}
		placed := false
		for si, sec := range Sections {
			if sec.Match(s) {
				out[si] = append(out[si], i)
				placed = true
				break
			}
		}
		if !placed {
			out[2] = append(out[2], i) // Community Buzz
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
	if b.LatestPatch != nil && len(groups[0]) == 0 {
		tabs = append([]int{0, 1}, tabs[1:]...)
	}
	tab := 0
	if st.Tab > 0 && st.Tab < len(Sections)+1 && (len(groups[st.Tab-1]) > 0 || (st.Tab == 1 && b.LatestPatch != nil)) {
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
	tx0 := pad
	if st.img(b.Art) {
		// Game art beside the title (Steam header, 460×215).
		aw, ah := 128.0, 60.0
		L.Header = append(L.Header, Op{Kind: OpImage, X: pad, Y: y + 1, W: aw, H: ah, Radius: 8, Text: b.Art})
		tx0 = pad + aw + 16
	}
	for _, ln := range Wrap(m, b.GameName, gameFont, width-pad-sw-16-tx0, 1) {
		L.Header = append(L.Header, Op{Kind: OpText, X: tx0, Y: y, Text: ln, Font: gameFont, Color: T.Text})
	}
	y += lineH(gameFont) + 2
	away := b.Headline + dateRange(b.AwayFrom, now)
	L.Header = append(L.Header, Op{Kind: OpText, X: tx0, Y: y, Text: away, Font: FontHeadline, Color: T.AccentSoft})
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
		if b.LatestPatch != nil {
			ops, h, hits := latestPatchCard(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
	case tab == 0:
		if len(b.BigPicture) > 0 {
			ops, h := bigPicture(m, b.BigPicture, inner)
			addOps(ops, pad, cyy)
			cyy += h + 12
		}
		if b.LatestPatch != nil {
			ops, h, hits := latestPatchCard(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
		colW := (inner - 12) / 2
		var cells []int
		for si, g := range groups {
			if len(g) > 0 {
				cells = append(cells, si)
			}
		}
		// Pair cards with images together (and text-only together), keeping
		// the section order as far as possible, so no card sits half empty.
		hasImg := func(si int) bool { return sectionImage(b, groups[si], st) != "" }
		var paired []int
		used := map[int]bool{}
		for i, si := range cells {
			if used[i] {
				continue
			}
			used[i] = true
			paired = append(paired, si)
			for j := i + 1; j < len(cells); j++ {
				if !used[j] && hasImg(cells[j]) == hasImg(si) {
					used[j] = true
					paired = append(paired, cells[j])
					break
				}
			}
		}
		cells = paired
		for i := 0; i < len(cells); i += 2 {
			rowH := 0.0
			type built struct {
				ops []Op
				h   float64
				si  int
			}
			var row []built
			// An image on either card of the row: the other one shows more
			// lines instead of empty space.
			imgs := map[int]string{}
			for k := 0; k < 2 && i+k < len(cells); k++ {
				si := cells[i+k]
				imgs[si] = sectionImage(b, groups[si], st)
			}
			anyImg := false
			for _, u := range imgs {
				anyImg = anyImg || u != ""
			}
			for k := 0; k < 2 && i+k < len(cells); k++ {
				si := cells[i+k]
				lines := 3
				if anyImg && imgs[si] == "" {
					lines = 7
				}
				ops, h := sectionCard(m, b, Sections[si], groups[si], colW, st.Hover.Action == ActTab && st.Hover.Index == si+1, now, imgs[si], lines)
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
		if len(b.Discover) > 0 {
			ops, h := discoveryCard(m, b.Discover, inner, st)
			addOps(ops, pad, cyy)
			cyy += h + 12
		}
	default:
		// A section tab: the full stories, one column.
		if tab == 1 && b.LatestPatch != nil {
			ops, h, hits := latestPatchCard(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 10
		}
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
func sectionCard(m Measurer, b briefing.Briefing, sec Section, idx []int, w float64, hover bool, now time.Time, img string, maxLines int) ([]Op, float64) {
	T := Theme
	ip := float64(TokOverlayCardPadding) + 2
	bg := T.CardBg
	if hover {
		bg = T.CardHover
	}
	var ops []Op
	y := ip
	if img != "" {
		ih := (w - 2*ip) * 0.42
		ops = append(ops, Op{Kind: OpImage, X: ip, Y: y, W: w - 2*ip, H: ih, Radius: 8, Text: img})
		y += ih + 12
	}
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
	dot := m.Width("▲  ", FontBody)
	for i, s := range stories {
		if i == maxLines {
			break
		}
		line := s.Line()
		mark, mc := "•", T.AccentSoft
		for _, f := range s.Facts {
			if f.Text == line {
				mark, mc = factMark(f.Kind)
			}
		}
		if e := s.EndsIn(now); e != "" && s.Section == intel.Events {
			line = e + " · " + line
		}
		for _, ln := range Wrap(m, line, FontBody, w-2*ip-dot-14, 1) {
			ops = append(ops,
				Op{Kind: OpText, X: ip, Y: y, Text: mark, Font: FontBody, Color: mc},
				Op{Kind: OpText, X: ip + dot, Y: y, Text: ln, Font: FontBody, Color: T.Text2},
			)
		}
		y += lineH(FontBody) + 2
	}
	ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width("›", FontTitle), Y: y - lineH(FontBody) - 2, Text: "›", Font: FontTitle, Color: T.Text2})
	y += ip - 2
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bg, Border: T.Divider, HasBorder: true}}, ops...), y
}

// discoveryCard: "Game Discovery" — similar games from the local catalog,
// each with the factual reason it was suggested.
func discoveryCard(m Measurer, sug []intel.Suggestion, w float64, st UIState) ([]Op, float64) {
	T := Theme
	ip := float64(TokOverlayCardPadding) + 2
	var ops []Op
	y := ip
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y + 4, W: 4, H: 14, Radius: 2, Fill: T.AccentSoft},
		Op{Kind: OpText, X: ip + 12, Y: y, Text: "Game Discovery", Font: FontTitle, Color: T.Text},
	)
	note := "Based on what you play"
	ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width(note, FontSmall), Y: y + 3, Text: note, Font: FontSmall, Color: T.Text2})
	y += lineH(FontTitle) + 8
	n := len(sug)
	if n > 3 {
		n = 3
	}
	colW := (w - 2*ip - float64(n-1)*10) / float64(n)
	maxH := 0.0
	for i := 0; i < n; i++ {
		x := ip + float64(i)*(colW+10)
		cy := y + 10
		var inner []Op
		u := sug[i].Image
		if u == "" {
			u = sources.SteamHeader(sug[i].SteamAppID)
		}
		if st.img(u) {
			ih := colW * 215 / 460
			inner = append(inner, Op{Kind: OpImage, X: x, Y: y, W: colW, H: ih, Radius: 8, Text: u})
			cy = y + ih + 10
		}
		for _, ln := range Wrap(m, sug[i].Name, FontSmallB, colW-20, 1) {
			inner = append(inner, Op{Kind: OpText, X: x + 10, Y: cy, Text: ln, Font: FontSmallB, Color: T.Text})
			cy += lineH(FontSmallB)
		}
		for _, ln := range Wrap(m, sug[i].Blurb, FontSmall, colW-20, 2) {
			inner = append(inner, Op{Kind: OpText, X: x + 10, Y: cy, Text: ln, Font: FontSmall, Color: T.Text2})
			cy += lineH(FontSmall)
		}
		cy += 10
		if cy-y > maxH {
			maxH = cy - y
		}
		ops = append(ops, inner...)
	}
	for i := 0; i < n; i++ {
		x := ip + float64(i)*(colW+10)
		ops = append([]Op{{Kind: OpRoundRect, X: x, Y: y, W: colW, H: maxH, Radius: 8, Fill: Mix(0xFFFFFF, T.CardBg, 0.04)}}, ops...)
	}
	y += maxH + ip
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y
}

// sectionImage: the first story in a section with a cached image.
func sectionImage(b briefing.Briefing, idx []int, st UIState) string {
	for _, i := range idx {
		if u := b.Stories[i].Image; st.img(u) {
			return u
		}
	}
	return ""
}

// latestPatchCard is always shown when the game has patch notes: what
// changed, as buffs ▲ / nerfs ▼ / fixes ✓, in two columns on wide layouts.
func latestPatchCard(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	p := b.LatestPatch
	ip := float64(TokOverlayCardPadding) + 4
	bg := T.CardHighlight
	var ops []Op
	y := ip
	lbl := "LATEST PATCH"
	lw := m.Width(lbl, FontBadge) + 12
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y, W: lw, H: 20, Radius: 4, Fill: Mix(TokAccent, bg, 0.22)},
		Op{Kind: OpText, X: ip + 6, Y: y + 2, Text: lbl, Font: FontBadge, Color: T.AccentSoft},
	)
	if b.LatestPatchNew {
		nw := m.Width("NEW", FontBadge) + 12
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ip + lw + 8, Y: y, W: nw, H: 20, Radius: 4, Fill: Mix(T.Success, bg, 0.2)},
			Op{Kind: OpText, X: ip + lw + 14, Y: y + 2, Text: "NEW", Font: FontBadge, Color: T.Success},
		)
	}
	when := "Released " + briefing.Ago(p.Published, now)
	ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width(when, FontSmall), Y: y + 2, Text: when, Font: FontSmall, Color: T.Text2})
	y += 30
	tw := w - 2*ip
	imgBottom := 0.0
	if st.img(p.Image) && w >= 500 {
		iw := 220.0
		ih := iw * 9 / 16
		ops = append(ops, Op{Kind: OpImage, X: w - ip - iw, Y: y, W: iw, H: ih, Radius: 8, Text: p.Image})
		imgBottom = y + ih
		tw -= iw + 16
	}
	big := Font{Size: 18, Line: 24, Weight: 700}
	for _, ln := range Wrap(m, p.Title, big, tw, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: big, Color: T.Text})
		y += lineH(big)
	}
	src := p.Source + " · " + p.Confidence.Label()
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 2, Text: src, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 10
	// Facts: beside the image while there is one, then two columns.
	facts := p.Facts
	mark := m.Width("▲  ", FontBody)
	cols := 1
	if w >= 600 && len(facts) > 4 {
		cols = 2
	}
	fy := y
	if imgBottom > 0 && fy < imgBottom {
		// narrow column next to the image first
		for len(facts) > 0 && fy < imgBottom {
			f := facts[0]
			facts = facts[1:]
			mk, mc := factMark(f.Kind)
			for j, ln := range Wrap(m, f.Text, FontBody, tw-mark, 2) {
				if j == 0 {
					ops = append(ops, Op{Kind: OpText, X: ip, Y: fy, Text: mk, Font: FontBody, Color: mc})
				}
				ops = append(ops, Op{Kind: OpText, X: ip + mark, Y: fy, Text: ln, Font: FontBody, Color: T.Text})
				fy += lineH(FontBody)
			}
			fy += 2
		}
		if fy < imgBottom {
			fy = imgBottom
		}
		fy += 8
	}
	colW := (w - 2*ip - float64(cols-1)*20) / float64(cols)
	per := (len(facts) + cols - 1) / cols
	maxY := fy
	for c := 0; c < cols; c++ {
		cy := fy
		for k := c * per; k < (c+1)*per && k < len(facts); k++ {
			f := facts[k]
			mk, mc := factMark(f.Kind)
			x := ip + float64(c)*(colW+20)
			for j, ln := range Wrap(m, f.Text, FontBody, colW-mark, 2) {
				if j == 0 {
					ops = append(ops, Op{Kind: OpText, X: x, Y: cy, Text: mk, Font: FontBody, Color: mc})
				}
				ops = append(ops, Op{Kind: OpText, X: x + mark, Y: cy, Text: ln, Font: FontBody, Color: T.Text})
				cy += lineH(FontBody)
			}
			cy += 2
		}
		if cy > maxY {
			maxY = cy
		}
	}
	y = maxY
	if len(p.Facts) == 0 && p.Summary != "" {
		for _, ln := range Wrap(m, p.Summary, FontBody, tw, 3) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
	}
	y += 10
	open := "Full patch notes →"
	ow := m.Width(open, FontSmallB)
	oc := T.AccentSoft
	if st.Hover.Action == ActOpen && st.Hover.Index == -1 {
		oc = T.Text
	}
	ops = append(ops, Op{Kind: OpText, X: w - ip - ow, Y: y, Text: open, Font: FontSmallB, Color: oc})
	hit := Hit{X: w - ip - ow - 6, Y: y - 6, W: ow + 12, H: lineH(FontSmallB) + 12, Action: ActOpen, Index: -1}
	y += lineH(FontSmallB) + ip
	bgOp := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bg, Border: Mix(TokAccent, bg, 0.45), HasBorder: true}
	return append([]Op{bgOp}, ops...), y, []Hit{hit}
}
