// Package briefing turns raw items into the "While You Were AFK..." feed:
// only what is new to this player, most important first, never recycled.
package briefing

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// Copy: docs/spec/master-handoff-v1.0.md (governing) and docs/spec/brand-afked.md.
const (
	Headline         = "While You Were AFK..."
	HeadlinePrefix   = "While You Were AFK — "
	SubtitleNews     = "Everything worth knowing since your last session."
	CompleteLabel    = "Update Complete." // brand amendment v1.1 §10: only after a successful check
	SubtitleFirst    = "Found your game. We've got you."
	SubtitleCaughtUp = "All caught up. Time to play."
	SubtitleLoading  = "Welcome back. Checking what you missed…"
	SubtitleFailed   = "Couldn't check for updates right now."
	SubtitleNoSource = "No briefing sources for this game yet. Game on."
	OfflineNote      = "Couldn't check for updates right now."
	DismissLabel     = "Time to Play"
	MaxStories       = 20
	// SponsorSlot is where the single sponsored card goes: after the most
	// important stories, never first (docs/adr/0006-monetization-slot.md).
	SponsorSlot = 2
)

// relevantNow keeps the briefing about the present (founder feedback,
// 2026-12-06: "it's going way back in time, I need relevant info now").
// Time-limited posts only while current; lasting changes from the time away
// are kept, but only the top 3 older than three weeks. Input is ranked.
func relevantNow(in []Story, now time.Time) []Story {
	const day = 24 * time.Hour
	out := in[:0]
	older := 0
	for _, s := range in {
		age := now.Sub(s.Published)
		switch s.Category {
		case sources.CatMaintenance:
			if age > 3*day {
				continue
			}
		case sources.CatEvent, sources.CatSale, sources.CatNews, sources.CatVideo:
			if age > 14*day {
				continue
			}
		case sources.CatGuide:
			if age > 30*day {
				continue
			}
		case sources.CatPatch, sources.CatUpdate, sources.CatMeta:
			if age > 21*day {
				if older >= 3 {
					continue
				}
				older++
			}
		default:
			if age > 14*day {
				continue
			}
		}
		if s.Kind == "community" && age > 14*day {
			continue
		}
		out = append(out, s)
	}
	return out
}

// NewsCount returns the number of non-sponsored stories.
func (b Briefing) NewsCount() int {
	n := 0
	for _, s := range b.Stories {
		if !s.Sponsored {
			n++
		}
	}
	return n
}

// SponsoredItem returns the sponsored story, if any.
func (b Briefing) SponsoredItem() *Story {
	for i := range b.Stories {
		if b.Stories[i].Sponsored {
			return &b.Stories[i]
		}
	}
	return nil
}

// State says how fresh the briefing honestly is (master handoff §05: never
// invent freshness).
type State int

const (
	StateFresh       State = iota // stories from a fresh fetch (or fresh cache)
	StateRefreshing               // stories from cache while a refresh runs
	StateCached                   // stories from cache; refresh failed
	StateLoading                  // nothing cached yet; first fetch running
	StateUnavailable              // nothing cached and the fetch failed
	StateCaughtUp                 // fresh data, nothing new for this player
	StateNoSource                 // recognised game without an approved source
)

// Story is one ranked feed entry.
type Story struct {
	sources.Item
	Score     float64
	Highlight bool // must-know: active server issues and patches
	Sponsored bool // paid placement; always labelled
}

// Briefing is everything the overlay renders.
type Briefing struct {
	GameKey   string
	GameName  string
	Headline  string // "While You Were AFK — 3 days"
	Subtitle  string
	Stories   []Story
	CaughtUp  bool
	Sources   []string
	Generated time.Time
	Offline   bool // content came from cache because refresh failed
	NoSources bool // recognised game with no approved source yet
	State     State
	Status    string    // one-line freshness status for the header
	CachedAt  time.Time // when the shown data was fetched (zero = unknown)
	Complete  bool      // briefing operation succeeded: show "Update Complete." + 100% bar
	// BigPicture is a 2–5 line recap of the most important concrete changes
	// across the top stories (approved reference: "The Big Picture").
	BigPicture []string
	AwayFrom   time.Time // start of the time away (zero = unknown)
}

// Input gathers what Build needs.
type Input struct {
	GameKey        string
	GameName       string
	Items          []sources.Item
	Game           *store.GameState // nil on first launch
	Settings       store.Settings
	Clicks         map[sources.Category]int
	LastPlayedHint time.Time // from the launcher, if we have no history yet
	Now            time.Time
	Offline        bool // the refresh failed (FetchFailed)
	NoSources      bool
	Fetching       bool          // a refresh is in progress
	CachedAt       time.Time     // FetchedAt of the data in Items (zero = none)
	Sponsored      *sources.Item // optional; shown only alongside real stories
}

// Category weights follow the content hierarchy in docs/spec/brand-afked.md
// §5: important changes since last session (live server issues) > official
// updates/patch notes > events and opportunities > upcoming content >
// general news > sales. Meta/community/guide categories arrive with sources
// that provide them.
var weight = map[sources.Category]float64{
	sources.CatMaintenance: 100,
	sources.CatPatch:       90,
	sources.CatEvent:       60,
	sources.CatUpdate:      50,
	sources.CatNews:        40,
	sources.CatSale:        15,
	sources.CatMeta:        70,
	sources.CatGuide:       52,
	sources.CatVideo:       45,
}

// Score ranks one item for this player.
func Score(it sources.Item, clicks map[sources.Category]int, now time.Time) float64 {
	age := now.Sub(it.Published).Hours() / 24
	if age < 0 {
		age = 0
	}
	w := weight[it.Category]
	if it.Category == sources.CatMaintenance && age > 3 {
		w = 30 // old maintenance notices are no longer actionable
	}
	recency := 30 * math.Exp(-age/10) // strongly favour what is current
	affinity := math.Min(10, float64(clicks[it.Category])*2)
	trust := 0.0
	if it.Official {
		trust = 6 // official facts edge out opinions on the same topic
	}
	return w + recency + affinity + trust
}

// Build assembles a briefing. It never re-surfaces stories already shown to
// this player for this game (docs/spec/brand-afked.md §5: "Do not manufacture content or repeat
// irrelevant stories").
func Build(in Input) Briefing {
	b := Briefing{GameKey: in.GameKey, GameName: in.GameName, Generated: in.Now, Offline: in.Offline, NoSources: in.NoSources, CachedAt: in.CachedAt}

	var lastPlayed time.Time
	firstTime := in.Game == nil || in.Game.Launches == 0
	if in.Game != nil && !in.Game.LastEnd.IsZero() {
		lastPlayed = in.Game.LastEnd
	} else if !in.LastPlayedHint.IsZero() {
		lastPlayed = in.LastPlayedHint
	}
	// Never briefed with stories yet: the real time away is the launcher's
	// last-played time from before AFKed, not AFKed's own recent sessions.
	if in.Game != nil && !in.Game.AwaySince.IsZero() && len(in.Game.Shown) == 0 &&
		(lastPlayed.IsZero() || in.Game.AwaySince.Before(lastPlayed)) {
		lastPlayed = in.Game.AwaySince
	}
	b.Headline = Headline
	b.AwayFrom = lastPlayed
	if !lastPlayed.IsZero() {
		b.Headline = HeadlinePrefix + AwayFor(lastPlayed, in.Now)
	}

	// "While you were AFK" window: everything since the player's last
	// session (ours, or the launcher's last-played time on the first
	// briefing), at least the recent lookback and at most a year back.
	// Stories already shown are excluded separately, so nothing repeats.
	// (Fixed after the first real run: a first launch only looked back 30
	// days, so a player returning after months saw "All caught up".)
	recent := in.Settings.FirstRunLookbackD
	if !firstTime {
		recent = 90
	}
	cutoff := in.Now.AddDate(0, 0, -recent)
	if !lastPlayed.IsZero() && lastPlayed.Before(cutoff) {
		cutoff = lastPlayed.Add(-24 * time.Hour) // include news from the day they last played
	}
	if floor := in.Now.AddDate(-1, 0, 0); cutoff.Before(floor) {
		cutoff = floor
	}

	seenTitle := map[string]bool{}
	srcSet := map[string]bool{}
	for _, it := range in.Items {
		if it.Published.Before(cutoff) || it.Published.After(in.Now.Add(24*time.Hour)) {
			continue
		}
		if in.Game != nil {
			if _, shown := in.Game.Shown[it.ID]; shown {
				continue
			}
		}
		if on, ok := in.Settings.Categories[it.Category]; ok && !on {
			continue
		}
		// Duplicates: same original link, or the same headline on the same
		// day. Publishers reuse headlines ("Counter-Strike 2 Update" for
		// every patch), so a headline alone is not a duplicate.
		nt := normTitle(it.Title) + "|" + it.Published.UTC().Format("2006-01-02")
		cu := canonicalURL(it.URL)
		if seenTitle[nt] || (cu != "" && seenTitle["url:"+cu]) {
			continue
		}
		seenTitle[nt] = true
		if cu != "" {
			seenTitle["url:"+cu] = true
		}
		s := Story{Item: it, Score: Score(it, in.Clicks, in.Now)}
		s.Highlight = it.Category == sources.CatPatch ||
			(it.Category == sources.CatMaintenance && in.Now.Sub(it.Published) < 72*time.Hour)
		b.Stories = append(b.Stories, s)
		srcSet[it.Source] = true
	}
	sort.SliceStable(b.Stories, func(i, j int) bool {
		if b.Stories[i].Score != b.Stories[j].Score {
			return b.Stories[i].Score > b.Stories[j].Score
		}
		return b.Stories[i].Published.After(b.Stories[j].Published)
	})
	b.Stories = relevantNow(b.Stories, in.Now)
	if len(b.Stories) > MaxStories {
		b.Stories = b.Stories[:MaxStories]
	}
	// One sponsored card at most, only in a real briefing (never in the
	// compact caught-up state, never as the first item).
	if in.Sponsored != nil && in.Settings.ShowSponsored && len(b.Stories) > 0 {
		sp := Story{Item: *in.Sponsored, Sponsored: true}
		sp.Category = sources.CatSponsored
		pos := SponsorSlot
		if pos > len(b.Stories) {
			pos = len(b.Stories)
		}
		b.Stories = append(b.Stories[:pos], append([]Story{sp}, b.Stories[pos:]...)...)
	}
	for s := range srcSet {
		b.Sources = append(b.Sources, s)
	}
	sort.Strings(b.Sources)

	news := b.NewsCount()
	if news >= 2 {
		seen := map[string]bool{}
		for _, s := range b.Stories {
			if s.Sponsored || len(b.BigPicture) >= 5 {
				continue
			}
			line := s.Title
			if len(s.Highlights) > 0 {
				line = s.Highlights[0]
			}
			if k := strings.ToLower(line); !seen[k] {
				seen[k] = true
				b.BigPicture = append(b.BigPicture, line)
			}
		}
	}
	haveData := !in.CachedAt.IsZero()
	switch {
	case in.NoSources:
		b.State = StateNoSource
	case news > 0 && in.Offline:
		b.State = StateCached
	case news > 0 && in.Fetching:
		b.State = StateRefreshing
	case news > 0:
		b.State = StateFresh
	case in.Fetching:
		b.State = StateLoading
	case in.Offline || !haveData:
		b.State = StateUnavailable
	default:
		b.State = StateCaughtUp
	}
	if news == 0 {
		// No ad without real stories (ADR-0006).
		b.Stories = nil
	}
	b.CaughtUp = b.State == StateCaughtUp
	switch b.State {
	case StateNoSource:
		b.Subtitle = SubtitleNoSource
	case StateCaughtUp:
		b.Subtitle = SubtitleCaughtUp
		b.Complete = true
	case StateLoading:
		b.Subtitle = SubtitleLoading
		b.Status = "Checking for updates…"
	case StateUnavailable:
		b.Subtitle = SubtitleFailed
		if haveData {
			b.Status = "Last checked " + Ago(in.CachedAt, in.Now)
		}
	default:
		if firstTime && lastPlayed.IsZero() {
			b.Subtitle = SubtitleFirst
		} else {
			b.Subtitle = SubtitleNews
		}
		switch b.State {
		case StateFresh:
			b.Status = plural(news, "new update")
			b.Complete = true
		case StateRefreshing:
			b.Status = "Saved " + Ago(in.CachedAt, in.Now) + " · checking for more"
		case StateCached:
			b.Status = "Saved " + Ago(in.CachedAt, in.Now) + " · " + strings.TrimSuffix(OfflineNote, ".")
		}
	}
	return b
}

// MarkShown records the briefing's stories as seen for this game.
func MarkShown(g *store.GameState, b Briefing, now time.Time) {
	if g.Shown == nil {
		g.Shown = map[string]int64{}
	}
	for _, s := range b.Stories {
		if s.Sponsored {
			continue // ads are frequency-capped separately
		}
		if _, ok := g.Shown[s.ID]; !ok {
			g.Shown[s.ID] = now.Unix()
		}
	}
}

// canonicalURL drops scheme, "www.", query, fragment and trailing slash so
// the same article linked two ways dedupes.
func canonicalURL(u string) string {
	u = strings.ToLower(strings.TrimSpace(u))
	for _, p := range []string{"https://", "http://"} {
		u = strings.TrimPrefix(u, p)
	}
	u = strings.TrimPrefix(u, "www.")
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	return strings.TrimRight(u, "/")
}

func normTitle(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// AwayFor describes time since the last session for the overlay headline:
// "Since your last session", "Since yesterday", "3 days", "2 weeks",
// "4 months", "1 year".
func AwayFor(last, now time.Time) string {
	d := now.Sub(last)
	days := int(d.Hours() / 24)
	plural := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit
		}
		return fmt.Sprintf("%d %ss", n, unit)
	}
	switch {
	case d < 24*time.Hour:
		return "Since your last session"
	case d < 48*time.Hour:
		return "Since yesterday"
	case days < 14:
		return plural(days, "day")
	case days < 60:
		return plural(days/7, "week")
	case days < 365:
		return plural(days/30, "month")
	default:
		return plural(days/365, "year")
	}
}

// Ago formats a past time compactly: "just now", "5m ago", "3h ago",
// "yesterday", "4 days ago", "Nov 28", "Nov 28, 2025".
func Ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < 0:
		return "upcoming"
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "yesterday"
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
	case t.Year() == now.Year():
		return t.Format("Jan 2")
	default:
		return t.Format("Jan 2, 2006")
	}
}
