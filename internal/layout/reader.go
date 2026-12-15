package layout

import (
	"afked/internal/intel"
	"fmt"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// Reader: the shared in-app reading view (In-App Content Consumption
// Mandate, ADR 0015). Every tab opens a story here instead of the browser:
// the digest (AFKed's condensation, short attributed quotes, why it matters,
// what to do), with the original source as a discreet secondary link. The
// game banner, tabs and footer (Time to Play) stay in place; Back returns
// to the same tab and scroll position (the overlay keeps them).

// ReaderOpen reports whether the reader is showing a story.
func (st UIState) ReaderOpen() bool { return st.Reader != 0 }

// ReaderStory returns the story the reader shows (Reader = index+1; the
// latest patch is ReaderPatch).
func ReaderStory(b briefing.Briefing, st UIState) (briefing.Story, bool) {
	if st.Reader == ReaderPatch {
		if b.LatestPatch != nil {
			return *b.LatestPatch, true
		}
		return briefing.Story{}, false
	}
	s, ok := b.StoryAt(st.Reader - 1)
	if ok && s.Unmasked != nil { // opening a hidden spoiler is choosing to read it
		s.Item, s.Spoiler = *s.Unmasked, false
	}
	return s, ok
}

// ReaderPatch is the Reader value for the latest patch notes.
const ReaderPatch = -1

func buildReader(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	s, ok := ReaderStory(b, st)
	if !ok {
		st.Reader = 0
		return build(b, st, m, width, maxH, now)
	}
	d := briefing.DigestFor(b, s, now)

	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 14
	y = gameHeader(&L, b, st, m, width, pad, y-10, validTab(b, st.Tab), now)
	headerH := y

	var C []Op
	hit := func(h Hit) {
		h.InContent = true
		L.Hits = append(L.Hits, h)
	}
	cy := 14.0
	text := func(t string, f Font, col Color, w float64, max int, x float64) {
		for _, ln := range Wrap(m, t, f, w, max) {
			C = append(C, Op{Kind: OpText, X: x, Y: cy, Text: ln, Font: f, Color: col})
			cy += lineH(f)
		}
	}

	// Back (keeps the tab and scroll you came from).
	back := "← Back"
	bw := m.Width(back, FontSmallB) + 20
	bf := T.PanelBg
	if st.Hover.Action == ActBack {
		bf = T.CardHover
	}
	C = append(C, Op{Kind: OpRoundRect, X: pad - 10, Y: cy - 6, W: bw, H: 32, Radius: 8, Fill: bf},
		Op{Kind: OpText, X: pad, Y: cy, Text: back, Font: FontSmallB, Color: T.AccentSoft})
	hit(Hit{X: pad - 10, Y: cy - 6, W: bw, H: 32, Action: ActBack, Tip: "Back (Esc)", Key: true})
	cy += 40

	// Label line: section, claim, reading time.
	var meta []string
	if lbl := sectionChip[d.Section]; lbl != "" {
		meta = append(meta, strings.ToUpper(lbl))
	}
	if d.Claim != "" {
		meta = append(meta, string(d.Claim))
	}
	meta = append(meta, fmt.Sprintf("%d MIN READ", d.ReadMins))
	text(strings.Join(meta, " · "), FontBadge, T.AccentSoft, inner, 1, pad)
	cy += 6
	text(d.Headline, Font{Size: 22, Line: 29, Weight: 700}, T.Text, inner, 4, pad)
	cy += 4
	src := d.Original.Name
	if !d.Published.IsZero() {
		src += " · " + briefing.Ago(d.Published, now)
	}
	if n := len(d.Sources); n > 1 {
		src += fmt.Sprintf(" · %d sources", n)
	}
	text(src, FontSmall, T.Text2, inner, 2, pad)
	cy += 16

	section := func(title string) {
		C = append(C, Op{Kind: OpText, X: pad, Y: cy, Text: title, Font: FontSmallB, Color: T.Text2})
		cy += lineH(FontSmallB) + 8
	}
	if d.Video != nil {
		v := d.Video
		line := "Video by " + v.Creator
		if v.Views > 0 {
			line += " · " + views(v.Views)
		}
		section("THE VIDEO")
		text(line, FontBody, T.Text, inner, 2, pad)
		cy += 10
	}
	if len(d.KeyPoints) > 0 {
		section("KEY POINTS")
		for _, p := range d.KeyPoints {
			mk, mc := factMark(p.Kind)
			if p.Kind == "point" {
				mk, mc = "•", T.AccentSoft
			}
			C = append(C, Op{Kind: OpText, X: pad, Y: cy, Text: mk, Font: FontHeadline, Color: mc})
			text(p.Text, FontBody, T.Text, inner-22, 4, pad+22)
			cy += 6
		}
		cy += 8
	}
	if d.Do != "" { // no "Why it matters" (founder, 2026-12-07)
		h := 24.0
		var lines [][2]string
		if d.Do != "" {
			lines = append(lines, [2]string{"What to do", d.Do})
		}
		for _, l := range lines {
			h += lineH(FontSmallB) + float64(len(Wrap(m, l[1], FontBody, inner-32, 4)))*lineH(FontBody) + 10
		}
		C = append(C, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: h, Radius: T.CardRadius, Fill: Mix(TokBrandAfkPurple, T.PanelBg, 0.12)})
		cy += 14
		for _, l := range lines {
			text(l[0], FontSmallB, T.AccentSoft, inner-32, 1, pad+16)
			text(l[1], FontBody, T.Text, inner-32, 4, pad+16)
			cy += 10
		}
		cy += 14
	}
	if len(d.Quotes) > 0 {
		section("FROM THE SOURCE")
		for _, q := range d.Quotes {
			start := cy
			text("“"+q.Text+"”", FontBody, T.Text, inner-18, 5, pad+16)
			C = append(C, Op{Kind: OpRoundRect, X: pad, Y: start + 2, W: 3, H: cy - start - 4, Radius: 1.5, Fill: T.Divider})
			text(q.Source, FontSmall, T.Text2, inner-18, 1, pad+16)
			cy += 10
		}
	}
	if len(d.Disputed) > 0 {
		section("NOT EVERYONE AGREES")
		for _, x := range d.Disputed {
			text("• "+x, FontBody, T.Warning, inner, 3, pad)
		}
		cy += 10
	}
	if d.Limited {
		C = append(C, Op{Kind: OpText, X: pad, Y: cy, Text: "ⓘ", Font: FontSmallB, Color: T.Text2})
		text(d.LimitNote, FontSmall, T.Text2, inner-22, 3, pad+22)
		cy += 12
	}

	// Why this story (Product Evolution §4: a transparent score) and
	// "Was this useful?" (§1), which tunes ranking on this PC.
	if s.Score > 0 || len(s.Value) > 0 {
		arrow := "▸"
		if st.ReaderWhy {
			arrow = "▾"
		}
		lbl := "Why you're seeing this " + arrow
		col := T.Text2
		if st.Hover.Action == ActWhy {
			col = T.Text
		}
		lw := m.Width(lbl, FontSmallB)
		C = append(C, Op{Kind: OpText, X: pad, Y: cy, Text: lbl, Font: FontSmallB, Color: col})
		hit(Hit{X: pad - 4, Y: cy - 4, W: lw + 8, H: lineH(FontSmallB) + 8, Action: ActWhy, Key: true, Tip: "How AFKed ranked this story"})
		cy += lineH(FontSmallB) + 10
		if st.ReaderWhy {
			for _, row := range whyRows(b, s, now) {
				C = append(C, Op{Kind: OpText, X: pad + 12, Y: cy, Text: row[0], Font: FontSmall, Color: T.Text3})
				for k, ln := range Wrap(m, row[1], FontSmall, inner-150, 2) {
					C = append(C, Op{Kind: OpText, X: pad + 140, Y: cy + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text})
					if k > 0 {
						cy += lineH(FontSmall)
					}
				}
				cy += lineH(FontSmall) + 4
			}
			cy += 6
		}
	}
	if !s.Sponsored {
		q := "Was this useful?"
		C = append(C, Op{Kind: OpText, X: pad, Y: cy + 6, Text: q, Font: FontSmallB, Color: T.Text2})
		bx := pad + m.Width(q, FontSmallB) + 14
		r := b.Rated[s.ID]
		for _, opt := range []struct {
			lbl string
			idx int
			on  bool
		}{{"Yes", 1, r > 0}, {"No", 0, r < 0}} {
			bw := m.Width(opt.lbl, FontSmallB) + 26
			fill, tc := T.PanelBg, T.Text2
			if opt.on {
				fill, tc = TokBrandAfkPurple, TokBrandCloudWhite
			} else if st.Hover.Action == ActUseful && st.Hover.Index == opt.idx {
				fill = T.CardHover
			}
			C = append(C, Op{Kind: OpRoundRect, X: bx, Y: cy, W: bw, H: 30, Radius: 15, Fill: fill, Border: T.Divider, HasBorder: !opt.on},
				Op{Kind: OpText, X: bx + 13, Y: cy + (30-lineH(FontSmallB))/2, Text: opt.lbl, Font: FontSmallB, Color: tc})
			tip := map[int]string{1: "More stories like this", 0: "Fewer stories like this"}[opt.idx]
			hit(Hit{X: bx, Y: cy, W: bw, H: 30, Action: ActUseful, Index: opt.idx, Key: true, Tip: tip})
			bx += bw + 8
		}
		cy += 36
		if r != 0 {
			thanks := "Thanks. AFKed will show more stories like this."
			if r < 0 {
				thanks = "Thanks. AFKed will show fewer stories like this."
			}
			C = append(C, Op{Kind: OpText, X: pad, Y: cy, Text: thanks, Font: FontSmall, Color: T.Text3})
			cy += lineH(FontSmall) + 6
		}
		cy += 8
	}

	// Secondary: watching a video is one click; sources are a collapsed
	// list (founder, 2026-12-07), clearly external.
	C = append(C, Op{Kind: OpLine, X: pad, Y: cy, W: inner, H: 1, Fill: T.Divider})
	cy += 14
	link := func(lbl, url string, idx int, x float64) {
		lbl += " ↗"
		col := T.AccentSoft
		if st.Hover.Action == ActOpen && st.Hover.Index == idx {
			col = T.Text
		}
		lw := m.Width(lbl, FontSmallB)
		C = append(C, Op{Kind: OpText, X: x, Y: cy, Text: lbl, Font: FontSmallB, Color: col})
		hit(Hit{X: x - 4, Y: cy - 4, W: lw + 8, H: lineH(FontSmallB) + 8, Action: ActOpen, Index: idx, URL: url, Tip: "Opens in your browser", Key: true})
		cy += lineH(FontSmallB) + 12
	}
	if d.Video != nil && d.Original.URL != "" {
		link("Watch on YouTube · "+d.Original.Name, d.Original.URL, -9, pad)
	}
	var srcs []briefing.Attribution
	for _, a := range d.Sources {
		if a.URL != "" {
			srcs = append(srcs, a)
		}
	}
	// Share to Discord (founder, 2026-12-11): Discord has no way for apps to
	// post, so AFKed copies the headline and link and brings Discord
	// forward; the player pastes it in any server or message.
	if url := shareURL(d, s); url != "" {
		lbl, done := "Share to Discord", "Copied: paste it in Discord"
		if !st.HasDiscord {
			lbl, done = "Copy link to share", "Copied: paste it anywhere"
		}
		if st.Shared {
			lbl = done
		}
		bw := m.Width(lbl, FontSmallB) + 40
		bx := pad + inner - bw
		bf := Mix(actionPurple, T.CardBg, 0.22)
		if st.Hover.Action == ActShareDiscord {
			bf = Mix(actionPurple, T.CardBg, 0.4)
		}
		C = append(C, Op{Kind: OpRoundRect, X: bx, Y: cy - 6, W: bw, H: 32, Radius: 8, Fill: bf})
		C = append(C, discordIcon(bx+16, cy+10, T.Text)...)
		C = append(C, Op{Kind: OpText, X: bx + 30, Y: cy + 2, Text: lbl, Font: FontSmallB, Color: T.Text})
		hit(Hit{X: bx, Y: cy - 6, W: bw, H: 32, Action: ActShareDiscord, Index: st.Reader - 1, URL: url, Tip: "Copies the headline and link, then opens Discord", Key: true})
		if len(srcs) == 0 {
			cy += 40
		}
	}
	if len(srcs) > 0 {
		arrow := "▸"
		if st.ReaderSources {
			arrow = "▾"
		}
		lbl := fmt.Sprintf("Sources (%d) %s", len(srcs), arrow)
		bw := m.Width(lbl, FontSmallB) + 24
		bf := T.PanelBg
		if st.Hover.Action == ActSources {
			bf = T.CardHover
		}
		C = append(C, Op{Kind: OpRoundRect, X: pad, Y: cy - 6, W: bw, H: 32, Radius: 8, Fill: bf, Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: pad + 12, Y: cy + 2, Text: lbl, Font: FontSmallB, Color: T.Text2})
		hit(Hit{X: pad, Y: cy - 6, W: bw, H: 32, Action: ActSources, Tip: "Show where this came from", Key: true})
		cy += 40
		if st.ReaderSources {
			for i, a := range srcs {
				name := a.Name
				if i == 0 && d.Video == nil {
					name = "Original article · " + a.Name
				}
				link(name, a.URL, -10-i, pad+12)
			}
		}
	}
	cy += 12
	L.Content = C
	L.ContentH = cy

	foot, footerH, dismissHit, refreshHit := gameFooter(b, st, m, width, pad, now)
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
	L.MaxScroll = maxf(0, L.ContentH-L.ViewH)
	footY := total - footerH
	for _, op := range foot {
		op.Y += footY
		L.Footer = append(L.Footer, op)
	}
	dismissHit.Y += footY
	L.Hits = append(L.Hits, dismissHit)
	if refreshHit.Action == ActRefresh {
		refreshHit.Y += footY
		L.Hits = append(L.Hits, refreshHit)
	}
	if L.MaxScroll > 0 && L.ViewH > 0 {
		L.BarH = maxf(24, L.ViewH*L.ViewH/L.ContentH)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(clamp(st.Scroll, 0, L.MaxScroll)/L.MaxScroll)
		L.ScrollbarX = width - 7
	}
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// IsVideo reports whether a story is a video: those open on YouTube
// directly instead of the reader (founder, 2026-12-07).
func IsVideo(s briefing.Story) bool {
	return s.Category == sources.CatVideo || s.Kind == "video"
}

// CardSVG renders one Overview card on its own, exactly as the overlay
// draws it (for marketing shots that don't depend on page offsets).
// kind: "catch-up" | "next-move" | "events" (and the older "edge",
// "before-you-play"). "" when the card is empty.
func CardSVG(b briefing.Briefing, st UIState, m Measurer, w float64, kind string, now time.Time) string {
	var ops []Op
	var h float64
	switch kind {
	case "edge":
		if b.Edge == nil {
			return ""
		}
		ops, h, _ = edgeCard(m, b, st, w, now)
	case "before-you-play":
		if len(b.BeforeYouPlay) == 0 {
			return ""
		}
		ops, h, _ = bypCard(m, b, b.BeforeYouPlay, st, w)
	case "events":
		if len(rewardsShown(b, st)) == 0 {
			return "" // nothing to miss: no picture, as in the app (2026-12-15: an empty "Don't Miss Out" box was captured)
		}
		ops, h, _ = rewardsModule(m, b, st, w, now)
	case "catch-up", "next-move":
		// Intelligence 2.0: the Overview's top as the player sees it.
		p := briefing.Compose(b, now)
		if kind == "catch-up" && len(p.CatchUp) > 0 {
			ops, h, _ = catchUpCard(m, b, p.CatchUp, st, w)
		}
		if kind == "next-move" && len(p.NextMove) > 0 {
			ops, h, _ = nextMoveCard(m, p.NextMove, st, w, now)
		}
	}
	if h <= 0 {
		return ""
	}
	L := Layout{W: w, H: h, ViewY: 0, ViewH: h, Content: ops,
		Panel: []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: h, Radius: Theme.CardRadius, Fill: Theme.PanelBg}}}
	return L.SVG(0)
}

// whyRows is the transparent scoring table for one story: what the
// ranking engine weighed, in plain words.
func whyRows(b briefing.Briefing, s briefing.Story, now time.Time) [][2]string {
	conf := map[intel.Confidence]string{
		intel.Official:     "Official: from the developer or publisher",
		intel.Confirmed:    "Confirmed: two or more independent publishers",
		intel.PlayerReport: "Player-reported: one community post",
		intel.Reported:     "Reported: one source",
	}[s.Confidence]
	rows := [][2]string{
		{"Rank score", fmt.Sprintf("%.0f (higher ranks first)", s.Score)},
		{"Confidence", conf},
	}
	if n := len(s.Sources); n > 0 {
		rows = append(rows, [2]string{"Sources", fmt.Sprintf("%d (%s)", n, strings.Join(s.Sources, ", "))})
	}
	rows = append(rows, [2]string{"Published", briefing.Ago(s.Published, now)})
	if len(s.Facts) > 0 {
		rows = append(rows, [2]string{"Concrete changes", fmt.Sprint(len(s.Facts))})
	}
	if s.Velocity > 0 {
		rows = append(rows, [2]string{"Engagement", fmt.Sprintf("%.0f per hour", s.Velocity)})
	}
	if len(s.Value) > 0 {
		rows = append(rows, [2]string{"Why it matters", strings.Join(s.Value, "; ")})
	}
	switch {
	case s.Changed:
		rows = append(rows, [2]string{"Status", "Updated since you read it"})
	case s.Earlier:
		rows = append(rows, [2]string{"Status", "Not new since your last session"})
	case s.Older:
		rows = append(rows, [2]string{"Status", "Older: nothing newer in this category"})
	}
	if r := b.Rated[s.ID]; r != 0 {
		rows = append(rows, [2]string{"Your rating", map[bool]string{true: "Useful", false: "Not useful"}[r > 0]})
	}
	return rows
}

// shareURL: the link a shared story points to (its original, else its first
// source).
func shareURL(d briefing.Digest, s briefing.Story) string {
	if d.Original.URL != "" {
		return d.Original.URL
	}
	if s.URL != "" {
		return s.URL
	}
	return ""
}

// ShareText: what "Share to Discord" puts on the clipboard.
func ShareText(title, url string) string {
	return "**" + strings.TrimSpace(title) + "**\n" + url + "\n(found with AFKed · afked.ai)"
}
