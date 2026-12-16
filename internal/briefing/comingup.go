package briefing

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Coming up (founder, D29, 2026-12-15): what the game's own developer has
// announced for the next two weeks, each with its date and a countdown.
// Only official posts, only a date the post states, never a guess: an item
// shows from its announcement until it starts, reads "Live" from its start
// day, and goes once it ends (its stated end, else the end of its start
// day, as nothing says how long it runs).

// ComingUpDays: how far ahead Coming up looks.
const ComingUpDays = 14

// comingUpMax: the most rows the block shows.
const comingUpMax = 3

// Upcoming is one announced item.
type Upcoming struct {
	Name   string    // "Season 41: Eternal Conflict"
	Start  time.Time // its start day, 00:00 local
	End    time.Time // its stated end (zero = not stated)
	Index  int       // the story that announced it (-1: an older announcement, see Briefing.Announced)
	Source string    // who announced it ("Blizzard (Diablo III)")
	URL    string    // the announcement
}

// reStartWord: the post says something starts (on a date that follows).
var reStartWord = regexp.MustCompile(`(?i)\b(starts?|starting|begins?|beginning|kicks? off|launch(es|ing)?|arrives?|goes live|go live|going live|returns?|opens?|releases?|available (from|on)|lands?|landing|drops?|hits|debuts?|comes to)\b`)

// ComingUp lists the developer's announced items starting within the next
// ComingUpDays, or live now, soonest first.
func ComingUp(b Briefing, now time.Time) []Upcoming {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	horizon := today.AddDate(0, 0, ComingUpDays)
	var out []Upcoming
	seen := map[string]bool{}
	// Announcements from before the player left still count: Season 41 was
	// announced Nov 28 for Dec 18, older than a 7-day absence (B93).
	all := append(append([]Story(nil), b.Stories...), b.Announced...)
	for i, s := range all {
		// The developer's own posts: its news, and its own channel's videos
		// ("December 17 🚨 Doctor Doom lands in Fortnite Reload", Fortnite's
		// channel, when Epic's news page refuses AFKed with HTTP 403).
		if s.Sponsored || !(s.Official || s.Kind == "official" || s.Role == "official") || s.Published.IsZero() {
			continue
		}
		start, ok := announcedStart(s, loc)
		if !ok || start.After(horizon) {
			continue
		}
		end := time.Time{}
		if !s.Ends.IsZero() && !s.Ends.Before(start) {
			end = s.Ends
		}
		gone := end
		if gone.IsZero() {
			gone = start.AddDate(0, 0, 1) // the start day only
		}
		if !now.Before(gone) {
			continue // over
		}
		name := upcomingName(s.Title)
		k := strings.ToLower(name)
		if name == "" || seen[k] {
			continue
		}
		seen[k] = true
		idx := i
		if i >= len(b.Stories) {
			idx = -1
		}
		out = append(out, Upcoming{Name: name, Start: start, End: end, Index: idx, Source: s.Source, URL: s.URL})
	}
	for i := 1; i < len(out); i++ { // soonest first (stable)
		for j := i; j > 0 && out[j].Start.Before(out[j-1].Start); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > comingUpMax {
		out = out[:comingUpMax]
	}
	return out
}

// announcedStart: the date a post says its subject starts on: the first
// date written after a start word ("Season 41 starts Fri Dec 18"), in the
// title, the summary or the first highlight.
func announcedStart(s Story, loc *time.Location) (time.Time, bool) {
	texts := []string{s.Title, s.Summary}
	if len(s.Highlights) > 0 {
		texts = append(texts, s.Highlights[0])
	}
	for _, t := range texts {
		for _, w := range reStartWord.FindAllStringIndex(t, -1) {
			for _, d := range datesIn(t, s.Published, loc) {
				// The date follows the start word, in the same sentence
				// ("begins on December 18"), or leads it ("December 17 🚨
				// Doctor Doom lands in …").
				if d.Pos >= w[1] && d.Pos-w[1] <= 40 && !strings.ContainsAny(t[w[1]:d.Pos], ".!?") {
					return d.First, true
				}
				if d.Pos < w[0] && w[0]-d.Pos <= 70 && !strings.ContainsAny(t[d.Pos:w[0]], ".!?") {
					return d.First, true
				}
			}
		}
	}
	return time.Time{}, false
}

// reNameCut: where a headline stops naming the thing ("Season 41 starts
// Friday" → "Season 41").
var reNameCut = regexp.MustCompile(`(?i)\s+(starts?|begins?|kicks? off|launch(es)?|arrives?|goes live|returns?|opens?|is coming|coming|lands?|drops?|debuts?)\b.*$`)

// reLeadDate: a date (and its alarm emoji) opening a headline.
var reLeadDate = regexp.MustCompile(`(?i)^(jan(uary)?|feb(ruary)?|mar(ch)?|apr(il)?|may|june?|july?|aug(ust)?|sep(t(ember)?)?|oct(ober)?|nov(ember)?|dec(ember)?)\.? \d{1,2}(st|nd|rd|th)?[^\p{L}\p{N}]*`)

func upcomingName(title string) string {
	n := reLeadDate.ReplaceAllString(title, "")
	n = reParens.ReplaceAllString(n, "")
	n = reNameCut.ReplaceAllString(n, "")
	return strings.Trim(strings.TrimSpace(n), " -–—:|")
}

// When says where an item stands: "Fri Dec 18 · in 3 days", "Fri Dec 18 ·
// tomorrow", "Live", or "Live · ends in 5 days" (the end as Warframe's
// event rows say it).
func (u Upcoming) When(now time.Time) string {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	days := int(u.Start.Sub(today).Hours()/24 + 0.5) // calendar days
	switch {
	case days <= 0:
		if u.End.IsZero() {
			return "Live"
		}
		return "Live · " + strings.ToLower(Story{Ends: u.End}.EndsIn(now))
	case days == 1:
		return u.Start.Format("Mon Jan 2") + " · tomorrow"
	}
	return u.Start.Format("Mon Jan 2") + " · in " + strconv.Itoa(days) + " days"
}
