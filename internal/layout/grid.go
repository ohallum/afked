package layout

import (
	"afked/internal/arcade"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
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
	ID, Title, Tab string // "%s" is replaced by the game's short name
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
	{"meta", "What's Dominating Right Now", "%s Meta", sec(intel.Meta),
		func(ss []briefing.Story) string { return count(len(ss), "shift", "shifts") }},
	{"rewards", "Don't Miss Out", "Rewards", sec(intel.Events),
		func(ss []briefing.Story) string {
			for _, s := range ss {
				if !s.Ends.IsZero() {
					return "Ends soon"
				}
			}
			return count(len(ss), "opportunity", "opportunities")
		}},
	{"discoveries", "Community Discoveries", "Discoveries", sec(intel.Discoveries),
		func(ss []briefing.Story) string { return count(len(ss), "find", "finds") }},
	{"guides", "Get Ahead", "%s Guides", sec(intel.Guides),
		func([]briefing.Story) string { return "Play smarter" }},
	{"reddit", "Trending on Reddit", "Reddit", sec(intel.Community),
		func([]briefing.Story) string { return "Trending" }},
	{"media", "Worth Watching", "Media", sec(intel.Media),
		func(ss []briefing.Story) string { return "This week" }},
	{"culture", "Gaming Culture", "Culture", sec(intel.Viral),
		func(ss []briefing.Story) string { return count(len(ss), "pick", "picks") }},
	{"updates", "What Actually Changed", "Patches", sec(intel.Updates),
		func(ss []briefing.Story) string {
			major := 0
			for _, s := range ss {
				if s.Category == sources.CatPatch {
					major++
				}
			}
			if major > 0 {
				return count(major, "patch", "patches")
			}
			return count(len(ss), "change", "changes")
		}},
	{"dev", "Developer Watch", "Dev", sec(intel.Dev),
		func(ss []briefing.Story) string { return count(len(ss), "post", "posts") }},
	{"coming", "Coming Soon", "Coming Soon", sec(intel.ComingSoon),
		func([]briefing.Story) string { return "Upcoming" }},
	{"health", "Game Health", "Health", sec(intel.Health),
		func(ss []briefing.Story) string { return count(len(ss), "issue", "issues") }},
}

// factMark is the bullet for a fact: ▲ buff, ▼ nerf, ✓ fix, • other.
func factMark(kind string) (string, Color) {
	T := Theme
	switch kind {
	case "summary":
		return "", T.Text // the summary carries its own ▲ / ▼
	case "buff":
		return "▲", T.Success
	case "nerf":
		return "▼", T.Danger
	case "fix":
		return "✓", T.Success
	case "deadline", "reward":
		return "◆", T.Warning
	case "visual":
		return "◇", T.Text2 // visual, never a gameplay buff
	case "performance":
		return "»", TokBrandAfkPurple
	case "qol", "content":
		return "+", T.AccentSoft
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
	tab := 0
	if !st.SkipTop {
		tab = validTab(b, st.Tab)
	}

	// ---- Header (§15) ------------------------------------------------
	y := pad - 4
	y = headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 14

	if !st.SkipTop {
		y = gameHeader(&L, b, st, m, width, pad, y-10, tab, now)
	}
	headerH := y

	// ---- Content ------------------------------------------------------
	cyy := 0.0
	if !st.SkipTop {
		cyy = 12
	}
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
	// Every tab opens with its headline, subheading and filters.
	if tab > 0 && tab != TabPartners {
		ops, h, hits := tabIntroOps(m, b, st, tab, inner)
		addOps(ops, pad, cyy)
		for _, h2 := range hits {
			addHit(h2, pad, cyy)
		}
		cyy += h
	}
	statusCard := func() {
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
	}
	// Nothing new, but dated history to show (a quiet game's archive or
	// the current state): the message, then the history in the grid
	// (founder, 2026-12-10: Oblivion Remastered showed nothing).
	history := false
	if b.NewsCount() == 0 && tab == 0 {
		for _, g := range excludeGroups(groups, st.Exclude) {
			history = history || len(g) > 0
		}
	}
	switch {
	case b.NewsCount() == 0 && tab == 0 && !history:
		if !st.SkipTop { // under Catch Up's top, the top already said it (v0.71 P0.3)
			statusCard()
		}
		if b.LatestPatch != nil {
			ops, h, hits := latestPatchCard(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
	case tab == 0:
		// Overview's lower half: everything the curated top didn't show.
		if history {
			statusCard()
		}
		groups := excludeGroups(groups, st.Exclude)
		if len(b.BeforeYouPlay) > 0 && !st.SkipTop {
			ops, h, hits := beforeYouPlayCard(m, b, st, inner)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
		if len(b.TryToday) > 0 && !st.SkipTop { // under the Overview top, Your Next Move has these
			ops, h, hits := tryTodayCard(m, b, st, inner)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
		if b.Mode == briefing.ModeReturning && len(b.SincePatches) > 1 {
			ops, h := sinceYouLeftCard(m, b, inner, now)
			addOps(ops, pad, cyy)
			cyy += h + 12
		}
		// Reserved sponsor slot (hidden: no provider yet; ADR-0006 rules —
		// labelled, one per briefing, never in place of real content).
		if bn := b.Banner; bn != nil || st.PreviewAdSlot {
			bh := inner * 90 / 728 // IAB leaderboard ratio
			if bn != nil && st.img(bn.Image) {
				addOps([]Op{{Kind: OpImage, X: 0, Y: 0, W: inner, H: bh, Radius: 8, Text: bn.Image},
					{Kind: OpText, X: 8, Y: bh + 4, Text: "Sponsored · " + bn.Sponsor, Font: FontSmall, Color: T.Text2}}, pad, cyy)
				cyy += bh + lineH(FontSmall) + 14
			} else if st.PreviewAdSlot {
				t := "Reserved ad space " + fmt.Sprintf("(%.0f×%.0f, hidden until a sponsor is live)", inner, bh)
				addOps([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: bh, Radius: 8, Fill: T.PanelBg, Border: T.Text2, HasBorder: true},
					{Kind: OpText, X: (inner - m.Width(t, FontSmall)) / 2, Y: bh/2 - 9, Text: t, Font: FontSmall, Color: T.Text2}}, pad, cyy)
				cyy += bh + 12
			}
		}
		colW := (inner - 12) / 2
		var cells []int
		mi := secIndex("media")
		for si, g := range groups {
			if si == mi && st.SkipVideos {
				continue // Worth Watching is already on screen above
			}
			if len(g) > 0 || (si == mi && (len(b.TopVideos) > 0 || b.YouTubeTrending != "")) {
				cells = append(cells, si)
			}
		}
		// Masonry (founder: less empty space): each section card keeps its
		// natural height and goes into the shorter of two columns, in
		// section order. No row stretching, no half-empty cards.
		colY := [2]float64{cyy, cyy}
		for _, si := range cells {
			img := sectionImage(b, groups[si], st)
			if si == mi && len(b.TopVideos) > 0 && st.img(b.TopVideos[0].Image) {
				img = b.TopVideos[0].Image
			}
			lines := 4
			if img != "" {
				lines = 3
			}
			var ops []Op
			var h float64
			hover := st.Hover.Action == ActTab && st.Hover.Index == si+1
			if si == mi {
				ops, h = videoSectionCard(m, b, label(Sections[si].Title, b), colW, hover, img, lines)
			} else {
				ops, h = sectionCard(m, b, Sections[si], groups[si], colW, hover, now, img, lines)
			}
			k := 0
			if colY[1] < colY[0] {
				k = 1
			}
			x := pad + float64(k)*(colW+12)
			addOps(ops, x, colY[k])
			addHit(Hit{X: 0, Y: 0, W: colW, H: h, Action: ActTab, Index: si + 1}, x, colY[k])
			colY[k] += h + 12
		}
		cyy = math.Max(colY[0], colY[1])
		if b.LatestPatch != nil {
			ops, h, hits := latestPatchCard(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
		// Game Discovery = the games you play (founder, 2026-12-10): tap
		// one to open its briefing.
		if ops, h, hits := yourGamesCard(m, b, inner, st); h > 0 {
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 12
		}
	case tab == TabWatch:
		ops, h, hits := watchTab(m, b, st, inner, now)
		addOps(ops, pad, cyy)
		for _, h2 := range hits {
			addHit(h2, pad, cyy)
		}
		cyy += h
	case tab == TabSideQuests:
		// The game's Side Quests, inside its briefing (The Tavern).
		as := st.Arcade
		if as == nil {
			as = &ArcadeState{}
		}
		if as.Rec == nil {
			as.Rec = arcade.NewRecords()
		}
		th := arcade.ThemeFor(b.GameKey)
		as.Theme = th.ID
		ops, hits, h := tavernLanding(m, as, st, 0, inner, now, b.GameKey, true)
		setArcAccent(arcade.Universal)
		addOps(ops, pad, cyy)
		for _, h2 := range hits {
			addHit(h2, pad, cyy)
		}
		cyy += h
	case tab == TabToolkit:
		ops, h, hits := toolkitTab(m, b, st, inner, now)
		addOps(ops, pad, cyy)
		for _, h2 := range hits {
			addHit(h2, pad, cyy)
		}
		cyy += h
	case tab == TabCreators:
		ops, hits, h := creatorsPage(b, st, m, inner, now)
		addOps(ops, pad, cyy)
		for _, h2 := range hits {
			addHit(h2, pad, cyy)
		}
		cyy += h
	case tab >= TabTopic && tab < TabTopic+16:
		if d, ok := destFor(b, tab); ok {
			ops, hits, h := topicPage(b, d, st, m, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h
		}
	case tab == TabPartners:
		ops, hits, h := partnerPage(b, st, m, inner)
		addOps(ops, pad, cyy)
		for _, h2 := range hits {
			addHit(h2, pad, cyy)
		}
		cyy += h
	case tab == TabMore:
		// The remaining sections, stacked with their headings.
		for _, sid := range moreSections {
			si := secIndex(sid)
			if len(groups[si]) == 0 {
				continue
			}
			addOps([]Op{{Kind: OpText, X: 2, Y: 2, Text: label(Sections[si].Title, b), Font: FontTitle, Color: T.Text}}, pad, cyy)
			cyy += lineH(FontTitle) + 10
			for _, idx := range groups[si] {
				ops, h, hits := card(m, b.Stories[idx], idx, st, inner, now)
				addOps(ops, pad, cyy)
				for _, h2 := range hits {
					addHit(h2, pad, cyy)
				}
				cyy += h + 10
			}
			cyy += 6
		}
	case tab == TabLoadouts:
		// Actionable builds pulled from sources (weapon/class + attachments).
		for _, idx := range loadoutStories(b) {
			s, _ := b.StoryAt(idx)
			ops, h, hits := card(m, s, idx, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 10
		}
	default:
		// A section tab: the full stories, one column.
		secTab := tab - 1
		if tab == TabEvents {
			secTab = secIndex("rewards")
		}
		tabIdx := pageStories(b, groups, tab, st.TabFilter)
		filtered := st.TabFilter != ""
		if tab == TabEvents {
			if sig := TabSignals(b, now)[TabEvents]; sig.Kind == SigUrgent {
				ops, h, hits := urgentBanner(m, b.Stories[sig.Story], sig.Story, st, inner, now)
				addOps(ops, pad, cyy)
				for _, h2 := range hits {
					addHit(h2, pad, cyy)
				}
				cyy += h + 12
			}
		}
		if Sections[secTab].ID == "updates" && b.LatestPatch != nil && (!filtered || st.TabFilter == "patch") {
			ops, h, hits := latestPatchCard(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 10
		}
		id := Sections[secTab].ID
		if id == "meta" && tab != TabEvents && (!filtered || st.TabFilter == "builds") {
			if ops, h, hits := classBuildsSection(m, b, st, inner, now); h > 0 {
				addOps(ops, pad, cyy)
				for _, h2 := range hits {
					addHit(h2, pad, cyy)
				}
				cyy += h
			}
			ops, h, hits := metaHeader(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h
		}
		if id == "reddit" && !filtered && len(b.RedditLinks)+len(b.Communities) > 0 {
			// The places to join live at the bottom of Toolkit; here, what
			// people are talking about, with a pointer there.
			lk := "Discord servers & subreddits for " + briefing.ShortName(b.GameName) + " are in Toolkit ›"
			if len(tabIdx) == 0 {
				lk = "Nothing new being discussed. Join the community: Discord servers & subreddits are in Toolkit ›"
			}
			lines := Wrap(m, lk, FontSmallB, inner-28, 2)
			h := float64(len(lines))*lineH(FontSmallB) + 18
			addOps([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: 8, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, pad, cyy)
			for k, ln := range lines {
				addOps([]Op{{Kind: OpText, X: 14, Y: 9 + float64(k)*lineH(FontSmallB), Text: ln, Font: FontSmallB, Color: T.AccentSoft}}, pad, cyy)
			}
			addHit(Hit{X: 0, Y: 0, W: inner, H: h, Action: ActTab, Index: TabToolkit, Key: true, Tip: "Open Toolkit"}, pad, cyy)
			cyy += h + 12
			if len(tabIdx) == 0 {
				break
			}
		}
		if id == "media" {
			ops, h, hits := videoTab(m, b, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 10
			break
		}
		// Creator videos on the topic: builds/loadouts for Meta, how-tos for Guides.
		vbase := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
		var vids []int
		for k, v := range b.TopVideos {
			// The video block follows the selected filter too (founder,
			// 2026-12-11: the same videos showed under "Tier Lists").
			if id == "meta" && filtered && !filterKeepsTitle(b, tab, st.TabFilter, v.Title) {
				continue
			}
			if !curatedVideo(v, now) {
				continue // the same rules as Watch (founder, 2026-12-16)
			}
			if (id == "meta" && intel.IsMetaVideo(v.Title)) || (id == "guides" && intel.IsGuideTitle(v.Title)) {
				vids = append(vids, k)
			}
		}
		drawVids := func(hd string) {
			if len(vids) == 0 {
				return
			}
			addOps([]Op{{Kind: OpText, X: 2, Y: 2, Text: hd, Font: FontSmallB, Color: T.Text2}}, pad, cyy)
			cyy += lineH(FontSmallB) + 10
			for _, k := range vids {
				v := b.TopVideos[k]
				x := 0.0
				var row []Op
				if st.img(v.Image) {
					row = append(row, Op{Kind: OpImage, X: 0, Y: 0, W: 112, H: 63, Radius: 6, Text: v.Image})
					row = append(row, playBadge(56, 31)...)
					x = 124
				}
				for _, ln := range Wrap(m, v.Title, FontBody, inner-x-8, 1) {
					row = append(row, Op{Kind: OpText, X: x, Y: 8, Text: ln, Font: FontBody, Color: T.Text})
				}
				row = append(row, Op{Kind: OpText, X: x, Y: 8 + lineH(FontBody), Text: v.Source + " · " + views(v.Views) + " · " + briefing.Ago(v.Published, now), Font: FontSmall, Color: T.Text2})
				addOps(row, pad, cyy)
				addHit(Hit{X: 0, Y: 0, W: inner, H: 64, Action: ActOpen, Index: vbase + k}, pad, cyy)
				cyy += 64 + 8
			}
			cyy += 8
		}
		// Tier sets (MMOs): a way to see every set, wherever the stories are
		// thin (founder, 2026-12-11: "there should be a place to see all
		// the tier sets, theyre on wowhead").
		if id == "meta" && (!filtered || st.TabFilter == "tiers") {
			if ops, h, hits := tierSetLinks(m, b, st, inner); h > 0 {
				addOps(ops, pad, cyy)
				for _, h2 := range hits {
					addHit(h2, pad, cyy)
				}
				cyy += h + 10
			}
		}
		// Meta with no published builds: the creators' current meta loadout
		// videos lead (the most useful meta there is), before older articles.
		// Founder (2026-12-11): "META should also show a few ranking videos…
		// meta builds for all games, loadouts for COD". Every game's Meta
		// leads with up to 4 creator videos: tier lists and rankings first,
		// then the most-watched build/loadout videos.
		vidsFirst := id == "meta" && len(vids) > 0
		if vidsFirst {
			sort.SliceStable(vids, func(i, j int) bool {
				ri, rj := intel.IsRankingVideo(b.TopVideos[vids[i]].Title), intel.IsRankingVideo(b.TopVideos[vids[j]].Title)
				if ri != rj {
					return ri
				}
				return b.TopVideos[vids[i]].Views > b.TopVideos[vids[j]].Views
			})
			if len(vids) > 4 {
				vids = vids[:4]
			}
			drawVids("Top meta " + b.BuildWord() + " videos right now")
		}
		// Meta and Guides: always a way in, even when sources are thin.
		if u, lbl := map[string]string{"meta": b.YouTubeMeta, "guides": b.YouTubeGuides}[id], map[string]string{"meta": "▶  Best " + briefing.ShortName(b.GameName) + " builds & meta on YouTube →", "guides": "▶  " + briefing.ShortName(b.GameName) + " guides on YouTube →"}[id]; u != "" {
			lines := Wrap(m, lbl, FontSmallB, inner-28, 2)
			h := float64(len(lines))*lineH(FontSmallB) + 18
			addOps([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: 8, Fill: Mix(actionPurple, T.CardBg, 0.22), Border: actionPurple, HasBorder: true}}, pad, cyy)
			for k, ln := range lines {
				addOps([]Op{{Kind: OpText, X: 14, Y: 9 + float64(k)*lineH(FontSmallB), Text: ln, Font: FontSmallB, Color: T.Text}}, pad, cyy)
			}
			addHit(Hit{X: 0, Y: 0, W: inner, H: h, Action: ActOpen, Index: -3, URL: u}, pad, cyy)
			cyy += h + 12
		}
		// Meta (which holds Guides since the navigation handoff): guide
		// videos too, with a way into Watch › Guides (founder, 2026-12-10:
		// "on meta tab… if there are guide videos, maybe a link there").
		if id == "meta" && tab != TabEvents && (!filtered || st.TabFilter == "strategy") {
			if ops, h, hits := guideVideosBlock(m, b, st, inner, now); h > 0 {
				addOps(ops, pad, cyy)
				for _, h2 := range hits {
					addHit(h2, pad, cyy)
				}
				cyy += h + 10
			}
		}
		for _, idx := range tabIdx {
			ops, h, hits := card(m, b.Stories[idx], idx, st, inner, now)
			addOps(ops, pad, cyy)
			for _, h2 := range hits {
				addHit(h2, pad, cyy)
			}
			cyy += h + 10
		}
		// Meta / Guides: still-current material the player has seen before.
		var lib []briefing.Story
		base := len(b.Stories)
		switch id {
		case "meta":
			lib = b.Library[intel.Meta]
		case "guides":
			lib = b.Library[intel.Guides]
			base += len(b.Library[intel.Meta])
		}
		// A story already on this tab isn't listed again under "Still
		// current" (tester audit 2026-12-12: the Paladin tuning story twice).
		onTab := map[string]bool{}
		for _, i := range tabIdx {
			if i >= 0 && i < len(b.Stories) {
				onTab[b.Stories[i].URL], onTab[strings.ToLower(b.Stories[i].Title)] = true, true
			}
		}
		libShown := 0
		for _, x := range lib {
			if !onTab[x.URL] && !onTab[strings.ToLower(x.Title)] {
				libShown++
			}
		}
		if libShown == 0 {
			lib = nil
		}
		if len(lib) > 0 {
			hd := "Still current"
			if len(tabIdx) == 0 {
				hd = "Current " + label(Sections[secTab].Tab, b) + " (nothing new since your last session)"
			}
			if lib[0].Older {
				hd = "Most recent available: nothing newer was published"
				if b.LatestPatch != nil && lib[0].Published.Before(b.LatestPatch.Published) {
					hd += ". These predate " + firstNonEmptyL(b.Version, "the latest patch") + ", so check what changed"
				}
			}
			addOps([]Op{{Kind: OpText, X: 2, Y: 2, Text: hd, Font: FontSmallB, Color: T.Text2}}, pad, cyy)
			cyy += lineH(FontSmallB) + 10
			for k, s := range lib {
				if onTab[s.URL] || onTab[strings.ToLower(s.Title)] {
					continue
				}
				ops, h, hits := card(m, s, base+k, st, inner, now)
				addOps(ops, pad, cyy)
				for _, h2 := range hits {
					addHit(h2, pad, cyy)
				}
				cyy += h + 10
			}
		}
		if !vidsFirst {
			drawVids(map[string]string{"meta": "Meta videos", "guides": "Guide videos"}[id])
		}
		// An empty events page that its menu names (Diablo IV's "Season &
		// Events", WoW Forever's "Events & Resets") shows the game's own
		// season and holiday posts (QA v0.93.7 B117: Season 16 live, page
		// empty). A page that can be filled is filled (founder, 2026-12-16).
		filledEvents := false
		if tab == TabEvents && len(tabIdx) == 0 && len(lib) == 0 {
			if d, ok := destFor(b, TabEvents); ok {
				reset := reResetLabel.MatchString(d.Label)
				if !reset {
					d.Subs = append(d.Subs, "season", "holiday", "festival", "event", "reset", "winter veil", "winterfest")
				}
				k := 0
				// A reset page draws every current reset story (holidays,
				// vault, affixes), not only its subtopics' (QA v0.94.3:
				// WoW's Weekly Reset sat empty beside a live Winter Veil).
				cands, anns := destStories(b, d), destAnnounced(b, d)
				if reset {
					cands, anns = resetCandidates(b)
				}
				for _, i := range cands {
					if k == 6 {
						break
					}
					if (reset && !resetStory(b.Stories[i].Title)) || briefing.IsPatchPost(&b.Stories[i]) {
						continue // events, not patch notes (QA v0.93.9: CoD's Events)
					}
					k++
					ops, h, hits := card(m, b.Stories[i], i, st, inner, now)
					addOps(ops, pad, cyy)
					for _, h2 := range hits {
						addHit(h2, pad, cyy)
					}
					cyy += h + 10
					filledEvents = true
				}
				// The developer's own season and event posts from before
				// the time away still say what's live (QA v0.93.8: Diablo
				// IV's "Season 16 Now Live" was among them, page empty).
				for _, a := range anns {
					if k == 6 {
						break
					}
					if (reset && !resetStory(a.Title)) || briefing.IsPatchPost(&a) {
						continue
					}
					k++
					ops, h, hits := card(m, a, -1, st, inner, now)
					addOps(ops, pad, cyy)
					addHit(Hit{X: 0, Y: 0, W: inner, H: h, Action: ActOpen, Index: -3, URL: a.URL}, pad, cyy)
					_ = hits
					cyy += h + 10
					filledEvents = true
				}
			}
		}
		noMeta := false
		if id == "meta" && len(tabIdx) == 0 && len(lib) == 0 && len(vids) == 0 && b.ClassBuilds == nil {
			mb := briefing.MetaFor(b)
			noMeta = len(mb.Picks) == 0 && len(mb.Rising) == 0 && len(mb.Falling) == 0
		}
		// A meta page with no tier lists or picks still has the meta's
		// moves: the balance changes the developer published (Marvel
		// Rivals' "Balance Post", Apex's legend changes). A page that can
		// be filled is filled (founder, 2026-12-16; QA B37).
		if noMeta {
			var bal []int
			for i, s := range b.Stories {
				if intel.TypeOf(s.Item) == intel.TypeBalance && briefing.HasChanges(s) && len(bal) < 6 {
					bal = append(bal, i)
				}
			}
			if len(bal) > 0 {
				noMeta = false
				addOps([]Op{{Kind: OpText, X: 2, Y: 2, Text: "Latest balance changes", Font: FontSmallB, Color: T.Text2}}, pad, cyy)
				cyy += lineH(FontSmallB) + 10
				for _, i := range bal {
					ops, h, hits := card(m, b.Stories[i], i, st, inner, now)
					addOps(ops, pad, cyy)
					for _, h2 := range hits {
						addHit(h2, pad, cyy)
					}
					cyy += h + 10
				}
			}
		}
		if noMeta || (!filledEvents && len(tabIdx) == 0 && len(lib) == 0 && len(vids) == 0 && id != "meta" && id != "guides" && !(id == "updates" && b.LatestPatch != nil)) {
			msg := "Nothing here in the last 30 days. AFKed checks this game's sources every launch."
			if noMeta {
				// Audit 2026-12-14 P1-4: an honest empty Meta, never an
				// off-topic story to fill it.
				msg = "No meta content for " + briefing.ShortName(b.GameName) + " yet: no builds, tier lists or balance changes from its sources in the last 30 days. The YouTube link above searches creators' latest."
				if b.YouTubeMeta == "" {
					msg = "No meta content for " + briefing.ShortName(b.GameName) + " yet: no builds, tier lists or balance changes from its sources in the last 30 days."
				}
			}
			lines := Wrap(m, msg, FontBody, inner-32, 3)
			h := float64(len(lines))*lineH(FontBody) + 32
			addOps([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: inner, H: h, Radius: T.CardRadius, Fill: T.CardBg}}, pad, cyy)
			for k, ln := range lines {
				addOps([]Op{{Kind: OpText, X: 16, Y: 16 + float64(k)*lineH(FontBody), Text: ln, Font: FontBody, Color: T.Text2}}, pad, cyy)
			}
			cyy += h + 10
		}
		// No Game Discovery inside What's New (content audit 2026-12-14
		// §6: it isn't news and broke the scroll; Discover is its own page).
	}
	L.ContentH = cyy + 4

	// ---- Footer + fit -------------------------------------------------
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
		Op{Kind: OpText, X: ip + 12, Y: y, Text: label(sec.Title, b), Font: FontTitle, Color: T.Text},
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
		for k, ln := range Wrap(m, line, FontBody, w-2*ip-dot-14, factLines(line)) {
			if k == 0 {
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: mark, Font: FontBody, Color: mc})
			}
			ops = append(ops, Op{Kind: OpText, X: ip + dot, Y: y, Text: ln, Font: FontBody, Color: T.Text})
			y += lineH(FontBody)
		}
		if s.Kind == "community" && s.Engagement > 0 {
			ops = append(ops, Op{Kind: OpText, X: ip + dot, Y: y, Text: redditStats(s, " · "), Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		} else if src := attributionShort(s); src != "" {
			ops = append(ops, Op{Kind: OpText, X: ip + dot, Y: y, Text: src, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 6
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
	if b.LatestPatchNew && !b.IsViewed(*b.LatestPatch) {
		nw := m.Width("NEW", FontBadge) + 12
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ip + lw + 8, Y: y, W: nw, H: 20, Radius: 4, Fill: Mix(T.Success, bg, 0.2)},
			Op{Kind: OpText, X: ip + lw + 14, Y: y + 2, Text: "NEW", Font: FontBadge, Color: T.Success},
		)
	} else if p.Changed {
		uw := m.Width("UPDATED", FontBadge) + 12
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ip + lw + 8, Y: y, W: uw, H: 20, Radius: 4, Fill: Mix(TokBrandAfkPurple, bg, 0.25)},
			Op{Kind: OpText, X: ip + lw + 14, Y: y + 2, Text: "UPDATED", Font: FontBadge, Color: T.AccentSoft},
		)
	}
	when := patchWhen(p, now)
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
	mark := m.Width("▲  ", FontBody)
	// TL;DR of the big changes, always first (founder).
	if tl := briefing.PatchTLDR(p); len(tl) > 0 {
		tw2 := tw
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "TL;DR", Font: FontSmallB, Color: T.AccentSoft})
		y += lineH(FontSmallB) + 2
		for k, line := range tl {
			f := FontBody
			col := T.Text
			if k == 0 {
				f, col = Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}, T.Text
			}
			for j, ln := range Wrap(m, line, f, tw2-14, factLines(line)) {
				if j == 0 && k > 0 {
					ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "•", Font: f, Color: T.AccentSoft})
				}
				ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y, Text: ln, Font: f, Color: col})
				y += lineH(f)
			}
		}
		y += 10
		ops = append(ops, Op{Kind: OpLine, X: ip, Y: y, W: tw2, H: 1, Fill: T.Divider})
		y += 12
	}
	// Balance at a glance: counts, then the biggest changes with their size.
	// Nothing repeats (upgrade §14): counts and the top 3 are in the TL;DR,
	// so this shows only the further sized changes.
	tldr := briefing.PatchTLDR(p)
	for _, l := range tldr {
		saySentences(st, l) // the TL;DR has said these (R6: the summary below won't again)
	}
	shown := map[string]bool{}
	if sum := intel.Summarize(p.Facts); sum.Buffs+sum.Nerfs+sum.Fixes > 0 {
		if len(tldr) > 0 {
			for k, c := range sum.Biggest {
				if k < 3 {
					shown[c.Text] = true
				}
			}
			if len(sum.Biggest) > 3 {
				sum.Biggest = sum.Biggest[3:]
			} else {
				sum.Biggest = nil
			}
		}
		cx := ip
		chip := func(mk string, n int, one, many string, col Color) {
			if n == 0 {
				return
			}
			txt := mk + " " + count(n, one, many)
			cw := m.Width(txt, FontSmallB) + 18
			ops = append(ops,
				Op{Kind: OpRoundRect, X: cx, Y: y, W: cw, H: 24, Radius: 12, Fill: Mix(col, bg, 0.16)},
				Op{Kind: OpText, X: cx + 9, Y: y + 3, Text: txt, Font: FontSmallB, Color: col})
			cx += cw + 8
		}
		if len(tldr) == 0 {
			chip("▲", sum.Buffs, "buff", "buffs", T.Success)
			chip("▼", sum.Nerfs, "nerf", "nerfs", T.Danger)
			chip("✓", sum.Fixes, "fix", "fixes", T.Success)
			y += 34
		}
		if len(sum.Biggest) > 0 {
			hd := "Biggest changes"
			if len(tldr) > 0 {
				hd = "More balance changes"
			}
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: hd, Font: FontSmallB, Color: T.Text2})
			y += lineH(FontSmallB) + 4
			for _, c := range sum.Biggest {
				shown[c.Text] = true
				mk, mc := factMark(c.Kind)
				subj := c.Subject
				if subj == "" {
					subj = c.Text
				}
				pct := c.PctLabel()
				vals := c.Values()
				pw := m.Width(pct, FontSmallB) + 16
				right := pw
				if vals != "" {
					right += m.Width(vals, FontSmall) + 12
				}
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: mk, Font: FontBody, Color: mc})
				for _, ln := range Wrap(m, subj, Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}, tw-mark-right-8, 1) {
					ops = append(ops, Op{Kind: OpText, X: ip + mark, Y: y, Text: ln, Font: Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}, Color: T.Text})
				}
				rx := ip + tw - pw
				ops = append(ops,
					Op{Kind: OpRoundRect, X: rx, Y: y, W: pw, H: 22, Radius: 11, Fill: Mix(mc, bg, 0.2)},
					Op{Kind: OpText, X: rx + 8, Y: y + 2, Text: pct, Font: FontSmallB, Color: mc})
				if vals != "" {
					ops = append(ops, Op{Kind: OpText, X: rx - 12 - m.Width(vals, FontSmall), Y: y + 3, Text: vals, Font: FontSmall, Color: T.Text2})
				}
				y += lineH(FontBody) + 6
			}
		}
		// What it means (§18): who it affects, what to try, meta impact.
		var subjects []string
		seenSub := map[string]bool{}
		var tryLine string
		for _, f := range p.Facts {
			if f.Kind != "buff" && f.Kind != "nerf" {
				continue
			}
			c := intel.Quantify(f)
			if c.Subject != "" && briefing.GoodSubject(c.Subject) && !seenSub[c.Subject] && len(subjects) < 5 {
				seenSub[c.Subject] = true
				subjects = append(subjects, c.Subject)
			}
		}
		for _, c := range sum.Biggest {
			if c.Kind == "buff" && c.Subject != "" && briefing.GoodSubject(c.Subject) {
				tryLine = "the buffed " + c.Subject + " (" + c.PctLabel() + ")"
				break
			}
		}
		var means [][2]string
		if len(subjects) > 0 {
			means = append(means, [2]string{"Affects", strings.Join(subjects, ", ")})
		}
		// The top mover by name, not "N balance changes: expect the meta to
		// shift" (content audit 2026-12-14 §7).
		if sum.Buffs+sum.Nerfs >= 3 {
			for _, c := range sum.Biggest {
				if (c.Kind == "buff" || c.Kind == "nerf") && c.Subject != "" && briefing.GoodSubject(c.Subject) && c.PctLabel() != "" {
					verb := "Biggest buff"
					if c.Kind == "nerf" {
						verb = "Biggest nerf"
					}
					means = append(means, [2]string{"Meta", verb + ": " + c.Subject + " (" + c.PctLabel() + ")"})
					break
				}
			}
		}
		if tryLine != "" {
			means = append(means, [2]string{"Worth trying", tryLine})
		}
		if len(means) > 0 {
			y += 6
			for _, r := range means {
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: r[0], Font: FontSmallB, Color: T.Text2})
				for k, ln := range Wrap(m, r[1], FontSmall, tw-100, 2) {
					ops = append(ops, Op{Kind: OpText, X: ip + 100, Y: y + float64(k)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text})
					if k > 0 {
						y += lineH(FontSmall)
					}
				}
				y += lineH(FontSmall) + 4
			}
		}
		y += 6
		ops = append(ops, Op{Kind: OpLine, X: ip, Y: y, W: tw, H: 1, Fill: T.Divider})
		y += 12
	}
	// Facts: beside the image while there is one, then two columns.
	// Consequential changes first; minor fixes stay secondary (§18).
	var facts []intel.Fact
	fixes := 0
	for _, f := range p.Facts {
		if f.Kind == "fix" {
			fixes++
			continue
		}
		if shown[f.Text] || inTLDR(f.Text, tldr) {
			continue // already in the TL;DR or the balance list (founder, 2026-12-13: "redundant double article")
		}
		if !sayOnce(st, f.Text) {
			continue // said already on this screen (R6)
		}
		facts = append(facts, f)
	}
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
			for j, ln := range Wrap(m, f.Text, FontBody, tw-mark, factLines(f.Text)) {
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
			for j, ln := range Wrap(m, f.Text, FontBody, colW-mark, factLines(f.Text)) {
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
	if fixes > 0 {
		y += 4
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "✓", Font: FontSmall, Color: T.Success},
			Op{Kind: OpText, X: ip + mark, Y: y, Text: count(fixes, "bug fix", "bug fixes") + " in the full notes", Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	if sum := saySentences(st, p.Summary); len(p.Facts) == 0 && sum != "" {
		for _, ln := range Wrap(m, sum, FontBody, tw, 3) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
	}
	y += 10
	open := "Read the full breakdown →"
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

// alwaysTab: tabs shown even when nothing new arrived (founder: Meta,
// Guides and Media are always there; they show current reference material).
var alwaysTab = map[string]bool{"meta": true, "guides": true, "media": true, "updates": true}

func label(f string, b briefing.Briefing) string {
	if strings.Contains(f, "%s") {
		return strings.ReplaceAll(f, "%s", briefing.ShortName(b.GameName))
	}
	return f
}

// secIndex returns the index of a section by ID.
func secIndex(id string) int {
	for i, s := range Sections {
		if s.ID == id {
			return i
		}
	}
	return -1
}

func views(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM views", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%.0fK views", float64(n)/1e3)
	}
	return fmt.Sprintf("%d views", n)
}

// videoSectionCard: Overview card for the Media tab (top videos).
func videoSectionCard(m Measurer, b briefing.Briefing, title string, w float64, hover bool, img string, maxLines int) ([]Op, float64) {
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
		ops = append(ops, playBadge(ip+(w-2*ip)/2, y+ih/2)...)
		y += ih + 12
	}
	badge := "This week"
	bw := m.Width(badge, FontBadge) + 14
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y + 4, W: 4, H: 14, Radius: 2, Fill: T.AccentSoft},
		Op{Kind: OpText, X: ip + 12, Y: y, Text: title, Font: FontTitle, Color: T.Text},
		Op{Kind: OpRoundRect, X: w - ip - bw, Y: y + 1, W: bw, H: 20, Radius: 10, Fill: Mix(T.AccentSoft, bg, 0.18)},
		Op{Kind: OpText, X: w - ip - bw + 7, Y: y + 3, Text: badge, Font: FontBadge, Color: T.AccentSoft},
	)
	y += lineH(FontTitle) + 6
	n := maxLines
	if n > 3 {
		n = 3 // "top 3"
	}
	for i, v := range b.TopVideos {
		if i == n {
			break
		}
		num := fmt.Sprintf("%d", i+1)
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: num, Font: FontSmallB, Color: T.AccentSoft})
		for _, ln := range Wrap(m, v.Title, FontBody, w-2*ip-18, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip + 18, Y: y, Text: ln, Font: FontBody, Color: T.Text})
		}
		y += lineH(FontBody)
		meta := v.Source + " · " + views(v.Views)
		ops = append(ops, Op{Kind: OpText, X: ip + 18, Y: y, Text: meta, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 4
	}
	if yb, h, _ := youtubeButton(m, b, ip, y+4, w-2*ip); h > 0 {
		ops = append(ops, yb...)
		y += h + 8
	}
	y += ip - 4
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bg, Border: T.Divider, HasBorder: true}}, ops...), y
}

// playBadge: a round play button centred on a video thumbnail.
func playBadge(cx, cy float64) []Op {
	r := 20.0
	return []Op{
		{Kind: OpRoundRect, X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r, Radius: r, Fill: 0x1B1528},
		{Kind: OpText, X: cx - 6, Y: cy - 12, Text: "▶", Font: Font{Size: 18, Line: 24, Weight: 700}, Color: 0xFFFFFF},
	}
}

// videoTab: the top 3 videos large, then the rest as compact rows.
func videoTab(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	base := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
	y := 0.0
	hd := "Top " + briefing.ShortName(b.GameName) + " videos this week"
	if len(b.TopVideos) > 0 && b.TopVideos[0].Older {
		hd = "Most recent " + briefing.ShortName(b.GameName) + " videos"
	}
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: hd, Font: FontTitle, Color: T.Text})
	note := "Most watched, from creators who cover the game"
	ops = append(ops, Op{Kind: OpText, X: w - m.Width(note, FontSmall), Y: y + 3, Text: note, Font: FontSmall, Color: T.Text2})
	y += lineH(FontTitle) + 10
	if yb, h, hb := youtubeButton(m, b, 0, y, w); h > 0 {
		ops = append(ops, yb...)
		hits = append(hits, hb...)
		y += h + 14
	}
	if len(b.TopVideos) == 0 {
		return ops, y, hits
	}
	n := len(b.TopVideos)
	if n > 3 {
		n = 3
	}
	gap := 12.0
	tw := (w - gap*float64(n-1)) / float64(n)
	if n < 3 {
		tw = (w - gap*2) / 3
	}
	maxH := 0.0
	for i := 0; i < n; i++ {
		v := b.TopVideos[i]
		x := float64(i) * (tw + gap)
		var tile []Op
		th := tw * 9 / 16
		ty := y
		if st.img(v.Image) {
			tile = append(tile, Op{Kind: OpImage, X: x, Y: ty, W: tw, H: th, Radius: 10, Text: v.Image})
		} else {
			tile = append(tile, Op{Kind: OpRoundRect, X: x, Y: ty, W: tw, H: th, Radius: 10, Fill: Mix(TokAccent, T.CardBg, 0.25)})
		}
		tile = append(tile, playBadge(x+tw/2, ty+th/2)...)
		rank := fmt.Sprintf("#%d", i+1)
		tile = append(tile, Op{Kind: OpRoundRect, X: x + 8, Y: ty + 8, W: m.Width(rank, FontSmallB) + 14, H: 22, Radius: 11, Fill: TokAccent},
			Op{Kind: OpText, X: x + 15, Y: ty + 10, Text: rank, Font: FontSmallB, Color: 0xFFFFFF})
		cy := ty + th + 8
		for _, ln := range Wrap(m, v.Title, FontSmallB, tw-4, 2) {
			tile = append(tile, Op{Kind: OpText, X: x + 2, Y: cy, Text: ln, Font: FontSmallB, Color: T.Text})
			cy += lineH(FontSmallB)
		}
		// The creator's name opens their channel (like the Blizzard launcher).
		chW := m.Width(v.Source, FontSmallB)
		if chW > tw-4 {
			chW = tw - 4
		}
		tile = append(tile, Op{Kind: OpText, X: x + 2, Y: cy + 2, Text: Wrap(m, v.Source, FontSmallB, tw-4, 1)[0], Font: FontSmallB, Color: T.AccentSoft})
		if v.ChannelURL != "" {
			hits = append(hits, Hit{X: x, Y: cy, W: chW + 6, H: lineH(FontSmallB) + 4, Action: ActOpen, Index: -3, URL: v.ChannelURL})
		}
		cy += lineH(FontSmallB) + 2
		meta := views(v.Views) + " · " + briefing.Ago(v.Published, now)
		for _, ln := range Wrap(m, meta, FontSmall, tw-4, 1) {
			tile = append(tile, Op{Kind: OpText, X: x + 2, Y: cy + 2, Text: ln, Font: FontSmall, Color: T.Text2})
		}
		cy += lineH(FontSmall) + 4
		if cy-y > maxH {
			maxH = cy - y
		}
		ops = append(ops, tile...)
		hits = append(hits, Hit{X: x, Y: y, W: tw, H: th, Action: ActOpen, Index: base + i})
	}
	y += maxH + 14
	if len(b.TopVideos) > 3 {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "More this week", Font: FontSmallB, Color: T.Text2})
		y += lineH(FontSmallB) + 8
		for i := 3; i < len(b.TopVideos); i++ {
			v := b.TopVideos[i]
			rowH := 64.0
			x := 0.0
			if st.img(v.Image) {
				ops = append(ops, Op{Kind: OpImage, X: 0, Y: y, W: 112, H: 63, Radius: 6, Text: v.Image})
				x = 124
			}
			for _, ln := range Wrap(m, v.Title, FontBody, w-x-8, 1) {
				ops = append(ops, Op{Kind: OpText, X: x, Y: y + 8, Text: ln, Font: FontBody, Color: T.Text})
			}
			ops = append(ops, Op{Kind: OpText, X: x, Y: y + 8 + lineH(FontBody), Text: v.Source + " · " + views(v.Views) + " · " + briefing.Ago(v.Published, now), Font: FontSmall, Color: T.Text2})
			hits = append(hits, Hit{X: 0, Y: y, W: w, H: rowH, Action: ActOpen, Index: base + i})
			y += rowH + 8
		}
	}
	return ops, y, hits
}

func attributionShort(s briefing.Story) string {
	if len(s.Sources) > 1 {
		return s.Sources[0] + " + " + count(len(s.Sources)-1, "more", "more")
	}
	return s.Source
}

func firstNonEmptyL(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// youtubeButton: "Trending <game> videos on YouTube →", always available
// (opens YouTube's own most-viewed-this-week results in the browser).
func youtubeButton(m Measurer, b briefing.Briefing, x, y, w float64) ([]Op, float64, []Hit) {
	if b.YouTubeTrending == "" {
		return nil, 0, nil
	}
	T := Theme
	lbl := "▶  Trending " + briefing.ShortName(b.GameName) + " videos on YouTube →"
	lines := Wrap(m, lbl, FontSmallB, w-28, 2)
	h := float64(len(lines))*lineH(FontSmallB) + 18
	ops := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 8, Fill: Mix(actionPurple, T.CardBg, 0.22), Border: actionPurple, HasBorder: true}}
	for k, ln := range lines {
		ops = append(ops, Op{Kind: OpText, X: x + 14, Y: y + 9 + float64(k)*lineH(FontSmallB), Text: ln, Font: FontSmallB, Color: T.Text})
	}
	return ops, h, []Hit{{X: x, Y: y, W: w, H: h, Action: ActOpen, Index: -3, URL: b.YouTubeTrending}}
}

// excludeGroups drops stories already shown above (no duplicate content).
func excludeGroups(groups [][]int, ex map[int]bool) [][]int {
	if len(ex) == 0 {
		return groups
	}
	out := make([][]int, len(groups))
	for i, g := range groups {
		for _, k := range g {
			if !ex[k] {
				out[i] = append(out[i], k)
			}
		}
	}
	return out
}

// redditHub: Reddit as a discovery destination (Founder Cost Mandate §9):
// game-specific links generated on the PC that open Reddit in the browser.
// No Reddit content is fetched or shown.
func redditHub(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: briefing.ShortName(b.GameName) + " community", Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 2
	note := "Opens Discord or Reddit in your browser. AFKed links to the community; it doesn't copy it."
	for _, ln := range Wrap(m, note, FontSmall, w-4, 3) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 12
	group := ""
	x := 0.0
	rank := 0
	rows := false // last group was the Discord list (rows already advanced y)
	for _, l := range append(append([]briefing.Link{}, b.Communities...), b.RedditLinks...) {
		if l.Group != group {
			if group != "" && !rows {
				y += 36 + 10
			} else if rows {
				y += 4
			}
			rows = l.Group == "Discord"
			group, x = l.Group, 0
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: strings.ToUpper(group), Font: FontBadge, Color: T.AccentSoft})
			y += 22
		}
		if l.Group == "Discord" {
			// Ranked list (founder: "top 5-10"): name, then members/Official.
			name, meta := l.Label, ""
			if i := strings.Index(l.Label, " · "); i > 0 {
				name, meta = l.Label[:i], strings.ReplaceAll(l.Label[i+3:], " · ", "  ·  ")
			}
			if x > 0 {
				x, y = 0, y+36+8
			}
			rank++
			const rh = 44.0
			ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: w, H: rh, Radius: 8, Fill: T.CardBg, Border: T.Divider, HasBorder: true},
				Op{Kind: OpText, X: 12, Y: y + (rh-lineH(FontSmallB))/2, Text: fmt.Sprint(rank), Font: FontSmallB, Color: T.Text2})
			tx := 34.0
			for _, ln := range Wrap(m, name, FontSmallB, w-tx-40, 1) {
				ty := y + 6
				if meta == "" {
					ty = y + (rh-lineH(FontSmallB))/2
				}
				ops = append(ops, Op{Kind: OpText, X: tx, Y: ty, Text: ln, Font: FontSmallB, Color: T.Text})
			}
			if meta != "" {
				ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 6 + lineH(FontSmallB), Text: meta, Font: FontSmall, Color: T.Text2})
			}
			ops = append(ops, Op{Kind: OpText, X: w - 26, Y: y + (rh-lineH(FontSmallB))/2, Text: "→", Font: FontSmallB, Color: T.AccentSoft})
			hits = append(hits, Hit{X: 0, Y: y, W: w, H: rh, Action: ActOpen, Index: -4, URL: l.URL, Tip: "Join on Discord"})
			y += rh + 6
			continue
		}
		lbl := l.Label + "  →"
		cw := m.Width(lbl, FontSmallB) + 26
		if x+cw > w {
			x, y = 0, y+36+8
		}
		fill := T.CardBg
		if st.Hover.Action == ActOpen && st.Hover.Index == -4 {
			fill = T.CardBg
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: cw, H: 36, Radius: 8, Fill: fill, Border: T.Divider, HasBorder: true},
			Op{Kind: OpText, X: x + 13, Y: y + (36-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: T.Text})
		hits = append(hits, Hit{X: x, Y: y, W: cw, H: 36, Action: ActOpen, Index: -4, URL: l.URL})
		x += cw + 8
	}
	if !rows {
		y += 36
	}
	return ops, y, hits
}

// patchSummaryCard leads the Overview when an official patch arrived since
// the player last played (founder, 2026-12-07: the briefing should open on
// what changed). Short form: badges, title, TL;DR or counts, and a link to
// the full breakdown; the complete card stays on the Updates tab.
func patchSummaryCard(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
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
		Op{Kind: OpText, X: ip + 6, Y: y + 2, Text: lbl, Font: FontBadge, Color: T.AccentSoft})
	if b.LatestPatchNew && !b.IsViewed(*p) { // read: no NEW (founder, 2026-12-14)
		nw := m.Width("NEW", FontBadge) + 12
		ops = append(ops,
			Op{Kind: OpRoundRect, X: ip + lw + 8, Y: y, W: nw, H: 20, Radius: 4, Fill: Mix(T.Success, bg, 0.2)},
			Op{Kind: OpText, X: ip + lw + 14, Y: y + 2, Text: "NEW", Font: FontBadge, Color: T.Success})
	}
	when := patchWhen(p, now)
	ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width(when, FontSmall), Y: y + 2, Text: when, Font: FontSmall, Color: T.Text2})
	y += 30
	tw := w - 2*ip
	big := Font{Size: 18, Line: 24, Weight: 700}
	for _, ln := range Wrap(m, p.Title, big, tw, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: big, Color: T.Text})
		y += lineH(big)
	}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 2, Text: p.Source + " · " + p.Confidence.Label(), Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 10
	if tl := briefing.PatchTLDR(p); len(tl) > 0 {
		for k, line := range tl {
			f := FontBody
			if k == 0 {
				f = Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}
			}
			for j, ln := range Wrap(m, line, f, tw-14, factLines(line)) {
				if j == 0 && k > 0 {
					ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "•", Font: f, Color: T.AccentSoft})
				}
				ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y, Text: ln, Font: f, Color: T.Text})
				y += lineH(f)
			}
		}
		y += 8
	} else if sum := intel.Summarize(p.Facts); sum.Buffs+sum.Nerfs+sum.Fixes > 0 {
		cx := ip
		for _, c := range []struct {
			mk        string
			n         int
			one, many string
			col       Color
		}{{"▲", sum.Buffs, "buff", "buffs", T.Success}, {"▼", sum.Nerfs, "nerf", "nerfs", T.Danger}, {"✓", sum.Fixes, "fix", "fixes", T.Success}} {
			if c.n == 0 {
				continue
			}
			txt := c.mk + " " + count(c.n, c.one, c.many)
			cw := m.Width(txt, FontSmallB) + 18
			ops = append(ops,
				Op{Kind: OpRoundRect, X: cx, Y: y, W: cw, H: 24, Radius: 12, Fill: Mix(c.col, bg, 0.16)},
				Op{Kind: OpText, X: cx + 9, Y: y + 3, Text: txt, Font: FontSmallB, Color: c.col})
			cx += cw + 8
		}
		y += 34
	}
	open := "Read the full breakdown →"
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

// yourGamesCard: "Game Discovery" on the Overview shows the other games you
// play, most recent first; each opens that game's briefing (ActGame).
func yourGamesCard(m Measurer, b briefing.Briefing, w float64, st UIState) ([]Op, float64, []Hit) {
	T := Theme
	var idx []int
	for i, g := range b.MyGames {
		if !g.Current && g.Key != b.GameKey && !g.Installed {
			idx = append(idx, i)
		}
	}
	if len(idx) == 0 && len(b.Discover) == 0 {
		return nil, 0, nil
	}
	if len(idx) > 6 {
		idx = idx[:6]
	}
	ip := float64(TokOverlayCardPadding) + 2
	var ops []Op
	var hits []Hit
	y := ip
	ops = append(ops,
		Op{Kind: OpRoundRect, X: ip, Y: y + 4, W: 4, H: 14, Radius: 2, Fill: T.AccentSoft},
		Op{Kind: OpText, X: ip + 12, Y: y, Text: "Game Discovery", Font: FontTitle, Color: T.Text})
	note := "Your games: tap one for its briefing"
	if m.Width("Game Discovery", FontTitle)+m.Width(note, FontSmall)+ip*2+40 < w {
		ops = append(ops, Op{Kind: OpText, X: w - ip - m.Width(note, FontSmall), Y: y + 3, Text: note, Font: FontSmall, Color: T.Text2})
	}
	y += lineH(FontTitle) + 10
	cols := 3
	if w < 520 {
		cols = 2
	}
	colW := (w - 2*ip - float64(cols-1)*10) / float64(cols)
	tileH := 64.0
	for k, i := range idx {
		g := b.MyGames[i]
		x := ip + float64(k%cols)*(colW+10)
		ty := y + float64(k/cols)*(tileH+10)
		fill := Mix(0xFFFFFF, T.CardBg, 0.04)
		if st.Hover.Action == ActGame && st.Hover.Index == i {
			fill = T.CardHover
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: ty, W: colW, H: tileH, Radius: 8, Fill: fill})
		art := g.Art
		if art == "" {
			art = g.Logo
		}
		aw := tileH * 1.6
		if art != "" && st.img(art) {
			ops = append(ops, Op{Kind: OpImage, X: x + 6, Y: ty + 6, W: aw, H: tileH - 12, Radius: 6, Text: art})
		} else {
			ops = append(ops, monogramTile(m, g.Name, x+6, ty+6, aw, tileH-12)...)
		}
		tx := x + aw + 16
		tw := colW - aw - 22
		lines := Wrap(m, g.Name, FontSmallB, tw, 2)
		ly := ty + (tileH-float64(len(lines))*lineH(FontSmallB)-lineH(FontSmall))/2
		for _, ln := range lines {
			ops = append(ops, Op{Kind: OpText, X: tx, Y: ly, Text: ln, Font: FontSmallB, Color: T.Text})
			ly += lineH(FontSmallB)
		}
		if !g.LastPlayed.IsZero() {
			ops = append(ops, Op{Kind: OpText, X: tx, Y: ly, Text: line1(m, "Played "+briefing.Ago(g.LastPlayed, time.Now()), FontSmall, tw), Font: FontSmall, Color: T.Text2})
		}
		hits = append(hits, Hit{X: x, Y: ty, W: colW, H: tileH, Action: ActGame, Index: i, InContent: true, Key: true, Tip: "Open the " + g.Name + " briefing"})
	}
	if rows := (len(idx) + cols - 1) / cols; rows > 0 {
		y += float64(rows)*(tileH+10) - 10 + ip
	}
	// Worth a look (founder, 2026-12-11: discovery "doing a really bad
	// job"): similar games, with their art, after the player's own.
	if n := len(b.Discover); n > 0 {
		if n > cols {
			n = cols
		}
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "Worth a look", Font: FontSmallB, Color: T.Text2})
		y += lineH(FontSmallB) + 8
		for k := 0; k < n; k++ {
			s := b.Discover[k]
			x := ip + float64(k)*(colW+10)
			fill := Mix(0xFFFFFF, T.CardBg, 0.04)
			if st.Hover.Action == ActDiscoverGame && st.Hover.Index == k {
				fill = T.CardHover
			}
			ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: colW, H: tileH, Radius: 8, Fill: fill})
			art := s.Image
			if art == "" {
				art = sources.SteamHeader(s.SteamAppID)
			}
			aw := tileH * 1.6
			if art != "" && st.img(art) {
				ops = append(ops, Op{Kind: OpImage, X: x + 6, Y: y + 6, W: aw, H: tileH - 12, Radius: 6, Text: art})
			} else {
				ops = append(ops, monogramTile(m, s.Name, x+6, y+6, aw, tileH-12)...)
			}
			tx, tw := x+aw+16, colW-aw-22
			ops = append(ops, Op{Kind: OpText, X: tx, Y: y + 14, Text: line1(m, s.Name, FontSmallB, tw), Font: FontSmallB, Color: T.Text},
				Op{Kind: OpText, X: tx, Y: y + 14 + lineH(FontSmallB), Text: line1(m, s.Reason, FontSmall, tw), Font: FontSmall, Color: T.Text2})
			hits = append(hits, Hit{X: x, Y: y, W: colW, H: tileH, Action: ActDiscoverGame, Index: k, URL: s.GameID, InContent: true, Key: true, Tip: "Open the " + s.Name + " briefing"})
		}
		y += tileH + ip
	}
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y, hits
}

// inTLDR: the TL;DR already says this line (word for word or nearly).
func inTLDR(t string, tldr []string) bool {
	k := strings.ToLower(strings.TrimRight(strings.TrimSpace(t), ".…"))
	if len(k) < 12 {
		return false
	}
	for _, l := range tldr {
		if strings.Contains(strings.ToLower(l), k) {
			return true
		}
	}
	return false
}

var (
	reResetLabel = regexp.MustCompile(`(?i)^[^&]*\breset[^&]*$`) // "Weekly Reset", not "Events & Resets"
	// reResetNot: a balance change that lands with the reset is a balance
	// story, not reset content (QA v0.94.0 B119: "Omnium Folio … Buffed with
	// Weekly Reset" led WoW's Weekly Reset).
	reResetNot   = regexp.MustCompile(`(?i)\b(buff(ed|s)?|nerf(ed|s)?|hotfix(es)?|damage|healing|tuning|class changes?)\b`)
	reResetWords = regexp.MustCompile(`(?i)\b(weekly|reset|great vault|vault|affix(es)?|world boss|world events?|timewalking|bonus event|holiday|darkmoon|winter veil|lunar festival|hallow'?s end|brewfest)\b`)
)

// resetCandidates: every current, non-video story and announcement a reset
// page may draw (resetStory and the patch filter apply on top).
func resetCandidates(b briefing.Briefing) ([]int, []briefing.Story) {
	var idx []int
	for i, s := range b.Stories {
		if !ended(s, b.Generated) && !isVideoStory(s) && !briefing.Junk(s) {
			idx = append(idx, i)
		}
	}
	var anns []briefing.Story
	for _, a := range b.Announced {
		if !ended(a, b.Generated) && !isVideoStory(a) && !briefing.Junk(a) {
			anns = append(anns, a)
		}
	}
	return idx, anns
}

// resetStory: a story about the reset itself (vault, affixes, world bosses,
// holidays), not a balance change that came with it.
func resetStory(title string) bool {
	return reResetWords.MatchString(title) && !reResetNot.MatchString(title)
}

// pageStories: exactly the stories a tab's page lists (v0.95.1, QA
// v0.95.0-RC1: Fortnite's Patch Notes said "9+" over "Nothing here in the
// last 30 days"). The tab's badge and whether it shows come from this
// list too, so a badge never counts what the page leaves out.
func pageStories(b briefing.Briefing, groups [][]int, tab int, filter string) []int {
	tabIdx := filterStories(b, tab, filter, tabStories(b, groups, tab))
	// A menu's reset page shows the reset (QA v0.93.8: WoW's "Weekly
	// Reset" listed a season-delay story): only the stories about it.
	if tab == TabEvents {
		if d, ok := destFor(b, TabEvents); ok && reResetLabel.MatchString(d.Label) {
			var keep []int
			for _, i := range tabIdx {
				if i >= 0 && i < len(b.Stories) && resetStory(b.Stories[i].Title) {
					keep = append(keep, i)
				}
			}
			tabIdx = keep
		}
	}
	// An events page lists events, not patch notes or junk (QA v0.93.9
	// B119: CoD's Events showed its patch notes; Fortnite's Quests showed
	// a record-count story).
	if tab == TabEvents {
		var keep []int
		for _, i := range tabIdx {
			if i < 0 || i >= len(b.Stories) || (!briefing.IsPatchPost(&b.Stories[i]) && !briefing.Junk(b.Stories[i]) && !ended(b.Stories[i], b.Generated)) {
				keep = append(keep, i)
			}
		}
		tabIdx = keep
	}
	// Patch Notes lists notes, not videos (QA v0.93.8: WoW Forever).
	if tab == secIndex("updates")+1 {
		var keep []int
		for _, i := range tabIdx {
			if i < 0 || i >= len(b.Stories) || (!isVideoStory(b.Stories[i]) && !briefing.NotAnUpdate(b.Stories[i].Title) && !briefing.Junk(b.Stories[i])) {
				keep = append(keep, i)
			}
		}
		// The developer's own notes first, then the press (QA v0.93.9:
		// PoE2's Patch Notes led with a news article).
		var own, press []int
		for _, i := range keep {
			if i >= 0 && i < len(b.Stories) && (b.Stories[i].Official || b.Stories[i].Kind == "official" || b.Stories[i].Role == "official") {
				own = append(own, i)
			} else {
				press = append(press, i)
			}
		}
		tabIdx = append(own, press...)
	}
	return tabIdx
}

// factLines: a change line is never cut off: it wraps as far as it needs
// (QA v0.95.2-RC4, Diablo IV's Necromancer lines, cut at two and three).
// Source text is at most 200 characters, so six lines always hold it.
func factLines(t string) int {
	if strings.Contains(t, "→") || reHasValue.MatchString(t) {
		return 6
	}
	return 2
}

var reHasValue = regexp.MustCompile(`\d`)

// patchWhen: "Released Nov 24, 2026", or "Updated Dec 15, 2026" when a living
// patch-notes page added a build since (QA v0.95.2-RC5/RC6: Diablo IV's
// Patch Notes said Nov 24 while Discover's latest patch was Dec 15).
func patchWhen(p *briefing.Story, now time.Time) string {
	if d := briefing.PatchDate(p); d.Sub(p.Published) > 24*time.Hour {
		return "Updated " + briefing.Ago(d, now)
	}
	return "Released " + briefing.Ago(p.Published, now)
}
