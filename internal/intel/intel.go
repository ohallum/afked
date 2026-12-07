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

// Section is a player-facing part of the briefing.
type Section string

const (
	Updates   Section = "updates"   // patches, buffs, nerfs, fixes, server status
	Meta      Section = "meta"      // what's strong, builds, tier lists, strategies
	Community Section = "community" // what players are talking about
	Viral     Section = "viral"     // funny moments, memes, clips
	Guides    Section = "guides"    // guides, secrets, farming, discoveries
	Events    Section = "events"    // events, free rewards, limited-time
	Dev       Section = "dev"       // announcements, roadmaps, developer responses
	Media     Section = "media"     // top creator videos
	Discovery Section = "discovery" // other games (filled by Recommend, not items)
)

// Order is the display order of item sections.
var Order = []Section{Updates, Meta, Community, Viral, Guides, Media, Events, Dev}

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
}

// Analyze runs the engine over a game's items (already limited to the time
// away and to what the player has not seen).
func Analyze(items []sources.Item, clicks map[Section]int, now time.Time) []Story {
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
		st.Facts = extractFacts(c)
		st.Ends = endDate(c, now)
		if !stillRelevant(st, now) || !useful(st) {
			continue
		}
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
				continue
			}
			older++
		}
		out = append(out, st)
	}
	return out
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
		if len(f) >= n {
			break
		}
		if !have[h] {
			f = append(f, Fact{Kind: "change", Text: h})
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
	case "meta", "guide", "tracker":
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
	best := c[0]
	for _, it := range c[1:] {
		if trust(it) > trust(best) || (trust(it) == trust(best) && it.Engagement > best.Engagement) {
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
var sectionWeight = map[Section]float64{
	Updates: 100, Events: 80, Meta: 75, Dev: 60, Guides: 55, Media: 50, Community: 45, Viral: 35,
}

func score(st Story, clicks map[Section]int, now time.Time) float64 {
	s := sectionWeight[st.Section]
	if st.Lead.Category == sources.CatMaintenance && now.Sub(st.Lead.Published) < 72*time.Hour {
		s += 40 // live server issues first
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
