package layout

import (
	"strconv"
	"strings"
	"time"

	"afked/internal/briefing"
)

// Font describes a text style. Tracking is extra letter spacing in px.
type Font struct {
	Size     float64
	Weight   int
	Tracking float64
}

// Measurer measures single-line text width in logical px.
type Measurer interface {
	Width(s string, f Font) float64
}

// OpKind is a drawing primitive.
type OpKind int

const (
	OpRoundRect OpKind = iota // filled rounded rectangle, optional border
	OpText                    // one line of text, top-left anchored
	OpLine                    // horizontal hairline
)

// Op is one drawing instruction in logical px.
type Op struct {
	Kind       OpKind
	X, Y, W, H float64
	Radius     float64
	Fill       Color
	Border     Color
	HasBorder  bool
	Text       string
	Font       Font
	Color      Color
}

// Action is what a click does.
type Action int

const (
	ActNone Action = iota
	ActClose
	ActDismiss
	ActToggle // expand/collapse a story
	ActOpen   // open the story's original source in the browser
	ActMute   // stop briefing this game
)

// Hit is a clickable region.
type Hit struct {
	X, Y, W, H float64
	Action     Action
	Index      int  // story index for ActToggle / ActOpen
	InContent  bool // coordinates are in scrolled content space
}

// Contains reports whether a point is inside the hit rect.
func (h Hit) Contains(x, y float64) bool {
	return x >= h.X && x < h.X+h.W && y >= h.Y && y < h.Y+h.H
}

// HoverKey identifies the hovered element for hover styling.
type HoverKey struct {
	Action Action
	Index  int
}

// UIState is the overlay's interactive state.
type UIState struct {
	Expanded map[int]bool
	Hover    HoverKey
	Scroll   float64
}

// Layout is the computed overlay.
type Layout struct {
	W, H             float64
	Panel            []Op // panel background (not clipped)
	Header           []Op
	Content          []Op // y is in content space; renderer offsets by ViewY-Scroll and clips
	Footer           []Op
	ViewY, ViewH     float64 // scroll viewport in panel space
	ContentH         float64
	MaxScroll        float64
	Hits             []Hit
	ScrollbarY, BarH float64 // thumb geometry in panel space (BarH 0 = no scrollbar)
	ScrollbarX       float64
}

// Build computes the layout for a briefing at a given width and maximum
// height (logical px).
func Build(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad
	inner := width - 2*pad

	// ---- Header -----------------------------------------------------
	y := pad
	// Wordmark: lowercase "afked" with the period in the accent colour
	// (docs/spec/brand-afked.md §9).
	L.Header = append(L.Header,
		Op{Kind: OpText, X: pad, Y: y - 4, Text: "afked", Font: FontWordmark, Color: T.Text},
		Op{Kind: OpText, X: pad + m.Width("afked", FontWordmark), Y: y - 4, Text: ".", Font: FontWordmark, Color: T.Accent},
	)
	// close button (top-right): one-click dismissal
	cs := 26.0
	cx, cy := width-pad-cs+4, y-6
	closeFill := T.PanelBg
	if st.Hover.Action == ActClose {
		closeFill = T.CardHover
	}
	L.Header = append(L.Header,
		Op{Kind: OpRoundRect, X: cx, Y: cy, W: cs, H: cs, Radius: cs / 2, Fill: closeFill},
		Op{Kind: OpText, X: cx + (cs-m.Width("×", FontClose))/2, Y: cy + (cs-lineH(FontClose))/2 - 1, Text: "×", Font: FontClose, Color: T.Text2},
	)
	L.Hits = append(L.Hits, Hit{X: cx, Y: cy, W: cs, H: cs, Action: ActClose})
	y += 26

	// "While You Were AFK — 3 days", then the game, then the one-line status.
	for _, ln := range Wrap(m, b.Headline, FontHeadline, inner, 2) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontHeadline, Color: T.AccentSoft})
		y += lineH(FontHeadline)
	}
	y += 1
	for _, ln := range Wrap(m, b.GameName, FontGame, inner, 2) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontGame, Color: T.Text})
		y += lineH(FontGame)
	}
	y += 3
	for _, ln := range Wrap(m, b.Subtitle, FontSubtitle, inner, 3) {
		L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSubtitle, Color: T.Text2})
		y += lineH(FontSubtitle)
	}
	var meta []string
	if n := b.NewsCount(); n > 0 {
		s := strconv.Itoa(n) + " stories"
		if n == 1 {
			s = "1 story"
		}
		meta = append(meta, s)
	}
	if b.Offline {
		meta = append(meta, briefing.OfflineNote)
	}
	if len(meta) > 0 {
		y += 4
		for _, ln := range Wrap(m, strings.Join(meta, "  ·  "), FontMeta, inner, 2) {
			L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontMeta, Color: T.Text3})
			y += lineH(FontMeta)
		}
	}
	y += 12
	headerH := y

	// ---- Content (scrollable story cards) ------------------------------
	cy2 := 0.0
	if !b.CaughtUp {
		for i, s := range b.Stories {
			ops, h, hits := card(m, s, i, st, inner, now)
			for _, op := range ops {
				op.X += pad
				op.Y += cy2
				L.Content = append(L.Content, op)
			}
			for _, h2 := range hits {
				h2.X += pad
				h2.Y += cy2
				h2.InContent = true
				L.Hits = append(L.Hits, h2)
			}
			cy2 += h + T.Gap
		}
		cy2 += 2
	}
	L.ContentH = cy2

	// ---- Footer -----------------------------------------------------
	var foot []Op
	fy := 0.0
	if !b.CaughtUp {
		foot = append(foot, Op{Kind: OpLine, X: 0, Y: fy, W: width, H: 1, Fill: T.Divider})
	}
	fy += 12
	bh := 42.0
	bfill := T.Accent
	if st.Hover.Action == ActDismiss {
		bfill = T.AccentHover
	}
	lbl := briefing.DismissLabel
	foot = append(foot,
		Op{Kind: OpRoundRect, X: pad, Y: fy, W: inner, H: bh, Radius: 10, Fill: bfill},
		Op{Kind: OpText, X: pad + (inner-m.Width(lbl, FontButton))/2, Y: fy + (bh-lineH(FontButton))/2, Text: lbl, Font: FontButton, Color: 0xFFFFFF},
	)
	dismissHit := Hit{X: pad, Y: fy, W: inner, H: bh, Action: ActDismiss}
	fy += bh + 9
	src := "Official sources"
	if len(b.Sources) > 0 {
		src = "Sources: " + strings.Join(b.Sources, ", ")
	}
	foot = append(foot, Op{Kind: OpText, X: pad, Y: fy, Text: src, Font: FontSmall, Color: T.Text3})
	mute := "Mute this game"
	mw := m.Width(mute, FontSmall)
	mc := T.Text3
	if st.Hover.Action == ActMute {
		mc = T.Text2
	}
	foot = append(foot, Op{Kind: OpText, X: width - pad - mw, Y: fy, Text: mute, Font: FontSmall, Color: mc})
	muteHit := Hit{X: width - pad - mw - 4, Y: fy - 3, W: mw + 8, H: lineH(FontSmall) + 6, Action: ActMute}
	fy += lineH(FontSmall) + pad - 2
	footerH := fy

	// ---- Fit to max height ----------------------------------------------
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
		frac := L.ViewH / L.ContentH
		L.BarH = maxf(24, L.ViewH*frac)
		sc := clamp(st.Scroll, 0, L.MaxScroll)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(sc/L.MaxScroll)
		L.ScrollbarX = width - 6
	}

	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// card lays out one story at origin (0,0) with width w.
func card(m Measurer, s briefing.Story, i int, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	ip := 12.0
	x0 := ip
	if s.Highlight {
		x0 += 3
	}
	tw := w - x0 - ip
	expanded := st.Expanded[i]
	hovered := st.Hover.Index == i && (st.Hover.Action == ActToggle || st.Hover.Action == ActOpen)

	var ops []Op
	y := ip
	// badge
	lbl := s.Category.Label()
	bc := BadgeColor(s.Category)
	bw := m.Width(lbl, FontBadge) + 12
	bgCard := T.CardBg
	if s.Highlight {
		bgCard = T.CardHighlight
	}
	if hovered {
		bgCard = T.CardHover
	}
	ops = append(ops,
		Op{Kind: OpRoundRect, X: x0, Y: y, W: bw, H: 18, Radius: 5, Fill: Mix(bc, bgCard, 0.16)},
		Op{Kind: OpText, X: x0 + 6, Y: y + 2.5, Text: lbl, Font: FontBadge, Color: bc},
	)
	ago := briefing.Ago(s.Published, now)
	aw := m.Width(ago, FontSmall)
	ops = append(ops, Op{Kind: OpText, X: w - ip - aw, Y: y + 2, Text: ago, Font: FontSmall, Color: T.Text3})
	y += 18 + 8

	maxT, maxB := 2, 3
	if expanded {
		maxT, maxB = 6, 14
	}
	for _, ln := range Wrap(m, s.Title, FontTitle, tw, maxT) {
		ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: ln, Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle)
	}
	if s.Summary != "" {
		y += 3
		for _, ln := range Wrap(m, s.Summary, FontBody, tw, maxB) {
			ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
	}
	y += 7
	// attribution row: source · Official      Read more / Open ↗
	open := "Open source →"
	if s.Sponsored {
		// Paid placement: say so plainly, name the advertiser, no "Official" chip.
		attr := "Sponsored"
		if s.Sponsor != "" {
			attr += " · " + s.Sponsor
		}
		ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: attr, Font: FontSmall, Color: T.Text3})
		open = "Learn more →"
	} else {
		attr := s.Source
		ops = append(ops, Op{Kind: OpText, X: x0, Y: y, Text: attr, Font: FontSmall, Color: T.Text3})
		ax := x0 + m.Width(attr, FontSmall) + 6
		off := "OFFICIAL"
		ow := m.Width(off, FontBadge) + 10
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ax, Y: y + 0.5, W: ow, H: 15, Radius: 4, Fill: Mix(0xFFFFFF, bgCard, 0.07)},
			Op{Kind: OpText, X: ax + 5, Y: y + 1.5, Text: off, Font: FontBadge, Color: T.Text2},
		)
	}
	ow2 := m.Width(open, FontSmallB)
	oc := T.AccentSoft
	if st.Hover.Action == ActOpen && st.Hover.Index == i {
		oc = 0xD8CBFF
	}
	ops = append(ops, Op{Kind: OpText, X: w - ip - ow2, Y: y, Text: open, Font: FontSmallB, Color: oc})
	openHit := Hit{X: w - ip - ow2 - 6, Y: y - 4, W: ow2 + 12, H: lineH(FontSmallB) + 8, Action: ActOpen, Index: i}
	y += lineH(FontSmall) + ip

	bg := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bgCard}
	all := []Op{bg}
	if s.Highlight {
		all = append(all, Op{Kind: OpRoundRect, X: 0, Y: 0, W: 3.5, H: y, Radius: 1.75, Fill: T.Accent})
	}
	all = append(all, ops...)
	// Open hit is listed first so it wins over the card-wide toggle.
	return all, y, []Hit{openHit, {X: 0, Y: 0, W: w, H: y, Action: ActToggle, Index: i}}
}

func lineH(f Font) float64 { return f.Size*1.36 + 0.5 }

// LineHeight exposes the line height used for a font.
func LineHeight(f Font) float64 { return lineH(f) }

// Wrap greedily word-wraps s to width w, at most maxLines lines; the last
// line is ellipsised if text remains.
func Wrap(m Measurer, s string, f Font, w float64, maxLines int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for i := 0; i < len(words); i++ {
		word := words[i]
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if m.Width(try, f) <= w {
			cur = try
			continue
		}
		if cur == "" { // single word wider than line: hard-break
			cut := fitRunes(m, word, f, w)
			lines = append(lines, cut)
			words[i] = word[len(cut):]
			i--
		} else {
			lines = append(lines, cur)
			cur = ""
			i--
		}
		if len(lines) == maxLines {
			rest := strings.Join(words[i+1:], " ")
			if rest != "" || cur != "" {
				lines[maxLines-1] = ellipsis(m, lines[maxLines-1], f, w)
			}
			return lines
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func fitRunes(m Measurer, s string, f Font, w float64) string {
	r := []rune(s)
	n := len(r)
	for n > 1 && m.Width(string(r[:n]), f) > w {
		n--
	}
	return string(r[:n])
}

func ellipsis(m Measurer, s string, f Font, w float64) string {
	r := []rune(strings.TrimRight(s, " ,.;:"))
	for len(r) > 0 && m.Width(string(r)+"…", f) > w {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ,.;:") + "…"
}

// HitTest returns the first hit at panel coordinates (x, y).
func (L Layout) HitTest(x, y, scroll float64) (Hit, bool) {
	for _, h := range L.Hits {
		if h.InContent {
			if y < L.ViewY || y >= L.ViewY+L.ViewH {
				continue
			}
			if h.Contains(x, y-L.ViewY+scroll) {
				return h, true
			}
		} else if h.Contains(x, y) {
			return h, true
		}
	}
	return Hit{}, false
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Clamp is exported for renderers that manage scroll.
func Clamp(v, lo, hi float64) float64 { return clamp(v, lo, hi) }
