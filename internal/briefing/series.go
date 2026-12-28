package briefing

import (
	"html"
	"regexp"
	"strings"
)

// reSeriesNoise: what changes between a channel's episodes of one series
// and nothing else: bracketed asides, dates, years, ordinals, and numbers
// that follow an episode marker (QA v0.94.9-RC2: BG Fox Gaming's daily
// "GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December
// 23rd 2026)" twice in a row on GTA V; Pestily's "LVL 20+ | DAY 2 | SEASON
// 2 START LIVE AND GAMING!" four times on Tarkov). Other numbers are part
// of a name and stay: "Black Ops 6" and "Black Ops 7" are two videos.
var reSeriesNoise = regexp.MustCompile(`(?i)\([^)]*\)|\[[^\]]*\]|\{[^}]*\}|\b(january|february|march|april|may|june|july|august|september|october|november|december|jan|feb|mar|apr|jun|jul|aug|sept?|oct|nov|dec|monday|tuesday|wednesday|thursday|friday|saturday|sunday|today|tonight|daily|weekly)\b|\b(day|part|pt|ep|episode|lvl|level|vol|week|no)\.?\s*#?\d+(\s*[-–+]\s*\d*)?\+?|#\d+|\b\d+(st|nd|rd|th)\b|\b(19|20)\d\d\b`)

var reNonWord = regexp.MustCompile(`[^\pL\pN]+`)

// SeriesStem: a title with what changes between episodes taken out. Two
// videos from one channel with the same stem are episodes of one series.
// A stem under three words says too little to tell videos apart: "".
func SeriesStem(title string) string {
	t := reSeriesNoise.ReplaceAllString(html.UnescapeString(title), " ")
	w := strings.Fields(strings.ToLower(reNonWord.ReplaceAllString(t, " ")))
	if len(w) < 3 {
		return ""
	}
	return strings.Join(w, " ")
}

// oneEpisodePerSeries: a channel's recurring series appears once, its
// newest episode, wherever that one stood in the list. Other videos keep
// their order.
func oneEpisodePerSeries(vs []Story) []Story {
	key := func(s Story) string {
		stem := SeriesStem(s.Title)
		if stem == "" || s.Source == "" {
			return ""
		}
		return strings.ToLower(s.Source) + "\x00" + stem
	}
	newest := map[string]int{}
	for i, s := range vs {
		k := key(s)
		if k == "" {
			continue
		}
		if j, ok := newest[k]; !ok || s.Published.After(vs[j].Published) {
			newest[k] = i
		}
	}
	out := make([]Story, 0, len(vs))
	for i, s := range vs {
		if k := key(s); k != "" && newest[k] != i {
			continue
		}
		out = append(out, s)
	}
	return out
}
