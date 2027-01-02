package layout

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/store"
)

// Watch (navigation handoff, 2026-12-10): Videos and Creators in one tab.
// Filters: For This Game (default), My Favorites, Trending, Guides,
// Official. Favorite creators are global (UIState.FavCreators): starred in
// one game, they show in every game. A video card's star favorites its
// creator. No live status: AFKed has no permitted live data, so it never
// claims anyone is live.

func watchFilters(b briefing.Briefing, st UIState) []TabFilter {
	// Founder (2026-12-11): "for the game, my favorites, etc, needs to be
	// reworked and re-ordered": All videos first, the kinds of video next,
	// your favorite creators last.
	fs := []TabFilter{{ID: "", Label: "All videos"}}
	if len(b.TopVideos) > 1 {
		// Newest uploads first (founder, 2026-12-11: "can we have a newest").
		fs = append(fs, TabFilter{ID: "latest", Label: "Newest"})
	}
	week := 0
	at := b.Generated
	if at.IsZero() {
		at = time.Now()
	}
	for _, v := range b.TopVideos {
		if !v.Older && at.Sub(v.Published) < 7*24*time.Hour {
			week++
		}
	}
	// Only a filter with videos in it (QA v0.95.2-RC3: Siege's Trending
	// was shown and empty: the count included Shorts and older videos
	// that the filter leaves out).
	if week > 1 && len(watchRows(b, "trending", at, nil)) > 0 {
		fs = append(fs, TabFilter{ID: "trending", Label: "Trending"})
	}
	for _, v := range b.TopVideos {
		if IsShort(v) {
			fs = append(fs, TabFilter{ID: "shorts", Label: "Shorts"})
			break
		}
	}
	for _, v := range b.TopVideos {
		if intel.IsGuideTitle(v.Title) {
			fs = append(fs, TabFilter{ID: "guides", Label: "Guides"})
			break
		}
	}
	for _, s := range b.Stories {
		if isOfficialVideo(s) {
			fs = append(fs, TabFilter{ID: "official", Label: "Official"})
			break
		}
	}
	if len(st.SavedVideos) > 0 || st.TabFilter == "saved" {
		fs = append(fs, TabFilter{ID: "saved", Label: fmt.Sprintf("Saved (%d)", len(st.SavedVideos))})
	}
	fs = append(fs, TabFilter{ID: "fav", Label: "Favorite creators"})
	// Every list filter shows only with videos in it, by the same rows the
	// filter lists (QA v0.95.2-RC4: Siege's Shorts said "Nothing here yet"
	// while the page listed a Short; RC4 had fixed Trending alone).
	kept := fs[:0]
	for _, f := range fs {
		switch f.ID {
		case "latest", "trending", "shorts", "guides", "official", "top":
			if len(watchRows(b, f.ID, at, nil)) == 0 {
				continue
			}
		}
		kept = append(kept, f)
	}
	return kept
}

// favSet: favorite keys.
func favSet(st UIState) map[string]bool {
	m := map[string]bool{}
	for _, f := range st.FavCreators {
		m[f.Key] = true
	}
	return m
}

// starButton: an accessible star toggle (ActCreatorStar, URL = creator key,
// Index = story index of the video, or -1).
func starButton(x, y float64, on bool, key, name string, idx int) ([]Op, Hit) {
	T := Theme
	col := T.Text3
	if on {
		col = T.Warning
	}
	tip := "Favorite creator " + name
	if on {
		tip = "Remove " + name + " from favorite creators"
	}
	return starIcon(x+12, y+12, 8, col, on), Hit{X: x, Y: y, W: 24, H: 24, Action: ActCreatorStar, Index: idx, URL: key, Key: true, Tip: tip}
}

func watchTab(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	add := func(o []Op, h float64, hs []Hit) {
		for _, op := range o {
			op.Y += y
			ops = append(ops, op)
		}
		for _, hh := range hs {
			hh.Y += y
			hits = append(hits, hh)
		}
		y += h
	}
	favs := favSet(st)
	// The game's title choice, as on the briefing (QA v0.94.3: Call of
	// Duty's Watch page had no title buttons).
	if tops, th, thits := titleBar(m, b, w); th > 0 {
		add(tops, th+12, thits)
	}
	switch st.TabFilter {
	case "fav":
		add(favoritesView(m, b, st, w, now, false))
	case "saved":
		add(savedView(m, b, st, w, now))
	case "trending", "guides", "official", "shorts", "top", "latest":
		add(videoList(m, b, st, w, now, st.TabFilter, favs))
	default:
		// For This Game: a compact My Favorites preview (it follows the
		// player across games), then the videos in sections (founder,
		// 2026-12-10: "it's just a long list of videos now… sorted better,
		// maybe top, trending, shorts"), then creators.
		if len(st.FavCreators) > 0 {
			add(favoritesView(m, b, st, w, now, true))
			y += 10
		}
		used := map[int]bool{}
		isShort := map[int]bool{} // used rows that are Shorts
		for _, sec := range []struct {
			filter, title string
			limit         int
		}{{"latest", "Newest", 4}, {"top", "Top this week", 4}, {"trending", "Trending now", 4}, {"shorts", "Shorts", 9}, {"guides", "Guides", 4}} {
			// Newest first (founder, 2026-12-11: COD showed lots of new
			// videos on YouTube but only older, bigger ones in AFKed: every
			// section ranked by views, burying uploads from hours ago).
			rows := watchRows(b, sec.filter, now, favs)
			var keep []vrow
			for _, r := range rows {
				if !used[r.idx] {
					keep = append(keep, r)
				}
			}
			if len(keep) == 0 {
				continue
			}
			shown := varied(keep, sec.limit)
			for _, r := range shown {
				used[r.idx] = true
				isShort[r.idx] = IsShort(r.s)
			}
			add(videoSection(m, b, st, w, now, sec.title, sec.filter, shown, len(keep), favs))
			y += 6
		}
		// The page itself shows at least watchPageMin videos when the game
		// has them (QA v0.94.5: BF6 had 16 behind "See all" but 6 on the
		// page; QA v0.94.7-RC3: CS2 had 10 behind "See all" and 7 on it).
		if n := len(used); n < watchPageMin {
			var more []vrow
			for _, r := range watchRows(b, "", now, favs) {
				if !used[r.idx] {
					more = append(more, r)
				}
			}
			if len(more) > 0 {
				shown := more
				if len(shown) > watchPageMin-n {
					shown = shown[:watchPageMin-n]
				}
				for _, r := range shown {
					used[r.idx] = true
					isShort[r.idx] = IsShort(r.s)
				}
				add(videoSection(m, b, st, w, now, "More videos", "", shown, len(shown), favs))
				y += 6
			}
		}
		// Counted on the page itself and named by kind: Shorts are not
		// videos to sit and watch, so a page of 6 videos and 2 Shorts is
		// thin and says so; a full page of Shorts is not (QA v0.94.7-RC5:
		// PUBG showed 6 videos and 2 Shorts and no line, because the
		// Shorts made 8).
		n, shorts := 0, 0
		for idx := range used {
			if isShort[idx] {
				shorts++
			} else {
				n++
			}
		}
		if n+shorts > 0 && n < watchGood && n+shorts < watchPageMin {
			// Fewer than eight even over 30 days: said, with the ways to
			// find more right under it (founder, 2026-12-17).
			msg := "Only " + countWatch(n, shorts) + " about " + briefing.ShortName(b.GameName) + " in the last 30 days. These links find more on YouTube and Twitch:"
			for _, ln := range Wrap(m, msg, FontBody, w-4, 3) {
				ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
			y += 10
		}
		if n+shorts == 0 && len(b.TopVideos) > 0 {
			// Videos were found but none can be listed: said, with why,
			// instead of an empty page (QA v0.94.7-RC6: Split Fiction's
			// Watch was blank with no explanation).
			for _, ln := range Wrap(m, emptyWatchLine(b, now), FontBody, w-4, 4) {
				ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
			y += 10
		}
		if len(b.TopVideos) == 0 && len(b.Creators) == 0 {
			// Said first, with the reason, and the ways to find videos
			// right under it (audit 2026-12-14 P1-7).
			// Content plan 2026-12-14 S2: say when the newest one was, never
			// "nothing in 30 days".
			// Both searches, in plain words (QA v0.95.2-RC3: "widen to 30
			// days before giving up", and say so).
			msg := "No creator videos about " + briefing.ShortName(b.GameName) + " in the last 14 days, and none in the last 30"
			// Only a date a player can use: QA v0.95.1-RC1 to RC3 saw "the
			// newest is from Sep 13, 2010" for No Man's Sky (the channel
			// AFKed followed wasn't Hello Games').
			if !b.NewestVideo.IsZero() && now.Sub(b.NewestVideo) <= 365*24*time.Hour {
				msg += " (the newest is from " + briefing.DayLabel(b.NewestVideo, now) + ")"
			}
			msg += ". These links find the newest on YouTube and Twitch:"
			if b.VideosSeen == 0 {
				// No videos at all: not "nothing in 30 days" (audit v0.86:
				// 12 games claimed that with no channel followed).
				msg = "AFKed doesn't follow a video channel for " + briefing.ShortName(b.GameName) + " yet, or couldn't reach it on this check. These links find the newest on YouTube and Twitch:"
			}
			for _, ln := range Wrap(m, msg, FontBody, w-4, 3) {
				ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
			y += 10
		}
		add(moreToWatch(m, b, st, w))
		if len(b.Creators) > 0 {
			y += 10
			add(creatorsList(m, b, st, w, now, favs))
		}
	}
	return ops, y, hits
}

// vrow: one video with its hit index and sort score.
type vrow struct {
	s     briefing.Story
	idx   int
	score float64
}

// IsShort: a YouTube Short. The channel feed links them as /shorts/ID,
// but search results and some creator feeds use watch?v= links, so a
// "#shorts" / "#short" tag in the title counts too (QA RC3: Rainbow Six
// Siege #shorts listed as regular videos).
func IsShort(s briefing.Story) bool {
	return s.Short || strings.Contains(s.URL, "/shorts/") || reShortTag.MatchString(s.Title)
}

var reShortTag = regexp.MustCompile(`(?i)#shorts?\b`)

// watchRows: this game's videos for one view, best first. Favorite
// creators get a gentle lift (+25%) without overriding relevance.
//
//	top:      this fortnight's videos (not Shorts) by views
//	trending: this week's (not Shorts) by views per hour since upload
//	shorts:   Shorts, by views
//	guides:   guide videos (teaching titles), by views
//	latest:   everything, newest first
//	official: the developer's own videos
//	"":       all videos, recent by views then older, newest first
func watchRows(b briefing.Briefing, filter string, now time.Time, favs map[string]bool) []vrow {
	base := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
	var rows []vrow
	seenV0 := map[string]bool{}
	if filter == "official" {
		for i, s := range b.Stories {
			if isOfficialVideo(s) && curatedVideo(s, now) && !seenV0[videoKey(s)] {
				seenV0[videoKey(s)] = true
				rows = append(rows, vrow{s, i, float64(s.Published.Unix())})
			}
		}
	}
	seenV := map[string]bool{}
	for _, r := range rows {
		seenV[videoKey(r.s)] = true
	}
	maxAge := watchWindow(b, now)
	for k, v := range b.TopVideos {
		if filter == "official" {
			break
		}
		// Curated (founder, 2026-12-16): current, on the game, in the
		// player's language, no drama or clickbait, each video once.
		if !curatedWithin(v, now, maxAge) || seenV[videoKey(v)] {
			continue
		}
		seenV[videoKey(v)] = true
		age := now.Sub(v.Published).Hours()
		short := IsShort(v)
		sc := float64(v.Views) + 1
		if favs[briefing.CreatorKey(v.ChannelURL, v.Source)] {
			sc *= 1.25
		}
		switch filter {
		case "top":
			if short || v.Older || age > 7*24 {
				continue
			}
		case "trending":
			if short || v.Older || age > 7*24 {
				continue
			}
			sc = float64(v.Views) / math.Max(age, 2)
		case "shorts":
			if !short {
				continue
			}
		case "guides":
			if short || !intel.IsGuideTitle(v.Title) {
				continue
			}
		case "latest":
			if short {
				continue // Shorts have their own section
			}
			sc = -age
		default:
			if v.Older {
				sc = -age // older top-ups below this fortnight's, newest first
			}
		}
		rows = append(rows, vrow{v, base + k, sc})
	}
	// Backfill (QA v0.95.1-RC2: Rainbow Six Siege showed 6 and PUBG 7 with
	// 15 and 16 safe videos from the last 30 days): when the page is still
	// short of watchGood after widening to 30 days, top it up with current
	// videos from the game's own channels whose titles are only less
	// descriptive ("FLORES DRONES CAN KILL THROUGH FLOORS" from
	// VarsityGaming, a chocoTaco squads match).
	// Every other rule still holds: safe (cheats and adult content never
	// reach here), on this game, English, no junk, no esports clip, each
	// once. They sort after the curated ones, newest first.
	// Counted without Shorts (QA v0.95.1-RC3: Genshin's page had 4
	// cinematics and 4 Shorts, so it looked full and never filled).
	long := 0
	for _, r := range rows {
		if !IsShort(r.s) {
			long++
		}
	}
	// The Shorts filter takes the same top-up, Shorts only (QA v0.95.2-RC4:
	// Siege's Siege School Short was on the page and missing from Shorts).
	if filter == "shorts" {
		long = 0
		for _, r := range rows {
			if IsShort(r.s) {
				long++
			}
		}
	}
	// The last 14 days are topped up first, counted on their own (QA
	// v0.95.2-RC8: widening Call of Duty to 30 days filled the page with
	// older videos, so the top-up of this fortnight's JoeWo video and two
	// Shorts never ran). Widening only ever adds to what 14 days showed.
	counts := func(v briefing.Story) bool {
		return (filter == "shorts") == IsShort(v) || (filter != "shorts" && !IsShort(v))
	}
	fresh := 0
	for _, r := range rows {
		if counts(r.s) && now.Sub(r.s.Published) <= videoMaxAge {
			fresh++
		}
	}
	topUp := func(window time.Duration, have *int) {
		for k, v := range b.TopVideos {
			if *have >= watchGood {
				return
			}
			if seenV[videoKey(v)] || !backfillVideo(v, now, window) || (filter == "latest" && IsShort(v)) || (filter == "shorts" && !IsShort(v)) {
				continue
			}
			seenV[videoKey(v)] = true
			rows = append(rows, vrow{v, base + k, -1e12 - now.Sub(v.Published).Hours()})
			if counts(v) {
				*have++
			}
		}
	}
	if filter == "" || filter == "latest" || filter == "shorts" {
		// Two top-ups, each with its own budget: this fortnight's, as a
		// 14-day page would have had, then the 30-day one, as a 30-day page
		// would have had. The page holds both, so neither set is lost.
		wide := long
		if fresh < watchGood {
			topUp(videoMaxAge, &fresh)
		}
		if wide < watchGood && maxAge > videoMaxAge {
			topUp(maxAge, &wide)
		}
	}
	// What's new since you last looked comes first (founder, 2026-12-11:
	// "when it says there is something new on videos, it should be at the
	// top"), then favorite creators ("favoriting… will just prioritize
	// those higher up in your lists"), then the list's own order.
	sort.SliceStable(rows, func(i, j int) bool {
		ni, nj := NewVideo(b, rows[i].s), NewVideo(b, rows[j].s)
		if ni != nj {
			return ni
		}
		fi, fj := favs[briefing.CreatorKey(rows[i].s.ChannelURL, rows[i].s.Source)], favs[briefing.CreatorKey(rows[j].s.ChannelURL, rows[j].s.Source)]
		if fi != fj {
			return fi
		}
		return rows[i].score > rows[j].score
	})
	// Newest is newest first, nothing else (QA v0.95.2-RC4: Siege's Newest
	// listed 9 and 10 days ago, Dec 15, 9 and 5, then yesterday: top-ups,
	// new and favorite videos had gone ahead of the date).
	if filter == "latest" {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].s.Published.After(rows[j].s.Published) })
	}
	return rows
}

// watchWindow: 14 days, or 30 when the last 14 days hold fewer than
// watchGood listable videos (founder, 2026-12-17: widen to 30 days first;
// show fewer, and say so, only if 30 days still falls short. QA
// v0.94.7-RC3: CS2 fell from 9 to 7 as one video turned 14 days old).
func watchWindow(b briefing.Briefing, now time.Time) time.Duration {
	n, seen := 0, map[string]bool{}
	for _, v := range b.TopVideos {
		// Shorts don't make a page good (QA v0.95.2-RC7: Rocket League's
		// seven official Shorts kept Watch at 14 days, hiding ten creators'
		// videos from the last 30).
		if curatedVideo(v, now) && !IsShort(v) && !seen[videoKey(v)] {
			seen[videoKey(v)] = true
			n++
		}
	}
	if n >= watchGood {
		return videoMaxAge
	}
	return videoMaxAgeWide
}

// videoTip: a Watch video's hover text: its full title (rows cut it to a
// line), then channel, views and the day it was posted, then what a click
// does.
func videoTip(v briefing.Story, now time.Time) string {
	meta := v.Source
	if v.Views > 0 {
		meta += " · " + views(v.Views)
	}
	if !v.Published.IsZero() {
		meta += " · posted " + briefing.DayLabel(v.Published, now)
	}
	if strings.HasPrefix(v.ID, "yts:") {
		meta += " · from YouTube search"
	}
	return v.Title + "\n" + meta + "\nClick to watch on YouTube"
}

// emptyWatchLine: why none of the videos AFKed found made the page, by
// the reason each one was left out, ending with the links' lead-in.
// "None of the 6 videos AFKed found about Split Fiction can go on this
// page: 4 are in another language and 2 don't say what they show. These
// links find more on YouTube and Twitch:"
func emptyWatchLine(b briefing.Briefing, now time.Time) string {
	var lang, junk, vague, old int
	seen := map[string]bool{}
	for _, v := range b.TopVideos {
		if seen[videoKey(v)] {
			continue
		}
		seen[videoKey(v)] = true
		switch {
		case otherLanguage(v.Title):
			lang++
		case briefing.Junk(v):
			junk++
		case !informative(v):
			vague++
		case !now.IsZero() && !v.Published.IsZero() && now.Sub(v.Published) > videoMaxAgeWide:
			old++
		}
	}
	total := len(seen)
	are := func(n int) string {
		if n == 1 {
			return "1 is"
		}
		return strconv.Itoa(n) + " are"
	}
	var why []string
	if lang > 0 {
		why = append(why, are(lang)+" in another language")
	}
	if junk > 0 {
		why = append(why, are(junk)+" drama or clickbait")
	}
	if vague > 0 {
		if vague == 1 {
			why = append(why, "1 doesn't say what it shows")
		} else {
			why = append(why, strconv.Itoa(vague)+" don't say what they show")
		}
	}
	if old > 0 {
		why = append(why, are(old)+" older than 30 days")
	}
	what := "video"
	if total != 1 {
		what = "videos"
	}
	msg := "None of the " + strconv.Itoa(total) + " " + what + " AFKed found about " + briefing.ShortName(b.GameName) + " can go on this page"
	if total == 1 {
		msg = "The one video AFKed found about " + briefing.ShortName(b.GameName) + " can't go on this page"
	}
	if total == 1 && len(why) == 1 {
		one := map[bool]string{lang > 0: "it's in another language", junk > 0: "it's drama or clickbait", vague > 0: "it doesn't say what it shows", old > 0: "it's older than 30 days"}[true]
		return msg + ": " + one + ". These links find more on YouTube and Twitch:"
	}
	if len(why) > 0 && lang+junk+vague+old == total {
		if len(why) > 1 {
			why[len(why)-1] = "and " + why[len(why)-1]
		}
		sep := ", "
		if len(why) == 2 {
			sep = " "
		}
		msg += ": " + strings.Join(why, sep)
	}
	return msg + ". These links find more on YouTube and Twitch:"
}

// countWatch: "6 current videos and 2 Shorts", "1 current video", "3 Shorts".
func countWatch(videos, shorts int) string {
	var parts []string
	if videos > 0 {
		parts = append(parts, fmt.Sprintf("%d current %s", videos, map[bool]string{true: "video", false: "videos"}[videos == 1]))
	}
	if shorts > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", shorts, map[bool]string{true: "Short", false: "Shorts"}[shorts == 1]))
	}
	return strings.Join(parts, " and ")
}

// watchPageMin: the fewest videos the Watch page shows (before "See all")
// when the game has that many.
const watchPageMin = 10

// WatchCount: how many videos the Watch page lists (the daily video job
// checks its work with the app's own count).
func WatchCount(b briefing.Briefing, now time.Time) int { return len(watchRows(b, "", now, nil)) }

// WatchFreshCount: how many of the videos the Watch page lists are 14 days
// old or less (QA's freshness bar: 8; the page itself widens to 30 days).
func WatchFreshCount(b briefing.Briefing, now time.Time) int {
	n := 0
	for _, r := range watchRows(b, "", now, nil) {
		if r.s.Published.IsZero() || now.Sub(r.s.Published) <= videoMaxAge {
			n++
		}
	}
	return n
}

// WatchURLs: the videos the Watch page lists, in order.
func WatchURLs(b briefing.Briefing, now time.Time) []string {
	var out []string
	for _, r := range watchRows(b, "", now, nil) {
		out = append(out, r.s.URL)
	}
	return out
}

var watchTitles = map[string]string{"": "Videos", "top": "Top this week", "trending": "Trending now", "shorts": "Shorts", "guides": "Video guides", "latest": "Newest", "official": "From the developer"}

// videoList: one full view (a filter chip or "See all").
func videoList(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, filter string, favs map[string]bool) ([]Op, float64, []Hit) {
	rows := watchRows(b, filter, now, favs)
	if len(rows) == 0 {
		T := Theme
		msg := "Nothing here yet for " + briefing.ShortName(b.GameName) + "."
		return []Op{{Kind: OpText, X: 2, Y: 0, Text: line1(m, msg, FontBody, w), Font: FontBody, Color: T.Text2}}, lineH(FontBody) + 10, nil
	}
	ops, h, hits := videoSection(m, b, st, w, now, watchTitles[filter], "", rows, len(rows), favs)
	// "Show less" (founder, 2026-12-11: "where it says see all, there
	// needs to be a collapse that takes it back down"): beside the heading
	// and under the list, back to the sections.
	T := Theme
	lk := "‹ Show less"
	lw := m.Width(lk, FontSmallB)
	ops = append(ops, Op{Kind: OpText, X: w - lw - 2, Y: (lineH(FontTitle) - lineH(FontSmallB)) / 2, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
	hits = append(hits, Hit{X: w - lw - 10, Y: -4, W: lw + 14, H: lineH(FontTitle) + 8, Action: ActTabFilter, Index: -1, URL: ShowLess, Key: true, Tip: "Back to all sections"})
	if len(rows) > 4 {
		ops = append(ops, Op{Kind: OpText, X: (w - lw) / 2, Y: h + 4, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: (w-lw)/2 - 10, Y: h - 2, W: lw + 20, H: lineH(FontSmallB) + 12, Action: ActTabFilter, Index: -1, URL: ShowLess, Key: true, Tip: "Back to all sections"})
		h += lineH(FontSmallB) + 16
	}
	return ops, h, hits
}

// ShowLess is the filter URL of Watch's "Show less": back to the sections.
const ShowLess = "-"

// videoSection: a heading (with "See all (N) ›" when more exist), then the
// videos: rows, or a grid of cards for Shorts.
func videoSection(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, title, seeAll string, rows []vrow, total int, favs map[string]bool) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: title, Font: FontTitle, Color: T.Text})
	if seeAll != "" && total > len(rows) {
		lk := fmt.Sprintf("See all (%d) ›", total)
		lw := m.Width(lk, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: w - lw - 2, Y: y + (lineH(FontTitle)-lineH(FontSmallB))/2, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: w - lw - 10, Y: y - 4, W: lw + 14, H: lineH(FontTitle) + 8, Action: ActTabFilter, Index: -1, URL: seeAll, Key: true, Tip: "See all " + strings.ToLower(title)})
	}
	y += lineH(FontTitle) + 10
	if seeAll == "shorts" || (seeAll == "" && title == watchTitles["shorts"]) {
		cols := 3
		if w < 520 {
			cols = 2
		}
		gap := 8.0
		cw := (w - float64(cols-1)*gap) / float64(cols)
		th := cw * 9 / 16
		ch := th + 8 + 2*lineH(FontSmallB) + lineH(FontSmall) + 8
		for k, r := range rows {
			v := r.s
			x := float64(k%cols) * (cw + gap)
			cy := y + float64(k/cols)*(ch+gap)
			fill := T.CardBg
			if st.Hover.Action == ActOpen && st.Hover.Index == r.idx {
				fill = T.CardHover
			}
			ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: cy, W: cw, H: ch, Radius: T.CardRadius, Fill: fill})
			if st.img(v.Image) {
				ops = append(ops, Op{Kind: OpImage, X: x + 4, Y: cy + 4, W: cw - 8, H: th - 4, Radius: 6, Text: v.Image})
				ops = append(ops, playBadgeAt(x+cw/2, cy+th/2)...)
			} else {
				ops = append(ops, Op{Kind: OpRoundRect, X: x + 4, Y: cy + 4, W: cw - 8, H: th - 4, Radius: 6, Fill: T.CardHighlight})
				ops = append(ops, playBadgeAt(x+cw/2, cy+th/2)...)
			}
			ty := cy + th + 6
			for _, ln := range Wrap(m, v.Title, FontSmallB, cw-16, 2) {
				ops = append(ops, Op{Kind: OpText, X: x + 8, Y: ty, Text: ln, Font: FontSmallB, Color: T.Text})
				ty += lineH(FontSmallB)
			}
			meta := v.Source
			if v.Views > 0 {
				meta += " · " + views(v.Views)
			}
			if strings.HasPrefix(v.ID, "yts:") {
				meta += " · From YouTube search" // found by AFKed's daily search, not a followed channel
			}
			ops = append(ops, Op{Kind: OpText, X: x + 8, Y: cy + ch - lineH(FontSmall) - 6, Text: line1(m, meta, FontSmall, cw-16), Font: FontSmall, Color: T.Text2})
			hits = append(hits, Hit{X: x, Y: cy, W: cw, H: ch, Action: ActOpen, Index: r.idx, Key: true, Tip: videoTip(v, now), ContentTip: true})
		}
		n := (len(rows) + cols - 1) / cols
		return ops, y + float64(n)*(ch+gap) + 4, hits
	}
	for _, r := range rows {
		v := r.s
		x := 0.0
		rh := 70.0
		fill := T.CardBg
		if st.Hover.Action == ActOpen && st.Hover.Index == r.idx {
			fill = T.CardHover
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: w, H: rh, Radius: T.CardRadius, Fill: fill})
		if st.img(v.Image) {
			ops = append(ops, Op{Kind: OpImage, X: 6, Y: y + 6, W: 104, H: rh - 12, Radius: 6, Text: v.Image})
			ops = append(ops, playBadgeAt(58, y+rh/2)...)
			x = 118
		} else {
			x = 14
		}
		tw := w - x - 44
		if NewVideo(b, v) { // new since last time: the dot the tab's count points to
			ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y + 12 + lineH(FontSmallB)/2 - 3.5, W: 7, H: 7, Radius: 3.5, Fill: TokBrandAfkPurple})
			x += 13
			tw -= 13
		}
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + 12, Text: line1(m, v.Title, FontSmallB, tw), Font: FontSmallB, Color: T.Text})
		meta := v.Source
		if v.Views > 0 {
			meta += " · " + views(v.Views)
		}
		if strings.HasPrefix(v.ID, "yts:") {
			meta += " · From YouTube search"
		}
		meta += " · " + briefing.Ago(v.Published, now)
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + 12 + lineH(FontSmallB) + 2, Text: line1(m, meta, FontSmall, tw), Font: FontSmall, Color: T.Text2})
		// The star saves this video (founder, 2026-12-11: starring one
		// video lit every video by the same creator). No Follow button on
		// rows (founder: "follow and following isn't working, not sure we
		// need that"): creators are favorited in Watch's creators list.
		sops, sh := saveButton(w-36, y+(rh-24)/2, savedSet(st)[v.URL], v.URL, r.idx)
		ops = append(ops, sops...)
		hits = append(hits, sh, Hit{X: 0, Y: y, W: w - 40, H: rh, Action: ActOpen, Index: r.idx, Key: true, Tip: videoTip(v, now), ContentTip: true})
		y += rh + 8
	}
	return ops, y, hits
}

// guideVideosBlock: Meta's guide videos (top 3) with a way into Watch ›
// Guides. Index -2 on ActTabFilter = switch to Watch with that filter.
func guideVideosBlock(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	rows := watchRows(b, "guides", now, favSet(st))
	if len(rows) == 0 {
		return nil, 0, nil
	}
	total := len(rows)
	if len(rows) > 3 {
		rows = rows[:3]
	}
	ops, h, hits := videoSection(m, b, st, w, now, "Guide videos", "", rows, total, favSet(st))
	T := Theme
	lk := "See all guide videos in Watch ›"
	if total > len(rows) {
		lk = fmt.Sprintf("See all %d guide videos in Watch ›", total)
	}
	lw := m.Width(lk, FontSmallB)
	ops = append(ops, Op{Kind: OpText, X: w - lw - 2, Y: 2, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
	hits = append(hits, Hit{X: w - lw - 10, Y: -2, W: lw + 14, H: lineH(FontTitle) + 6, Action: ActTabFilter, Index: -2, URL: "guides", Key: true, Tip: "Open Watch › Guides"})
	return ops, h, hits
}

// playBadgeAt: a small play mark centred on (cx, cy).
func playBadgeAt(cx, cy float64) []Op {
	ops := playBadge(0, 0)
	for i := range ops {
		ops[i].X += cx
		ops[i].Y += cy
	}
	return ops
}

// creatorsList: this game's top creators (up to 25) with link buttons and
// a star each.
func creatorsList(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, favs map[string]bool) ([]Op, float64, []Hit) {
	ops, hits, h := creatorsPage(b, st, m, w, now)
	return ops, h, hits
}

// favoritesView: My Favorites. Defaults to every game; All Games / This
// Game filters and search (Query) when the full view is open. compact:
// the short preview at the top of For This Game.
func favoritesView(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time, compact bool) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	title := "Favorite creators"
	if !compact && len(st.FavCreators) == 0 {
		// Nothing followed yet: say what this is and how to fill it, with
		// no filters or search box around an empty list.
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "Follow the creators you like", Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle) + 6
		for _, ln := range Wrap(m, "Tap the star on any video or creator, or type a YouTube @handle below. Their new videos about this game then rank first in Watch, in every game you play.", FontBody, w, 4) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
		y += 10
		sops, sh, shits := contentSearch(m, st, w, "Type a YouTube @handle and press Enter to follow")
		for _, op := range sops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h := range shits {
			h.Y += y
			hits = append(hits, h)
		}
		return ops, y + sh + 10, hits
	}
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: title, Font: FontTitle, Color: T.Text})
	if compact && len(st.FavCreators) > 2 {
		lk := "See all →"
		lw := m.Width(lk, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: w - lw, Y: y + 2, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: w - lw - 6, Y: y - 4, W: lw + 12, H: 26, Action: ActTabFilter, Index: -1, URL: "fav", Key: true, Tip: "All favorite creators"})
	}
	y += lineH(FontTitle) + 10
	if !compact {
		// All Games / This Game, then search.
		scopes := []TabFilter{{ID: "", Label: "Every game"}, {ID: "this", Label: "Only " + briefing.ShortName(b.GameName)}}
		cops, chits, ch := chipBar(m, scopes, st.FavScope, w)
		for _, op := range cops {
			op.Y += y
			ops = append(ops, op)
		}
		for _, h := range chits {
			h.Y += y
			h.Action = ActFavScope
			hits = append(hits, h)
		}
		y += ch + 10
		{ // search the list, or follow someone new by @handle
			sops, sh, shits := contentSearch(m, st, w, "Search favorites, or type a YouTube @handle to follow")
			for _, op := range sops {
				op.Y += y
				ops = append(ops, op)
			}
			for _, h := range shits {
				h.Y += y
				hits = append(hits, h)
			}
			y += sh + 12
		}
	}
	var list []store.FavCreator
	q := strings.ToLower(strings.TrimSpace(st.Query))
	if !compact && strings.HasPrefix(q, "@") && len(q) > 2 {
		lbl := "Press Enter to follow " + strings.TrimSpace(st.Query) + " on YouTube"
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: line1(m, lbl, FontSmallB, w), Font: FontSmallB, Color: T.AccentSoft})
		y += lineH(FontSmallB) + 10
		q = strings.TrimPrefix(q, "@")
	}
	for _, f := range st.FavCreators {
		if !compact && st.FavScope == "this" && !covers(f, b.GameName) {
			continue
		}
		if !compact && q != "" && !strings.Contains(strings.ToLower(f.Name+" "+strings.Join(f.Games, " ")), q) {
			continue
		}
		list = append(list, f)
	}
	if compact && len(list) > 2 {
		list = list[:2]
	}
	if len(list) == 0 {
		msg := "Your favorite creators, wherever you play. Star a creator to add them here."
		if len(st.FavCreators) > 0 {
			msg = "None of your favorite creators cover this game yet. Choose Every game to see them all."
		}
		for _, ln := range Wrap(m, msg, FontBody, w, 3) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
			y += lineH(FontBody)
		}
		return ops, y + 8, hits
	}
	cols := 1
	if w >= 560 {
		cols = 2
	}
	cw := (w - float64(cols-1)*10) / float64(cols)
	ch := 96.0
	for i, f := range list {
		x := float64(i%cols) * (cw + 10)
		cy := y + float64(i/cols)*(ch+10)
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: cy, W: cw, H: ch, Radius: T.CardRadius, Fill: T.CardBg})
		ini := strings.ToUpper(string([]rune(f.Name + "?")[0]))
		ops = append(ops, Op{Kind: OpRoundRect, X: x + 12, Y: cy + 12, W: 32, H: 32, Radius: 16, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.3)},
			Op{Kind: OpText, X: x + 12 + (32-m.Width(ini, FontTitle))/2, Y: cy + 12 + (32-lineH(FontTitle))/2, Text: ini, Font: FontTitle, Color: T.Text})
		tx := x + 54
		ttw := cw - 54 - 40
		ops = append(ops, Op{Kind: OpText, X: tx, Y: cy + 12, Text: line1(m, f.Name, FontHeadline, ttw), Font: FontHeadline, Color: T.AccentSoft})
		games := strings.Join(f.Games, " · ")
		if games == "" {
			games = "Saved creator"
		}
		ops = append(ops, Op{Kind: OpText, X: tx, Y: cy + 12 + lineH(FontHeadline), Text: line1(m, games, FontSmall, ttw), Font: FontSmall, Color: T.Text2})
		sops, sh := starButton(x+cw-36, cy+10, true, f.Key, f.Name, -1)
		ops = append(ops, sops...)
		hits = append(hits, sh)
		// Latest known video (cached), else the channel link. Nothing is
		// invented: no activity or live status without data.
		ly := cy + ch - 30
		if f.LatestURL != "" {
			lt := "Latest: " + f.LatestTitle
			ops = append(ops, Op{Kind: OpText, X: x + 12, Y: ly + 4, Text: line1(m, lt, FontSmall, cw-24-100), Font: FontSmall, Color: T.Text})
			hits = append(hits, Hit{X: x + 8, Y: ly, W: cw - 120, H: 24, Action: ActOpen, Index: -4, URL: f.LatestURL, Key: true, Tip: "Watch " + f.Name + "'s latest video"})
		}
		lk := "View channel ↗"
		lw := m.Width(lk, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: x + cw - 12 - lw, Y: ly + 4, Text: lk, Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: x + cw - 18 - lw, Y: ly, W: lw + 12, H: 24, Action: ActOpen, Index: -4, URL: f.URL, Key: true, Tip: f.Name + "'s channel"})
	}
	rows := (len(list) + cols - 1) / cols
	y += float64(rows)*(ch+10) - 10
	if !compact {
		y += 8
		for _, ln := range Wrap(m, "Favorites follow you across games. This game's recommendations stay about this game.", FontSmall, w, 2) {
			ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall)
		}
	}
	return ops, y + 4, hits
}

// covers: the favorite has been seen covering this game.
func covers(f store.FavCreator, game string) bool {
	for _, g := range f.Games {
		if strings.EqualFold(g, game) {
			return true
		}
	}
	return false
}

// moreToWatch: link-outs for more than AFKed's own list (guides and new
// uploads on YouTube, streams on Twitch). Links only: AFKed reads no live
// data, so it never says who is live.
func moreToWatch(m Measurer, b briefing.Briefing, st UIState, w float64) ([]Op, float64, []Hit) {
	T := Theme
	name := briefing.ShortName(b.GameName)
	q := url.QueryEscape(briefing.YouTubeQuery(b.GameName))
	links := []struct{ label, u string }{
		{name + " guides on YouTube", "https://www.youtube.com/results?search_query=" + url.QueryEscape(briefing.YouTubeQuery(b.GameName)+" guide")},
		{"Newest " + name + " videos", "https://www.youtube.com/results?search_query=" + q + "&sp=CAI%3D"},
		{"Find " + name + " streams on Twitch", "https://www.twitch.tv/search?term=" + q},
	}
	var ops []Op
	var hits []Hit
	ops = append(ops, Op{Kind: OpText, X: 2, Y: 0, Text: "More to watch", Font: FontTitle, Color: T.Text})
	y := lineH(FontTitle) + 8
	x := 0.0
	ch := 30.0
	for _, l := range links {
		lw := m.Width(l.label+" ↗", FontSmallB) + 24
		if x > 0 && x+lw > w {
			x = 0
			y += ch + 8
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: lw, H: ch, Radius: 15, Fill: T.CardBg, Border: T.PanelBorder, HasBorder: true},
			Op{Kind: OpText, X: x + 12, Y: y + (ch-lineH(FontSmallB))/2, Text: l.label + " ↗", Font: FontSmallB, Color: T.AccentSoft})
		hits = append(hits, Hit{X: x, Y: y, W: lw, H: ch, Action: ActOpen, Index: -4, URL: l.u, Tip: "Opens in your browser"})
		x += lw + 8
	}
	return ops, y + ch + 6, hits
}

// savedSet: saved video URLs.
func savedSet(st UIState) map[string]bool {
	m := map[string]bool{}
	for _, v := range st.SavedVideos {
		m[v.URL] = true
	}
	return m
}

// saveButton: the video's star: save it to Watch › Saved, or remove it.
func saveButton(x, y float64, on bool, url string, idx int) ([]Op, Hit) {
	T := Theme
	col := T.Text3
	tip := "Save this video"
	if on {
		col, tip = T.Warning, "Remove from saved videos"
	}
	return starIcon(x+12, y+12, 8, col, on), Hit{X: x, Y: y, W: 24, H: 24, Action: ActSaveVideo, Index: idx, URL: url, Key: true, Tip: tip}
}

// savedView: Watch › Saved: the videos the player starred, newest save
// first, from any game. Each opens on YouTube; the star removes it.
func savedView(m Measurer, b briefing.Briefing, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	ops = append(ops, Op{Kind: OpText, X: 2, Y: 0, Text: "Saved videos", Font: FontTitle, Color: T.Text})
	y := lineH(FontTitle) + 10
	if len(st.SavedVideos) == 0 {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: line1(m, "Star a video to keep it here.", FontBody, w), Font: FontBody, Color: T.Text2})
		return ops, y + lineH(FontBody) + 10, hits
	}
	for k, v := range st.SavedVideos {
		rh := 70.0
		fill := T.CardBg
		if st.Hover.Action == ActOpen && st.Hover.Index == -2-k {
			fill = T.CardHover
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: 0, Y: y, W: w, H: rh, Radius: T.CardRadius, Fill: fill})
		x := 14.0
		if st.img(v.Image) {
			ops = append(ops, Op{Kind: OpImage, X: 6, Y: y + 6, W: 104, H: rh - 12, Radius: 6, Text: v.Image})
			ops = append(ops, playBadgeAt(58, y+rh/2)...)
			x = 118
		}
		tw := w - x - 44
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + 12, Text: line1(m, v.Title, FontSmallB, tw), Font: FontSmallB, Color: T.Text})
		var meta []string
		for _, p := range []string{v.Creator, v.Game} {
			if p != "" {
				meta = append(meta, p)
			}
		}
		if !v.Added.IsZero() {
			meta = append(meta, "saved "+briefing.Ago(v.Added, now))
		}
		ops = append(ops, Op{Kind: OpText, X: x, Y: y + 12 + lineH(FontSmallB) + 2, Text: line1(m, strings.Join(meta, " · "), FontSmall, tw), Font: FontSmall, Color: T.Text2})
		sops, sh := saveButton(w-36, y+(rh-24)/2, true, v.URL, -1)
		ops = append(ops, sops...)
		hits = append(hits, sh, Hit{X: 0, Y: y, W: w - 40, H: rh, Action: ActOpen, Index: -2 - k, URL: v.URL, Key: true, Tip: "Watch on YouTube"})
		y += rh + 8
	}
	return ops, y, hits
}

// videoKey: one video however it reached the list (its watch id, else its
// title): Fortnite's trailer came from its channel and from a search.
func videoKey(s briefing.Story) string {
	u := s.URL
	if i := strings.Index(u, "v="); i >= 0 {
		return "yt:" + strings.SplitN(u[i+2:], "&", 2)[0]
	}
	if i := strings.Index(u, "/shorts/"); i >= 0 {
		return "yt:" + u[i+8:]
	}
	return strings.ToLower(strings.Join(strings.Fields(s.Title), " "))
}

// varied: the first n rows, at most two from one channel while others are
// left (QA v0.95.1-RC3: Genshin's Newest was four official cinematics while
// Zy0x's guides sat further down).
func varied(rows []vrow, n int) []vrow {
	if len(rows) <= n {
		return rows
	}
	// Which rows, chosen for variety; their order stays the section's own
	// (QA v0.95.2-RC3: Siege's Newest put Dec 9 and Dec 5 ahead of
	// yesterday's videos, from the top-up appended at the end).
	pick := map[int]bool{}
	per := map[string]int{}
	for i, r := range rows {
		if len(pick) < n && per[r.s.Source] < 2 {
			pick[i] = true
			per[r.s.Source]++
		}
	}
	for i := range rows {
		if len(pick) >= n {
			break
		}
		pick[i] = true
	}
	out := make([]vrow, 0, n)
	for i, r := range rows {
		if pick[i] {
			out = append(out, r)
		}
	}
	return out
}
