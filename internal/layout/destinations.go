package layout

import (
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/nav"
	"afked/internal/sources"
)

// Adaptive menus (founder QA, 2026-12-15, D27–D29): a profiled game's
// buttons come from its capability profile, in the community's words
// ("Meta Decks", "Farms & Redstone", "Weekly Bonuses"), and stay the same
// whatever arrived today: an empty destination says so honestly instead
// of disappearing. Games without a profile keep the standard tabs.

// TabTopic is the first route of a game's topic destinations (Mods,
// Farming, Optimize…): TabTopic+i is destination i.
const TabTopic = 300

// navFor is nav.For (tests swap it to check the standard tabs).
var navFor = nav.For

// destRoute: where a destination's page comes from. Meta-like, patch and
// events destinations reuse the full pages built for them; the rest are
// topic pages.
func destRoute(g nav.Game, i int) int {
	d := g.Dests[i]
	for j := 0; j < i; j++ {
		if g.Dests[j].Key == d.Key {
			return TabTopic + i // a second page of the same kind is a topic page
		}
	}
	switch d.Key {
	case "meta":
		return secIndex("meta") + 1
	case "builds":
		// The builds page when the label is about builds (WoW "Builds &
		// Talents"); GTA's "Vehicles" is a topic, not a meta page.
		if !hasDest(g, "meta") && reBuildLabel.MatchString(d.Label) {
			return secIndex("meta") + 1
		}
	case "patch":
		return secIndex("updates") + 1
	case "events":
		return TabEvents
	}
	return TabTopic + i
}

var reBuildLabel = regexp.MustCompile(`(?i)build|talent|loadout|deck|comp|spec`)

func hasDest(g nav.Game, key string) bool {
	for _, d := range g.Dests {
		if d.Key == key {
			return true
		}
	}
	return false
}

// adaptiveTabs: simple menus (founder, 2026-12-16: "I want adaptive
// menus, but simple"): Discover, at most four of the game's own
// destinations and its Patch Notes. Watch, Community and Toolkit aren't
// tabs (D28): Worth Watching and the community links live on Discover,
// Toolkit is a header icon; their pages stay reachable (pageReachable).
// A game's own Side Quests stay its tab (founder, 2026-12-14).
func adaptiveTabs(b briefing.Briefing, g nav.Game, groups [][]int) []tabDef {
	tabs := []tabDef{{0, "Discover"}}
	// A tab nothing fills is hidden, not shown empty (founder, 2026-12-16;
	// QA v0.93.8: "zero empty tabs visible").
	// Only after a check brought something: before that, nothing is known
	// to be empty (never invent freshness).
	known := !b.Generated.IsZero() && b.State != briefing.StateRefreshing && (len(b.Stories)+len(b.TopVideos)+len(b.Announced) > 0 || b.CaughtUp)
	for _, i := range simpleMenuOf(g, func(i int) bool { return !known || destFilled(b, g, i, groups) || held(b, g.Dests[i]) }) {
		tabs = append(tabs, tabDef{destRoute(g, i), DestLabel(g.Dests[i])})
	}
	return tabs
}

// TabHold: how long a tab that had something stays after its content
// goes (founder, 2026-12-17, option c; QA v0.94.6-RC: CS2's Premier and
// BF6's Optimize vanished between two passes when one video aged out).
// Its page then says "Nothing new on …" with its links.
const TabHold = 7 * 24 * time.Hour

// DestID: a destination's key in GameState.TabsSeen.
func DestID(d nav.Dest) string { return d.Key + ":" + d.Label }

// held: the tab had something within TabHold.
func held(b briefing.Briefing, d nav.Dest) bool {
	t, ok := b.TabsSeen[DestID(d)]
	return ok && !b.Generated.IsZero() && b.Generated.Sub(t) <= TabHold
}

// FilledDests: the IDs of the game's destinations that have something
// now (the app records them for TabHold), and of those that don't.
func FilledDests(b briefing.Briefing) (filled, empty []string) {
	g, ok := navFor(b.GameKey)
	if !ok {
		return nil, nil
	}
	groups := GroupStories(b)
	for i, d := range g.Dests {
		if destFilled(b, g, i, groups) {
			filled = append(filled, DestID(d))
		} else {
			empty = append(empty, DestID(d))
		}
	}
	return filled, empty
}

// menuMax: the most destinations a menu shows besides Discover and its
// Patch Notes.
const menuMax = 4

// dropFirst: the kinds a full menu gives up first, in order.
var dropFirst = []string{"optimize", "esports", "maps", "building", "economy", "guides", "farming", "strats", "ranked"}

// simpleMenu: which of a game's destinations its menu shows, in the
// spec's order: its Mods or Add-ons (CurseForge, Modrinth: founder,
// 2026-12-16), its core kinds, then the kinds in dropFirst from the last
// given up, at most menuMax; then its Patch Notes.
func simpleMenu(g nav.Game) []int { return simpleMenuOf(g, func(int) bool { return true }) }

// simpleMenuOf: simpleMenu over the destinations ok keeps (indexes stay
// the game's own, so every route stays the same).
func simpleMenuOf(g nav.Game, ok func(int) bool) []int {
	rank := map[string]int{}
	for i, k := range dropFirst {
		rank[k] = i + 1 // higher: kept longer (dropFirst lists the first to go)
	}
	var core, low []int
	for i, d := range g.Dests {
		if !ok(i) {
			continue
		}
		switch {
		case d.Key == "patch":
		case d.Key == "mods" || rank[d.Key] == 0:
			core = append(core, i)
		default:
			low = append(low, i)
		}
	}
	for a := 1; a < len(low); a++ { // most kept first, spec order among equals
		for c := a; c > 0 && rank[g.Dests[low[c]].Key] > rank[g.Dests[low[c-1]].Key]; c-- {
			low[c], low[c-1] = low[c-1], low[c]
		}
	}
	keep := append(core, low...)
	if len(keep) > menuMax {
		keep = keep[:menuMax]
	}
	for i, d := range g.Dests {
		if d.Key == "patch" && ok(i) {
			keep = append(keep, i)
			break
		}
	}
	for a := 1; a < len(keep); a++ { // back to the spec's order
		for c := a; c > 0 && keep[c] < keep[c-1]; c-- {
			keep[c], keep[c-1] = keep[c-1], keep[c]
		}
	}
	return keep
}

// pageReachable: pages that aren't tabs on a simple menu but still open
// from Discover's links and the header (Watch, Community, Toolkit).
func pageReachable(b briefing.Briefing, tab int) bool {
	if tab == TabWatch {
		return watchOn(b)
	}
	if tab == TabToolkit {
		return true // fixed button on every game (founder, 2026-12-16)
	}
	if _, ok := navFor(b.GameKey); !ok {
		return false
	}
	return tab == TabWatch || tab == TabToolkit || tab == tabID("reddit")
}

// destFor: the destination behind a route on this game's menu.
func destFor(b briefing.Briefing, tab int) (nav.Dest, bool) {
	g, ok := navFor(b.GameKey)
	if !ok {
		return nav.Dest{}, false
	}
	for i, d := range g.Dests {
		if destRoute(g, i) == tab {
			return d, true
		}
	}
	return nav.Dest{}, false
}

// destWords: what a destination is about, by capability.
var destWords = map[string]string{
	"mods":     `mods?|modpacks?|modding|addons?|add-ons?|shaders?|resource packs?|texture packs?|smapi|script ?hook|workshop`,
	"farming":  `farm(s|ing)?|grind(ing)?|gold|money|cash|xp|redstone|afk farm|materials?|professions?`,
	"economy":  `price|market|trad(e|ing)|auction|economy|sell|buy`,
	"guides":   `guides?|how to|tips?|tricks?|secrets?|seeds?|collectibles?|walkthrough|beginner|explained|locations?`,
	"building": `builds? ideas?|base designs?|blueprints?|designs?|shaders?|showcase|bases?`,
	"builds":   `builds?|loadouts?|talents?|specs?|class|setups?|gear|bis`,
	"optimize": `fps|settings|performance|optimi[sz]|graphics|stutter|crash(es)?|drivers?`,
	"ranked":   `ranked|ladder|rank|season|competitive|elo|leaderboard|battlegrounds?`,
	"prog":     `raids?|dungeons?|boss(es)?|world first|endgame`, // Mythic+ only where the label says so (not WoW Forever or Classic)
	"strats":   `counters?|matchups?|strateg(y|ies)|tech|tactics?|how to beat`,
	"meta":     `meta|tier list|best|strongest|op\b`,
}

var wordRE = regexp.MustCompile(`[A-Za-z]{4,}`)

// destStopWords: label words too general to match on.
var destStopWords = map[string]bool{"best": true, "updates": true, "update": true, "notes": true, "guides": true, "guide": true, "time": true, "limited": true, "with": true, "your": true, "what": true, "this": true, "play": true, "edition": true, "version": true, "compatibility": true, "progress": true, "ideas": true, "general": true}

// destMatcher: capability words plus the words of the destination's own
// label and what it covers (GTA's "Vehicles" matches cars and podiums).
func destMatcher(d nav.Dest) *regexp.Regexp {
	parts := []string{}
	if w := destWords[d.Key]; w != "" {
		parts = append(parts, w)
	}
	for _, s := range append([]string{d.Label}, d.Subs...) {
		for _, w := range wordRE.FindAllString(s, -1) {
			w = strings.ToLower(w)
			if destStopWords[w] {
				continue
			}
			parts = append(parts, regexp.QuoteMeta(strings.TrimSuffix(w, "s"))+`s?`)
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return regexp.MustCompile(`(?i)\b(` + strings.Join(parts, "|") + `)\b`)
}

// destStories: this game's stories about a topic destination.
func destStories(b briefing.Briefing, d nav.Dest) []int {
	re := topicRE(b, d)
	if re == nil {
		return nil
	}
	var out []int
	for i, s := range b.Stories {
		// The headline must be about it: a gold-farming article that
		// mentions addons in passing isn't an Add-ons story (QA v0.93.7
		// B118).
		if re.MatchString(s.Title) && !isVideoStory(s) && !ended(s, b.Generated) && !briefing.Junk(s) && ofMode(d, s.Title) {
			out = append(out, i)
		}
	}
	return out
}

// destLine: a line of a developer's post about a topic destination.
type destLine struct {
	story int
	text  string
}

// destLines: lines of the developer's own posts about a topic
// destination, when the headline is about something else (QA v0.94.6-RC2:
// Valve's "FURIA, Champions of Singapore" said "Season Five of Premier ends
// on January 11th…", yet Counter-Strike 2 had no Premier tab). Official
// posts only: a press article that mentions a topic in passing still
// doesn't make it a story about it (QA v0.93.7 B118), and patch notes,
// which fix "smokes" and "maps" in passing, stay on Patch Notes; posts
// older than 30 days don't count. At most two lines a
// post (each ≤200 characters, attributed) and four in all.
func destLines(b briefing.Briefing, d nav.Dest) []destLine {
	// The tab's own name, not its wider vocabulary: "Premier", "Maps",
	// "Modes" (a PUBG esports recap's "competitive environment" is not
	// Ranked; Winter Veil's "bosses" are not Raids & Dungeons).
	var words []string
	for _, w := range strings.FieldsFunc(strings.ToLower(d.Label), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len(w) >= 3 && w != "and" && w != "the" {
			words = append(words, regexp.QuoteMeta(strings.TrimSuffix(w, "s"))+"s?")
		}
	}
	if len(words) == 0 {
		return nil
	}
	re := regexp.MustCompile(`(?i)\b(` + strings.Join(words, "|") + `)\b`)
	in := map[int]bool{}
	for _, i := range destStories(b, d) {
		in[i] = true
	}
	var out []destLine
	for i, s := range b.Stories {
		if !s.Official || in[i] || isVideoStory(s) || ended(s, b.Generated) || briefing.Junk(s) || briefing.IsPatchPost(&s) || s.Category == sources.CatPatch || b.Generated.Sub(s.Published) > videoMaxAgeWide {
			continue
		}
		n := 0
		for _, h := range s.Highlights {
			// The line is about it: the topic within its first words
			// ("Season Five of Premier ends…", "MAP UPDATES: …"), not
			// in passing ("…a wide range of strategies", PUBG esports).
			if loc := re.FindStringIndex(h); n < 2 && len(out) < 4 && loc != nil && loc[0] <= 40 && ofMode(d, s.Title+" "+h) {
				out = append(out, destLine{i, sources.Truncate(strings.TrimSpace(h), 200)})
				n++
			}
		}
	}
	return out
}

// destVideos: the creators' videos about a topic destination (TopVideos
// indexes), so a page that can be filled is filled (founder, 2026-12-16).
func destVideos(b briefing.Briefing, d nav.Dest) []int {
	re := topicRE(b, d)
	if re == nil {
		return nil
	}
	var out []int
	for k, v := range b.TopVideos {
		if re.MatchString(v.Title) && len(out) < 4 && !briefing.Junk(v) && ofMode(d, v.Title) && curatedWithin(v, b.Generated, videoMaxAgeWide) {
			out = append(out, k)
		}
	}
	return out
}

// destAnnounced: the developer's recent posts (not stories) about a
// destination, newest first, that haven't ended.
func destAnnounced(b briefing.Briefing, d nav.Dest) []briefing.Story {
	re := topicRE(b, d)
	if re == nil {
		return nil
	}
	var out []briefing.Story
	for _, a := range b.Announced {
		if re.MatchString(a.Title) && !isVideoStory(a) && !ended(a, b.Generated) && intel.TypeOf(a.Item) != intel.TypeTrailer && !briefing.Junk(a) && ofMode(d, a.Title) {
			out = append(out, a)
		}
	}
	return out
}

// ended: an event or offer the source says is over.
func ended(s briefing.Story, now time.Time) bool {
	if now.IsZero() {
		return false
	}
	return (!s.Ends.IsZero() && s.Ends.Before(now)) || briefing.Expired(s, now)
}

// topicRE: what a topic destination's headlines say, without the game's
// own name.
func topicRE(b briefing.Briefing, d nav.Dest) *regexp.Regexp {
	// The game's own name matches every headline ("Forever-compatible
	// addons" matched every WoW Forever story): never a topic word.
	var subs []string
	game := strings.ToLower(b.GameName + " " + b.GameKey)
	for _, sub := range d.Subs {
		var kept []string
		for _, w := range strings.Fields(sub) {
			lw := strings.ToLower(strings.Trim(w, "-:,.()"))
			for _, part := range strings.Split(lw, "-") {
				if part != "" && strings.Contains(game, part) {
					lw = ""
				}
			}
			if lw != "" {
				kept = append(kept, w)
			}
		}
		subs = append(subs, strings.Join(kept, " "))
	}
	d.Subs = subs
	return destMatcher(d)
}

func isVideoStory(s briefing.Story) bool {
	return s.Kind == "video" || strings.Contains(s.URL, "youtube.com/watch")
}

// reModSites: where a game's mods and add-ons live.
var reModSites = regexp.MustCompile(`(?i)curseforge|modrinth|nexus ?mods|wago|wowinterface|thunderstore|mod\.io|planet minecraft`)

// modSites: the game's Toolkit resources that are mod or add-on sites,
// for the top of its Mods/Add-ons page (founder, 2026-12-16: "add-ons
// should go to CurseForge").
func modSites(b briefing.Briefing) []int {
	var out []int
	for i, r := range b.Resources {
		if reModSites.MatchString(r.Name + " " + r.URL) {
			out = append(out, i)
		}
	}
	return out
}

// destEmpty: what an empty destination says. Never "nothing new" unless
// the last check succeeded (never invent freshness).
func destEmpty(b briefing.Briefing, label string, now time.Time) string {
	switch b.State {
	case briefing.StateFresh, briefing.StateCaughtUp:
		return "Nothing new on " + label + " from AFKed's sources since the last check."
	case briefing.StateLoading, briefing.StateRefreshing:
		return "Checking for " + label + " news…"
	case briefing.StateNoSource:
		return "AFKed has no approved source for " + label + " on this game yet."
	}
	if !b.CachedAt.IsZero() {
		return "Couldn't check for " + label + " news. Showing what was saved " + briefing.Ago(b.CachedAt, now) + "."
	}
	return "Couldn't check for " + label + " news right now."
}

func destSearch(b briefing.Briefing, d nav.Dest) string {
	return "https://www.youtube.com/results?search_query=" + url.QueryEscape(briefing.ShortName(b.GameName)+" "+d.Label)
}

// topicPage draws a topic destination: its stories, an honest line when
// there are none, and a way to look further.
func topicPage(b briefing.Briefing, d nav.Dest, st UIState, m Measurer, inner float64, now time.Time) ([]Op, []Hit, float64) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	if about := append(modeOf(d), d.Subs...); len(about) > 0 {
		for _, ln := range Wrap(m, strings.Join(about, " · "), FontSmall, inner, 2) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 2, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 10
	}
	if d.Key == "mods" {
		for _, i := range modSites(b) {
			r := b.Resources[i]
			lines := Wrap(m, r.Name+" →", FontBodyB(), inner-28, 1)
			desc := Wrap(m, r.Desc, FontSmall, inner-28, 2)
			h := float64(len(lines))*lineH(FontBodyB()) + float64(len(desc))*lineH(FontSmall) + 22
			ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: inner, H: h, Radius: 8, Fill: Mix(actionPurple, T.CardBg, 0.22), Border: actionPurple, HasBorder: true})
			yy := y + 10
			for _, ln := range lines {
				ops = append(ops, Op{Kind: OpText, X: 14, Y: yy, Text: ln, Font: FontBodyB(), Color: T.Text})
				yy += lineH(FontBodyB())
			}
			for _, ln := range desc {
				ops = append(ops, Op{Kind: OpText, X: 14, Y: yy, Text: ln, Font: FontSmall, Color: T.Text2})
				yy += lineH(FontSmall)
			}
			hits = append(hits, Hit{X: 0, Y: y, W: inner, H: h, Action: ActOpen, Index: -3, URL: r.URL})
			y += h + 10
		}
	}
	idx := destStories(b, d)
	vids := destVideos(b, d)
	dls := destLines(b, d)
	if len(idx) == 0 && len(vids) == 0 && len(dls) == 0 && !(d.Key == "mods" && len(modSites(b)) > 0) {
		lines := Wrap(m, destEmpty(b, d.Label, now), FontBody, inner-28, 3)
		h := float64(len(lines))*lineH(FontBody) + 20
		ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: inner, H: h, Radius: 8, Fill: T.CardBg, Border: T.Divider, HasBorder: true})
		for k, ln := range lines {
			ops = append(ops, Op{Kind: OpText, X: 14, Y: y + 10 + float64(k)*lineH(FontBody), Text: ln, Font: FontBody, Color: T.Text2})
		}
		y += h + 12
	}
	for _, i := range idx {
		cops, h, chits := card(m, b.Stories[i], i, st, inner, now)
		for _, op := range cops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h2 := range chits {
			h2.Y += y
			hits = append(hits, h2)
		}
		y += h + 10
	}
	if len(dls) > 0 {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 2, Text: "From the developer's posts", Font: FontSmallB, Color: T.Text2})
		y += lineH(FontSmallB) + 8
		for _, dl := range dls {
			s := b.Stories[dl.story]
			lines := Wrap(m, dl.text, FontBody, inner-28, 4)
			src := Wrap(m, s.Source+" · "+s.Title+" · "+briefing.Ago(s.Published, now), FontSmall, inner-28, 1)
			h := float64(len(lines))*lineH(FontBody) + float64(len(src))*lineH(FontSmall) + 20
			ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: inner, H: h, Radius: 8, Fill: T.CardBg, Border: T.Divider, HasBorder: true})
			yy := y + 10
			for _, ln := range lines {
				ops = append(ops, Op{Kind: OpText, X: 14, Y: yy, Text: ln, Font: FontBody, Color: T.Text})
				yy += lineH(FontBody)
			}
			for _, ln := range src {
				ops = append(ops, Op{Kind: OpText, X: 14, Y: yy, Text: ln, Font: FontSmall, Color: T.Text2})
				yy += lineH(FontSmall)
			}
			hits = append(hits, Hit{X: 0, Y: y, W: inner, H: h, Action: ActOpen, Index: dl.story})
			y += h + 10
		}
	}
	if len(vids) > 0 {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 2, Text: "Videos", Font: FontSmallB, Color: T.Text2})
		y += lineH(FontSmallB) + 10
		vbase := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
		for _, k := range vids {
			v := b.TopVideos[k]
			x := 0.0
			if st.img(v.Image) {
				ops = append(ops, Op{Kind: OpImage, X: 0, Y: y, W: 112, H: 63, Radius: 6, Text: v.Image})
				for _, op := range playBadge(56, 31) {
					op.Y += y
					ops = append(ops, op)
				}
				x = 124
			}
			for _, ln := range Wrap(m, v.Title, FontBody, inner-x-8, 1) {
				ops = append(ops, Op{Kind: OpText, X: x, Y: y + 8, Text: ln, Font: FontBody, Color: T.Text})
			}
			ops = append(ops, Op{Kind: OpText, X: x, Y: y + 8 + lineH(FontBody), Text: v.Source + " · " + views(v.Views) + " · " + briefing.Ago(v.Published, now), Font: FontSmall, Color: T.Text2})
			hits = append(hits, Hit{X: 0, Y: y, W: inner, H: 64, Action: ActOpen, Index: vbase + k})
			y += 64 + 8
		}
		y += 8
	}
	lbl := "▶  " + briefing.ShortName(b.GameName) + " " + d.Label + " on YouTube →"
	lines := Wrap(m, lbl, FontSmallB, inner-28, 2)
	h := float64(len(lines))*lineH(FontSmallB) + 18
	ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: inner, H: h, Radius: 8, Fill: Mix(actionPurple, T.CardBg, 0.22), Border: actionPurple, HasBorder: true})
	for k, ln := range lines {
		ops = append(ops, Op{Kind: OpText, X: 14, Y: y + 9 + float64(k)*lineH(FontSmallB), Text: ln, Font: FontSmallB, Color: T.Text})
	}
	hits = append(hits, Hit{X: 0, Y: y, W: inner, H: h, Action: ActOpen, Index: -3, URL: destSearch(b, d)})
	y += h + 12
	return ops, hits, y
}

// modeOf: the mode a destination belongs to, for its page (founder D27:
// one combined menu, items labeled by mode).
func modeOf(d nav.Dest) []string {
	if d.Mode == "" || d.Mode == "All modes" {
		return nil
	}
	return []string{d.Mode}
}

// MetaTabID is the meta page's route, whatever a game's menu calls it
// (the quality gate's R2 finds it by this).
func MetaTabID() int { return secIndex("meta") + 1 }

// DestLabel: a menu button's text. On a game with several modes the mode
// is on the button itself ("Meta & Loadouts · Warzone"; founder,
// 2026-12-15: "put the mode on each menu button itself").
func DestLabel(d nav.Dest) string {
	if d.Mode == "" {
		return d.Label
	}
	return d.Label + " · " + d.Mode
}

// destFilled: whether a destination's page has something to show from the
// game's sources right now.
func destFilled(b briefing.Briefing, g nav.Game, i int, groups [][]int) bool {
	d := g.Dests[i]
	switch r := destRoute(g, i); {
	case r == secIndex("updates")+1:
		return b.LatestPatch != nil || len(pageStories(b, groups, r, "")) > 0
	case r == secIndex("meta")+1:
		if len(groups[secIndex("meta")]) > 0 || len(b.Library[intel.Meta]) > 0 || b.ClassBuilds != nil {
			return true
		}
		// Videos alone fill it only when there are at least two current,
		// curated ones (QA v0.94.0 B139: Overwatch 2's Hero Meta was one
		// video over "No meta content").
		nv := 0
		for _, v := range b.TopVideos {
			if (intel.IsMetaVideo(v.Title) || intel.IsGuideTitle(v.Title)) && curatedWithin(v, b.Generated, videoMaxAgeWide) {
				nv++
			}
		}
		if nv >= 2 {
			return true
		}
		if mb := briefing.MetaFor(b); len(mb.Picks)+len(mb.Rising)+len(mb.Falling) > 0 {
			return true
		}
		for _, s := range b.Stories {
			if intel.TypeOf(s.Item) == intel.TypeBalance && briefing.HasChanges(s) {
				return true
			}
		}
		return false
	case r == TabEvents:
		if reResetLabel.MatchString(d.Label) {
			// Exactly what the reset page draws (grid.go), or the tab
			// shows empty (QA v0.94.3: WoW's Weekly Reset, 7 builds:
			// this check counted any reset-titled story, the page kept
			// only non-patch ones from its own groups and subtopics).
			return resetPageFilled(b, d, groups)
		}
		for _, i := range groups[secIndex("rewards")] {
			// The same stories the page keeps (grid: no patch notes, junk
			// or ended events; QA v0.93.9: Fortnite's Quests opened empty).
			if s := b.Stories[i]; !briefing.IsPatchPost(&s) && !briefing.Junk(s) && !ended(s, b.Generated) {
				return true
			}
		}
		d.Subs = append(d.Subs, "season", "holiday", "festival", "event", "reset", "winter veil", "winterfest")
		for _, i := range destStories(b, d) {
			if !briefing.IsPatchPost(&b.Stories[i]) {
				return true
			}
		}
		for _, a := range destAnnounced(b, d) {
			if !briefing.IsPatchPost(&a) {
				return true
			}
		}
		return false
	case r >= TabTopic:
		return len(destStories(b, d)) > 0 || len(destVideos(b, d)) > 0 || len(destLines(b, d)) > 0 || (d.Key == "mods" && len(modSites(b)) > 0)
	}
	return true
}

// ofMode: a page for one game mode (Call of Duty's "Zombies Guides ·
// Zombies") shows only what names that mode (QA v0.93.9 B119: a streamer
// drama video under Zombies).
func ofMode(d nav.Dest, title string) bool {
	m := strings.ToLower(d.Mode)
	if m == "" || m == "all modes" {
		return true
	}
	t := strings.ToLower(title)
	for _, w := range strings.FieldsFunc(m, func(r rune) bool { return r == '&' || r == ',' || r == '/' || r == ' ' }) {
		if w == "and" {
			continue
		}
		if len(w) >= 3 && strings.Contains(t, strings.TrimSuffix(w, "s")) {
			return true
		}
	}
	return false
}

// resetPageFilled: the reset page (grid.go, TabEvents with a "reset"
// label) draws at least one card.
func resetPageFilled(b briefing.Briefing, d nav.Dest, groups [][]int) bool {
	page := func(s briefing.Story) bool {
		return resetStory(s.Title) && !briefing.IsPatchPost(&s) && !isVideoStory(s)
	}
	for _, i := range groups[secIndex("rewards")] {
		if s := b.Stories[i]; page(s) && !briefing.Junk(s) && !ended(s, b.Generated) {
			return true
		}
	}
	idx, anns := resetCandidates(b)
	for _, i := range idx {
		if page(b.Stories[i]) {
			return true
		}
	}
	for _, a := range anns {
		if page(a) {
			return true
		}
	}
	return false
}

// watchOn: the game has the Watch button (every game but those the founder
// took it off: Oblivion Remastered, profile "noWatch").
func watchOn(b briefing.Briefing) bool {
	return b.Intel == nil || !b.Intel.NoWatch
}
