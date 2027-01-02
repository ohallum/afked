package layout

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"afked/internal/briefing"
	"afked/internal/intel"
)

// Video curation (founder, 2026-12-16, QA v0.93.9 §4): every video AFKed
// lists is current, on the game, in the player's language, and not drama,
// clickbait or off-topic culture.

// videoMaxAge: a live game's videos are from the last two weeks; a guide
// for the current season may be up to six weeks old.
const (
	videoMaxAge      = 14 * 24 * time.Hour
	videoMaxAgeGuide = 42 * 24 * time.Hour
	// videoMaxAgeWide: tabs fill from 30 days of videos (founder,
	// 2026-12-17, option c: tabs stop vanishing when one video ages out).
	videoMaxAgeWide = 30 * 24 * time.Hour
	// watchGood: fewer listable videos than this in 14 days widens Watch
	// to 30 (founder, 2026-12-17).
	watchGood = 8
)

// reOtherLanguage: common words of the languages that reach English
// players' lists (Portuguese, Spanish, French, German, Russian in Latin
// script; Hindi in Latin script, QA v0.94.9-RC1: "GTA 5 MOD Update In
// Sheru Bhai Life Simulator", a Hindi video that declared no language).
var reOtherLanguage = regexp.MustCompile(`(?i)(^|\s)(é|não|possível|como|para|com|melhor|subir|ruim|el|los|las|mejor|cómo|que|une|les|meilleur|mit|und|der|das|beste|ich|warum|nicht|stunden|aufhöre|spielen|alles|wir|bisher|wissen|ist|jetzt|neuen|endlich|avec|pour|tapi|bhai|bhaiya|yaar|kya|kaise|nahi|nahin|wala|wale|aur|mein|sabse|kitna|kaun)(\s|$)|\b(bangla|hindi|urdu|tamil|telugu|bengali|in hindi|español|espanol|portugu[eê]s|türkçe|turkce|deutsch|français|francais|italiano|русский|tagalog|bahasa)\b`)

// reLanguageName: a text that names another language as its own
// ("Bangla gameplay", "in Hindi", "#hindi").
var reLanguageName = regexp.MustCompile(`(?i)(^|[^\pL])(bangla|hindi|urdu|tamil|telugu|bengali|marathi|punjabi|español|espanol|portugu[eê]s|türkçe|turkce|deutsch|français|francais|italiano|русский|tagalog|bahasa|indonesia)([^\pL]|$)`)

// OtherLanguageTitle: a title in another language than English (the
// video job uses the app's own rule).
func OtherLanguageTitle(t string) bool { return otherLanguage(t) }

// NamesOtherLanguage: a video's description or tags say it is in another
// language (the video job; QA v0.94.9-RC1).
func NamesOtherLanguage(t string) bool { return reLanguageName.MatchString(t) }

// curatedVideo: a video may be listed.
func curatedVideo(v briefing.Story, now time.Time) bool {
	return curatedWithin(v, now, videoMaxAge)
}

// curatedWithin: curatedVideo with a window of maxAge.
func curatedWithin(v briefing.Story, now time.Time, maxAge time.Duration) bool {
	if briefing.Junk(v) || otherLanguage(v.Title) || !informative(v) || intel.Unsafe(v.Title, v.Source) != "" {
		return false
	}
	if now.IsZero() || v.Published.IsZero() {
		return true
	}
	age := now.Sub(v.Published)
	if age > videoMaxAge && (reTimeBound.MatchString(v.Title) || datesOver(v.Title, v.Published, now)) {
		// Past two weeks, a match, a free weekend or a "live now" is over
		// (QA v0.95.2-RC8: widening Call of Duty to 30 days brought back
		// "Kickoff Classic | Day 2 Playoffs" and "…for FREE December 18–21").
		return false
	}
	if age <= maxAge {
		return true
	}
	return age <= videoMaxAgeGuide && intel.IsGuideTitle(v.Title) && strings.Contains(strings.ToLower(v.Title), "season")
}

// otherLanguage: a title in another language than English (the player's
// locale is English; QA v0.93.9: a Portuguese VALORANT video).
func otherLanguage(t string) bool {
	accented := 0
	for _, r := range t {
		if r > unicode.MaxASCII && unicode.IsLetter(r) {
			accented++
		}
	}
	return accented >= 2 || strings.ContainsAny(t, "¿¡") || reOtherLanguage.MatchString(reProperName.ReplaceAllString(t, " "))
}

// reProperName: a capitalised article before a capitalised word is a
// place or a name in an English title ("Los Santos", "Las Venturas", "El
// Dorado", "Der Eisendrache"), not Spanish or German (QA v0.94.9-RC1/RC2:
// "GTA 6 - All 24 Los Santos Panic Card Locations" was hidden as Spanish).
// Case-sensitive on purpose: "los mejores", "LOS MEJORES" still count.
var reProperName = regexp.MustCompile(`\b(El|Los|Las|Der|Das|Les)\s+\p{Lu}\p{Ll}+`)

// reTimeBound: videos about a moment that passes (matches, free weekends,
// live events).
var reTimeBound = regexp.MustCompile(`(?i)\b(playoffs?|grand finals?|championship sunday|kickoff classic|qualifiers?|match day|free weekend|this weekend|today only)\b|` + reEsportsVideo.String())

// datesOver: the title names a date range that has ended ("…for FREE
// December 18–21." on Jan 1).
func datesOver(title string, published, now time.Time) bool {
	m := reDateRange.FindStringSubmatch(title)
	if m == nil || !reOffer.MatchString(title) {
		return false
	}
	month := m[1]
	if m[3] != "" {
		month = m[3]
	}
	d, err := time.Parse("January 2 2006", fmt.Sprintf("%s %s %d", fullMonth(month), m[4], published.Year()))
	if err != nil {
		return false
	}
	if d.Before(published.AddDate(0, 0, -7)) {
		d = d.AddDate(1, 0, 0) // "Dec 28–Jan 3" posted in December
	}
	return now.After(d.Add(24 * time.Hour))
}

var reDateRange = regexp.MustCompile(`(?i)\b(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sep(?:t(?:ember)?)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\.? (\d{1,2})\s*[–—-]\s*(?:(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sep(?:t(?:ember)?)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\.? )?(\d{1,2})\b`)

// reOffer: a dated offer or event, not a dated recap ("Mods Spotlight,
// November 30 - December 4" is still worth watching).
var reOffer = regexp.MustCompile(`(?i)\b(free|sale|discount|event|weekend|live|only|limited|double xp)\b`)

func fullMonth(m string) string {
	m = strings.ToLower(strings.TrimSuffix(m, "."))
	for _, f := range []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"} {
		if strings.HasPrefix(strings.ToLower(f), m[:3]) {
			return f
		}
	}
	return m
}

// reInformative: a title that says what the video teaches or shows. The
// competitive words (win rate, pick, counter, rank, items, runes…) were
// added after QA v0.95.2-RC7: League's Watch fell to 8 while "This is why
// Zeri has the HIGHEST ADC winrate" and "Yunara is still the most BROKEN
// adc pick" were hidden as vague hooks.
var reInformative = regexp.MustCompile(`(?i)\b(patch|update|hotfix|season|guide|build|builds|tier( list)?|meta|best|how to|tips?|tricks?|new|explained|loadouts?|ranked|class(es)?|heroes?|champions?|agents?|legends?|weapons?|review|trailer|event|first look|changes?|nerfs?|buffs?|reworks?|keystones?|walkthrough|beginners?|settings|combos?|strateg(y|ies)|rotation|farm(ing)?|boss|raid|dungeon|dev(eloper)?s?|overview|showcase|gameplay|win ?rates?|picks?|counters?|match ?ups?|rank(s|ing)?|elo|mmr|challenger|grand ?champ(ion)?s?|adc|supports?|jungl(e|er)|solo ?q(ueue)?|items?|runes?|(late|early) game|mechanics|camera|rewards|twitch drops|abilit(y|ies)|team ?comps?|stats)\b`)

// reEsportsVideo: match clips and esports shows (they have their own
// pages; QA v0.93.9: LoL's "Guides" row was an esports clip).
var reEsportsVideo = regexp.MustCompile(`(?i)\b(esports?|lck|lec|lcs|lpl|vct|grand finals?|major final|regional games|worlds 20\d\d|match highlights)\b`)

// informative: the developer's own video, or a creator video whose title
// is about something to learn or see, not a vague hook ("Riot made an
// oopsie.", "😂", "Call Of Duty Has NEVER Done This.").
func informative(v briefing.Story) bool {
	if v.Official || v.Kind == "official" || v.Role == "official" {
		return !reEsportsVideo.MatchString(v.Title + " " + v.Source)
	}
	if reEsportsVideo.MatchString(v.Title + " " + v.Source) {
		return false
	}
	words := 0
	for _, w := range strings.Fields(v.Title) {
		if strings.IndexFunc(w, unicode.IsLetter) >= 0 {
			words++
		}
	}
	return words >= 4 && reInformative.MatchString(v.Title)
}

// backfillVideo: a video that may top up a short Watch page (see
// watchRows): from the game's own channels (its official channel or a
// creator the catalog lists for it, from the video file or the creator's
// own feed; never a search result), and
// everything curatedWithin asks except a descriptive title. A search
// result with a vague title stays off (founder, 2026-12-16).
func backfillVideo(v briefing.Story, now time.Time, maxAge time.Duration) bool {
	if strings.HasPrefix(v.ID, "yts:") || !(v.Official || v.Role == "official" || v.Role == "creator") {
		return false
	}
	if briefing.Junk(v) || otherLanguage(v.Title) || intel.Unsafe(v.Title, v.Source) != "" || reEsportsVideo.MatchString(v.Title+" "+v.Source) {
		return false
	}
	if !now.IsZero() && now.Sub(v.Published) > videoMaxAge && (reTimeBound.MatchString(v.Title) || datesOver(v.Title, v.Published, now)) {
		return false // a past match, free weekend or live event
	}
	words := 0
	for _, w := range strings.Fields(v.Title) {
		if strings.IndexFunc(w, unicode.IsLetter) >= 0 {
			words++
		}
	}
	if words < 3 {
		return false // "PAS winner": says nothing
	}
	return now.IsZero() || v.Published.IsZero() || now.Sub(v.Published) <= maxAge
}

// WatchWorthy: whether a video would be listed in Watch (the curation
// rules above), for tools outside the app (cmd/videosnap decides which
// games need a search from it).
func WatchWorthy(title, channel string, official bool, published, now time.Time) bool {
	v := briefing.Story{}
	v.Title, v.Source, v.Kind, v.Official, v.Published = title, channel, "video", official, published
	return curatedVideo(v, now)
}
