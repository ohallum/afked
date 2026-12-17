package briefing

import (
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
	"afked/internal/intel"
)

// Game intelligence (ADR-0021): the game's profile decides which topics
// lead Catch Up and how stories rank inside them. Deterministic and local.

// tagIntel sets each story's topic, modes and spoiler flag.
func tagIntel(ss []Story, p *catalog.IntelProfile, reveal bool) {
	if p == nil {
		return
	}
	patchTopic := ""
	for _, t := range p.Topics() {
		if t.Kind == "patch" {
			patchTopic = t.ID
			break
		}
	}
	for i := range ss {
		s := &ss[i]
		text := s.Title
		s.Topic = p.TopicOf(text)
		// A change is a change first: a hotfix about mages is Patch Notes,
		// not Builds (the builds it affects are named in the row).
		if patchTopic != "" && s.Topic != patchTopic {
			if t, ok := p.Topic(patchTopic); ok && p.Matcher(t).MatchString(text) {
				s.Topic = patchTopic
			}
		}
		switch {
		case s.Section == intel.Updates && patchTopic != "":
			s.Topic = patchTopic // official changes are the game's patch topic
		case s.Topic == "" && len(s.Loadout) > 0:
			for _, t := range p.Topics() {
				if t.Kind == "loadout" || t.Kind == "build" || t.Kind == "deck" || t.Kind == "setup" {
					s.Topic = t.ID
					break
				}
			}
		}
		s.Modes = p.ModeOf(text + " " + s.Summary)
		s.Spoiler = p.Spoilers && catalog.SpoilerWords.MatchString(text+" "+s.Summary)
		if s.Spoiler && !reveal {
			// Story-driven game: the headline itself can spoil, so every
			// screen shows a neutral line; opening it shows the original.
			orig := s.Item
			s.Unmasked = &orig
			s.Title = "Possible story spoiler from " + s.Source + ". Open it to read."
			s.Summary, s.Highlights, s.Facts = "", nil, nil
		}
	}
}

// IntelTopic is one topic's content for the game's intelligence module.
type IntelTopic struct {
	Topic   catalog.Topic
	Primary bool
	Rows    []IntelRow
	Sources []catalog.ProfileSource // where players look for more (link-out)
}

// IntelRow is one answer in a topic: a story (Index into Stories, or the
// Library when Established) or a pick (Index into MetaFor(b).Picks).
type IntelRow struct {
	Story       *Story
	Index       int
	Pick        *Pick
	Established bool // evergreen material, not new (never shown as news)
	Score       float64
}

// IntelWeights: the brief's starting ranking factors (practical value
// 35%, relevance 25%, time sensitivity 15%, source reliability 15%,
// novelty 10%), applied inside a topic. Overrides: critical changes and
// expiring opportunities lead regardless.
var IntelWeights = struct{ Value, Relevance, Time, Reliability, Novelty float64 }{0.35, 0.25, 0.15, 0.15, 0.10}

// rowScore: 0..1 from the story's own signals.
func rowScore(s Story, rank int, primary bool, opens int, now time.Time) float64 {
	w := IntelWeights
	value := 0.4
	if len(s.Facts) > 0 || len(s.Loadout) > 0 {
		value = 1 // concrete numbers or a complete configuration
	} else if s.Summary != "" {
		value = 0.6
	}
	rel := 0.5
	if primary {
		rel = 1 - 0.08*float64(rank)
	}
	if opens > 0 { // the player opens this topic often (local history)
		rel += 0.05 * float64(min(opens, 4))
	}
	ts := 0.3
	if !s.Ends.IsZero() && s.Ends.After(now) && s.Ends.Sub(now) < 72*time.Hour {
		ts = 1
	} else if s.Highlight {
		ts = 0.9
	}
	rely := map[intel.Confidence]float64{intel.Official: 1, intel.Confirmed: 0.9, intel.Reported: 0.6, intel.PlayerReport: 0.4}[s.Confidence]
	if rely == 0 {
		rely = 0.5
	}
	nov := 0.2
	if !s.Earlier && !s.Older {
		nov = 1
	}
	return w.Value*value + w.Relevance*rel + w.Time*ts + w.Reliability*rely + w.Novelty*nov
}

// IntelTopics: the game's topics with content, primary first in the
// profile's order, then secondary. Stories in skip (already shown higher
// up) are left out; empty topics are left out (never filled with
// placeholders). mode filters out stories about other modes only.
func (b Briefing) IntelTopics(skip map[int]bool, mode string, now time.Time) []IntelTopic {
	p := b.Intel
	if p == nil {
		return nil
	}
	mb := MetaFor(b)
	var out []IntelTopic
	for _, t := range p.Topics() {
		rank, primary := p.IsPrimary(t.ID)
		it := IntelTopic{Topic: t, Primary: primary, Sources: p.SourcesFor(t.ID)}
		opens := b.IntelPrefs.Opens[t.ID]
		for i := range b.Stories {
			s := &b.Stories[i]
			if s.Topic != t.ID || skip[i] || s.Sponsored || s.OtherTitle || !modeOK(s.Modes, mode) {
				continue
			}
			// The catch-up's rules carry to every module (founder,
			// 2026-12-12: "the rule needs to carry forward for
			// everything"): no asides, no past dates, no tag titles, no
			// sibling games.
			if !topicOK(*s, now) || otherInSeries(b.GameName, s.Title) || (t.Kind == "patch" && superseded(b, *s) && !samePatch(b, *s)) {
				continue
			}
			it.Rows = append(it.Rows, IntelRow{Story: s, Index: i, Score: rowScore(*s, rank, primary, opens, now)})
		}
		// Evergreen material for this topic, labelled as established.
		base := len(b.Stories)
		for _, sec := range []intel.Section{intel.Meta, intel.Guides} {
			for k := range b.Library[sec] {
				s := &b.Library[sec][k]
				if s.Topic == t.ID && !s.OtherTitle && modeOK(s.Modes, mode) && topicOK(*s, now) && !otherInSeries(b.GameName, s.Title) {
					it.Rows = append(it.Rows, IntelRow{Story: s, Index: base + k, Established: true, Score: rowScore(*s, rank, primary, opens, now) - 0.2})
				}
			}
			base += len(b.Library[sec])
		}
		// Published builds and statistics answer build/loadout/meta topics.
		if t.Kind == "loadout" || t.Kind == "build" || t.Kind == "meta" || t.Kind == "deck" {
			for k := range mb.Picks {
				pk := &mb.Picks[k]
				if pk.Evidence == EvStatistical && t.Kind != "meta" {
					continue
				}
				// Meta Changes leads with what the patch buffed and nerfed;
				// creators' picks are Best Loadouts (founder, 2026-12-13:
				// "show buff / nerf first like in wow").
				if t.Kind == "meta" && pk.Evidence == EvCreator {
					continue
				}
				// The mode chips filter picks too (founder: "the loadout
				// tabs … All, warzone, multiplayer").
				if mode != "" && pk.Context != "" && !modeOK(p.ModeOf(pk.Context), mode) {
					continue
				}
				it.Rows = append(it.Rows, IntelRow{Pick: pk, Index: k, Score: 0.9})
			}
		}
		if len(it.Rows) == 0 {
			continue
		}
		sort.SliceStable(it.Rows, func(i, j int) bool {
			// Patch topics: what's live and changed before what's coming
			// (a future zone announcement led "Patch Notes & Hotfixes").
			if t.Kind == "patch" {
				a, c := it.Rows[i], it.Rows[j]
				if a.Story != nil && c.Story != nil {
					if ia, ic := Importance(*a.Story), Importance(*c.Story); ia != ic {
						return ia > ic
					}
				}
			}
			return it.Rows[i].Score > it.Rows[j].Score
		})
		// A run of numbered posts ("Patch Notes 13.11", "13.10", "13.09")
		// shows its newest only.
		seenSk := map[string]bool{}
		for i := range skip {
			if st, ok := b.StoryAt(i); ok {
				seenSk[skeleton(st.Title)] = true // already above (catch-up)
			}
		}
		if b.LatestPatch != nil {
			seenSk[skeleton(b.LatestPatch.Title)] = true
		}
		keptRows := it.Rows[:0]
		for _, r := range it.Rows {
			if r.Story != nil && !r.Established && len(changeKeys(r.Story.Facts, nameWords(b.GameName))) == 0 {
				k := skeleton(r.Story.Title)
				if seenSk[k] {
					continue
				}
				seenSk[k] = true
			}
			keptRows = append(keptRows, r)
		}
		it.Rows = keptRows
		if len(it.Rows) == 0 {
			continue // every row was said above: no empty heading (PoE 2 "Crafting", 2026-12-14)
		}
		out = append(out, it)
	}
	// New patch notes lead as soon as they're found (founder brief §4, §13):
	// a patch topic with something new moves to the front.
	for i, t := range out {
		if t.Topic.Kind != "patch" || i == 0 {
			continue
		}
		fresh := false
		for _, r := range t.Rows {
			if r.Story != nil && !r.Established && !r.Story.Earlier && !r.Story.Older {
				fresh = true
			}
		}
		if fresh {
			out = append([]IntelTopic{t}, append(out[:i:i], out[i+1:]...)...)
		}
		break
	}
	// One story, one topic: a pick shows in its first topic only.
	seenPick := map[*Pick]bool{}
	for i := range out {
		kept := out[i].Rows[:0]
		for _, r := range out[i].Rows {
			if r.Pick != nil {
				if seenPick[r.Pick] {
					continue
				}
				seenPick[r.Pick] = true
			}
			kept = append(kept, r)
		}
		out[i].Rows = kept
	}
	// A topic left with nothing (its only pick shows in an earlier topic)
	// isn't shown: no heading over nothing (PoE 2 "Crafting", 2026-12-14).
	nonEmpty := out[:0]
	for _, t := range out {
		if len(t.Rows) > 0 {
			nonEmpty = append(nonEmpty, t)
		}
	}
	return nonEmpty
}

func modeOK(modes []string, mode string) bool {
	if mode == "" || len(modes) == 0 {
		return true // about every mode, or no filter
	}
	for _, m := range modes {
		if strings.EqualFold(m, mode) {
			return true
		}
	}
	return false
}

// IntelNotifies: a new story whose topic the profile marks
// notification-worthy (the player's notification settings still decide).
func (b Briefing) IntelNotifies(s Story) bool {
	return b.Intel != nil && s.Topic != "" && !s.Earlier && !s.Older && b.Intel.Notifies(s.Topic)
}

// IntelClaims: the story answers one of the game's primary categories that
// isn't itself a change (a build, a farming spot, a raid guide), so the
// game's intelligence module shows it and the catch-up keeps to what
// changed: patches, events, meta shifts.
func (b Briefing) IntelClaims(s Story) bool {
	if b.Intel == nil || s.Topic == "" || s.Sponsored {
		return false
	}
	t, ok := b.Intel.Topic(s.Topic)
	if !ok {
		return false
	}
	if _, primary := b.Intel.IsPrimary(t.ID); !primary {
		return false
	}
	switch t.Kind {
	case "patch", "event", "meta", "esports", "economy":
		return false
	}
	return true
}

// topicOK: a story may be a row of the game's topic module ("For
// Overwatch 2: Heroes"): catchOK, and not a trailer, video, store post or
// platform news (v0.92 QA: OW2's Hudson trailer under Heroes).
func topicOK(s Story, now time.Time) bool {
	switch intel.TypeOf(s.Item) {
	case intel.TypeTrailer, intel.TypeVideo, intel.TypeStore, intel.TypePlatform:
		return false
	}
	return catchOK(s, now)
}
