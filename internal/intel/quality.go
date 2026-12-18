package intel

import (
	"regexp"
	"strings"
)

// The founder: "they don't want junk, they want true updates, info, guides".
// A story must earn its place: a concrete change, a deadline, a guide, a
// meta call, a developer statement, or real community traction. Headlines
// with no player angle, shopping, reviews, listicles and low-traction
// questions are dropped before ranking.
var (
	reJunk      = regexp.MustCompile(`(?i)\b(deals?|discount(ed)?|\d+% off|cheapest|lowest price|price drop|black friday|cyber monday|prime day|(best|top) (gaming )?(chairs?|mice|mouse|keyboards?|headsets?|monitors?|laptops?|pcs?|controllers?|tvs?|ssds?|gpus?|graphics cards?)|reviews?|reviewed|hands-on|impressions|podcast|quiz|wordle|connections hint|crossword|everything we know|you won't believe|games like|best games|ranked from|ranking every|every .* ranked|movie|tv (show|series)|netflix|amazon prime video|merch|lego|funko|cosplay|actor|casting|box office|stock|earnings|layoffs?|lawsuit|sues|ceo|acquisition|subscribers?)\b`)
	reQuestion  = regexp.MustCompile(`(?i)^(anyone|does|do|is|are|should|can|could|how do|how can|why|what('s| is) (the|a) best way|help|need help|question|eli5|which)\b|\?\s*$`)
	reLowFlair  = regexp.MustCompile(`(?i)^(question|questions|help|support|tech support|lfg|looking for (group|team)|recruitment|recruiting|trade|trading|selling|fan ?art|art|cosplay|rant|complaint|suggestion|bug|bug report|technical)$`)
	reGameAngle = regexp.MustCompile(`(?i)\b(patch|update|hotfix|season|event|reward|free|drop|nerf|buff|meta|tier|build|loadout|guide|how to|secret|hidden|map|mode|ranked|class|weapon|hero|champion|agent|operator|character|boss|raid|dungeon|quest|unlock|code|codes|redeem|roadmap|leak|expansion|dlc|bug|exploit|ban|server|maintenance|downtime|crossplay|release date|start time|countdown|glitch|patched|camo|loadout|xp|farm|farming|grind|grinding|gold|money|leveling|levelling|spots?|routes?|locations?|combos?|decks?|deck codes?|tunes?|setups?|lineups?|strats?|mods?|modpack|blueprints?|base designs?|seeds?|rotation|talents?|runes?|perks?|stratagems?|tips)\b`)
)

// usefulness returns false for stories a player wouldn't want to spend
// their limited time on.
func useful(st Story) bool {
	lead := st.Lead
	t := lead.Title
	role := roleOf(lead)
	official := st.Confidence == Official
	if official {
		return true // the developer said it: always worth a line
	}
	// Shopping, reviews, business news, listicles, entertainment spin-offs.
	if reJunk.MatchString(t) && !(st.Section == Events && strings.Contains(strings.ToLower(t), "free")) {
		return false
	}
	switch role {
	case "community":
		eng := 0
		for _, m := range st.Members {
			if m.Engagement > eng {
				eng = m.Engagement
			}
		}
		known := eng > 0 // RSS fallback has no scores
		if reLowFlair.MatchString(strings.TrimSpace(lead.Flair)) && eng < 1500 {
			return false
		}
		if reQuestion.MatchString(t) && known && eng < 400 && len(st.Facts) == 0 {
			return false
		}
		if st.Section == Viral && known && eng < 300 {
			return false
		}
		if known && eng < 25 && len(st.Members) == 1 {
			return false
		}
	case "creator":
		if lead.Views > 0 && lead.Views < 1000 {
			return false // not yet watched by anyone
		}
	case "press", "site":
		// A press headline must carry a player angle or a concrete fact.
		if len(st.Facts) == 0 && !reGameAngle.MatchString(t) && !reLiveChange.MatchString(t) && len(st.Sources) < 2 && !IsEsportsResult(t) {
			return false
		}
		// "Trending on Reddit" from press alone is just a headline; a
		// tournament result is news (content audit 2026-12-14 §8, CS2:
		// "FURIA won PGL Major Singapore, 3–1 over NAVI" was dropped).
		if st.Section == Community && len(st.Sources) < 2 && !IsEsportsResult(t) {
			return false
		}
	}
	return true
}

// IsJunkTitle: shopping, reviews, business news, listicles (see reJunk).
func IsJunkTitle(t string) bool { return reJunk.MatchString(t) }

// reEsportsResult: a tournament's outcome ("FURIA crowned PGL Major
// Singapore champions with 3-1 victory over NAVI", "molodoy claims MVP").
var reEsportsResult = regexp.MustCompile(`(?i)\b(crowned|champions?\b|wins?|won|lifts?|claims? (the )?(title|trophy|mvp)|mvp|victory over|defeats?|beats?|grand final (result|recap)|takes? (the )?(title|trophy))\b.{0,60}\b(major|finals?|championship|masters|worlds|league|cup|open|invitational|series|mvp|title|trophy|over)\b|\b\d[-–]\d\b.{0,30}\b(final|victory|win)`)

// IsEsportsResult: a headline that reports how a tournament ended.
func IsEsportsResult(t string) bool { return reEsportsResult.MatchString(t) }

// JunkHeadline: a headline the junk filter drops whatever its sources
// (shopping, reviews, business news, entertainment spin-offs).
func JunkHeadline(t string) bool { return reJunk.MatchString(t) }
