package layout

import (
	"html"
	"regexp"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// Discover (founder D29, 2026-12-15): one page for what changed. It opens
// with how long the player was away ("Back from AFK: 7 days"), then what's
// coming up (announced, dated), then "While you were AFK" (the top three,
// ranked by briefing.Compose as before). A game without a profile has no
// What's New tab any more: its patches, latest-patch card and developer
// posts follow on Discover (discoverFold), each story once per screen.

// CatchUpTitle: the catch-up card's heading.
const CatchUpTitle = "While you were AFK"

// ComingUpTitle: the Coming up block's heading.
const ComingUpTitle = "Coming up"

// awayTitle: "Back from AFK: N days" (days since the player last played
// this game), or "Since your last session" under a day or on a first
// session.
func awayTitle(b briefing.Briefing, now time.Time) string {
	if b.AwayFrom.IsZero() {
		return "Since your last session"
	}
	days := int(now.Sub(b.AwayFrom).Hours() / 24)
	if days < 1 {
		return "Since your last session"
	}
	return "Back from AFK: " + count(days, "day", "days")
}

// ComingUpLine: one Coming up row, "Season 41: Eternal Conflict · Fri Dec
// 18 · in 3 days" (or "… · Live").
func ComingUpLine(u briefing.Upcoming, now time.Time) string {
	return u.Name + " · " + u.When(now)
}

// comingUpCard: the announced items of the next two weeks, each with its
// date and countdown, credited to who announced it; a tap opens the post.
func comingUpCard(m Measurer, ups []briefing.Upcoming, w float64, now time.Time) ([]Op, float64, []Hit) {
	if len(ups) == 0 {
		return nil, 0, nil
	}
	T := Theme
	ip := 16.0
	y := ip
	ops := []Op{{Kind: OpText, X: ip, Y: y, Text: ComingUpTitle, Font: FontTitle, Color: T.Text}}
	y += lineH(FontTitle) + 8
	var hits []Hit
	for k, u := range ups {
		if k > 0 {
			ops = append(ops, Op{Kind: OpLine, X: ip, Y: y, W: w - 2*ip, H: 1, Fill: T.Divider})
			y += 8
		}
		rowY := y
		col := T.AccentSoft
		if strings.HasPrefix(u.When(now), "Live") {
			col = T.Success
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y + 7, W: 6, H: 6, Radius: 3, Fill: col})
		for _, ln := range Wrap(m, ComingUpLine(u, now), FontBodyB(), w-2*ip-14, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y, Text: ln, Font: FontBodyB(), Color: T.Text})
			y += lineH(FontBodyB())
		}
		if u.Source != "" {
			// A press-reported event carries the site's own badge, never
			// "Official" (QA v0.94.3: "Winterfest · reported by Destructoid").
			badge := u.Source + " · Official"
			if u.Reported {
				badge = u.Source
			}
			ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y + 2, Text: line1(m, badge, FontSmall, w-2*ip-14), Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall) + 4
		}
		if u.Index >= 0 {
			hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY + 6, Action: ActOpen, Index: u.Index, Key: true, Tip: "Read the announcement"})
		} else if u.URL != "" {
			hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY + 6, Action: ActOpen, Index: -3, URL: u.URL, Key: true, Tip: "Read the announcement"})
		}
		y += 4
	}
	y += ip - 6
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y, hits
}

// hasUpdatesTab: the game still has a tab of its own for What's New
// content (a profiled game's Patch Notes / Updates destination).
func hasUpdatesTab(b briefing.Briefing) bool {
	id := tabID("updates")
	for _, t := range gameTabs(b) {
		if t.id == id {
			return true
		}
	}
	return false
}

// discoverFold: What's New on Discover, for games without a tab for it:
// the latest-patch card, then patches, game health, developer posts and
// roadmaps (What's New's own list, in its order), leaving out every story
// already on this screen. Sentences already said stay unsaid (st.said).
func discoverFold(m Measurer, b briefing.Briefing, st UIState, shown map[int]bool, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	put := func(o []Op, h float64, hs []Hit) {
		for _, op := range o {
			op.Y += y
			ops = append(ops, op)
		}
		for _, x := range hs {
			x.Y += y
			hits = append(hits, x)
		}
		y += h + 10
	}
	head := func() {
		if y > 0 {
			return
		}
		put([]Op{{Kind: OpText, X: 0, Y: 4, Text: "Patches & developer news", Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text},
			{Kind: OpLine, X: 0, Y: 36, W: w, H: 1, Fill: T.Divider}}, 38, nil)
	}
	if b.LatestPatch != nil && !b.LatestPatch.OtherTitle && !shown[briefing.PatchIndex] {
		head()
		put(latestPatchCard(m, b, st, w, now))
	}
	groups := GroupStories(b)
	seen := map[string]bool{}
	for i := range shown {
		if i >= 0 && i < len(b.Stories) {
			seen[storyKey(b.Stories[i])] = true
		}
	}
	for _, idx := range tabStories(b, groups, tabID("updates")) {
		if idx < 0 || idx >= len(b.Stories) || shown[idx] || st.Exclude[idx] {
			continue
		}
		s := b.Stories[idx]
		if !videosOnDiscover && isVideoStory(s) {
			continue // videos live on Watch (founder, QA v0.94.4)
		}
		switch intel.TypeOf(s.Item) {
		case intel.TypeTrailer, intel.TypeVideo, intel.TypeStore, intel.TypePlatform:
			continue // the topic rule (R1): no trailers, store or platform posts here
		}
		if k := storyKey(s); seen[k] {
			continue
		} else {
			seen[k] = true
		}
		head()
		put(card(m, s, idx, st, w, now))
	}
	if y == 0 {
		return nil, 0, nil
	}
	return ops, y, hits
}

// latestPatchTop: the first block on every game's Discover (founder,
// 2026-12-16): "Latest patch · Tue Dec 15", the update's name and its
// named changes, even when it's older than the last session. Opens the
// game's Patch Notes.
func latestPatchTop(m Measurer, b briefing.Briefing, w float64, now time.Time) ([]Op, float64, []Hit) {
	p := b.TopPatch()
	// The newest qualifying item, press or the developer's own video (QA
	// v0.95.2-RC4: Fortnite showed Polygon's Dec 17 Winterfest article
	// over Fortnite's own Dec 25 "Lord of the Rings journeys into
	// Fortnite!"). Official patch notes always win.
	if p != nil && !p.Official && p.Role != "official" {
		// A credited article has the facts; a video only a title ("The
		// fellowship has arrived."): the video takes the card only when
		// it is clearly newer, by more than three days.
		if v := LiveVersionVideo(b, now); v != nil && v.Published.Sub(p.Published) > 72*time.Hour && len(b.Titles) == 0 {
			p = nil
		}
	}
	T := Theme
	ip := 16.0
	if p == nil {
		// Said, not left blank (founder, 2026-12-16): the top of every
		// game is about its latest update, even when no source has one.
		if b.GameName == "" || len(b.Stories)+len(b.Announced) == 0 {
			return nil, 0, nil
		}
		y := ip
		var ops []Op
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: "Latest update", Font: FontSmallB, Color: T.AccentSoft})
		y += lineH(FontSmallB) + 4
		msg := NoPatchNotesLine(b, now)
		// Its last patch is older than a year: say when, not "no feed"
		// over a dated patch post (QA v0.94.7-RC1, Dark Souls Remastered:
		// Steam News's last patch post is from November 2022).
		for _, s := range b.Stories {
			if s.Category == sources.CatPatch && s.Official && !s.Published.IsZero() {
				msg = "No " + b.GameName + " update in the last year. Its last patch post, from " + s.Published.In(now.Location()).Format("Jan 2, 2006") + ", is below."
				break
			}
		}
		if len(b.Titles) > 0 {
			// A title is chosen: its own patch or nothing, never another
			// title's (QA v0.94.4: "Showing Black Ops 7" over a Warzone patch).
			msg = "No " + strings.Join(b.Titles, " or ") + " patch notes in AFKed's sources since your last session. Other titles' notes are under Patch Notes."
		}
		// The developer's own "version is live" announcement (QA v0.95.2-RC1:
		// Genshin Impact's "Version 7.3 Now Available" video, Dec 16, under
		// an empty card for five builds): the update, its date and a link,
		// never changes AFKed can't read.
		var hits []Hit
		if v := LiveVersionVideo(b, now); v != nil && len(b.Titles) == 0 {
			ops = ops[:0]
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y - lineH(FontSmallB) - 4, Text: "Latest update · " + v.Published.In(now.Location()).Format("Mon Jan 2"), Font: FontSmallB, Color: T.AccentSoft})
			for _, ln := range Wrap(m, briefing.TidyHeadline(v.Title, b.GameName), FontTitle, w-2*ip, 2) {
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontTitle, Color: T.Text})
				y += lineH(FontTitle)
			}
			y += 6
			msg = "Announced in " + firstNonEmptyL(v.Source, v.Publisher) + "'s own video. Its details aren't in the news AFKed read, so AFKed lists no changes."
			for _, ln := range Wrap(m, msg, FontBody, w-2*ip, 3) {
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 4, Text: firstNonEmptyL(v.Source, v.Publisher) + " on YouTube · Watch the announcement →", Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall) + 4
			hits = append(hits, Hit{X: 0, Y: 0, W: w, H: y + ip, Action: ActOpen, Index: -3, URL: v.URL, Key: true, Tip: "Watch the announcement"})
		} else {
			for _, ln := range Wrap(m, msg, FontBody, w-2*ip, 6) {
				ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: T.Text2})
				y += lineH(FontBody)
			}
		}
		y += ip
		ops = append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardHighlight, Border: T.Divider, HasBorder: true}}, ops...)
		return ops, y, hits
	}
	var ops []Op
	y := ip
	kind := "Latest patch · "
	if !briefing.IsPatchPost(p) {
		kind = "Latest update · "
	}
	// A date without a year is this year's: an older update says its
	// year (QA v0.94.7 RC2 check: Celeste's 2021 patch read "Mon Mar 29").
	pd := briefing.PatchDate(p).In(now.Location())
	lbl := kind + pd.Format("Mon Jan 2")
	if now.Sub(pd) > 300*24*time.Hour {
		lbl = kind + pd.Format("Jan 2, 2006")
	}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: lbl, Font: FontSmallB, Color: T.AccentSoft})
	if p.Fresh || (b.LatestPatchNew && !b.IsViewed(*p)) {
		x := ip + m.Width(lbl, FontSmallB) + 10
		nw := m.Width("NEW", FontBadge) + 12
		ops = append(ops,
			Op{Kind: OpRoundRect, X: x, Y: y - 1, W: nw, H: 20, Radius: 4, Fill: Mix(T.Success, T.CardHighlight, 0.2)},
			Op{Kind: OpText, X: x + 6, Y: y + 1, Text: "NEW", Font: FontBadge, Color: T.Success})
	}
	y += lineH(FontSmallB) + 4
	for _, ln := range Wrap(m, briefing.TidyHeadline(p.Title, b.GameName), FontTitle, w-2*ip, 2) {
		ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontTitle, Color: T.Text})
		y += lineH(FontTitle)
	}
	y += 6
	lines := briefing.PatchFirstLines(p, 5)
	if wk := briefing.CurrentScheduleLine(p, now); wk != "" {
		lines = append([]string{wk}, lines...)
		if len(lines) > 5 {
			lines = lines[:5]
		}
	}
	for k := range lines {
		lines[k] = html.UnescapeString(lines[k]) // "You&#39;ll" (QA v0.94.0, Warframe)
	}
	for _, l := range lines {
		col := T.Text
		switch {
		case strings.HasPrefix(l, "▲"):
			col = T.Success
		case strings.HasPrefix(l, "▼"):
			col = T.Danger
		}
		for k, ln := range Wrap(m, l, FontBody, w-2*ip, factLines(l)) {
			c := T.Text
			if k == 0 {
				c = col
			}
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontBody, Color: c})
			y += lineH(FontBody)
		}
	}
	src := p.Source
	more := " · Read all the changes →"
	notes := briefing.IsPatchPost(p)
	if hasUpdatesTab(b) && notes {
		more = " · All changes in Patch Notes →"
	} else if !notes {
		more = " · Read more →"
	}
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y + 4, Text: src + more, Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 4 + ip
	ops = append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: T.CardHighlight, Border: T.Divider, HasBorder: true}}, ops...)
	hit := Hit{X: 0, Y: 0, W: w, H: y, Action: ActOpen, Index: briefing.PatchIndex, Key: true, Tip: "Read all the changes"}
	if b.LatestPatch == nil || p != b.LatestPatch {
		hit = Hit{X: 0, Y: 0, W: w, H: y, Action: ActOpen, Index: storyIndex(b, p), URL: p.URL, Key: true, Tip: "Read all the changes"}
		if hit.Index >= 0 {
			hit.URL = ""
		}
	}
	if hasUpdatesTab(b) && notes {
		hit = Hit{X: 0, Y: 0, W: w, H: y, Action: ActTab, Index: patchRoute(b), Key: true, Tip: "All changes in Patch Notes"}
	}
	return ops, y, []Hit{hit}
}

// patchRoute: where a game's patch notes live (its menu's Patch Notes, or
// Discover's own patches for a game without a menu).
func patchRoute(b briefing.Briefing) int {
	if g, ok := navFor(b.GameKey); ok {
		for i, d := range g.Dests {
			if d.Key == "patch" {
				return destRoute(g, i)
			}
		}
	}
	return secIndex("updates") + 1
}

// storyIndex: where a story sits in the briefing's stories (-3 when it
// isn't one of them: opened by its link).
func storyIndex(b briefing.Briefing, p *briefing.Story) int {
	for i := range b.Stories {
		if b.Stories[i].ID == p.ID {
			return i
		}
	}
	return -3
}

// NoPatchNotesLine: what the latest-update card says when no source has a
// patch post (v0.95.0, honest wording). "No patch feed" was untrue for
// games whose official news answered (Titanfall 2, Balatro, Sekiro: Steam
// News works, the developer posts no patches there) and for Fortnite, read
// through approved press. Say what is true: no patch notes in AFKed's
// sources, and when the developer last posted, if AFKed has that post.
// Never a date AFKed doesn't have, never "caught up".
func NoPatchNotesLine(b briefing.Briefing, now time.Time) string {
	// Why, in plain words (QA v0.95.2-RC1, Fortnite): the press AFKed reads
	// for patch summaries posted none in the last 30 days.
	msg := "No " + b.GameName + " patch notes in AFKed's sources yet. " + briefing.PressPatchWhy + " They show here as soon as a source posts them."
	var last time.Time
	for _, list := range [][]briefing.Story{b.Stories, b.Announced} {
		for _, s := range list {
			if s.Official && !s.Sponsored && !s.OtherTitle && !isVideoStory(s) && !s.Published.IsZero() && s.Published.After(last) && !s.Published.After(now) {
				last = s.Published
			}
		}
	}
	if !last.IsZero() {
		layout := "Jan 2"
		if last.Year() != now.Year() {
			layout = "Jan 2, 2006"
		}
		msg = "No " + b.GameName + " patch notes in AFKed's sources yet. Its developer last posted on " + last.In(now.Location()).Format(layout) + "."
	}
	return msg
}

// reVersionLive: a developer's own "this version is live" title ("Version
// 7.3 Now Available", "Update 39.20 is live", "Patch 2.1 out now").
var reVersionLive = regexp.MustCompile(`(?i)\b(version|ver\.?|update|patch|v)\s*\d+(\.\d+)+\b.{0,40}\b(now available|available now|now live|is live|out now|is here|is out)\b`)

// reEventLiveVideo: a developer's own video saying an event or update is
// on now (QA v0.95.2-RC3: Minecraft's "THE SNOWBALL SHOWDOWN STARTS NOW!",
// Roblox's "unwrapping day 2 is here").
var reEventLiveVideo = regexp.MustCompile(`(?i)\b(starts now|is here|is live|now live|has begun|begins now|is open|is back|out now|journeys into|comes to|arrives in|has arrived|crossover|collab(oration)?)\b`)

// LiveVersionVideo: the developer's newest own video that announces a
// version as live (30 days) or an event or update as on now (14 days).
func LiveVersionVideo(b briefing.Briefing, now time.Time) *briefing.Story {
	var best *briefing.Story
	for _, list := range [][]briefing.Story{b.Stories, b.Announced, b.TopVideos} {
		for i := range list {
			s := &list[i]
			if !(s.Official || s.Role == "official" || s.Kind == "official") || s.OtherTitle || s.Sponsored || s.Published.IsZero() || s.Published.After(now) || now.Sub(s.Published) > 30*24*time.Hour {
				continue
			}
			if !reVersionLive.MatchString(s.Title) && !(now.Sub(s.Published) <= 14*24*time.Hour && reEventLiveVideo.MatchString(s.Title)) {
				continue
			}
			if best == nil || s.Published.After(best.Published) {
				best = s
			}
		}
	}
	return best
}
