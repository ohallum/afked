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

// Copy approved in docs/spec/brand-afked.md (§5 overlay, §6 microcopy).
const (
	Headline         = "While You Were AFK..."
	HeadlinePrefix   = "While You Were AFK — "
	SubtitleNews     = "Welcome back. Here's what you missed."
	SubtitleFirst    = "Found your game. We've got you."
	SubtitleCaughtUp = "All caught up. Game on."
	SubtitleNoSource = "No briefing sources for this game yet. Game on."
	OfflineNote      = "Couldn't check for updates right now."
	DismissLabel     = "Time to Play"
	MaxStories       = 20
	// SponsorSlot is where the single sponsored card goes: after the most
	// important stories, never first (docs/adr/0006-monetization-slot.md).
	SponsorSlot = 2
)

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
	Offline        bool
	NoSources      bool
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
	recency := 20 * math.Exp(-age/7)
	affinity := math.Min(10, float64(clicks[it.Category])*2)
	return w + recency + affinity
}

// Build assembles a briefing. It never re-surfaces stories already shown to
// this player for this game (docs/spec/brand-afked.md §5: "Do not manufacture content or repeat
// irrelevant stories").
func Build(in Input) Briefing {
	b := Briefing{GameKey: in.GameKey, GameName: in.GameName, Generated: in.Now, Offline: in.Offline, NoSources: in.NoSources}

	var lastPlayed time.Time
	firstTime := in.Game == nil || in.Game.Launches == 0
	if in.Game != nil && !in.Game.LastEnd.IsZero() {
		lastPlayed = in.Game.LastEnd
	} else if !in.LastPlayedHint.IsZero() {
		lastPlayed = in.LastPlayedHint
	}
	b.Headline = Headline
	if !lastPlayed.IsZero() {
		b.Headline = HeadlinePrefix + AwayFor(lastPlayed, in.Now)
	}

	cutoff := in.Now.AddDate(0, 0, -in.Settings.FirstRunLookbackD)
	if !firstTime {
		// Returning player: anything new since we last briefed, but never
		// older than 90 days (keeps a long break useful, not overwhelming).
		cutoff = in.Now.AddDate(0, 0, -90)
		if !lastPlayed.IsZero() && lastPlayed.Before(cutoff) {
			cutoff = lastPlayed
		}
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
		nt := normTitle(it.Title)
		if seenTitle[nt] {
			continue // duplicate story
		}
		seenTitle[nt] = true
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

	b.CaughtUp = len(b.Stories) == 0
	switch {
	case b.CaughtUp && in.NoSources:
		b.Subtitle = SubtitleNoSource
	case b.CaughtUp:
		b.Subtitle = SubtitleCaughtUp
	case firstTime && lastPlayed.IsZero():
		b.Subtitle = SubtitleFirst
	default:
		b.Subtitle = SubtitleNews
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

func normTitle(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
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
