package briefing

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Intelligence Engine 2.0, Phase 1 (docs/proposals/intelligence-2.md): one
// plan for the top of the Overview, so a player sees the top development
// in ten seconds and the essentials in thirty, and every story appears
// once on the page.
//
//	Alert     a confirmed outage or major issue (only then)
//	CatchUp   3–5 takeaways, the most important first
//	NextMove  one ranked list of things to do (replaces Before You Play,
//	          Opportunity Radar and What to Try Today at the top)
//	Used      story indices already shown, for the modules below
//
// Built from the briefing already in memory: changing depth or redrawing
// never fetches anything.

// Impact is how a row is coloured and labelled (always with text, never
// colour alone).
type Impact string

const (
	ImpactFavorable   Impact = "favorable"   // a buff, a new reward
	ImpactUnfavorable Impact = "unfavorable" // a nerf, something removed
	ImpactUrgent      Impact = "urgent"      // ends soon, outage, maintenance
	ImpactConfirmed   Impact = "confirmed"   // official or confirmed by 2+ outlets
	ImpactInfo        Impact = "info"        // everything else
)

// PatchIndex is the CatchRow.Index of the latest patch (the reader's
// "Full patch notes" index).
const PatchIndex = -1

// CatchRow is one 30-second catch-up row. Text leads with the conclusion;
// Why and Do appear when the row is expanded (progressive disclosure).
type CatchRow struct {
	Kind   string // patch | meta | event | health | edge | coming | dev | guide | discovery | community | video
	Text   string
	Why    string
	Do     string
	Impact Impact
	Label  string // text label for the impact ("Buff", "Ends in 2 days", "Official")
	Source string
	Index  int // story index (PatchIndex for the latest patch)
	Detail []string
	// Article: from a media outlet. It names its source and opens on the
	// outlet's page; AFKed doesn't summarize its contents.
	Article bool
	// Pinned: about a value the player pinned (a WoW class).
	Pinned bool
}

// Action is one "Your Next Move" row.
type Action struct {
	Verb   string // Claim | Try | Farm | Explore | Watch | Test
	Text   string
	Why    string
	Source string
	Ends   time.Time // verified end (zero = unknown: no countdown)
	Index  int
	// Article: see CatchRow.Article.
	Article bool
}

// Plan is the composed top of the Overview.
type Plan struct {
	Alert    *CatchRow
	CatchUp  []CatchRow
	NextMove []Action
	Used     map[int]bool // story indices shown above (PatchIndex included)
}

// Has reports whether index i is already on the page.
func (p Plan) Has(i int) bool { return p.Used[i] }

var reAlert = regexp.MustCompile(`(?i)\b(outage|servers? (are )?down|down for|maintenance|downtime|login (issues|problems)|can'?t (log ?in|connect)|disconnect(s|ing|ions)?|crash(es|ing)? on launch|game-?breaking|critical (bug|issue)|rollback|disabled|known issue)`)

const (
	// The card is a strict TL;DR: three lines at most (v0.90 test, B69,
	// 2026-12-14: 26 of 30 cards repeated the rows below them). The rest
	// is in the game's topics and What's New.
	catchMax = 3
	// catchStretch: the most lines, used only for more gameplay changes.
	catchStretch = 3
	moveMax      = 3
	urgentFor    = 72 * time.Hour
)

// Compose builds the plan. Pure: same briefing and time, same plan.
func Compose(b Briefing, now time.Time) Plan {
	p := Plan{Used: map[int]bool{}}
	pins := b.IntelPrefs.Pins
	// Classes aren't pinned any more (founder, 2026-12-13: "let it just
	// auto show the classes, make it less busy there like they're all
	// pinned"): every class shows, in the order the changes matter. Pins
	// that choose what a game shows (Call of Duty's titles) still apply.
	if b.Intel == nil || b.Intel.Pins == nil || !b.Intel.Pins.Filter {
		pins = nil
	}
	use := func(i int) { p.Used[i] = true }

	// 1. Critical alert: a confirmed (official or 2+ outlets) health story
	// that's still current. A player report alone never raises an alert.
	for i, s := range b.Stories {
		if s.Sponsored || s.Section != intel.Health || s.Confidence < intel.Confirmed {
			continue
		}
		if !reAlert.MatchString(s.Title+" "+strings.Join(s.Highlights, " ")) || (!s.Ends.IsZero() && s.Ends.Before(now)) || intel.StaleNotice(s.Title, s.Summary, s.Published, s.Ends, now) {
			continue
		}
		r := CatchRow{Kind: "health", Text: s.Line(), Impact: ImpactUrgent, Label: "Heads-up", Source: articleSource(s), Article: s.IsArticle(), Index: i}
		p.Alert = &r
		use(i)
		break
	}

	// Another title's post (kept for the update card, Patch Notes and the
	// menu, D27) is never a catch-up row when the player chose titles (QA
	// v0.94.3: Black Ops 7 chosen, a Modern Warfare 4 article shown).
	for i, s := range b.Stories {
		if s.OtherTitle {
			use(i)
		}
	}

	// 2. The latest patch, when it's new to this player: the conclusion
	// (counts and the single biggest sized change), details on expand.
	if b.LatestPatch != nil && b.LatestPatchNew {
		if r, ok := patchRow(b, now, pins...); ok {
			p.CatchUp = append(p.CatchUp, r)
			use(PatchIndex)
			for i, s := range b.Stories {
				if isLatestPatch(b, s) {
					use(i) // the same patch as a story: shown once
				}
			}
		}
	}

	// 3. The AFKed Edge (already the strongest single discovery).
	if e := b.Edge; e != nil && !p.Used[e.Index] && !b.IntelClaims(e.Story) && cardOK(e.Story, now) {
		r := CatchRow{Kind: "edge", Text: e.Headline, Do: keepDo(e.Do), Source: articleSource(e.Story), Article: e.Story.IsArticle(), Index: e.Index}
		// A change story says its changes, as every other row does (founder,
		// 2026-12-12: the Dec 11 hotfixes row was its headline only).
		if d := DistillStory(e.Story, pins...); d != "" {
			r.Text = d
			r.Detail = append(r.Detail, notSaid(r.Text, sizedLines(e.Story))...)
		} else if cs := StorySummary(e.Story, pins...); cs != "" {
			r.Text = cs
		}
		r.Impact, r.Label = impactOf(e.Story, now)
		if e.What != "" && e.What != e.Headline {
			r.Detail = append(r.Detail, e.What)
		}
		for _, kv := range e.Stats {
			if len(r.Detail) < 3 && kv[0] != "" && kv[1] != "" {
				r.Detail = append(r.Detail, kv[0]+": "+kv[1])
			}
		}
		fillDetail(b, &r, e.Story, now)
		labelTitle(b, &r, e.Story)
		p.CatchUp = append(p.CatchUp, r)
		use(e.Index)
	}

	// 4. The rest, by score, one per section for variety, until 3–5 rows.
	type cand struct {
		s   Story
		idx int
	}
	var cs []cand
	// A tournament's result replaces its previews and schedule (content
	// audit 2026-12-14 P0-2, CS2: "Playoffs at the PGL Singapore Major" led
	// after FURIA had won it).
	var lastResult time.Time
	for _, s := range b.Stories {
		if intel.IsEsportsResult(s.Title) && s.Published.After(lastResult) {
			lastResult = s.Published
		}
	}
	for i, s := range b.Stories {
		if p.Used[i] || !catchable(b, s, now) {
			continue
		}
		if !lastResult.IsZero() && !intel.IsEsportsResult(s.Title) && s.Published.Before(lastResult) && (reEsports.MatchString(s.Title) || reScheduled.MatchString(s.Title)) && importanceIn(b, s) != ImportanceChange {
			continue
		}
		if !lastResult.IsZero() && intel.IsEsportsResult(s.Title) && s.Published.Before(lastResult.Add(-time.Hour)) {
			continue // the semi-final after the final
		}
		cs = append(cs, cand{s, i})
	}
	// What matters most to a player first (founder, 2026-12-12: "in the
	// summaries we are just trying to find what is important"): gameplay
	// changes, then new content, then guides and finds; corporate news
	// last. Within a tier, the engine's rank.
	sort.SliceStable(cs, func(i, j int) bool {
		ti, tj := importanceIn(b, cs[i].s), importanceIn(b, cs[j].s)
		if ti != tj {
			return ti > tj
		}
		// Pinned (a WoW class the player pinned) first within a tier.
		if pi, pj := StoryPin(cs[i].s, pins) != "", StoryPin(cs[j].s, pins) != ""; pi != pj {
			return pi
		}
		return rank(cs[i].s, now) > rank(cs[j].s, now)
	})
	per := map[intel.Section]bool{}
	for _, r := range p.CatchUp {
		if r.Kind == "edge" {
			per[b.Stories[r.Index].Section] = true
		}
	}
	seen := map[string]bool{}
	seenSkel := map[string]bool{}
	nSec := map[intel.Section]int{}
	for _, r := range p.CatchUp {
		if r.Index >= 0 && r.Index < len(b.Stories) {
			nSec[b.Stories[r.Index].Section]++
		}
	}
	// Importance order, at most two stories from one section on the first
	// pass (a third raid nerf doesn't push out the new mode); the second
	// pass fills what's left. Corporate news only fills an empty screen.
	for pass := 0; pass < 2; pass++ {
		for _, c := range cs {
			// 3–5 lines; up to 7 when there are more real changes to say
			// (founder, 2026-12-12: "if it cant condense the relevant changes
			// into that constraint it can increase the lines").
			if len(p.CatchUp) >= catchStretch || (len(p.CatchUp) >= catchMax && importanceIn(b, c.s) != ImportanceChange) {
				continue
			}
			if p.Used[c.idx] || (pass == 0 && nSec[c.s.Section] >= 2) {
				continue
			}
			if Importance(c.s) == ImportanceAside {
				continue // asides never take a catch-up slot (an empty catch-up beats filler)
			}
			if !cardOK(c.s, now) {
				continue // a hidden spoiler, a title that says nothing, or a date already passed
			}
			if sk := skeleton(c.s.Title); seenSkel[sk] && len(changeKeys(c.s.Facts, nameWords(b.GameName))) == 0 {
				continue // "PGC 2026: Survival Stage Day 4 is LIVE!" after Day 5
			} else {
				seenSkel[sk] = true
			}
			if p.Used[PatchIndex] && b.Version != "" && strings.Contains(strings.ToLower(c.s.Title), strings.ToLower(b.Version)) && (c.s.Section == intel.Dev || c.s.Section == intel.Updates) {
				continue // the patch row already says it
			}
			line := CatchLine(c.s, pins...)
			// The catch-up sums up; the sized list is the detail (founder,
			// 2026-12-12: "rather than effectively summarizing, it was just
			// shortening it").
			distilled := DistillStory(c.s, pins...)
			if distilled != "" && (strings.HasPrefix(line, "▲") || strings.HasPrefix(line, "▼") || reGameplayChange.MatchString(c.s.Title)) {
				line = distilled
			} else {
				distilled = ""
			}
			if reBareUpdate.MatchString(line) {
				continue // "Counter-Strike 2 Update" says nothing
			}
			if c.s.Section == intel.Events {
				if e := c.s.EndsIn(now); e != "" {
					line = e + ": " + line
				}
			}
			k := normKey(line)
			if seen[k] {
				continue
			}
			// A summary whose every part an earlier row already said adds
			// nothing ("Easier: Barrow Deeps" after "Easier: Barrow Deeps
			// and Hyjal Summit"; said once).
			if distilled != "" && saidBy(distilled, p.CatchUp) {
				continue
			}
			seen[k] = true
			per[c.s.Section] = true
			nSec[c.s.Section]++
			r := CatchRow{Kind: kindOf(c.s), Text: line, Do: doFor(c.s, now), Source: articleSource(c.s), Article: c.s.IsArticle(), Index: c.idx}
			r.Impact, r.Label = impactOf(c.s, now)
			if reRaidOnly.MatchString(line) {
				r.Label = "Raid tuning" // easier for players, not a class nerf
			}
			if pin := StoryPin(c.s, pins); pin != "" {
				r.Label += " · " + pin // "Buff · Mage"
				r.Pinned = true
			}
			labelTitle(b, &r, c.s)
			if distilled != "" {
				r.Detail = append(r.Detail, notSaid(r.Text, sizedLines(c.s))...)
			}
			for _, f := range ownFacts(c.s).Facts { // its own article's (INTEL rule; PoE 2 "91GB")
				if len(r.Detail) >= 3 || distilled != "" {
					break
				}
				if f.Text != line && !strings.Contains(line, f.Text) {
					r.Detail = append(r.Detail, f.Text)
				}
			}
			fillDetail(b, &r, c.s, now)
			p.CatchUp = append(p.CatchUp, r)
			use(c.idx)
		}
	}

	// The lines read in order of importance whatever pass picked them
	// (the patch row and the lead are gameplay changes or news first).
	rowImp := func(r CatchRow) int {
		if r.Index == PatchIndex {
			// Its own weight: a roundup of fixes ranks below a new hero
			// (founder, 2026-12-14: Dota 2), never below content.
			if b.LatestPatch != nil {
				if imp := Importance(*b.LatestPatch); imp == ImportanceContent {
					return ImportanceContent
				}
			}
			return ImportanceChange
		}
		if st, ok := b.StoryAt(r.Index); ok {
			return importanceIn(b, st)
		}
		return ImportanceUseful
	}
	// What happened while you were away comes before anything from
	// before your last session (founder, 2026-12-14: Path of Exile 2 led
	// with a Nov 29 interview above "1.0 Full Release is Here!"). Older
	// unseen stories still show; they never lead.
	beforeAway := func(r CatchRow) bool {
		st, ok := b.StoryAt(r.Index)
		return ok && r.Index >= 0 && !b.AwayFrom.IsZero() && !st.Published.IsZero() && st.Published.Before(b.AwayFrom)
	}
	sort.SliceStable(p.CatchUp, func(i, j int) bool {
		if a, c := beforeAway(p.CatchUp[i]), beforeAway(p.CatchUp[j]); a != c {
			return c
		}
		if a, c := rowImp(p.CatchUp[i]), rowImp(p.CatchUp[j]); a != c {
			return a > c
		}
		return p.CatchUp[i].Pinned && !p.CatchUp[j].Pinned
	})

	// 4b. Nothing new: the latest word instead of an empty catch-up
	// (founder, 2026-12-12, Destiny 2: Bungie's October update and its
	// September "next chapter" were further down the page). Newest first,
	// the developer's own posts first, dated, through the same rules.
	// Never an empty catch-up under a header that counts updates (PQ-13,
	// 2026-12-14: TF2, L4D2 and RE4 said "1 new update" with no card):
	// the newest real stories, dated, through the same rules.
	counted := b.NewsCount() > 0
	if len(p.CatchUp) == 0 && (counted || quietSince(b, now, 14*24*time.Hour)) {
		moves := map[int]bool{}
		for _, o := range b.Opportunities {
			moves[o.Index] = true // shown as a move already
		}
		var hist []int
		for i, s := range b.Stories {
			if !s.Earlier && (moves[i] || !s.Ends.IsZero() && s.Ends.Before(now)) {
				continue
			}
			if (s.Earlier || counted) && !p.Used[i] && !s.Sponsored && quietOK(s, now) && !otherInSeries(b.GameName, s.Title) && s.Section != intel.Media && s.Section != intel.Viral {
				hist = append(hist, i)
			}
		}
		sort.SliceStable(hist, func(x, y int) bool {
			a, c := b.Stories[hist[x]], b.Stories[hist[y]]
			if ao, co := a.Official || a.Confidence >= intel.Official, c.Official || c.Confidence >= intel.Official; ao != co {
				return ao
			}
			return a.Published.After(c.Published)
		})
		histSk := map[string]bool{}
		for _, i := range hist {
			if len(p.CatchUp) == 3 {
				break
			}
			s := b.Stories[i]
			if k := skeleton(s.Title); histSk[k] {
				continue // "Update 1.1" after "Update 1.2": the newest says where it stands
			} else {
				histSk[k] = true
			}
			r := CatchRow{Kind: "latest", Text: CatchLine(s), Impact: ImpactInfo, Label: "Latest · " + DayLabel(s.Published, now), Source: articleSource(s), Article: s.IsArticle(), Index: i}
			p.CatchUp = append(p.CatchUp, r)
			use(i)
		}
		// Still nothing: the season or patch the game is on, even if read
		// (v0.92 QA, 2026-12-15: CoD's "17 new stories" were creator
		// videos, the card said "No balance changes", and MW4 Season 1
		// Reloaded wasn't on the page).
		if pt := b.LatestPatch; len(p.CatchUp) == 0 && pt != nil && Gameplay(*pt) && !EventPassed(*pt, now) && now.Sub(pt.Published) < catchMaxAge {
			p.CatchUp = append(p.CatchUp, CatchRow{Kind: "latest", Text: TidyHeadline(pt.Title, b.GameName), Impact: ImpactInfo, Label: "Latest · " + DayLabel(pt.Published, now), Source: articleSource(*pt), Article: pt.IsArticle(), Index: PatchIndex})
		}
	}

	// 5. Your Next Move: verified deadlines first, then claim > try > farm
	// > explore, then grounded ideas. Nothing already above.
	var moves []Action
	addMove := func(a Action) {
		if a.Text == "" || p.Used[a.Index] {
			return
		}
		if st, ok := b.StoryAt(a.Index); ok && !MoveOK(st) {
			return // a move is something to do because the game changed (R1: never a headline, trailer, codes post or recap)
		}
		// A move whose words are a story's headline answers to that story
		// too, whatever its index (CI, v0.94.7 RC6: PoE 2's "Farm · How to
		// unlock all six Charm slots in Path of Exile 2", a Destructoid
		// guide, reached Your Next Move).
		if hk := normKey(TidyHeadline(a.Text, b.GameName)); hk != "" {
			for _, st := range append(append([]Story(nil), b.Stories...), b.Refs()...) {
				if normKey(TidyHeadline(st.Title, b.GameName)) == hk && !MoveOK(st) {
					return
				}
			}
		}
		if st, ok := b.StoryAt(a.Index); ok && b.IntelClaims(st) {
			return // shown with its answer in the game's intelligence module
		}
		k := normKey(a.Text)
		for _, m := range moves {
			if m.Index == a.Index || normKey(m.Text) == k {
				return
			}
		}
		moves = append(moves, a)
	}
	// A countdown only from the story's own verified end date.
	ends := func(i int) time.Time {
		if st, ok := b.StoryAt(i); ok {
			return st.Ends
		}
		return time.Time{}
	}
	src := func(i int) (string, bool) {
		if st, ok := b.StoryAt(i); ok && st.IsArticle() {
			return articleSource(st), true
		}
		return "", false
	}
	for _, o := range b.Opportunities {
		sn, art := src(o.Index)
		addMove(Action{Verb: o.Kind, Text: o.Text, Why: o.Why, Source: sn, Article: art, Ends: ends(o.Index), Index: o.Index})
	}
	for _, t := range b.TryToday {
		sn, art := src(t.Index)
		addMove(Action{Verb: t.Verb, Text: t.Text, Source: sn, Article: art, Ends: ends(t.Index), Index: t.Index})
	}
	verbRank := map[string]int{"Claim": 0, "Try": 1, "Test": 2, "Farm": 3, "Explore": 4}
	sort.SliceStable(moves, func(i, j int) bool {
		a, c := moves[i], moves[j]
		ae, ce := !a.Ends.IsZero() && a.Ends.After(now), !c.Ends.IsZero() && c.Ends.After(now)
		if ae != ce {
			return ae
		}
		if ae && ce && !a.Ends.Equal(c.Ends) {
			return a.Ends.Before(c.Ends)
		}
		ra, ok := verbRank[a.Verb]
		if !ok {
			ra = 5
		}
		rc, ok := verbRank[c.Verb]
		if !ok {
			rc = 5
		}
		return ra < rc
	})
	sort.SliceStable(moves, func(i, j int) bool { return !isDeal(moves[i].Text) && isDeal(moves[j].Text) })
	// Something to buy isn't a move: shop items stay in Don't Miss Out.
	keep := moves[:0]
	for _, m := range moves {
		if intel.OfferKind(m.Text) != "shop" {
			keep = append(keep, m)
		}
	}
	moves = keep
	for _, m := range moves {
		if len(p.NextMove) == moveMax {
			break
		}
		if !m.Ends.IsZero() && !m.Ends.After(now) {
			continue // expired: never suggested
		}
		p.NextMove = append(p.NextMove, m)
		use(m.Index)
	}
	p.CatchUp = onceAcrossRows(p.CatchUp, gamePrefixes(b.GameName))
	// Leaks and disputed claims come after everything confirmed (audit
	// 2026-12-14 P1-15: a Fortnite leak was the second row).
	unsure := func(r CatchRow) bool {
		st, ok := b.StoryAt(r.Index)
		return ok && r.Index >= 0 && (st.Claim == intel.ClaimSpeculation || st.Claim == intel.ClaimDisputed)
	}
	sort.SliceStable(p.CatchUp, func(i, j int) bool { return !unsure(p.CatchUp[i]) && unsure(p.CatchUp[j]) })
	for i := range p.CatchUp {
		statedLine(b, &p.CatchUp[i], gamePrefixes(b.GameName))
	}
	// A row that says Buff or Nerf shows what changed, or isn't a row
	// (audit 2026-12-14 v0.81.1: a "Nerf" row was a GamesRadar headline
	// and nothing else). Other rows keep their stated line (statedLine).
	kept := p.CatchUp[:0]
	for _, r := range p.CatchUp {
		headlineOnly := false
		if st, ok := b.StoryAt(r.Index); ok && r.Index >= 0 {
			headlineOnly = normKey(r.Text) == normKey(st.Title)
		}
		if !claimsChange(r.Label) || !headlineOnly || HasBody(r) {
			kept = append(kept, r)
		}
	}
	p.CatchUp = kept
	for i := range p.CatchUp {
		r := &p.CatchUp[i]
		if t := CleanChangeText(r.Text); t != "" {
			r.Text = t
		} else if st, ok := b.StoryAt(r.Index); ok && r.Index >= 0 {
			r.Text = st.Title
		}
		det := r.Detail[:0]
		for _, d := range r.Detail {
			if t := CleanChangeText(d); t != "" {
				det = append(det, t)
			}
		}
		r.Detail = det
	}
	return p
}

var (
	// reEmptySlot: a sentence whose number didn't parse ("scale by for each
	// difficulty level", "reduces your maximum Barrier by (was by a flat
	// 30)", "Power Word: Shield (up to").
	reVersionPart = regexp.MustCompile(`(?i)^[▲▼]\s*(hotfix|patch|update|version|build|v)\s*\d[\d.]*\s*(\(|→|$)`)
	reEmptySlot   = regexp.MustCompile(`(?i)\bby\s+(for|to|from|of|on|per|each|\(|,|\.|$)|\(\s*was\s+by\b|\(up to\s*\)?\s*$|\(\s*\)`)
	// reJunkTail: after a change's size, a run of names without numbers
	// is leftover ("Akshan: Damage 8 → 12 (+50%), Akshan, W - Brushmaker").
	reJunkTail = regexp.MustCompile(`(\([+−-]\d+(?:[.,]\d+)?%\))(,[^0-9·]*)$`)
	// reBareStat: a change line that names only a stat ("Decreased damage
	// to 13 (was 14)", "Damage 300 → 235"): which weapon, which unit?
	reBareStat = regexp.MustCompile(`(?i)^[▲▼]?\s*(?:(?:increased|decreased|reduced|raised|lowered)\s+)?(?:the\s+)?(damage|base damage|health|hp|cooldown|duration|fire rate|reload( time| speed)?|range|speed|cost|mana cost|shield( value)?|armor|recoil|magazine( size)?|ammo)\s*(?::|to|from|\d)`)
)

// CleanChangeText: a catch-up line as a reader can use it (content audit
// 2026-12-14 R1/R2): every number has a subject and no number is missing.
// Parts that fail are dropped; "" when nothing is left.
func CleanChangeText(t string) string {
	parts := strings.Split(t, " · ")
	keep := parts[:0]
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = reJunkTail.ReplaceAllString(p, "$1")
		if p == "" || reEmptySlot.MatchString(p) {
			continue
		}
		body := p
		if i := strings.Index(body, ". "); i > 0 && strings.HasPrefix(strings.ToLower(body), "patch ") {
			body = body[i+2:] // "Patch 26.24 is live. ▲ …"
		}
		if reVersionPart.MatchString(strings.TrimSpace(body)) {
			continue // "▲ Hotfix 16.1 (+10%)": a patch name, not a change
		}
		if reBareStat.MatchString(strings.TrimSpace(body)) {
			if body == p {
				continue
			}
			p = strings.TrimSpace(strings.TrimSuffix(p, body))
		}
		keep = append(keep, p)
	}
	return strings.Join(keep, " · ")
}

// statedLine (audit 2026-12-14 P1-14, rule 5): a row left with only its
// headline ("Season 16 Now Live!", "Playoffs at the PGL Singapore Major")
// takes the first complete sentence of its story that states something
// (same sanitizer and line checks as every other line), never a cut-off
// one. Outlets' articles stay link-out (founder, 2026-12-10).
func statedLine(b Briefing, r *CatchRow, game []string) {
	if len(r.Detail) > 0 || r.Article || r.Index < 0 || r.Index >= len(b.Stories) || reSumLabel.MatchString(r.Text) {
		return
	}
	s := b.Stories[r.Index]
	// The story's own summary first (its lead says what this post is),
	// then its key lines.
	cands := sentences(sources.CleanText(s.Summary))
	cands = append(cands, s.Highlights...)
	// A sentence the source clipped ("…a wealth of improvements across the
	// game, there's never been a better time…") still says something up to
	// its last complete clause (founder, 2026-12-14: Path of Exile 2's 1.0
	// row had nothing of GGG's own to show).
	if clean := sources.CleanText(s.Summary); clean != "" {
		whole := strings.Join(sentences(clean), "")
		tail := clean
		if strings.HasPrefix(clean, whole) {
			tail = clean[len(whole):] // what follows the last complete sentence
		}
		if cl := clauseOf(tail); cl != "" {
			cands = append(cands, cl)
		}
	}
	for _, c := range cands {
		c = strings.TrimSpace(c)
		clean, ok := Sanitize(c)
		if !ok || !cardLineOK(clean, game) || normKey(clean) == normKey(r.Text) || strings.Contains(normKey(r.Text), normKey(clean)) {
			continue
		}
		if ow := significantWords(r.Text); len(ow) > 0 && overlapShare(significantWords(clean), ow) >= 0.6 {
			continue // the headline again in other words
		}
		r.Detail = []string{clean}
		return
	}
}

// catchable: stories that can lead the catch-up. Sponsored, culture,
// plain discussion, bare videos and minor fixes never do.
func catchable(b Briefing, s Story, now time.Time) bool {
	if b.IntelClaims(s) {
		return false // the game's own intelligence module shows it (ADR-0021)
	}
	switch {
	case s.Sponsored, s.Earlier, s.Section == intel.Viral, s.Section == intel.Discovery:
		return false
	case s.Section == intel.Community && len(s.Facts) == 0 && !intel.IsEsportsResult(s.Title):
		return false // a tournament result is news (content audit 2026-12-14 §8)
	case s.Section == intel.Media:
		return false // Worth Watching shows videos; a title alone isn't a takeaway
	case reTrailer.MatchString(s.Title):
		return false // a trailer or teaser is for Watch, not the TL;DR (B69)
	case isVideo(s):
		return false // videos live in Watch; a caption is never a catch-up row (B66, 2026-12-14: CoD's "Fast hands, heavy fire.")
	case s.Section == intel.Health && intel.StaleNotice(s.Title, s.Summary, s.Published, s.Ends, now):
		return false
	case s.Section == intel.Updates && (onlyFixes(s) || lineIsFix(s)):
		return false
	case otherInSeries(b.GameName, s.Title):
		return false // "Path of Exile 1: …" in Path of Exile 2's briefing
	case superseded(b, s):
		// The latest patch has its own row; an older one that only fixed
		// things is superseded. An older patch with real changes still
		// counts (CS2: every post is "Counter-Strike 2 Update", and the
		// one adding Cobblestone to matchmaking vanished behind a later
		// fixes-only one; founder review 2026-12-12).
		return false
	case !s.Ends.IsZero() && s.Ends.Before(now):
		return false // expired
	case s.Section == intel.Events && (s.Ends.IsZero() || s.Ends.Sub(now) > urgentFor) && !reNewContent.MatchString(s.Title):
		// Not urgent: an event belongs in Your Next Move (what to do),
		// not in what changed. New content (DMZ "gets PvE mode") is news.
		return false
	}
	return true
}

// rank orders catch-up candidates: the engine's score, lifted by
// gameplay impact (sized balance changes), urgency and confidence.
func rank(s Story, now time.Time) float64 {
	r := s.Score
	for _, f := range s.Facts {
		if f.Kind == "buff" || f.Kind == "nerf" {
			if c := intel.Quantify(f); c.Numeric {
				r += 0.3
				break
			}
		}
	}
	if !s.Ends.IsZero() && s.Ends.Sub(now) < urgentFor {
		r += 0.2
	}
	if s.Confidence >= intel.Confirmed {
		r += 0.1
	}
	if s.Changed || s.Fresh {
		r += 0.05
	}
	return r
}

func impactOf(s Story, now time.Time) (Impact, string) {
	// Leaks and disputed claims say so first, whatever the outlet.
	switch s.Claim {
	case intel.ClaimSpeculation:
		return ImpactInfo, "Speculation"
	case intel.ClaimDisputed:
		return ImpactInfo, "Disputed"
	}
	if !s.Ends.IsZero() && s.Ends.After(now) && s.Ends.Sub(now) < urgentFor {
		return ImpactUrgent, s.EndsIn(now)
	}
	if s.Section == intel.Health {
		return ImpactUrgent, "Heads-up"
	}
	// Buff / Nerf only for a story that is about balance (founder: a CoD
	// season announcement was labelled "Buff" because one line in it
	// mentioned a buff).
	// A chip only says Buff or Nerf when every change agrees (audit
	// 2026-12-14 v0.81.1: a "Buff" chip held a ▼ Stormstrike line).
	if reBalanceTitle.MatchString(s.Title) {
		buffs, nerfs := 0, 0
		for _, f := range s.Facts {
			switch f.Kind {
			case "buff":
				buffs++
			case "nerf":
				nerfs++
			}
		}
		switch {
		case buffs > 0 && nerfs > 0:
			return ImpactInfo, "Buffs & nerfs"
		case buffs > 0:
			return ImpactFavorable, "Buff"
		case nerfs > 0:
			return ImpactUnfavorable, "Nerf"
		}
	}
	switch s.Confidence {
	case intel.Official:
		return ImpactConfirmed, "Official"
	case intel.Confirmed:
		return ImpactConfirmed, "Confirmed"
	case intel.PlayerReport:
		return ImpactInfo, "Player report"
	}
	return ImpactInfo, "Reported"
}

func kindOf(s Story) string {
	switch s.Section {
	case intel.Updates:
		return "patch"
	case intel.Meta:
		return "meta"
	case intel.Events:
		return "event"
	case intel.Health:
		return "health"
	case intel.ComingSoon:
		return "coming"
	case intel.Dev:
		return "dev"
	case intel.Guides:
		return "guide"
	case intel.Discoveries:
		return "discovery"
	case intel.Media:
		return "video"
	}
	return "community"
}

var reDeal = regexp.MustCompile(`(?i)\b(sale|\d+% off|discount|deal|bundle|price)\b`)

// isDeal: a store offer. Still listed, but after things to do in the game.
func isDeal(t string) bool { return reDeal.MatchString(t) }

// keepDo drops generic nudges ("Try it in your next session").
func keepDo(do string) string {
	if specificDo(do) {
		return do
	}
	return ""
}

// doFor: a specific action only (a deadline, a build to use); generic
// nudges are left out (editorial rules: recommend only when useful).
func doFor(s Story, now time.Time) string {
	if s.Section == intel.Events && !s.Ends.IsZero() && s.Ends.After(now) {
		return "Claim it before it ends (" + strings.ToLower(s.EndsIn(now)) + ")."
	}
	return ""
}

// patchRow: "Patch 3.2 is live: 3 buffs, 2 nerfs." plus the biggest sized
// change. Only the patch's own numbers; no numbers, no sizes.
func patchRow(b Briefing, now time.Time, pins ...string) (CatchRow, bool) {
	pt := b.LatestPatch
	if !Gameplay(*pt) {
		return CatchRow{}, false // a cosmetic store update tagged as a patch (ARC Raiders, 2026-12-15)
	}
	tl := PatchTLDR(pt)
	if len(tl) == 0 {
		return CatchRow{}, false
	}
	sum := intel.Summarize(pt.Facts)
	if sum.Buffs+sum.Nerfs == 0 && bareUpdateLine(*pt) == "" && !reNewContent.MatchString(pt.Title) {
		return CatchRow{}, false // "Team Fortress 2 Update Released: 1 fix." isn't worth a slot
	}
	if reNewContent.MatchString(pt.Title) {
		// "Version 20261211 Patch Notes - Season 11.5 Begins!" said
		// "Season 11 is live: 6 fixes." The headline says what matters.
		r := CatchRow{Kind: "patch", Text: strings.TrimSpace(pt.Title), Impact: ImpactConfirmed, Label: "New patch", Source: articleSource(*pt), Article: pt.IsArticle(), Index: PatchIndex}
		if pt.Official || pt.Confidence == intel.Official {
			r.Label = "Official patch"
		}
		if c := countsLine(sum); c != "" {
			r.Detail = append(r.Detail, c)
		}
		return r, true
	}
	// Named by its version, else by its own headline ("A new patch is
	// live." said nothing: founder review 2026-12-12).
	text := b.Version + " is live"
	if b.Version == "" || reHotfixTitle.MatchString(pt.Title) {
		text = strings.TrimSpace(pt.Title) // a hotfix post isn't "Patch 12.1.7 is live" (B73)
	}
	if c := countsLine(sum); c != "" {
		text += ": " + c + "."
	} else if b.Version != "" {
		text += "."
	}
	r := CatchRow{Kind: "patch", Text: text, Impact: ImpactConfirmed, Label: "New patch", Source: articleSource(*pt), Article: pt.IsArticle(), Index: PatchIndex}
	if pt.Official || pt.Confidence == intel.Official {
		r.Label = "Official patch"
	}
	// The same summary the patch's own card leads with: every change named
	// with its size (founder, 2026-12-12: "apply the same logic … to all the
	// other parts of the briefing"; the row named one change, the card all).
	cs := StorySummary(*pt, pins...)
	if d := DistillStory(*pt, pins...); d != "" {
		if b.Version != "" {
			r.Text = b.Version + " is live. " + d
		} else {
			r.Text = d
		}
		r.Detail = append(r.Detail, notSaid(r.Text, sizedLines(*pt))...)
		cs = d + " " + cs // the TL;DR lines below never repeat either
	} else if cs != "" {
		if b.Version != "" {
			r.Text = b.Version + " is live: " + cs
		} else {
			r.Text = cs
		}
	} else if len(sum.Biggest) > 0 {
		c := sum.Biggest[0]
		verb := "Biggest buff"
		if c.Kind == "nerf" {
			verb = "Biggest nerf"
		}
		r.Why = verb + ": " + c.Compact() + "."
	}
	// Details: the TL;DR lines after the counts, never what the row
	// already says.
	if cs != "" {
		if c := countsLine(sum); c != "" {
			r.Detail = append(r.Detail, strings.ToUpper(c[:1])+c[1:]+".")
		}
	}
	for _, ln := range tl {
		bare := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(ln, "Buffed: "), "Nerfed: "), "▲ "), "▼ ")
		if strings.Contains(ln, " · ") || (r.Why != "" && strings.Contains(r.Why, bare)) || (cs != "" && strings.Contains(cs, bare)) || strings.Contains(r.Text, bare) {
			continue
		}
		r.Detail = append(r.Detail, ln)
	}
	return r, true
}

func normKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// fillDetail: when a row has no extracted facts, the reader's own
// condensed points (AFKed's words), and an honest note when only a
// headline or excerpt was available. Never invented from a title.
func fillDetail(b Briefing, r *CatchRow, s Story, now time.Time) {
	if r.Article {
		// The outlet's article is theirs to tell: link out. Except a small
		// set of grouped facts (founder, 2026-12-10: "the 3 types of tier
		// tokens could be listed in the dropdown along with what classes
		// are on that token"): AFKed states them, the source stays linked.
		r.Detail = nil
		if len(s.Groups) >= 2 {
			r.Detail = append(r.Detail, s.Groups[:min(4, len(s.Groups))]...)
		}
		// A Buff or Nerf row shows the change itself (AFKed's condensed
		// fact; the row links the source), so it's more than a headline
		// (audit 2026-12-14 v0.81.1); none and the row is dropped later.
		for _, f := range s.Facts {
			if len(r.Detail) > 0 {
				break
			}
			want := map[string]string{"Buff": "buff", "Nerf": "nerf"}[r.Label] // "" for any
			if t := strings.TrimSpace(f.Text); len(r.Detail) == 0 && claimsChange(r.Label) && (f.Kind == "buff" || f.Kind == "nerf") && (want == "" || f.Kind == want) && t != "" && len([]rune(t)) <= 200 && !strings.Contains(normKey(r.Text), normKey(t)) {
				r.Detail = append(r.Detail, map[string]string{"buff": "▲ ", "nerf": "▼ "}[f.Kind]+t)
			}
		}
		return
	}
	if len(r.Detail) > 0 {
		return
	}
	// The row's details come from the article its headline is (INTEL rule
	// "a headline's details come from its own article"; founder,
	// 2026-12-14: GGG's "1.0 Full Release is Here!" showed Destructoid's
	// "91GB in size"). With nothing of its own, statedLine uses its own
	// summary.
	d := DigestFor(b, ownFacts(s), now)
	for _, kp := range d.KeyPoints {
		if len(r.Detail) == 2 {
			break
		}
		if kp.Text != "" && normKey(kp.Text) != normKey(r.Text) && !strings.Contains(normKey(r.Text), normKey(kp.Text)) {
			r.Detail = append(r.Detail, kp.Text)
		}
	}
	if r.Do == "" {
		r.Do = keepDo(d.Do)
	}
	// The "only a short excerpt was available" note stays in the reader;
	// in the 30-second catch-up it's noise (founder review 2026-12-12).
}

// IsArticle: a story from a media outlet or editorial site (press,
// guides, meta sites, trackers), not the developer, the community or a
// video. Founder, 2026-12-10: only articles name their source, and the
// player goes to the outlet's own page to read them ("I don't want media
// companies thinking we are taking their traffic").
func (s Story) IsArticle() bool {
	if s.Official || s.Sponsored {
		return false
	}
	switch s.Kind {
	case "official", "community", "video":
		return false
	}
	switch s.Role {
	case "official", "dev", "community", "creator":
		return false
	}
	return s.URL != ""
}

// articleSource: the outlet's name for articles, "" otherwise.
func articleSource(s Story) string {
	if !s.IsArticle() {
		return ""
	}
	return attribution(s)
}

var reBalanceTitle = regexp.MustCompile(`(?i)\b(buffs?|buffed|nerfs?|nerfed|balance|balancing|tuning|hotfix(es)?|patch notes?|adjustments?|changes to|weapon changes)\b`)

// Importance tiers for the catch-up (what a player needs first).
const (
	ImportanceAside   = 0 // corporate news, controversy, recaps, podcasts
	ImportanceUseful  = 1 // guides, finds, secrets, developer posts
	ImportanceContent = 2 // new modes, maps, raids, seasons, content live
	ImportanceChange  = 3 // gameplay changes (balance, hotfixes, patch notes), server problems
)

var (
	reGameplayChange = regexp.MustCompile(`(?i)\b(buffs?|buffed|nerfs?|nerfed|hotfix(es)?|patch notes?|tuning|balanc(e|ing)|rework(ed)?|adjust(ed|ments?)|increased?|reduc(ed|tions?)|removed|changes? to|weapon changes|class changes)\b`)
	reNewContent     = regexp.MustCompile(`(?i)\b(full release|(release|update|expansion|season|league|patch) is (here|live|out)|\d+\.0 (is )?(here|live|out)|new (game )?mode|gets [\w\s]{0,20}\bmode|new (map|raid|dungeon|zone|season|hero|champion|agent|operator|class|expansion)|(raids?|season|mode|map|expansion|update|dungeon|zone) (is |are )?(now )?(live|out now|available)|now live|launch(es|ed)?\b|returns?\b|begins?\b|starts?\b|joins( the roster)?\b|arrives?\b)`)
	reAside          = regexp.MustCompile(`(?i)\b(recap|apologi[sz](e|es|ed)|backlash|controvers(y|ial)|lawsuit|legal (trouble|action)|layoffs?|earnings|stock|interview|podcast|short story|anniversary|awards?|charity|merch(andise)?|caption|tragedy|audio drama|omnibus|novels?|comics?|tv (show|series)|animated series|soundtrack|vinyl|penalt(y|ies)|ban waves?|banned|anti-?cheat|rmt|violations?|secret level|competitive integrity|modified (consoles?|playstation)|bans? notice|weekly bans|ban list|online store|benchmark|end of .{0,30}support|system requirements|macos` +
		// Milestone brags and director talk aren't news to act on (founder,
		// 2026-12-14, Path of Exile 2: "958,000 Concurrent Players!" and a
		// director's priorities piece filled the catch-up).
		`|concurrent players|peak (concurrent )?players|player count|players online|copies sold|sales milestone|sells? [\d.,]+ (million|copies)|` +
		// Never in Catch Up (content audit 2026-12-14 R6): leaks and
		// speculation, giveaways and code drops, cosmetic variants,
		// collector boxes, GPU drivers and server-admin settings.
		`steam awards?|vote (for|in) the steam|nominat(e|ion)s? .{0,30}(award|steam)|ban ?(list|wave)s?|banned accounts|accounts? (were )?banned|forums? (are |is )?(closing|closure|shutting|shut down|moving)|(generative )?ai[- ](use|usage|policy|statement)|use of (generative )?ai|generative ai|world congestion|congested worlds?|(mog ?station|online store) (outage|maintenance)|% off\b|on sale\b|sale (ends|is live|now on)|weekend deal|publisher sale|` +
		`leak(s|ed)?|rumou?r(s|ed)?|speculation|datamin(e|ed|ing|ers?)|giveaways?|g-coin|colou?r variants?|new outfits?|outfit \d|collector'?s box|convars?|server (owners|admins)|game ready driver|gpu drivers?|(director|developer|devs?|producer|ceo) (reveals|talks|discusses|shares|explains) .{0,40}(priorities|plans|vision|thoughts|future))\b`)
)

// Importance: how much a story matters to someone about to play.
func Importance(s Story) int {
	t := s.Title
	switch {
	case reAside.MatchString(t), rePromo.MatchString(t):
		return ImportanceAside
	case reFuturePatch.MatchString(t):
		return ImportanceContent // coming soon: worth knowing, after what's live
	case s.Section == intel.Health:
		return ImportanceChange
	case reGameplayChange.MatchString(t):
		return ImportanceChange
	case s.Section == intel.Updates && reNewPlayable.MatchString(t):
		return ImportanceChange // a new hero is out (founder, 2026-12-14: Dota 2's Bex & Bogg)
	}
	for _, f := range s.Facts {
		if f.Kind == "buff" || f.Kind == "nerf" {
			return ImportanceChange
		}
	}
	if reNewContent.MatchString(t) {
		return ImportanceContent
	}
	if reBareUpdate.MatchString(t) {
		// "Counter-Strike 2 Update" with only fixes and technical lines.
		if bareUpdateLine(s) == "" {
			return ImportanceAside
		}
		// A dated roundup of fixes and tuning: below a real gameplay
		// change or a new hero (founder, 2026-12-14: Dota 2's "12/7/2026:
		// 9 fixes" led above its new hero). Its buffs and nerfs, if any,
		// already made it a change above.
		return ImportanceContent
	}
	switch s.Section {
	case intel.Events, intel.Updates, intel.Health, intel.Dev, intel.ComingSoon:
		return ImportanceUseful
	}
	if reEsports.MatchString(t) {
		return ImportanceUseful // competitive play is news; importanceIn places it per game
	}
	if !reActionable.MatchString(t) {
		// Human interest with nothing to act on (CS2: pet chicken names,
		// a foot-operated mouse; founder review 2026-12-12).
		return ImportanceAside
	}
	return ImportanceUseful
}

// reActionable: a story a player can use (learn, play, claim, watch).
var reActionable = regexp.MustCompile(`(?i)\b(how to|guides?|best|tier ?list|builds?|loadouts?|tips?|tricks?|secrets?|solved|found|discover(ed|y)?|farm(ing)?|explained|everything (we know|you need)|what (to|you need to) know|rewards?|drops?|events?|esports|majors?|finals|tournament|playoffs|championship|league|ranked|seasons?|maps?|modes?|weapons?|heroes|hero|class(es)?|meta|patch|update|fix(es|ed)?|bugs?|exploits?|servers?|maintenance|sale|free|raids?|dungeons?|gear|tier|nerf|buff|changes?|leaks?|collabs?|collaboration|reveal(s|ed)?|announc(e|es|ed|ement)|trailer|coming|new|launch(es|ed)?|release(s|d)?)\b`)

// reTechnical: an engine or tooling line, not something a player notices.
var reTechnical = regexp.MustCompile(`(?i)\b(avx\d*|shaders?|dx1[12]|directx|vulkan|vk|render(ing|er)?|api|exports?|precache|instance\.|console commands?|sdk|drivers?|memory|cpu|gpu|crash(es|ed)?|stability|localiz(ed|ation)|workshop tools?|telemetry)\b`)

// bareUpdateLine: a bare update's most important player-facing change.
func bareUpdateLine(s Story, pins ...string) string {
	if sum := StorySummary(s, pins...); sum != "" {
		return sum
	}
	for _, want := range []string{"buff", "nerf", "change", "reward"} {
		for _, f := range s.Facts {
			if f.Kind == want && !reFixLine.MatchString(f.Text) && !reTechnical.MatchString(f.Text) && !intel.JunkLine(f.Text) &&
				(want != "change" || reChangeVerbAt.MatchString(f.Text)) && !intel.GenericStat(reParens.ReplaceAllString(intel.ChangeSubject(f.Text), "")) {
				return f.Text // a change says what changed ("Drop into the cold zone in style" doesn't)
			}
		}
	}
	return ""
}

// CatchLine is a catch-up row's text: the article's own structured
// changes when it has them (buffs, nerfs, changes, named together), else
// its headline. Never a sentence lifted from the body (founder review
// 2026-12-12: "Significant Reduction to Consumable Cost" showed a quoted
// Retail line about Undermine crates; "The Dawn Waker Secret has been
// Solved" showed "WoW Secret Finding Discord Completing the final step…").
func CatchLine(s Story, pins ...string) string {
	l := catchLine(s, pins...)
	if t, ok := Sanitize(l); ok {
		return t
	}
	return strings.TrimSpace(s.Title)
}

func catchLine(s Story, pins ...string) string {
	// A headline that only says "an update" ("Counter-Strike 2 Update",
	// "Patch Notes"): name its most important change.
	if reBareUpdate.MatchString(s.Title) {
		if l := bareUpdateLine(s, pins...); l != "" {
			return l
		}
	}
	// The article's changes name it only when the headline says it is
	// about changes ("Raids Now Live!" isn't, though it mentions nerfs),
	// and never for changes not live yet ("Buffs Coming Next Week").
	if !reGameplayChange.MatchString(s.Title) || reFuturePatch.MatchString(s.Title) {
		if t := strings.TrimSpace(s.Title); t != "" {
			return t
		}
	}
	if sum := ChangeSummary(s.Facts, pins...); sum != "" {
		return sum
	}
	if Importance(s) == ImportanceChange {
		for _, f := range s.Facts {
			if f.Kind == "buff" || f.Kind == "nerf" {
				if c := intel.Quantify(f); c.Numeric && c.Subject != "" && c.Values() != "" && len(f.Text) > 70 {
					return c.Compact()
				}
				return f.Text
			}
		}
	}
	if t := strings.TrimSpace(s.Title); t != "" {
		return t
	}
	return s.factLine()
}

// samePatch: the story is the latest patch itself (same post).
func samePatch(b Briefing, s Story) bool {
	p := b.LatestPatch
	return p != nil && ((s.URL != "" && s.URL == p.URL) || (s.ID != "" && s.ID == p.ID))
}

// reBareUpdate: a headline that says only "there's an update": a
// capitalised name, the update words, maybe a date ("Counter-Strike 2
// Update", "Apex Legends: Latest Update - 12/09/2026", "Team Fortress 2
// Update Released"). "Best SMG loadout after Patch 2.1" says more.
// reNewPlayable: a new hero, champion, map or class.
var reNewPlayable = regexp.MustCompile(`(?i)\bnew (hero|heroes|champion|agent|legend|operator|character|class|map)\b`)

var reBareUpdate = regexp.MustCompile(`^(?:(?:[\p{Lu}\d][\w'’.&-]*:?|of|the|and|[|–-])\s+){0,6}(?i:update|patch(?: notes)?|hotfix(?:es)?|release notes)(?i:\s+(?:released|is live|now live|notes))?[\s\d./,:|–-]*(?i:notes)?[\s\d./,:|–-]*(?i:(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.? \d{1,2},? \d{4})?$`)

// reFixLine: a line that only fixes something.
var reFixLine = regexp.MustCompile(`(?i)^(fixed|fixes|resolved|addressed)\b`)

var reSeriesNumber = regexp.MustCompile(`^(.*\S)\s+(\d{1,2}|20\d\d|[IVX]{1,5})(?:\s*[:\-–].*)?$`)

// otherInSeries: the headline is about another numbered game of the same
// series ("GTA 6" in a GTA V briefing; "Diablo 3" in Diablo IV's). Roman
// and arabic numbers are the same; "GTA" is "Grand Theft Auto" (tester P1,
// 2026-12-13: 4 of 5 GTA V catch-up rows were GTA 6 rumours).
func otherInSeries(game, title string) bool {
	game = strings.TrimSpace(game)
	own := 0
	var stems []string
	if m := reSeriesNumber.FindStringSubmatch(game); m != nil {
		own = seriesNum(m[2])
		stems = append(stems, m[1])
	} else {
		// An unnumbered game of two words or more (content plan PQ-11,
		// 2026-12-14): "Slay the Spire 2" and "Cities: Skylines II" are
		// other games. A one-word name ("Overwatch") is often the series.
		if len(strings.Fields(game)) < 2 {
			return false
		}
		stems = append(stems, game)
		if b, _, ok := strings.Cut(game, ":"); ok && len(strings.Fields(b)) >= 2 {
			stems = append(stems, b)
		}
	}
	if own >= 1990 {
		own %= 100 // "Football Manager 2024" is FM 24
	}
	var names []string
	for _, st := range stems {
		names = append(names, regexp.QuoteMeta(st))
		if w := strings.Fields(st); len(w) >= 2 && own != 0 {
			ini := ""
			for _, x := range w {
				ini += string([]rune(x)[0])
			}
			names = append(names, regexp.QuoteMeta(ini)) // "GTA", "FM"
		}
	}
	re, err := regexp.Compile(`(?i)\b(?:` + strings.Join(names, "|") + `)\s*(\d{1,2}|20\d\d|19\d\d|[ivx]{1,5})\b`)
	if err != nil {
		return false
	}
	for _, x := range re.FindAllStringSubmatch(title, -1) {
		if strings.EqualFold(x[1], "x") {
			continue // "Tarkov x Gray Zone Warfare": a collab, not a tenth game
		}
		n := seriesNum(x[1])
		if n >= 1990 {
			n %= 100
		}
		if own == 0 && n >= 2 && n < 1990 || own != 0 && n != 0 && n != own {
			return true
		}
	}
	return false
}

// seriesNum: "6" or "VI" → 6 (0 when neither).
func seriesNum(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	val := map[rune]int{'I': 1, 'V': 5, 'X': 10}
	total, prev := 0, 0
	r := []rune(strings.ToUpper(s))
	for i := len(r) - 1; i >= 0; i-- {
		v := val[r[i]]
		if v == 0 {
			return 0
		}
		if v < prev {
			total -= v
		} else {
			total += v
			prev = v
		}
	}
	return total
}

var (
	reSkelDigits = regexp.MustCompile(`\d+`)
	reMonthName  = regexp.MustCompile(`(?i)\b(january|february|march|april|may|june|july|august|september|october|november|december)\b`)
	reNumDate    = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4})\b`)
	reDatedThing = regexp.MustCompile(`(?i)\b(cup|tournament|event|test|playtest|available from|until|weekend|stream|showcase|sale|beta|livestream|devstream|celebration)\b`)
)

// skeleton: a headline with its numbers taken out (repeated daily posts).
func skeleton(t string) string { return normKey(reSkelDigits.ReplaceAllString(t, "#")) }

// staleByDate: a dated thing (a cup, test, event, sale) whose date in the
// headline has passed ("How to compete in the November Fortnite
// PlayStation Cup" in December; "Upcoming Matchmaking Test - 12/01/2026";
// "Available from November 27 to November 29, 2026"; founder review
// 2026-12-12). Changes and news aren't dated things.
func staleByDate(t string, now time.Time) bool {
	if !reDatedThing.MatchString(t) {
		return false
	}
	if m := reNumDate.FindAllStringSubmatch(t, -1); len(m) > 0 {
		last := m[len(m)-1]
		mo, _ := strconv.Atoi(last[1])
		d, _ := strconv.Atoi(last[2])
		y, _ := strconv.Atoi(last[3])
		if at := time.Date(y, time.Month(mo), d, 23, 59, 0, 0, now.Location()); mo >= 1 && mo <= 12 && at.Before(now) {
			return true
		}
	}
	ms := reMonthName.FindAllString(t, -1)
	if len(ms) == 0 {
		return false
	}
	last, err := time.Parse("January", strings.Title(strings.ToLower(ms[len(ms)-1])))
	if err != nil {
		return false
	}
	// A month before this one (this year or the turn of the year) has passed.
	diff := (int(now.Month()) - int(last.Month()) + 12) % 12
	return diff >= 1 && diff <= 3
}

// tagTitle: a headline that is only a category or a list of tags
// ("Competition", "Fiction, Waypoint Chronicles"; Halo Waypoint's feed,
// founder review 2026-12-12).
func tagTitle(t string) bool {
	f := strings.Fields(t)
	if len(f) < 2 {
		return true
	}
	parts := strings.Split(t, ", ")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		w := strings.Fields(p)
		if len(w) == 0 || len(w) > 3 {
			return false
		}
		for _, x := range w {
			if r := []rune(x); len(r) > 0 && r[0] >= 'a' && r[0] <= 'z' {
				return false
			}
		}
	}
	return true
}

// catchOK: the filters every catch-up row passes, the lead included.
// Nothing older than 60 days is news (content audit 2026-12-14 R7: an Oct
// 9 Call of Duty teaser was still "useful" in December).
func catchOK(s Story, now time.Time) bool {
	return !isVideo(s) && Importance(s) != ImportanceAside && !s.Spoiler && !tagTitle(s.Title) && !staleByDate(s.Title, now) && !reFluff.MatchString(s.Title) &&
		!EventPassed(s, now) && (s.Published.IsZero() || now.Sub(s.Published) <= catchMaxAge)
}

// cardOK: a story may be a row of the 30-second card: gameplay (R1) and
// everything catchOK asks. The game's topic module (XP events, guides)
// uses catchOK alone.
func cardOK(s Story, now time.Time) bool { return Gameplay(s) && catchOK(s, now) }

// catchMaxAge: the oldest story a catch-up row may be (a quiet game's
// dated "Latest" rows reach back a year).
const catchMaxAge = 60 * 24 * time.Hour

var (
	// reScheduled: a story about something that happens on a date (a
	// final, a maintenance window, a stream, a planned update).
	reScheduled  = regexp.MustCompile(`(?i)\b(grand finals?|finals?|playoffs|major|semi-?finals?|quarter-?finals?|match(es)? (day|on)|maintenance|downtime|livestream|stream(s|ing)? (on|at)|broadcast|tune in|watch (it )?live|planning an update|will (go live|launch|release|begin|start)|kicks off|predictions?|preview|countdown|schedule|until|through|ends?|ending|runs|free (this )?weekend|limited[- ]time|available (from|until))\b`)
	reDayOfMonth = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th)? of (jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sep(?:t(?:ember)?)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)(?:,? (20\d\d))?\b`)
	reMonthDay   = regexp.MustCompile(`(?i)\b(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sep(?:t(?:ember)?)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\.? (\d{1,2})(?:st|nd|rd|th)?(?:\s*(?:and|&|-|–|to)\s*(\d{1,2})(?:st|nd|rd|th)?)?(?:,? (20\d\d))?\b`)
	rePredict    = regexp.MustCompile(`(?i)\b(predictions?|preview|pick'?em|who will win)\b`)
)

// EventPassed: a story about a scheduled thing whose dates have all gone
// by (content audit 2026-12-14 P0-2: CS2 still promised "the best of five
// Grand Finals on Sunday, December 13th" on the 14th; Delta Force was
// "planning an update on November 26 and 27"). Predictions for an event
// are stale a fortnight on, dated or not (R6's Osaka Major picks).
func EventPassed(s Story, now time.Time) bool {
	text := s.Title + " " + s.Summary
	if len(s.Highlights) > 0 {
		text += " " + s.Highlights[0]
	}
	// "Starts Tomorrow!", "this weekend", "Playoffs at the … Major": relative
	// to the post, so a few days later it has happened (B72, 2026-12-14:
	// HS "2v2 Tavern Brawl Starts Tomorrow!" six days on, CS2 "Playoffs"
	// after the final).
	if !s.Published.IsZero() && !intel.IsEsportsResult(s.Title) {
		age := now.Sub(s.Published)
		if reRelDay.MatchString(s.Title) && age > 4*24*time.Hour {
			return true
		}
		if reStage.MatchString(s.Title) && age > 7*24*time.Hour {
			return true
		}
	}
	if !reScheduled.MatchString(text) || intel.IsEsportsResult(s.Title) {
		return false // a result is what happened, not something still to come
	}
	if rePredict.MatchString(s.Title) && !s.Published.IsZero() && now.Sub(s.Published) > 14*24*time.Hour {
		return true
	}
	if s.Published.IsZero() {
		return false
	}
	var last time.Time
	for _, d := range datesIn(text, s.Published, now.Location()) {
		if d.Last.After(last) {
			last = d.Last
		}
	}
	// A day's grace: time zones, and "today" stories posted the evening before.
	return !last.IsZero() && now.After(last.Add(12*time.Hour))
}

// dated: one date a text states ("Dec 18", "the 16th of November",
// "December 3 and 4"): First is the first day at 00:00, Last the last day
// at 23:59; Pos is where it is written in the text.
type dated struct {
	First, Last time.Time
	Pos         int
}

// datesIn reads every month-and-day date in text. A date without a year
// takes the post's year, and the next year when that would put it more
// than two months before the post ("January 14" in a December post).
func datesIn(text string, pub time.Time, loc *time.Location) []dated {
	var out []dated
	add := func(pos int, mon, day, end, year string) {
		mo, err := time.Parse("Jan", strings.Title(strings.ToLower(mon[:3])))
		if err != nil {
			return
		}
		d1, _ := strconv.Atoi(day)
		d2 := d1
		if end != "" {
			d2, _ = strconv.Atoi(end)
		}
		if d1 < 1 || d1 > 31 || d2 < 1 || d2 > 31 {
			return
		}
		y := pub.Year()
		if year != "" {
			y, _ = strconv.Atoi(year)
		}
		last := time.Date(y, mo.Month(), d2, 23, 59, 0, 0, loc)
		first := time.Date(y, mo.Month(), d1, 0, 0, 0, 0, loc)
		if year == "" && last.Before(pub.AddDate(0, -2, 0)) {
			last, first = last.AddDate(1, 0, 0), first.AddDate(1, 0, 0)
		}
		out = append(out, dated{First: first, Last: last, Pos: pos})
	}
	for _, m := range reMonthDay.FindAllStringSubmatchIndex(text, -1) {
		sub := func(k int) string {
			if m[2*k] < 0 {
				return ""
			}
			return text[m[2*k]:m[2*k+1]]
		}
		add(m[0], sub(1), sub(2), sub(3), sub(4))
	}
	// "the 16th of November" → day, month, year
	for _, m := range reDayOfMonth.FindAllStringSubmatchIndex(text, -1) {
		sub := func(k int) string {
			if m[2*k] < 0 {
				return ""
			}
			return text[m[2*k]:m[2*k+1]]
		}
		add(m[0], sub(2), sub(1), "", sub(3))
	}
	return out
}

var reParens = regexp.MustCompile(`\s*\([^)]*\)`)

// quietSince: nothing on the page was published in the last d (a quiet
// game, not a relaunch minutes after the last session).
func quietSince(b Briefing, now time.Time, d time.Duration) bool {
	for _, s := range b.Stories {
		if !s.Sponsored && (s.Published.IsZero() || s.Published.After(now.Add(-d))) {
			return false
		}
	}
	return len(b.Stories) > 0
}

// superseded: the latest patch itself (it has its own card), or an older
// patch it replaces: one that only fixed things or is more than ten days
// older (an older patch that changed the map pool still counts).
func superseded(b Briefing, s Story) bool {
	return isLatestPatch(b, s) && (samePatch(b, s) || onlyFixes(s) || lineIsFix(s) || len(changeKeys(s.Facts, nameWords(b.GameName))) == 0 ||
		b.LatestPatch.Published.Sub(s.Published) > 10*24*time.Hour)
}

// reEsports: competitive play news (tournaments, results, pro play).
var reEsports = regexp.MustCompile(`(?i)\b(esports?|majors?|playoffs|finals|grand final|championship|tournament|worlds|msi|the international|owcs|vct|lcs|lec|lck|blast|iem|pgl|esl|pro league|world first|race to world first|mdi)\b`)

// importanceIn: Importance with the game's own priorities. Esports leads
// where it's a primary category of the game (CS2, League, Dota 2,
// Valorant: the profile says so) and sits lower elsewhere (WoW's world
// first races; founder, 2026-12-12).
func importanceIn(b Briefing, s Story) int {
	imp := Importance(s)
	if imp == ImportanceAside || imp == ImportanceChange {
		return imp
	}
	esports := reEsports.MatchString(s.Title)
	if b.Intel != nil && s.Topic != "" {
		if t, ok := b.Intel.Topic(s.Topic); ok && t.Kind == "esports" {
			esports = true
		}
	}
	if !esports {
		return imp
	}
	if b.Intel != nil {
		for _, t := range b.Intel.Primary {
			if t.Kind == "esports" {
				return ImportanceContent
			}
		}
	}
	return ImportanceUseful
}

// rePromo: store promos, unlock padding and cosmetics (tester audit
// 2026-12-12: Major Sticker Shop, PoE 2 Mystery Box / Twitch Drops /
// Discord avatar, a free holiday costume, a purple campfire toy). Kept in
// What's New; never in Catch Up or Meta.
var rePromo = regexp.MustCompile(`(?i)^(ditto|pov|me when|tfw)\b|\bthis caption\b|\b(sticker (shop|capsule)|mystery box|twitch drops?|prime gaming|discord (nitro|avatar|quest)|avatar decoration|unlock .{0,30}(costume|skin) for free|store (update|refresh)|item shop|bundle|supporter packs?|toy\b|mount (sale|bundle)|battle\.net (turns?|turned|recap|anniversary|30)` +
	// Merchandise and speculation sit low too (tester P1, 2026-12-13:
	// Elden Ring led with a keycap and figures; Fortnite led with a leak;
	// PoE 2 with Refer-a-Friend; VALORANT with a player card).
	`|keycaps?|figuarts|figures? (series|line|collection)|replicas?|statues?|merch(andise)?|plush(ies)?|apparel|collector'?s edition|art ?book|vinyl` +
	`|refer.a.friend|player card|special drops?` +
	// Tech help isn't news (tester P1, 2026-12-13: PoE 2 led with "How to
	// fix … crashing").
	`|how to fix .{0,60}(crash|crashing|disconnect|error|stutter|lag)|best .{0,40}(graphics|pc) settings` +
	// Social clips and collab teasers aren't what a player needs first
	// (founder audits v0.79–v0.81.1, BACKLOG P1-2: Minecraft's TikTok
	// story, Fortnite's collab trailer). A free item stays: it ranks below
	// changes, and alone it's something to claim before it's gone.
	`|tiktok|goes viral|mommy|memes?|cosplay|drama|(teams? up with|collab(oration)?|crossover)\b.{0,60}\b(trailer|teaser))`)

// sizedLines: a story's changes for its opened catch-up row, one a line
// with its size ("▲ Warlock Drain Life (up to +20%)"), the headline's first.
func sizedLines(s Story) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range headlineFirst(withKinds(s)) {
		if f.Kind != "buff" && f.Kind != "nerf" {
			continue
		}
		item, k := changeItem(f)
		if item == "" || seen[k] {
			continue
		}
		seen[k] = true
		mark := "▲ "
		if f.Kind == "nerf" {
			mark = "▼ "
		}
		out = append(out, mark+item)
	}
	if len(out) > 8 {
		out = append(out[:7], fmt.Sprintf("and %d more in the full notes", len(out)-7))
	}
	return out
}

// reRaidOnly: a summary of raid and dungeon tuning only.
var reRaidOnly = regexp.MustCompile(`^(Easier|Harder|Retuned): [^·]*$|^(Easier|Harder|Retuned): .* · (Easier|Harder|Retuned): `)

// saidBy: every part of a summary ("Barrow Deeps", "Mage", "Priest
// absorbs") is in rows already shown.
func saidBy(sum string, rows []CatchRow) bool {
	var shown strings.Builder
	for _, r := range rows {
		shown.WriteString(" " + strings.ToLower(r.Text))
	}
	all := shown.String()
	n := 0
	for _, part := range reSumSplit.Split(reSumLabel.ReplaceAllString(sum, ""), -1) {
		part = strings.ToLower(strings.TrimSpace(part))
		if part == "" {
			continue
		}
		n++
		if !strings.Contains(all, part) {
			return false
		}
	}
	return n > 0
}

var (
	reSumLabel = regexp.MustCompile(`(Buffed|Nerfed|Easier|Harder|Retuned): |[▲▼] `)
	reSumSplit = regexp.MustCompile(`, | · | and `)
)

// onceAcrossRows: a line under a catch-up row that an earlier row (its
// headline or a line of its own) already said, or that isn't a line worth
// reading, is dropped (founder, 2026-12-13, Counter-Strike: "showing
// redundant info twice?": two Major rows both opened to the sticker shop).
func onceAcrossRows(rows []CatchRow, game []string) []CatchRow {
	var said [][]string
	saidBefore := func(t string, skip int) bool {
		w := significantWords(t)
		if len(w) < 3 {
			return false
		}
		for k, o := range said {
			if k != skip && overlapShare(w, o) >= 0.6 {
				return true
			}
		}
		return false
	}
	for i := range rows {
		own := len(said)
		said = append(said, significantWords(rows[i].Text))
		var keep []string
		for _, d := range rows[i].Detail {
			// A sized line spells out its own row's summary: checked
			// against the other rows only.
			marked := strings.HasPrefix(d, "▲ ") || strings.HasPrefix(d, "▼ ")
			if !marked && !reCountsDetail.MatchString(d) {
				clean, ok := Sanitize(d) // one sanitizer on every surface
				if !ok {
					continue
				}
				d = clean
			}
			skip := -1
			if marked {
				skip = own
			}
			if saidBefore(d, skip) || (!marked && !reCountsDetail.MatchString(d) && !cardLineOK(d, game)) {
				continue
			}
			keep = append(keep, d)
			said = append(said, significantWords(d))
		}
		rows[i].Detail = keep
	}
	return rows
}

var reCountsDetail = regexp.MustCompile(`^\d+ (buffs?|nerfs?|changes?)`)

// significantWords: a line's lower-case words of four letters or more.
func significantWords(t string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(t), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if len(w) >= 4 {
			out = append(out, w)
		}
	}
	return out
}

// overlapShare: the share of a's words that b has.
func overlapShare(a, b []string) float64 {
	if len(a) == 0 {
		return 0
	}
	in := map[string]bool{}
	for _, w := range b {
		in[w] = true
	}
	n := 0
	for _, w := range a {
		if in[w] {
			n++
		}
	}
	return float64(n) / float64(len(a))
}

// notSaid: the lines a row's text doesn't already say (rule 2: each change
// once; the row now carries the sizes too, audit 2026-12-14 P0-5).
func notSaid(text string, lines []string) []string {
	var out []string
	for _, ln := range lines {
		bare := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(ln, "▲ "), "▼ "))
		if bare != "" && strings.Contains(text, bare) {
			continue
		}
		out = append(out, ln)
	}
	return out
}

func claimsChange(label string) bool {
	return strings.HasPrefix(label, "Buff") || strings.HasPrefix(label, "Nerf")
}

// HasBody: a catch-up row says something beyond a headline: a summary of
// changes, a why, or a line of detail.
func HasBody(r CatchRow) bool {
	t := strings.TrimSpace(r.Text)
	return r.Why != "" || len(r.Detail) > 0 || strings.HasPrefix(t, "▲") || strings.HasPrefix(t, "▼") || reDistilledRow.MatchString(t)
}

var reDistilledRow = regexp.MustCompile(`(^|\. |· )((Buffed|Nerfed|Easier|Harder|Retuned|Changed): |[▲▼] )|\bis live: `)

// ownFacts: the story with only its lead article's facts (facts from an
// unknown article are kept: older caches carry no source).
func ownFacts(s Story) Story {
	keep := func(fs []intel.Fact) []intel.Fact {
		var out []intel.Fact
		for _, f := range fs {
			if f.Src == "" || f.Src == s.ID {
				out = append(out, f)
			}
		}
		return out
	}
	s.Facts, s.Echo = keep(s.Facts), keep(s.Echo)
	return s
}

// clauseOf: a clipped sentence cut back to its last complete clause, at
// least eight words ("" when it isn't clipped or nothing complete is left).
func clauseOf(c string) string {
	c = strings.TrimSpace(c)
	if !strings.HasSuffix(c, "…") && !strings.HasSuffix(c, "...") {
		return ""
	}
	c = strings.TrimRight(c, "….")
	for {
		// Back to a comma until it fits a card line (120).
		i := strings.LastIndex(c, ", ")
		if i < 0 {
			return ""
		}
		c = strings.TrimSpace(c[:i])
		if len(strings.Fields(c)) < 8 {
			return ""
		}
		if len([]rune(c)) <= 119 {
			return c + "."
		}
	}
}

// quietOK: a quiet game's dated "Latest" row: the catch-up rules except
// age, up to a year (nothing older than a year is shown as current;
// content audit 2026-12-14 R7).
func quietOK(s Story, now time.Time) bool {
	return Gameplay(s) && !isVideo(s) && Importance(s) != ImportanceAside && !s.Spoiler && !tagTitle(s.Title) && !staleByDate(s.Title, now) &&
		!EventPassed(s, now) && (s.Published.IsZero() || now.Sub(s.Published) <= 365*24*time.Hour)
}

// labelTitle: on a hub with titles (Call of Duty), every row says which
// title it is about ("Official · MW4"), shown or filtered (content audit
// 2026-12-14 §1: stories weren't labelled with their title).
func labelTitle(b Briefing, r *CatchRow, s Story) {
	if b.Intel == nil || b.Intel.Pins == nil || !b.Intel.Pins.Filter {
		return
	}
	ps := b.Intel.Pins
	v := ps.TitleOf(s.Title)
	if v == "" {
		v = ps.TitleOf(s.Summary + " " + s.URL)
	}
	if v == "" {
		return
	}
	sh := ps.Short(v)
	if strings.Contains(r.Label, sh) {
		return
	}
	if r.Label == "" {
		r.Label = sh
	} else {
		r.Label += " · " + sh
	}
}

// isVideo: a video story, whatever section its description earned it.
// Gameplay: the story changes how the game plays (LEARNED_RULES R1,
// 2026-12-15). Only these fill the 30-second card, its first row and Your
// Next Move; trailers, store posts, events, esports, videos and news keep
// their own tabs.
//
// A story typed as news still counts when the engine filed it as an update
// or meta guide and parsed changes from it ("Tier Token Grouping": how the
// new raid tier's loot works).
func Gameplay(s Story) bool {
	switch intel.TypeOf(s.Item) {
	case intel.TypeBalance, intel.TypeContent:
		return true
	case intel.TypeNews:
		// Parsed changes or grouped data, not highlights alone (v0.92 QA:
		// Roblox's ad-revenue post passed on its "Key Takeaways").
		return (s.Section == intel.Updates || s.Section == intel.Meta) && (len(s.Facts) > 0 || len(s.Groups) > 0)
	}
	return false
}

func isVideo(s Story) bool {
	return s.Kind == "video" || s.Category == sources.CatVideo || s.Section == intel.Media
}

var (
	reTrailer     = regexp.MustCompile(`(?i)\b(trailer|teaser|cinematic|music video|launch video)\b`)
	reHotfixTitle = regexp.MustCompile(`(?i)\bhotfix(es)?\b`)
)

var (
	reRelDay = regexp.MustCompile(`(?i)\b(starts?|begins?|kicks? off|arrives?|launch(es)?|goes live|live|returns?|coming)\s+(tomorrow|tonight|today|this weekend|in \d+ (hours?|days))\b|\b(tomorrow|tonight)!?$`)
	reStage  = regexp.MustCompile(`(?i)\b(playoffs?|grand finals?|semi-?finals?|quarter-?finals?|group stage|swiss stage|stage [1-3]|opening stage|elimination stage|main event)\b`)
)

// HasGameplay: some unseen story changes how the game plays (the card
// shows only those; with none it hides and says so).
func (b Briefing) HasGameplay(now time.Time) bool {
	if b.LatestPatch != nil && b.LatestPatchNew && Gameplay(*b.LatestPatch) {
		return true
	}
	for _, s := range b.Stories {
		if !s.Earlier && !s.Sponsored && Gameplay(s) {
			return true
		}
	}
	return false
}

// TimeBound: a time-bound thing to do (LEARNED_RULES R1 amended,
// 2026-12-15): it has a known end in the future, and it isn't a trailer,
// a video, a guide, platform news, esports or a news report. "End date not
// stated" is news, not an opportunity (fixture F12).
func TimeBound(s Story, now time.Time) bool {
	switch intel.TypeOf(s.Item) {
	case intel.TypeTrailer, intel.TypeVideo, intel.TypeGuide, intel.TypePlatform, intel.TypeEsports, intel.TypeNews:
		return false
	}
	return !s.Ends.IsZero() && s.Ends.After(now) && !EventPassed(s, now)
}

// MoveOK: a story may be Your Next Move: a gameplay change, or a meta pick
// (tier list, best loadout) that tells you what to play now. Never a
// trailer, store post, platform news, esports or a headline (R1).
func MoveOK(s Story) bool {
	if Gameplay(s) {
		return true
	}
	ty := intel.TypeOf(s.Item)
	return s.Section == intel.Meta && (ty == intel.TypeGuide || ty == intel.TypeNews) && reMetaPick.MatchString(s.Title) && !reCollection.MatchString(s.Title)
}

var (
	// reMetaPick: a guide that says what to play ("Best long-range Vanta AR
	// loadout", "Season 9 tier list"), not a collection ("All Act 5 buffs").
	reMetaPick   = regexp.MustCompile(`(?i)\b(best|top|tier list|meta|strongest|broken|op|new top pick|builds?|loadouts?|comps?|decks?|setups?|counters?)\b`)
	reCollection = regexp.MustCompile(`(?i)^table of contents|\ball\b.{0,50}\b(buffs|locations|codes|recipes|rewards|bosses|secrets|collectibles)\b|\bwhere to (find|get)\b|\bhow to (get|unlock|find)\b`)
)

// Quiet is what Catch Up says when the card has no rows (typed states,
// v0.92 QA B81, 2026-12-15: "No balance changes since you last played"
// hid Minecraft's Deep Freeze drop, HSR 4.8 and R6's new operation).
type Quiet int

const (
	QuietNone        Quiet = iota // the card has rows
	QuietNewContent               // new content, but no balance change: name it
	QuietOfficial                 // the developers posted something we can't type: name it
	QuietNoBalance                // news, none of it changes how the game plays
	QuietUnavailable              // couldn't check: say so, never "no changes"
)

// QuietState reports the state and, for new content, the story to name.
func (b Briefing) QuietState(plan Plan, now time.Time) (Quiet, Story) {
	if len(plan.CatchUp) > 0 || b.NewsCount() == 0 {
		return QuietNone, Story{}
	}
	if b.State == StateCached || b.Offline {
		return QuietUnavailable, Story{} // the check failed: what's shown may be old
	}
	var best Story
	for _, s := range b.Stories {
		if s.Earlier || s.Sponsored || now.Sub(s.Published) > 21*24*time.Hour || EventPassed(s, now) || (!b.AwayFrom.IsZero() && s.Published.Before(b.AwayFrom)) {
			continue
		}
		if !contentNews(s) || reFluff.MatchString(s.Title) { // never search bait ("release countdown: exact date and time")
			continue
		}
		if best.Title == "" || s.Published.After(best.Published) {
			best = s
		}
	}
	if best.Title != "" {
		return QuietNewContent, best
	}
	for _, s := range b.Stories { // newest first
		if s.Earlier || s.Sponsored || now.Sub(s.Published) > 14*24*time.Hour || !(s.Official || s.Role == "official" || s.Role == "dev") || (!b.AwayFrom.IsZero() && s.Published.Before(b.AwayFrom)) {
			continue
		}
		switch intel.TypeOf(s.Item) {
		case intel.TypeNews, intel.TypeEvent:
			if best.Title == "" || s.Published.After(best.Published) {
				best = s
			}
		}
	}
	if best.Title != "" {
		return QuietOfficial, best
	}
	return QuietNoBalance, Story{}
}

// contentNews: a story announces new content: a content- or event-typed
// item, or an official/press post or official video naming a version,
// season, drop or operation ("Version 4.8 … Special Program").
func contentNews(s Story) bool {
	switch intel.TypeOf(s.Item) {
	case intel.TypeContent, intel.TypeEvent:
		return true
	case intel.TypeVideo, intel.TypeTrailer, intel.TypeNews:
		if intel.OtherMedia(s.Title) {
			return false
		}
		return (s.Official || s.Role == "official" || s.Role == "dev" || s.Kind == "press") && reVersionNews.MatchString(s.Title)
	}
	return false
}

var reVersionNews = regexp.MustCompile(`(?i)\b(character (trailer|teaser|demo)|new playable|version \d+(\.\d+)?|season \d+|update \d+(\.\d+)*|\d+\.\d+ (update|release|is live|launch)|game drop|drop\b|operation [A-Z][a-z]+|new (gadget|operator|map|mode|hero|champion|agent|character))`)

// Expired: the story is about an event that has happened, so no tab shows
// it (R4). A gameplay post that only mentions a past date ("Season 6 ends
// December 2") stays; its headline has to be the event.
func Expired(s Story, now time.Time) bool {
	return EventPassed(s, now) && (!Gameplay(s) || reScheduled.MatchString(s.Title) || reRelDay.MatchString(s.Title))
}

// StaleWords drops "Today!", "Tomorrow!", "Tonight!" from a headline more
// than two days old.
func StaleWords(title string, published, now time.Time) string {
	if published.IsZero() || now.Sub(published) < 48*time.Hour {
		return title
	}
	return strings.TrimSpace(reStaleTail.ReplaceAllString(title, ""))
}

var reStaleTail = regexp.MustCompile(`(?i)\s+(today|tomorrow|tonight|this weekend|right now)\s*!*\s*$`)

// TopRows: "While you were AFK" when nothing gameplay is new (founder,
// 2026-12-15: "yes" to filling the top 3 with news, events and content).
// The three most important other stories, never trailers, videos, store
// posts, esports or platform posts (LEARNED_RULES R1), each labelled for
// what it is. They fill the block up to three rows after its gameplay
// rows (RB-1: the top 3).
func TopRows(b Briefing, p Plan) []CatchRow {
	// Only what happened since the last session (QA v0.93.5 B114: GTA's
	// October Halloween row in December).
	need := 3 - len(p.CatchUp)
	if need <= 0 {
		return nil
	}
	in := map[int]bool{}
	for _, r := range p.CatchUp {
		in[r.Index] = true
	}
	var out []CatchRow
	add := func(ok func(Story) bool) {
		for i, s := range b.Stories {
			if len(out) == need {
				return
			}
			if p.Has(i) || in[i] || !ok(s) || s.Earlier || (!b.AwayFrom.IsZero() && s.Published.Before(b.AwayFrom)) {
				continue
			}
			in[i] = true
			label := "News"
			switch intel.TypeOf(s.Item) {
			case intel.TypeEvent:
				label = "Event"
			case intel.TypeContent:
				label = "New content"
			case intel.TypeBalance:
				label = "Update"
			case intel.TypeVideo:
				label = "Video"
			}
			if s.Official || s.Kind == "official" {
				label = "Official"
			}
			out = append(out, CatchRow{Kind: "news", Text: s.Title, Label: label, Source: s.Source, Index: i, Impact: ImpactInfo})
		}
	}
	add(func(s Story) bool { return TopRowOK(s, b.GameName) })
	// No creators' videos, trailers, teasers or clips: they aren't what
	// happened (QA v0.93.5 B113). The developer's own release or
	// announcement video is (DevNewsVideo). With nothing that qualifies,
	// the block says so in one line (layout).
	return out
}

// reFluff: headlines that are press filler, opinion or search bait, not
// something that happened to the game (v0.93.4 QA RC1: "Fortnite
// Shatters Records…", "Winterfest release countdown: Exact release date
// and time", "Players Are Realizing…").
var reFluff = regexp.MustCompile(`(?i)\b(shatters? records?|breaks? records?|release (date )?countdown|exact release (date|time)|everything we know|here'?s when|what time (does|is)|are realizing|have realized|can'?t stop|won'?t stop|fans (are|react)|is (it|this) worth|reasons? why|you need to|should you|hot take|opinion|review\b|ranked:|best .{0,30}ever)\b`)

// reClickbait: creator video titles that bait rather than inform.
var reClickbait = regexp.MustCompile(`(?i)\bscam\b|clickbait|\bi (tested|tried|played|spent|bought)\b|\breacts?\b|\b(insane|crazy|broken|shocking)\b|!{2,}|\?{2,}`)

// reDevPlatform: posts for people who make things on a platform, not
// players (Roblox's DevForum API notices).
var reDevPlatform = regexp.MustCompile(`(?i)devforum|developer forum|creator hub|\bAPI\b|sunsetting|deprecat`)

// TopRowOK: a story may fill "While you were AFK" after its gameplay rows.
// News, events and content only: never trailers, videos, store posts,
// esports, platform or developer-API posts, guides (tables of contents),
// TikToks, memes, drama, press filler or opinion. A post that isn't the
// developer's own must name the game in its headline (Roblox showed
// "Nintendo announces banning on copycat games").
func TopRowOK(s Story, game string) bool {
	if s.Section == intel.Viral || rePromo.MatchString(s.Title) || reFluff.MatchString(s.Title) {
		return false
	}
	if reDevPlatform.MatchString(s.Title) || reDevPlatform.MatchString(s.Source) {
		return false
	}
	switch intel.TypeOf(s.Item) {
	case intel.TypeTrailer, intel.TypeVideo:
		if !DevNewsVideo(s) {
			return false
		}
	case intel.TypeStore, intel.TypeEsports, intel.TypePlatform, intel.TypeGuide:
		return false // guides include tables of contents (v0.93 QA RO-5)
	}
	official := s.Official || s.Kind == "official"
	if !official && game != "" && !namesGame(s.Title, game) {
		return false
	}
	return true
}

// namesGame: the headline names the game (its short name or full name,
// with its number either way: "Diablo 4" names Diablo IV).
func namesGame(title, game string) bool {
	t := strings.ToLower(title)
	names := []string{game, ShortName(game)}
	for _, n := range names[:2] {
		for r, a := range map[string]string{" IV": " 4", " III": " 3", " II": " 2", " VI": " 6", " V": " 5"} {
			if strings.HasSuffix(n, r) {
				names = append(names, strings.TrimSuffix(n, r)+a)
			}
		}
	}
	for _, n := range names {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" && strings.Contains(t, n) {
			return true
		}
	}
	return false
}

// HasChanges: the story states balance changes (buffs or nerfs), in its
// facts or its grouped changes.
func HasChanges(s Story) bool {
	for _, f := range s.Facts {
		if f.Kind == "buff" || f.Kind == "nerf" {
			return true
		}
	}
	return len(s.Groups) > 0
}

// SinceAway keeps the rows about something published since the player's
// last session (QA v0.93.5 B114: no AFK row older than the last session;
// GTA showed October's Halloween row in December).
func SinceAway(b Briefing, rows []CatchRow) []CatchRow {
	if b.AwayFrom.IsZero() {
		return rows
	}
	out := rows[:0:0]
	for _, r := range rows {
		if r.Index >= 0 && r.Index < len(b.Stories) {
			if s := b.Stories[r.Index]; s.Earlier || (!s.Published.IsZero() && s.Published.Before(b.AwayFrom)) {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// SizedChanges: a story's named changes with their sizes ("▲ Akshan, E -
// Heroic Swing 8 → 12"), the headline's first.
func SizedChanges(s Story) []string { return sizedLines(s) }

// PatchFirstLines: what the top of every game's Discover says about its
// latest update (founder, 2026-12-16: "the update changes … should always
// be the top thing"): the TL;DR, else its named, sized changes, else its
// highlights that carry numbers, else its first highlights. At most n.
// PatchFirstLines: a patch card's lines come from the patch post itself,
// never from a press story clustered with it (INTEL-RULES; QA v0.94.3:
// PC Gamer's "They spent about 92 hours grinding XP" sat inside Path of
// Exile 2's 1.0 card, 2 builds).
func PatchFirstLines(p *Story, n int) []string {
	if p == nil {
		return nil
	}
	var out []string
	said := map[string]bool{}
	add := func(ls []string) {
		for _, l := range ls {
			if len(out) == n {
				return
			}
			dup := false
			for _, pr := range pairsOf(l) {
				dup = dup || said[pr]
			}
			if dup {
				continue // the same change, already said in the notes' words
			}
			if l = strings.TrimSpace(l); l != "" && ChangeLineOK(strings.TrimLeft(l, "▲▼✓ ")) && !reOtherCount.MatchString(l) && !reNotAChange.MatchString(l) {
				out = append(out, l)
				for _, pr := range pairsOf(l) {
					said[pr] = true
				}
			}
		}
	}
	// First, the notes' own change lines that carry old → new, as the
	// notes word them (champion, ability and stat: "Akshan, E - Heroic
	// Swing: Damage 8 → 12"), shortened (QA v0.93.8 B121: LoL and TFT lost
	// their numbers when the summary's compressed lines came first; B124:
	// VALORANT "Warden 6.5 → 7" lost "Fire rate").
	add(OldNewLines(p.Highlights))
	// Then named, sized changes ("▲ Priest Power Word: Shield (up to
	// +30%)"), those with numbers first and only those when there are two
	// (WoW Forever's "Some stealth", "The official notes" named nothing),
	// else the card's summary, else the TL;DR.
	var withN, without []string
	for _, l := range sizedLines(*p) {
		if reAnyDigit.MatchString(l) {
			withN = append(withN, l)
		} else {
			without = append(without, l)
		}
	}
	add(withN)
	if len(withN) < 2 {
		add(without)
	}
	if len(out) == 0 {
		// Changes the notes name without numbers ("GADGETS: Reduced the
		// delay before firing a weapon after throwing a Supply Pouch"),
		// before any prose about the update (QA v0.93.8: Battlefield 6).
		add(NamedChangeLines(p.Highlights))
	}
	if len(out) == 0 {
		if sum := CardSummary(ownFacts(*p)); sum != "" {
			add([]string{sum})
		}
	}
	if len(out) == 0 {
		own := ownFacts(*p)
		add(PatchTLDR(&own))
	}
	if len(out) == 0 {
		var num []string
		for _, h := range p.Highlights {
			if reAnyDigit.MatchString(h) {
				num = append(num, h)
			}
		}
		add(num)
	}
	if len(out) == 0 {
		add(p.Highlights)
	}
	if len(out) == 0 && p.Summary != "" {
		add([]string{sources.Truncate(p.Summary, 220)})
	}
	return out
}

var reAnyDigit = regexp.MustCompile(`\d`)

// reNotAChange: a link, a comment label or a heading, not a change.
var reNotAChange = regexp.MustCompile(`(?i)read (the )?(full|more)|full (announcement|patch notes)|click here|dev comment|^[▲▼✓ ]*(removed|added|new|old|minion updates|card updates)\s*:?\s*$`)

// reOtherCount: a tally line that names nothing ("1 other change").
var reOtherCount = regexp.MustCompile(`(?i)^\d+ (other|more) (changes?|fix(es)?|updates?)\.?$`)

// reUpdateTitle: a post about an update of the game itself.
var reUpdateTitle = regexp.MustCompile(`(?i)\b(patch(es)?( notes)?|hotfix(es)?|update \d|updates? (notes|\d)|latest update|game update|release notes|version \d|v\d+\.\d|season \d+ (reloaded|update|patch)|title update|balance (post|update|changes))\b|\b\d+\.\d+(\.\d+)*[a-z]?\b.{0,24}\b(full release|release|is (here|live|out)|launch(es|ed)?)\b`)

// TopPatch: the update Discover leads with (founder, 2026-12-16: the
// latest update's changes first on every game). The briefing's latest
// patch, else the newest post that is an update of the game: its own
// notes or hotfixes, from the developer or the press (WoW Forever's
// hotfixes are Wowhead's), in the stories or the developer's recent posts.
// cardable: a story TopPatch's first pass would take (an update-titled,
// dated post that isn't a video, trailer, store page, esports or junk).
// updateTitle: the post is about an update of the game: its title says so
// (reUpdateTitle), or it is the developer's own named content update.
func updateTitle(s Story, game string) bool {
	return reUpdateTitle.MatchString(s.Title) || NamedUpdate(s.Item, game) || namedSeasonUpdate(s)
}

// namedSeasonUpdate: the developer's own update post named like "New Year
// Update | Midnight Fireworks and the Return of Red MandelBricks" (QA
// v0.95.2-RC7, Delta Force: Latest update stayed on Nov 12's "November 12
// Update | Balance Adjustments…" while this Dec 30 update sat below it).
// Official, filed as an update by its source, and titled "<name> Update"
// followed by its subtitle; community, dev and roadmap updates aren't.
func namedSeasonUpdate(s Story) bool {
	return s.Official && s.Category == sources.CatUpdate && reNamedUpdate.MatchString(s.Title) && !reNotGameUpdate.MatchString(s.Title)
}

var (
	reNamedUpdate   = regexp.MustCompile(`(?i)^[^|:]{0,40}\bupdate\s*[|:]\s*\S`)
	reNotGameUpdate = regexp.MustCompile(`(?i)\b(community|dev(eloper)?|studio|roadmap|development|progress|state of|status|server|account|security|policy|esports|anti-?cheat|enforcement|creation kit|sdk|editor|tools?|launcher|client)\s+update\b`)
)

// reVersionParen: "COSMOS (7.0)", an update's version in brackets at the end.
var reVersionParen = regexp.MustCompile(`\(v?\d+\.\d+(\.\d+)*\)\s*$`)

// NamedUpdate: the developer's own post announcing a named content update
// of this game (v0.95.0, No Man's Sky: "Introducing. No Man's Sky:
// FORSAKEN", "A complete overhaul to space arrives in the form of No Man's
// Sky COSMOS (7.0)" were filed as news, so its Latest update card said "No
// patch feed"). Official posts only, naming the game: right after
// "Introducing", or followed by the update's name and its version in
// brackets. "Introducing Cloud Play" (Roblox) names no game: not one.
func NamedUpdate(it sources.Item, game string) bool {
	if !it.Official || strings.TrimSpace(game) == "" || intel.TypeOf(it) == intel.TypePlatform {
		return false // "Introducing Roblox Archives (.rbx)" is tooling
	}
	t, g := updateWords(it.Title), updateWords(game)
	if g == "" {
		return false
	}
	if rest, ok := strings.CutPrefix(t, "introducing "); ok && strings.HasPrefix(rest, g+" ") {
		return true
	}
	return reVersionParen.MatchString(it.Title) && strings.Contains(" "+t+" ", " "+g+" ")
}

// updateWords: lower-case words, punctuation as spaces ("Introducing. No
// Man's Sky: FORSAKEN" → "introducing no mans sky forsaken").
func updateWords(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r == '\'' || r == '’':
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func cardable(s Story, game string) bool {
	if s.OtherTitle || s.Sponsored || s.Published.IsZero() || isVideo(s) || !updateTitle(s, game) || Junk(s) {
		return false
	}
	switch intel.TypeOf(s.Item) {
	case intel.TypeTrailer, intel.TypeVideo, intel.TypeStore, intel.TypeEsports, intel.TypePlatform:
		return false
	}
	return true
}

func (b Briefing) TopPatch() *Story {
	best := b.LatestPatch
	if best != nil && best.OtherTitle {
		best = nil // another title's notes never lead the briefing (QA v0.94.4)
	}
	consider := func(list []Story) {
		if best != nil && best == b.LatestPatch {
			return
		}
		for i := range list {
			s := &list[i]
			if s.OtherTitle || s.Sponsored || s.Published.IsZero() || isVideo(*s) || !updateTitle(*s, b.GameName) || Junk(*s) {
				continue
			}
			switch intel.TypeOf(s.Item) {
			case intel.TypeTrailer, intel.TypeVideo, intel.TypeStore, intel.TypeEsports, intel.TypePlatform:
				continue
			}
			// Newest day first; the same day, the post that names more
			// sized changes (WoW Forever's Dec 15 hotfixes over the same
			// day's item-buff article).
			if best == nil || dayOf(s.Published) > dayOf(best.Published) ||
				(dayOf(s.Published) == dayOf(best.Published) && changeScore(*s) > changeScore(*best)) {
				best = s
			}
		}
	}
	consider(b.Stories)
	consider(b.Announced)
	// The developer's newer named update beats older patch notes (QA
	// v0.95.2-RC7, Delta Force: Dec 30's "New Year Update | Midnight
	// Fireworks…" under Nov 12's notes).
	for _, list := range [][]Story{b.Stories, b.Announced} {
		for i := range list {
			s := &list[i]
			if s.OtherTitle || s.Sponsored || isVideo(*s) || Junk(*s) || !namedSeasonUpdate(*s) {
				continue
			}
			if best == nil || dayOf(s.Published) > dayOf(best.Published) {
				best = s
			}
		}
	}
	// A post within two days that names more changes (Marvel Rivals'
	// balance post over the same update's fixes post, QA v0.93.8).
	if best != nil {
		pick := best
		for _, list := range [][]Story{b.Stories, b.Announced} {
			for i := range list {
				s := &list[i]
				if s.OtherTitle || s.Sponsored || isVideo(*s) || !updateTitle(*s, b.GameName) || !sameGamePost(*s, *best) {
					continue
				}
				// Within two days, the post naming more changes: clearly more
				// (3+), or any more when the pick names fewer than three
				// (Call of Duty: Warzone's Reloaded notes, Dec 2, over MW4's
				// mostly-fixes notes, Dec 3).
				cs, cp := changeScore(*s), changeScore(*pick)
				if d := best.Published.Sub(s.Published); d >= -48*time.Hour && d <= 48*time.Hour && !Junk(*s) && (cs >= cp+3 || (cp < 3 && cs > cp)) {
					pick = s
				}
			}
		}
		return pick
	}
	// No patch notes: the developer's newest post about the game's live
	// content (GTA Online's weekly update), within three weeks.
	for _, list := range [][]Story{b.Stories, b.Announced} {
		for i := range list {
			s := &list[i]
			if s.OtherTitle || s.Sponsored || s.Published.IsZero() || isVideo(*s) || !isOfficial(*s) || Junk(*s) || b.Generated.Sub(liveFrom(*s, b.Generated)) > 21*24*time.Hour {
				continue
			}
			switch intel.TypeOf(s.Item) {
			case intel.TypeTrailer, intel.TypeVideo, intel.TypeStore, intel.TypeEsports, intel.TypePlatform:
				continue
			}
			if reNotUpdatePost.MatchString(s.Title) {
				continue // a soundtrack, a bundle, a stream: not the update (QA v0.93.9: Warframe)
			}
			// An "update available / live" post beats any newer post about
			// it; then the newest.
			lb, ls := best != nil && reLiveUpdate.MatchString(best.Title), reLiveUpdate.MatchString(s.Title)
			if best == nil || (ls && !lb) || (ls == lb && s.Published.After(best.Published)) {
				best = s
			}
		}
	}
	if best != nil {
		return best
	}
	// Still nothing: the developer's own event that Coming up shows as
	// running (started, not ended) is what's live in the game, however old
	// its post (quality gate, v0.95.2-RC2: GTA V's "Los Santos goes
	// snowblind for the holidays" under "No GTA V patch notes").
	now := b.Generated
	if now.IsZero() {
		now = time.Now()
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var at time.Time
	for _, u := range ComingUp(b, now) {
		if u.Reported || u.Start.After(today) || (!u.StartAt.IsZero() && now.Before(u.StartAt)) || (!u.End.IsZero() && u.End.Before(today)) || u.URL == "" {
			continue
		}
		for _, list := range [][]Story{b.Stories, b.Announced} {
			for i := range list {
				s := &list[i]
				if s.URL == u.URL && isOfficial(*s) && !s.OtherTitle && !s.Sponsored && !isVideo(*s) && !Junk(*s) && !reNotUpdatePost.MatchString(s.Title) && (best == nil || u.Start.After(at)) {
					best, at = s, u.Start
				}
			}
		}
	}
	return best
}

var (
	reLiveUpdate    = regexp.MustCompile(`(?i)\bupdate\b.{0,30}\b(available|live|out now|is here)\b|\b(available now|now live|is live|out now)\b`)
	reNotUpdatePost = regexp.MustCompile(`(?i)\b(tennogen|customi[sz]ations?|cosmetics?|skins?|store|shop|packs?|soundtrack|bundles?|wallpapers?|merch|cosplay|devstream|livestream|stream|recap|fan art|art contest|giveaway|sale|discount|interview|podcast|survey)\b`)
)

// liveFrom: when a developer post's content is live: the start date it
// announces ("Diablo III Season 41 begins on December 18"), when that is
// after the post, else the post's own date. Three weeks count from then
// (QA v0.94.8-RC1: Diablo III's Season 41 post, from Nov 27, left the
// Latest update card at 21 days, on the evening the season began).
func liveFrom(s Story, now time.Time) time.Time {
	loc := now.Location()
	if loc == nil {
		loc = time.UTC
	}
	if start, ok := announcedStart(s, loc); ok && start.After(s.Published) {
		return start
	}
	return s.Published
}

// sameGamePost: two posts are about the same update when both come from
// the same source or the developer.
func sameGamePost(a, b Story) bool { return a.Source == b.Source || (isOfficial(a) && isOfficial(b)) }

// changeScore: how many changes a post names with numbers.
func changeScore(s Story) int { return len(OldNewLines(s.Highlights)) + sizedCount(s) }

func dayOf(t time.Time) int { y, m, d := t.Date(); return y*400 + int(m)*32 + d }

// sizedCount: how many named changes with numbers a story gives.
func sizedCount(s Story) int {
	n := 0
	for _, l := range sizedLines(s) {
		if reAnyDigit.MatchString(l) {
			n++
		}
	}
	return n
}

// Change lines as patch notes word them, shortened to "Subject: Stat old →
// new" (one rule for every game; LEARNED_RULES R9).
var (
	// reLeadCategory: a heading in capitals before the subject ("ALL
	// PLATFORMS, Warden: …", "PC ONLY, …").
	reLeadCategory = regexp.MustCompile(`^[A-Z0-9 &/+-]{3,}(,\s+|:\s+)`)
	// reArrowSides: "Stat : 8 / 16 / 24 (+25% AD) ⇒ 12 / 21 / 30 …": the
	// first value each side.
	reArrowSides = regexp.MustCompile(`^(.*?)\s*:?\s*([+-]?\d+(?:\.\d+)?%?(?:\s*-\s*\d+(?:\.\d+)?%?)?)[^⇒→]*?(?:⇒|→|->)\s*([+-]?\d+(?:\.\d+)?%?(?:\s*-\s*\d+(?:\.\d+)?%?)?)`)
	// reFromTo: "Fire rate increased from 6.5 to 7 rounds per second".
	reFromTo = regexp.MustCompile(`(?i)^(.*?)\s+(?:is\s+|was\s+|has been\s+)?(?:increased|decreased|reduced|raised|lowered|changed|adjusted|buffed|nerfed)\s+from\s+([+-]?\d+(?:\.\d+)?(?:%|x\b)?)\s+to\s+([+-]?\d+(?:\.\d+)?(?:%|x\b)?)(.{0,30})`)
	// reWas: "Decreased damage to 13 (was 14)" with its subject before.
	reWas = regexp.MustCompile(`(?i)^(.*?)\bto\s+([+-]?\d+(?:\.\d+)?%?)\s*\(was\s+([+-]?\d+(?:\.\d+)?%?)\)`)
	// reNowLine: Diablo IV's "Before: … / Now: …" pairs; the "Now" line
	// says what it is now.
	// reVerbFromTo: "Captain America: Reduce Living Legend Shield Value
	// from 350 to 300".
	reVerbFromTo = regexp.MustCompile(`(?i)^(.+?):\s*(?:increase[sd]?|reduce[sd]?|decrease[sd]?|raise[sd]?|lower(?:s|ed)?|adjust(?:s|ed)?|change[sd]?)\s+(?:the\s+)?(.+?)\s+from\s+([+-]?\d+(?:\.\d+)?(?:%|s\b|/s|x\b)?)(?:\s*(?:meters?|m\b|seconds?|secs?|ms\b|hp\b|points?|units?))?\s+to\s+([+-]?\d+(?:\.\d+)?(?:%|s\b|/s|x\b)?)(?:\s*(?:meters?|m\b|seconds?|secs?|ms\b|hp\b|points?|units?))?`)
	reValue      = regexp.MustCompile(`[+-]?\d+(?:\.\d+)?(?:%|s\b)?`)
	reTrailVerb  = regexp.MustCompile(`(?i)\s+(increased|decreased|reduced|raised|lowered|changed|adjusted)$`)
	reNowLine    = regexp.MustCompile(`^(.*?):\s*Now:\s*(.+)$`)
)

// OldNewLines: a story's highlights that state a change with numbers,
// shortened: "Akshan, E - Heroic Swing: Damage 8 → 12", "Warden: Fire rate
// 6.5 → 7 rounds per second", "Necromancer: now You gain 5% Critical
// Strike Chance…". A line whose subject is only a category is skipped.
func OldNewLines(hs []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, h := range hs {
		h = strings.TrimSpace(reLeadCategory.ReplaceAllString(h, ""))
		h = strings.TrimSpace(rePatchHeading.ReplaceAllString(h, ""))
		var line string
		switch {
		case arrowLine(h) != "":
			line = arrowLine(h)
			if line == "-" {
				continue // the first values didn't change: not worth a top line
			}
		case reVerbFromTo.MatchString(h):
			m := reVerbFromTo.FindStringSubmatch(h)
			line = strings.TrimSpace(m[1]) + ": " + upperFirst(strings.TrimSpace(m[2])) + " " + m[3] + " → " + m[4]
		case reFromTo.MatchString(h):
			m := reFromTo.FindStringSubmatch(h)
			tail := strings.TrimSpace(m[4])
			if i := strings.IndexAny(tail, ".,;("); i >= 0 {
				tail = strings.TrimSpace(tail[:i])
			}
			line = strings.TrimSpace(m[1]) + " " + m[2] + " → " + m[3]
			if tail != "" && len(strings.Fields(tail)) <= 3 {
				line += " " + tail
			}
		case reToFrom.MatchString(h):
			m := reToFrom.FindStringSubmatch(h)
			line = strings.TrimSpace(m[1]) + " " + m[3] + " → " + m[2]
		case reWas.MatchString(h):
			m := reWas.FindStringSubmatch(h)
			subj := reTrailVerb.ReplaceAllString(strings.TrimSpace(m[1]), "")
			line = subj + " " + m[3] + " → " + m[2]
		case reNowLine.MatchString(h) && reAnyDigit.MatchString(h):
			m := reNowLine.FindStringSubmatch(h)
			line = strings.TrimSpace(m[1]) + ": now " + strings.TrimSpace(m[2])
		default:
			continue
		}
		if lead := strings.SplitN(line, " → ", 2)[0]; !strings.Contains(line, ":") && !strings.Contains(h, ":") && (len(strings.Fields(lead)) < 4 || reDeterminer.MatchString(lead)) {
			continue // no subject named ("Total ammo 31 → 36": of what?)
		}
		if i := strings.Index(line, ":"); i > 0 && shouting(line[:i]) {
			line = titleWords(line[:i]) + line[i:] // "NEW - SPECIALIST" reads as "New - Specialist"
		}
		line = sources.Truncate(line, 110)
		if seen[line] || !ChangeLineOK(line) {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	// One line a subject first (Diablo IV's three Horadric affixes don't
	// crowd out the Necromancer), then the rest.
	var first, rest []string
	subj := map[string]bool{}
	for _, l := range out {
		k := l
		if i := strings.Index(l, ":"); i > 0 {
			k = l[:i]
		}
		if subj[k] {
			rest = append(rest, l)
			continue
		}
		subj[k] = true
		first = append(first, l)
	}
	return append(first, rest...)
}

// arrowLine: "Subject: Stat : 8 / 16 (+25% AD) ⇒ 12 / 21 …" shortened to
// "Subject: Stat 8 → 12"; "-" when the first values are the same; "" when
// the line has no arrow or names nothing before its numbers.
func arrowLine(h string) string {
	i := strings.IndexAny(h, "⇒→")
	if i < 0 {
		if i = strings.Index(h, "->"); i < 0 {
			return ""
		}
	}
	left, right := h[:i], strings.TrimLeft(h[i:], "⇒→->")
	c := strings.LastIndex(left, ":")
	if c <= 0 {
		return ""
	}
	stat, lv := strings.TrimSpace(strings.TrimRight(left[:c], " :")), left[c+1:]
	a, b := reValue.FindString(lv), reValue.FindString(right)
	if stat == "" || a == "" || b == "" {
		return ""
	}
	if a == b {
		return "-"
	}
	return stat + " " + a + " → " + b
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// pairs: the "a → b" pairs a line states.
var rePair = regexp.MustCompile(`([+-]?\d+(?:\.\d+)?)%?s?\s*→\s*([+-]?\d+(?:\.\d+)?)`)

func pairsOf(l string) []string {
	var out []string
	for _, m := range rePair.FindAllStringSubmatch(l, -1) {
		out = append(out, m[1]+">"+m[2])
	}
	return out
}

// reNamedChange: "Heading: Reduced/Increased/Added/Removed/… the thing".
var reNamedChange = regexp.MustCompile(`(?i)^([^:]{2,40}):\s*((?:reduced|increased|decreased|added|removed|adjusted|improved|raised|lowered|reworked|buffed|nerfed|updated|rebalanced)\b.{8,})$`)

// NamedChangeLines: highlights that name a change without numbers; fixes
// of issues are left to the full notes.
func NamedChangeLines(hs []string) []string {
	var out []string
	for _, h := range hs {
		m := reNamedChange.FindStringSubmatch(strings.TrimSpace(h))
		if m == nil {
			m = reNamedChange.FindStringSubmatch(h)
		}
		if m == nil {
			continue
		}
		head := m[1]
		if shouting(head) {
			head = titleWords(head)
		}
		out = append(out, sources.Truncate(head+": "+m[2], 110))
	}
	return out
}

// isOfficial: a post from the game's developer or publisher.
func isOfficial(s Story) bool { return s.Official || s.Kind == "official" || s.Role == "official" }

// rePatchDated: "3.3.1 Build #74542 (All Platforms)—December 15, 2026": a
// build a living patch-notes page added on that day.
var rePatchDated = regexp.MustCompile(`(?i)(?:\bbuild\b|\bhotfix|\bpatch\b|^\s*\d+\.\d+(?:\.\d+)?\b).*?((?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+\d{1,2},\s+\d{4})`)

// PatchDate: when an update post last changed: its newest build date when
// the notes list builds (Diablo IV's page, first posted Nov 24, added 3.3.1
// on Dec 15), else when it was posted.
func PatchDate(p *Story) time.Time {
	t := p.Published
	for _, d := range p.Dated {
		m := rePatchDated.FindStringSubmatch(d)
		if m == nil {
			continue
		}
		for _, f := range []string{"January 2, 2006", "Jan 2, 2006", "Jan. 2, 2006"} {
			if x, err := time.Parse(f, m[1]); err == nil {
				if x.After(t) && x.Before(t.AddDate(0, 6, 0)) {
					t = x.Add(12 * time.Hour)
				}
				break
			}
		}
	}
	return t
}

// IsPatchPost: the post is patch notes or a hotfix, not a content update.
func IsPatchPost(p *Story) bool { return reUpdateTitle.MatchString(p.Title) }

// titleWords: "MAPS & MODES" → "Maps & Modes".
func titleWords(s string) string {
	w := strings.Fields(strings.ToLower(s))
	for i, x := range w {
		w[i] = upperFirst(x)
	}
	return strings.Join(w, " ")
}

// shouting: a heading in capitals ("NEW - SPECIALIST", "MAPS & MODES"),
// not a name in capitals ("C.A.R. SMG").
func shouting(s string) bool {
	long := false
	for _, w := range strings.Fields(s) {
		switch {
		case w == "-" || w == "&" || w == "/" || w == ",":
		case regexp.MustCompile(`^[A-Z]{3,},?$`).MatchString(w):
			long = long || len(w) >= 5
		default:
			return false
		}
	}
	return long
}

// reJunk: headlines that aren't about playing the game: viral and TikTok
// stories, streamer drama, music covers, record-count news (QA v0.93.9
// B119: Minecraft "goes viral on TikTok", CoD "Has Streamers Fighting").
var reJunk = regexp.MustCompile(`(?i)\b(viral|tiktok|drama|exposed|streamers? (are )?(fighting|beef|feud)|fighting each other|rage ?quit|(music |song |kiiri )?cover\b|lyrics?|reacts? to|merch|giveaway|lawsuit|layoffs?|stock price|sales (top|figures|chart))\b`)

// Junk: a story or video that no topic page, video list or update card
// shows: fluff, clickbait, drama, off-topic culture, or a post for
// developers (Roblox DevForum).
func Junk(s Story) bool {
	return reJunk.MatchString(s.Title) || reFluff.MatchString(s.Title) || reDevPlatform.MatchString(s.Title+" "+s.Source) ||
		(s.Kind == "video" && reClickbait.MatchString(s.Title))
}

var (
	// reToFrom: "Horus Lance impact damage against an operator is
	// increased to 80 (from 50)" (Rainbow Six Siege).
	reToFrom = regexp.MustCompile(`(?i)^(.*?)\s+(?:is\s+|are\s+|has been\s+)?(?:increased|decreased|reduced|raised|lowered|changed|adjusted)\s+to\s+([+-]?\d+(?:\.\d+)?(?:%|s\b|x\b)?)[^()]{0,20}\(\s*(?:from|was)\s+([+-]?\d+(?:\.\d+)?(?:%|s\b|x\b)?)`)
	// rePatchHeading: "Y11S3.2 Balancing Patch: …" heads a change line;
	// it isn't the subject.
	rePatchHeading = regexp.MustCompile(`(?i)^[^:]{0,40}\b(patch|update|hotfix(es)?|changes|balancing)\s*:\s*`)
)

// reDeterminer: a change line that starts "The …", "Its …" names no thing
// ("The vehicle's Secondary Weapon damage": which vehicle?).
var reDeterminer = regexp.MustCompile(`(?i)^(the|a|an|this|that|its|their|all|some|each|every)\b`)

// NotAnUpdate: a post that isn't about the game's updates (a referral, a
// FAQ, a store item, a stream), whatever its source (QA v0.94.0 B119: PoE2's
// Patch Notes listed "Refer a Friend").
func NotAnUpdate(title string) bool {
	return reNotUpdatePost.MatchString(title) || reNotUpcoming.MatchString(title)
}

// reDevNews: a developer's video that is something released or
// happening: a music video, a cutscene or animated episode, a special
// program, a version, an update, an event, a season, a livestream, or "is
// here" / "starts now". Trailers, teasers and character clips aren't.
var reDevNews = regexp.MustCompile(`(?i)\b(mv|music video|cutscene|animation|animated (short|episode)|special (program|ep|episode)|version \d[\d.]*|update|event|season \d|livestream|now available|is here|starts now|is live|now live|has begun|out now)\b`)
var reDevNotNews = regexp.MustCompile(`(?i)\b(trailer|teaser|#shorts?|tease)\b`)

// DevNewsVideo: the developer's own release or announcement video, which
// counts as news (QA v0.95.2-RC3: Genshin Impact said "22 new updates"
// over an empty "While you were AFK": HoYoverse posts its news as videos).
func DevNewsVideo(s Story) bool {
	if !(s.Official || s.Role == "official") || s.OtherTitle || s.Sponsored || strings.Contains(s.URL, "/shorts/") {
		return false
	}
	return reDevNews.MatchString(s.Title) && !reDevNotNews.MatchString(s.Title)
}
