package layout

import (
	"afked/internal/arcade"
	"regexp"
	"sort"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/nav"
	"afked/internal/sources"
)

// Game tabs (founder, 2026-12-07): a persistent horizontal bar directly
// beneath the game banner. Overview (the best of everything) opens on every
// launch; the other tabs are for going deeper. Tabs adapt to the kind of
// game, and tabs with nothing useful are hidden.

// Tab IDs beyond the section tabs (section i is tab i+1; 0 is Overview).
const (
	TabLoadouts   = 100 + iota // actionable builds/loadouts extracted from sources
	TabEvents                  // live/limited-time events (split from Rewards)
	TabMore                    // the remaining sections, stacked
	TabPartners                // the presenting partner: about + links (last)
	TabCreators                // this game's top creators and their links (now in Watch)
	TabWatch                   // Watch: videos, creators and favorite creators
	TabToolkit                 // Toolkit: the game's resources
	TabSideQuests              // the game's Side Quests (The Tavern on WoW Forever)
)

type gameProfile struct {
	kind   string
	order  []string // tab keys
	always map[string]bool
}

// tabOrder: the approved navigation order (founder, 2026-12-07), the same
// for every game so tabs keep their positions: Overview, Updates, Meta,
// Events, Guides, Videos, Community, More. Builds and loadouts live in
// Meta, rewards in Events, discoveries in More. Tabs a game has nothing
// for are hidden without changing the order of the rest; More is last.
//
// Navigation handoff (founder, 2026-12-10): Catch Up | What's New | Meta |
// Events | Watch | Community | Toolkit, always in this order. Guides and
// Optimize live in Meta, Videos and Creators in Watch, More's sections in
// What's New and Community, Resources became Toolkit. Old tab IDs stay
// valid routes (canonTab), so links and saved views keep working.
var tabOrder = []string{"updates", "meta", "watch", "events", "reddit", "toolkit"}

func profileOf(b briefing.Briefing) gameProfile {
	has := map[string]bool{}
	for _, t := range b.Tags {
		has[t] = true
	}
	p := gameProfile{kind: "default", always: map[string]bool{"meta": true, "guides": true, "media": true, "updates": true}, order: tabOrder}
	switch {
	case has["shooter"] || has["fps"] || has["battle royale"] || has["hero"] || has["tactical"] || has["moba"]:
		p.kind = "shooter"
	case has["mmo"] || has["rpg"] || has["action rpg"] || has["looter"]:
		p.kind = "rpg"
	case has["sandbox"] || has["crafting"] || has["survival"] || has["building"]:
		p.kind = "sandbox"
		p.always = map[string]bool{"guides": true, "media": true, "updates": true}
	}
	return p
}

type tabDef struct {
	id    int
	label string
}

var reEventTitle = regexp.MustCompile(`(?i)\b(event|weekend|double xp|2xp|tournament|festival|limited[- ]time|ltm|playlist|season \d+ (?:starts|launch))\b`)

// isEvent: a Rewards-section story that is an event rather than something
// to claim.
func isEvent(s briefing.Story) bool {
	return s.Category == sources.CatEvent || reEventTitle.MatchString(s.Title)
}

// loadoutStories: stories (and still-current library items) carrying an
// extracted build/loadout. Indices are StoryAt indices.
func loadoutStories(b briefing.Briefing) []int {
	var out []int
	for i, s := range b.Stories {
		if len(s.Loadout) > 0 {
			out = append(out, i)
		}
	}
	base := len(b.Stories)
	for k, s := range b.Library[intel.Meta] {
		if len(s.Loadout) > 0 {
			out = append(out, base+k)
		}
	}
	return out
}

// tabStories: the story indices a tab shows (section tabs, Events/Rewards split).
func tabStories(b briefing.Briefing, groups [][]int, id int) []int {
	ri := secIndex("rewards")
	switch {
	case id == TabEvents:
		// Events, then rewards to claim (both are time-limited opportunities).
		var out, rest []int
		for _, i := range groups[ri] {
			if isEvent(b.Stories[i]) {
				out = append(out, i)
			} else {
				rest = append(rest, i)
			}
		}
		return append(out, rest...)
	case id == ri+1:
		var out []int
		for _, i := range groups[ri] {
			if !isEvent(b.Stories[i]) {
				out = append(out, i)
			}
		}
		return out
	case id == TabLoadouts:
		return loadoutStories(b)
	case id == secIndex("meta")+1:
		// Meta: builds and tiers, plus loadouts found in other sections and
		// written guides (Guides moved here, 2026-12-10).
		out := append([]int(nil), groups[id-1]...)
		in := map[int]bool{}
		for _, i := range out {
			in[i] = true
		}
		for _, i := range loadoutStories(b) {
			if i < len(b.Stories) && !in[i] {
				out = append(out, i)
				in[i] = true
			}
		}
		for _, i := range groups[secIndex("guides")] {
			if !in[i] {
				out = append(out, i)
			}
		}
		return out
	case id == secIndex("updates")+1:
		// What's New: patches and hotfixes, developer posts, roadmaps and
		// game health (More's sections moved here).
		var out []int
		for _, k := range []string{"updates", "health", "dev", "coming"} {
			out = append(out, groups[secIndex(k)]...)
		}
		// Newest first (tester audit 2026-12-12: Sep 30 and Oct 5 patches
		// above this week's).
		sort.SliceStable(out, func(i, j int) bool { return b.Stories[out[i]].Published.After(b.Stories[out[j]].Published) })
		return out
	case id == secIndex("reddit")+1:
		// Community: discussions, discoveries and gaming culture.
		var out []int
		for _, k := range []string{"reddit", "discoveries", "culture"} {
			out = append(out, groups[secIndex(k)]...)
		}
		return out
	case id > 0 && id <= len(Sections):
		return groups[id-1]
	}
	return nil
}

var moreSections = []string{"discoveries", "coming", "health", "dev", "culture"}

// gameTabs lists this game's tabs in order.
func gameTabs(b briefing.Briefing) []tabDef {
	// Always in the same order. v0.71 P0.3 (L1): a tab shows only when it
	// has something (an item or a data module); the bar closes up, no gaps
	// and no "nothing here" pages. Catch Up is always there.
	groups := GroupStories(b)
	if g, ok := navFor(b.GameKey); ok {
		tabs := adaptiveTabs(b, g, groups)
		if th := arcade.ThemeFor(b.GameKey); th.ID != "" {
			tabs = append(tabs, tabDef{TabSideQuests, th.Name})
		}
		if b.Presenter != nil && b.Presenter.Tab {
			tabs = append(tabs, tabDef{TabPartners, "Partners"})
		}
		return tabs
	}
	// Discover (founder D29, 2026-12-15): Catch Up and What's New are one
	// page; What's New's patches and dev posts follow the catch-up there
	// (discoverFold), and its old route opens Discover (validTab).
	tabs := []tabDef{{0, "Discover"}}
	for _, k := range tabOrder {
		if k == "updates" || k == "watch" || k == "toolkit" {
			continue // Watch and Toolkit are header icons on every game (founder, 2026-12-16)
		}
		if k == "meta" && nav.SinglePlayer(b.GameKey) {
			continue // no approved source can fill it (founder, 2026-12-16; QA B104)
		}
		if id := tabID(k); tabHasContent(b, groups, id) {
			tabs = append(tabs, tabDef{id, tabLabels[k]})
		}
	}
	// A game with its own Side Quests gets a tab for them (founder,
	// 2026-12-13: "on wow forever main screen there needs to be a tab for
	// the wow games only").
	if th := arcade.ThemeFor(b.GameKey); th.ID != "" {
		tabs = append(tabs, tabDef{TabSideQuests, th.Name})
	}
	if b.Presenter != nil && b.Presenter.Tab {
		tabs = append(tabs, tabDef{TabPartners, "Partners"})
	}
	return tabs
}

var tabLabels = map[string]string{"updates": "What's New", "meta": "Meta", "events": "Events", "watch": "Watch", "reddit": "Community", "toolkit": "Toolkit"}

func tabID(k string) int {
	switch k {
	case "events":
		return TabEvents
	case "watch":
		return TabWatch
	case "toolkit":
		return TabToolkit
	}
	return secIndex(k) + 1
}

// canonTab maps every tab ID that ever existed to its place in the current
// navigation (stable internal routes).
func canonTab(id int) int {
	switch id {
	case TabMore:
		return tabID("updates")
	case TabCreators:
		return TabWatch
	case TabLoadouts:
		return tabID("meta")
	}
	if id > 0 && id <= len(Sections) {
		switch Sections[id-1].ID {
		case "guides":
			return tabID("meta")
		case "media":
			return TabWatch
		case "rewards":
			return TabEvents
		case "discoveries", "culture":
			return tabID("reddit")
		case "dev", "coming", "health":
			return tabID("updates")
		}
	}
	return id
}

// validTab returns the current tab for st.Tab (legacy IDs mapped), else
// Catch Up.
func validTab(b briefing.Briefing, tab int) int {
	tab = canonTab(tab)
	if pageReachable(b, tab) {
		return tab
	}
	for _, t := range gameTabs(b) {
		if t.id == tab {
			return tab
		}
	}
	return 0
}

// TabInfo is one tab of a game briefing (exported for tools such as
// cmd/afked-capture that render every tab).
type TabInfo struct {
	ID    int
	Label string
}

// GameTabs lists the tabs this briefing shows, in order.
func GameTabs(b briefing.Briefing) []TabInfo {
	var out []TabInfo
	for _, t := range gameTabs(b) {
		out = append(out, TabInfo{t.id, t.label})
	}
	return out
}

// NextTab: the tab dir steps (−1 left, +1 right) from the current one, in
// the bar's order, stopping at the ends (founder, 2026-12-11: "arrow keys
// to be able to swap through the tabs at the top").
func NextTab(b briefing.Briefing, st UIState, dir int) int {
	tabs := gameTabs(b)
	cur := validTab(b, st.Tab)
	for i, t := range tabs {
		if t.id == cur {
			j := i + dir
			if j < 0 {
				j = 0
			}
			if j >= len(tabs) {
				j = len(tabs) - 1
			}
			return tabs[j].id
		}
	}
	return cur
}

// ArrowScroll: how far Up/Down scroll a tab.
const ArrowScroll = 64.0

// IsMetaTab: the tab index is the game's Meta tab (daily challenge "Check
// a game's Meta tab").
func IsMetaTab(i int) bool { return canonTab(i) == tabID("meta") }

// tabHasContent (L1): whether a tab has anything to show. Catch Up,
// Watch (video searches and creators for every game), Meta (ranking
// videos, builds, tier tools) and Toolkit (resources and "Suggest a
// resource") always have a module. What's New, Events and Community need
// items (Community on CoD was only "see Toolkit").
func tabHasContent(b briefing.Briefing, groups [][]int, id int) bool {
	switch id {
	case 0, TabToolkit, TabWatch, secIndex("meta") + 1:
		return true
	case secIndex("updates") + 1:
		return b.LatestPatch != nil || len(tabStories(b, groups, id)) > 0
	}
	return len(tabStories(b, groups, id)) > 0
}
