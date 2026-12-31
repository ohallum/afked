package layout

import (
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// buildSearch is Quick Intel (Ctrl+K / header search): a search box,
// suggested searches for this game, and results from what AFKed already
// knows. No match shows an honest message and ways to look further.
func buildSearch(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	// The box.
	by := y
	y = searchBox(&L, st, m, pad, inner, y, "Search any game, or "+briefing.ShortName(b.GameName)+" builds, videos, guides, patch notes…")
	// × closes search (the header's search icon does too).
	cxx := pad + inner - 24
	ccol := T.Text3
	if st.Hover.Action == ActSearch && st.Hover.Index == 2 {
		ccol = T.Text
	}
	L.Header = append(L.Header, closeIcon(cxx, by+22, ccol)...)
	for k := range L.Hits {
		if L.Hits[k].Action == ActSearch && L.Hits[k].Index == 1 {
			L.Hits[k].W = cxx - 20 - L.Hits[k].X // the box stops short of ×
		}
	}
	L.Hits = append(L.Hits, Hit{X: cxx - 18, Y: by + 4, W: 36, H: 36, Action: ActSearch, Index: 2, Key: true, Tip: "Close search (Esc)"})
	// Suggestions (always available: one click runs them).
	cx := pad
	for _, s := range briefing.SuggestionsFor(b) {
		cw := m.Width(s, FontSmallB) + 22
		if cx+cw > pad+inner {
			break
		}
		fill := T.CardBg
		if st.Hover.Action == ActSuggest && st.Query == s {
			fill = T.CardHover
		}
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: cx, Y: y, W: cw, H: 28, Radius: 14, Fill: fill},
			Op{Kind: OpText, X: cx + 11, Y: y + (28-lineH(FontSmallB))/2, Text: s, Font: FontSmallB, Color: T.Text2})
		L.Hits = append(L.Hits, Hit{X: cx, Y: y, W: cw, H: 28, Action: ActSuggest, URL: s})
		cx += cw + 8
	}
	y += 40
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	headerH := y + 1

	cy := 12.0
	add := func(ops []Op, hits []Hit, h float64) {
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
		cy += h + 10
	}
	if st.Query != "" {
		// Games first: any game in AFKed's catalog, whichever is open.
		// The query names another game (audit 2026-12-14 P1-10: "escape
		// from tarkov" with Honkai: Star Rail open said "0 results in AFKed
		// for Honkai: Star Rail"): that game is the scope, not the open one.
		games := SearchGames(st.Query, 6)
		otherGame := len(games) > 0
		for _, g := range games {
			if g.Key == b.GameKey || strings.HasPrefix(b.GameKey, g.Key+"@") {
				otherGame = false
			}
		}
		if len(games) > 0 {
			add([]Op{{Kind: OpText, X: 2, Y: 0, Text: "Games", Font: FontTitle, Color: T.Text}}, nil, lineH(FontTitle)-4)
			// A game AFKed doesn't have opens nothing silently: the first
			// hit is another game in its series (founder, 2026-12-17).
			if note := NotInAFKed(st.Query, games); note != "" {
				var ops []Op
				lines := Wrap(m, note, FontSmallB, inner-4, 2)
				for k, ln := range lines {
					ops = append(ops, Op{Kind: OpText, X: 2, Y: float64(k) * lineH(FontSmallB), Text: ln, Font: FontSmallB, Color: T.Text2})
				}
				add(ops, nil, float64(len(lines))*lineH(FontSmallB)-4)
			}
			for k, g := range games {
				rh := 52.0
				fill := T.CardBg
				if st.Hover.Action == ActDiscoverGame && st.Hover.Index == k {
					fill = T.CardHover
				}
				ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: rh, Radius: T.CardRadius, Fill: fill}}
				tx := 16.0
				if g.SteamAppID > 0 {
					if art := sources.SteamHeader(g.SteamAppID); st.img(art) {
						ops = append(ops, Op{Kind: OpImage, X: 8, Y: 8, W: 72, H: 36, Radius: 4, Text: art})
						tx = 92
					}
				}
				ops = append(ops, Op{Kind: OpText, X: tx, Y: 8, Text: trimTo(m, g.Name, FontBodyB(), inner-tx-130), Font: FontBodyB(), Color: T.Text})
				if g.Blurb != "" {
					ops = append(ops, Op{Kind: OpText, X: tx, Y: 28, Text: trimTo(m, g.Blurb, FontSmall, inner-tx-130), Font: FontSmall, Color: T.Text2})
				}
				lbl := "Open briefing →"
				if g.Key == b.GameKey || strings.HasPrefix(b.GameKey, g.Key+"@") {
					lbl = "Open now"
				}
				ops = append(ops, Op{Kind: OpText, X: inner - 16 - m.Width(lbl, FontSmallB), Y: (rh - lineH(FontSmallB)) / 2, Text: lbl, Font: FontSmallB, Color: T.AccentSoft})
				add(ops, []Hit{{X: 0, Y: 0, W: inner, H: rh, Action: ActDiscoverGame, Index: k, URL: g.Key, Key: true, Tip: "Open the " + g.Name + " briefing"}}, rh)
				cy -= 4
			}
			cy += 8
		}
		// The query is the open game's own name: the game row above is the
		// answer, so no "0 results… in" line under it (QA v0.94.7-RC1:
		// "dark souls iii" with Dark Souls III open).
		openGame := len(games) > 0 && (games[0].Key == b.GameKey || strings.HasPrefix(b.GameKey, games[0].Key+"@"))
		res := b.Search(st.Query)
		n := len(res)
		if n > 0 || (!otherGame && !openGame) {
			// The query it's for, always (audit 2026-12-14 v0.81.1: a stale
			// "0 results in AFKed for Baldur's Gate 3" under a new query).
			hd := count(n, "result", "results") + " for “" + trimTo(m, strings.TrimSpace(st.Query), FontSmallB, inner*0.5) + "” in " + briefing.ShortName(b.GameName)
			add([]Op{{Kind: OpText, X: 2, Y: 0, Text: hd, Font: FontSmallB, Color: T.Text2}}, nil, lineH(FontSmallB))
		}
		// Grouped by kind, best group first (founder, 2026-12-11: "videos,
		// builds, etc, everything").
		for _, g := range GroupSearch(b, res) {
			add([]Op{{Kind: OpText, X: 2, Y: 0, Text: g.Title, Font: FontTitle, Color: T.Text}}, nil, lineH(FontTitle)-4)
			for _, r := range g.Items {
				switch {
				case r.Index == -1:
					// A line of the latest patch notes.
					lines := Wrap(m, r.Change, FontBody, inner-32, 3)
					h := float64(len(lines))*lineH(FontBody) + 44
					ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: T.CardRadius, Fill: T.CardBg},
						{Kind: OpText, X: 16, Y: 12, Text: "LATEST PATCH", Font: FontBadge, Color: T.AccentSoft}}
					for k, ln := range lines {
						ops = append(ops, Op{Kind: OpText, X: 16, Y: 32 + float64(k)*lineH(FontBody), Text: ln, Font: FontBody, Color: T.Text})
					}
					add(ops, []Hit{{X: 0, Y: 0, W: inner, H: h, Action: ActOpen, Index: -1}}, h)
				case r.Index == -4:
					ops, h, hits := resourceRow(m, b.Resources[r.Res], r.Res, st, inner)
					add(ops, hits, h)
				default:
					s, ok := b.StoryAt(r.Index)
					if !ok {
						continue
					}
					ops, h, hits := card(m, s, r.Index, st, inner, now)
					add(ops, hits, h)
				}
			}
		}
		if n == 0 && otherGame {
			msg := "Open a game above for its briefing: news, patch notes, builds and videos."
			add([]Op{{Kind: OpText, X: 2, Y: 0, Text: trimTo(m, msg, FontSmall, inner), Font: FontSmall, Color: T.Text2}}, nil, lineH(FontSmall))
		} else if n == 0 && !openGame {
			msg := "Nothing in AFKed's intelligence for \"" + st.Query + "\" yet. AFKed won't guess: look further here."
			lines := Wrap(m, msg, FontBody, inner-32, 3)
			h := float64(len(lines))*lineH(FontBody) + 32
			ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: T.CardRadius, Fill: T.CardBg}}
			for k, ln := range lines {
				ops = append(ops, Op{Kind: OpText, X: 16, Y: 16 + float64(k)*lineH(FontBody), Text: ln, Font: FontBody, Color: T.Text2})
			}
			add(ops, nil, h)
		}
		// A game AFKed doesn't have: ask for it (v0.95.2). Opens the
		// player's email app; AFKed never says it was sent.
		if len(games) == 0 && n == 0 && len([]rune(strings.TrimSpace(st.Query))) >= 3 {
			l := "Request \"" + trimTo(m, strings.TrimSpace(st.Query), FontSmallB, inner*0.5) + "\" in AFKed →"
			w := m.Width(l, FontSmallB) + 28
			fill := Mix(actionPurple, T.CardBg, 0.22)
			if st.Hover.Action == ActRequestGame {
				fill = Mix(actionPurple, T.CardBg, 0.4)
			}
			add([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: 34, Radius: 8, Fill: fill, Border: actionPurple, HasBorder: true},
				{Kind: OpText, X: 14, Y: (34 - lineH(FontSmallB)) / 2, Text: l, Font: FontSmallB, Color: T.Text}},
				[]Hit{{X: 0, Y: 0, W: w, H: 34, Action: ActRequestGame, URL: strings.TrimSpace(st.Query), Key: true, Tip: "Request a game: opens your email app to the founder"}}, 34)
			cy -= 4
			add([]Op{{Kind: OpText, X: 2, Y: 0, Text: RequestFallback, Font: FontSmall, Color: T.Text3}}, nil, lineH(FontSmall))
		}
		// Look further (always offered, clearly outside AFKed's own results).
		qq := url.QueryEscape(st.Query + " " + briefing.ShortName(b.GameName))
		if otherGame {
			qq = url.QueryEscape(st.Query) // the query already names its game
		}
		for _, l := range []struct{ label, u string }{
			{"▶  Search YouTube for \"" + st.Query + "\" →", "https://www.youtube.com/results?search_query=" + qq},
			{"Search Reddit for \"" + st.Query + "\" →", "https://www.reddit.com/search/?q=" + qq},
		} {
			w := m.Width(l.label, FontSmallB) + 28
			add([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: 34, Radius: 8, Fill: Mix(actionPurple, T.CardBg, 0.22), Border: actionPurple, HasBorder: true},
				{Kind: OpText, X: 14, Y: (34 - lineH(FontSmallB)) / 2, Text: l.label, Font: FontSmallB, Color: T.Text}},
				[]Hit{{X: 0, Y: 0, W: w, H: 34, Action: ActOpen, Index: -3, URL: l.u}}, 34)
			cy -= 4
		}
	} else {
		tip := "Type to search everything AFKed has found for " + briefing.ShortName(b.GameName) + ": " + b.BuildWord() + ", settings, patch notes, Reddit, videos, events and rewards. Ctrl+K opens search while AFKed is focused."
		for _, ln := range Wrap(m, tip, FontBody, inner, 4) {
			add([]Op{{Kind: OpText, X: 2, Y: 0, Text: ln, Font: FontBody, Color: T.Text2}}, nil, lineH(FontBody)-10)
		}
	}
	return finishTextPage(L, st, headerH, cy, width, maxH)
}

// finishTextPage sizes a page with a text box (stable height while typing)
// and its scrolling content.
func finishTextPage(L Layout, st UIState, headerH, cy, width, maxH float64) Layout {
	T := Theme
	L.ContentH = cy + 8
	total := math.Min(maxH, headerH+L.ContentH+8)
	if total < 420 && maxH >= 420 {
		total = 420 // a stable size while typing
	}
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	if L.MaxScroll > 0 && L.ViewH > 0 {
		L.BarH = maxf(24, L.ViewH*L.ViewH/L.ContentH)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(clamp(st.Scroll, 0, L.MaxScroll)/L.MaxScroll)
		L.ScrollbarX = width - 7
	}
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// searchBox draws the text box shared by Quick Intel and "Which game is
// this?" (st.Query, st.SearchFocus). Returns the y below it.
func searchBox(L *Layout, st UIState, m Measurer, pad, inner, y float64, placeholder string) float64 {
	T := Theme
	bh := 44.0
	border := T.Divider
	if st.SearchFocus {
		border = TokBrandAfkPurple
	}
	L.Header = append(L.Header, Op{Kind: OpRoundRect, X: pad, Y: y, W: inner, H: bh, Radius: 10, Fill: T.CardBg, Border: border, HasBorder: true})
	L.Header = append(L.Header, searchIcon(pad+22, y+bh/2, T.Text2)...)
	f := Font{Size: 15, Line: 22, Weight: 400}
	tx := pad + 42
	if st.Query == "" {
		L.Header = append(L.Header, Op{Kind: OpText, X: tx, Y: y + (bh-lineH(f))/2, Text: Wrap(m, placeholder, f, inner-60, 1)[0], Font: f, Color: T.Text3})
	} else {
		q := Wrap(m, st.Query, f, inner-60, 1)[0]
		L.Header = append(L.Header, editLines(m, st.Query, []string{q}, []int{0}, tx, y+(bh-lineH(f))/2, f, st.Sel, st.SearchFocus, T.CardBg)...)
	}
	if st.SearchFocus && st.Query == "" {
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: tx + 1, Y: y + 12, W: 1.5, H: bh - 24, Fill: TokBrandAfkPurple})
	}
	L.Hits = append(L.Hits, Hit{X: pad, Y: y, W: inner, H: bh, Action: ActSearch, Index: 1}) // 1: focus the box
	return y + bh + 12
}

// SearchGroup is one kind of search result.
type SearchGroup struct {
	Title string
	Items []briefing.SearchResult
}

// GroupSearch sorts results into Builds & meta, Guides, Videos, News &
// updates, Patch notes and Toolkit, best-scoring group first, at most 8
// each.
func GroupSearch(b briefing.Briefing, res []briefing.SearchResult) []SearchGroup {
	order := []string{"Builds & meta", "Guides", "Videos", "News & updates", "Patch notes", "Toolkit"}
	byTitle := map[string]*SearchGroup{}
	best := map[string]float64{}
	for _, r := range res {
		t := "News & updates"
		switch {
		case r.Index == -1:
			t = "Patch notes"
		case r.Index == -4:
			t = "Toolkit"
		default:
			s, ok := b.StoryAt(r.Index)
			if !ok {
				continue
			}
			switch {
			case s.Kind == "video":
				t = "Videos"
			case s.Section == intel.Meta || len(s.Loadout) > 0:
				t = "Builds & meta"
			case s.Section == intel.Guides:
				t = "Guides"
			}
		}
		g := byTitle[t]
		if g == nil {
			g = &SearchGroup{Title: t}
			byTitle[t] = g
		}
		if len(g.Items) < 8 {
			g.Items = append(g.Items, r)
		}
		if r.Score > best[t] {
			best[t] = r.Score
		}
	}
	var out []SearchGroup
	for _, t := range order {
		if g := byTitle[t]; g != nil {
			out = append(out, *g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return best[out[i].Title] > best[out[j].Title] })
	return out
}
