package intel

import (
	"regexp"
	"strings"
)

// Claim says what kind of statement a story is (directive §8, §34):
// a fact from the developer or several outlets, a community opinion, an
// individual recommendation, speculation, or a disputed claim.
type Claim string

const (
	ClaimFact           Claim = "FACT"           // official, or confirmed by 2+ independent publishers
	ClaimReport         Claim = "REPORTED"       // one outlet's report
	ClaimOpinion        Claim = "OPINION"        // community discussion/opinion
	ClaimRecommendation Claim = "RECOMMENDATION" // one creator's or player's recommendation
	ClaimSpeculation    Claim = "SPECULATION"    // leaks, rumours, dataminers
	ClaimDisputed       Claim = "DISPUTED"       // contested in the discussion
)

var (
	reSpec    = regexp.MustCompile(`(?i)\b(leak(s|ed)?|rumou?r(s|ed)?|reportedly|allegedly|insiders?|datamine(d|rs?)?|speculat\w*|could be|might be|possibly|hint(s|ed)? at|teases?)\b`)
	reDispute = regexp.MustCompile(`(?i)\b(is (this|it) (true|real)|debunk(ed)?|myth|fake|misinformation|not true|actually (isn't|is not|doesn't)|misleading|false)\b`)
	reRecom   = regexp.MustCompile(`(?i)\b(best|should|must|recommend(ed)?|use this|try this|tier list|top \d+|you need|strongest|meta)\b`)
)

// IsSpeculation: a headline that reports a leak, rumour or datamine.
func IsSpeculation(title string) bool { return reSpec.MatchString(title) }

func claimOf(st Story) Claim {
	t := st.Lead.Title + " " + st.Lead.Flair
	for _, m := range st.Members {
		if reDispute.MatchString(m.Title) || strings.EqualFold(strings.TrimSpace(m.Flair), "misleading") {
			return ClaimDisputed
		}
	}
	if reSpec.MatchString(t) {
		return ClaimSpeculation // never upgraded, whoever reports it
	}
	switch st.Confidence {
	case Official, Confirmed:
		return ClaimFact
	}
	role := roleOf(st.Lead)
	if (role == "creator" || role == "community") && reRecom.MatchString(t) {
		return ClaimRecommendation
	}
	if role == "community" {
		return ClaimOpinion
	}
	return ClaimReport
}

// Label is the chip text shown on cards.
func (c Claim) Label() string {
	switch c {
	case ClaimFact:
		return "FACT"
	case ClaimOpinion:
		return "COMMUNITY OPINION"
	case ClaimRecommendation:
		return "RECOMMENDATION"
	case ClaimSpeculation:
		return "SPECULATION"
	case ClaimDisputed:
		return "DISPUTED"
	}
	return "REPORTED"
}

// Value reasons (directive §26): why an item earns its place. An item with
// no reason is not shown.
const (
	ValImprove  = "Helps you improve"
	ValTime     = "Saves you time"
	ValDiscover = "Something to discover"
	ValEarn     = "Something to claim"
	ValMiss     = "Don't miss this"
	ValFun      = "Worth a laugh"
	ValSearch   = "You'd have searched for this"
)

func valueOf(st Story) []string {
	var v []string
	switch st.Section {
	case Meta, Guides:
		v = append(v, ValImprove, ValTime)
	case Discoveries:
		v = append(v, ValDiscover)
	case Events:
		v = append(v, ValEarn, ValMiss)
	case Health:
		v = append(v, ValMiss)
	case Updates:
		if len(st.Facts) > 0 || st.Confidence == Official || reMeta.MatchString(st.Lead.Title) || len(st.Sources) >= 2 {
			v = append(v, ValSearch)
		}
	case Viral:
		v = append(v, ValFun) // memes, clips and stories about players
	case Media:
		if IsMetaTitle(st.Lead.Title) || IsGuideTitle(st.Lead.Title) {
			v = append(v, ValImprove)
		} else if reViral.MatchString(st.Lead.Title) {
			v = append(v, ValFun)
		} else if st.Lead.Views >= 50000 {
			v = append(v, ValSearch)
		}
	case Dev, ComingSoon:
		if st.Confidence >= Confirmed || st.Lead.DevPost || IsTestRealm(st.Lead.Title) || reMeta.MatchString(st.Lead.Title) {
			v = append(v, ValSearch)
		} else if reComing.MatchString(st.Lead.Title) {
			v = append(v, ValSearch)
		}
	case Community:
		eng := 0
		for _, m := range st.Members {
			eng += m.Engagement
		}
		if eng >= 500 || len(st.Sources) >= 2 || len(st.Facts) > 0 || IsEsportsResult(st.Lead.Title) {
			v = append(v, ValSearch) // a tournament result is news (content audit 2026-12-14 §8)
		}
	}
	return v
}
