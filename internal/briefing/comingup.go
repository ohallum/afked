package briefing

import (
	"afked/internal/sources"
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
	Name  string    // "Season 41: Eternal Conflict"
	Start time.Time // its start day, 00:00 local
	// StartAt: the stated start time, when the announcement gives one
	// ("December 31 at 4 p.m. PST"): before it, the item isn't live yet
	// (QA v0.95.2-RC3: Diablo III's Darkening of Tristram read "Live" at
	// 11:55 PM MT on Dec 30).
	StartAt time.Time
	End     time.Time // its stated end (zero = not stated)
	Index   int       // the story that announced it (-1: an older announcement, see Briefing.Announced)
	Source  string    // who announced it ("Blizzard (Diablo III)")
	URL     string    // the announcement
	// Reported: no official post dates it; a news site reports it (QA
	// v0.94.0: "an honest 'no official date' note" for Fortnite's
	// Winterfest and WoW Forever's Winter Veil).
	Reported bool
	// EndBy: who states the end, when it isn't the announcement itself
	// (IGN's "until the end of December" for Roblox's Giftsplosion).
	EndBy string
	live  bool // a later official post still names it: "Live"
}

// startedDays: an item with no stated end stays in Coming up this many
// days from its start, as "Started Wed Dec 17", a date its post states,
// never "Live" (QA v0.94.7-RC2: Fortnite's Doctor Doom and Roblox's
// Giftsplosion vanished the morning after their start day).
const startedDays = 7

// reStartWord: the post says something starts (on a date that follows).
var reStartWord = regexp.MustCompile(`(?i)\b(starts?|starting|begins?|beginning|kicks? off|launch(es|ing)?|arrives?|goes live|go live|going live|returns?|opens?|releases?|available (from|on)|lands?|landing|drops?|hits|debuts?|comes to|embarks?)\b`)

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
		type cand struct {
			start, end time.Time
			name       string
		}
		var cands []cand
		if start, ok := announcedStart(s, loc); ok {
			end := time.Time{}
			if !s.Ends.IsZero() && !s.Ends.Before(start) {
				end = s.Ends
			}
			cands = append(cands, cand{start, end, upcomingName(s.Title)})
		}
		// The post's own dated lines: a schedule ("December 17–January 6:
		// Snow returns…", GTA's holiday event) or a dated sentence ("The
		// Winter Express Event embarks on December 8").
		for k, line := range s.Dated {
			// Blizzard's "When: December 15 – January 2": the post's own
			// window for what its title names (the first one only: later
			// ones are other editions' dates, such as Classic's).
			if m := reWhenLine.FindStringSubmatch(line); m != nil && k == firstWhen(s.Dated) {
				if ds := datesIn(m[1], s.Published, loc); len(ds) > 0 {
					st, en := ds[0].First, time.Time{}
					if len(ds) > 1 {
						en = ds[1].Last
					} else if ds[0].Last.After(ds[0].First.Add(24 * time.Hour)) {
						en = ds[0].Last
					}
					cands = append(cands, cand{st, en, upcomingName(s.Title)})
					continue
				}
			}
			if st, en, nm, ok := scheduleLine(line, s.Published, loc); ok {
				cands = append(cands, cand{st, en, nm})
			} else if st, ok := announcedStart(Story{Item: sources.Item{Title: line, Published: s.Published}}, loc); ok && len(cands) == 0 {
				// Named by its own line when the post's title is a generic
				// label or about something else (QA v0.95.2-RC3/RC4: CS2's
				// "Counter-Strike 2 Update" and "FURIA, Champions of
				// Singapore", Apex's "Latest Update 12/15/2026", all for
				// what the line says begins: a Service Medal, a mid-season
				// update).
				nm := upcomingName(s.Title)
				if ln := lineSubject(line); ln != "" && (reGenericPost.MatchString(s.Title) || !sharesWord(ln, s.Title)) {
					nm = ln
				}
				cands = append(cands, cand{st, s.Ends, nm})
			}
		}
		for _, c := range cands {
			if c.start.After(horizon) {
				continue
			}
			if !c.end.IsZero() && c.end.Before(c.start) {
				c.end = time.Time{}
			}
			endBy := ""
			if c.end.IsZero() {
				// Another post this week names it and states its end.
				if e, by := statedEnd(all, c.name, c.start, now); !e.IsZero() {
					c.end = e
					if by != s.Source {
						endBy = by
					}
				}
			}
			gone := c.end
			if gone.IsZero() {
				gone = c.start.AddDate(0, 0, 1) // the start day only
				// Announced ahead of its day: it stays a week as "Started"
				// (a post on or after its day is release notes or a notice).
				if s.Published.Before(c.start) && !reEndNotice.MatchString(c.name+" "+s.Title) {
					gone = c.start.AddDate(0, 0, startedDays)
				}
			}
			if !now.Before(gone) && !(c.end.IsZero() && stillNamed(all, c.name, c.start, now)) {
				continue // over
			}
			k := strings.ToLower(c.name)
			if c.name == "" || seen[k] || reNotUpcoming.MatchString(c.name+" "+s.Title) || reChangelogName.MatchString(c.name) {
				continue
			}
			dupDay := false
			for _, o := range out {
				dupDay = dupDay || (o.Start.Equal(c.start) && sameThing(o.Name, c.name))
			}
			if dupDay {
				continue
			}
			seen[k] = true
			idx := i
			if i >= len(b.Stories) {
				idx = -1
			}
			name := c.name
			if t := TidyHeadline(name, b.GameName); t != "" {
				name = t
			}
			// "Apex Legends Winter Express Event" reads "Winter Express Event".
			if g := b.GameName; g != "" && len(name) > len(g) && strings.EqualFold(name[:len(g)], g) && len(strings.Fields(name[len(g):])) >= 2 {
				name = strings.Trim(name[len(g):], " :-–—|")
			}
			start, at := c.start, statedStartTime(s, c.start, loc)
			if !at.IsZero() {
				lt := at.In(loc)
				start = time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, loc)
			}
			out = append(out, Upcoming{Name: name, Start: start, StartAt: at, End: c.end, Index: idx, Source: s.Source, URL: s.URL, EndBy: endBy, live: c.end.IsZero() && (stillNamed(all, c.name, c.start, now) || saidLive(all, c.name, c.start, now))})
		}
	}
	for i := 1; i < len(out); i++ { // soonest first (stable)
		for j := i; j > 0 && out[j].Start.Before(out[j-1].Start); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > comingUpMax {
		out = out[:comingUpMax]
	}
	// Holidays and events the press reports this week that no official
	// post dates: named, with who reports them and no date (never a
	// guessed one).
	if len(out) < comingUpMax {
		have := map[string]bool{}
		for _, u := range out {
			have[strings.ToLower(u.Name)] = true
		}
		reports := append(append([]Story(nil), b.Stories...), b.Reports...)
		for i, s := range reports {
			if len(out) >= comingUpMax {
				break
			}
			if i >= len(b.Stories) {
				i = -1 // a report already read: named, not reopened from here
			}
			if s.Official || s.Kind == "official" || s.Role == "official" || s.Kind == "video" || reJunk.MatchString(s.Title) || now.Sub(s.Published) > 7*24*time.Hour || s.Published.After(now) {
				continue
			}
			m := reEventName.FindString(s.Title + " " + s.Summary)
			if m == "" || !reEventReport.MatchString(s.Title+" "+s.Summary) {
				continue
			}
			name := eventName(m)
			dup := false
			for k := range have {
				dup = dup || strings.Contains(k, strings.ToLower(name)) || strings.Contains(strings.ToLower(name), k)
			}
			if dup {
				continue
			}
			have[strings.ToLower(name)] = true
			out = append(out, Upcoming{Name: name, Index: i, Source: s.Source, URL: s.URL, Reported: true})
		}
	}
	return out
}

var (
	// reEventName: a named holiday or event.
	reEventName = regexp.MustCompile(`(?i)\b(winterfest|(?:feast of )?winter veil|lunar (?:new year|festival)|hallow'?s end|brewfest|love is in the air|fortnitemares|halloween event|summer games|[A-Z][a-z]+ (?:Express|Festival|Fest))\b`)
	// reEventReport: the story says it is coming or here.
	reEventReport = regexp.MustCompile(`(?i)\b(adds?|added|launch(es|ing)?|starts?|begins?|returns?|arrives?|is live|now live|release (date|time|countdown)|countdown|coming)\b`)
)

// eventName: "winter veil" → "Feast of Winter Veil"-style capitals.
func eventName(m string) string {
	w := strings.Fields(m)
	for i, x := range w {
		if strings.ToLower(x) != "of" {
			w[i] = upperFirst(strings.ToLower(x))
		} else {
			w[i] = "of"
		}
	}
	return strings.Join(w, " ")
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
	n := reLeadDate.ReplaceAllString(strings.NewReplacer("™", "", "®", "").Replace(title), "")
	// "bring an umbrella. or don't. Giftsplosion starts Dec 17.": the
	// sentence that names it.
	if cut := reNameCut.FindStringIndex(n); cut != nil {
		if i := strings.LastIndexAny(n[:cut[0]], ".!?"); i > 0 {
			n = n[i+1:]
		}
	}
	n = reParens.ReplaceAllString(n, "")
	n = reNameCut.ReplaceAllString(n, "")
	n = reVideoTail.ReplaceAllString(n, "")
	n = reLiveTail.ReplaceAllString(n, "") // "… Winter Veil Fun Has Begun!": the event's name // "Winter Express Event Trailer": the event, not its trailer
	return strings.Trim(strings.TrimSpace(n), " -–—:|")
}

var reLiveTail = regexp.MustCompile(`(?i)\s+(fun\s+)?(has (now )?begun|is (now )?live|is here|has arrived|now live)\s*!*\s*$`)

var reVideoTail = regexp.MustCompile(`(?i)\s+(official\s+)?(trailer|teaser|gameplay trailer|launch trailer)\s*$`)

// When says where an item stands: "Fri Dec 18 · in 3 days", "Fri Dec 18 ·
// tomorrow", "Live", or "Live · ends in 5 days" (the end as Warframe's
// event rows say it).
func (u Upcoming) When(now time.Time) string {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	days := int(u.Start.Sub(today).Hours()/24 + 0.5) // calendar days
	if u.Reported {
		return "reported by " + u.Source + " · no official date yet"
	}
	switch {
	case days <= 0 && !u.StartAt.IsZero() && now.Before(u.StartAt):
		return "Today · starts " + u.StartAt.In(loc).Format("3:04 PM")
	case days <= 0:
		if u.End.IsZero() {
			if now.Before(u.Start.AddDate(0, 0, 1)) || u.live {
				return "Live"
			}
			return "Started " + u.Start.Format("Mon Jan 2")
		}
		w := "Live · " + strings.ToLower(Story{Ends: u.End}.EndsIn(now))
		if u.EndBy != "" {
			w += ", per " + u.EndBy
		}
		return w
	case days == 1:
		return u.Start.Format("Mon Jan 2") + " · tomorrow"
	}
	return u.Start.Format("Mon Jan 2") + " · in " + strconv.Itoa(days) + " days"
}

// reScheduleLead: a schedule line opens with its dates and a colon
// ("December 17–January 6: Snow returns …", "Dec 17 - 23: …").
var reScheduleLead = regexp.MustCompile(`^[^:]{4,40}:\s*(.+)$`)

// scheduleLine reads one line of a published schedule: its first date is
// the start, a date right after a dash the end, and the words after the
// colon name it. Nothing else is read as a schedule.
func scheduleLine(line string, pub time.Time, loc *time.Location) (start, end time.Time, name string, ok bool) {
	ds := datesIn(line, pub, loc)
	if len(ds) == 0 || ds[0].Pos > 2 {
		return
	}
	m := reScheduleLead.FindStringSubmatch(line)
	if m == nil {
		return
	}
	head := line[:len(line)-len(m[1])]
	start, end = ds[0].First, time.Time{}
	if ds[0].Last.After(ds[0].First.Add(24 * time.Hour)) {
		end = ds[0].Last
	}
	if len(ds) > 1 && ds[1].Pos < len(head) {
		end = ds[1].Last // "December 17–January 6"
	}
	name = m[1]
	if i := strings.IndexAny(name, ".!;"); i > 0 {
		name = name[:i]
	}
	if w := strings.Fields(name); len(w) > 9 {
		name = strings.Join(w[:9], " ") + "…"
	}
	return start, end, strings.TrimSpace(name), name != ""
}

// stillNamed: an event with no stated end is still live while the
// developer's posts from the last week, after it started, still talk about
// it (Apex's Dec 15 update tuned "Winter Express' matchmaking", so the
// Dec 8 event is live; QA v0.93.8). Never a guessed end date.
func stillNamed(all []Story, name string, start, now time.Time) bool {
	var words []string
	for _, w := range strings.Fields(strings.ToLower(name)) {
		w = strings.Trim(w, "™®:!.,'’")
		if len(w) >= 4 && w != "event" && w != "trailer" && w != "season" {
			words = append(words, w)
		}
	}
	if len(words) < 2 {
		return false
	}
	for _, s := range all {
		if !(s.Official || s.Kind == "official" || s.Role == "official") || !s.Published.After(start.Add(24*time.Hour)) || now.Sub(s.Published) > 7*24*time.Hour {
			continue
		}
		text := strings.ToLower(s.Title + " " + s.Summary + " " + strings.Join(s.Dated, " ") + " " + strings.Join(s.Highlights, " "))
		all := true
		for _, w := range words {
			all = all && strings.Contains(text, w)
		}
		if all {
			return true
		}
	}
	return false
}

// reWhenLine: "When: December 15 – January 2" (Blizzard's event posts).
var reWhenLine = regexp.MustCompile(`(?i)^\s*when:\s*(.+)$`)

func firstWhen(lines []string) int {
	for i, l := range lines {
		if reWhenLine.MatchString(l) {
			return i
		}
	}
	return -1
}

// reChangelogName: patch notes are a changelog, not an event (QA v0.94.3:
// Rocket League's "S25 Patch Notes v2.80 · Live" under Coming up). A
// schedule line inside a patch post keeps its own name and still counts.
var reChangelogName = regexp.MustCompile(`(?i)\b(patch(es)?[ -]?notes?|hot ?fix(es)?|release notes|change ?log)\b`)

// reNotUpcoming: not an event, season or update (QA v0.93.9 B128: Path of
// Exile 2's "Refer a Friend · Live", "1.0 Full Release FAQ · Live").
var reNotUpcoming = regexp.MustCompile(`(?i)\b(refer(ral)?( a)? friend|faq|sale|discount|bundle|supporter packs?|store|shop|merch|giveaway|survey|twitch drops?|prime gaming|subscription|membership|pre-?order|pre-?purchase|recap|interview|podcast|q&a)\b`)

// CurrentScheduleLine: the line of an update post's schedule that covers
// today ("December 10–16: Take flight with doubled returns…"), so a monthly
// event post leads with this week's bonuses (QA v0.93.9 B134: GTA Online's
// Dec 4 post looked stale while its Dec 10–16 week was live). "" if none.
func CurrentScheduleLine(p *Story, now time.Time) string {
	if p == nil {
		return ""
	}
	loc := now.Location()
	for _, l := range p.Dated {
		st, en, nm, ok := scheduleLine(l, p.Published, loc)
		if !ok || en.IsZero() {
			continue
		}
		if !now.Before(st) && now.Before(en.AddDate(0, 0, 1)) {
			return "This week (" + st.Format("Jan 2") + "–" + en.Format("Jan 2") + "): " + nm
		}
	}
	return ""
}

// statedEnd: the end a post from this week states for the named item
// (official or press), and who states it.
func statedEnd(all []Story, name string, start, now time.Time) (time.Time, string) {
	words := eventWords(name)
	if len(words) == 0 {
		return time.Time{}, ""
	}
	for _, s := range all {
		if s.Ends.IsZero() || !s.Ends.After(start) || !s.Ends.After(now) || now.Sub(s.Published) > 7*24*time.Hour || s.Sponsored {
			continue
		}
		text := strings.ToLower(s.Title + " " + s.Summary)
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(text, w)
		}
		if ok {
			return s.Ends, s.Source
		}
	}
	return time.Time{}, ""
}

// eventWords: an item's distinctive words ("giftsplosion"; "doctor",
// "doom"): two of four letters or more, or one of eight or more.
func eventWords(name string) []string {
	var words []string
	for _, w := range strings.Fields(strings.ToLower(name)) {
		w = strings.Trim(w, "™®:!.,'’🚨")
		if len(w) >= 4 && w != "event" && w != "trailer" && w != "season" && w != "fortnite" && w != "roblox" && w != "lands" && w != "starts" {
			words = append(words, w)
		}
	}
	if len(words) == 1 && len(words[0]) < 8 {
		return nil
	}
	return words
}

// reEndNotice: a notice that something ends, never an event that started
// ("Epic Online Services Support Ends December 14").
var reEndNotice = regexp.MustCompile(`(?i)\b(ends?|ending|end of|discontinu\w*|sunset\w*|retir\w*|shut ?down|no longer)\b`)

// saidLive: the developer's own post from its start day on says the item
// is live ("Yuletide 2026 is now live!": QA v0.94.7-RC3, Deep Rock
// Galactic read "Started" under its own patch card's "the Yuletide 2026
// event is live").
func saidLive(all []Story, name string, start, now time.Time) bool {
	var words []string
	for _, w := range eventWords(name) {
		if w != "preview" && w != "reveal" && w != "announcement" {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return false
	}
	day := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	for _, s := range all {
		if !(s.Official || s.Kind == "official" || s.Role == "official") || s.Published.Before(day) || now.Sub(s.Published) > 7*24*time.Hour {
			continue
		}
		text := strings.ToLower(s.Title + " " + s.Summary + " " + strings.Join(s.Highlights, " "))
		if !reLiveNow.MatchString(text) {
			continue
		}
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(text, w)
		}
		if ok {
			return true
		}
	}
	return false
}

var reLiveNow = regexp.MustCompile(`(?i)\b(is (now )?live|now live|live now|has (now )?(begun|started)|is underway|is here)\b`)

// reStartTime: a stated time with its zone ("4 p.m. PST", "10am PT",
// "18:00 UTC", "9:00 AM CET").
var reStartTime = regexp.MustCompile(`(?i)\b(\d{1,2})(?::(\d{2}))?\s*(a\.?m\.?|p\.?m\.?)?\s*\(?(PST|PDT|PT|MST|MDT|MT|CST|CDT|CT|EST|EDT|ET|UTC|GMT|CET|CEST|BST)\b`)

var zoneOffsets = map[string]int{"PST": -8, "PDT": -7, "PT": -8, "MST": -7, "MDT": -6, "MT": -7, "CST": -6, "CDT": -5, "CT": -6, "EST": -5, "EDT": -4, "ET": -5, "UTC": 0, "GMT": 0, "CET": 1, "CEST": 2, "BST": 1}

// statedStartTime: the first stated time in the announcement, on its start
// day, as an instant, or zero. The US Pacific/Mountain/Central/Eastern
// labels without S or D take standard or daylight time by the date.
func statedStartTime(s Story, day time.Time, loc *time.Location) time.Time {
	text := s.Title + " " + s.Summary
	for _, h := range s.Highlights {
		text += " " + h
	}
	for _, d := range s.Dated {
		text += " " + d
	}
	m := reStartTime.FindStringSubmatch(text)
	if m == nil {
		return time.Time{}
	}
	h, _ := strconv.Atoi(m[1])
	mi := 0
	if m[2] != "" {
		mi, _ = strconv.Atoi(m[2])
	}
	ap := strings.ToLower(strings.ReplaceAll(m[3], ".", ""))
	switch {
	case ap == "pm" && h < 12:
		h += 12
	case ap == "am" && h == 12:
		h = 0
	case ap == "" && m[2] == "":
		return time.Time{} // "31 PT" is not a time
	}
	if h > 23 || mi > 59 {
		return time.Time{}
	}
	z := strings.ToUpper(m[4])
	off := zoneOffsets[z]
	if (z == "PT" || z == "MT" || z == "CT" || z == "ET") && usDaylight(day) {
		off++
	}
	return time.Date(day.Year(), day.Month(), day.Day(), h, mi, 0, 0, time.FixedZone(z, off*3600))
}

// usDaylight: US daylight time (second Sunday of March to first Sunday of
// November).
func usDaylight(d time.Time) bool {
	y := d.Year()
	mar := time.Date(y, 3, 8, 0, 0, 0, 0, time.UTC)
	for mar.Weekday() != time.Sunday {
		mar = mar.AddDate(0, 0, 1)
	}
	nov := time.Date(y, 11, 1, 0, 0, 0, 0, time.UTC)
	for nov.Weekday() != time.Sunday {
		nov = nov.AddDate(0, 0, 1)
	}
	t := time.Date(y, d.Month(), d.Day(), 12, 0, 0, 0, time.UTC)
	return !t.Before(mar) && t.Before(nov)
}

// reGenericPost: a post title that names no thing ("Counter-Strike 2
// Update", "Apex Legends: Latest Update 12/15/2026", "Patch Notes").
var reGenericPost = regexp.MustCompile(`(?i)^[^:]*?:?\s*(latest\s+)?(update|patch notes|patch|hotfix|release notes|news)(\s+[\d/.\-]+)?\s*$`)

// reLineSubject: what a dated line says begins, ends or becomes available.
var reLineSubject = regexp.MustCompile(`(?i)\b(?:the\s+)?((?:next|new|newest|official|final)\s+[\p{L}’' -]{3,50}?|[\p{Lu}][\p{L}’' -]{2,50}?)\s+(?:that\s+)?(?:will\s+)?(?:begins?|starts?|ends?|launch(?:es)?|become available|be available|is available|goes live|arrives?)\b`)

// lineSubject: the thing a dated line is about, in its own words,
// capitalised, or "".
func lineSubject(line string) string {
	m := reLineSubject.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	n := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[1]), " that"))
	n = reLeadVerb.ReplaceAllString(n, "")
	n = strings.TrimPrefix(n, "the ")
	if len(strings.Fields(n)) < 2 || len(n) > 50 {
		return ""
	}
	r := []rune(n)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

var reLeadVerb = regexp.MustCompile(`(?i)^(added|introduced|released|launched|announced|adding|introducing)\s+(the\s+)?`)

// sameThing: two names for one thing on one day ("Next collection of
// service medals", "Newest Service Medal"): two words of four letters or
// more in common, plurals aside.
func sameThing(a, b string) bool {
	words := func(s string) map[string]bool {
		m := map[string]bool{}
		for _, w := range strings.Fields(strings.ToLower(s)) {
			w = strings.TrimSuffix(strings.Trim(w, ".,:;!?'’"), "s")
			if len(w) >= 4 {
				m[w] = true
			}
		}
		return m
	}
	n, wb := 0, words(b)
	for w := range words(a) {
		if wb[w] {
			n++
		}
	}
	return n >= 2 || (n >= 1 && (len(words(a)) <= 2 || len(wb) <= 2))
}

// sharesWord: the two share a word of four letters or more.
func sharesWord(a, b string) bool {
	bl := strings.ToLower(b)
	for _, w := range strings.Fields(strings.ToLower(a)) {
		w = strings.Trim(w, ".,:;!?'’")
		if len(w) >= 4 && strings.Contains(bl, w) {
			return true
		}
	}
	return false
}
