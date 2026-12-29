package intel

import (
	"regexp"
	"strings"

	"afked/internal/sources"
)

// ItemType is what a story is, for the rules that decide where it may go
// (LEARNED_RULES R1, v0.91 audit class 1, 2026-12-15). Only gameplay types
// (Balance, Content) may fill the 30-second card, Catch Up's first row or
// Your Next Move. Every other type keeps its own tab.
type ItemType string

const (
	TypeBalance  ItemType = "balance"  // patch notes, hotfixes, balance changes
	TypeContent  ItemType = "content"  // a new season, mode, map, hero, raid…
	TypeEvent    ItemType = "event"    // limited-time events, free weekends
	TypeEsports  ItemType = "esports"  // tournaments, results, viewer passes
	TypeStore    ItemType = "store"    // bundles, skins, sales, codes, drops, giveaways
	TypeTrailer  ItemType = "trailer"  // trailers, teasers, cinematics
	TypeVideo    ItemType = "video"    // a creator's or the studio's video
	TypeGuide    ItemType = "guide"    // how-tos, "all … buffs/locations", tier lists, tables of contents
	TypePlatform ItemType = "platform" // creator monetisation and developer tooling (Roblox ad revenue, APIs)
	TypeNews     ItemType = "news"     // everything else: interviews, sales figures, recaps, dev blogs
)

// Gameplay reports whether the type changes how the game plays.
func (t ItemType) Gameplay() bool { return t == TypeBalance || t == TypeContent }

// TypeOf types an item from its title, category, kind and changes. The
// title decides first; the category (a source's own patch tag) and parsed
// changes back a gameplay reading up.
func TypeOf(it sources.Item) ItemType {
	t := strings.TrimSpace(it.Title)
	balance := reBalanceWords.MatchString(t) || hasQuantifiedChange(it)
	if balance && reAboutAPatch.MatchString(t) && !reNotesWords.MatchString(t) {
		balance = false // news about a patch ("Patch 12.2 Delayed…", "patch 2.51 writes 18 modders into the credits")
	}
	switch {
	case it.Kind == "video" || reVideoURL.MatchString(it.URL) || it.Category == sources.CatVideo && it.Kind != "press":
		// An article about a video ("Blizzard Posts Dungeon Dynamics Video:
		// … Survival Tips") is an article: the item's kind decides.
		if reTrailerWords.MatchString(t) {
			return TypeTrailer
		}
		return TypeVideo
	case reTrailerWords.MatchString(t):
		return TypeTrailer
	case IsEsportsResult(t) || reEsportsWords.MatchString(t):
		return TypeEsports
	case reOtherMedia.MatchString(t):
		return TypeNews // a TV show, film, book or merch about the game ("Secret Level Season 2 on Prime Video")
	case reGuideWords.MatchString(t):
		return TypeGuide // "Table of contents: All Path of Exile 2 Act 5 buffs" is a guide, not a buff (B74)
	case rePlatformWords.MatchString(t) && !reNotesWords.MatchString(t):
		return TypePlatform // "Pre-Roll Ads: A New Way to Earn on Roblox" (v0.92 QA, 2026-12-15)
	case (reStoreWords.MatchString(t) || reCosmetic.MatchString(t) && reSelling.MatchString(t)) && !balance && !reContentWords.MatchString(t):
		return TypeStore
	case balance:
		return TypeBalance
	case reContentWords.MatchString(t):
		return TypeContent // "Smissmas event is live with new maps": the maps are real
	case reEventWords.MatchString(t):
		return TypeEvent
	case reLiveWords.MatchString(t):
		return TypeContent // something went live and nothing says it's an event or a sale
	case it.Category == sources.CatPatch && !reNewsWords.MatchString(t):
		return TypeBalance // the source's own patch tag, nothing says otherwise
	case reStoreWords.MatchString(t):
		return TypeStore
	}
	return TypeNews
}

// hasQuantifiedChange: the item's own parsed changes name numbers.
func hasQuantifiedChange(it sources.Item) bool {
	n := 0
	for _, h := range it.Highlights {
		if reChangeNumber.MatchString(h) {
			n++
		}
	}
	return n >= 2
}

var (
	reVideoURL     = regexp.MustCompile(`(?i)^https?://(www\.|m\.)?(youtube\.com|youtu\.be|twitch\.tv)/`)
	reTrailerWords = regexp.MustCompile(`(?i)\b(trailers?|teasers?|cinematics?|animated short|music video|launch video|gameplay reveal|reveal video|overview video|official video|dev ?diary video)\b`)
	reEsportsWords = regexp.MustCompile(`(?i)\b(PGC|PGS|PNC|EWC|esports world cup|FNCS|ALGS|RLCS|HCS|LCQ|champions tour|stage day \d|survival stage|e-?sports?|championships?|world championship|worlds 20\d\d|masters|invitational|LCS|LEC|LCK|LPL|MSI|VCT|OWCS|CDL|call of duty league|PGL|BLAST|IEM|ESL|pro league|pro series|grand finals?|playoffs?|group stage|swiss stage|qualifiers?|pick'?em|viewer pass|tournaments?|showmatch|all-stars?|the international|TI ?20\d\d|lan finals?)\b|\bmajor\b\s+(\w+\s+)?(20\d\d|singapore|copenhagen|austin|cologne|shanghai|paris|stockholm|rio|budapest|championship)|\b(CS2?|counter-strike) major\b`)
	reStoreWords   = regexp.MustCompile(`(?i)\b(item shop|in the shop|shop update|store|bundles?|on sale|sale|\d+% off|discounts?|deals?|mystery box(es)?|supporter pack|starter pack|founder'?s pack|twitch drops|(prime|twitch|kick|youtube) (drops|rewards)|drops (campaign|are live|event)|giveaways?|give away|codes?|redeem|prime gaming|refer[- ]a[- ]friend|discord quests?|sbc|squad building challenge|g-coin|premium pass|battle pass bundle|merch|free this week|claim (a |the |your )?free|get (the |a )?[\w' -]{0,40} free|gta\$|bonus (gta\$|rp|money)|sponsor(ed)?|collab(oration)? (pack|bundle|items)|tau bundle|tokens? sale)\b|\b(save|up to) \d+%|\d+% off`)
	reBalanceWords = regexp.MustCompile(`(?i)\b((significant|major|minor|big|small)? ?(reductions?|increases?|decreases?) (to|in|of)|reduced|increased|decreased|reworks?|reworked|rebalanc\w*|nerfed|buffed|tweaks?|cooldown|cost changes?|damage changes?|patch notes?|patch \d|hot ?fix(es)?|balanc(e|ing)( changes| update| patch)?|buffs?|nerfs?|changelog|change ?log|update notes|release notes|bug ?fixes|fixes|tuning|adjustments?|ptr|public test|known issues|v?\d+\.\d+(\.\d+)*[a-z]?\s+(update|patch|notes|hotfix|is live|now live))\b|^(update|patch|hotfix|version|v)\s*\d|\b(update|patch)\s+v?\d+(\.\d+)+\b`)
	reContentWords = regexp.MustCompile(`(?i)\b(new\b(\s+[\w'’-]+){0,3}?\s+(seasons?|maps?|modes?|game modes?|heroe?s?|champions?|agents?|legends?|operators?|weapons?|class(es)?|raids?|dungeons?|zones?|regions?|expansions?|leagues?|chapters?|acts?|survivors?|killers?|card sets?|sets?|characters?|playable|ranked seasons?|quest ?lines?|boss(es)?|stages?|arenas?|tracks?|biomes?|islands?|areas?|items?|cards?|units?|traits?|relics?|perks?|vehicles?|abilit(y|ies)|ascendanc(y|ies)|mechanics?|systems?|features?)\b|full release|now (fully )?released|early access|season \d+( reloaded)?|chapter \d+|act \d+|expansion|dlc|content update|major update|reloaded|ranked (split|season))\b`)
	reLiveWords    = regexp.MustCompile(`(?i)\b(now live|is live|out now|available now|launch(es|ed)?|arrives?|released)\b`)
	reEventWords   = regexp.MustCompile(`(?i)\b(events?|festival|winterfest|holiday|halloween|anniversary|celebration|double xp|xp weekend|free weekend|free to play weekend|play for free|limited[- ]time|returns?|tavern brawl|brawl|community day|login rewards?|countdown|starts (today|tomorrow|this weekend)|this weekend)\b`)
	reNewsWords    = regexp.MustCompile(`(?i)\b(interview|recap|year in review|wrapped|sold|million (players|copies|units)|concurrent players|spotlight|community (showcase|spotlight)|letter from|thank you|survey|hiring|jobs|careers|podcast|newsletter|gazette)\b`)
	reAboutAPatch  = regexp.MustCompile(`(?i)\b(delay(ed|s)?|postpone[ds]?|pushed back|writes|credits|interview|explains?|discuss(es)?|talks?|leak(ed|s)?|rumou?rs?|what we know|everything (we know|you need)|review|reaction)\b`)
	reNotesWords   = regexp.MustCompile(`(?i)\b(patch notes?|notes|hot ?fix(es)?|changelog|balanc(e|ing)|buffs?|nerfs?|bug ?fixes|fixes)\b`)
	// A cosmetic word is a store post only with a selling word: Rust's
	// monthly update "Skin Deep" isn't a sale (v0.92 QA, 2026-12-15).
	reCosmetic      = regexp.MustCompile(`(?i)\b(skins?|cosmetics?|outfits?|emotes?|wraps?|charms?|stickers?)\b`)
	reSelling       = regexp.MustCompile(`(?i)\b(shop|store|sale|buy|bundles?|packs?|price|purchase|premium|new|available|now|collection|event)\b`)
	reOtherMedia    = regexp.MustCompile(`(?i)\b(prime video|netflix|amazon (prime|mgm)|tv (show|series)|television|movie|film|anime|novel|comic|graphic novel|soundtrack|vinyl|album|merch(andise)?|lego|board game|secret level|funko|plush|figure|collectible statue|cookbook|art ?book)\b`)
	reGuideWords    = regexp.MustCompile(`(?i)^table of contents|\bhow to\b|\bguides?\b|\ball\b.{0,50}\b(buffs|locations|codes|recipes|rewards|bosses|secrets|collectibles)\b|\bwhere to (find|get|farm)\b|\bbest\b.{0,30}\b(builds?|loadouts?|classes|decks?|weapons?|settings|comps?)\b|\btier list\b|\bexplained\b|\bbeginner'?s?\b|\btips (and|&) tricks\b|\bwalkthrough\b`)
	rePlatformWords = regexp.MustCompile(`(?i)\b(earn(ing)? (robux|money|revenue)|ways? to earn|revenue share|monetiz\w*|pre-?roll|advertis\w*|ads manager|payouts?|devex|creator (hub|store|dashboard|rewards|fund|program)|open cloud|apis?|sdk|developer (forum|tools|program)|studio (update|beta|feature))\b|\(\.[a-z0-9]{2,5}\)`) // "(.rbx)": a file format, tooling
	reChangeNumber  = regexp.MustCompile(`\d[\d.]*\s*(%|→|->|➜)|→\s*\d|\b\d+(\.\d+)?\s*(→|->)\s*\d`)
)

// OtherMedia: the title is about a show, film, book or merch, not the game.
func OtherMedia(title string) bool { return reOtherMedia.MatchString(title) }
