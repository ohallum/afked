// Package briefing turns raw items into the "While You Were Gone" feed:
// only what is new to this player, most important first, never recycled.
package briefing

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"gameintel/internal/sources"
	"gameintel/internal/store"
)

// Copy approved in docs/spec/brand-positioning.md §6.
const (
	GreetingBack     = "Welcome back."
	GreetingFirst    = "Welcome."
	SubtitleNews     = "Here's what happened while you were gone."
	SubtitleCaughtUp = "You're all caught up. Enjoy your game."
	SubtitleNoSource = "We're not tracking news for this game yet. Enjoy your game."
	DismissLabel     = "Caught Up. Let's Play."
	MaxStories       = 20
)

// Story is one ranked feed entry.
type Story struct {
	sources.Item
	Score     float64
	Highlight bool // must-know: active server issues and patches
}

// Briefing is everything the overlay renders.
type Briefing struct {
	GameKey   string
	GameName  string
	Greeting  string
	Subtitle  string
	AwayLine  string // e.g. "Last played 3 days ago"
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
}

// Category weights follow the content priority order in the brand spec §6:
// what the player missed (live server issues) > patches/hotfixes > events
// and limited-time opportunities > upcoming content > general news > sales.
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
// this player for this game (brand spec §6: "show only meaningful new
// information ... rather than recycling old stories").
func Build(in Input) Briefing {
	b := Briefing{GameKey: in.GameKey, GameName: in.GameName, Generated: in.Now, Offline: in.Offline, NoSources: in.NoSources}

	var lastPlayed time.Time
	firstTime := in.Game == nil || in.Game.Launches == 0
	if in.Game != nil && !in.Game.LastEnd.IsZero() {
		lastPlayed = in.Game.LastEnd
	} else if !in.LastPlayedHint.IsZero() {
		lastPlayed = in.LastPlayedHint
	}
	b.Greeting = GreetingBack
	if firstTime && lastPlayed.IsZero() {
		b.Greeting = GreetingFirst
	}
	if !lastPlayed.IsZero() {
		b.AwayLine = "Last played " + Ago(lastPlayed, in.Now)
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
	for s := range srcSet {
		b.Sources = append(b.Sources, s)
	}
	sort.Strings(b.Sources)

	b.CaughtUp = len(b.Stories) == 0
	if b.CaughtUp && in.NoSources {
		b.Subtitle = SubtitleNoSource
	} else if b.CaughtUp {
		b.Subtitle = SubtitleCaughtUp
	} else {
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
		if _, ok := g.Shown[s.ID]; !ok {
			g.Shown[s.ID] = now.Unix()
		}
	}
}

func normTitle(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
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
