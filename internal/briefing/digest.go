package briefing

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Digest is the in-app reading experience for one story (In-App Content
// Consumption Mandate, 2026-12-07): the intelligence itself, condensed by
// AFKed, so the player understands it without leaving. Text rule: AFKed's
// own condensation is unlimited; verbatim source text is at most
// MaxQuotesPerSource sentences of at most MaxQuoteChars each, attributed.
type Digest struct {
	Headline  string        // states the finding
	Section   intel.Section // where it belongs
	Kind      string        // article | patch | video | discussion
	Claim     intel.Claim
	Published time.Time
	KeyPoints []DigestPoint // AFKed's condensation (facts, numbers, timing)
	Quotes    []Quote       // short verbatim lines, attributed
	Why       string        // why it matters
	Do        string        // what the player can do with it
	Disputed  []string      // disagreements between sources
	Sources   []Attribution // every source that reported it, most trusted first
	ReadMins  int           // estimated reading time of this digest
	Limited   bool          // only a headline/excerpt was available
	LimitNote string
	Video     *VideoInfo // for videos: creator, views, length of watch
	Original  Attribution
}

// DigestPoint is one condensed point; Kind is a fact kind (buff, nerf,
// fix, visual, deadline...) or "point".
type DigestPoint struct {
	Kind string
	Text string
}

// Quote is a short verbatim line from a source.
type Quote struct {
	Text   string
	Source string
}

// Attribution names a source and links to it.
type Attribution struct {
	Name string
	URL  string
	Role string // official | press | video | community
	When time.Time
}

// VideoInfo describes a video without leaving AFKed.
type VideoInfo struct {
	Creator    string
	ChannelURL string
	Views      int
}

const (
	MaxQuotesPerSource = 3
	MaxQuoteChars      = 200
)

var reSentence = regexp.MustCompile(`[^.!?]+[.!?]+`)

// DigestFor builds the reader for a story. It works from what AFKed has
// already fetched and cached, so it is instant and works offline.
func DigestFor(b Briefing, s Story, now time.Time) Digest {
	d := Digest{Headline: s.Title, Section: s.Section, Claim: s.Claim, Published: s.Published, Kind: "article"}
	switch {
	case s.Category == sources.CatVideo || s.Kind == "video":
		d.Kind = "video"
	case s.Category == sources.CatPatch || len(s.Facts) >= 3:
		d.Kind = "patch"
	case s.Kind == "community":
		d.Kind = "discussion"
	}
	if e := b.Edge; e != nil && e.Story.ID == s.ID {
		if e.Headline != "" {
			d.Headline = e.Headline
		}
		// Only concrete reasons (a sized change, real engagement); never
		// AFKed's internal ranking labels ("You'd have searched for this").
		internal := map[string]bool{}
		for _, v := range s.Value {
			internal[v] = true
		}
		var parts []string
		for _, p := range strings.Split(e.Why, " · ") {
			if p != "" && !internal[p] && !strings.HasPrefix(p, "Backed by") {
				parts = append(parts, p)
			}
		}
		d.Why = strings.Join(parts, " · ")
		if specificDo(e.Do) {
			d.Do = e.Do
		}
	}

	// AFKed's condensation: concrete changes first, with their sizes.
	if len(s.Facts) > 0 {
		sum := intel.Summarize(s.Facts)
		if c := countsLine(sum); c != "" {
			d.KeyPoints = append(d.KeyPoints, DigestPoint{"point", c})
		}
		seen := map[string]bool{}
		for _, c := range sum.Biggest {
			d.KeyPoints = append(d.KeyPoints, DigestPoint{c.Kind, c.Compact()})
			seen[c.Text] = true
		}
		for _, f := range s.Facts {
			if seen[f.Text] || f.Kind == "fix" {
				continue
			}
			d.KeyPoints = append(d.KeyPoints, DigestPoint{f.Kind, f.Text})
			seen[f.Text] = true
		}
	}
	if !s.Ends.IsZero() && s.Ends.After(now) {
		d.KeyPoints = append(d.KeyPoints, DigestPoint{"deadline", s.EndsIn(now) + " (" + s.Ends.Format("Jan 2") + ")"})
	}
	if n := len(s.Sources); n > 1 {
		d.KeyPoints = append(d.KeyPoints, DigestPoint{"point", fmt.Sprintf("Reported by %d sources: %s", n, strings.Join(s.Sources, ", "))})
	}

	// Short verbatim lines, attributed, capped per source.
	perSource := map[string]int{}
	norm := func(x string) string { return strings.ToLower(strings.Trim(strings.TrimSpace(x), ".!")) }
	factText := map[string]bool{}
	for _, f := range s.Facts {
		factText[norm(f.Text)] = true
	}
	addQuote := func(text, src string) {
		text = strings.TrimSpace(text)
		if factText[norm(text)] {
			return // already a key point: nothing repeats
		}
		if text == "" || perSource[src] >= MaxQuotesPerSource || len([]rune(text)) > MaxQuoteChars || len([]rune(text)) < 25 {
			return
		}
		for _, q := range d.Quotes {
			if strings.EqualFold(q.Text, text) {
				return
			}
		}
		perSource[src]++
		d.Quotes = append(d.Quotes, Quote{text, src})
	}
	for _, h := range s.Highlights {
		addQuote(h, s.Source)
	}
	for _, t := range s.TLDR {
		addQuote(t, s.Source)
	}
	if len(d.Quotes) == 0 && s.Summary != "" {
		for _, m := range reSentence.FindAllString(s.Summary, -1) {
			addQuote(m, s.Source)
		}
	}
	for _, ev := range s.Evidence {
		switch ev.Kind {
		case "contradiction":
			d.Disputed = append(d.Disputed, ev.Source+": "+ev.Text)
		case "limitation":
			addQuote(ev.Text, ev.Source)
		}
	}

	// Attribution: the lead first, then every other report.
	d.Original = Attribution{Name: s.Source, URL: s.URL, Role: s.Kind, When: s.Published}
	d.Sources = append(d.Sources, d.Original)
	seenSrc := map[string]bool{s.URL: true, "name:" + s.Source: true}
	for _, ev := range s.Evidence {
		if ev.URL == "" || seenSrc[ev.URL] || seenSrc["name:"+ev.Source] {
			continue // one link per source name: no "Call of Duty" ×3
		}
		seenSrc[ev.URL], seenSrc["name:"+ev.Source] = true, true
		d.Sources = append(d.Sources, Attribution{Name: ev.Source, URL: ev.URL, Role: ev.Kind})
	}

	if d.Kind == "video" {
		d.Video = &VideoInfo{Creator: s.Source, ChannelURL: s.ChannelURL, Views: s.Views}
		d.Claim = "" // a video is not a "FACT"
		d.Why, d.Do = "", ""
	}

	// Honesty: say when AFKed only had a headline and a short excerpt.
	if len(s.Facts) == 0 && len(s.Highlights) == 0 && len(s.TLDR) == 0 {
		d.Limited = true
		switch d.Kind {
		case "video":
			if len(d.Quotes) > 0 {
				d.LimitNote = "AFKed can't watch videos for you: above is what the creator says it covers."
			} else {
				d.LimitNote = "AFKed can't watch videos for you, so there's no summary of what's said in it."
			}
		default:
			d.LimitNote = "Only the headline and a short excerpt were available from " + s.Source + ". Open the original for the full story."
		}
	}

	words := len(strings.Fields(d.Headline + " " + d.Why + " " + d.Do))
	for _, p := range d.KeyPoints {
		words += len(strings.Fields(p.Text))
	}
	for _, q := range d.Quotes {
		words += len(strings.Fields(q.Text))
	}
	d.ReadMins = (words + 199) / 200
	if d.ReadMins < 1 {
		d.ReadMins = 1
	}
	return d
}

func countsLine(sum intel.PatchSummary) string {
	var parts []string
	add := func(n int, one, many string) {
		if n == 1 {
			parts = append(parts, "1 "+one)
		} else if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", n, many))
		}
	}
	add(sum.Buffs, "buff", "buffs")
	add(sum.Nerfs, "nerf", "nerfs")
	add(sum.Fixes, "fix", "fixes")
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

// specificDo keeps "what to do" only when it tells the player something
// concrete (a build to use, a deadline), not a generic nudge.
func specificDo(do string) bool {
	switch do {
	case "", "Check it out this session", "Go find it this session", "Try it in your next session", "Follow the method in the source", "Test the buffed changes this session":
		return false
	}
	return true
}
