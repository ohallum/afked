// Package intel is AFKed's local intelligence engine. It turns raw items from
// a game's source profile (official sites, meta sites, Reddit, creators,
// press, Steam) into a briefing a player can act on:
//
//  1. classify each item into a player-facing section (Updates, Meta, ...),
//  2. cluster reports of the same thing across sources,
//  3. verify: label how well supported each story is (Official, Confirmed by
//     N sources, Community report) and never upgrade a rumour,
//  4. extract facts (buffs, nerfs, fixes, deadlines, rewards),
//  5. prioritise by importance to a player, recency, corroboration,
//     engagement and source trust, and drop what is no longer relevant.
//
// Everything is deterministic and runs on the player's PC (no AI API, no
// server). It never writes content: every line shown comes from a source
// item, and empty sections stay empty rather than being filled.
package intel

import (
	"math"
	"sort"
	"strings"
	"time"

	"afked/internal/sources"
)

// Section is a player-facing part of the briefing (founder directive v2 §27).
type Section string

const (
	Meta        Section = "meta"        // What's Dominating Right Now: weapons, builds, tiers, strategies
	Events      Section = "rewards"     // Don't Miss Out: free rewards, drops, events, expiring offers
	Discoveries Section = "discoveries" // Community Discoveries: secrets, hidden areas, new tricks
	Guides      Section = "getahead"    // Get Ahead: progression, farming, settings, how-tos
	Community   Section = "reddit"      // Trending on Reddit: what players are talking about
	Media       Section = "watching"    // Worth Watching: creator videos
	Viral       Section = "culture"     // Gaming Culture: memes, clips, incredible plays
	Updates     Section = "changed"     // What Actually Changed: patches and their implications
	Dev         Section = "dev"         // Developer Watch: statements, responses, interviews
	ComingSoon  Section = "coming"      // Coming Soon: roadmaps, seasons, release dates
	Health      Section = "health"      // Game Health: outages, maintenance, major bugs
	Discovery   Section = "discovery"   // Game Discovery (filled by Recommend, not items)
)

// Order is the default display order (§27); ranking can lift items into
// Before You Play regardless of section.
var Order = []Section{Meta, Events, Discoveries, Guides, Community, Media, Viral, Updates, Dev, ComingSoon, Health}

// Confidence says how well a story is supported. Shown on every card.
type Confidence int

const (
	Reported     Confidence = iota // one non-official source
	PlayerReport                   // one community post (player-reported)
	Confirmed                      // two or more independent publishers
	Official                       // from the developer/publisher
)

func (c Confidence) Label() string {
	switch c {
	case Official:
		return "OFFICIAL"
	case Confirmed:
		return "CONFIRMED"
	case PlayerReport:
		return "PLAYER REPORT"
	default:
		return "REPORTED"
	}
}

// Fact is one concrete, player-relevant change taken verbatim from a source.
type Fact struct {
	Kind string // buff | nerf | fix | change | deadline | reward
	Text string
	// Src: the article (item ID) the fact came from, so a story merged
	// from several reports never mixes their context (BACKLOG P0-1: a
	// Druid section's class carried onto another article's Arcane Shot).
	// "" when unknown (older caches, hand-made facts).
	Src string `json:"src,omitempty"`
}

// Story is one thing worth knowing, possibly reported by several sources.
type Story struct {
	Lead       sources.Item   // the most authoritative report (title, link)
	Members    []sources.Item // every report merged into this story (incl. Lead)
	Section    Section
	Confidence Confidence
	Sources    []string // distinct source names, most trusted first
	Facts      []Fact
	Ends       time.Time // end of an event/offer when stated (zero = unknown)
	Score      float64
	Claim      Claim    // fact / opinion / recommendation / speculation / disputed
	Value      []string // why it earns its place (§26); never empty for shown stories
	Velocity   float64  // community engagement per hour (trending signal)
	Evidence   []Evidence
}

// Analyze runs the engine over a game's items (already limited to the time
// away and to what the player has not seen).
func Analyze(items []sources.Item, clicks map[Section]int, now time.Time) []Story {
	s, _ := AnalyzeStats(items, clicks, now)
	return s
}

// Stats explains what the engine dropped and why (quality reporting).
type Stats struct {
	Dropped  map[string]int      // reason -> stories
	Examples map[string][]string // reason -> up to 3 titles
}

func (s *Stats) drop(reason, title string) {
	s.Dropped[reason]++
	if len(s.Examples[reason]) < 3 {
		s.Examples[reason] = append(s.Examples[reason], title)
	}
}

// AnalyzeStats is Analyze plus the reasons for everything not shown.
func AnalyzeStats(items []sources.Item, clicks map[Section]int, now time.Time) ([]Story, Stats) {
	return analyzeStats(items, clicks, now, false)
}

// AnalyzeHistory analyses history for a quiet screen (always labelled
// Earlier, never new): a story isn't dropped for its age, only when it is
// over (an ended event, a past server issue). Founder, 2026-12-12: Destiny
// 2 showed nothing though Bungie's latest word (the October community
// update, September's "next chapter" announcement) was in the cache;
// freshness rules for news had dropped it from the history too.
func AnalyzeHistory(items []sources.Item, clicks map[Section]int, now time.Time) ([]Story, Stats) {
	return analyzeStats(items, clicks, now, true)
}

func analyzeStats(items []sources.Item, clicks map[Section]int, now time.Time, history bool) ([]Story, Stats) {
	stats := Stats{Dropped: map[string]int{}, Examples: map[string][]string{}}
	var stories []Story
	for _, c := range cluster(items) {
		st := Story{Members: c}
		st.Lead = lead(c)
		st.Section = Classify(st.Lead)
		// A cluster that includes a patch/maintenance item is an update.
		for _, m := range c {
			if s := Classify(m); s == Updates && st.Section != Updates && isPatchy(m) {
				st.Section = Updates
			}
		}
		st.Confidence, st.Sources = confidence(c)
		st.Evidence = buildEvidence(c)
		st.Facts = extractFacts(c)
		st.Ends = endDate(c, now)
		if over := (!st.Ends.IsZero() && st.Ends.Before(now)) || st.Section == Health || st.Lead.Category == sources.CatMaintenance; (history && over) || (!history && !stillRelevant(st, now)) {
			stats.drop("no longer relevant ("+string(st.Section)+")", st.Lead.Title)
			continue
		}
		if !useful(st) {
			stats.drop("junk filter ("+string(st.Section)+")", st.Lead.Title)
			continue
		}
		st.Claim = claimOf(st)
		st.Value = valueOf(st)
		if len(st.Value) == 0 {
			stats.drop("value filter ("+string(st.Section)+")", st.Lead.Title)
			continue // fails the AFKed value filter
		}
		st.Velocity = velocity(st, now)
		st.Score = score(st, clicks, now)
		stories = append(stories, st)
	}
	sort.SliceStable(stories, func(i, j int) bool {
		if stories[i].Score != stories[j].Score {
			return stories[i].Score > stories[j].Score
		}
		return stories[i].Lead.Published.After(stories[j].Lead.Published)
	})
	// Returning after a long break: keep the 3 most important lasting
	// changes older than three weeks, not every patch since.
	out, older := stories[:0], 0
	for _, st := range stories {
		if (st.Section == Updates || st.Section == Meta) && now.Sub(st.Lead.Published) > 21*24*time.Hour {
			if older >= 3 {
				stats.drop("older than 3 weeks (cap 3)", st.Lead.Title)
				continue
			}
			older++
		}
		out = append(out, st)
	}
	return out, stats
}

// PatchFacts lists up to n concrete changes from one patch-notes item.
func PatchFacts(it sources.Item, n int) []Fact {
	f := extractFactsN([]sources.Item{it}, n)
	// Patch notes: every listed change matters, classified or not.
	have := map[string]bool{}
	for _, x := range f {
		have[x.Text] = true
	}
	for _, h := range it.Highlights {
		if JunkLine(h) || (!it.Official && ReportedSpeech(h)) {
			continue
		}
		if len(f) >= n {
			break
		}
		if !have[h] {
			f = append(f, Fact{Kind: "change", Text: StripSectionLabel(h)})
		}
	}
	return f
}

func isPatchy(it sources.Item) bool {
	return it.Category == sources.CatPatch || it.Category == sources.CatMaintenance
}

// trust ranks source roles: developer > dedicated game sites > press >
// creators > community.
func trust(it sources.Item) int {
	switch roleOf(it) {
	case "official", "dev":
		return 5
	case "meta", "guide", "tracker", "site":
		return 4
	case "press":
		return 3
	case "creator":
		return 2
	default:
		return 1
	}
}

func roleOf(it sources.Item) string {
	if it.Role != "" {
		return it.Role
	}
	switch {
	case it.Official:
		return "official"
	case it.Kind == "video":
		return "creator"
	case it.Kind == "":
		return "official" // Steam News etc. predate roles
	}
	return it.Kind
}

func lead(c []sources.Item) sources.Item {
	// The result leads a tournament's own preview (content audit
	// 2026-12-14 P0-2, CS2: Valve's "Grand Finals on Sunday" post led the
	// story after FURIA had won).
	for _, it := range c {
		if IsEsportsResult(it.Title) {
			for _, o := range c {
				if o.ID != it.ID && !IsEsportsResult(o.Title) && it.Published.After(o.Published) {
					return newestResult(c)
				}
			}
		}
	}
	best := c[0]
	for _, it := range c[1:] {
		if trust(it) != trust(best) {
			if trust(it) > trust(best) {
				best = it
			}
			continue
		}
		// Equally trusted: the written post leads its own trailer, as it
		// carries the details (founder, 2026-12-14: Dota 2's new hero was
		// filed as a video and never reached the catch-up).
		if v, bv := it.Category == sources.CatVideo, best.Category == sources.CatVideo; v != bv {
			if !v {
				best = it
			}
			continue
		}
		if it.Engagement > best.Engagement {
			best = it
		}
	}
	return best
}

func confidence(c []sources.Item) (Confidence, []string) {
	seen := map[string]bool{}
	var names []string
	official, communityOnly := false, true
	sorted := append([]sources.Item(nil), c...)
	sort.SliceStable(sorted, func(i, j int) bool { return trust(sorted[i]) > trust(sorted[j]) })
	for _, it := range sorted {
		r := roleOf(it)
		if r == "official" || r == "dev" || it.DevPost {
			official = true
		}
		if r != "community" {
			communityOnly = false
		}
		pub := it.Publisher
		if pub == "" {
			pub = it.Source
		}
		if !seen[pub] {
			seen[pub] = true
			names = append(names, it.Source)
		}
	}
	switch {
	case official:
		return Official, names
	case len(names) >= 2:
		return Confirmed, names
	case communityOnly:
		return PlayerReport, names
	}
	return Reported, names
}

// Section weights: what a returning player most needs first.
// Value to a returning player (§25): what helps them play, earn, discover
// or avoid missing out comes first; a valuable Reddit discovery can outrank
// an official post.
var sectionWeight = map[Section]float64{
	Health: 70, Updates: 80, Events: 85, Meta: 85, Discoveries: 80, Guides: 70,
	ComingSoon: 60, Dev: 55, Media: 55, Community: 50, Viral: 40,
}

func score(st Story, clicks map[Section]int, now time.Time) float64 {
	s := sectionWeight[st.Section]
	if st.Section == Health && now.Sub(st.Lead.Published) < 24*time.Hour {
		s += 30 // a live outage matters for today's session
	}
	age := now.Sub(st.Lead.Published).Hours() / 24
	if age < 0 {
		age = 0
	}
	s += 30 * math.Exp(-age/7)
	s += float64(len(st.Sources)-1) * 8 // corroborated across sources
	s += float64(st.Confidence) * 3
	s += float64(len(st.Facts)) * 2
	eng := 0
	for _, m := range st.Members {
		eng += m.Engagement + m.Comments/2
	}
	if eng > 0 {
		s += math.Min(20, 4*math.Log10(float64(eng)+1))
	}
	if st.Velocity > 0 {
		s += math.Min(12, 3*math.Log10(st.Velocity+1)) // trending now, not just big
	}
	if st.Claim == ClaimSpeculation {
		s -= 15
	}
	if v := st.Lead.Views; v > 0 {
		s += math.Min(20, 3.5*math.Log10(float64(v)+1))
	}
	if st.Lead.Category == sources.CatSale {
		s -= 30 // offers after real events
	}
	if !st.Ends.IsZero() && st.Ends.Sub(now) < 72*time.Hour {
		s += 15 // ends soon: act now
	}
	if n := clicks[st.Section]; n > 0 {
		s += math.Min(10, 2*math.Log2(float64(n)+1)) // local personalisation
	}
	return s
}

// stillRelevant drops what a player returning today no longer needs.
func stillRelevant(st Story, now time.Time) bool {
	const day = 24 * time.Hour
	if !st.Ends.IsZero() && st.Ends.Before(now) {
		return false // the event/offer is over
	}
	age := now.Sub(st.Lead.Published)
	switch st.Section {
	case Updates:
		if st.Lead.Category == sources.CatMaintenance {
			return age < 3*day
		}
		return true // lasting changes from the time away; older ones capped in Analyze
	case Meta:
		return age < 30*day
	case Guides:
		return age < 45*day
	case Events:
		return age < 14*day || !st.Ends.IsZero()
	case Viral:
		return age < 7*day
	case Media:
		return age < 14*day
	case Health:
		return age < 4*day
	case Discoveries:
		return age < 21*day
	case ComingSoon:
		return age < 45*day
	case Community:
		return age < 10*day
	case Dev:
		if st.Lead.Category == sources.CatNews {
			return age < 14*day
		}
		return age < 30*day
	default:
		return age < 30*day
	}
}

// FirstLine is the single most useful line for a story: a concrete fact
// when one exists, else the source's own headline.
func (st Story) FirstLine() string {
	for _, f := range st.Facts {
		if f.Kind != "deadline" {
			return f.Text
		}
	}
	if len(st.Lead.Highlights) > 0 && st.Section != Viral && st.Section != Community {
		return st.Lead.Highlights[0]
	}
	return strings.TrimSpace(st.Lead.Title)
}

// IDs lists every merged item ID (for "never repeat").
func (st Story) IDs() []string {
	out := make([]string, 0, len(st.Members))
	for _, m := range st.Members {
		out = append(out, m.ID)
	}
	return out
}

// velocity: community engagement per hour since posting.
func velocity(st Story, now time.Time) float64 {
	best := 0.0
	for _, m := range st.Members {
		if m.Engagement <= 0 {
			continue
		}
		h := now.Sub(m.Published).Hours()
		if h < 1 {
			h = 1
		}
		if v := float64(m.Engagement+m.Comments) / h; v > best {
			best = v
		}
	}
	return best
}

// LeadOf: the item a merged story is told from (exported for tests).
func LeadOf(c []sources.Item) sources.Item { return lead(c) }

// newestResult: the newest tournament result in a cluster.
func newestResult(c []sources.Item) sources.Item {
	var best sources.Item
	for _, it := range c {
		if IsEsportsResult(it.Title) && (best.ID == "" || it.Published.After(best.Published)) {
			best = it
		}
	}
	return best
}
