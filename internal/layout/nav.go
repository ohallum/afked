package layout

import (
	"math"
	"regexp"
	"strings"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// Navigation handoff (founder, 2026-12-10): every tab opens with a
// headline, a subheading and filters that fit this game (empty filters are
// hidden). UIState.TabFilter holds the chosen filter ID ("" = All).

type tabIntro struct{ Headline, Sub string }

var tabIntros = map[int]tabIntro{}

func init() {
	tabIntros[0] = tabIntro{"While you were AFK.", "Everything worth knowing before you play."}
	tabIntros[tabID("updates")] = tabIntro{"The game changed.", "Here's what you missed."}
	tabIntros[tabID("meta")] = tabIntro{"Play smarter. Sweat less.", "The builds, strategies and settings that give you an edge."}
	tabIntros[TabEvents] = tabIntro{"Don't miss the good stuff.", "Events, rewards and limited-time opportunities."}
	tabIntros[TabWatch] = tabIntro{"Worth the watch.", "The best content from the creators who know your game."}
	tabIntros[tabID("reddit")] = tabIntro{"Meanwhile, in the community...", "What everyone's talking about."}
	tabIntros[TabToolkit] = tabIntro{"Every gamer needs a toolkit.", "Everything worth bookmarking for your game."}
}

// TabFilter is one secondary filter chip.
type TabFilter struct {
	ID, Label string
	keep      func(s briefing.Story) bool // story tabs
}

var (
	reHotfix = regexp.MustCompile(`(?i)\bhot ?fix(es)?\b`)
	reTier   = regexp.MustCompile(`(?i)\btier ?lists?\b|\b[sa]-tier\b|\btier\b`)
	// Tier sets (MMOs): raid sets, their bonuses and tokens.
	reTierSet = regexp.MustCompile(`(?i)\btier ?(\d+ )?sets?\b|\bset bonus(es)?\b|\btier tokens?\b|\btier \d\b|\b\d[- ]?(piece|set)\b`)
	reReset   = regexp.MustCompile(`(?i)\b(reset|weekly|daily)\b`)
)

func storyFilters(tab int) []TabFilter {
	switch tab {
	case tabID("updates"):
		return []TabFilter{
			{ID: "patch", Label: "Patch Notes", keep: func(s briefing.Story) bool {
				return s.Section == intel.Updates && !reHotfix.MatchString(s.Title)
			}},
			{ID: "hotfix", Label: "Hotfixes", keep: func(s briefing.Story) bool { return reHotfix.MatchString(s.Title) }},
			{ID: "news", Label: "News", keep: func(s briefing.Story) bool {
				return s.Section == intel.ComingSoon || s.Section == intel.Health
			}},
			{ID: "dev", Label: "Developer Posts", keep: func(s briefing.Story) bool { return s.Section == intel.Dev || s.DevPost }},
		}
	case tabID("meta"):
		return []TabFilter{
			{ID: "builds", Label: "Builds", keep: func(s briefing.Story) bool { return len(s.Loadout) > 0 || intel.IsMetaTitle(s.Title) }},
			{ID: "tiers", Label: "Tier Lists", keep: func(s briefing.Story) bool { return reTier.MatchString(s.Title) }},
			{ID: "strategy", Label: "Strategies", keep: func(s briefing.Story) bool { return s.Section == intel.Guides }},
			{ID: "optimize", Label: "Optimize", keep: func(s briefing.Story) bool { return intel.IsOptimizeTitle(s.Title) }},
		}
	case TabEvents:
		return []TabFilter{
			{ID: "live", Label: "Live Now", keep: func(s briefing.Story) bool {
				return isEvent(s) && intel.OfferKind(s.Title) == "event"
			}},
			{ID: "rewards", Label: "Rewards", keep: func(s briefing.Story) bool { return intel.OfferKind(s.Title) == "reward" }},
			{ID: "resets", Label: "Resets", keep: func(s briefing.Story) bool { return reReset.MatchString(s.Title) }},
		}
	case tabID("reddit"):
		return []TabFilter{
			{ID: "trending", Label: "Trending", keep: func(s briefing.Story) bool { return s.Section == intel.Community && s.Engagement > 0 }},
			{ID: "discussions", Label: "Discussions", keep: func(s briefing.Story) bool { return s.Section == intel.Community && s.Comments > 0 }},
			{ID: "discoveries", Label: "Discoveries", keep: func(s briefing.Story) bool { return s.Section == intel.Discoveries }},
			{ID: "humor", Label: "Humor", keep: func(s briefing.Story) bool { return s.Section == intel.Viral }},
		}
	}
	return nil
}

// TabFilters: the chips this tab shows for this game, All first. Filters
// with nothing in them are hidden (no irrelevant filters).
func TabFilters(b briefing.Briefing, st UIState) []TabFilter {
	tab := validTab(b, st.Tab)
	all := []TabFilter{{ID: "", Label: "All"}}
	switch tab {
	case 0:
		// No chips on Catch Up (founder, 2026-12-10: "I dont think we need
		// these"): it is already the curated briefing. Depth stays a setting.
		return nil
	case TabWatch:
		return watchFilters(b, st)
	case TabToolkit:
		return toolkitFilters(b, st)
	}
	fs := storyFilters(tab)
	if briefing.UsesLoadouts(b.Tags) {
		for i := range fs {
			if fs[i].ID == "builds" {
				fs[i].Label = "Loadouts" // shooters say loadouts; RPGs and MMOs say builds
			}
		}
	}
	if UsesTierSets(b) {
		// MMOs: "tier" means raid sets (founder, 2026-12-11).
		for i := range fs {
			if fs[i].ID == "tiers" {
				fs[i].Label = "Tier Sets"
				fs[i].keep = func(s briefing.Story) bool { return reTierSet.MatchString(s.Title) || reTier.MatchString(s.Title) }
			}
		}
	}
	if len(fs) == 0 {
		return nil
	}
	idx := tabStories(b, GroupStories(b), tab)
	for _, f := range fs {
		if f.ID == "tiers" && UsesTierSets(b) && hasTierSetLinks(b) {
			all = append(all, f) // the tier set pages are worth a chip on their own
			continue
		}
		for _, i := range idx {
			if s, ok := b.StoryAt(i); ok && f.keep(s) {
				all = append(all, f)
				break
			}
		}
	}
	tierLinks := false
	for _, f := range all {
		tierLinks = tierLinks || (f.ID == "tiers" && UsesTierSets(b) && hasTierSetLinks(b))
	}
	if len(all) <= 2 && !tierLinks {
		return nil // one real filter is no choice at all
	}
	return all
}

// filterStories keeps the stories the chosen filter allows.
func filterStories(b briefing.Briefing, tab int, id string, idx []int) []int {
	if id == "" {
		return idx
	}
	for _, f := range storyFilters(tab) {
		if f.ID != id {
			continue
		}
		var out []int
		for _, i := range idx {
			if s, ok := b.StoryAt(i); ok && f.keep(s) {
				out = append(out, i)
			}
		}
		return out
	}
	return idx
}

// tabIntroOps: headline, subheading and the filter chips (wrapping).
func tabIntroOps(m Measurer, b briefing.Briefing, st UIState, tab int, w float64) ([]Op, float64, []Hit) {
	T := Theme
	in, ok := tabIntros[tab]
	if !ok {
		return nil, 0, nil
	}
	var ops []Op
	var hits []Hit
	hf := Font{Size: 20, Line: 26, Weight: 700}
	y := 2.0
	for _, ln := range Wrap(m, in.Headline, hf, w, 2) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: hf, Color: T.Text})
		y += lineH(hf)
	}
	for _, ln := range Wrap(m, in.Sub, FontSmall, w, 2) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 2, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 12
	fs := TabFilters(b, st)
	if len(fs) > 0 {
		cur := st.TabFilter
		cops, chits, ch := chipBar(m, fs, cur, w)
		for _, op := range cops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h := range chits {
			h.Y += y
			hits = append(hits, h)
		}
		y += ch + 12
	}
	return ops, y, hits
}

// chipBar draws filter chips (ActTabFilter, Index = position).
func chipBar(m Measurer, fs []TabFilter, cur string, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var ops []Op
	var hits []Hit
	x, y := 0.0, 0.0
	h := 28.0
	if len(fs) == 0 {
		return nil, nil, 0 // no chips: no empty row (Catch Up has none since v0.42)
	}
	for i, f := range fs {
		cw := m.Width(f.Label, FontSmallB) + 24
		if x > 0 && x+cw > w {
			x = 0
			y += h + 8
		}
		sel := f.ID == cur
		fill, col := T.CardBg, T.Text2
		if sel {
			fill, col = Mix(TokBrandAfkPurple, T.PanelBg, 0.32), T.Text
		}
		op := Op{Kind: OpRoundRect, X: x, Y: y, W: cw, H: h, Radius: h / 2, Fill: fill}
		if sel {
			op.Border, op.HasBorder = TokBrandAfkPurple, true
		}
		ops = append(ops, op, Op{Kind: OpText, X: x + 12, Y: y + (h-lineH(FontSmallB))/2, Text: f.Label, Font: FontSmallB, Color: col})
		hits = append(hits, Hit{X: x, Y: y, W: cw, H: h, Action: ActTabFilter, Index: i, Key: true, Tip: "Show " + f.Label})
		x += cw + 8
	}
	return ops, hits, y + h
}

// TabHasSearch: the current view has its own search box (Toolkit, Watch ›
// My Favorites), so typed text goes to UIState.Query.
func TabHasSearch(b briefing.Briefing, st UIState) bool {
	if st.Page != "" {
		return false
	}
	switch validTab(b, st.Tab) {
	case TabToolkit:
		return true
	case TabWatch:
		return st.TabFilter == "fav"
	}
	return false
}

// contentSearch: a search field inside a tab (ActTabSearch focuses it).
func contentSearch(m Measurer, st UIState, w float64, placeholder string) ([]Op, float64, []Hit) {
	T := Theme
	bh := 40.0
	border := T.Divider
	if st.SearchFocus {
		border = TokBrandAfkPurple
	}
	ops := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: bh, Radius: 10, Fill: T.CardBg, Border: border, HasBorder: true}}
	ops = append(ops, searchIcon(20, bh/2, T.Text2)...)
	f := Font{Size: 14, Line: 20, Weight: 400}
	tx := 40.0
	if st.Query == "" {
		ops = append(ops, Op{Kind: OpText, X: tx, Y: (bh - lineH(f)) / 2, Text: line1(m, placeholder, f, w-56), Font: f, Color: T.Text3})
	} else {
		q := line1(m, st.Query, f, w-56)
		if st.SelectAll && st.SearchFocus {
			ops = append(ops, Op{Kind: OpRoundRect, X: tx - 2, Y: (bh-lineH(f))/2 - 1, W: m.Width(q, f) + 4, H: lineH(f) + 2, Radius: 3, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.45)})
		}
		ops = append(ops, Op{Kind: OpText, X: tx, Y: (bh - lineH(f)) / 2, Text: q, Font: f, Color: T.Text})
		tx += m.Width(q, f) + 1
	}
	if st.SearchFocus {
		ops = append(ops, Op{Kind: OpRoundRect, X: tx + 1, Y: 11, W: 1.5, H: bh - 22, Fill: TokBrandAfkPurple})
	}
	return ops, bh, []Hit{{X: 0, Y: 0, W: w, H: bh, Action: ActTabSearch, Key: true, Tip: placeholder}}
}

// isOfficialVideo: a video from the developer's own channel.
func isOfficialVideo(s briefing.Story) bool {
	return (s.Kind == "video" || s.Category == sources.CatVideo) && (s.Official || s.Role == "official")
}

// IsCatchUp: the current view is the Catch Up tab (its filters set the
// depth, which is remembered).
func IsCatchUp(b briefing.Briefing, st UIState) bool {
	return st.Page == "" && st.Reader == 0 && validTab(b, st.Tab) == 0
}

// UsesTierSets: MMOs, where "tier" means raid gear sets.
func UsesTierSets(b briefing.Briefing) bool {
	for _, t := range b.Tags {
		if strings.EqualFold(t, "mmo") || strings.EqualFold(t, "mmorpg") {
			return true
		}
	}
	return false
}

// filterKeepsTitle: whether the selected filter on a tab keeps a story or
// video with this title (videos have no category, so the title decides).
func filterKeepsTitle(b briefing.Briefing, tab int, filter, title string) bool {
	for _, f := range TabFilters(b, UIState{Tab: tab}) {
		if f.ID == filter && f.keep != nil {
			return f.keep(briefing.Story{Item: sources.Item{Title: title}})
		}
	}
	return true
}

// tierSetLinks: a "See every tier set" block from the game's toolkit
// resources tagged for tier sets (verified pages, e.g. Wowhead's Forever
// item sets and Icy Veins' Tier 1 sets).
func tierSetLinks(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	if !UsesTierSets(b) {
		return nil, 0, nil
	}
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	n := 0
	for i, r := range b.Resources {
		tier := false
		for _, it := range r.Intents {
			tier = tier || it == "tier sets"
		}
		if !tier {
			continue
		}
		if n == 0 {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: 0, Text: "See every tier set", Font: FontSmallB, Color: T.Text2})
			y += lineH(FontSmallB) + 8
		}
		lbl := r.Name + " ↗"
		lw := m.Width(lbl, FontSmallB) + 24
		x := 0.0
		if n%2 == 1 && w > 2*lw+10 {
			x = w / 2
		}
		if x == 0 && n > 0 {
			y += 38
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: math.Min(lw, w), H: 30, Radius: 15, Fill: T.CardBg, Border: T.PanelBorder, HasBorder: true},
			Op{Kind: OpText, X: x + 12, Y: y + (30-lineH(FontSmallB))/2, Text: line1(m, lbl, FontSmallB, w-24), Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: x, Y: y, W: math.Min(lw, w), H: 30, Action: ActResOpen, Index: i, Key: true, Tip: r.Desc})
		n++
	}
	if n == 0 {
		return nil, 0, nil
	}
	return ops, y + 38, hits
}

func hasTierSetLinks(b briefing.Briefing) bool {
	for _, r := range b.Resources {
		for _, it := range r.Intents {
			if it == "tier sets" {
				return true
			}
		}
	}
	return false
}
