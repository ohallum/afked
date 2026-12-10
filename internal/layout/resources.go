package layout

import (
	"fmt"
	"math"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/resources"
)

// buildResources: "Your gaming toolkit" (Resources handoff, 2026-12-10).
// The game's bookmarkable tools: My Toolkit (starred), Essentials, then
// everything by category; search, intent and category filters combine.
// Links open in the browser only when clicked; nothing is fetched.
func buildResources(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	hf := Font{Size: 20, Line: 26, Weight: 700}
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Your gaming toolkit", Font: hf, Color: T.Text})
	y += lineH(hf) + 2
	sub := "Everything worth bookmarking for " + briefing.ShortName(b.GameName) + "."
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, sub, FontSmall, inner), Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 12
	y = searchBox(&L, st, m, pad, inner, y, "Search tools, sites and what they're for")

	all := resources.Rank(b.Resources, st.ResPrefs, now)
	idxOf := map[string]int{}
	for i, x := range b.Resources {
		idxOf[x.ID] = i
	}
	// Filter chips: only intents and categories this game actually has.
	present := func(get func(resources.Resource) []string, vocab []string) []string {
		have := map[string]bool{}
		for _, x := range all {
			for _, v := range get(x) {
				have[v] = true
			}
		}
		var out []string
		for _, v := range vocab {
			if have[v] {
				out = append(out, v)
			}
		}
		return out
	}
	intents := present(func(x resources.Resource) []string { return x.Intents }, resources.Intents)
	cats := present(func(x resources.Resource) []string { return x.Categories }, resources.Categories)
	vocabIdx := func(vocab []string, l string) int {
		for i, v := range vocab {
			if v == l {
				return i
			}
		}
		return -1
	}
	chipRow := func(labels []string, base int, cur string, y float64) float64 {
		cx := pad
		vocab := resources.Categories
		if base == 100 {
			vocab = resources.Intents
		}
		for _, l := range labels {
			i := vocabIdx(vocab, l) // Index = position in the full vocabulary
			lbl := strings.ToUpper(l[:1]) + l[1:]
			cw := m.Width(lbl, FontSmallB) + 20
			if cx > pad && cx+cw > pad+inner {
				cx = pad
				y += 32
			}
			sel := l == cur
			fill, col := T.CardBg, T.Text2
			if sel {
				fill, col = Mix(TokBrandAfkPurple, T.PanelBg, 0.3), T.Text
			} else if st.Hover.Action == ActResFilter && st.Hover.Index == base+i {
				fill = T.CardHover
			}
			op := Op{Kind: OpRoundRect, X: cx, Y: y, W: cw, H: 26, Radius: 13, Fill: fill}
			if sel {
				op.Border, op.HasBorder = TokBrandAfkPurple, true
			}
			L.Header = append(L.Header, op, Op{Kind: OpText, X: cx + 10, Y: y + (26-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: col})
			tip := "Show only " + l
			if sel {
				tip = "Show everything"
			}
			L.Hits = append(L.Hits, Hit{X: cx, Y: y, W: cw, H: 26, Action: ActResFilter, Index: base + i, Key: true, Tip: tip})
			cx += cw + 6
		}
		return y + 34
	}
	if len(all) > 0 {
		y = chipRow(intents, 100, st.ResIntent, y)
		y = chipRow(cats, 0, st.ResCat, y)
	}
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	headerH := y + 1

	cy := 14.0
	section := func(title, note string) {
		L.Content = append(L.Content, Op{Kind: OpText, X: pad + 2, Y: cy, Text: title, Font: FontTitle, Color: T.Text})
		if note != "" {
			nw := m.Width(note, FontSmall)
			if m.Width(title, FontTitle)+nw+24 < inner {
				L.Content = append(L.Content, Op{Kind: OpText, X: pad + inner - nw, Y: cy + 3, Text: note, Font: FontSmall, Color: T.Text2})
			}
		}
		cy += lineH(FontTitle) + 8
	}
	shown := map[string]bool{}
	rows := func(xs []resources.Resource) {
		for _, x := range xs {
			i, ok := idxOf[x.ID]
			if !ok {
				continue
			}
			ops, h, hits := resourceRow(m, x, i, st, inner)
			for _, op := range ops {
				op.X += pad
				op.Y += cy
				L.Content = append(L.Content, op)
			}
			for _, hh := range hits {
				hh.X += pad
				hh.Y += cy
				hh.InContent = true
				L.Hits = append(L.Hits, hh)
			}
			cy += h + 8
			shown[x.ID] = true
		}
		cy += 8
	}
	filtered := st.ResCat != "" || st.ResIntent != "" || strings.TrimSpace(st.Query) != ""
	switch {
	case len(all) == 0:
		msg := "No verified resources for " + briefing.ShortName(b.GameName) + " yet. AFKed won't guess links: suggest one below."
		for _, ln := range Wrap(m, msg, FontBody, inner, 3) {
			L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy, Text: ln, Font: FontBody, Color: T.Text2})
			cy += lineH(FontBody)
		}
		cy += 12
	case filtered:
		var res []resources.Resource
		for _, x := range all {
			if resources.Match(x, st.ResCat, st.ResIntent, st.Query) {
				res = append(res, x)
			}
		}
		section(count(len(res), "result", "results"), "")
		if len(res) == 0 {
			L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy, Text: "Nothing matches. Clear a filter or try another word.", Font: FontBody, Color: T.Text2})
			cy += lineH(FontBody) + 12
		}
		rows(res)
	default:
		var favs []resources.Resource
		for _, x := range all {
			if st.ResPrefs.Favorites[x.ID] {
				favs = append(favs, x)
			}
		}
		if len(favs) > 0 {
			section("My Toolkit", "Starred, saved on this PC")
			rows(favs)
		}
		var ess []resources.Resource
		for _, x := range resources.Essentials(all, st.ResPrefs, now) {
			if !shown[x.ID] {
				ess = append(ess, x)
			}
		}
		if len(ess) > 0 {
			section("Essentials", "The tools worth having open")
			rows(ess)
		}
		for _, c := range resources.Categories {
			var xs []resources.Resource
			for _, x := range all {
				if !shown[x.ID] && len(x.Categories) > 0 && x.Categories[0] == c {
					xs = append(xs, x)
				}
			}
			if len(xs) > 0 {
				section(c, "")
				rows(xs)
			}
		}
	}
	// Suggest a Resource: the existing feedback page (Pulse).
	{
		lbl := "Suggest a resource"
		bw := m.Width(lbl, FontSmallB) + 28
		fill := T.CardBg
		if st.Hover.Action == ActResSuggest {
			fill = T.CardHover
		}
		L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy + 6, Text: "Missing a tool you use?", Font: FontSmall, Color: T.Text2})
		bx := pad + m.Width("Missing a tool you use?", FontSmall) + 12
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: bx, Y: cy, W: bw, H: 30, Radius: 15, Fill: fill, Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: bx + 14, Y: cy + (30-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: T.Text})
		L.Hits = append(L.Hits, Hit{X: bx, Y: cy, W: bw, H: 30, Action: ActResSuggest, InContent: true, Key: true, Tip: "Send us a resource for " + briefing.ShortName(b.GameName)})
		cy += 44
	}
	return finishTextPage(L, st, headerH, cy, width, maxH)
}

// resourceRow: neutral monogram (no favicon calls), name, compatibility
// and price labels when known, one purpose line, star and open.
func resourceRow(m Measurer, x resources.Resource, i int, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	ip := 12.0
	hov := st.Hover.Action == ActResOpen && st.Hover.Index == i
	fill := T.CardBg
	if hov {
		fill = T.CardHover
	}
	tile := 34.0
	ops := []Op{}
	// Neutral fallback icon: the first letter (no favicon calls).
	ini := strings.ToUpper(string([]rune(strings.TrimPrefix(x.Name, "r/"))[0]))
	ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: ip, W: tile, H: tile, Radius: 8, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.22)},
		Op{Kind: OpText, X: ip + (tile-m.Width(ini, FontTitle))/2, Y: ip + (tile-lineH(FontTitle))/2, Text: ini, Font: FontTitle, Color: T.Text})
	tx := ip + tile + 12
	right := 76.0 // star + open
	tw := w - tx - right
	y := ip - 1
	ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: line1(m, x.Name, FontHeadline, tw), Font: FontHeadline, Color: T.Text})
	// Labels after the name when they fit, else on the next line.
	var labels []string
	if x.Note != "" && x.Note != "All editions" {
		labels = append(labels, x.Note)
	}
	if x.Pricing != "" {
		labels = append(labels, strings.ToUpper(x.Pricing[:1])+x.Pricing[1:])
	}
	if x.Status == "unavailable" {
		labels = append(labels, "Unavailable")
	}
	lx := tx + m.Width(line1(m, x.Name, FontHeadline, tw), FontHeadline) + 8
	for _, l := range labels {
		lw := m.Width(l, FontBadge) + 12
		if lx+lw > tx+tw {
			break
		}
		col := T.Text2
		if l == "Unavailable" {
			col = T.Warning
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: lx, Y: y + 1, W: lw, H: 18, Radius: 9, Fill: Mix(col, T.CardBg, 0.16)},
			Op{Kind: OpText, X: lx + 6, Y: y + 2, Text: l, Font: FontBadge, Color: col})
		lx += lw + 6
	}
	y += lineH(FontHeadline)
	for _, ln := range Wrap(m, x.Desc, FontSmall, tw, 2) {
		ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	h := maxf(y+ip-2, tile+2*ip)
	// Star (local favorite).
	fav := st.ResPrefs.Favorites[x.ID]
	sx, sy := w-right+14, h/2
	scol := T.Text3
	if fav {
		scol = T.Warning
	}
	ops = append(ops, starIcon(sx+12, sy, 8, scol, fav)...)
	// Open: arrow out.
	ax := w - ip - 22
	acol := T.AccentSoft
	ops = append(ops, Op{Kind: OpStroke, Pts: []float64{ax + 4, sy + 6, ax + 14, sy - 4}, Color: acol, W: 1.8},
		Op{Kind: OpStroke, Pts: []float64{ax + 7, sy - 4, ax + 14, sy - 4, ax + 14, sy + 3}, Color: acol, W: 1.8})
	bg := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: h, Radius: T.CardRadius, Fill: fill}
	starTip := "Star: keep it in My Toolkit"
	if fav {
		starTip = "Remove from My Toolkit"
	}
	return append([]Op{bg}, ops...), h, []Hit{
		{X: sx, Y: 0, W: 28, H: h, Action: ActResStar, Index: i, Key: true, Tip: starTip},
		{X: 0, Y: 0, W: w, H: h, Action: ActResOpen, Index: i, Key: true, Tip: "Open " + x.Name + " in your browser"},
	}
}

// starIcon: a five-point star, filled when starred.
func starIcon(cx, cy, r float64, c Color, filled bool) []Op {
	var pts []float64
	var d strings.Builder
	for k := 0; k <= 10; k++ {
		rr := r
		if k%2 == 1 {
			rr = r * 0.45
		}
		a := -math.Pi/2 + float64(k)*math.Pi/5
		x, y := rr*math.Cos(a), rr*math.Sin(a)
		pts = append(pts, cx+x, cy+y)
		if k == 0 {
			fmt.Fprintf(&d, "M%.2f %.2f", x, y)
		} else {
			fmt.Fprintf(&d, " L%.2f %.2f", x, y)
		}
	}
	if filled {
		d.WriteString(" Z")
		return []Op{{Kind: OpPath, X: cx, Y: cy, W: 1, Text: d.String(), Fill: c}}
	}
	return []Op{{Kind: OpStroke, Pts: pts, Color: c, W: 1.5}}
}
