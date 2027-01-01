// Package sources fetches game news from approved, commercially permitted
// sources directly from the user's PC. There is no AFKed server in the
// path: each install talks to the source's public endpoint for only the
// games that user plays, so cost does not scale with our user count.
//
// Every source implemented here must be recorded in docs/SOURCES.md with its
// terms and the reason it is permitted.
package sources

import (
	"context"
	"html"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Category is the kind of thing that happened.
type Category string

const (
	CatMaintenance Category = "maintenance" // downtime, outages, server issues
	CatPatch       Category = "patch"       // patch notes, hotfixes, balance changes
	CatEvent       Category = "event"       // seasons, limited-time events, tournaments
	CatUpdate      Category = "update"      // content updates, DLC, roadmaps
	CatNews        Category = "news"        // everything else official
	CatSale        Category = "sale"        // discounts
	CatSponsored   Category = "sponsored"   // paid game discovery; always labelled, never ranked
	CatMeta        Category = "meta"        // tier lists, buffs/nerfs analysis, builds
	CatGuide       Category = "guide"       // guides, discoveries, how-tos
	CatVideo       Category = "video"       // trailers, dev updates, clips
)

// AllCategories in display priority order.
var AllCategories = []Category{CatMaintenance, CatPatch, CatMeta, CatGuide, CatEvent, CatUpdate, CatVideo, CatNews, CatSale}

// Label is the short badge text.
func (c Category) Label() string {
	switch c {
	case CatMaintenance:
		return "SERVERS"
	case CatPatch:
		return "PATCH"
	case CatEvent:
		return "EVENT"
	case CatUpdate:
		return "UPDATE"
	case CatSale:
		return "SALE"
	case CatSponsored:
		return "SPONSORED"
	case CatMeta:
		return "META"
	case CatGuide:
		return "GUIDE"
	case CatVideo:
		return "VIDEO"
	default:
		return "NEWS"
	}
}

// Item is one piece of news about a game.
type Item struct {
	ID        string    `json:"id"`
	GameKey   string    `json:"gameKey"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	URL       string    `json:"url"`
	Source    string    `json:"source"`    // e.g. "Steam News"
	Publisher string    `json:"publisher"` // e.g. "Community Announcements"
	Category  Category  `json:"category"`
	Published time.Time `json:"published"`
	Sponsor   string    `json:"sponsor,omitempty"`  // advertiser name, sponsored items only
	Official  bool      `json:"official,omitempty"` // from the publisher/developer (vs community/press)
	// NamedGame: the title named this game before tidying took the name
	// off for display ("Best of Hens 2026 | Dead by Daylight" shows as
	// "Best of Hens 2026"). Relevance still counts it (QA v0.95.1-RC2: 12
	// of Dead by Daylight's 16 Watch videos were judged "about another
	// game" from the shortened title). Never stored.
	NamedGame bool   `json:"-"`
	Kind      string `json:"kind,omitempty"` // official | community | press | video (provenance chip)
	// OtherTitle: about a title of the game the player didn't choose, kept
	// only because it's patch notes or a meta/loadout post (D27: the
	// update card, Patch Notes and the menu cover every title). The
	// briefing's news, catch-up and "For <game>" rows leave it out (QA
	// v0.94.3: BO7 chosen, an MW4 article on the card). Never stored.
	OtherTitle bool `json:"-"`
	// Highlights are the concrete changes extracted from the full post
	// ("Damage reduced from 38 to 34"), shown instead of the intro paragraph.
	Highlights []string `json:"highlights,omitempty"`
	// Dated: an official post's own lines that carry a date ("December
	// 17–23: Snow returns…", "The Winter Express Event embarks on
	// December 8"), kept whole for Coming up (QA v0.93.5 B93: GTA's
	// holiday schedule was cut off by the summary).
	Dated []string `json:"dated,omitempty"`
	// Short: a YouTube Short, decided before titles are tidied ("#shorts"
	// is a hashtag, which the overlay strips; QA v0.95.2-RC1: Rainbow Six
	// Siege's Siege School Shorts were listed with regular videos).
	Short bool `json:"short,omitempty"`
	// Groups: short grouped facts from the article ("Dreadful: Rogue,
	// Mage, Warlock"), shown in the overlay with the source linked.
	Groups []string `json:"groups,omitempty"`
	// Intelligence signals (source profiles, community data).
	Role       string `json:"role,omitempty"`       // official | dev | meta | guide | community | creator | press | tracker
	Engagement int    `json:"engagement,omitempty"` // upvotes/score where the source provides it
	Comments   int    `json:"comments,omitempty"`
	Flair      string `json:"flair,omitempty"`      // community post flair ("Humor", "Guide", "Blizzard Response")
	DevPost    bool   `json:"devPost,omitempty"`    // posted or flaired as a developer response
	Media      bool   `json:"media,omitempty"`      // clip/image/video post
	Image      string `json:"image,omitempty"`      // thumbnail URL from the source (cached locally)
	Views      int    `json:"views,omitempty"`      // video views (YouTube feed statistics)
	Channel    string `json:"channel,omitempty"`    // video creator/channel name
	ChannelURL string `json:"channelUrl,omitempty"` // the creator's YouTube channel
	// TLDR: the most useful lines from a discussion's top comments (Reddit),
	// verbatim; TLDRVotes is the upvotes behind the top one.
	TLDR      []string `json:"tldr,omitempty"`
	TLDRVotes int      `json:"tldrVotes,omitempty"`
	PostID    string   `json:"postId,omitempty"`  // Reddit post id (for comments)
	Undated   bool     `json:"undated,omitempty"` // date is "first seen" (page without dates)
	// Loadout: the actual build the source publishes (slot: value), and
	// what it is for ("Feng 82"). Only when the source writes it out.
	Loadout []Slot `json:"loadout,omitempty"`
	// Chapters: a video's own chapter list ("12:36 Jackal Best Build"),
	// from its public description. Facts (time + title), not prose.
	Chapters []Chapter `json:"chapters,omitempty"`
	// Talents: talent import strings the publisher put in the post or
	// video description, with their own label ("M+ talents: C4PA…").
	Talents []TalentCode `json:"talents,omitempty"`
	// Discord: invite links the source itself published (official posts
	// linking their community server).
	Discord     []string `json:"discord,omitempty"`
	LoadoutName string   `json:"loadoutName,omitempty"`
}

// Fetcher fetches items for one game.
type Fetcher interface {
	Name() string
	Fetch(ctx context.Context, gameKey string, steamAppID int) ([]Item, error)
}

var (
	reMaint  = regexp.MustCompile(`(?i)\b(maintenance|downtime|outage|servers? (are |will be )?(down|offline|unavailable)|server issues?|known issues?|service interruption|login issues?)\b`)
	rePatch  = regexp.MustCompile(`(?i)\b(patch|hotfix|hot-fix|patch notes|release notes|changelog|change log|bug ?fixes|balance changes?|v?\d+\.\d+(\.\d+)? (update|notes))\b`)
	reEvent  = regexp.MustCompile(`(?i)\b(event|season|battle ?pass|tournament|championship|major|festival|free weekend|double (xp|exp)|limited[- ]time|live now|operation|anniversary|playtest|beta (weekend|test))\b`)
	reMeta   = regexp.MustCompile(`(?i)\b(tier list|meta|buffs?|nerfs?|best (builds?|class|classes|spec|specs|heroes|agents|loadouts?)|builds?|rankings?|dps rankings|loadout)\b`)
	reGuide  = regexp.MustCompile(`(?i)\b(guide|how to|discover(ed|y)?|hidden|secret|tips|farming|walkthrough|route|location)\b`)
	reSale   = regexp.MustCompile(`(?i)(\bsale\b|\d+% off|\bdiscount|\bdeal\b|\bdeals\b)`)
	reUpdate = regexp.MustCompile(`(?i)\b(update|dlc|expansion|roadmap|out now|now available|launch(es|ed)?|release[ds]?|new (map|mode|hero|character|agent|legend|weapon))\b`)
)

// reVersionUpdate: an update named by its version ("BATTLEFIELD 6 GAME
// UPDATE 2.1.3.0"; QA v0.94.5: it lacked Steam's patchnotes tag and was
// filed as a content update, so Patch Notes stayed on 2.1.2.5). Only a
// game, title or client update, or a title that starts with it: PUBG's
// "Map Service Report - Update 44.2" is about an update, not its notes.
var reVersionUpdate = regexp.MustCompile(`(?i)(^|\b(game|title|client)\s+)update\s+v?\d+(\.\d+){1,3}[a-z]?\b`)

// IsVersionUpdate: a title naming an update by its version number.
func IsVersionUpdate(title string) bool { return reVersionUpdate.MatchString(title) }

// Classify assigns a category from the title, body and source tags.
func Classify(title, body string, tags []string) Category {
	for _, t := range tags {
		if strings.EqualFold(t, "patchnotes") {
			return CatPatch
		}
	}
	switch {
	case reMaint.MatchString(title):
		return CatMaintenance
	case rePatch.MatchString(title) || IsVersionUpdate(title):
		return CatPatch
	case reSale.MatchString(title):
		return CatSale
	case reMeta.MatchString(title):
		return CatMeta
	case reGuide.MatchString(title):
		return CatGuide
	case reEvent.MatchString(title):
		return CatEvent
	case reUpdate.MatchString(title):
		return CatUpdate
	case reMaint.MatchString(firstN(body, 200)):
		return CatMaintenance
	}
	return CatNews
}

func firstN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

var (
	// BBCode, including tags with attributes ([p align="justify"], also
	// HTML-escaped: [p align=&quot;justify&quot;]).
	reBBTag    = regexp.MustCompile(`(?is)\[(img|previewyoutube|video)[^\]]*\].*?\[/(img|previewyoutube|video)\]|\[/?[a-z0-9*]+(=[^\]]*)?(\s+[a-z_-]+=("[^"\]]*"|&quot;[^\]]*?&quot;|[^\s\]]+))*\s*\]`)
	reHTMLTag  = regexp.MustCompile(`(?s)<[^>]+>`)
	reClanImg  = regexp.MustCompile(`\{STEAM_CLAN_(LOC_)?IMAGE\}\S*`)
	reURL      = regexp.MustCompile(`https?://[^\s)\]]+`) // a URL ends at a closing bracket
	reSpace    = regexp.MustCompile(`\s+`)
	reDots     = regexp.MustCompile(`(\s*\.\s*){2,}|([:!?])\s*\.\s`)
	reBlockEnd = regexp.MustCompile(`(?i)\[/(h1|h2|h3|h4|h5|h6|p|list|olist|\*)\]|</(h1|h2|h3|h4|h5|h6|p|li|ul|ol|div)>|<br\s*/?>|\[br\]`)
	reSection  = regexp.MustCompile(`\[\s+([A-Za-z0-9 &/'-]+?)\s+\]`) // "[ MAPS ]" headings used in plain-text notes
)

var htmlEntities = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&apos;", "'", "&nbsp;", " ")

// CleanText strips BBCode, HTML, image tokens and URLs and collapses
// whitespace, producing plain text suitable for a short summary.
func CleanText(s string) string {
	s = reSection.ReplaceAllString(s, " $1: ")
	// Block-level ends become sentence breaks so headings don't run into text.
	s = reBlockEnd.ReplaceAllString(s, ". ")
	s = reBBTag.ReplaceAllString(s, " ")
	s = reHTMLTag.ReplaceAllString(s, " ")
	s = reClanImg.ReplaceAllString(s, " ")
	s = reURL.ReplaceAllString(s, " ")
	s = htmlEntities.Replace(s)
	s = html.UnescapeString(html.UnescapeString(s)) // numeric (&#8217;) and double-escaped entities
	s = reSpace.ReplaceAllString(s, " ")
	// "Winterspring Blood Sample ()": a link stripped from inside
	// brackets leaves them empty (audit 2026-12-14 v0.81.1).
	s = reEmptyBrackets.ReplaceAllString(s, "")
	s = reDots.ReplaceAllString(s, ". ")
	s = strings.TrimLeft(strings.TrimSpace(s), ". ")
	return strings.TrimSpace(s)
}

// NavLine: a site's navigation scraped as text ("Best PC games : Our
// all-time favorites", "Free PC games : Freebie fest"): a short label, a
// spaced colon, a short tagline (founder, 2026-12-14, PoE 2 Knight Sword).
func NavLine(s string) bool {
	return reNavLine.MatchString(strings.TrimSpace(s))
}

var reNavLine = regexp.MustCompile(`^[A-Z][\w'’&-]*( [\w'’&-]+){0,4} : [\w'’&,-]+( [\w'’&,-]+){0,5}$`)

// TidyBrackets drops brackets left empty where a link or icon was
// stripped ("Winterspring Blood Sample ()"), for text already stored.
func TidyBrackets(s string) string {
	if strings.Contains(s, " ,") || strings.Contains(s, " .") {
		// "Path of Exile 2 , where", "ELDEN RING .": a stripped link left a
		// space before the punctuation (founder audits).
		s = reSpacePunct.ReplaceAllString(s, "$1$2$3")
	}
	if !strings.Contains(s, "()") && !strings.Contains(s, "( )") && !strings.Contains(s, "[]") {
		return s
	}
	return strings.TrimSpace(reEmptyBrackets.ReplaceAllString(s, ""))
}

// TidyMarkers drops a patch note's scaling markers after a number:
// Blizzard writes "5%[+]" and "10%[x]" for values that scale with item
// power (QA v0.95.1-RC1 to RC3, Diablo IV: "You gain 5%[+] Critical Strike
// Chance" read as a broken placeholder). The number stays; nothing is
// guessed.
func TidyMarkers(s string) string {
	if !strings.Contains(s, "[") {
		return s
	}
	return reScaleMark.ReplaceAllString(s, "$1")
}

var reScaleMark = regexp.MustCompile(`(\d(?:[\d.,]*\d)?%?)\[(?:\+|x|X|\*)\]`)

var reSpacePunct = regexp.MustCompile(`([\p{L}\p{N})”"']) ([,.])(\s|$)`)

var reEmptyBrackets = regexp.MustCompile(`\s*(\(\s*\)|\[\s*\])`)

// Truncate shortens s to at most max runes on a word boundary, adding "…".
func Truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	cut := max - 1
	for i := cut; i > max/2; i-- {
		if r[i] == ' ' {
			cut = i
			break
		}
	}
	return strings.TrimRight(string(r[:cut]), " ,.;:-") + "…"
}

// Excerpt is the most verbatim source text AFKed keeps from one item
// (founder text rule, 2026-12-07): up to ExcerptSentences sentences of at
// most ExcerptSentenceChars each, from the start of the cleaned body. A
// longer first sentence is shortened on a word boundary.
// reEmptyField: a "Label:" sentence with nothing after it.
var reEmptyField = regexp.MustCompile(`^[^:.!?]{1,40}:[\s\x{a0}]*[.!?…]*$`)

// TidyExcerpt drops empty "Label:" sentences from an excerpt already
// stored (cached before the rule existed).
func TidyExcerpt(s string) string {
	if !strings.Contains(s, ":") {
		return s
	}
	var out []string
	dropped := false
	for rest := strings.TrimSpace(s); rest != ""; {
		end := sentenceEnd(rest)
		sent := strings.TrimSpace(rest[:end])
		rest = strings.TrimSpace(rest[end:])
		if reEmptyField.MatchString(sent) {
			dropped = true
			continue
		}
		out = append(out, sent)
	}
	if !dropped {
		return s
	}
	return strings.Join(out, " ")
}

func Excerpt(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	var out []string
	rest := body
	for len(out) < ExcerptSentences && rest != "" {
		end := sentenceEnd(rest)
		sent := strings.TrimSpace(rest[:end])
		rest = strings.TrimSpace(rest[end:])
		if strings.Trim(sent, ".!?… ") == "" || reEmptyField.MatchString(sent) {
			// a stray "." left by a removed "Continue reading" (". ." in
			// the card), or a field with no value ("Scheduled Release: .",
			// Rocket League's patch post, QA v0.94.3)
			continue
		}
		if len([]rune(sent)) > ExcerptSentenceChars {
			out = append(out, Truncate(sent, ExcerptSentenceChars))
			break
		}
		out = append(out, sent)
	}
	return strings.Join(out, " ")
}

const (
	ExcerptSentences     = 3
	ExcerptSentenceChars = 200
)

// sentenceEnd returns the index just past the first sentence of s (".",
// "!" or "?" followed by a space or the end), or len(s).
func sentenceEnd(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '.', '!', '?':
			if i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\n' {
				return i + 1
			}
		case '\n':
			return i + 1
		}
	}
	return len(s)
}

// TidyCaps: a headline written in capitals reads in title case ("NEW
// HERO: BEX & BOGG" -> "New Hero: Bex & Bogg"; founder, 2026-12-14: Dota
// 2). Acronyms, numerals and words with digits stay as written; a title
// with lowercase words is left alone.
func TidyCaps(s string) string {
	letters, upper := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	if letters < 8 || upper < letters*9/10 {
		return s
	}
	words := strings.Fields(s)
	for i, w := range words {
		core := strings.Trim(w, `:;,.!?()[]"'“”‘’-–`)
		if core == "" || keepCaps[core] || strings.ContainsAny(core, "0123456789") {
			continue
		}
		lw := []rune(strings.ToLower(w))
		for j, r := range lw {
			if unicode.IsLetter(r) {
				lw[j] = unicode.ToUpper(r)
				break
			}
		}
		words[i] = string(lw)
	}
	return strings.Join(words, " ")
}

var keepCaps = map[string]bool{}

func init() {
	for _, w := range strings.Fields("PTR PTS DLC XP FPS MMR PVP PVE NPC UI II III IV VI VII VIII IX XI XII XIII MMO RPG BR LTM TI DPS HP AI EU NA US UK PC PS5 PS4 OG NFL NBA FC EA AFK GTA COD WOW BO6 BO7 MW3 MW4 CS2 TFT LOL R6 RTX DLSS HDR VR TV") {
		keepCaps[w] = true
	}
}

var reShortTag = regexp.MustCompile(`(?i)#shorts?\b`)

// IsShortRaw: the untidied item is a YouTube Short (a /shorts/ link, or a
// #shorts / #short tag in its title or description).
func IsShortRaw(it Item) bool {
	return it.Short || strings.Contains(it.URL, "/shorts/") || reShortTag.MatchString(it.Title) || reShortTag.MatchString(it.Summary)
}

var reBeforeLine = regexp.MustCompile(`^(.*?)\b(Before|Old|Previously|Was)\s*:\s*(.+)$`)
var reNowLine = regexp.MustCompile(`^(.*?)\b(Now|New|After)\s*:\s*(.+)$`)

// MergeBeforeNow: a change written as two lines, "X: Before: +7-10% Damage
// when swapping weapons" then "X: Now: +7-10% Vulnerable Damage", becomes
// one, "X: +7-10% Damage when swapping weapons → +7-10% Vulnerable Damage"
// (QA v0.95.2-RC3, Diablo IV's Patch Notes; any game).
func MergeBeforeNow(hl []string) []string {
	out := make([]string, 0, len(hl))
	for i := 0; i < len(hl); i++ {
		if i+1 < len(hl) {
			b, n := reBeforeLine.FindStringSubmatch(hl[i]), reNowLine.FindStringSubmatch(hl[i+1])
			if b != nil && n != nil && strings.TrimSpace(b[1]) == strings.TrimSpace(n[1]) {
				bt, nt := dropSharedCut(strings.TrimSpace(b[3]), strings.TrimSpace(n[3]))
				out = append(out, b[1]+bt+" → "+nt)
				i++
				continue
			}
		}
		out = append(out, hl[i])
	}
	return out
}

// dropSharedCut: when the new text was cut off ("…") inside a clause the old
// text also has, the clause goes from both, so no value shows half-cut
// (QA v0.95.2-RC4, Diablo IV: "…but the amount of Skirmishers you can Summon
// is reduced by…"). The cut-off value is never filled in from the old text.
func dropSharedCut(before, now string) (string, string) {
	if !strings.HasSuffix(now, "…") && !strings.HasSuffix(now, "...") {
		return before, now
	}
	cut := strings.TrimSpace(strings.TrimRight(now, ".…"))
	for _, sep := range []string{", but ", "; ", ", and ", ", while ", " but "} {
		i := strings.LastIndex(cut, sep)
		if i <= 0 {
			continue
		}
		tail := cut[i:]
		if j := strings.Index(before, tail); j > 0 {
			return strings.TrimSpace(before[:j]), strings.TrimSpace(cut[:i])
		}
	}
	return before, now
}
