package layout

import (
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/store"
)

// Watch (navigation handoff, 2026-12-10): Videos and Creators in one tab.
// Filters: For This Game (default), My Favorites, Trending, Guides,
// Official. Favorite creators are global (UIState.FavCreators): starred in
// one game, they show in every game. A video card's star favorites its
// creator. No live status: AFKed has no permitted live data, so it never
// claims anyone is live.

func watchFilters(b briefing.Briefing, st UIState) []TabFilter {
	fs := []TabFilter{{ID: "", Label: "For This Game"}, {ID: "fav", Label: "My Favorites"}}
	week := 0
	at := b.Generated
	if at.IsZero() {
		at = time.Now()
	}
	for _, v := range b.TopVideos {
		if !v.Older && at.Sub(v.Published) < 7*24*time.Hour {
			week++
		}
	}
	if week > 1 {
		fs = append(fs, TabFilter{ID: "trending", Label: "Trending"})
	}
	for _, v := range b.TopVideos {
		if intel.IsGuideTitle(v.Title) {
			fs = append(fs, TabFilter{ID: "guides", Label: "Guides"})
			break
		}
	}
	for _, s := range b.Stories {
		if isOfficialVideo(s) {
			fs = append(fs, TabFilter{ID: "official", Label: "Official"})
			break
		}
	}
	return fs
}

// favSet: favorite keys.
func favSet(st UIState) map[string]bool {
	m := map[string]bool{}
	for _, f := range st.FavCreators {
		m[f.Key] = true
	}
	return m
}

// starButton: an accessible star toggle (ActCreatorStar, URL = creator key,
// Index = story index of the video, or -1).
func starButton(x, y float64, on bool, key, name string, idx int) ([]Op, Hit) {
	T := Theme
	col := T.Text3
	if on {
		col = T.Warning
	}
	tip := "Favorite creator " + name
	if on {
		tip = "Remove " + name + " from favorite creators"
	}
	return starIcon(x+12, y+12, 8, col, on), Hit{X: x, Y: y, W: 24, H: 24, Action: ActCreatorStar, Index: idx, URL: key, Key: true, Tip: tip}
}

func watchTab(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	add := func(o []Op, h float64, hs []Hit) {
		for _, op := range o {
			op.Y += y
			ops = append(ops, op)
		}
		for _, hh := range hs {
			hh.Y += y
			hits = append(hits, hh)
		}
		y += h
	}
	favs := favSet(st)
	switch st.TabFilter {
	case "fav":
		add(favoritesView(m, b, st, w, now, false))
	case "trending", "guides", "official":
		add(videoList(m, b, st, w, now, st.TabFilter, favs))
	default:
		// For This Game: a compact My Favorites preview (it follows the
		// player across games), then this game's videos and creators.
		if len(st.FavCreators) > 0 {
			add(favoritesView(m, b, st, w, now, true))
			y += 10
		}
		add(videoList(m, b, st, w, now, "", favs))
		y += 10
		add(moreToWatch(m, b, st, w))
		if len(b.Creators) > 0 {
			y += 10
			add(creatorsList(m, b, st, w, now, favs))
		}
		if len(b.TopVideos) == 0 && len(b.Creators) == 0 {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: line1(m, "No recent videos for "+briefing.ShortName(b.GameName)+" yet.", FontBody, w), Font: FontBody, Color: T.Text2})
			y += lineH(FontBody) + 10
		}
	}
	return ops, y, hits
}

// videoList: this game's videos. Favorite creators get a gentle lift
// without overriding relevance, freshness or quality (+25% of their own
// score). Each row's star favorites the creator.
func videoList(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, filter string, favs map[string]bool) ([]Op, float64, []Hit) {
	T := Theme
	base := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
	type row struct {
		s     briefing.Story
		idx   int
		score float64
	}
	var rows []row
	for k, v := range b.TopVideos {
		if filter == "guides" && !intel.IsGuideTitle(v.Title) {
			continue
		}
		sc := float64(v.Views) + 1
		if favs[briefing.CreatorKey(v.ChannelURL, v.Source)] {
			sc *= 1.25
		}
		if v.Older {
			// Older top-ups stay below this fortnight's videos, newest first.
			sc = -now.Sub(v.Published).Hours()
		}
		if filter == "trending" {
			// Trending: what's gaining views fastest this week (views per
			// hour since upload), not the same list as For This Game.
			age := now.Sub(v.Published).Hours()
			if v.Older || age > 7*24 {
				continue
			}
			sc = float64(v.Views) / math.Max(age, 2)
		}
		rows = append(rows, row{v, base + k, sc})
	}
	if filter == "official" {
		rows = nil
		for i, s := range b.Stories {
			if isOfficialVideo(s) {
				rows = append(rows, row{s, i, float64(s.Published.Unix())})
			}
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].score > rows[j].score })
	var ops []Op
	var hits []Hit
	y := 0.0
	hd := map[string]string{"": "Top videos this week", "trending": "Trending right now", "guides": "Video guides", "official": "From the developer"}[filter]
	if len(rows) == 0 {
		return nil, 0, nil
	}
	if filter == "" {
		for _, r := range rows {
			if r.s.Older {
				hd = "Latest videos" // not all from this week: say so
				break
			}
		}
	}
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: hd, Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 10
	for _, r := range rows {
		v := r.s
		x := 0.0
		rh := 70.0
		hov := st.Hover.Action == ActOpen && st.Hover.Index == r.idx
		fill := T.CardBg
		if hov {
			fill = T.CardHover
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: w, H: rh, Radius: T.CardRadius, Fill: fill})
		if st.img(v.Image) {
			ops = append(ops, Op{Kind: OpImage, X: 6, Y: y + 6, W: 104, H: rh - 12, Radius: 6, Text: v.Image})
			ops = append(ops, playBadgeAt(58, y+rh/2)...)
			x = 118
		} else {
			x = 14
		}
		tw := w - x - 44
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + 12, Text: line1(m, v.Title, FontSmallB, tw), Font: FontSmallB, Color: T.Text})
		meta := v.Source
		if v.Views > 0 {
			meta += " · " + views(v.Views)
		}
		meta += " · " + briefing.Ago(v.Published, now)
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + 12 + lineH(FontSmallB) + 2, Text: line1(m, meta, FontSmall, tw), Font: FontSmall, Color: T.Text2})
		key := briefing.CreatorKey(v.ChannelURL, v.Source)
		sops, sh := starButton(w-36, y+(rh-24)/2, favs[key], key, v.Source, r.idx)
		ops = append(ops, sops...)
		hits = append(hits, sh, Hit{X: 0, Y: y, W: w - 40, H: rh, Action: ActOpen, Index: r.idx, Key: true, Tip: "Watch on YouTube"})
		y += rh + 8
	}
	return ops, y, hits
}

// playBadgeAt: a small play mark centred on (cx, cy).
func playBadgeAt(cx, cy float64) []Op {
	ops := playBadge(0, 0)
	for i := range ops {
		ops[i].X += cx
		ops[i].Y += cy
	}
	return ops
}

// creatorsList: this game's top creators (up to 25) with link buttons and
// a star each.
func creatorsList(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, favs map[string]bool) ([]Op, float64, []Hit) {
	ops, hits, h := creatorsPage(b, st, m, w, now)
	return ops, h, hits
}

// favoritesView: My Favorites. Defaults to every game; All Games / This
// Game filters and search (Query) when the full view is open. compact:
// the short preview at the top of For This Game.
func favoritesView(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, compact bool) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	title := "My Favorites"
	note := "All games"
	if st.FavScope == "this" && !compact {
		note = briefing.ShortName(b.GameName) + " only"
	}
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: title, Font: FontTitle, Color: T.Text})
	tw := m.Width(title, FontTitle)
	ops = append(ops, Op{Kind: OpText, X: tw + 10, Y: y + 2, Text: "· " + note, Font: FontSmallB, Color: T.Text2})
	if compact && len(st.FavCreators) > 2 {
		lk := "See all →"
		lw := m.Width(lk, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: w - lw, Y: y + 2, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: w - lw - 6, Y: y - 4, W: lw + 12, H: 26, Action: ActTabFilter, Index: 1, Key: true, Tip: "All favorite creators"})
	}
	y += lineH(FontTitle) + 10
	if !compact {
		// All Games / This Game, then search.
		scopes := []TabFilter{{ID: "", Label: "All Games"}, {ID: "this", Label: "This Game"}}
		cops, chits, ch := chipBar(m, scopes, st.FavScope, w)
		for _, op := range cops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h := range chits {
			h.Y += y
			h.Action = ActFavScope
			hits = append(hits, h)
		}
		y += ch + 10
		sops, sh, shits := contentSearch(m, st, w, "Search your favorite creators")
		for _, op := range sops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h := range shits {
			h.Y += y
			hits = append(hits, h)
		}
		y += sh + 12
	}
	var list []store.FavCreator
	q := strings.ToLower(strings.TrimSpace(st.Query))
	for _, f := range st.FavCreators {
		if !compact && st.FavScope == "this" && !covers(f, b.GameName) {
			continue
		}
		if !compact && q != "" && !strings.Contains(strings.ToLower(f.Name+" "+strings.Join(f.Games, " ")), q) {
			continue
		}
		list = append(list, f)
	}
	if compact && len(list) > 2 {
		list = list[:2]
	}
	if len(list) == 0 {
		msg := "Your favorite creators, wherever you play. Star a creator to add them here."
		if len(st.FavCreators) > 0 {
			msg = "No favorite creators match. Try All Games or another word."
		}
		for _, ln := range Wrap(m, msg, FontBody, w, 3) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
		return ops, y + 8, hits
	}
	cols := 1
	if w >= 560 {
		cols = 2
	}
	cw := (w - float64(cols-1)*10) / float64(cols)
	ch := 96.0
	for i, f := range list {
		x := float64(i%cols) * (cw + 10)
		cy := y + float64(i/cols)*(ch+10)
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: cy, W: cw, H: ch, Radius: T.CardRadius, Fill: T.CardBg})
		ini := strings.ToUpper(string([]rune(f.Name + "?")[0]))
		ops = append(ops, Op{Kind: OpRoundRect, X: x + 12, Y: cy + 12, W: 32, H: 32, Radius: 16, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.3)},
			Op{Kind: OpText, X: x + 12 + (32-m.Width(ini, FontTitle))/2, Y: cy + 12 + (32-lineH(FontTitle))/2, Text: ini, Font: FontTitle, Color: T.Text})
		tx := x + 54
		ttw := cw - 54 - 40
		ops = append(ops, Op{Kind: OpText, X: tx, Y: cy + 12, Text: line1(m, f.Name, FontHeadline, ttw), Font: FontHeadline, Color: T.AccentSoft})
		games := strings.Join(f.Games, " · ")
		if games == "" {
			games = "Saved creator"
		}
		ops = append(ops, Op{Kind: OpText, X: tx, Y: cy + 12 + lineH(FontHeadline), Text: line1(m, games, FontSmall, ttw), Font: FontSmall, Color: T.Text2})
		sops, sh := starButton(x+cw-36, cy+10, true, f.Key, f.Name, -1)
		ops = append(ops, sops...)
		hits = append(hits, sh)
		// Latest known video (cached), else the channel link. Nothing is
		// invented: no activity or live status without data.
		ly := cy + ch - 30
		if f.LatestURL != "" {
			lt := "Latest: " + f.LatestTitle
			ops = append(ops, Op{Kind: OpText, X: x + 12, Y: ly + 4, Text: line1(m, lt, FontSmall, cw-24-100), Font: FontSmall, Color: T.Text})
			hits = append(hits, Hit{X: x + 8, Y: ly, W: cw - 120, H: 24, Action: ActOpen, Index: -4, URL: f.LatestURL, Key: true, Tip: "Watch " + f.Name + "'s latest video"})
		}
		lk := "View channel ↗"
		lw := m.Width(lk, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: x + cw - 12 - lw, Y: ly + 4, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: x + cw - 18 - lw, Y: ly, W: lw + 12, H: 24, Action: ActOpen, Index: -4, URL: f.URL, Key: true, Tip: f.Name + "'s channel"})
	}
	rows := (len(list) + cols - 1) / cols
	y += float64(rows)*(ch+10) - 10
	if !compact {
		y += 8
		for _, ln := range Wrap(m, "Favorites follow you across games. This game's recommendations stay about this game.", FontSmall, w, 2) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall)
		}
	}
	return ops, y + 4, hits
}

// covers: the favorite has been seen covering this game.
func covers(f store.FavCreator, game string) bool {
	for _, g := range f.Games {
		if strings.EqualFold(g, game) {
			return true
		}
	}
	return false
}

// moreToWatch: link-outs for more than AFKed's own list (guides and new
// uploads on YouTube, streams on Twitch). Links only: AFKed reads no live
// data, so it never says who is live.
func moreToWatch(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	name := briefing.ShortName(b.GameName)
	q := url.QueryEscape(briefing.YouTubeQuery(b.GameName))
	links := []struct{ label, u string }{
		{name + " guides on YouTube", "https://www.youtube.com/results?search_query=" + url.QueryEscape(briefing.YouTubeQuery(b.GameName)+" guide")},
		{"Newest " + name + " videos", "https://www.youtube.com/results?search_query=" + q + "&sp=CAI%3D"},
		{"Find " + name + " streams on Twitch", "https://www.twitch.tv/search?term=" + q},
	}
	var ops []Op
	var hits []Hit
	ops = append(ops, Op{Kind: OpText, X: 2, Y: 0, Text: "More to watch", Font: FontTitle, Color: T.Text})
	y := lineH(FontTitle) + 8
	x := 0.0
	ch := 30.0
	for _, l := range links {
		lw := m.Width(l.label+" ↗", FontSmallB) + 24
		if x > 0 && x+lw > w {
			x = 0
			y += ch + 8
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: lw, H: ch, Radius: 15, Fill: T.CardBg, Border: T.PanelBorder, HasBorder: true},
			Op{Kind: OpText, X: x + 12, Y: y + (ch-lineH(FontSmallB))/2, Text: l.label + " ↗", Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: x, Y: y, W: lw, H: ch, Action: ActOpen, Index: -4, URL: l.u, Tip: "Opens in your browser"})
		x += lw + 8
	}
	return ops, y + ch + 6, hits
}
