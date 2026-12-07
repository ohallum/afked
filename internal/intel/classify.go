package intel

import (
	"regexp"
	"strings"

	"afked/internal/sources"
)

var (
	reViral    = regexp.MustCompile(`(?i)\b(funny|meme|memes|humou?r|lol|lmao|clip|clips|highlight reel|fail|fails|wtf|insane|cursed|shitpost|when you|when the|pov|me when|bro|this guy|viral|moment|hits different|clutch|ace|outplay(ed)?|1v[2-5]|unreal|rip|nobody|average)\b`)
	reMeta     = regexp.MustCompile(`(?i)\b(meta|tier ?list|tier|best (loadouts?|builds?|class(es)?|weapons?|guns?|decks?|comps?|agents?|heroes?|champions?|legends?|specs?)|loadouts?|builds?|strongest|overpowered|\bop\b|top picks?|comp(osition)?s?|spec rankings?|dps rankings?|win ?rates?|pick ?rates?|counter(s|ing)?|nerf(s|ed)?|buff(s|ed)?)\b`)
	reGuide    = regexp.MustCompile(`(?i)\b(guide|how to|how-to|tips?|tricks?|secret|hidden|easter egg|farm(ing)?|fastest way|location(s)?|where to (find|get)|walkthrough|explained|beginner|unlock(ing)?|discover(ed|y)|found|psa|cheat ?sheet|rotation|talents?)\b`)
	reEvent    = regexp.MustCompile(`(?i)\b(event|events|rewards?|free|drops?|twitch drops|giveaway|limited[- ]time|double xp|2xp|bonus|login reward|battle pass|season pass|holiday|celebration|tournament|ends? (on|soon|in)|available until|live now|weekend)\b`)
	reDev      = regexp.MustCompile(`(?i)\b(roadmap|announc(e|es|ed|ement)|reveal(s|ed)?|coming (soon|in)|preview|upcoming|dev(eloper)? (update|blog|response|diary|q&a|notes)|developers?|interview|ama|teaser|trailer|next season|expansion|launch date|release date|blue post|director)\b`)
	reDevFlair = regexp.MustCompile(`(?i)(blizzard|riot|bungie|valve|developer|dev response|official|activision|epic|ubisoft|ea |respawn|staff|moderator post|news)`)
	reFlairGd  = regexp.MustCompile(`(?i)(guide|tip|psa|discovery|tutorial|resource|info)`)
	reFlairFun = regexp.MustCompile(`(?i)(humou?r|meme|funny|clip|fluff|video|highlight|art|media|shitpost)`)
	reFlairMt  = regexp.MustCompile(`(?i)(meta|build|loadout|theorycraft|competitive|strategy)`)
	reFlairDsc = regexp.MustCompile(`(?i)(discussion|feedback|question|complaint|rant|opinion|suggestion|news)`)
)

// Classify assigns an item to one player-facing section. Order matters:
// a patch that mentions an event is still an update; a meme about a nerf
// is still a meme.
func Classify(it sources.Item) Section {
	t := it.Title + " " + it.Flair
	role := roleOf(it)
	if it.Kind == "video" {
		if role == "official" || role == "dev" {
			return Dev // trailers and dev videos from the studio
		}
		return Media // creator videos: ranked by views in the Media tab
	}
	switch {
	case isPatchy(it):
		return Updates
	case it.DevPost || (role == "community" && it.Flair != "" && reDevFlair.MatchString(it.Flair) && !reFlairDsc.MatchString(it.Flair)):
		return Dev
	case role == "community" && it.Flair != "":
		switch {
		case reFlairFun.MatchString(it.Flair):
			return Viral
		case reFlairGd.MatchString(it.Flair):
			return Guides
		case reFlairMt.MatchString(it.Flair):
			return Meta
		}
	}
	switch {
	case role == "community" && it.Media && !reMeta.MatchString(t) && !reGuide.MatchString(t):
		return Viral // a clip or image post with no build/guide angle
	case role == "creator" && reViral.MatchString(t):
		return Viral
	case role == "community" && reViral.MatchString(t) && !reMeta.MatchString(t):
		return Viral
	case it.Category == sources.CatMeta || role == "meta" && !reGuide.MatchString(t) || reMeta.MatchString(t):
		return Meta
	case it.Category == sources.CatEvent || it.Category == sources.CatSale || reEvent.MatchString(t):
		return Events // "how to claim free drops" is an opportunity first
	case it.Category == sources.CatGuide || role == "guide" || reGuide.MatchString(t):
		return Guides
	case it.Category == sources.CatUpdate || reDev.MatchString(t) || role == "official" || role == "dev":
		return Dev
	case role == "community":
		return Community
	case role == "creator":
		if it.Engagement > 0 || reViral.MatchString(t) {
			return Viral
		}
		return Community
	}
	// Press with no player angle: it is only a headline. Keep it as a
	// community talking point when the community is discussing it too
	// (clustering merges it); otherwise it goes to Developer Watch if it is
	// about the studio, else Community Buzz.
	if strings.Contains(strings.ToLower(t), "studio") || strings.Contains(strings.ToLower(t), "director") {
		return Dev
	}
	return Community
}

// IsMetaTitle / IsGuideTitle: a title about builds, loadouts and tiers, or
// a how-to (used to surface creator videos in the Meta and Guides tabs).
func IsMetaTitle(t string) bool  { return reMeta.MatchString(t) }
func IsGuideTitle(t string) bool { return reGuide.MatchString(t) && !reMeta.MatchString(t) }
