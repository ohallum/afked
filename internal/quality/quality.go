// Package quality is AFKed's briefing quality gate (founder, 2026-12-15:
// "build a system that writes good briefings for any game, any patch, any
// day"). Each rule is one of docs/LEARNED_RULES.md's general rules, checked
// on every game's real briefing, not only the games a tester reported.
// cmd/qualitygate runs it on every catalog game before a release.
package quality

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/layout"
	"afked/internal/sources"
)

// Rule IDs match docs/LEARNED_RULES.md.
const (
	RCardGameplay = "R1.card-gameplay" // card rows are balance/content only
	RMoveGameplay = "R1.move-gameplay" // Next Move cites a gameplay item
	RMoveVerb     = "R1.move-verb"     // Next Move starts with an action verb
	RBlockType    = "R1.catchup-block" // every Catch Up block shows only what its rule allows
	RMetaEmpty    = "R2.meta-coverage" // Meta has items or a labelled fallback
	RCardNumber   = "R3.card-unit-number"
	RHeading      = "R3.heading-as-change"
	RCountRows    = "R4.count-without-rows"
	RExpired      = "R4.expired-event"
	RLatestPatch  = "R4.latest-patch"
	RWrongGame    = "R5.wrong-game"
	RCardCopies   = "R6.card-copies-tab"
	RDupSentence  = "R6.duplicate-sentence"
	REntity       = "R6.html-entity"    // no "&#39;", "&amp;" on any screen
	RChangeNamed  = "R9.change-named"   // every ▲/▼ change names its subject; no equal numbers, tallies or teasers
	RUpdateFirst  = "R10.update-first"  // Discover opens with the latest update when the game has one
	RBlankPage    = "R16.blank-page"    // a game whose sources answered never shows a bare "All caught up"
	RStable       = "R21.stable"        // three new videos never remove the latest update card or a Coming up row
	RChipSource   = "R22.chip-source"   // every search chip comes from an article's title, never a video's
	RSeries       = "R26.series"        // a channel's recurring series appears once in Watch
	RPCRelease    = "R27.pc"            // the playable PC catalog holds only games out on PC
	RCheat        = "R29.cheat"         // no video or story promotes cheats, hacks or cheat devices
	RAdult        = "R30.adult"         // no video or story is adult, sexual or fetish content
	RPickName     = "R31.pick-name"     // no creator pick is one ordinary word of the game's own text
	RLiveTooSoon  = "R32.live-too-soon" // nothing reads "Live" before its stated start time
	REdition      = "R33.other-edition" // no video is about another edition (Mobile, Console Edition, BGMI)
)

// reUnnamedChange: a change that starts with the stat, not the thing
// ("First draw time increased", "Decreased damage to 13", "Damage 8 → 12").
var reUnnamedChange = regexp.MustCompile(`(?i)^(increased|decreased|reduced|raised|lowered|damage|cooldown|duration|range|health|cost|first draw|fire rate|reload|ability|movement speed)\b`)

// reRoleLabelLead: a notes section's label instead of the change (QA
// v0.94.5: "▲ VANGUARD, Captain America 45 → 50").
var reRoleLabelLead = regexp.MustCompile(`^[A-Z]{3,}( [A-Z]{3,})*, `)

// Rules lists every rule with what it means (report headings).
var Rules = []struct{ ID, What string }{
	{RCardGameplay, "30-second card rows are gameplay (balance or content), never trailers, store, events, esports, videos or news"},
	{RMoveGameplay, "every Next Move comes from a gameplay item"},
	{RMoveVerb, "every Next Move starts with an action verb"},
	{RBlockType, "every story on the Catch Up screen, in every block, is the kind that block allows (as rendered)"},
	{RMetaEmpty, "the game has a Meta tab, or says why not"},
	{RCardNumber, "every card row about a change names it with a number"},
	{RHeading, "no section heading (Old/New, Dev Comment, Table of contents) is shown as a change"},
	{RCountRows, `a header that says "N new" has Catch Up rows`},
	{RExpired, "no event that has already happened is shown as upcoming"},
	{RLatestPatch, "the latest patch is the newest patch-typed story"},
	{RWrongGame, "no story is about a sibling game or another edition"},
	{RCardCopies, "the card never repeats a line from another tab word for word"},
	{RDupSentence, "no sentence appears twice on one screen"},
	{REntity, "no HTML entity (&#39;, &amp;) on any screen"},
	{RChangeNamed, "every ▲/▼ change names what changed; no equal numbers, tallies or teasers"},
	{RUpdateFirst, "Discover's first block is the latest update when the game has one"},
	{RBlankPage, `a game whose sources answered shows its latest posts (dated), never a bare "All caught up"`},
	{RStable, "three new creator videos never remove the latest update card or a Coming up row"},
	{RChipSource, "every search suggestion chip comes from an article's title (or the genre list), never a video's"},
	{RSeries, "a channel's recurring series (same title but for dates and numbers) appears once in Watch"},
	{RPCRelease, "the playable PC catalog (search, Discover, Build Lab, site pages) holds only games out on PC"},
	{RCheat, "no video or story on any tab promotes cheats, hacks, aimbots, spoofers, injectors or cheat devices"},
	{RAdult, "no video or story on any tab is adult, sexual or fetish content (NSFW, vore, porn, nude mods)"},
	{RPickName, "no creator build pick is a single ordinary word of the game's own text (\"Weapon\", \"Choosing\")"},
	{RLiveTooSoon, "no Coming up item reads \"Live\" before its stated start time"},
	{REdition, "no video is about another edition of the game (Mobile, Console Edition, BGMI)"},
}

// Stable (R21, QA v0.94.8-RC2): the same items with three new creator
// videos must keep the latest update card and every Coming up row. Dark
// Souls Remastered's last patch post left the page when three new videos
// arrived; Frostpunk 2's started expansion left Coming up.
func Stable(key string, before, after briefing.Briefing, now time.Time) []Finding {
	var out []Finding
	if p := before.TopPatch(); p != nil && after.TopPatch() == nil {
		out = append(out, Finding{Rule: RStable, Game: key, Detail: fmt.Sprintf("latest update %q leaves when 3 videos arrive", clip(p.Title))})
	}
	have := map[string]bool{}
	for _, u := range briefing.ComingUp(after, now) {
		have[u.Name] = true
	}
	for _, u := range briefing.ComingUp(before, now) {
		if !have[u.Name] {
			out = append(out, Finding{Rule: RStable, Game: key, Detail: fmt.Sprintf("Coming up %q leaves when 3 videos arrive", clip(u.Name))})
		}
	}
	return out
}

// NewVideos: three fresh creator videos naming the game (for Stable).
func NewVideos(name string, now time.Time) []sources.Item {
	var out []sources.Item
	for i, t := range []string{name + " beginner guide: best build and tips explained", name + " boss guide: how to beat every boss", name + " tier list explained"} {
		out = append(out, sources.Item{ID: fmt.Sprintf("yts:r21-%d", i), Title: t, URL: fmt.Sprintf("https://www.youtube.com/watch?v=r21x%d", i),
			Source: fmt.Sprintf("Creator%d", i), Publisher: "YouTube", Category: "video", Kind: "video", Role: "creator", Published: now.Add(-time.Duration(2+i) * time.Hour), Views: 50000})
	}
	return out
}

// Finding is one rule broken on one game.
type Finding struct {
	Rule   string `json:"rule"`
	Game   string `json:"game"`
	Detail string `json:"detail"`
}

// Result is one game's check.
type Result struct {
	Key      string    `json:"key"`
	Name     string    `json:"name"`
	Stories  int       `json:"stories"`
	Card     []string  `json:"card"`
	Moves    []string  `json:"moves"`
	Tabs     []string  `json:"tabs"`
	Findings []Finding `json:"findings"`
}

// Check runs every rule on one game's briefing.
func Check(cat *catalog.Catalog, key string, b briefing.Briefing, now time.Time) Result {
	r := Result{Key: key, Name: b.GameName, Stories: len(b.Stories)}
	add := func(rule, f string, a ...any) {
		r.Findings = append(r.Findings, Finding{Rule: rule, Game: key, Detail: fmt.Sprintf(f, a...)})
	}
	// R29 (QA v0.95.1-RC1: a "Black Ops 7 Cheats | ... Full Setup Guide"
	// video on Call of Duty's Meta tab, Rust cheat videos on Watch).
	// R31 (QA v0.95.2-RC3: WoW Forever "Choosing", Warframe "Weapon").
	for _, pk := range briefing.MetaFor(b).Picks {
		if f := strings.Fields(pk.Name); pk.Evidence == briefing.EvCreator && len(f) == 1 && b.LowerWords[strings.ToLower(pk.Name)] {
			add(RPickName, "creator pick %q is an ordinary word here", pk.Name)
		}
	}
	// R32 (QA v0.95.2-RC3: Diablo III's event "Live" hours before 4 p.m. PST).
	for _, u := range briefing.ComingUp(b, now) {
		if !u.StartAt.IsZero() && now.Before(u.StartAt) && strings.HasPrefix(u.When(now), "Live") {
			add(RLiveTooSoon, "%q reads Live before %s", clip(u.Name), u.StartAt.Format(time.RFC3339))
		}
	}
	for _, list := range [][]briefing.Story{b.Stories, b.TopVideos, b.StillOpen, b.SincePatches} {
		for _, s := range list {
			if intel.CheatPromo(s.Title, s.Channel+" "+s.Source) {
				add(RCheat, "%q (%s)", s.Title, s.Source)
			}
			if intel.AdultContent(s.Title, s.Channel+" "+s.Source) {
				add(RAdult, "%q (%s)", s.Title, s.Source)
			}
			if briefing.OtherEdition(s.Item, b.GameName) {
				add(REdition, "%q (%s)", s.Title, s.Source)
			}
		}
	}
	// R22 (QA v0.94.9-RC1: GTA V's chips "sheru bhai", "bangla gameplay",
	// "franklin shinchan" came from roleplay video titles).
	for _, f := range ChipSources(b) {
		add(RChipSource, "%s", f)
	}
	// R26 (QA v0.94.9-RC2: BG Fox Gaming's daily series twice in a row).
	series := map[string]string{}
	for _, v := range b.TopVideos {
		if s := briefing.SeriesStem(v.Title); s != "" && v.Source != "" {
			k := strings.ToLower(v.Source) + "|" + s
			if first, ok := series[k]; ok {
				add(RSeries, "%s posted %q and %q: one series", v.Source, first, v.Title)
				continue
			}
			series[k] = v.Title
		}
	}
	story := func(i int) (briefing.Story, bool) {
		if i == briefing.PatchIndex {
			if b.LatestPatch != nil {
				return *b.LatestPatch, true
			}
			return briefing.Story{}, false
		}
		if i >= 0 && i < len(b.Stories) {
			return b.Stories[i], true
		}
		return briefing.Story{}, false
	}
	plan := briefing.Compose(b, now)
	// R16 (QA v0.94.7-RC1): Dark Souls Remastered, Titanfall 2 and Sekiro
	// had Steam posts, all older than three years, and a bare page.
	if b.Subtitle == briefing.SubtitleCaughtUp && len(b.Stories) == 0 && b.LatestPatch == nil {
		add(RBlankPage, "%q with no story", b.Subtitle)
	}

	// R1, R3, R4 on the card.
	for _, row := range plan.CatchUp {
		line := strings.TrimSpace(row.Text)
		r.Card = append(r.Card, line)
		s, ok := story(row.Index)
		if !ok {
			continue // a row AFKed wrote from data (a module), not from a story
		}
		if !briefing.Gameplay(s) { // the app's own rule, not a stricter copy
			add(RCardGameplay, "%s row from a %s item: %q", row.Kind, intel.TypeOf(s.Item), clip(s.Title))
		}
		if row.Kind != "latest" && intel.TypeOf(s.Item) == intel.TypeBalance && !reNumber.MatchString(line+" "+strings.Join(row.Detail, " ")) {
			add(RCardNumber, "%q", clip(line))
		}
	}
	for _, mv := range plan.NextMove {
		text := strings.TrimSpace(strings.TrimSpace(mv.Verb + " " + mv.Text))
		r.Moves = append(r.Moves, text)
		if !reVerb.MatchString(text) {
			add(RMoveVerb, "%q", clip(text))
		}
		if s, ok := story(mv.Index); ok {
			if !briefing.MoveOK(s) {
				add(RMoveGameplay, "from a %s item: %q", intel.TypeOf(s.Item), clip(s.Title))
			}
		}
	}

	// R4: the latest patch is the newest balance-typed story.
	if b.LatestPatch != nil {
		for _, s := range b.Stories {
			if intel.TypeOf(s.Item) == intel.TypeBalance && s.Published.Sub(b.LatestPatch.Published) > 36*time.Hour {
				add(RLatestPatch, "latest is %q (%s) but %q (%s) is newer", clip(b.LatestPatch.Title), day(b.LatestPatch.Published), clip(s.Title), day(s.Published))
				break
			}
		}
	}

	// R5: stories about a sibling or another edition: the first game a
	// headline names is its subject; a headline that names no game is
	// about what its body (summary start + highlights) names.
	if g := cat.LookupKey(cat.Canonical(key)); g != nil {
		own, other := sources.GameTermsForKey(cat, g, key)
		var sib, mine []string
		for _, o := range other {
			switch {
			case strings.HasPrefix(o, sources.SiblingMark):
				sib = append(sib, strings.TrimPrefix(o, sources.SiblingMark))
			case strings.HasPrefix(o, sources.OwnMark):
				mine = append(mine, strings.TrimPrefix(o, sources.OwnMark))
			}
		}
		mine = append(mine, own...)
		for _, s := range b.Stories {
			if n := sources.LeadsWithSibling(s.Title, mine, sib); n != "" {
				add(RWrongGame, "%q is about %q", clip(s.Title), n)
				continue
			}
			if !sources.MentionsAny(s.Title, mine) && !sources.MentionsAny(s.Title, sib) { // the headline names no game
				body := first(s.Summary, 300) + " " + strings.Join(s.Highlights, " ")
				if n := namedSibling(body, sib, mine); n != "" {
					add(RWrongGame, "%q: its text is about %q", clip(s.Title), n)
				}
			}
		}
	}

	// Screens: tabs, header counts, Meta, duplicates.
	screens := layout.Render(b, now)
	// R10 (founder, 2026-12-16): the latest update comes first.
	// v0.93.9: every game, "No patch feed for <game> yet" when no source
	// has one (QA acceptance 1).
	if len(screens) > 0 && len(b.Stories)+len(b.Announced) > 0 {
		lp, first := -1, -1
		for i, l := range screens[0].Content {
			if (strings.HasPrefix(l, "Latest patch · ") || strings.HasPrefix(l, "Latest update")) && lp < 0 {
				lp = i
			}
			if first < 0 && (l == "Coming up" || l == "While you were AFK" || l == "From the archive" || strings.HasPrefix(l, "Nothing to catch up") || strings.HasPrefix(l, "No balance changes") || strings.HasPrefix(l, "New: ")) {
				first = i
			}
		}
		if lp < 0 || (first >= 0 && first < lp) {
			what := "no patch feed"
			if p := b.TopPatch(); p != nil {
				what = clip(p.Title)
			}
			add(RUpdateFirst, "Discover: the latest update (%q) isn't the first block", what)
		}
		// "No patch feed" while Coming up shows the developer's own item
		// as started is a contradiction (QA v0.94.8-RC1: Diablo III's
		// Season 41, started Dec 18, under "No patch feed for Diablo III").
		noFeed := false
		for _, l := range screens[0].Content {
			if strings.HasPrefix(l, "No patch feed for ") || strings.HasPrefix(l, "No "+b.GameName+" patch notes in") {
				noFeed = true
			}
		}
		if noFeed {
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			for _, u := range briefing.ComingUp(b, now) {
				if !u.Reported && !u.Start.After(today) && (u.StartAt.IsZero() || !now.Before(u.StartAt)) {
					add(RUpdateFirst, "Discover says no patch feed while Coming up shows the developer's %q as started", clip(u.Name))
					break
				}
			}
		}
	}
	var shown strings.Builder // everything on every screen
	for _, sc := range screens {
		shown.WriteString(strings.Join(sc.Content, " ") + "\n")
		for _, l := range sc.Content {
			if m := reEntity.FindString(l); m != "" {
				add(REntity, "%s: %q in %q", sc.Tab.Label, m, clip(l))
			}
			if t, ok := strings.CutPrefix(l, "▲ "); ok || strings.HasPrefix(l, "▼ ") {
				if !ok {
					t = strings.TrimPrefix(l, "▼ ")
				}
				if !briefing.ChangeLineOK(t) || reUnnamedChange.MatchString(t) || reRoleLabelLead.MatchString(t) {
					add(RChangeNamed, "%s: %q", sc.Tab.Label, clip(l))
				}
			}
			if reHeading.MatchString(l) {
				add(RHeading, "%s: %q", sc.Tab.Label, clip(l))
			}
		}
	}
	all := strings.ToLower(strings.Join(strings.Fields(shown.String()), " "))
	for _, s := range b.Stories {
		if briefing.Expired(s, now) && len(s.Title) > 12 && strings.Contains(all, strings.ToLower(strings.Join(strings.Fields(first(s.Title, 40)), " "))) {
			add(RExpired, "shown: %q (%s)", clip(s.Title), day(s.Published))
		}
	}
	// R1 as the player sees it (v0.92 QA, 2026-12-15: the gate said 0
	// while Valorant's Don't Miss Out showed a trailer and OW2's topic
	// module a trailer): split the Catch Up screen into its blocks and
	// check every story shown in each.
	for _, sc := range screens {
		if sc.Tab.ID == 0 {
			all := append([]briefing.Story(nil), b.Stories...)
			for _, lib := range b.Library { // established rows (guides, meta) are shown too
				all = append(all, lib...)
			}
			own := map[string]bool{}
			for _, row := range plan.CatchUp {
				if st, ok := story(row.Index); ok {
					own[st.Title] = true
				}
			}
			top := map[string]bool{}
			for _, row := range briefing.TopRows(b, plan) {
				if st, ok := story(row.Index); ok {
					top[st.Title] = true
				}
			}
			for _, f := range CheckCatchUpTop(sc.Content, b.GameName, all, now, own, top) {
				f.Game = key
				r.Findings = append(r.Findings, f)
			}
		}
	}

	// The meta page is found by its route, whatever the game's menu calls
	// it ("Meta Decks", "Builds & Talents"). A game whose menu has no meta
	// page (Minecraft, GTA, Roblox: capability N) has nothing to cover
	// (adaptive menus spec R2, 2026-12-15).
	hasMeta, metaPage := false, false
	var tabLines []string // lines of the tabs other than Catch Up
	for _, sc := range screens {
		r.Tabs = append(r.Tabs, sc.Tab.Label)
		if sc.Tab.ID == layout.MetaTabID() {
			metaPage = true
			hasMeta = !reMetaEmpty.MatchString(strings.Join(sc.Content, " "))
		}
		if sc.Tab.ID != 0 {
			tabLines = append(tabLines, sc.Content...)
		}
		for _, d := range dupSentences(sc.Content) {
			// With the lines around each copy, so a live-only duplicate can
			// be traced from the CI log (2026-12-15, Rocket League).
			add(RDupSentence, "%s: %q%s", sc.Tab.Label, clip(d), dupContext(sc.Content, d))
		}
		if sc.Tab.ID == 0 {
			for _, h := range sc.Header {
				q, _ := b.QuietState(plan, now)
				if m := reNewCount.FindStringSubmatch(h); m != nil && m[1] != "0" && len(plan.CatchUp) == 0 && q == briefing.QuietNone {
					add(RCountRows, "header %q, no Catch Up rows", h)
				}
			}
		}
	}
	if metaPage && !hasMeta && len(b.Stories) > 0 {
		add(RMetaEmpty, "Meta is empty (%d stories)", len(b.Stories))
	}
	for _, c := range r.Card {
		for _, l := range tabLines {
			if overlap(c, l) > 0.8 && len(tokens(c)) >= 5 {
				add(RCardCopies, "%q ≈ %q", clip(c), clip(l))
				break
			}
		}
	}
	sort.SliceStable(r.Findings, func(i, j int) bool { return r.Findings[i].Rule < r.Findings[j].Rule })
	return r
}

// CheckCatchUp checks every story shown in each block of a rendered
// Catch Up screen against that block's rule (R1).
//
// cardOwn, when not nil, names the stories the card's rows come from: a
// title quoted inside a row (a related link) isn't a row of its own.
func CheckCatchUp(lines []string, game string, stories []briefing.Story, now time.Time, cardOwn map[string]bool) []Finding {
	return CheckCatchUpTop(lines, game, stories, now, cardOwn, nil)
}

// CheckCatchUpTop is CheckCatchUp with the card's fallback rows: when
// nothing gameplay is new, "While you were AFK" shows the top 3 other
// stories (founder, 2026-12-15). Those rows may be news, events or
// content, never trailers, videos, store posts, esports or platform posts.
func CheckCatchUpTop(lines []string, game string, stories []briefing.Story, now time.Time, cardOwn, top map[string]bool) []Finding {
	var out []Finding
	for _, bl := range blocks(lines, game) {
		text := norm(strings.Join(bl.lines, " "))
		var hit []briefing.Story
		var keys []string
		for _, s := range stories {
			if key := norm(first(s.Title, 38)); len(key) >= 14 && strings.Contains(text, key) {
				hit, keys = append(hit, s), append(keys, key)
			}
		}
		for i, s := range hit {
			inside := false // "Dungeon Dynamics" (a Short) inside "Blizzard Posts Dungeon Dynamics Video: …"
			for j, k := range keys {
				if j != i && len(k) > len(keys[i]) && strings.Contains(k, keys[i]) {
					inside = true
				}
			}
			if inside {
				continue
			}
			ok := true
			switch bl.name {
			case "card":
				if top[s.Title] {
					ok = briefing.TopRowOK(s, game)
					break
				}
				if cardOwn != nil && !cardOwn[s.Title] {
					continue
				}
				ok = briefing.Gameplay(s) || s.Section == intel.Health // an outage or exploit warning is news to act on
			case "move":
				ok = briefing.MoveOK(s)
			case "dontmiss":
				ok = briefing.TimeBound(s, now)
			case "topic":
				switch intel.TypeOf(s.Item) {
				case intel.TypeTrailer, intel.TypeVideo, intel.TypeStore, intel.TypePlatform:
					ok = false
				}
			}
			if !ok {
				d := fmt.Sprintf("%s: %s item %q", bl.name, intel.TypeOf(s.Item), clip(s.Title))
				if bl.name == "move" {
					// Say what the block shows and what the story is, so a
					// finding on live data can be traced without the data.
					d += fmt.Sprintf(" [section %v, source %s, block: %q]", s.Section, s.Source, clipN(strings.Join(bl.lines, " | "), 400))
				}
				out = append(out, Finding{Rule: RBlockType, Detail: d})
			}
		}
	}
	return out
}

type block struct {
	name  string
	lines []string
}

// blocks splits the Discover screen by its block headings ("While you
// were AFK" is the catch-up card since D29; "Coming up" sits above it).
func blocks(lines []string, game string) []block {
	out := []block{{name: "top"}}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		name := ""
		switch {
		case strings.HasPrefix(t, "The 30-second catch-up"), t == "While you were AFK", t == "From the archive":
			name = "card"
		case t == "Coming up":
			name = "coming"
		case t == "Your Next Move":
			name = "move"
		case strings.HasPrefix(t, "Don't Miss Out"), strings.HasPrefix(t, "Don’t Miss Out"):
			name = "dontmiss"
		case t == "For "+game:
			name = "topic"
		case strings.HasPrefix(t, "Worth Watching"):
			name = "watch"
		case t == "Patches & developer news":
			// What's New folded into Discover: the topic rule (no trailers,
			// videos, store or platform posts). Its own block since the
			// Worth Watching card left Discover (QA v0.94.4), or the fold
			// was read as part of "Your Next Move".
			name = "topic"
		case t == "Featured Build", t == "Featured Loadout":
			// Its own block (CI, v0.94.7 RC6: PoE 2's featured build guide
			// "How to unlock all six Charm slots…" was read as part of "Your
			// Next Move", the block above it).
			name = "other"
		case strings.HasPrefix(t, "Everything else for"), t == "Community", t == "Don't Waste Your Time", t == "Opportunity Radar", t == "Trending in the Community", strings.HasPrefix(t, "Still useful for"), strings.HasPrefix(t, "Top picks"):
			name = "other"
		case strings.HasPrefix(t, "You're caught up"), strings.HasPrefix(t, "Briefing complete"):
			name = "end"
		}
		if name != "" {
			out = append(out, block{name: name})
			continue
		}
		out[len(out)-1].lines = append(out[len(out)-1].lines, t)
	}
	return out
}

func norm(s string) string { return strings.Join(tokens(s), " ") }

func wordAt(text, w string) int {
	if w == "" {
		return -1
	}
	re, err := regexp.Compile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(w) + `($|[^\pL\pN])`)
	if err != nil {
		return -1
	}
	if m := re.FindStringIndex(text); m != nil {
		return m[0]
	}
	return -1
}

// namedSibling returns the sibling the text names when it doesn't name this
// game too ("" otherwise).
func namedSibling(text string, sib, own []string) string {
	stripped := text
	for _, s := range sib { // "Slay the Spire 2" contains "Slay the Spire"
		stripped = replaceWord(stripped, s)
	}
	for _, s := range sib {
		if s == "" || !hasWord(text, s) {
			continue
		}
		for _, o := range own {
			if o != "" && hasWord(stripped, o) {
				return ""
			}
		}
		return s
	}
	return ""
}

func hasWord(text, w string) bool {
	re, err := regexp.Compile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(w) + `($|[^\pL\pN])`)
	return err == nil && re.MatchString(text)
}

func replaceWord(text, w string) string {
	if w == "" {
		return text
	}
	re, err := regexp.Compile(`(?i)` + regexp.QuoteMeta(w))
	if err != nil {
		return text
	}
	return re.ReplaceAllString(text, " ")
}

// dupSentences: sentences of 6+ words that appear twice on one screen.
func dupSentences(lines []string) []string {
	seen := map[string]int{}
	var out []string
	for _, s := range reSentence.Split(strings.Join(lines, " "), -1) {
		s = strings.TrimSpace(s)
		k := strings.ToLower(strings.Join(tokens(s), " "))
		if len(tokens(s)) < 6 {
			continue
		}
		seen[k]++
		if seen[k] == 2 {
			out = append(out, s)
		}
	}
	return out
}

func tokens(s string) []string { return reToken.FindAllString(strings.ToLower(s), -1) }

// overlap: share of a's tokens found, in order-free fashion, in b.
func overlap(a, b string) float64 {
	ta, tb := tokens(a), tokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	in := map[string]int{}
	for _, t := range tb {
		in[t]++
	}
	n := 0
	for _, t := range ta {
		if in[t] > 0 {
			in[t]--
			n++
		}
	}
	return float64(n) / float64(len(ta))
}

func clipN(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 90 {
		return string(r[:89]) + "…"
	}
	return s
}

func first(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func day(t time.Time) string { return t.Format("Jan 2") }

var (
	reNumber    = regexp.MustCompile(`\d`)
	reVerb      = regexp.MustCompile(`(?i)^(play|try|claim|grab|farm|run|queue|test|build|pick|switch|swap|craft|level|unlock|complete|finish|redeem|use|equip|learn|practice|check|update|reroll|respec|join|spend|save|buy|collect|watch|read|plan|prepare|push|climb|hunt|explore|clear|ban|counter|abuse|avoid|skip|stack|level|re-?run|go|get|take|start|open|visit|attempt|beat|catch)\b`)
	reHeading   = regexp.MustCompile(`(?i)(^|[:▲▼•·◇+,]\s*)(dev(eloper)? comments?|designer'?s? notes?)\s*:|\b(minion|card|hero|battlegrounds|weapon|agent|champion|legend) updates:\s*(old|new|dev comment)\b|\bremoved:\s*dev comment\b|\btable of contents\b|\bread the full (announcement|patch notes) here\b|^(buff|nerf|change)s?:\s*(table of contents|read the full)`)
	reEntity    = regexp.MustCompile(`&(#\d+|#x[0-9a-fA-F]+|amp|lt|gt|quot|apos|nbsp|rsquo|lsquo|ldquo|rdquo|mdash|ndash|hellip);`)
	reMetaEmpty = regexp.MustCompile(`(?i)\bno meta content\b`)
	reNewCount  = regexp.MustCompile(`(?i)\b(\d+) new (stor(y|ies)|updates?|things?)\b`)
	reSentence  = regexp.MustCompile(`[.!?]\s+|\n`)
	reToken     = regexp.MustCompile(`[\pL\pN]+`)
)

// dupContext: the two lines before each line that starts the duplicate.
func dupContext(lines []string, d string) string {
	key := norm(first(d, 30))
	var b strings.Builder
	for i, l := range lines {
		if key != "" && strings.Contains(norm(l), key) {
			lo := i - 2
			if lo < 0 {
				lo = 0
			}
			b.WriteString(" | at: " + clip(strings.Join(lines[lo:i+1], " / ")))
		}
	}
	return b.String()
}

// ChipSources (R22): the search chips no article title backs.
func ChipSources(b briefing.Briefing) []string {
	genre := map[string]bool{}
	for _, s := range briefing.SearchSuggestions(b.Tags) {
		genre[s] = true
	}
	var titles []string
	for _, st := range append(append([]briefing.Story{}, b.Stories...), b.Refs()...) {
		if !briefing.IsVideoStory(st) {
			// The words as SuggestionsFor splits them ("Arcane: Mage" → "arcane mage").
			w := strings.FieldsFunc(strings.ToLower(st.Title), func(r rune) bool {
				return !(r == '-' || r == '\'' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z')
			})
			for i := range w {
				w[i] = strings.Trim(w[i], "-'")
			}
			titles = append(titles, " "+strings.Join(w, " ")+" ")
		}
	}
	var out []string
	for _, c := range briefing.SuggestionsFor(b) {
		if genre[c] {
			continue
		}
		ok := false
		for _, t := range titles {
			if strings.Contains(t, " "+c+" ") {
				ok = true
				break
			}
		}
		if !ok {
			out = append(out, fmt.Sprintf("chip %q is in no article title", c))
		}
	}
	return out
}

// CatalogFindings: catalog-wide rules, checked once per run (R27, QA
// v0.95.0: GTA VI, PS5 and Xbox only, was listed as a PC game to open).
func CatalogFindings(cat *catalog.Catalog) []Finding {
	var out []Finding
	for _, p := range cat.PCProblems() {
		out = append(out, Finding{Rule: RPCRelease, Game: "catalog", Detail: p})
	}
	return out
}
