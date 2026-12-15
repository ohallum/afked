package briefing

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"afked/internal/intel"
)

// Quality is the briefing quality benchmark (BACKLOG P1-1, founder
// directive 2026-12-14: "score using actual evidence"). Audit enforces
// the intelligence rules and blocks CI; Quality looks for the defects the
// founder's hand audits keep finding and turns them into a per-game score.
// It reports, it never blocks.
//
// Every check is named for the audit that found its kind of defect, so a
// finding can be traced to the player-visible problem it stands for.

// QualityFinding is one defect a player would see.
type QualityFinding struct {
	Check  string  // short name
	Where  string  // "catch-up row 1", "topic Best Builds"…
	Text   string  // what shows
	Weight float64 // points it costs
}

func (f QualityFinding) String() string {
	return fmt.Sprintf("[%s −%.0f] %s: %s", f.Check, f.Weight, f.Where, f.Text)
}

// QualityReport: a game's findings, coverage and score (0–100).
type QualityReport struct {
	Findings         []QualityFinding
	PrimaryTopics    int // the game's primary categories
	PrimaryPopulated int // of those, with at least one row today
	Score            float64
}

// Check weights: what a defect costs, by how much it misleads.
const (
	wLowLead    = 15 // the first thing a player reads is noise
	wPolarity   = 10 // a Buff chip holding a nerf: says the wrong thing
	wBareChange = 8  // a Buff/Nerf row with nothing but a headline
	wArtifact   = 4  // "()", " .", "[. ]", "Hunter:": looks broken
	wMisfiled   = 4  // a raid guide under Best Builds
	wUnsureHigh = 8  // a leak or disputed claim in the top two (Fortnite, audit v0.81.1)
	wEmptyWatch = 10 // Watch has nothing (12 games, audit v0.81.1)
	wStaleLead  = 15 // the lead predates the last session while newer news waits (PoE 2, 2026-12-14)
	wEmptyCatch = 25 // stories exist, Catch Up says nothing
	wCoverage   = 35 // all primary categories empty costs this much (65 games link out only)
)

var (
	// Low-value leads the founder flagged: promotions, store posts, social
	// clips, drama (v0.79–v0.81.1 audits).
	reLowLead = regexp.MustCompile(`(?i)\b(store update|item shop|% off|discount|bundle|pre-?order|tiktok|mommy|drama|meme|cosplay|giveaway|sweepstakes|merch)\b|\b(teams? up with|collab(oration)?|crossover)\b.{0,60}\b(trailer|teaser)\b`)
	// A freebie leads fairly when it's the news; not above real changes.
	reFreebie = regexp.MustCompile(`(?i)\b(free (car|vehicle|skin|gift)s?|(with|get|claim) (a|your) free)\b`)
	// Text that looks broken on screen.
	reSpaceBeforePunct = regexp.MustCompile(`\S \.(\s|$)|\S ,(\s|$)`)
	reEmptyBracket     = regexp.MustCompile(`\(\s*\)|\[\s*[.…]?\s*\]`)
	reTrailingColon    = regexp.MustCompile(`:\s*$`)
	reLinkFiller       = regexp.MustCompile(`(?i)\b(read the full (announcement|article|patch notes|post)( here)?|click here|full patch notes here)\b`)
)

// Quality runs every check over the page the player sees first: the
// 30-second catch-up and the game's topics.
func Quality(b Briefing, now time.Time) QualityReport {
	var r QualityReport
	add := func(check, where, text string, w float64) {
		r.Findings = append(r.Findings, QualityFinding{Check: check, Where: where, Text: text, Weight: w})
	}
	p := Compose(b, now)

	// Empty Catch Up while there is a gameplay change (TF2, audit v0.81.1).
	// With none, the card hides by design (R1, 2026-12-15).
	if len(p.CatchUp) == 0 && b.NewsCount() > 0 && b.HasGameplay(now) {
		add("empty catch-up", "catch-up", fmt.Sprintf("%d stories, no rows", b.NewsCount()), wEmptyCatch)
	}
	// Watch with nothing to watch: the same condition the tab uses.
	if len(b.TopVideos) == 0 && len(b.Creators) == 0 {
		add("empty watch", "watch", "no videos from AFKed's sources", wEmptyWatch)
	}
	for k, row := range p.CatchUp {
		where := fmt.Sprintf("catch-up row %d", k+1)
		st, ok := b.StoryAt(row.Index)
		// The lead (Minecraft TikTok, GTA free car, ARC store update,
		// Fortnite leak, WoW Classic drama: audit v0.81.1).
		if k == 0 && ok {
			switch {
			case reLowLead.MatchString(st.Title) || reLowLead.MatchString(row.Text):
				add("low-value lead", where, st.Title, wLowLead)
			case reFreebie.MatchString(st.Title) && strongerBelow(b, p):
				add("low-value lead", where, st.Title+" (a freebie above real changes)", wLowLead)
			case !b.AwayFrom.IsZero() && !st.Published.IsZero() && st.Published.Before(b.AwayFrom) && newerBelow(b, p):
				add("stale lead", where, st.Title+" (from before your last session)", wStaleLead)
			case Importance(st) == ImportanceAside:
				add("low-value lead", where, st.Title+" (an aside)", wLowLead)
			case st.Claim == intel.ClaimSpeculation && hasConfirmed(b, p):
				add("low-value lead", where, st.Title+" (a leak above confirmed news)", wLowLead)
			}
		}
		// Leaks and disputed claims sit below confirmed news.
		if k > 0 && k <= 1 && ok && (st.Claim == intel.ClaimSpeculation || st.Claim == intel.ClaimDisputed) && hasConfirmed(b, p) {
			add("unconfirmed near the top", where, st.Title, wUnsureHigh)
		}
		// Polarity (WoW Buff chip with ▼ Stormstrike: audit v0.81.1).
		lines := append([]string{row.Text}, row.Detail...)
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if (row.Label == "Buff" && strings.HasPrefix(l, "▼")) || (row.Label == "Nerf" && strings.HasPrefix(l, "▲")) {
				add("chip polarity", where, row.Label+" chip: "+l, wPolarity)
			}
		}
		// A change row with nothing but its headline (GamesRadar nerf row).
		if claimsChange(row.Label) && ok && normKey(row.Text) == normKey(st.Title) && !HasBody(row) {
			add("bare change row", where, row.Text, wBareChange)
		}
		for _, l := range lines {
			artifacts(add, where, l)
		}
	}

	// Topics: misfiled rows and coverage (Best Builds raid guide, 2026-12-14;
	// DISCOVER-COVERAGE).
	if b.Intel != nil {
		r.PrimaryTopics = len(b.Intel.Primary)
		ts := b.IntelTopics(nil, b.IntelPrefs.Mode, now)
		for _, t := range ts {
			if t.Primary && len(t.Rows) > 0 {
				r.PrimaryPopulated++
			}
			for k, row := range t.Rows {
				if k == ModuleRows || row.Story == nil {
					continue
				}
				title := row.Story.Title
				if b.Intel.OwnWords(t.Topic, title) {
					continue
				}
				for _, other := range b.Intel.Topics() {
					if other.ID != t.Topic.ID && b.Intel.OwnWords(other, title) {
						add("misfiled topic", "topic "+t.Topic.Label, title+" (names "+other.Label+")", wMisfiled)
						break
					}
				}
			}
			for k, row := range t.Rows {
				if k == ModuleRows || row.Story == nil {
					continue
				}
				for _, l := range append([]string{row.Story.Line()}, row.Story.Highlights...) {
					artifacts(add, "topic "+t.Topic.Label, l)
				}
			}
		}
	}

	r.Score = 100
	for _, f := range r.Findings {
		r.Score -= f.Weight
	}
	if r.PrimaryTopics > 0 {
		r.Score -= wCoverage * float64(r.PrimaryTopics-r.PrimaryPopulated) / float64(r.PrimaryTopics)
	}
	if r.Score < 0 {
		r.Score = 0
	}
	return r
}

// artifacts: text that looks broken ("ELDEN RING .", "Sample ()", "[. ]",
// "Hunter:", "Read the full announcement here").
func artifacts(add func(check, where, text string, w float64), where, l string) {
	l = strings.TrimSpace(l)
	switch {
	case l == "":
	case reEmptyBracket.MatchString(l):
		add("text artifact", where, l, wArtifact)
	case reSpaceBeforePunct.MatchString(l):
		add("text artifact", where, l, wArtifact)
	case reTrailingColon.MatchString(l) && len([]rune(l)) < 40:
		add("text artifact", where, l, wArtifact)
	case reLinkFiller.MatchString(l):
		add("text artifact", where, l, wArtifact)
	}
}

// strongerBelow: a later catch-up row is a change or new content.
func strongerBelow(b Briefing, p Plan) bool {
	for _, row := range p.CatchUp[1:] {
		if st, ok := b.StoryAt(row.Index); ok && Importance(st) >= ImportanceContent {
			return true
		}
	}
	return false
}

// hasConfirmed: the catch-up holds a confirmed or official story (a
// disputed claim isn't one).
func hasConfirmed(b Briefing, p Plan) bool {
	for _, row := range p.CatchUp {
		if st, ok := b.StoryAt(row.Index); ok && st.Claim != intel.ClaimSpeculation && st.Claim != intel.ClaimDisputed && st.Confidence >= intel.Confirmed {
			return true
		}
	}
	return false
}

// newerBelow: a later catch-up row is from the time away.
func newerBelow(b Briefing, p Plan) bool {
	for _, row := range p.CatchUp[1:] {
		if st, ok := b.StoryAt(row.Index); ok && !st.Published.IsZero() && !st.Published.Before(b.AwayFrom) {
			return true
		}
	}
	return false
}
