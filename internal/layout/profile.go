package layout

import (
	"regexp"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// Game tabs (founder, 2026-12-07): a persistent horizontal bar directly
// beneath the game banner. Overview (the best of everything) opens on every
// launch; the other tabs are for going deeper. Tabs adapt to the kind of
// game, and tabs with nothing useful are hidden.

// Tab IDs beyond the section tabs (section i is tab i+1; 0 is Overview).
const (
	TabLoadouts = 100 + iota // actionable builds/loadouts extracted from sources
	TabEvents                // live/limited-time events (split from Rewards)
	TabMore                  // the remaining sections, stacked
	TabPartners              // the presenting partner: about + links (last)
	TabCreators              // this game's top creators and their links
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
var tabOrder = []string{"updates", "meta", "events", "guides", "media", "reddit", "more"}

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
		// Meta also carries builds/loadouts found in other sections.
		out := append([]int(nil), groups[id-1]...)
		in := map[int]bool{}
		for _, i := range out {
			in[i] = true
		}
		for _, i := range loadoutStories(b) {
			if i < len(b.Stories) && !in[i] {
				out = append(out, i)
			}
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
	p := profileOf(b)
	groups := GroupStories(b)
	tabs := []tabDef{{0, "Overview"}}
	key := map[string]int{"loadouts": TabLoadouts, "events": TabEvents, "more": TabMore}
	labels := map[string]string{"meta": "Meta", "reddit": "Community", "media": "Videos", "guides": "Guides",
		"rewards": "Rewards", "updates": "Updates", "discoveries": "Discoveries", "loadouts": "Loadouts", "events": "Events", "more": "More"}
	if p.kind == "sandbox" {
		labels["meta"], labels["updates"] = "Builds", "Updates"
	}
	inOrder := map[string]bool{}
	for _, k := range p.order {
		inOrder[k] = true
	}
	for _, k := range p.order {
		id, ok := key[k]
		if !ok {
			id = secIndex(k) + 1
		}
		n := 0
		switch k {
		case "more":
			for _, s := range moreSections {
				if !inOrder[s] {
					n += len(groups[secIndex(s)])
				}
			}
		case "reddit":
			n = len(tabStories(b, groups, id)) + len(b.RedditLinks) + len(b.Communities)
		case "media":
			n = len(tabStories(b, groups, id)) + len(b.TopVideos)
			if b.YouTubeTrending != "" {
				n++
			}
		case "updates":
			n = len(tabStories(b, groups, id))
			if b.LatestPatch != nil {
				n++
			}
		default:
			n = len(tabStories(b, groups, id))
		}
		if n > 0 || p.always[k] {
			tabs = append(tabs, tabDef{id, labels[k]})
		}
	}
	if len(b.Creators) > 0 {
		tabs = append(tabs, tabDef{TabCreators, "Creators"})
	}
	if b.Presenter != nil && b.Presenter.Tab {
		tabs = append(tabs, tabDef{TabPartners, "Partners"})
	}
	return tabs
}

// validTab returns st.Tab if this game has it, else Overview.
func validTab(b briefing.Briefing, tab int) int {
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
