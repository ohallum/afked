package layout

import (
	"math"
	"net/url"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/images"
	"afked/internal/resources"
)

// Toolkit (navigation handoff, 2026-12-10): Resources promoted to a tab.
// Two-column cards at standard widths, one column when narrow; game-
// specific favorites first, then Essentials, then by category. Filters
// are hidden when empty; Discord never dominates the default view.

var toolkitChips = []struct{ ID, Label string }{
	{"fav", "Favorites"}, {"Utilities", "Tools"}, {"Databases", "Databases"}, {"Addons/Mods", "Addons"},
	{"Guides", "Guides"}, {"Maps", "Maps"}, {"Progress", "Trackers"}, {"Builds", "Builds"}, {"Economy", "Economy"},
	{"Performance", "Performance"}, {"Esports", "Esports"}, {"discord", "Discord"}, {"Official", "Official"},
}

func isDiscord(x resources.Resource) bool {
	return strings.Contains(x.URL, "discord.gg") || strings.Contains(x.URL, "discord.com")
}

func toolkitKeep(x resources.Resource, id string, st UIState) bool {
	switch id {
	case "":
		return true
	case "fav":
		return st.ResPrefs.Favorites[x.ID]
	case "discord":
		return isDiscord(x)
	}
	return has(x.Categories, id)
}

func has(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func toolkitFilters(b briefing.Briefing, st UIState) []TabFilter {
	fs := []TabFilter{{ID: "", Label: "All"}}
	for _, c := range toolkitChips {
		for _, x := range b.Resources {
			if toolkitKeep(x, c.ID, st) {
				fs = append(fs, TabFilter{ID: c.ID, Label: c.Label})
				break
			}
		}
	}
	if len(fs) <= 2 {
		return nil
	}
	return fs
}

func domainOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

func toolkitTab(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	push := func(o []Op, h float64, hs []Hit, dx float64) {
		for _, op := range o {
			op.X += dx
			op.Y += y
			ops = append(ops, op)
		}
		for _, hh := range hs {
			hh.X += dx
			hh.Y += y
			hits = append(hits, hh)
		}
	}
	so, sh, shits := contentSearch(m, st, w, "Search tools, sites and what they're for")
	push(so, sh, shits, 0)
	y += sh + 14
	all := resources.Rank(b.Resources, st.ResPrefs, now)
	idxOf := map[string]int{}
	for i, x := range b.Resources {
		idxOf[x.ID] = i
	}
	cols := 1
	if w >= 560 {
		cols = 2
	}
	cw := (w - float64(cols-1)*10) / float64(cols)
	shown := map[string]bool{}
	grid := func(xs []resources.Resource) {
		var rowH []float64
		var cards [][]Op
		var cardHits [][]Hit
		for _, x := range xs {
			o, h, hs := toolCard(m, x, idxOf[x.ID], st, cw, briefing.ShortName(b.GameName))
			cards = append(cards, o)
			cardHits = append(cardHits, hs)
			rowH = append(rowH, h)
			shown[x.ID] = true
		}
		for i := 0; i < len(cards); i += cols {
			h := rowH[i]
			if cols == 2 && i+1 < len(cards) && rowH[i+1] > h {
				h = rowH[i+1]
			}
			for c := 0; c < cols && i+c < len(cards); c++ {
				dx := float64(c) * (cw + 10)
				o := cards[i+c]
				o[0].H = h // equal heights in a row
				push(o, h, cardHits[i+c], dx)
			}
			y += h + 10
		}
	}
	section := func(t string) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: t, Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle) + 10
	}
	q := strings.TrimSpace(st.Query)
	switch {
	case len(all) == 0:
		for _, ln := range Wrap(m, "No verified resources for "+briefing.ShortName(b.GameName)+" yet. AFKed won't guess links: suggest one below.", FontBody, w, 3) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
		y += 12
	case st.TabFilter != "" || q != "":
		var res []resources.Resource
		for _, x := range all {
			if toolkitKeep(x, st.TabFilter, st) && resources.Match(x, "", "", q) {
				res = append(res, x)
			}
		}
		section(count(len(res), "result", "results"))
		if len(res) == 0 {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "Nothing matches. Clear the filter or try another word.", Font: FontBody, Color: T.Text2})
			y += lineH(FontBody) + 12
		}
		grid(res)
	default:
		var favs []resources.Resource
		for _, x := range all {
			if st.ResPrefs.Favorites[x.ID] {
				favs = append(favs, x)
			}
		}
		if len(favs) > 0 {
			section("Your favorites")
			grid(favs)
		}
		var ess []resources.Resource
		for _, x := range resources.Essentials(all, st.ResPrefs, now) {
			if !shown[x.ID] && !isDiscord(x) {
				ess = append(ess, x)
			}
		}
		if len(ess) > 0 {
			section("Essential resources")
			grid(ess)
		}
		for _, c := range resources.Categories {
			var xs []resources.Resource
			for _, x := range all {
				if !shown[x.ID] && !isDiscord(x) && len(x.Categories) > 0 && x.Categories[0] == c {
					xs = append(xs, x)
				}
			}
			if len(xs) > 0 {
				section(c)
				grid(xs)
			}
		}
		// Discord servers last, and only two by default.
		var ds []resources.Resource
		for _, x := range all {
			if !shown[x.ID] && isDiscord(x) && len(ds) < 2 {
				ds = append(ds, x)
			}
		}
		if len(ds) > 0 {
			section("Discord")
			grid(ds)
		}
	}
	// Join the community (founder, 2026-12-10: "community should be on the
	// toolkit tab at the bottom"): the game's verified Discord servers and
	// subreddits, the places to join, even when there are no tools yet.
	// The Community tab keeps what people are talking about.
	if len(b.RedditLinks)+len(b.Communities) > 0 && st.TabFilter == "" && strings.TrimSpace(st.Query) == "" {
		y += 6
		o, h, hs := redditHub(m, b, st, w)
		push(o, h, hs, 0)
		y += h + 14
	}
	// Suggest a resource (feedback page).
	lbl := "Suggest a resource"
	bw := m.Width(lbl, FontSmallB) + 28
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 6, Text: "Missing a tool you use?", Font: FontSmall, Color: T.Text2})
	bx := m.Width("Missing a tool you use?", FontSmall) + 14
	ops = append(ops, Op{Kind: OpRoundRect, X: bx, Y: y, W: bw, H: 30, Radius: 15, Fill: T.CardBg, Border: T.Divider, HasBorder: true},
		Op{Kind: OpText, X: bx + 14, Y: y + (30-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: T.Text})
	hits = append(hits, Hit{X: bx, Y: y, W: bw, H: 30, Action: ActResSuggest, Key: true, Tip: "Send us a resource for " + briefing.ShortName(b.GameName)})
	y += 40
	return ops, y, hits
}

// toolCard: icon, name, purpose, domain, category and compatibility, star
// and an external-link mark.
func toolCard(m Measurer, x resources.Resource, i int, st UIState, w float64, game string) ([]Op, float64, []Hit) {
	T := Theme
	ip := 14.0
	fill := T.CardBg
	if st.Hover.Action == ActResOpen && st.Hover.Index == i {
		fill = T.CardHover
	}
	ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: 0, Radius: T.CardRadius, Fill: fill}}
	tile := 32.0
	ini := strings.ToUpper(string([]rune(strings.TrimPrefix(x.Name, "r/") + "?")[0]))
	ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: ip, W: tile, H: tile, Radius: 8, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.22)},
		Op{Kind: OpText, X: ip + (tile-m.Width(ini, FontTitle))/2, Y: ip + (tile-lineH(FontTitle))/2, Text: ini, Font: FontTitle, Color: T.Text})
	ops = append(ops, siteIcon(x.URL, ip, ip, tile, 8))
	tx := ip + tile + 12
	tw := w - tx - 62
	y := ip - 2
	ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: line1(m, x.Name, FontHeadline, tw), Font: FontHeadline, Color: T.Text})
	y += lineH(FontHeadline)
	ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: line1(m, domainOf(x.URL), FontSmall, tw), Font: FontSmall, Color: T.Text3})
	y += lineH(FontSmall) + 4
	for _, ln := range Wrap(m, x.Desc, FontSmall, w-tx-ip, 2) {
		ops = append(ops, Op{Kind: OpText, X: tx, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	// Labels: category, compatibility, price (only when known).
	var labels []string
	if len(x.Categories) > 0 {
		lbl := x.Categories[0]
		if isDiscord(x) {
			lbl = "Discord"
		}
		labels = append(labels, lbl)
	}
	if x.Note != "" && x.Note != "All editions" {
		labels = append(labels, x.Note)
	}
	if x.Pricing != "" {
		labels = append(labels, strings.ToUpper(x.Pricing[:1])+x.Pricing[1:])
	}
	if x.Status == "unavailable" {
		labels = append(labels, "Unavailable")
	}
	lx := tx
	y += 6
	// "Pin for all WoW editions" (v0.71 P0.5): only on a pinned site that
	// serves more than one edition of this game.
	var scopeHit []Hit
	if fam := st.ResPrefs.Share[x.ID]; fam != "" && st.ResPrefs.Pinned[x.ID] {
		l := "Pin for all " + fam + " editions"
		tip := "Pin " + x.Name + " for every " + fam + " edition"
		if st.ResPrefs.AllEditions[x.ID] {
			l, tip = "Pinned for all "+fam+" editions", "Pin "+x.Name+" for this edition only"
		}
		lw := m.Width(l, FontBadge) + 12
		if lw <= w-tx-ip {
			ops = append(ops, Op{Kind: OpRoundRect, X: tx, Y: y, W: lw, H: 18, Radius: 9, Fill: Mix(T.Accent, T.CardBg, 0.16)},
				Op{Kind: OpText, X: tx + 6, Y: y + 1, Text: l, Font: FontBadge, Color: T.Accent})
			scopeHit = []Hit{{X: tx, Y: y, W: lw, H: 18, Action: ActResPinAll, Index: i, Key: true, Tip: tip}}
			y += 24
		}
	}
	for _, l := range labels {
		lw := m.Width(l, FontBadge) + 12
		if lx+lw > w-ip {
			break
		}
		col := T.Text2
		if l == "Unavailable" {
			col = T.Warning
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: lx, Y: y, W: lw, H: 18, Radius: 9, Fill: Mix(col, T.CardBg, 0.16)},
			Op{Kind: OpText, X: lx + 6, Y: y + 1, Text: l, Font: FontBadge, Color: col})
		lx += lw + 6
	}
	y += 18
	h := y + ip
	ops[0].H = h
	fav := st.ResPrefs.Favorites[x.ID]
	scol := T.Text3
	if fav {
		scol = T.Warning
	}
	ops = append(ops, starIcon(w-50, ip+10, 8, scol, fav)...)
	ax, ay := w-ip-14, ip+10
	ops = append(ops, Op{Kind: OpStroke, Pts: []float64{ax - 4, ay + 5, ax + 5, ay - 4}, Color: T.AccentSoft, W: 1.8},
		Op{Kind: OpStroke, Pts: []float64{ax - 1, ay - 4, ax + 5, ay - 4, ax + 5, ay + 2}, Color: T.AccentSoft, W: 1.8})
	tip := "Star: keep " + x.Name + " in your favorites"
	if fav {
		tip = "Remove " + x.Name + " from your favorites"
	}
	var pin []Hit
	if fav {
		// Starred sites can go on the minimized icon (founder, 2026-12-11).
		on := st.ResPrefs.Pinned[x.ID]
		pcol := T.Text3
		ptip := "Pin " + x.Name + " for " + game + " (minimized icon)"
		if on {
			pcol, ptip = T.Accent, "Unpin "+x.Name+" from "+game
		}
		ops = append(ops, pinIcon(w-80, ip+10, pcol, on)...)
		pin = []Hit{{X: w - 94, Y: 0, W: 28, H: 40, Action: ActResPin, Index: i, Key: true, Tip: ptip}}
	}
	pin = append(scopeHit, pin...)
	return ops, h, append(pin, []Hit{
		{X: w - 64, Y: 0, W: 30, H: 40, Action: ActResStar, Index: i, Key: true, Tip: tip},
		{X: 0, Y: 0, W: w, H: h, Action: ActResOpen, Index: i, Key: true, Tip: "Open " + x.Name + " in your browser"},
	}...)
}

// pinIcon: a push pin (filled when pinned to the minimized icon).
func pinIcon(cx, cy float64, c Color, filled bool) []Op {
	ops := []Op{
		{Kind: OpStroke, Pts: []float64{cx - 4, cy - 7, cx + 4, cy - 7}, Color: c, W: 1.8},
		{Kind: OpStroke, Pts: []float64{cx - 3, cy - 7, cx - 3, cy - 1, cx - 6, cy + 2, cx + 6, cy + 2, cx + 3, cy - 1, cx + 3, cy - 7}, Color: c, W: 1.6},
		{Kind: OpStroke, Pts: []float64{cx, cy + 2, cx, cy + 8}, Color: c, W: 1.8},
	}
	if filled {
		ops = append(ops, Op{Kind: OpRoundRect, X: cx - 3, Y: cy - 7, W: 6, H: 8, Radius: 1, Fill: c})
	}
	return ops
}

// siteIcon: the site's own icon on a light plate over its letter tile
// (founder, 2026-12-11). Drawn only once cached; the letter shows until then.
func siteIcon(site string, x, y, size, radius float64) Op {
	pad := math.Round(size * 0.16)
	return Op{Kind: OpImage, Text: images.IconKey(site), X: x + pad, Y: y + pad, W: size - 2*pad, H: size - 2*pad,
		Contain: true, Center: true, Plate: true, PlatePad: pad, Radius: radius, Fill: Color(0xF4F4F8)}
}
