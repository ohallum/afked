package intel

import (
	"regexp"
	"strings"

	"afked/internal/sources"
)

var (
	reViral      = regexp.MustCompile(`(?i)\b(funny|meme|memes|humou?r|lol|lmao|clip|clips|highlight reel|fail|fails|wtf|insane|cursed|shitpost|when you|when the|pov|me when|bro|this guy|viral|moment|hits different|clutch|ace|outplay(ed)?|1v[2-5]|unreal|rip|nobody|average)\b`)
	reMeta       = regexp.MustCompile(`(?i)\b(meta|tier ?list|tier|best (loadouts?|builds?|class(es)?|weapons?|guns?|decks?|comps?|agents?|heroes?|champions?|legends?|specs?|smgs?|ars?|snipers?|rifles?|attachments?)|loadouts?|builds?|strongest|overpowered|\bop\b|top picks?|comp(osition)?s?|spec rankings?|dps rankings?|win ?rates?|pick ?rates?|counter(s|ing)?|nerf(s|ed)?|buff(s|ed)?|attachments?|class setup|ttk)\b`)
	reGuide      = regexp.MustCompile(`(?i)\b(guide|how to|how-to|tips?|tricks?|how to farm|farm(ing)? (guide|route|spots?|method|locations?)|(xp|gold|currency|exp|rep|reputation) farm(ing)?|fastest way|fast(est)? (xp|leveling|level up|gold|currency)|level(ing)? (up|guide|fast)|(fast|easy|best) xp|xp (guide|fast)|(gold|currency) (guide|making)|walkthrough|explained|beginner|returning player|unlock(ing)?|settings|best settings|fps boost|cheat ?sheet|rotation|talents?|route|crafting|progression|mods?|modding|mod ?list|modpack|load order|widescreen|ultrawide|unofficial patch|compatibility|seeds?)\b`)
	reDiscover   = regexp.MustCompile(`(?i)\b(secret|secrets|hidden|easter egg|found|discovered|discovery|rare|nobody knows|did you know|til|psa|unknown|mystery|new trick|overlooked|underrated|interaction|combo|shortcut|glitch spot)\b`)
	reEvent      = regexp.MustCompile(`(?i)\b(event|events|rewards?|free|twitch drops|drops (campaign|event|are live|now live)|giveaway|limited[- ]time|double xp|2xp|bonus|login reward|battle pass|holiday|celebration|tournament|ends? (on|soon|in)|available until|live now|weekend|claim|redeem|codes?|promo)\b`)
	reArrivedNew = regexp.MustCompile(`(?i)\bnew (map|maps|hero|character|champion|agent|weapon|mode|season)\b`)
	reComingWord = regexp.MustCompile(`(?i)\b(roadmap|coming|soon|upcoming|next|reveal(s|ed)?|release date|teaser|trailer|preview|announc(e|es|ed|ement)|leak(s|ed)?|datamine(d)?)\b`)
	reComing     = regexp.MustCompile(`(?i)\b(roadmap|coming (soon|in|next)|upcoming|next season|season \d+ (reveal|trailer|roadmap)|reveal(s|ed)?|release date|launch(es)? (on|date)|teaser|trailer|preview|announc(e|es|ed|ement)|expansion|new (map|maps|hero|character|champion|agent|weapon|mode|season)|leak(s|ed)?|datamine(d)?)\b`)
	reDevTalk    = regexp.MustCompile(`(?i)\b(dev(eloper)? (update|blog|response|diary|q&a|notes|comments?)|developers?|interview|ama|blue post|director|designer|community manager|statement|responds?|addressed|acknowledg(e|ed|es))\b`)
	reHealth     = regexp.MustCompile(`(?i)\b(servers? (down|issues?|outage)|outage|down for|downtime|maintenance|crash(es|ing)?|known issues?|game[- ]breaking|bug|bugs|exploit|disconnect(s|ing)?|error code|stutter(ing)?|fps drops?|packet loss|lag|queue times?|login issues?|hotfix)\b`)
	reDevFlair   = regexp.MustCompile(`(?i)(blizzard|riot|bungie|valve|developer|dev response|official|activision|epic|ubisoft|ea |respawn|staff|news)`)
	reFlairGd    = regexp.MustCompile(`(?i)(guide|tip|tutorial|resource|info)`)
	reFlairDsc   = regexp.MustCompile(`(?i)(psa|discovery|discoveries|easter egg|secret|lore)`)
	reFlairFun   = regexp.MustCompile(`(?i)(humou?r|meme|funny|clip|fluff|video|highlight|art|media|shitpost|gameplay)`)
	reFlairMt    = regexp.MustCompile(`(?i)(meta|build|loadout|theorycraft|competitive|strategy)`)
	reFlairBug   = regexp.MustCompile(`(?i)(bug|issue|technical|server|outage)`)
	reFlairTalk  = regexp.MustCompile(`(?i)(discussion|feedback|question|complaint|rant|opinion|suggestion|news|leak|speculation)`)
)

// Game names that contain a meta word ("Counter-Strike" has "counter",
// "Builders"…). They say which game, not that a story is about the meta
// (audit 2026-12-14 P1-4: a foot-operated mouse story sat in CS2's Meta
// because its headline ended "in Counter-Strike").
var reMetaNames = regexp.MustCompile(`(?i)\bcounter[- ]?strike\b|\bdragon quest builders\b|\bpc building simulator\b|\bthe builders?\b`)

// isMeta: the headline is about builds, tiers, picks or counters.
func isMeta(t string) bool { return reMeta.MatchString(reMetaNames.ReplaceAllString(t, " ")) }

// reHardware: peripherals and PC parts are hardware news, not the game's
// meta, unless the headline is about settings (audit 2026-12-14 P1-4).
var reHardware = regexp.MustCompile(`(?i)\b(mouse|mice|keyboard|headset|monitor|gpu|graphics card|controller|3d[- ]printed|gaming chair|cpu|ssd)\b`)

var reNotAnOffer = regexp.MustCompile(`(?i)\b(pulled|misleading|scam(med)?|backlash|refund(s|ed)?|lawsuit|sued|banned|fake)\b`)

// Classify assigns an item to one section. A patch that mentions an event
// is still a change; a meme about a nerf is still culture.
func Classify(it sources.Item) Section {
	sec := classify(it)
	if sec == Events && TypeOf(it) == TypeEsports && !reJoinable.MatchString(it.Title) {
		return Viral // esports isn't an event to join (v0.92 QA: Fortnite esports drama under Events)
	}
	return sec
}

func classify(it sources.Item) Section {
	t := it.Title + " " + it.Flair
	role := roleOf(it)
	if it.Kind == "video" {
		if role == "official" || role == "dev" {
			if reComing.MatchString(t) {
				return ComingSoon // trailers, reveals
			}
			return Dev
		}
		return Media // creator videos (Worth Watching); Meta/Get Ahead tabs also list matching ones
	}
	if it.Category == sources.CatMaintenance {
		return Health
	}
	if reTestRealm.MatchString(t) {
		return ComingSoon // PTR / beta changes are upcoming, not live
	}
	if it.Category == sources.CatPatch {
		return Updates
	}
	if it.DevPost {
		return Dev
	}
	if role == "community" && it.Flair != "" {
		f := it.Flair
		switch {
		case reDevFlair.MatchString(f) && !reFlairTalk.MatchString(f):
			return Dev
		case reFlairFun.MatchString(f):
			return Viral
		case reFlairDsc.MatchString(f):
			return Discoveries
		case reFlairGd.MatchString(f):
			return Guides
		case reFlairMt.MatchString(f):
			return Meta
		case reFlairBug.MatchString(f) && it.Engagement >= 1000:
			return Health // a widely felt issue
		}
	}
	if role == "community" && it.Media && !isMeta(t) && !reGuide.MatchString(t) && !reDiscover.MatchString(t) {
		return Viral // a clip or image post with no build/guide angle
	}
	if role == "community" && reViral.MatchString(t) && !isMeta(t) && !reDiscover.MatchString(t) {
		return Viral
	}
	// Esports news (interviews, rosters, results, tournament announcements)
	// is not something a player claims or joins (founder, 2026-12-10, CS2:
	// HLTV interviews were "Claim" in Your Next Move).
	if IsEsportsNews(it) && !reFreeWord.MatchString(t) {
		return Community
	}
	// Something that's gone is a change, never an opportunity (founder,
	// 2026-12-11: "Purple Campfire Toy Removed from Players - WoW: Forever
	// Launch Celebration Over" sat in Don't Miss Out and Your Next Move).
	if IsOver(t) && role != "community" && role != "creator" {
		return Updates
	}
	// News about an offer that was pulled or called misleading is news, not
	// something to claim (tester P1, 2026-12-13, Fortnite: "Claim" on a
	// creator code Epic pulled).
	if reNotAnOffer.MatchString(t) && role != "official" {
		return Community
	}
	switch {
	case reHealth.MatchString(t) && (role == "official" || role == "dev" || it.Engagement >= 1000 || role == "site"):
		return Health
	case it.Category == sources.CatEvent || it.Category == sources.CatSale || reEvent.MatchString(t):
		return Events // "how to claim free drops" is an opportunity first
	case reDiscover.MatchString(t):
		return Discoveries
	case reAccountRecap.MatchString(t):
		return Viral // a platform recap is about the player's account, not the meta (B38: "Battle.net 30-year recap" in OW2/WoW Meta)
	case it.Category == sources.CatMeta || (isMeta(t) && !reHardware.MatchString(t)):
		return Meta
	case it.Category == sources.CatGuide || role == "guide" || (reGuide.MatchString(t) && reGuideIntent.MatchString(t)):
		return Guides
	case reLiveChange.MatchString(t) && role != "community" && role != "creator" && !reComing.MatchString(t):
		// A gameplay change described in plain words ("Adjustments to WoW:
		// Forever Consumables Now Live - Duration Increases and Reductions
		// to Herb Costs") is a change, not a community chat: founder,
		// 2026-12-11 (it fell through to Community and was dropped).
		return Updates
	case reArrivedNew.MatchString(t) && !reComingWord.MatchString(t) && (it.Category == sources.CatUpdate || it.Category == sources.CatPatch) && (role == "official" || role == "dev"):
		// The developer's own "NEW HERO: Bex & Bogg" update is the
		// release, not a preview (founder, 2026-12-14: Dota 2).
		return Updates
	case reComing.MatchString(t):
		return ComingSoon
	case reDevTalk.MatchString(t) || role == "official" || role == "dev" || it.Category == sources.CatUpdate:
		return Dev
	case role == "community" || role == "creator":
		return Community
	}
	if strings.Contains(strings.ToLower(t), "studio") {
		return Dev
	}
	if reStory.MatchString(t) {
		return Viral // a story about players: gaming culture (§17)
	}
	return Community
}

// IsMetaTitle / IsGuideTitle: a title about builds, loadouts and tiers, or
// a how-to (used to surface creator videos in the Meta and Get Ahead tabs).
func IsMetaTitle(t string) bool { return isMeta(t) }
func IsGuideTitle(t string) bool {
	return reGuideIntent.MatchString(t) && !isMeta(t)
}

// reGuideIntent: a title must say it teaches something to be shown as a
// guide (founder, 2026-12-10: "CS2 2026 - Year of the Bot Farm" was listed
// as a guide video because of "farm").
var reGuideIntent = regexp.MustCompile(`(?i)\b(guides?|how to|how-to|tutorial|fastest way|fast(est)? (xp|level(ing)?|level up|gold|currency)|level(ing)? (guide|fast)|tips|tricks|explained|walkthrough|for beginners|beginners?'?s?|settings|fps boost|cheat ?sheet|crosshair|config|binds|line ?ups?|smokes?|nades|spray (control|pattern)|aim (training|routine)|rotations?|routes?|farming (guide|route|spots?)|how to farm|mod ?list|load order|step[- ]by[- ]step|everything you need to know|complete guide|master(ing|y)?|learn|improve|get better|unlock(ing)? (fast|guide)|crafting guide|progression guide|returning player|seeds?)\b`)

// IsTestRealm: PTR/beta/datamined content (not live yet).
func IsTestRealm(t string) bool { return reTestRealm.MatchString(t) }

var reTestRealm = regexp.MustCompile(`(?i)\b(ptr|public test( realm| server)?|beta|test server|datamin(e|ed|ing)|alpha)\b`)

// reStory: press stories about players and the community (culture, not
// business): records, community feats, streamers, viral moments.
var reStory = regexp.MustCompile(`(?i)\b(players?|community|fans?|streamers?|youtuber|record|world first|unlocked .* for everyone|viral|banned|ban wave|cheaters?|speedrun(ner)?|pro player|grind|hunt)\b`)

// reOptimize: settings, performance and hardware topics (Optimize, Phase 2 §3–§6).
var reOptimize = regexp.MustCompile(`(?i)\b(best settings|settings guide|graphics settings|pc settings|controller settings|audio settings|settings|fps|frame ?rate|performance|graphics|sensitivity|dead ?zones?|keybinds?|fov|field of view|input (lag|delay|latency)|latency|stutter(s|ing)?|drivers?|dlss|fsr|xess|ray tracing|optimi[sz](e|es|ed|ation)|benchmarks?|crash(es|ing)?|frame drops?|vram|hud)\b`)

// IsOptimizeTitle: the item is about settings, performance or hardware.
func IsOptimizeTitle(t string) bool { return reOptimize.MatchString(t) }

// Offer kinds (founder, 2026-12-10: "is purple campfire really an
// event?"). A free cosmetic or drop isn't an event, and a store item is
// neither.
var (
	reEventWord = regexp.MustCompile(`(?i)\b(events?|tournaments?|festival|double xp|2xp|limited[- ]time (mode|event)|celebration|anniversary|competition|cup|championship|finals|race|raid week|community (goal|challenge)|challenges?|weekend)\b`)
	reShopWord  = regexp.MustCompile(`(?i)\b(item shop|in the shop|store|shop|sale|\d+% off|discount|price|purchase|buy|bundle|starter pack|\$\d)`)
	reFreeWord  = regexp.MustCompile(`(?i)\b(free|twitch drops|drops (campaign|event|are live|now live)|prime gaming|claim|redeem|codes?|giveaway|login reward|unlock)\b`)
)

// OfferKind says what a Don't Miss Out item really is: "event" (a
// time-limited activity), "reward" (a free item, drop or code), or "shop"
// (something to buy). Unknown defaults to "event" only when the title says
// so; otherwise "reward".
func OfferKind(title string) string {
	switch {
	case reEventWord.MatchString(title):
		return "event"
	case reShopWord.MatchString(title) && !reFreeWord.MatchString(title):
		return "shop"
	}
	return "reward"
}

var (
	reEsports = regexp.MustCompile(`(?i)\b(esports?|playoffs?|qualifiers?|grand finals?|semi-?finals?|quarter-?finals?|group stage|roster|benched|parts ways|transfer window|in-?game leader|igl|pro team|vct|iem|esl pro|pgl|lck|lec|lpl|player of the (month|year)|top 20 players)\b`)
	// `NertZ: "I think it's just easier…"`, `sycrone on MOUZ's season: "…"`
	reQuoteHeadline = regexp.MustCompile(`^[\p{L}\p{N} .'’-]{2,40}(:| on [^:"]{2,40}:)\s*["“]`)
	esportsHosts    = []string{"hltv.org", "liquipedia.net", "vlr.gg", "dotabuff.com/esports", "esports.gg", "lolesports.com", "dexerto.com/esports"}
)

// IsEsportsNews: a story about pro play, from an esports outlet or with
// esports vocabulary or an interview-quote headline.
func IsEsportsNews(it sources.Item) bool {
	u := strings.ToLower(it.URL)
	for _, h := range esportsHosts {
		if strings.Contains(u, h) {
			return true
		}
	}
	return reQuoteHeadline.MatchString(it.Title) || (reEsports.MatchString(it.Title) && !reGuide.MatchString(it.Title))
}

// IsClaimable: the text offers something to claim, redeem or earn (free
// items, drops, codes, rewards, double XP), not just news about an event.
func IsClaimable(text string) bool {
	return reFreeWord.MatchString(text) || reClaimish.MatchString(text)
}

var reClaimish = regexp.MustCompile(`(?i)\b(rewards?|double xp|2xp|bonus xp|login bonus|giveaway|log in to|limited[- ]time (mode|event|reward)s?)\b`)

// reMetaVideo: a video is a "meta build" video only when its title is
// about builds, tier lists or set-ups. Founder (2026-12-11, WoW Forever):
// "WoW Forever Raids NERFED" and "Becoming Strongest Warrior EU" sat under
// "Top meta builds" because "nerfed" and "strongest" counted.
var reMetaVideo = regexp.MustCompile(`(?i)\b(tier ?lists?|[sa]-tier|best (loadouts?|builds?|class(es)?|specs?|weapons?|guns?|decks?|comps?|agents?|heroes?|champions?|legends?|talents?|gear|setup|settings)|builds?|loadouts?|bis|best in slot|spec rankings?|dps rankings?|talents?|rotations?|meta (build|spec|report|comp|loadout|deck)s?|(is|the) (new )?meta|top \d+ (builds?|loadouts?|specs?|classes|weapons|guns)|set bonus(es)?|tier sets?)\b`)

// IsMetaVideo: the title is about builds, tier lists or set-ups.
func IsMetaVideo(t string) bool { return reMetaVideo.MatchString(t) }

var reRanking = regexp.MustCompile(`(?i)\b(tier ?lists?|[sabcd]-tier|rankings?|ranked|ranking every|best (to|and) worst|top \d+|power rankings?|meta report)\b`)

// IsRankingVideo: a tier list or ranking (leads Meta's videos).
func IsRankingVideo(t string) bool { return reRanking.MatchString(t) }

// reLiveChange: a headline describing a change to the game in plain words.
var reLiveChange = regexp.MustCompile(`(?i)\b(now live|live now|went live|goes live|adjust(ment|ments|ed|s)|reduc(e|ed|es|tion|tions)|increas(e|ed|es)|lower(ed|s)?|raised|cheaper|costs? (cut|reduced|lowered|changes?)|duration|cooldowns?|tuning|rebalanc(e|ed|es|ing)|changes? to|rework(s|ed)?|hotfix(es)?)\b`)

// reOver: a headline saying something has ended or is gone.
var reOver = regexp.MustCompile(`(?i)(\b(removed from|(has been|have been|was|were|got|gets|being) removed|is over|now over|are over|has ended|have ended|ended|no longer (available|obtainable|works?|active)|expired|discontinued|retired|taken out|gone for good|last chance (was|has passed))\b|\bover\s*[!.]?\s*$)`)

// IsOver: the headline says the thing (event, item, offer) has ended or
// was removed, so it can't be joined or claimed any more.
func IsOver(title string) bool { return reOver.MatchString(title) }

var reAccountRecap = regexp.MustCompile(`(?i)\b(year[- ]in[- ]review|wrapped|\d+[- ]year recap|your (year|recap|stats)|battle\.net recap|recap of your)\b`)

// reJoinable: a tournament players can enter is an event to join.
var reJoinable = regexp.MustCompile(`(?i)\b(community|open|sign[- ]?ups?|join|register|enter|cup for (players|everyone)|in-game tournament)\b`)
