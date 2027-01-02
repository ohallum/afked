// Package briefing turns raw items into the "While You Were AFK..." feed:
// only what is new to this player, most important first, never recycled.
package briefing

import (
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/personality"
	"afked/internal/resources"
	"fmt"
	"hash/fnv"
	"html"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"afked/internal/sources"
	"afked/internal/store"
)

// Copy: docs/spec/master-handoff-v1.0.md (governing) and docs/spec/brand-afked.md.
const (
	Headline         = "While You Were AFK..."
	HeadlinePrefix   = "While You Were AFK — "
	SubtitleNews     = "Everything worth knowing since your last session."
	CompleteLabel    = "Update Complete." // brand amendment v1.1 §10: only after a successful check
	SubtitleFirst    = "Found your game. We've got you."
	SubtitleCaughtUp = "All caught up. Time to play."
	// SubtitleArchive: a quiet game with nothing in the last two months.
	SubtitleArchive = "All caught up. Nothing new lately, so here's the latest from the archive."
	// SubtitleQuietFor: a successful check whose sources had nothing.
	SubtitleQuietFor = "All caught up. Time to play. AFKed checked %s news sources just now: nothing from the last 30 days."
	// SubtitleOtherGames: a successful check whose posts were all about
	// other games (they're on those games' pages).
	SubtitleOtherGames = "All caught up. Time to play. The latest posts in %s news sources are about other games, so AFKed shows them on those games' pages."
	SubtitleRecap      = "Nothing new since your last session. Here's where the game stands right now."
	RecapStatus        = "No new updates · current state"
	SubtitleLoading    = "Welcome back. Checking what you missed…"
	SubtitleFailed     = "Couldn't check for updates right now."
	// SubtitleStale: the one banner over a saved briefing (v0.71 P0.3 E7).
	SubtitleStale    = "Couldn't check right now. Showing your saved briefing from %s."
	SubtitleNoSource = "No briefing sources for this game yet. Game on."
	// SubtitleNoSourceFor (v0.71 P0.3 E4): what's below is the Toolkit.
	SubtitleNoSourceFor = "No briefing sources for %s yet. Here's what we've got:"
	OfflineNote         = "Couldn't check for updates right now."
	DismissLabel        = "Time to Play"
	MaxStories          = 60 // every section tab lists all of its stories
	// SponsorSlot is where the single sponsored card goes: after the most
	// important stories, never first (docs/adr/0006-monetization-slot.md).
	SponsorSlot = 2
)

// relevantNow keeps the briefing about the present (founder feedback,
// 2026-12-06: "it's going way back in time, I need relevant info now").
// Time-limited posts only while current; lasting changes from the time away
// are kept, but only the top 3 older than three weeks. Input is ranked.
func relevantNow(in []Story, now time.Time) []Story {
	const day = 24 * time.Hour
	out := in[:0]
	older := 0
	for _, s := range in {
		age := now.Sub(s.Published)
		switch s.Category {
		case sources.CatMaintenance:
			if age > 3*day {
				continue
			}
		case sources.CatEvent, sources.CatSale, sources.CatNews, sources.CatVideo:
			if age > 14*day {
				continue
			}
		case sources.CatGuide:
			if age > 30*day {
				continue
			}
		case sources.CatPatch, sources.CatUpdate, sources.CatMeta:
			if age > 21*day {
				if older >= 3 {
					continue
				}
				older++
			}
		default:
			if age > 14*day {
				continue
			}
		}
		if s.Kind == "community" && age > 14*day {
			continue
		}
		out = append(out, s)
	}
	return out
}

// NewsCount returns the number of non-sponsored stories.
func (b Briefing) NewsCount() int {
	n := 0
	for _, s := range b.Stories {
		if s.Earlier {
			continue
		}
		if !s.Sponsored {
			n++
		}
	}
	return n
}

// SponsoredItem returns the sponsored story, if any.
func (b Briefing) SponsoredItem() *Story {
	for i := range b.Stories {
		if b.Stories[i].Sponsored {
			return &b.Stories[i]
		}
	}
	return nil
}

// State says how fresh the briefing honestly is (master handoff §05: never
// invent freshness).
type State int

const (
	StateFresh       State = iota // stories from a fresh fetch (or fresh cache)
	StateRefreshing               // stories from cache while a refresh runs
	StateCached                   // stories from cache; refresh failed
	StateLoading                  // nothing cached yet; first fetch running
	StateUnavailable              // nothing cached and the fetch failed
	StateCaughtUp                 // fresh data, nothing new for this player
	StateNoSource                 // recognised game without an approved source
)

// Story is one ranked feed entry.
type Story struct {
	sources.Item
	Score     float64
	Highlight bool // must-know: active server issues and patches
	Sponsored bool // paid placement; always labelled
	// From the intelligence engine (internal/intel).
	Section    intel.Section
	Confidence intel.Confidence
	Sources    []string     // every source that reported it, most trusted first
	Facts      []intel.Fact // concrete changes (buff/nerf/fix/reward/deadline)
	// Echo: the headline's own changes another story already said; kept
	// for this story's card and reader, never for the catch-up (said once).
	Echo      []intel.Fact
	Ends      time.Time   // event/offer end, when stated
	MemberIDs []string    // all merged item IDs (never repeated)
	Claim     intel.Claim // fact / opinion / recommendation / speculation / disputed
	Evidence  []intel.Evidence
	Value     []string // why it earns its place (directive §26)
	Velocity  float64  // engagement per hour (trending)
	// Older: shown because nothing newer exists (founder: always populate
	// Meta/Guides/Media with the most recent available, clearly dated).
	Older bool
	// Earlier: not new since the last session, shown so the briefing is
	// never empty (founder); labelled and not counted as new.
	Earlier bool
	// Fresh: found by a manual refresh just now (highlighted as NEW).
	Fresh bool
	// Game intelligence profile tags (ADR-0021): the game's own topic this
	// story answers ("loadouts", "farming"), the game modes it's about,
	// and whether it may spoil a story-driven game.
	Topic   string
	Modes   []string
	Spoiler bool
	// Unmasked: the original headline and text of a hidden spoiler (the
	// reader shows it; everywhere else shows the masked line).
	Unmasked *sources.Item
	// Changed: the player read this before and it has materially changed
	// since (new facts, new title, edited text): badged UPDATED and counted
	// as unread again.
	Changed bool
}

// Mode adapts the briefing to time away (directive §24).
type Mode int

const (
	ModeDays      Mode = iota // away a few days: the important changes
	ModeShort                 // back within hours: only what's new + open opportunities
	ModeReturning             // away for weeks or months: returning-player briefing
)

// Takeaway is one Before You Play line, tied to its story (Index into
// Stories, or Refs when >= len(Stories)).
type Takeaway struct {
	Text    string
	Section intel.Section
	Source  string
	Why     string // the value reason
	Index   int
}

// TryIdea is one grounded "What to Try Today" suggestion (§21).
type TryIdea struct {
	Verb, Text, Source string
	Index              int
}

// Line is the most useful one-line takeaway (a fact, else the headline).
func (s Story) Line() string { return CatchLine(s) }

// factLine: the story's most consequential stated change (balance first,
// then other changes, rewards, fixes), else its first highlight.
func (s Story) factLine() string {
	// An article changing several things is about all of them (founder,
	// 2026-12-11: "Mage Ice Barrier shield increased…" as the headline of
	// "Mage and Priest Shields Buffed…" dropped the priest and warlock
	// changes). Name what changed; the details list each change.
	if sum := StorySummary(s); sum != "" {
		return sum
	}
	// Most consequential first: balance changes, then other changes; a fix
	// only when the story has nothing else.
	for _, want := range []string{"buff", "nerf", "change", "reward", "fix"} {
		if want == "fix" && len(s.Highlights) > 0 && s.Section != intel.Updates {
			break
		}
		for _, f := range s.Facts {
			if f.Kind == want {
				if want == "buff" || want == "nerf" {
					if c := intel.Quantify(f); c.Numeric && c.Subject != "" && c.Values() != "" && len(f.Text) > 70 {
						return c.Compact() // long balance lines, sized compactly
					}
				}
				return f.Text
			}
		}
	}
	if len(s.Highlights) > 0 && s.Section != intel.Viral && s.Section != intel.Community {
		return s.Highlights[0]
	}
	return s.Title
}

// Briefing is everything the overlay renders.
type Briefing struct {
	GameKey  string
	GameName string
	// LowerWords: words the game's fetched text uses in lower case, so a
	// creator's chapter word that is an ordinary word there ("weapon") is
	// never a build pick (QA v0.95.2-RC3). Not saved.
	LowerWords map[string]bool `json:"-"`
	// HideShareEnd: the share card already closed another game's briefing
	// today (app; QA v0.95.2-RC4). Not saved.
	HideShareEnd bool `json:"-"`
	// Loading screen copy (personality engine): an optional first line
	// ("New game unlocked: X.") then one rotating phrase at a time.
	LoadingIntro   string
	LoadingPhrases []string
	NewGame        bool // first time AFKed has seen this game
	// Footer: the end-of-brief and share copy for this game, chosen on
	// launch or a completed manual refresh (stable across re-renders).
	Footer personality.FooterCopy
	// Note: the result of a manual refresh ("2 new since your last look",
	// "Already caught up", "Couldn't refresh…"); NoteKind new|caughtup|failed.
	Note, NoteKind string
	// NoNetwork: the last check failed and Windows reports no internet
	// connection (offline, as opposed to sources being unavailable).
	NoNetwork bool
	// Animate: play the signature animation while this refresh runs (a
	// manual refresh). A launch with cached intelligence never animates: the
	// cached briefing shows at once and updates in place (zero-friction
	// direction, 2026-12-07).
	Animate bool
	// Tags: the game's genre tags (catalog), for contextual categories.
	Tags []string
	// MyGames: every game AFKed has seen (drawer › My Games).
	MyGames []GameRef
	// RedditLinks: game-specific Reddit discovery links (no Reddit data).
	RedditLinks []Link
	// Communities: Discord servers (verified official, or shared by an
	// official post), else a search link. Link-out only.
	Communities []Link
	// Presenter: the presenting partner for this briefing (nil = none;
	// always nil in public builds until a partnership is approved).
	Presenter *Presenter
	Headline  string // "While You Were AFK — 3 days"
	Subtitle  string
	Stories   []Story
	CaughtUp  bool
	// Archive: everything shown is older history of a quiet game (founder,
	// 2026-12-10: Oblivion Remastered said there was no information).
	Archive   bool
	Sources   []string
	Generated time.Time
	Offline   bool // content came from cache because refresh failed
	NoSources bool // recognised game with no approved source yet
	State     State
	Status    string    // one-line freshness status for the header
	CachedAt  time.Time // when the shown data was fetched (zero = unknown)
	Complete  bool      // briefing operation succeeded: show "Update Complete." + 100% bar
	// BigPicture is a 2–5 line recap of the most important concrete changes
	// across the top stories (approved reference: "The Big Picture").
	BigPicture []string
	Recap      bool               // caught up, but showing what still matters now (already seen)
	Discover   []intel.Suggestion // Game Discovery: similar games from the local catalog
	// LatestPatch is always shown (founder: "latest patch notes always"),
	// even if seen before or older than the time away. Nil when unknown.
	// Dropped: why items were not shown (quality reporting, not UI).
	Dropped  map[string]int
	Examples map[string][]string
	// MetaStats: a permitted statistics snapshot (Meta V2), when the game
	// has one (e.g. Dota 2 via OpenDota).
	MetaStats   *MetaStats
	ClassBuilds *ClassBuilds // top players' builds for this exact edition
	Intel       *catalog.IntelProfile
	// PlayedEdition: the edition played, for a key without one (the
	// umbrella Call of Duty entry played as Black Ops 7).
	PlayedEdition string
	IntelPrefs    store.IntelPrefs
	TabsSeen      map[string]time.Time `json:"-"` // from Input.TabsSeen
	// Titles: a hub's titles in effect (the player's choice; none = every
	// title). TitleFirst: the install's own titles, listed first.
	Titles         []string
	TitleFirst     []string
	EntityIcons    map[string]string // official entity icons (e.g. LoL champions via Data Dragon)
	LatestPatch    *Story
	LatestPatchNew bool   // not shown to this player before
	Art            string // game art URL (Steam header) when available
	// Creators: this game's top creators and their links (Creators tab).
	Creators []Creator
	// VideosSeen: videos the sources returned for the game, any age (0:
	// AFKed follows no channel for it, or couldn't reach them this time).
	VideosSeen int
	// NewestVideo: the newest of those, for an honest empty Watch.
	NewestVideo time.Time
	// CreatorDays: the window the creators list covers (30, or 90 when
	// 30 days found fewer than 10).
	CreatorDays int
	// Resources: the game's toolkit (Resources page), filled by the app
	// from the bundled registry and the catalog. No network.
	Resources []resources.Resource
	Hero      string // wide banner art (Steam library hero)
	Logo      string // the game's official logo (transparent PNG)
	LogoAlt   string // the official brand logo, if Steam has no logo image
	// Unrecognised: AFKed doesn't know which game this is (not in the
	// catalog, no Steam identity, not picked by the player): the header
	// offers "Not the right game?".
	Unrecognised bool
	// Fix: the "Which game is this?" search (results come from the app).
	Fix FixSearch
	// HideReadTime: Settings › don't show "N new stories · M min read".
	HideReadTime bool
	// Rated: the player's "Was this useful?" answers (story ID -> +1/-1).
	Rated map[string]int8
	// Viewed: intelligence this player has already looked at (IDs as in
	// store.GameState.Viewed). Drives the tab indicators.
	Viewed map[string]bool
	// YouTubeTrending opens YouTube's own results for the game, most viewed
	// this week (a link, no scraping, no key): Media is never empty.
	YouTubeTrending string
	YouTubeGuides   string // "<game> guide", most viewed this month
	YouTubeMeta     string // "<game> best build/loadout", most viewed this month
	Profile         Profile
	Banner          *Banner // reserved ad slot; nil until a sponsor provider exists
	// TopVideos: the most-watched creator videos about the game this week
	// (seen or not), best first. The Media tab shows the top 3 large.
	TopVideos []Story
	// BeforeYouPlay: 3–5 highest-value takeaways (§5). TryToday: grounded
	// suggestions (§21). Mode: time-away adaptation (§24). StillOpen:
	// opportunities seen before that have not expired (§23).
	BeforeYouPlay []Takeaway
	TryToday      []TryIdea
	Mode          Mode
	StillOpen     []Story
	// v3 Priority 1: the AFKed Edge, Opportunity Radar, Don't Waste Your Time.
	Edge          *Edge
	Opportunities []Opportunity
	Warnings      []Warning
	// GameStatus: where the game stands (live service ended…), sourced.
	GameStatus *catalog.GameStatus
	Version    string
	// SincePatches: for returning players, every patch since they left.
	SincePatches []Story
	// Library: still-current Meta and Guides stories the player has seen
	// before (reference material; the tabs stay useful between patches).
	Library map[intel.Section][]Story
	// Announced: official posts from the last 45 days that aren't among
	// the stories (older than the time away), for Coming up only.
	Announced []Story
	// Reports: press reports from the last 7 days that name a holiday or
	// event, kept when already seen so Coming up doesn't lose its row once
	// the story has been read (QA v0.94.7-RC4: WoW Forever's "Winter Veil ·
	// reported by Game Rant" went when the RC3 pass had opened it).
	Reports  []Story
	AwayFrom time.Time // start of the time away (zero = unknown)
}

// Input gathers what Build needs.
type Input struct {
	GameKey        string
	GameName       string
	Items          []sources.Item
	Game           *store.GameState // nil on first launch
	Settings       store.Settings
	Clicks         map[sources.Category]int
	LastPlayedHint time.Time // from the launcher, if we have no history yet
	Now            time.Time
	Offline        bool // the refresh failed (FetchFailed)
	NoSources      bool
	Fetching       bool          // a refresh is in progress
	CachedAt       time.Time     // FetchedAt of the data in Items (zero = none)
	Sponsored      *sources.Item // optional; shown only alongside real stories
	Discover       []intel.Suggestion
	SteamAppID     int
	Profile        Profile
	// GameTerms / OtherGames: the cross-game quality gate (an item about
	// another game never appears; Phase 2 §21).
	GameTerms, OtherGames []string
	// Subreddits: for the locally generated Reddit links (link-out only).
	Subreddits []string
	// Communities: verified official community servers from the catalog.
	Communities []Link
	// MetaStats: permitted statistics for this game (nil when none).
	MetaStats *MetaStats
	// ClassBuilds: top players' builds for this exact edition (nil: none).
	ClassBuilds *ClassBuilds
	// Intel: this game's intelligence profile (nil: none).
	Intel *catalog.IntelProfile
	// PlayedEdition: the edition played, for a key without one (the
	// umbrella Call of Duty entry played as Black Ops 7).
	PlayedEdition string
	// IntelPrefs: the player's remembered mode and topic choices, and
	// which topics they open most (local only).
	IntelPrefs store.IntelPrefs
	// TabsSeen: when each of the game's tabs last had something
	// (GameState.TabsSeen; layout.TabHold keeps it for 7 days).
	TabsSeen map[string]time.Time
	// EntityIcons: official icons by entity name (nil: none).
	EntityIcons map[string]string
	// BrandLogo: the publisher's official logo for games without Steam art
	// (afked.ai/brand, exact edition only).
	BrandLogo string
	// Status: the game's curated state line (catalog.GameStatus), if any.
	Status *catalog.GameStatus
}

// Profile is the player as shown at the top of the briefing (local only).
type Profile struct {
	Name   string // launcher display name ("" = unknown)
	Avatar string // image URL (file:// for the local Steam avatar)
	Games  int    // games AFKed keeps up with on this PC
}

// Banner is a reserved, clearly labelled sponsor slot (master handoff:
// monetisation room). Nil = no space taken. No provider exists yet.
type Banner struct {
	Image, URL, Sponsor string
}

// Category weights follow the content hierarchy in docs/spec/brand-afked.md
// §5: important changes since last session (live server issues) > official
// updates/patch notes > events and opportunities > upcoming content >
// general news > sales. Meta/community/guide categories arrive with sources
// that provide them.
var weight = map[sources.Category]float64{
	sources.CatMaintenance: 100,
	sources.CatPatch:       90,
	sources.CatEvent:       60,
	sources.CatUpdate:      50,
	sources.CatNews:        40,
	sources.CatSale:        15,
	sources.CatMeta:        70,
	sources.CatGuide:       52,
	sources.CatVideo:       45,
}

// Score ranks one item for this player.
func Score(it sources.Item, clicks map[sources.Category]int, now time.Time) float64 {
	age := now.Sub(it.Published).Hours() / 24
	if age < 0 {
		age = 0
	}
	w := weight[it.Category]
	if it.Category == sources.CatMaintenance && age > 3 {
		w = 30 // old maintenance notices are no longer actionable
	}
	recency := 30 * math.Exp(-age/10) // strongly favour what is current
	affinity := math.Min(10, float64(clicks[it.Category])*2)
	trust := 0.0
	if it.Official {
		trust = 6 // official facts edge out opinions on the same topic
	}
	return w + recency + affinity + trust
}

// Build assembles a briefing. It never re-surfaces stories already shown to
// this player for this game (docs/spec/brand-afked.md §5: "Do not manufacture content or repeat
// irrelevant stories").
func Build(in Input) Briefing {
	lower := lowerWords(in.Items) // before any item is set aside: all the text fetched for the game
	// R29/R30: no item that promotes cheats or is adult content reaches
	// any tab, card or video list, on any game (QA v0.95.1-RC1, RC2).
	unsafe := map[string][]string{}
	if len(in.Items) > 0 {
		kept := make([]sources.Item, 0, len(in.Items))
		for _, it := range in.Items {
			if why := intel.Unsafe(it.Title, strings.TrimSpace(it.Channel+" "+it.Source)); why != "" {
				unsafe[why] = append(unsafe[why], it.Title)
				continue
			}
			kept = append(kept, it)
		}
		in.Items = kept
	}
	b := build(in)
	b.LowerWords = lower
	if len(unsafe) > 0 {
		if b.Dropped == nil {
			b.Dropped = map[string]int{}
		}
		if b.Examples == nil {
			b.Examples = map[string][]string{}
		}
		for why, ts := range unsafe {
			b.Dropped[why] += len(ts)
			b.Examples[why] = append(b.Examples[why], ts...)
		}
	}
	// Text arrives escaped from some feeds ("&#39;" ARC Raiders and FO4,
	// "&amp;" Marvel Rivals; v0.92 QA RC9, 2026-12-15): decode every shown
	// field once, here.
	for _, list := range [][]Story{b.Stories, b.TopVideos, b.StillOpen, b.SincePatches} {
		for i := range list {
			unescapeStory(&list[i])
		}
	}
	for _, lib := range b.Library {
		for i := range lib {
			unescapeStory(&lib[i])
		}
	}
	if b.LatestPatch != nil {
		unescapeStory(b.LatestPatch)
	}
	saidOnce(&b)
	// An event that has happened is shown on no tab (LEARNED_RULES R4,
	// 2026-12-15, B29/B84: CS2 "Playoffs at the PGL Major" in Events after
	// the final, Hearthstone's "Starts Tomorrow!" video in Watch six days
	// on, Cities: Skylines' "free until the 16th of November"). The card
	// checked this; the tabs didn't.
	{
		live := b.Stories[:0]
		for _, s := range b.Stories {
			if Expired(s, in.Now) {
				b.Dropped["event already happened"]++
				b.Examples["event already happened"] = append(b.Examples["event already happened"], s.Title)
				continue
			}
			live = append(live, s)
		}
		b.Stories = live
	}
	// A patch that "Launches Today!" three weeks ago is still the patch;
	// the "Today!" isn't (Terraria 1.4.6, 2026-12-15). Here, so every
	// path (recap, archive, backfill) is covered.
	for i := range b.Stories {
		b.Stories[i].Title = StaleWords(b.Stories[i].Title, b.Stories[i].Published, in.Now)
	}
	if b.LatestPatch != nil {
		b.LatestPatch.Title = StaleWords(b.LatestPatch.Title, b.LatestPatch.Published, in.Now)
	}
	return b
}

// channelBoilerplate: video descriptions a channel repeats on two or more
// videos (key: source + description), for a channel that has also posted a
// video whose title names another game. A channel that only covers this
// game keeps its stock description as a sign (TenZ's and tarik's VALORANT
// clips, "hush gamer", stay); one that has moved on doesn't (Pestily's
// "…PLAYED POE2" beside "Rank 91 | Sorc Varashta Build" on Tarkov).
func channelBoilerplate(items []sources.Item, terms, other []string) map[string]bool {
	var plain []string
	for _, o := range other {
		if strings.HasPrefix(o, sources.SiblingMark) || strings.HasPrefix(o, sources.OwnMark) {
			continue
		}
		// A name that can't be an ordinary word: two words or more, a
		// digit, or capitals (POE2, Path of Exile 2, EFT). "Squad" and
		// "Rust" in "Solo vs Squad" say nothing (QA replay v0.94.8).
		if strings.Contains(o, " ") || strings.ContainsAny(o, "0123456789") || len(o) >= 3 && strings.ToUpper(o) == o {
			plain = append(plain, o)
		}
	}
	movedOn := map[string]bool{}
	for _, it := range items {
		if it.Kind == "video" && sources.MentionsAny(it.Title, plain) && !sources.MentionsAny(it.Title, terms) {
			movedOn[it.Source] = true
		}
	}
	n := map[string]int{}
	for _, it := range items {
		if it.Kind == "video" && movedOn[it.Source] && strings.TrimSpace(it.Summary) != "" {
			n[it.Source+"\x00"+it.Summary]++
		}
	}
	out := map[string]bool{}
	for k, c := range n {
		if c >= 2 {
			out[k] = true
		}
	}
	return out
}

// newestPerURL: a living post (Blizzard's WoW: Forever hotfixes keep one
// article URL, retitled each day) is the newest version only. Older copies
// (an earlier fetch, a feed's stale CDN copy) leave the briefing (QA
// v0.94.5: the card led with "Hotfixes - December 15" while the December
// 16 version of the same article was in the cache).
func newestPerURL(items []sources.Item, shown map[string]int64) []sources.Item {
	newest := map[string]time.Time{}
	for _, it := range items {
		if k := LivingPostKey(it); k != "" {
			if t, ok := newest[k]; !ok || it.Published.After(t) {
				newest[k] = it.Published
			}
		}
	}
	// Copies of one post (the same key, published within rewriteGap of the
	// newest) become one item: the richest copy's content, the newest
	// date, and an ID the player has already seen if any copy was seen.
	// QA v0.94.6-RC2: WoW Forever's Dec 16 hotfixes came twice, once
	// without the notes (Blizzard's list) and once with them (the article);
	// the bare copy won and the card fell back to Dec 15.
	best := map[string]int{}
	out := items[:0:0]
	for _, it := range items {
		k := LivingPostKey(it)
		if k != "" {
			if t := newest[k]; it.Published.Before(t.Add(-rewriteGap)) {
				continue // an older version of a rewritten post
			}
		}
		// The same post reached through two addresses (Blizzard's site
		// list /news/… and the article /en-us/article/…): same headline,
		// same day, same publisher.
		tk := ""
		if !it.Undated && !it.Published.IsZero() && it.Title != "" {
			tk = "t:" + it.Publisher + "|" + normTitle(it.Title) + "|" + it.Published.UTC().Format("2006-01-02")
		}
		if j, ok := best[tk]; tk != "" && ok {
			best[k] = j
		} else if j, ok := best[k]; k != "" && ok && tk != "" {
			best[tk] = j
		}
		if k == "" {
			k = tk
		}
		if k == "" {
			out = append(out, it)
			continue
		}
		j, ok := best[k]
		if !ok {
			best[k] = len(out)
			if tk != "" {
				best[tk] = len(out)
			}
			out = append(out, it)
			continue
		}
		cur := out[j]
		rich, other := cur, it
		if richness(it) > richness(cur) {
			rich, other = it, cur
		}
		if rich.Published.Before(other.Published) {
			rich.Published = other.Published
		}
		if _, seen := shown[rich.ID]; !seen {
			if _, otherSeen := shown[other.ID]; otherSeen {
				rich.ID = other.ID
			}
		}
		out[j] = rich
	}
	return out
}

// rewriteGap: copies of one address dated further apart than this are
// different versions of a rewritten post; closer, the same post.
const rewriteGap = 6 * time.Hour

// richness: how much a copy of a post says.
func richness(it sources.Item) int {
	n := 0
	for _, h := range it.Highlights {
		n += 100 + len(h)
	}
	return n + len(it.Summary)
}

// LivingPostKey: one post a site keeps rewriting under the same address
// and nearly the same title (Blizzard's "WoW: Forever Hotfixes - December
// 15" became "… December 16" at the same URL, QA v0.94.5): the URL and
// the title's first three words. "" for an undated item or one with no URL,
// so different stories that share a listing page never collapse.
func LivingPostKey(it sources.Item) string {
	if it.URL == "" || it.Undated || it.Published.IsZero() {
		return ""
	}
	var w []string
	for _, f := range strings.FieldsFunc(strings.ToLower(it.Title), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if w = append(w, f); len(w) == 3 {
			break
		}
	}
	addr := it.URL
	// A site that names the post by a number and its slug by the day
	// (Blizzard: /news/24315281/wow-forever-hotfixes-december-16-2026,
	// the same article as …/article/24315281/…-december-15-2026, whose old
	// slugs now show today's notes; QA v0.94.6-RC2) keys on the number.
	if m := rePostNumber.FindAllStringSubmatch(urlPath(it.URL), -1); len(m) > 0 {
		addr = "post:" + it.Publisher + ":" + m[len(m)-1][1]
	}
	return addr + "\x00" + strings.Join(w, " ")
}

// rePostNumber: a path segment that is a post's number (6+ digits).
var rePostNumber = regexp.MustCompile(`/(\d{6,})(?:/|$)`)

// urlPath: the path of a URL ("" when it doesn't parse).
func urlPath(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return ""
	}
	return p.Path
}

func build(in Input) Briefing {
	// Text cached before a cleaning fix still shows clean (founder,
	// 2026-12-14: "Winterspring Blood Sample ()" in a stored highlight).
	var undated []string
	var shown map[string]int64
	if in.Game != nil {
		shown = in.Game.Shown
	}
	in.Items = newestPerURL(capGeneralSites(in.Items, in.Now), shown)
	if len(in.Items) > 0 {
		items := make([]sources.Item, 0, len(in.Items))
		for _, it := range in.Items {
			if reCaption.MatchString(it.Title) {
				continue // a social caption, no news (audit v0.86: "Ditto, we were thinking about playing…")
			}
			if reBrag.MatchString(it.Title) && !reBragUseful.MatchString(it.Title) {
				continue // a player-count brag, nothing to act on (audit v0.86 AH1: "958,000 Concurrent Players!")
			}
			if it.Role == "dev" && reBuilderPost.MatchString(it.Title) && !rePlayerFacing.MatchString(it.Title) {
				continue // for the people who make games, not who play them (B68: Roblox DevForum "Open Cloud Memory Stores: Hash Map")
			}
			// Real publish dates only (content audit 2026-12-14 P0-1): a
			// page without dates was stamped "first seen", so a September
			// Hearthstone patch read "Released 8h ago". A headline's
			// "[Updated 9/29/2026]" is a date; anything else undated is
			// never new and never shown as news.
			if it.Undated {
				if d := sources.UpdatedPrefixDate(it.Title); !d.IsZero() {
					it.Published, it.Undated = d, false
				} else {
					undated = append(undated, it.Title)
					continue
				}
			}
			it.Short = sources.IsShortRaw(it) // before the hashtags go
			// A developer's or publisher's channel that isn't named after
			// the game speaks for more than one: its videos must be about
			// this one, as creators' must (QA v0.95.2-RC4: Hello Games'
			// Stage Fright trailers listed as "2 current videos about No
			// Man's Sky").
			if offVideoOtherGame(it, in.GameTerms) || otherEdition(it, in.GameName, in.GameTerms) {
				continue
			}
			named := len(in.GameTerms) > 0 && sources.MentionsAny(it.Title, in.GameTerms)
			it.Title, it.Summary = sources.TidyCaps(sources.TidyBrackets(sources.TidyMarkers(it.Title))), sources.TidyBrackets(sources.TidyMarkers(it.Summary))
			if len(it.Highlights) > 0 {
				hl := make([]string, len(it.Highlights))
				for k, h := range it.Highlights {
					hl[k] = sources.TidyMarkers(h)
				}
				it.Highlights = hl
			}
			it.Title = TidyHeadline(it.Title, in.GameName)
			if named && !sources.MentionsAny(it.Title, in.GameTerms) {
				it.NamedGame = true
			}
			it.Summary = StripPromo(it.Summary)
			if strings.EqualFold(strings.TrimSpace(it.Summary), "null") {
				it.Summary = "" // a feed's empty field, as text
			}
			if len(it.Highlights) > 0 {
				hl := make([]string, 0, len(it.Highlights))
				for _, h := range it.Highlights {
					if sources.NavLine(h) || reBrokenSentence.MatchString(h) {
						continue // the site's menu, or half a sentence
					}
					hl = append(hl, sources.EndCleanly(sources.TidyBrackets(h)))
				}
				it.Highlights = sources.MergeBeforeNow(hl)
			}
			items = append(items, it)
		}
		in.Items = items
	}
	b := Briefing{GameKey: in.GameKey, GameName: in.GameName, Generated: in.Now, Offline: in.Offline, NoSources: in.NoSources, CachedAt: in.CachedAt}

	var lastPlayed time.Time
	firstTime := in.Game == nil || in.Game.Launches == 0
	if in.Game != nil && !in.Game.LastEnd.IsZero() {
		lastPlayed = in.Game.LastEnd
	} else if !in.LastPlayedHint.IsZero() {
		lastPlayed = in.LastPlayedHint
	}
	// Never briefed with stories yet: the real time away is the launcher's
	// last-played time from before AFKed, not AFKed's own recent sessions.
	if in.Game != nil && !in.Game.AwaySince.IsZero() && len(in.Game.Shown) == 0 &&
		(lastPlayed.IsZero() || in.Game.AwaySince.Before(lastPlayed)) {
		lastPlayed = in.Game.AwaySince
	}
	b.Headline = Headline
	b.AwayFrom = lastPlayed
	if !lastPlayed.IsZero() {
		b.Headline = HeadlinePrefix + AwayFor(lastPlayed, in.Now)
	}

	// "While you were AFK" window: everything since the player's last
	// session (ours, or the launcher's last-played time on the first
	// briefing), at least the recent lookback and at most a year back.
	// Stories already shown are excluded separately, so nothing repeats.
	// (Fixed after the first real run: a first launch only looked back 30
	// days, so a player returning after months saw "All caught up".)
	recent := in.Settings.FirstRunLookbackD
	if !firstTime {
		recent = 90
	}
	cutoff := in.Now.AddDate(0, 0, -recent)
	if !lastPlayed.IsZero() && lastPlayed.Before(cutoff) {
		cutoff = lastPlayed.Add(-24 * time.Hour) // include news from the day they last played
	}
	if floor := in.Now.AddDate(-1, 0, 0); cutoff.Before(floor) {
		cutoff = floor
	}

	seenTitle := map[string]bool{}
	srcSet := map[string]bool{}
	var fresh []sources.Item
	var earlierCands []sources.Item // eligible to fill a thin briefing (seen / before the time away)
	reach := archiveMax
	b.Dropped, b.Examples = map[string]int{}, map[string][]string{}
	drop := func(r, t string) {
		b.Dropped[r]++
		if len(b.Examples[r]) < 3 {
			b.Examples[r] = append(b.Examples[r], t)
		}
	}
	for _, t := range undated {
		drop("no publish date", t)
	}
	// Founder Cost Mandate §9: no Reddit content without authorization.
	{
		kept := make([]sources.Item, 0, len(in.Items))
		for _, it := range in.Items {
			if isRedditItem(it) {
				drop("Reddit (link-out only)", it.Title)
				continue
			}
			kept = append(kept, it)
		}
		in.Items = kept
	}
	b.RedditLinks = RedditLinks(in.Subreddits, in.GameName)
	b.Communities = communityLinks(in)
	b.MetaStats = in.MetaStats
	b.ClassBuilds = in.ClassBuilds
	b.EntityIcons = in.EntityIcons
	// Quality gate: content about another game never reaches any section.
	if len(in.GameTerms) > 0 {
		kept := make([]sources.Item, 0, len(in.Items))
		boiler := channelBoilerplate(in.Items, in.GameTerms, in.OtherGames)
		for _, it := range in.Items {
			judged := it
			if boiler[it.Source+"\x00"+it.Summary] && !(in.Intel != nil && sources.MentionsAny(it.Title, in.Intel.Terms)) {
				// The channel's stock description ("#tarkov #eft … Maps
				// Of Tarkov") says nothing about this video: its title
				// decides, by the game's name or its own vocabulary ("Set
				// 19 Is Here", "Reroll Masterclass" on TFT; QA v0.94.5:
				// Pestily's Path of Exile 2 streams on Tarkov's Watch).
				judged.Summary = ""
			}
			if sources.AboutAnotherGame(judged, in.GameTerms, in.OtherGames) || sources.OtherInstallment(it.Title, in.GameName) {
				drop("about another game", it.Title)
				continue
			}
			kept = append(kept, it)
		}
		in.Items = kept
	}
	if len(in.GameTerms) == 0 { // the installment rule needs no catalog terms
		kept := make([]sources.Item, 0, len(in.Items))
		for _, it := range in.Items {
			if sources.OtherInstallment(it.Title, in.GameName) {
				drop("about another game", it.Title)
				continue
			}
			kept = append(kept, it)
		}
		in.Items = kept
	}
	evergreen := in.Now.AddDate(0, 0, -30)
	for _, it := range in.Items {
		cut := cutoff
		switch intel.Classify(it) {
		case intel.Meta, intel.Guides, intel.Discoveries:
			// What's dominating, guides and discoveries stay useful for weeks:
			// show what matters now, however short the time away (§24).
			if evergreen.Before(cut) {
				cut = evergreen
			}
		}
		if it.Published.Before(cut) || it.Published.After(in.Now.Add(24*time.Hour)) {
			drop("outside the time away", it.Title)
			// Any game, not only quiet ones (founder, 2026-12-10: Destiny 2
			// said there was nothing; "we need to see whats new from when…
			// last changes it published"). backfill takes the newest first.
			if it.Published.After(in.Now.Add(-reach)) && !it.Published.After(in.Now.Add(24*time.Hour)) {
				earlierCands = append(earlierCands, it)
			}
			continue
		}
		if in.Game != nil {
			if _, shown := in.Game.Shown[it.ID]; shown {
				drop("already seen", it.Title)
				// Seen: three weeks at most, except a quiet game, whose
				// history fills the screen (dated, never presented as new).
				if it.Published.After(in.Now.Add(-reach)) {
					earlierCands = append(earlierCands, it)
				}
				continue
			}
		}
		if on, ok := in.Settings.Categories[it.Category]; ok && !on {
			drop("category switched off", it.Title)
			continue
		}
		// Duplicates: same original link, or the same headline on the same
		// day. Publishers reuse headlines ("Counter-Strike 2 Update" for
		// every patch), so a headline alone is not a duplicate.
		nt := normTitle(it.Title) + "|" + it.Published.UTC().Format("2006-01-02")
		cu := canonicalURL(it.URL)
		if seenTitle[nt] || (cu != "" && seenTitle["url:"+cu]) {
			drop("duplicate link/headline", it.Title)
			continue
		}
		seenTitle[nt] = true
		if cu != "" {
			seenTitle["url:"+cu] = true
		}
		fresh = append(fresh, it)
		srcSet[it.Source] = true
	}
	var st intel.Stats
	b.Stories, st = analyzeStats(fresh, in)
	// What the news check dropped for its age is still history: a quiet
	// game's latest official word stays available to backfill (labelled
	// Earlier; backfill skips anything already shown).
	earlierCands = append(earlierCands, fresh...)
	b.Stories = append(b.Stories, backfill(in, earlierCands, b.Stories, 8)...)
	for r, n := range st.Dropped {
		b.Dropped[r] += n
		b.Examples[r] = append(b.Examples[r], st.Examples[r]...)
	}
	b.Discover = in.Discover
	b.Art = sources.SteamHeader(in.SteamAppID)
	b.Hero = sources.SteamHero(in.SteamAppID)
	b.Logo, b.LogoAlt = sources.SteamLogo(in.SteamAppID), in.BrandLogo
	if b.Logo == "" {
		b.Logo, b.LogoAlt = in.BrandLogo, ""
	}
	b.YouTubeTrending = YouTubeTrendingURL(in.GameName)
	b.YouTubeGuides = youtubeSearch(in.GameName+" guide", "CAMSAggE")
	b.YouTubeMeta = youtubeSearch(in.GameName+" best build loadout meta", "CAMSAggE")
	b.Profile = in.Profile
	b.LatestPatch, b.LatestPatchNew = latestPatch(in)
	b.TopVideos = topVideos(in, b.Stories)
	vk := b.TopVideos[:0]
	for _, v := range b.TopVideos {
		if !otherInSeries(in.GameName, v.Title) {
			vk = append(vk, v) // the GTA VI trailer isn't GTA V's Worth Watching
		}
	}
	b.TopVideos = oneEpisodePerSeries(vk)
	b.Library = library(in, b.Stories)
	b.Announced = announced(in, b.Stories)
	b.Reports = eventReports(in, b.Stories)
	if lib := b.Library[intel.Meta]; len(lib) > 0 {
		keep := lib[:0]
		for _, s := range lib {
			if !GeneralSite(s) {
				keep = append(keep, s)
			}
		}
		b.Library[intel.Meta] = keep
	}
	b.Mode = modeFor(b.AwayFrom, in.Now)
	b.StillOpen = stillOpen(in, b.Stories)
	if b.Mode == ModeReturning {
		b.SincePatches = sincePatches(in, b.AwayFrom)
	}
	// Another game of the series is another game (tester P1, 2026-12-13:
	// GTA 6 rumours filled GTA V's briefing): out of every surface and
	// every count, not only the catch-up.
	keep := b.Stories[:0]
	for _, st := range b.Stories {
		if !otherInSeries(in.GameName, st.Title) {
			keep = append(keep, st)
		}
	}
	b.Stories = keep
	b.Stories = mergeRelated(b.Stories, in.GameName)
	b.Stories = foldRepeats(b.Stories, b.LatestPatch, in.GameName) // the same change is said once
	b.Stories = dropSuperseded(b.Stories, in.GameName, func(t string) {
		b.Dropped["superseded by its launch"]++
		b.Examples["superseded by its launch"] = append(b.Examples["superseded by its launch"], t)
	})
	b.Stories = sameEvent(b.Stories, in.GameName) // one event, one row
	for i := range b.Stories {
		linkRelated(&b.Stories[i], in.Items, in.GameName)
	}
	// One clean-up pass over everything a surface can show (audit
	// 2026-12-14 rule 9: OW2's "7:03 WIRETAP" chapter times reached the
	// topic rows, which skipped the sanitizer).
	cleanStories(b.Stories)
	cleanStories(b.TopVideos)
	for k := range b.Library {
		cleanStories(b.Library[k])
	}
	if b.LatestPatch != nil {
		one := []Story{*b.LatestPatch}
		cleanStories(one)
		*b.LatestPatch = one[0]
	}
	cleanStories(b.SincePatches)
	b.Intel, b.IntelPrefs, b.TabsSeen = in.Intel, in.IntelPrefs, in.TabsSeen
	if in.Intel != nil && in.Intel.Pins != nil && in.Intel.Pins.Filter {
		// The titles in effect: the player's choice, else what the install
		// plays (audit 2026-12-14 P0-3; the chips show these).
		ed := in.PlayedEdition
		if _, e := catalog.SplitKey(in.GameKey); e != "" {
			ed = e
		}
		b.Titles = in.Intel.Pins.Chosen(in.IntelPrefs.Pins, ed)
		b.TitleFirst = in.Intel.Pins.Defaults[ed]
	}
	b.GameStatus = in.Status
	tagIntel(b.Stories, in.Intel, in.IntelPrefs.Reveal)
	for k := range b.Library {
		tagIntel(b.Library[k], in.Intel, in.IntelPrefs.Reveal)
	}
	b.Version = VersionOf(b)
	b.Edge = pickEdge(b, in.Now)
	b.Opportunities = opportunities(b, in.Now)
	b.Warnings = warnings(b, in, in.Now)
	b.BeforeYouPlay = beforeYouPlay(b, in.Now)
	b.TryToday = tryToday(b, in.Now)
	// A new patch also stays in Stories (it is news); the layout shows it
	// once, on its pinned card (Briefing.IsLatestPatch).
	// One sponsored card at most, only in a real briefing (never in the
	// compact caught-up state, never as the first item).
	if in.Sponsored != nil && in.Settings.ShowSponsored && len(b.Stories) > 0 {
		sp := Story{Item: *in.Sponsored, Sponsored: true}
		sp.Category = sources.CatSponsored
		pos := SponsorSlot
		if pos > len(b.Stories) {
			pos = len(b.Stories)
		}
		b.Stories = append(b.Stories[:pos], append([]Story{sp}, b.Stories[pos:]...)...)
	}
	b.Creators, b.CreatorDays = creators(in, b) // after the sponsored slot: story indices are final
	for _, it := range in.Items {
		if it.Kind == "video" || it.Category == sources.CatVideo {
			b.VideosSeen++
			if it.Published.After(b.NewestVideo) && !it.Published.After(in.Now.Add(time.Hour)) {
				b.NewestVideo = it.Published
			}
		}
	}
	for s := range srcSet {
		b.Sources = append(b.Sources, s)
	}
	sort.Strings(b.Sources)

	news := b.NewsCount()
	haveData := !in.CachedAt.IsZero()
	// Founder (2026-12-06): "I need to know relevant info now". When nothing
	// is new since the last session, show what still matters (recent, still
	// relevant, even if already seen) instead of an empty "all caught up".
	// Offline with a saved briefing: show it (v0.71 P0.3 READY_STALE), with
	// one banner saying it's saved; never an empty "Couldn't check".
	if news == 0 && haveData && !in.NoSources {
		b.Stories = recap(in)
		b.Stories = append(b.Stories, backfill(in, earlierCands, b.Stories, 8)...)
		if len(b.Stories) > 0 {
			b.Recap = true
			news = b.NewsCount()
		}
	}
	// The developer's latest word stays until a newer one replaces it
	// (founder via QA, 2026-12-18): official posts leave after 14 days as
	// a rule, but when none is left on the page, its most recent official
	// post stays, dated (labelled Earlier, never new).
	if len(b.Stories) > 0 && !hasOfficial(b) {
		var official []sources.Item
		for _, it := range earlierCands {
			if it.Official && it.Category != sources.CatSponsored && !intel.JunkHeadline(it.Title) {
				official = append(official, it)
			}
		}
		b.Stories = append(b.Stories, backfill(in, official, b.Stories, len(b.Stories)+1)...)
	}
	// The game's last patch post stays for the Latest patch card, however
	// many new stories arrive (QA v0.94.8-RC2 check: three new videos took
	// the backfill's places and The Last of Us Part I's "Latest patch · Jan
	// 24, 2025" became "No patch feed"; the same for New World, Horizon
	// Forbidden West, God of War Ragnarök, Celeste).
	// The newest one: the history sample showed TLOU's v1.1.4 (Jan 2025)
	// while v1.1.5 (Jul 2025) was its last patch.
	// Only a post the card would show, by TopPatch's own test: Lethal
	// Company's newest posts ("Version 80 Beta!", "Version 80 - The
	// Blooming Update") aren't, so its card lost "V72 Bug fix patch" once
	// three videos came (CI RC3, R21).
	var newest []sources.Item
	for _, it := range earlierCands {
		if !it.Official || it.Category != sources.CatPatch && it.Category != sources.CatUpdate && !NamedUpdate(it, in.GameName) || intel.JunkHeadline(it.Title) || len(newest) > 0 && !it.Published.After(newest[0].Published) {
			continue
		}
		if cardable(Story{Item: it}, in.GameName) {
			newest = []sources.Item{it}
		}
	}
	onPage := false
	for _, st := range b.Stories {
		if st.Official && cardable(st, in.GameName) && len(newest) > 0 && !st.Published.Before(newest[0].Published) {
			onPage = true
		}
	}
	if len(b.Stories) > 0 && len(newest) > 0 && !onPage {
		b.Stories = append(b.Stories, backfill(in, newest, b.Stories, len(b.Stories)+1)...)
	}
	for _, t := range b.BeforeYouPlay {
		b.BigPicture = append(b.BigPicture, t.Text)
	}
	switch {
	case b.Recap && in.Offline:
		b.State = StateCached // saved briefing; the check failed
	case b.Recap && in.Fetching:
		b.State = StateRefreshing // cached current state, shown at once while checking
	case b.Recap:
		b.State = StateCaughtUp
	case in.NoSources:
		b.State = StateNoSource
	case news > 0 && in.Offline:
		b.State = StateCached
	case news > 0 && in.Fetching:
		b.State = StateRefreshing
	case news > 0:
		b.State = StateFresh
	case in.Fetching:
		b.State = StateLoading
	case in.Offline:
		b.State = StateUnavailable // every source failed and nothing is saved
	case !haveData:
		// Not checked yet (v0.71 P0.3: "Couldn't check" flashed on a cold
		// start before the first fetch began): checking, never an error.
		b.State = StateLoading
	default:
		b.State = StateCaughtUp
	}
	if news == 0 && !b.Recap {
		// No ad without real stories (ADR-0006).
		b.Stories = nil
	}
	b.CaughtUp = b.State == StateCaughtUp && !b.Recap
	// A quiet game's history (nothing in the last two months): still
	// honestly "all caught up", with the dated history below it.
	archive := b.Recap && len(b.Stories) > 0
	for _, st := range b.Stories {
		archive = archive && st.Older
	}
	if archive {
		b.Archive, b.CaughtUp = true, b.State == StateCaughtUp
		b.LatestPatchNew = false // history, never NEW
	}
	if b.Recap {
		b.Subtitle = SubtitleRecap
		if archive {
			b.Subtitle = SubtitleArchive
		}
		if b.State == StateCached {
			b.Subtitle = fmt.Sprintf(SubtitleStale, Ago(in.CachedAt, in.Now))
			b.Status, b.Complete = "", false
			return b
		}
		b.Status = RecapStatus
		b.Complete = true
		if in.Fetching {
			// Honest: never "Update Complete" before the check finishes.
			b.Status, b.Complete = "Checking for updates…", false
		}
		return b
	}
	switch b.State {
	case StateNoSource:
		name := ShortName(in.GameName)
		if name == "" {
			name = "this game"
		}
		b.Subtitle = fmt.Sprintf(SubtitleNoSourceFor, name)
	case StateCaughtUp:
		b.Subtitle = SubtitleCaughtUp
		name := ShortName(in.GameName)
		if name == "" {
			name = "this game"
		}
		switch {
		case len(b.Stories) == 0 && b.LatestPatch == nil && b.Dropped["about another game"] > 0:
			// Every post was about another game (QA v0.94.7 RC2 check: Slay
			// the Spire's Steam feed is Mega Crit's newsletter about Slay
			// the Spire 2): say so, not a bare "All caught up".
			b.Subtitle = fmt.Sprintf(SubtitleOtherGames, Possessive(name))
		case len(in.Items) == 0:
			// The check worked and its sources had nothing at all: say
			// that, not just "caught up" over a blank page (audit
			// 2026-12-14 P1-5, TFT and Hearthstone).
			b.Subtitle = fmt.Sprintf(SubtitleQuietFor, Possessive(name))
		}
		b.Complete = true
	case StateLoading:
		b.Subtitle = SubtitleLoading
		b.Status = "Checking for updates…"
	case StateUnavailable:
		b.Subtitle = SubtitleFailed
		if haveData {
			b.Status = "Last checked " + Ago(in.CachedAt, in.Now)
		}
	default:
		if firstTime && lastPlayed.IsZero() {
			b.Subtitle = SubtitleFirst
		} else {
			b.Subtitle = SubtitleNews
		}
		switch b.State {
		case StateFresh:
			b.Status = plural(news, "new update")
			b.Complete = true
		case StateRefreshing:
			b.Status = "Saved " + Ago(in.CachedAt, in.Now) + " · checking for more"
		case StateCached:
			b.Status = "Saved " + Ago(in.CachedAt, in.Now) + " · " + strings.TrimSuffix(OfflineNote, ".")
		}
	}
	return b
}

// MarkShown records the briefing's stories as seen for this game.
func MarkShown(g *store.GameState, b Briefing, now time.Time) {
	if g.Shown == nil {
		g.Shown = map[string]int64{}
	}
	stories := b.Stories
	if b.LatestPatch != nil {
		stories = append(append([]Story(nil), stories...), *b.LatestPatch)
	}
	for _, s := range stories {
		if s.Sponsored {
			continue // ads are frequency-capped separately
		}
		ids := s.MemberIDs
		if len(ids) == 0 {
			ids = []string{s.ID}
		}
		_ = ids
		for _, id := range ids {
			if _, ok := g.Shown[id]; !ok {
				g.Shown[id] = now.Unix()
			}
		}
	}
}

// canonicalURL drops scheme, "www.", query, fragment and trailing slash so
// the same article linked two ways dedupes.
func canonicalURL(u string) string {
	u = strings.ToLower(strings.TrimSpace(u))
	for _, p := range []string{"https://", "http://"} {
		u = strings.TrimPrefix(u, p)
	}
	u = strings.TrimPrefix(u, "www.")
	u = strings.TrimPrefix(u, "m.")
	if i := strings.IndexByte(u, '#'); i >= 0 {
		u = u[:i]
	}
	// Keep the parameters that name the page itself (YouTube's ?v=, a
	// blog's ?p=, a forum's ?id=): every YouTube video is "youtube.com/
	// watch", so dropping them made all of a game's videos one duplicate.
	if i := strings.IndexByte(u, '?'); i >= 0 {
		q, keep := u[i+1:], ""
		for _, kv := range strings.Split(q, "&") {
			if k, _, _ := strings.Cut(kv, "="); k == "v" || k == "p" || k == "id" {
				keep += "&" + kv
			}
		}
		u = strings.TrimRight(u[:i], "/")
		if keep != "" {
			return u + "?" + keep[1:]
		}
		return u
	}
	return strings.TrimRight(u, "/")
}

func normTitle(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// AwayFor describes time since the last session for the overlay headline:
// "Since your last session", "Since yesterday", "3 days", "2 weeks",
// "4 months", "1 year".
func AwayFor(last, now time.Time) string {
	d := now.Sub(last)
	days := int(d.Hours() / 24)
	plural := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit
		}
		return fmt.Sprintf("%d %ss", n, unit)
	}
	switch {
	case d < 24*time.Hour:
		return "Since your last session"
	case d < 48*time.Hour:
		return "Since yesterday"
	case days < 14:
		return plural(days, "day")
	case days < 60:
		return plural(days/7, "week")
	case days < 365:
		return plural(days/30, "month")
	default:
		return plural(days/365, "year")
	}
}

// Ago formats a past time compactly: "just now", "5m ago", "3h ago",
// "yesterday", "4 days ago", "Nov 28", "Nov 28, 2025".
func Ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < 0:
		return "upcoming"
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "yesterday"
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
	case t.Year() == now.Year():
		return t.Format("Jan 2")
	default:
		return t.Format("Jan 2, 2006")
	}
}

// recap: the last two weeks of still-relevant stories, seen or not.
func recap(in Input) []Story {
	cutoff := in.Now.AddDate(0, 0, -14)
	seen := map[string]bool{}
	var items []sources.Item
	for _, it := range in.Items {
		if it.Published.Before(cutoff) || it.Published.After(in.Now.Add(24*time.Hour)) {
			continue
		}
		if on, ok := in.Settings.Categories[it.Category]; ok && !on {
			continue
		}
		k := normTitle(it.Title) + "|" + it.Published.UTC().Format("2006-01-02")
		if seen[k] {
			continue
		}
		seen[k] = true
		items = append(items, it)
	}
	// Not a re-run of the feed (founder: "avoid repeating information"):
	// only the current state of the game — latest update, current meta,
	// running events — one story each.
	var out []Story
	per := map[intel.Section]bool{}
	for _, s := range analyze(items, in) {
		switch s.Section {
		case intel.Updates, intel.Meta, intel.Events:
			if !per[s.Section] {
				per[s.Section] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// sectionOf maps the old category click signal onto sections.
func sectionOf(c sources.Category) intel.Section {
	switch c {
	case sources.CatPatch, sources.CatMaintenance:
		return intel.Updates
	case sources.CatMeta:
		return intel.Meta
	case sources.CatGuide:
		return intel.Guides
	case sources.CatEvent, sources.CatSale:
		return intel.Events
	case sources.CatVideo:
		return intel.Viral
	}
	return intel.Dev
}

// analyze runs the intelligence engine and converts its stories.
func analyze(items []sources.Item, in Input) []Story {
	s, _ := analyzeStats(items, in)
	return s
}

// analyzeHistory: history for a quiet screen (backfill), dropped only
// when it's over, not for its age (intel.AnalyzeHistory).
func analyzeHistory(items []sources.Item, in Input) []Story {
	s, _ := analyzeWith(items, in, intel.AnalyzeHistory)
	return s
}

func analyzeStats(items []sources.Item, in Input) ([]Story, intel.Stats) {
	return analyzeWith(items, in, intel.AnalyzeStats)
}

func analyzeWith(items []sources.Item, in Input, run func([]sources.Item, map[intel.Section]int, time.Time) ([]intel.Story, intel.Stats)) ([]Story, intel.Stats) {
	clicks := map[intel.Section]int{}
	for c, n := range in.Clicks {
		clicks[sectionOf(c)] += n
	}
	var out []Story
	stories, stats := run(items, clicks, in.Now)
	for _, st := range stories {
		if st.Section == intel.Health && intel.StaleNotice(st.Lead.Title, st.Lead.Summary, st.Lead.Published, st.Ends, in.Now) {
			continue // the maintenance has passed: no longer worth a heads-up
		}
		s := Story{Item: st.Lead, Score: st.Score, Section: st.Section, Confidence: st.Confidence,
			Sources: st.Sources, Facts: st.Facts, Ends: st.Ends, MemberIDs: st.IDs(),
			Claim: st.Claim, Value: st.Value, Velocity: st.Velocity, Evidence: st.Evidence}
		s.Highlight = (st.Section == intel.Updates && st.Lead.Category == sources.CatPatch) ||
			(st.Section == intel.Health && in.Now.Sub(st.Lead.Published) < 72*time.Hour)
		out = append(out, s)
		if len(out) == MaxStories {
			break
		}
	}
	return out, stats
}

// bigPicture: the most important takeaways across sections (at most two
// per section so one busy section can't crowd out the rest).
func bigPicture(stories []Story) []string {
	var out []string
	per := map[intel.Section]int{}
	seen := map[string]bool{}
	for _, s := range stories {
		if s.Sponsored || len(out) >= 5 || per[s.Section] >= 2 || s.Section == intel.Media || s.Section == intel.Viral {
			continue
		}
		line := s.Line()
		if k := strings.ToLower(line); !seen[k] {
			seen[k] = true
			per[s.Section]++
			out = append(out, line)
		}
	}
	return out
}

// EndsIn is "Ends in 3 days" when the source states an end date.
func (s Story) EndsIn(now time.Time) string {
	return intel.Story{Ends: s.Ends}.EndsIn(now)
}

// latestPatch finds the most recent patch notes for the game in everything
// cached (seen or not, up to a year old): official first, else a dedicated
// site's write-up with concrete changes.
// reNotesTitle: a press article that is the patch notes themselves.
// reSiteNotes: a site's write-up that is the patch notes themselves
// ("New Trinkets from Season 3 Raids in Patch 12.2" is not).
var reSiteNotes = regexp.MustCompile(`(?i)\bpatch notes\b|\bhotfix(es)?\b`)

// reLeadingVersion: a headline that is the patch ("Patch 1.2 …", "Update 44.2").
var reLeadingVersion = regexp.MustCompile(`(?i)^(patch|update|version) \d`)

var reNotesTitle = regexp.MustCompile(`(?i)\bpatch notes\b|\bhotfix(es)?\b|\b(update|patch) \d+(\.\d+)*\b`)

// reFuturePatch: an article about a patch that isn't live yet (founder
// review 2026-12-12: "New Level 60 Only Zone Content Coming in Future
// Patch" was shown as WoW Forever's latest patch).
var reFuturePatch = regexp.MustCompile(`(?i)\b(coming|upcoming|future|next week|next patch|planned|will (be|add|bring)|preview|datamined|incoming|dungeon journal|journal|ptr|beta)\b`)

// reNotAPatch: posts in a patch feed that aren't a patch (anti-cheat
// reports, security notices; founder review 2026-12-12: Apex's "latest
// patch" was "An Update from the Anti-Cheat Team").
var reNotAPatch = regexp.MustCompile(`(?i)\b(anti-?cheat|security|penalt(y|ies)|bans?|rmt|violations?)\b`)

// Press patch summaries: founder 2026-12-29 (Fortnite failed 4+ builds with
// no patch notes); QA v0.95.2-RC3 widened them to every registry outlet.

// reBrokenSentence: the tail of a sentence split at an abbreviation
// ("17, the highly anticipated patch dropped…" from "On Dec. 17, the…";
// QA v0.95.2-RC3), kept by caches from before the splitter knew them.
var reBrokenSentence = regexp.MustCompile(`^\s*\d{1,2}(st|nd|rd|th)?,\s+\S`)

// rePressPatch: a press headline about a live update's changes.
var rePressPatch = regexp.MustCompile(`(?i)\b(patch( notes)?|hotfix(es)?|(new|latest|today's|this week's) update|update (today|\d[\d.]*|v\d[\d.]*)|v\d+\.\d+|balance (patch|changes?)|buffs?|buffed|nerfs?|nerfed|vaulted|unvaulted)\b`)

// rePressLive: a press headline about an update, season or event that is
// live now (QA v0.95.2-RC3: Polygon's "Fortnite Winterfest Officially Goes
// Live", Dec 17, sat under an empty Latest update card).
var rePressLive = regexp.MustCompile(`(?i)\b((officially )?(goes|went|is|now) live|is (here|out( now)?|back)|out now|kicks? off|has (begun|started|arrived|landed)|(biggest|major|all the) changes|new season (is|has|brings)|season \d+ (is|has|brings|launch)|launch(es|ed) (today|now|with)|crossover|collab(oration)?|live event|final boss|boss fight)\b`)

// rePressEvent: a press headline about the game's running season or event
// and what's in it (QA v0.95.2-RC5: Fortnite's card kept Dec 26 while
// Destructoid's Dec 31 "Fortnite Winterfest Infinite Hours (Jan. 2)
// timings and perks" sat below it). The newest such article is the card.
var rePressEvent = regexp.MustCompile(`(?i)\b(season \d+|\w+fest|double xp|(event|update) (timings?|schedule|rewards)|timings and (perks|boosts|rewards))\b`)

// rePressEsports: tournaments are not the game's update.
var rePressEsports = regexp.MustCompile(`(?i)\b(esports?|tournament|championship|grand finals?|major|league play|qualifiers?)\b`)

// reNotCurrentUpdate: press that is not the game's live update: leaks and
// rumours, countdowns to something not out, codes, guides, lists, the shop,
// money and courts.
var reNotCurrentUpdate = regexp.MustCompile(`(?i)(\b(leaks?|leaked|leakers?|rumou?rs?|insider|according to|countdown|release (date|time)|when (is|does|will)|codes?|tier list|how to|best|guide|refunds?|lawsuit|settle(s|ment)?|skins?|item shop|petition|layoffs?|arrested|banned?|accused|sales|sold|best-selling|revenue|copies)\b|^all\b)`)

// PressPatchWhy: why a game's latest-update card is empty when the press
// fallback found nothing, in the card's words. It says only what AFKed
// checked (QA v0.95.2-RC3: "posted none" claimed more than AFKed knows).
const PressPatchWhy = "AFKed found no article about a current update in the news it read from the last 30 days."

// pressPatch: when no feed has the game's patch, the newest credited
// article, from any outlet in the source registry, about its live update,
// season or event, from the last 30 days. Its facts are only what that
// article says (intel.PatchFacts on its own extracted changes); the card
// credits and links it. Never a future patch, a leak, an anti-cheat post
// or a guess.
func pressPatch(in Input) *sources.Item {
	var best *sources.Item
	for i := range in.Items {
		it := &in.Items[i]
		if c := it.Category; c != sources.CatNews && c != sources.CatPatch && c != sources.CatUpdate && c != sources.CatEvent && c != "" {
			continue // a guide or a video is not the update
		}
		// Editorial press only: a fan site's article about a patch's loot or a
		// journal preview is not the update (sites have their own rule in
		// latestPatch).
		if it.Official || it.Role == "creator" || it.Role == "site" || it.Kind == "video" || it.Kind == "creator" || strings.Contains(it.URL, "youtube.com/") || it.OtherTitle {
			continue
		}
		if !(rePressPatch.MatchString(it.Title) || rePressLive.MatchString(it.Title) || rePressEvent.MatchString(it.Title)) || reFuturePatch.MatchString(it.Title) || reNotAPatch.MatchString(it.Title) || reNotCurrentUpdate.MatchString(it.Title) || rePressEsports.MatchString(it.Title) {
			continue
		}
		if age := in.Now.Sub(it.Published); age < -24*time.Hour || age > 30*24*time.Hour {
			continue
		}
		if best == nil || it.Published.After(best.Published) {
			best = it
		}
	}
	return best
}

func latestPatch(in Input) (*Story, bool) {
	var best *sources.Item
	bestTrust := -1
	for i := range in.Items {
		it := &in.Items[i]
		if !(it.Category == sources.CatPatch || (it.Category == sources.CatUpdate && it.Official && sources.IsVersionUpdate(it.Title))) || intel.IsTestRealm(it.Title) || reFuturePatch.MatchString(it.Title) || reNotAPatch.MatchString(it.Title) || it.Published.Before(in.Now.AddDate(-1, 0, 0)) || it.Published.After(in.Now.Add(24*time.Hour)) {
			continue // a patch that isn't live yet is never "the latest patch"
		}
		tr := 0
		switch {
		case it.Official || it.Role == "official" || it.Kind == "official" || it.Kind == "":
			tr = 2
		case it.Role == "site" && len(it.Highlights) >= 2 && reSiteNotes.MatchString(it.Title):
			tr = 1 // a site's write-up that is patch notes ("Patch 12.2 Dungeon Journal…" isn't)
		case (reSiteNotes.MatchString(it.Title) || reLeadingVersion.MatchString(it.Title)) && len(it.Highlights) >= 4:
			// Press write-up of the full patch notes (games whose developer
			// has no feed AFKed may read): last resort, lowest trust.
			tr = 0
		default:
			continue
		}
		// Newest wins; an official post wins over a write-up of the same day.
		if best == nil || it.Published.After(best.Published.Add(24*time.Hour)) ||
			(tr > bestTrust && !it.Published.Before(best.Published.Add(-24*time.Hour))) {
			best, bestTrust = it, tr
		}
	}
	if best == nil {
		best = pressPatch(in) // no patch from any feed: credited press coverage (founder, 2026-12-29)
	}
	if best == nil {
		return nil, false
	}
	st := &Story{Item: *best, Section: intel.Updates, Highlight: true, Facts: intel.PatchFacts(*best, 10),
		Sources: []string{best.Source}, MemberIDs: []string{best.ID}}
	st.Confidence = intel.Reported
	if bestTrust == 2 {
		st.Confidence = intel.Official
	}
	isNew := true
	if in.Game != nil {
		if _, seen := in.Game.Shown[best.ID]; seen {
			isNew = false
		}
		// Released before the player's last session: not new to them,
		// opened or not (a quiet game's months-old patch was badged NEW).
		if !in.Game.LastEnd.IsZero() && best.Published.Before(in.Game.LastEnd) {
			isNew = false
		}
	}
	// A month-old patch is never NEW, played or not (tester P0, 2026-12-13:
	// Elden Ring's Aug 27 patch was badged NEW in December).
	if in.Now.Sub(best.Published) > 30*24*time.Hour {
		isNew = false
	}
	return st, isNew
}

// ImageURLs lists the images a briefing can show, most important first
// (for prefetching into the local image cache).
func (b Briefing) ImageURLs() []string {
	var out []string
	add := func(u string) {
		if u != "" {
			out = append(out, u)
		}
	}
	add(b.Logo)
	add(b.LogoAlt)
	add(b.Hero)
	add(b.Art)
	add(b.Profile.Avatar)
	if b.LatestPatch != nil {
		add(b.LatestPatch.Image)
	}
	for i, s := range b.Stories {
		if i == 30 {
			break
		}
		add(s.Image)
	}
	for _, d := range b.Discover {
		if d.Image != "" {
			add(d.Image)
		} else {
			add(sources.SteamHeader(d.SteamAppID))
		}
	}
	for _, g := range b.MyGames { // drawer › My Games tiles
		add(g.Art)
		add(g.Logo)
	}
	for _, g := range b.Fix.Results { // "Which game is this?" results
		add(g.Art)
	}
	return out
}

// IsLatestPatch reports whether s is the pinned latest patch.
func (b Briefing) IsLatestPatch(s Story) bool {
	if b.LatestPatch == nil {
		return false
	}
	for _, id := range s.MemberIDs {
		if id == b.LatestPatch.ID {
			return true
		}
	}
	return s.ID == b.LatestPatch.ID
}

// MaxVideosPerChannel caps one creator's share of Top Videos.
const MaxVideosPerChannel = 10

// MaxVideos: the most videos Watch lists (founder, 2026-12-10: "a lot
// more videos and a lot more shorts"); channels take turns, so variety
// holds.
const MaxVideos = 60

// topVideos ranks creator videos from the last two weeks by views, with a
// gentle recency discount (a 2-day-old 300k video beats a 12-day-old 400k).
func topVideos(in Input, shown []Story) []Story {
	type v struct {
		it    sources.Item
		score float64
	}
	var vs []v
	// No duplicate recommendations (UI handoff §22): the same video, or the
	// same title re-uploaded by another channel, appears once.
	seen := map[string]bool{}
	_ = shown
	dup := func(it sources.Item) bool {
		if seen[it.URL] || seen["t:"+normTitle(it.Title)] {
			return true
		}
		seen["t:"+normTitle(it.Title)] = true
		return false
	}
	// Founder (2026-12-10): "we need to see a lot more videos and a lot
	// more shorts". Creators and the official channel (where most Shorts
	// come from), the last 30 days, up to MaxVideos.
	// A Short stays a Short whichever copy is kept (QA v0.95.2-RC8: tarik's
	// "talking to the guy hacking valorant pros" came from his channel feed
	// as a Short and from the Watch file as a plain video; the plain copy
	// was kept, then hidden as a vague long video).
	shorts := map[string]bool{}
	for _, it := range in.Items {
		if id := ytID(it.URL); id != "" && (it.Short || strings.Contains(it.URL, "/shorts/")) {
			shorts[id] = true
		}
	}
	for _, it := range in.Items {
		if it.Kind != "video" || (it.Role != "creator" && it.Role != "official") || it.Views <= 0 {
			continue
		}
		if shorts[ytID(it.URL)] {
			it.Short = true
		}
		age := in.Now.Sub(it.Published).Hours() / 24
		if age > 30 || age < -1 || seen[it.URL] || dup(it) {
			continue
		}
		seen[it.URL] = true
		if age < 0 {
			age = 0
		}
		// Fresh first (founder, 2026-12-14: "why is worth watching still
		// showing old videos?": a 6-day-old 419K-view video beat a 2-day
		// one): views fade by e every 3 days, not every 14.
		vs = append(vs, v{it, float64(it.Views) * math.Exp(-age/3)})
	}
	if len(vs) < 20 {
		// Few videos in the last 30 days: top up with the most recent
		// older ones (and official channels'), dated as older. Founder
		// (2026-12-10): Watch showed only the creators list.
		for _, it := range in.Items {
			if it.Kind == "video" && (it.Role == "creator" || it.Role == "official" || quietGame(in)) && it.Views > 0 && !seen[it.URL] && it.Published.After(in.Now.Add(-videoLookback(in))) && !dup(it) {
				seen[it.URL] = true
				// Below every recent video, newest first.
				vs = append(vs, v{it, -1 / float64(1+in.Now.Sub(it.Published).Hours())})
			}
		}
	}
	sort.SliceStable(vs, func(i, j int) bool { return vs[i].score > vs[j].score })
	// Founder (2026-12-09): "it is just showing a single youtuber". Views
	// alone let the biggest channel fill the list. Round by round, each
	// channel contributes its next-best video (so the first picks are all
	// different creators), up to MaxVideosPerChannel each.
	var picked []v
	used := map[string]int{}
	took := make([]bool, len(vs))
	for round := 0; round < MaxVideosPerChannel && len(picked) < MaxVideos; round++ {
		for i, x := range vs {
			ch := x.it.Source
			if took[i] || used[ch] != round || len(picked) == MaxVideos {
				continue
			}
			took[i] = true
			used[ch]++
			picked = append(picked, x)
		}
	}
	vs = picked
	var out []Story
	for i, x := range vs {
		if i == MaxVideos {
			break
		}
		out = append(out, Story{Item: x.it, Score: x.score, Section: intel.Media, Confidence: intel.Reported,
			Sources: []string{x.it.Source}, MemberIDs: []string{x.it.ID}, Older: in.Now.Sub(x.it.Published) > 14*24*time.Hour})
	}
	return out
}

// library: Meta and Guides stories from the last 30 days, seen or not,
// that are not already in this briefing's new stories.
func library(in Input, fresh []Story) map[intel.Section][]Story {
	have := map[string]bool{}
	for _, s := range fresh {
		for _, id := range s.MemberIDs {
			have[id] = true
		}
	}
	var items []sources.Item
	for _, it := range in.Items {
		if have[it.ID] || it.Published.Before(in.Now.AddDate(0, 0, -30)) {
			continue
		}
		items = append(items, it)
	}
	out := map[intel.Section][]Story{}
	for _, s := range analyze(items, in) {
		if s.Claim == intel.ClaimSpeculation || s.Claim == intel.ClaimDisputed {
			continue // a leak is never established material (audit 2026-12-14 P1-15)
		}
		if s.Section == intel.Meta || s.Section == intel.Guides {
			if len(out[s.Section]) < 12 {
				out[s.Section] = append(out[s.Section], s)
			}
		}
	}
	// Nothing in the last 30 days? Show the most recent available instead
	// (up to a year old), dated and marked as older, never left empty.
	for _, sec := range []intel.Section{intel.Meta, intel.Guides} {
		inStories := false
		for _, s := range fresh {
			if s.Section == sec {
				inStories = true
			}
		}
		if len(out[sec]) > 0 || inStories {
			continue
		}
		out[sec] = mostRecent(in, sec, have, 6)
		if sec == intel.Guides && len(out[sec]) < 3 {
			// Discoveries are the same kind of help: add the newest ones.
			for _, s := range mostRecent(in, intel.Discoveries, have, 3-len(out[sec])) {
				out[sec] = append(out[sec], s)
			}
		}
	}
	return out
}

// mostRecent: the newest items of a section from everything cached (up to
// a year), classified directly, as Older stories. Junk is still excluded.
func mostRecent(in Input, sec intel.Section, skip map[string]bool, n int) []Story {
	var items []sources.Item
	for _, it := range in.Items {
		if skip[it.ID] || it.Published.Before(in.Now.Add(-evergreenLookback(in))) || intel.Classify(it) != sec || intel.IsJunkTitle(it.Title) || intel.IsSpeculation(it.Title) {
			continue
		}
		items = append(items, it)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Published.After(items[j].Published) })
	var out []Story
	seen := map[string]bool{}
	for _, it := range items {
		k := normTitle(it.Title)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, Story{Item: it, Section: sec, Older: true, Claim: intel.ClaimReport, Confidence: intel.Reported,
			Sources: []string{it.Source}, MemberIDs: []string{it.ID}, Value: []string{intel.ValImprove}})
		if len(out) == n {
			break
		}
	}
	return out
}

// Refs are stories shown in tabs that are not in Stories (library, videos).
// Layout hit indexes >= len(Stories) address Refs.
func (b Briefing) Refs() []Story {
	var out []Story
	out = append(out, b.Library[intel.Meta]...)
	out = append(out, b.Library[intel.Guides]...)
	out = append(out, b.TopVideos...)
	out = append(out, b.StillOpen...)
	return out
}

// StoryAt returns the story for a layout index (Stories, then Refs).
func (b Briefing) StoryAt(i int) (Story, bool) {
	if i >= 0 && i < len(b.Stories) {
		return b.Stories[i], true
	}
	refs := b.Refs()
	if k := i - len(b.Stories); k >= 0 && k < len(refs) {
		return refs[k], true
	}
	return Story{}, false
}

// ShortName is the game name for labels ("Call of Duty Meta").
func ShortName(name string) string {
	// Founder (2026-12-10): "Trending The Elder Scrolls videos" on
	// Oblivion Remastered. Keep the part that names the game: the full
	// name when it fits, else the subtitle after a colon ("Oblivion
	// Remastered", "Space Marine 2"), never a cut at a hyphen (Spider-Man)
	// or a publisher prefix alone ("Tom Clancy's").
	name = strings.TrimSpace(name)
	for _, suf := range []string{" DIRECTOR'S CUT", " Director's Cut", " Definitive Edition", " Game of the Year Edition", " GOTY Edition"} {
		name = strings.TrimSuffix(name, suf)
	}
	const max = 28
	if len(name) <= max {
		return name
	}
	for _, sep := range []string{": ", " – ", " - "} {
		if k := strings.Index(name, sep); k > 0 {
			pre, sub := strings.TrimSpace(name[:k]), strings.TrimSpace(name[k+len(sep):])
			if len(strings.Fields(sub)) >= 2 && len(sub) <= max {
				return sub
			}
			if len(pre) <= max {
				return pre
			}
		}
	}
	for _, pfx := range []string{"Tom Clancy's ", "Sid Meier's ", "Marvel's "} {
		if strings.HasPrefix(name, pfx) && len(name)-len(pfx) <= max {
			return name[len(pfx):]
		}
	}
	out := ""
	for _, x := range strings.Fields(name) {
		if len(out)+len(x)+1 > max {
			break
		}
		out = strings.TrimSpace(out + " " + x)
	}
	if out == "" {
		return name[:max]
	}
	return out
}

func modeFor(awayFrom, now time.Time) Mode {
	if awayFrom.IsZero() {
		return ModeDays
	}
	switch away := now.Sub(awayFrom); {
	case away < 12*time.Hour:
		return ModeShort
	case away > 21*24*time.Hour:
		return ModeReturning
	}
	return ModeDays
}

// stillOpen: events and rewards the player has seen that are still running
// (shown until they expire, §23).
func stillOpen(in Input, fresh []Story) []Story {
	have := map[string]bool{}
	for _, s := range fresh {
		for _, id := range s.MemberIDs {
			have[id] = true
		}
	}
	var items []sources.Item
	for _, it := range in.Items {
		if !have[it.ID] && it.Published.After(in.Now.AddDate(0, 0, -30)) {
			items = append(items, it)
		}
	}
	var out []Story
	for _, s := range analyze(items, in) {
		if s.Section == intel.Events && !s.Ends.IsZero() && s.Ends.After(in.Now) {
			out = append(out, s)
			if len(out) == 4 {
				break
			}
		}
	}
	return out
}

// sincePatches: every patch since the player left (newest first, max 6).
func sincePatches(in Input, from time.Time) []Story {
	var out []Story
	for _, it := range in.Items {
		if it.Category == sources.CatPatch && it.Published.After(from) {
			out = append(out, Story{Item: it, Section: intel.Updates, Facts: intel.PatchFacts(it, 3), MemberIDs: []string{it.ID}})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Published.After(out[j].Published) })
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

// beforeYouPlay picks the 3–5 most valuable takeaways across everything,
// at most two per section, skipping pure entertainment and minor fixes.
// An expiring reward or a strong community discovery can outrank a patch.
func beforeYouPlay(b Briefing, now time.Time) []Takeaway {
	type cand struct {
		s   Story
		idx int
	}
	var cs []cand
	for i, s := range b.Stories {
		if s.Sponsored || s.Section == intel.Viral || s.Section == intel.Community && len(s.Facts) == 0 {
			continue
		}
		if s.Section == intel.Media && !(intel.IsMetaTitle(s.Title) || intel.IsGuideTitle(s.Title)) {
			continue
		}
		if s.Section == intel.Updates && (onlyFixes(s) || lineIsFix(s)) {
			continue // minor fixes never lead the briefing (§5)
		}
		if isLatestPatch(b, s) {
			continue // the Latest Patch card already shows it
		}
		cs = append(cs, cand{s, i})
	}
	base := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides]) + len(b.TopVideos)
	for k, s := range b.StillOpen {
		if s.Ends.Sub(now) < 72*time.Hour {
			cs = append(cs, cand{s, base + k}) // expiring soon: worth repeating
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].s.Score > cs[j].s.Score })
	var out []Takeaway
	per := map[intel.Section]int{}
	seen := map[string]bool{}
	for _, c := range cs {
		if len(out) == 5 || per[c.s.Section] >= 2 {
			continue
		}
		line := c.s.Line()
		if e := c.s.EndsIn(now); e != "" && c.s.Section == intel.Events {
			line = e + ": " + line
		}
		k := strings.ToLower(line)
		if seen[k] {
			continue
		}
		seen[k] = true
		per[c.s.Section]++
		why := ""
		if len(c.s.Value) > 0 {
			why = c.s.Value[0]
		}
		out = append(out, Takeaway{Text: line, Section: c.s.Section, Source: attribution(c.s), Why: why, Index: c.idx})
	}
	return out
}

func onlyFixes(s Story) bool {
	if len(s.Facts) == 0 {
		return false
	}
	for _, f := range s.Facts {
		if f.Kind != "fix" {
			return false
		}
	}
	return true
}

func attribution(s Story) string {
	if len(s.Sources) > 1 {
		return fmt.Sprintf("%s + %d more", s.Sources[0], len(s.Sources)-1)
	}
	return s.Source
}

// tryToday turns real stories into a few optional ideas for this session.
func tryToday(b Briefing, now time.Time) []TryIdea {
	var out []TryIdea
	used := map[int]bool{}
	add := func(verb, text, src string, idx int) {
		if s, ok := b.StoryAt(idx); ok && (Importance(s) == ImportanceAside || reFuturePatch.MatchString(s.Title)) {
			return // asides and things not live yet are never a move (founder review 2026-12-12)
		}
		if len(out) < 3 && !used[idx] && text != "" {
			used[idx] = true
			out = append(out, TryIdea{Verb: verb, Text: text, Source: src, Index: idx})
		}
	}
	// 1. Claim what expires first.
	for i, s := range b.Stories {
		if s.Section == intel.Events && !s.Ends.IsZero() {
			add("Claim", s.Title+" ("+strings.ToLower(s.EndsIn(now))+")", attribution(s), i)
			break
		}
	}
	// 2. A build or loadout the community/creators recommend.
	for i, s := range b.Stories {
		if s.Section == intel.Meta && !reFuturePatch.MatchString(s.Title) && Importance(s) != ImportanceAside {
			add("Try", s.Line(), attribution(s), i)
			break
		}
	}
	// 3. The biggest buff in the latest patch.
	if p := b.LatestPatch; p != nil {
		for _, c := range intel.Summarize(p.Facts).Biggest {
			if c.Kind == "buff" && c.Subject != "" && !intel.GenericStat(c.Subject) {
				add("Test", "the buffed "+c.Subject+" ("+c.PctLabel()+")", p.Source, -1)
				break
			}
		}
	}
	// 4. Something newly discovered.
	for i, s := range b.Stories {
		if s.Section == intel.Discoveries {
			add("Explore", s.Title, attribution(s), i)
			break
		}
	}
	// 5. A running event.
	for i, s := range b.Stories {
		if s.Section == intel.Events && !intel.IsOver(s.Title) { // never "join" what's over
			add("Join", s.Title, attribution(s), i)
			break
		}
	}
	return out
}

func lineIsFix(s Story) bool {
	l := s.Line()
	for _, f := range s.Facts {
		if f.Text == l {
			return f.Kind == "fix"
		}
	}
	return false
}

// YouTubeTrendingURL: YouTube search for the game, this week, by view count.
func YouTubeTrendingURL(game string) string {
	if game == "" {
		return ""
	}
	// sp=CAMSAggD: sort by view count, upload date "this week".
	return "https://www.youtube.com/results?search_query=" + url.QueryEscape(YouTubeQuery(game)) + "&sp=CAMSAggD"
}

// UsesLoadouts: shooters and looter-shooters talk about "loadouts";
// RPGs and MMOs about builds, specs and talents (founder, 2026-12-10: "why
// does it say loadouts on wow forever?").
func UsesLoadouts(tags []string) bool {
	for _, t := range tags {
		switch strings.ToLower(t) {
		case "shooter", "fps", "battle royale", "extraction", "looter shooter", "tactical", "hero shooter":
			return true
		}
	}
	return false
}

// BuildWord: "loadouts" for shooters, "builds" for everything else.
func (b Briefing) BuildWord() string {
	if UsesLoadouts(b.Tags) {
		return "loadouts"
	}
	return "builds"
}

// ApplyTags sets the game's genre tags and the searches that depend on
// them (shooters: "best loadout"; others: "best build").
func (b *Briefing) ApplyTags(tags []string) {
	b.Tags = tags
	if b.GameName != "" && !UsesLoadouts(tags) {
		b.YouTubeMeta = youtubeSearch(b.GameName+" best build meta guide", "CAMSAggE")
	}
}

// YouTubeQuery: the game's full name, plus "game" when the name is one
// word ("Rust", "Palworld") so searches find the game, not namesakes.
func YouTubeQuery(game string) string {
	if len(strings.Fields(game)) == 1 {
		return game + " game"
	}
	return game
}

// youtubeSearch: a YouTube results link (sp: sort/filter, e.g. by views this month).
func youtubeSearch(q, sp string) string {
	if strings.TrimSpace(q) == "" {
		return ""
	}
	return "https://www.youtube.com/results?search_query=" + url.QueryEscape(q) + "&sp=" + sp
}

// backfill tops up a thin briefing (fewer than n stories) with the most
// valuable items from the last three weeks, seen or not, marked Earlier.
func backfill(in Input, cands []sources.Item, have []Story, n int) []Story {
	if len(have) >= n {
		return nil
	}
	ids := map[string]bool{}
	for _, s := range have {
		for _, id := range s.MemberIDs {
			ids[id] = true
		}
	}
	var items []sources.Item
	seenT := map[string]bool{}
	for _, s := range have {
		seenT[normTitle(s.Title)] = true
	}
	for _, it := range cands {
		if ids[it.ID] || seenT[normTitle(it.Title)] {
			continue
		}
		if on, ok := in.Settings.Categories[it.Category]; ok && !on {
			continue
		}
		seenT[normTitle(it.Title)] = true
		items = append(items, it)
	}
	// The last three weeks first; a quiet game (nothing in three weeks)
	// reaches back 60 days, still labelled Earlier.
	var recent []sources.Item
	for _, it := range items {
		if it.Published.After(in.Now.AddDate(0, 0, -21)) {
			recent = append(recent, it)
		}
	}
	pool := analyzeHistory(recent, in)
	// Founder (2026-12-10, Oblivion Remastered): quiet games that post every
	// few months showed "no information". Reach back step by step (two
	// months, six months, a year, three years) until the screen has enough.
	for _, days := range []int{60, 183, 365, int(archiveLookback / (24 * time.Hour))} {
		if len(have)+len(pool) >= 5 {
			break
		}
		var win []sources.Item
		for _, it := range items {
			if it.Published.After(in.Now.AddDate(0, 0, -days)) {
				win = append(win, it)
			}
		}
		pool = analyzeHistory(win, in)
	}
	if len(pool) == 0 {
		// Past three years, only the game's own posts: its patches and
		// posts that name it (a developer's feed promotes its next game:
		// "ELDEN RING Coming Soon" on Dark Souls Remastered's Steam page).
		// Also when the page already has stories, for the developer's own
		// posts only: new creator videos must not push the last patch post
		// off (QA v0.94.8-RC2: three new Dark Souls videos turned Dark Souls
		// Remastered's "last patch post, from Nov 9, 2022" into "No patch
		// feed" and removed Patches & developer news).
		var win []sources.Item
		for _, it := range items {
			if !it.Published.After(in.Now.Add(-archiveMax)) {
				continue
			}
			if len(have) > 0 && !it.Official {
				continue
			}
			if it.Category == sources.CatPatch || len(in.GameTerms) == 0 || sources.MentionsAny(it.Title+" "+it.Summary, in.GameTerms) {
				win = append(win, it)
			}
		}
		pool = analyzeHistory(win, in)
	}
	// Where the game stands is its latest word: newest first, the
	// developer's own posts ahead of others from the same week (founder,
	// 2026-12-12: Destiny 2 led with February news while Bungie's October
	// community update and September's "next chapter" sat unseen).
	sort.SliceStable(pool, func(i, j int) bool {
		a, c := pool[i], pool[j]
		if d := a.Published.Sub(c.Published); d > 7*24*time.Hour || d < -7*24*time.Hour {
			return d > 0
		}
		if ao, co := a.Official || a.Confidence >= intel.Official, c.Official || c.Confidence >= intel.Official; ao != co {
			return ao
		}
		return a.Published.After(c.Published)
	})
	var out []Story
	for _, s := range pool {
		switch s.Section {
		case intel.Health, intel.Events:
			continue // old issues and old events are over
		case intel.Meta, intel.Guides:
			continue // established builds and guides are the library's (marked Older there)
		}
		s.Earlier = true
		s.Older = s.Older || s.Published.Before(in.Now.AddDate(0, 0, -60))
		out = append(out, s)
		if len(have)+len(out) >= n {
			break
		}
	}
	return out
}

// GameRef is one game in My Games.
type GameRef struct {
	Key, Name, Art string
	Logo           string // official logo when there is no Steam art
	SteamAppID     int    // when known (search results)
	Installed      bool   // in a launcher library, not played with AFKed yet
	LastPlayed     time.Time
	Current        bool // the game being played now
	Favorite       bool // starred: listed first in the side menu
}

// quietGame: little has been published recently (an older or quieter
// game). Existing fallbacks then reach further back for evergreen
// material (guides, builds, settings, mods, videos), always labelled
// Older with its date, never presented as new.
func quietGame(in Input) bool {
	n := 0
	for _, it := range in.Items {
		if it.Published.After(in.Now.AddDate(0, 0, -45)) {
			n++
		}
	}
	return n < 4
}

// archiveLookback: how far a quiet game's briefing reaches back for
// history when nothing recent exists (founder 2026-12-10, Oblivion). It is
// the labelled archive the content audit allows (2026-12-14 R7): dated,
// never new, and never a catch-up row past a year (quietOK).
const archiveLookback = 3 * 365 * 24 * time.Hour

// archiveMax: how far back a game with nothing in three years reaches for
// its last posts (QA v0.94.7-RC1: DARK SOULS: REMASTERED's newest Steam
// post is from November 2022 and Celeste's last patch from 2021, so their
// pages were a bare "All caught up. Time to play."). Dated and labelled as
// the archive; nothing is presented as new.
const archiveMax = 10 * 365 * 24 * time.Hour

func evergreenLookback(in Input) time.Duration {
	if quietGame(in) {
		return 3 * 365 * 24 * time.Hour
	}
	return 365 * 24 * time.Hour
}

func videoLookback(in Input) time.Duration {
	if quietGame(in) {
		return 3 * 365 * 24 * time.Hour
	}
	return 183 * 24 * time.Hour
}

// LastPlayed is the banner's plain statement of when the player last
// played (upgrade §6: no redundant "since your last session" phrasing).
func LastPlayed(last, now time.Time) string {
	if last.IsZero() {
		return ""
	}
	d := now.Sub(last)
	switch {
	case d < 24*time.Hour && last.YearDay() == now.YearDay():
		return "Last played earlier today"
	case d < 48*time.Hour:
		return "Last played yesterday"
	}
	return "Last played " + AwayFor(last, now) + " ago"
}

// CheckedLabel is the unobtrusive last-checked status (upgrade §6).
func CheckedLabel(at, now time.Time) string {
	if at.IsZero() {
		return ""
	}
	if now.Sub(at) < time.Minute {
		return "Checked just now"
	}
	return "Checked " + Ago(at, now)
}

// UpdatedLabel is the footer's only text when no check is running (v0.71
// P0.3: the footer never repeats the briefing's state): "Updated 4m ago".
func UpdatedLabel(at, now time.Time) string {
	switch {
	case at.IsZero():
		return "Not updated yet"
	case now.Sub(at) < time.Minute:
		return "Updated just now"
	}
	return "Updated " + Ago(at, now)
}

// StatusKind is the footer's freshness state (layout refinement 2026-12-07).
type StatusKind int

const (
	StatusCurrent     StatusKind = iota // checked successfully, nothing new
	StatusNew                           // checked successfully, new intelligence
	StatusRefreshing                    // a check is running now
	StatusCached                        // saved briefing; sources didn't answer
	StatusOffline                       // saved briefing; no internet connection
	StatusUnavailable                   // nothing could be checked or shown
	StatusNoSource                      // no approved source for this game
)

// FooterStatus is the footer's user-facing freshness line: a short title
// and a timestamp line. "You're caught up" appears only after a successful
// check that found nothing new (never invented, CLAUDE.md).
func (b Briefing) FooterStatus(now time.Time) (title, sub string, kind StatusKind) {
	checked := CheckedLabel(b.CachedAt, now)
	saved := ""
	if !b.CachedAt.IsZero() {
		saved = "Saved " + Ago(b.CachedAt, now)
	}
	join := func(a, c string) string {
		if a == "" {
			return c
		}
		if c == "" {
			return a
		}
		return a + " · " + c
	}
	switch b.NoteKind { // result of a manual refresh, when it just finished
	case "failed":
		if b.NoNetwork {
			return "You're offline", join("Showing saved briefing", saved), StatusOffline
		}
		return "Couldn't refresh", join("Showing saved briefing", saved), StatusCached
	case "new":
		return b.Note, checked, StatusNew
	case "caughtup":
		return "You're caught up", checked, StatusCurrent
	}
	switch b.State {
	case StateLoading, StateRefreshing:
		if !b.Complete {
			return b.CheckingPhrase(now), saved, StatusRefreshing
		}
	case StateCached:
		if b.NoNetwork {
			return "You're offline", join("Showing saved briefing", saved), StatusOffline
		}
		return "Showing saved briefing", join("Sources didn't respond", saved), StatusCached
	case StateUnavailable:
		if b.NoNetwork {
			return "You're offline", "AFKed checks again when you're back online", StatusOffline
		}
		if !b.CachedAt.IsZero() {
			return "Couldn't check right now", "Last checked " + Ago(b.CachedAt, now), StatusUnavailable
		}
		return "Couldn't check right now", "Try Refresh in a moment", StatusUnavailable
	case StateNoSource:
		return "No news source for this game yet", "Community links still work", StatusNoSource
	}
	if b.CaughtUp || b.Recap {
		return "You're caught up", checked, StatusCurrent
	}
	if n := b.NewsCount(); n > 0 && b.Complete {
		if !b.AwayFrom.IsZero() {
			return fmt.Sprintf("%d new since you last played", n), checked, StatusNew
		}
		return plural(n, "new update"), checked, StatusNew
	}
	if b.Complete {
		return "Up to date", checked, StatusCurrent
	}
	// Not checking right now (founder, 2026-12-10: "Checking for news…"
	// sat next to "Saved 11m ago"). The funny lines are only for a check
	// that is actually running; otherwise say what's on screen.
	if n := b.NewsCount(); n > 0 {
		if !b.AwayFrom.IsZero() {
			return fmt.Sprintf("%d new since you last played", n), saved, StatusNew
		}
		return plural(n, "new update"), saved, StatusNew
	}
	return "Showing saved briefing", saved, StatusCached
}

// CheckingPhrase: while AFKed checks, the footer shows the game's own
// loading lines (founder, 2026-12-10: "it needs to be the funny text in
// the loading screen per game, no checking for news"), changing every few
// seconds.
func (b Briefing) CheckingPhrase(now time.Time) string {
	if len(b.LoadingPhrases) == 0 {
		return "Reading patch notes so you don't have to."
	}
	return b.LoadingPhrases[int(now.Unix()/4)%len(b.LoadingPhrases)]
}

// IsViewed: the player has looked at this story (or any story merged into
// it) before.
func (b Briefing) IsViewed(s Story) bool {
	if len(b.Viewed) == 0 || s.Changed {
		return false
	}
	if b.Viewed[s.ID] {
		return true
	}
	for _, id := range s.MemberIDs {
		if b.Viewed[id] {
			return true
		}
	}
	return false
}

// ViewIDs: the IDs recorded when the player views a story.
func ViewIDs(s Story) []string {
	out := []string{}
	if s.ID != "" {
		out = append(out, s.ID)
	}
	for _, id := range s.MemberIDs {
		if id != "" && id != s.ID {
			out = append(out, id)
		}
	}
	return out
}

// FixSearch is the state of "Which game is this?".
type FixSearch struct {
	Query     string
	Searching bool
	Failed    bool
	Results   []GameRef // Key "steam-<id>" or a catalog key; Art when known
}

// StorySig fingerprints what a story says, so a material change can be
// detected after the player read it: the title, its concrete facts and the
// first part of its text, ignoring case, punctuation and spacing.
func StorySig(s Story) string {
	var b strings.Builder
	b.WriteString(sources.NormTitle(s.Title))
	for _, f := range s.Facts {
		b.WriteString("|" + f.Kind + ":" + sources.NormTitle(f.Text))
	}
	sum := sources.NormTitle(s.Summary)
	if r := []rune(sum); len(r) > 400 {
		sum = string(r[:400])
	}
	b.WriteString("|" + sum)
	h := fnv.New64a()
	h.Write([]byte(b.String()))
	return strconv.FormatUint(h.Sum64(), 36)
}

// ReadMinutes estimates reading time for stories (200 words a minute,
// at least 1).
func ReadMinutes(stories []Story) int {
	words := 0
	for _, s := range stories {
		words += len(strings.Fields(s.Title)) + len(strings.Fields(s.Summary))
		for _, f := range s.Facts {
			words += len(strings.Fields(f.Text))
		}
	}
	if words == 0 {
		return 0
	}
	m := (words + 199) / 200
	if m < 1 {
		m = 1
	}
	return m
}

// Presenter is a presenting partner as the overlay shows it.
type Presenter struct {
	ID, Name, URL string
	Label         string  // "Presented by"
	Closing       string  // "AFKed × <name>"
	Logo          string  // local monochrome logo image ("" = text wordmark)
	LogoAspect    float64 // logo width / height
	About         string  // Partners tab
	Links         []Link  // Partners tab
	Header        bool    // placements
	Loading       bool
	ClosingOn     bool
	Tab           bool
}

// ChangeSummary: for two or more balance changes to different things,
// "Buffed: A, B and C" (and "Nerfed: …"), naming at most three per side
// plus "N more", in the article's own words. "" otherwise.
func ChangeSummary(facts []intel.Fact, pins ...string) string {
	var buffs, nerfs []string
	seen := map[string]bool{}
	for _, f := range facts {
		if f.Kind != "buff" && f.Kind != "nerf" {
			continue
		}
		item, k := changeItem(f)
		if item == "" || seen[k] {
			continue
		}
		seen[k] = true
		if f.Kind == "buff" {
			buffs = append(buffs, item)
		} else {
			nerfs = append(nerfs, item)
		}
	}
	if len(buffs)+len(nerfs) < 2 {
		return ""
	}
	// Pinned first (a pinned WoW class), the rest after: nothing dropped.
	buffs, nerfs = pinnedFirst(buffs, pins), pinnedFirst(nerfs, pins)
	list := func(xs []string) string {
		// Up to five named per side: the whole picture, not the first
		// (founder, 2026-12-12: Drain Life buffed at the same time).
		if len(xs) > 5 {
			return strings.Join(xs[:5], ", ") + fmt.Sprintf(" and %d more", len(xs)-5)
		}
		if len(xs) == 1 {
			return xs[0]
		}
		return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
	}
	var parts []string
	if len(buffs) > 0 {
		parts = append(parts, "▲ "+list(buffs))
	}
	if len(nerfs) > 0 {
		parts = append(parts, "▼ "+list(nerfs))
	}
	return strings.Join(parts, " · ")
}

var (
	reGrantedFrom = regexp.MustCompile(`(?i)\b(granted|gained|restored|provided|received)\s+(by|from)\b`)
	reVerbLead    = regexp.MustCompile(`(?i)^(increase|increased|reduce|reduced|decrease|decreased|raise|raised|lower|lowered)\s+`)
	reNotName     = regexp.MustCompile(`(?i)^\w+ly$|\b(despite|although|however|though|because)\b|\brecent$`)
	reLongAside   = regexp.MustCompile(`\s*\((?:[^)\s]+\s+){2,}[^)]*\)\s*`) // "(time between pick-up and fire)"
)

// reHeadingSubj: a section heading, not a name. Hearthstone's notes add
// "Old:"/"New:" card text, "Dev Comment" and "(Removed" (B67, 2026-12-14:
// "▲ Minion Updates: Old, Minion Updates: New ▼ Dev Comment, Removed").
var reHeadingSubj = regexp.MustCompile(`(?i)\b(adjustments|changes|updates|balance|tuning)$|(^|:\s*)(old|new|before|after)$|^(dev(eloper)?|designer)('s)? (comments?|notes?|insights?)$|^(removed|added|reverted|unchanged|bug fixes|known issues)$|\(\s*(removed|added|old|new)\b[^)]*$`)

// genericSubject: a stat without what it belongs to ("Damage", "Range
// Falloff Multiplier", "Hearing Range").
func genericSubject(subj string) bool {
	l := strings.ToLower(subj)
	return intel.GenericStat(subj) || reGenericStatLocal.MatchString(subj) || strings.HasSuffix(l, " multiplier") || strings.HasSuffix(l, " range") && len(strings.Fields(l)) <= 2
}

// StorySummary: ChangeSummary for a story, the changes its headline is
// about first ("Anara Chillwind" before the shield buffs the same article
// also lists; founder, 2026-12-12). One summary for the catch-up, the patch
// section and every card.
func StorySummary(s Story, pins ...string) string {
	return ChangeSummary(headlineFirst(withKinds(s)), pins...)
}

// withKinds names what kind of thing a change is to when the notes say so
// on the next line (founder, 2026-12-12: "Call of duty doesn't have
// hunters": Warzone's "Hunter: Decreased the enemy detection radius…" is
// followed by "…detected by the Perk"). "Hunter:" becomes "Hunter perk:".
func withKinds(s Story) Story {
	kinds := map[string]string{}
	for i := 0; i+1 < len(s.Highlights); i++ {
		name := reNamedLine.FindStringSubmatch(s.Highlights[i])
		kind := reKindNext.FindStringSubmatch(s.Highlights[i+1])
		if name != nil && kind != nil {
			kinds[name[1]] = strings.ToLower(kind[2])
		}
	}
	if len(kinds) == 0 {
		return s
	}
	facts := make([]intel.Fact, len(s.Facts))
	for i, f := range s.Facts {
		if m := reNamedLine.FindStringSubmatch(f.Text); m != nil && kinds[m[1]] != "" && !strings.Contains(strings.ToLower(m[1]), kinds[m[1]]) {
			f.Text = m[1] + " " + kinds[m[1]] + f.Text[len(m[1]):]
		}
		facts[i] = f
	}
	s.Facts = facts
	return s
}

var (
	reNamedLine = regexp.MustCompile(`^([A-Z][\w'’-]*(?: [A-Z][\w'’-]*){0,3}):\s`)
	reKindNext  = regexp.MustCompile(`(?i)\b(the|this|that)\s+(perk|killstreak|scorestreak|field upgrade|wildcard|equipment|augment|attachment|gadget|ability|ultimate|tactical|lethal)\b`)
)

// CardSummary: StorySummary for the story's own card, with the headline's
// changes another story also said (they're what the headline is about).
func CardSummary(s Story, pins ...string) string {
	s.Facts = append(append([]intel.Fact{}, s.Echo...), s.Facts...)
	return StorySummary(s, pins...)
}

func headlineFirst(s Story) []intel.Fact {
	var head, rest []intel.Fact
	for _, f := range s.Facts {
		if headlineFact(s.Title, f.Text, nil) {
			head = append(head, f)
		} else {
			rest = append(rest, f)
		}
	}
	return append(head, rest...)
}

// changeItem: one change as the summary names it, sized when the source
// states it simply; k is its subject key ("" when it names nothing).
func changeItem(f intel.Fact) (item, k string) {
	if !ChangeLineOK(f.Text) {
		return "", ""
	}
	subj := intel.ChangeSubject(f.Text)
	q := intel.Quantify(f)
	if subj == "" || (q.Subject != "" && len(q.Subject) < len(subj) && strings.HasPrefix(strings.ToLower(subj), strings.ToLower(q.Subject))) {
		// "Mage Ice Barrier base points of Ranks 1 and 2": the ability
		// (founder, 2026-12-12: the catch-up named Ice Barrier only).
		subj = q.Subject
	}
	if i := strings.LastIndexAny(subj, "○●•◦"); i >= 0 {
		subj = subj[i:] // "Operator Balance Adjustments: ○ The vehicle's…": after the bullet
	}
	subj = strings.TrimSpace(strings.TrimLeft(subj, "○●•◦-–*· "))
	if reGrantedFrom.MatchString(f.Text) && q.Subject != "" {
		subj = q.Subject // "Mana from drinks"
	}
	subj = strings.TrimSpace(strings.TrimRight(reVerbLead.ReplaceAllString(subj, ""), ":"))
	subj = strings.TrimSpace(reLongAside.ReplaceAllString(subj, " "))
	subj = strings.Join(strings.Fields(subj), " ")
	if reNotName.MatchString(subj) {
		return "", "" // a sentence's pieces ("Slightly", "popular and reliable weapon despite recent"), not a name
	}
	k = strings.ToLower(subj)
	subj = strings.TrimSpace(reHeadingLead.ReplaceAllString(subj, ""))
	if subj == "" || reHeadingSubj.MatchString(subj) || genericSubject(subj) || !GoodSubject(subj) {
		return "", "" // a section heading, a bare stat ("Damage") or a sentence's middle names nothing
	}
	// With its size when the source states it (tester audit
	// 2026-12-12: "Sentinel Strike" with no numbers).
	item = subj
	if what := changedWhat(f.Text); q.Numeric && what != "" && !strings.Contains(strings.ToLower(subj), strings.ToLower(what)) {
		// "Captain America: Increase Sentinel Strike shield throw damage
		// from 45 to 50": the hero and what changed (QA v0.94.5).
		subj = subj + ": " + what
		k = strings.ToLower(subj)
	}
	if c := q; c.Numeric && c.Subject != "" && !intel.GenericStat(c.Subject) && (simpleSize(f.Text) || c.UpTo) {
		c.Subject = subj // "Power Word: Shield", not "… Shield shield"
		item = strings.TrimSpace(intel.StripSectionLabel(c.Compact()))
	}
	return item, k
}

// pinnedFirst: the subjects that name a pinned value first, in order.
func pinnedFirst(xs []string, pins []string) []string {
	if len(pins) == 0 {
		return xs
	}
	var a, b []string
	for _, x := range xs {
		if PinOf(x, pins) != "" {
			a = append(a, x)
		} else {
			b = append(b, x)
		}
	}
	return append(a, b...)
}

// PinOf: the first pinned value a text names ("Mage Ice Barrier" → Mage).
func PinOf(text string, pins []string) string {
	t := " " + strings.ToLower(text) + " "
	for _, p := range pins {
		w := strings.ToLower(strings.TrimSpace(p))
		if w == "" {
			continue
		}
		for _, form := range []string{w, w + "s", w + "'s", w + "’s"} {
			for _, sep := range []string{" ", ":", ",", "."} {
				if strings.Contains(t, " "+form+sep) {
					return p
				}
			}
		}
	}
	return ""
}

// StoryPin: the pinned value a story is about (its headline or changes).
func StoryPin(s Story, pins []string) string {
	if len(pins) == 0 {
		return ""
	}
	if p := PinOf(s.Title, pins); p != "" {
		return p
	}
	for _, f := range s.Facts {
		if p := PinOf(f.Text, pins); p != "" {
			return p
		}
	}
	return ""
}

// reNum: numbers in a line (a size is only added when the line is simple
// enough to read it right: "from 45 to 50", not "Ranks 1 and 2 by 20% and
// Rank 3 by 10%").
var (
	reNum      = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
	reToWasNo  = regexp.MustCompile(`(?i)\bto\s+\d[\d.,]*\s*%?(?:\s+[A-Za-z]+){0,3}\s*\(was\s+\d`) // Blizzard: "to 20% (was 10%)"
	reFromToNo = regexp.MustCompile(`(?i)\bfrom\s+\d[\d.,]*\S*\s+to\s+\d`)
)

// simpleSize: one clear size: "from 45 to 50", or a single "by 20%".
func simpleSize(t string) bool {
	if loc := reToWasNo.FindStringIndex(t); loc != nil && !strings.Contains(t[:loc[0]], ",") && !strings.Contains(strings.ToLower(t[:loc[0]]), " by ") {
		return true // "reduced to 100% weapon damage (was 150%)": the first clause's own pair
	}
	if len(reNum.FindAllString(t, -1)) > 3 {
		return false
	}
	return reFromToNo.MatchString(t) || reToWasNo.MatchString(t) || (strings.Count(t, "%") == 1 && strings.Contains(strings.ToLower(t), " by "))
}

// Possessive: "Teamfight Tactics'", "Elden Ring's".
func Possessive(name string) string {
	if strings.HasSuffix(name, "s") || strings.HasSuffix(name, "S") {
		return name + "'"
	}
	return name + "'s"
}

// Announcements overtaken by their own launch (founder, 2026-12-14: Path
// of Exile 2 still showed "Fully Releases Soon - What You Need to Know"
// next to "1.0 Full Release is Here!"). Never present outdated news.
var (
	reSoon    = regexp.MustCompile(`(?i)\b(soon|upcoming|coming|countdown|approaching|ahead of|before (the )?(launch|release)|pre-?launch|what you need to know|arrives next week|next week|has a release date|release date (revealed|announced|set)?|arriv(es|ing) (on|in|next))\b`)
	reArrived = regexp.MustCompile(`(?i)\b(is (here|live|out)|are (here|live|out)|now live|out now|has (launched|arrived|released)|(fully )?released|launch(ed)? today|available now)\b`)
)

// dropSuperseded removes a "coming soon" story when a later story names
// the same thing as arrived (two or more shared words beyond the game's
// own name and the timing words).
func dropSuperseded(ss []Story, game string, dropped func(string)) []Story {
	ign := nameWords(game)
	words := func(t string) map[string]bool {
		out := map[string]bool{}
		for _, w := range significantWords(t) {
			if !ign[w] && !reSoon.MatchString(w) && !reArrived.MatchString(w) && !timingWord[strings.ToLower(w)] {
				out[stem(w)] = true // "Fully Releases" = "Full Release"
			}
		}
		// Short names count too ("Tau", "Ana"): capitalised, three letters.
		for _, w := range reShortName.FindAllString(t, -1) {
			if lw := strings.ToLower(w); !ign[lw] && !timingWord[lw] && !shortCommon[lw] {
				out[lw] = true
			}
		}
		return out
	}
	out := ss[:0:0]
	for i, s := range ss {
		gone := false
		if reSoon.MatchString(s.Title) && !reArrived.MatchString(s.Title) && !s.Published.IsZero() {
			ws := words(s.Title)
			for j, o := range ss {
				if j == i || !reArrived.MatchString(o.Title) || !o.Published.After(s.Published) {
					continue
				}
				shared := 0
				for w := range words(o.Title) {
					for v := range ws {
						// "ful"/"full", "releas"/"releas": the same word.
						if w == v || (len(w) >= 3 && len(v) >= 3 && (strings.HasPrefix(w, v) || strings.HasPrefix(v, w)) && min(len(w), len(v)) >= 3 && max(len(w), len(v))-min(len(w), len(v)) <= 2) {
							shared++
							break
						}
					}
				}
				// Two shared words, or every one the announcement has ("Tau
				// Arrives Next Week" is "Tau": audit v0.86, Warframe).
				if shared >= 2 || (shared >= 1 && shared == len(ws)) {
					gone = true
					break
				}
			}
		}
		if gone {
			dropped(s.Title)
			continue
		}
		out = append(out, s)
	}
	return out
}

var reShortName = regexp.MustCompile(`\b[A-Z][a-z]{2}\b`)

// shortCommon: three-letter title-case words that aren't names.
var shortCommon = map[string]bool{}

func init() {
	for _, w := range strings.Fields("the new now has are and for you its out get all one two big top how why who set day end off our may can see try buy win use own big bad old any few let got had was his her him she they yes not but per via way war") {
		shortCommon[w] = true
	}
}

// timingWord: words that only say when ("next week", "release date").
var timingWord = map[string]bool{"next": true, "week": true, "date": true, "arrives": true, "arriving": true, "has": true}

// sameEvent folds stories that report one event (audit v0.86, rule 2: say
// it once): Tarkov's outage came from 5 outlets as 5 rows; WoW Forever's
// podcast episode came as a video and a post. Within three days, two
// stories are one event when both report an outage, or both name the same
// distinctive two-word phrase ("Design Philosophy"). The later-listed one
// joins the first as a source; the official telling leads.
func sameEvent(ss []Story, game string) []Story {
	ign := nameWords(game)
	phrases := func(t string) map[string]bool {
		ws := significantWords(t)
		out := map[string]bool{}
		for i := 0; i+1 < len(ws); i++ {
			a, b := strings.ToLower(ws[i]), strings.ToLower(ws[i+1])
			if ign[a] || ign[b] || genericWord[a] || genericWord[b] || len(a) < 4 || len(b) < 4 {
				continue
			}
			out[stem(a)+" "+stem(b)] = true
		}
		return out
	}
	gone := make([]bool, len(ss))
	for i := range ss {
		if gone[i] || ss[i].Sponsored {
			continue
		}
		pi := phrases(ss[i].Title)
		for j := i + 1; j < len(ss); j++ {
			if gone[j] || ss[j].Sponsored {
				continue
			}
			a, b := ss[i], ss[j]
			if a.Published.IsZero() || b.Published.IsZero() || math.Abs(a.Published.Sub(b.Published).Hours()) > 72 {
				continue
			}
			same := reOutage.MatchString(a.Title) && reOutage.MatchString(b.Title)
			// A shared phrase makes one event only when the headlines are
			// mostly the same words, and never for patch posts or a
			// recurring headline ("Counter-Strike 2 Update" each week).
			if !same && a.Category != sources.CatPatch && b.Category != sources.CatPatch && !strings.EqualFold(a.Title, b.Title) && wordOverlap(a.Title, b.Title, ign) >= 0.6 {
				for p := range phrases(b.Title) {
					if pi[p] {
						same = true
						break
					}
				}
			}
			if !same {
				continue
			}
			if b.Official && !a.Official { // the developer's own telling leads
				ss[i], ss[j] = ss[j], ss[i]
				a, b = ss[i], ss[j]
				pi = phrases(a.Title)
			}
			m := &ss[i]
			m.Sources = uniq(append(append([]string{}, m.Sources...), b.Sources...))
			if b.Source != "" && !contains(m.Sources, b.Source) {
				m.Sources = append(m.Sources, b.Source)
			}
			m.MemberIDs = append(append([]string{}, m.MemberIDs...), append([]string{b.ID}, b.MemberIDs...)...)
			if len(m.Sources) >= 2 && m.Confidence < intel.Confirmed {
				m.Confidence = intel.Confirmed
			}
			gone[j] = true
		}
	}
	out := ss[:0:0]
	for i, s := range ss {
		if !gone[i] {
			out = append(out, s)
		}
	}
	return out
}

// wordOverlap: shared content words over the shorter headline's count.
func wordOverlap(a, b string, ign map[string]bool) float64 {
	set := func(t string) map[string]bool {
		out := map[string]bool{}
		for _, w := range significantWords(t) {
			if lw := strings.ToLower(w); !ign[lw] && !genericWord[lw] {
				out[stem(lw)] = true
			}
		}
		return out
	}
	x, y := set(a), set(b)
	if len(x) == 0 || len(y) == 0 {
		return 0
	}
	n := 0
	for w := range x {
		if y[w] {
			n++
		}
	}
	return float64(n) / float64(min(len(x), len(y)))
}

// reBrag: how many people are playing ("958,000 Concurrent Players!",
// "Sees Nearly a Million Players Online"); reBragUseful: unless it's about
// getting in (queues, servers).
var (
	reBrag       = regexp.MustCompile(`(?i)\b(concurrent players|players online|million players|player count|player records?|most-played|peak (of )?[\d,.]+ ?(k|players)?|copies sold|sold (over |more than |nearly )?[\d,.]+ ?(million|copies))\b|^[\d,.]+ (concurrent )?players!?$`)
	reBragUseful = regexp.MustCompile(`(?i)\b(queue|queues|server|servers|login|log in|capacity|realm)\b`)
)

// reCaption: a channel's social caption posted as a video title.
var reCaption = regexp.MustCompile(`(?i)^(ditto|pov|me when|tfw)\b|\bthis caption\b`)

// reOutage: a report that the game is down.
var reOutage = regexp.MustCompile(`(?i)\b(servers? (are |go |went )?(down|offline)|offline|outage|unplayable|downtime|taken offline|can'?t (log ?in|connect)|login (issues|problems)|unscheduled maintenance)\b`)

// genericWord: words too common to make two headlines one event.
var genericWord = map[string]bool{"patch": true, "notes": true, "update": true, "updates": true, "season": true, "hotfix": true, "hotfixes": true,
	"raid": true, "raids": true, "event": true, "events": true, "guide": true, "best": true, "build": true, "builds": true, "players": true,
	"game": true, "live": true, "release": true, "launch": true, "week": true, "changes": true, "change": true, "server": true, "servers": true,
	"maintenance": true, "available": true, "free": true, "bundle": true, "bundles": true, "watch": true, "video": true, "trailer": true,
	"news": true, "today": true, "weekly": true, "class": true, "classes": true, "tuning": true, "buffs": true, "nerfs": true, "coming": true}

// stem: a word without its common English ending ("releases" → "releas",
// "fully" → "full", "release" → "releas").
func stem(w string) string {
	w = strings.ToLower(w)
	for _, suf := range []string{"ly", "es", "ed", "s", "e"} {
		if len(w) > len(suf)+2 && strings.HasSuffix(w, suf) {
			return strings.TrimSuffix(w, suf)
		}
	}
	return w
}

var (
	reHashtag     = regexp.MustCompile(`\s#[\p{L}_][\p{L}\p{N}_]*`)
	reTrailingSep = regexp.MustCompile(`[\s|\-–—:]+$`)
	reLeadingSep  = regexp.MustCompile(`^[\s|\-–—:]+`)
)

// TidyHeadline: a headline as a reader wants it (content audit 2026-12-14
// R8): no hashtags ("Anastasya's Character Trailer #Anastasya
// #TeyvatVSPhanes"), no game name hanging off either end ("ELDEN RING -
// Community Quests", "… | Genshin Impact") when the rest says enough, and
// no dangling separator. Numbers after "#" ("Community Update #36") stay.
func TidyHeadline(t, game string) string {
	t = strings.TrimSpace(reHashtag.ReplaceAllString(" "+t, ""))
	if game != "" {
		g := strings.ToLower(game)
		lt := strings.ToLower(t)
		if i := strings.LastIndex(lt, g); i > 0 && i+len(g) == len(lt) {
			if rest := reTrailingSep.ReplaceAllString(t[:i], ""); len(rest) < len(t[:i]) && strings.ContainsAny(t[len(rest):i], "|-–—") && len(strings.Fields(rest)) >= 3 {
				t = rest
			}
		}
		if strings.HasPrefix(strings.ToLower(t), g) {
			rest := t[len(g):]
			if r := reLeadingSep.ReplaceAllString(rest, ""); len(r) < len(rest) && strings.ContainsAny(rest[:len(rest)-len(r)], "|-–—") && len(strings.Fields(r)) >= 2 {
				t = r
			}
		}
	}
	return strings.TrimSpace(reTrailingSep.ReplaceAllString(t, ""))
}

// capGeneralSites: a general news site's game tag (Dexerto) brings codes,
// TikTok and drama to 13 games; at most its 3 newest stories from the
// last 30 days count, and none is ever Meta (content audit 2026-12-14 §6:
// Genshin's Dexerto items had a median age of 220 days).
func capGeneralSites(items []sources.Item, now time.Time) []sources.Item {
	general := func(it sources.Item) bool {
		return strings.HasPrefix(it.ID, "dexerto") || strings.EqualFold(it.Source, "Dexerto")
	}
	var gen []int
	for i, it := range items {
		if general(it) {
			gen = append(gen, i)
		}
	}
	if len(gen) == 0 {
		return items
	}
	sort.SliceStable(gen, func(a, b int) bool { return items[gen[a]].Published.After(items[gen[b]].Published) })
	// Three articles, not three items: copies of one article (its game
	// feed and the site feed) count once, and a junk headline the briefing
	// drops anyway ("actor", "CEO") takes no place (QA v0.94.7-RC3:
	// GTA VI's cut-locations story came twice, and a GTA 5 actor story and
	// a Witcher 4 story, both dropped later, pushed it out).
	keep := map[int]bool{}
	articles := map[string]bool{}
	for _, i := range gen {
		if !now.IsZero() && now.Sub(items[i].Published) > 30*24*time.Hour {
			continue
		}
		a := canonicalURL(items[i].URL)
		if a == "" {
			a = normTitle(items[i].Title)
		}
		if !articles[a] {
			if len(articles) == 3 {
				continue
			}
			if intel.JunkHeadline(items[i].Title) && !items[i].Official {
				continue // dropped later anyway: takes no place
			}
			articles[a] = true
		}
		keep[i] = true
	}
	out := make([]sources.Item, 0, len(items))
	for i, it := range items {
		if general(it) && (!keep[i] || intel.Classify(it) == intel.Meta) {
			continue // never Meta
		}
		out = append(out, it)
	}
	return out
}

// GeneralSite: a story from a general news site, never Meta.
func GeneralSite(s Story) bool {
	return strings.HasPrefix(s.ID, "dexerto") || strings.EqualFold(s.Source, "Dexerto")
}

// DayLabel: "Dec 20", or "Dec 20, 2025" when it isn't this year (PQ-12,
// 2026-12-14: Stardew's "Latest · Dec 20" was a 2025 patch).
func DayLabel(t, now time.Time) string {
	if t.Year() == now.Year() {
		return t.Format("Jan 2")
	}
	return t.Format("Jan 2, 2006")
}

// reBuilderPost: a developer forum's tooling news (Roblox DevForum: "Open
// Cloud Memory Stores: Hash Map", "Character Controller Library",
// "Materials: Coat, Occlusion", "Badges Updates"). Players don't act on it.
var (
	reBuilderPost  = regexp.MustCompile(`(?i)\b(open cloud|api|apis|sdk|luau|studio|scripting|library|libraries|engine|creator (hub|store|dashboard|analytics|rewards)|developer|devex|memory stores?|datastores?|materials?|badges?|assets?|plugins?|terrain|rendering|physics|avatar (creation|auto[- ]setup)|monetization|analytics|ugc|beta (feature|program)|deprecat\w*|migration|rollout of|text ?chat|in-experience|experience (events|guidelines)|marketplace fees?|commissions?|toolbox)\b`)
	rePlayerFacing = regexp.MustCompile(`(?i)\b(event|hunt|holiday|free item|codes?|safety for (players|users)|parental|age (check|verification)|outage|down)\b`)
)

// StripPromo drops a creator's sponsor read from a summary (B71,
// 2026-12-14: a Diablo IV tier list summed up as "Download Invokers here:
// Your free Lusis Welcome Pack…"). The video's own text stays.
func StripPromo(s string) string {
	if !reSponsorRead.MatchString(s) {
		return s
	}
	var keep []string
	for _, ln := range reSentenceSplit.Split(s, -1) {
		if ln = strings.TrimSpace(ln); ln != "" && !reSponsorRead.MatchString(ln) {
			keep = append(keep, ln)
		}
	}
	return strings.Join(keep, " ")
}

var (
	reSponsorRead   = regexp.MustCompile(`(?i)\b(download [\w' -]{1,30} (here|now|for free)|(free|exclusive) [\w' -]{0,30}(welcome|starter) (pack|bundle|kit)|sponsored by|thanks to [\w' -]{1,30} for sponsoring|this video is sponsored|use (my |the )?code\b|promo code|affiliate link|link (is )?in (the )?description|join (my|the) (discord|patreon|channel membership)|become a member|support (me|the channel) on|patreon\.com|\bmerch\b|% off)`)
	reSentenceSplit = regexp.MustCompile(`(?:[.!?]\s+|\n+)`)
)

func unescapeStory(s *Story) {
	s.Title = unescape(s.Title)
	s.Summary = unescape(s.Summary)
	for i := range s.Highlights {
		s.Highlights[i] = NoRepeatedName(unescape(s.Highlights[i]))
	}
	for i := range s.Facts {
		s.Facts[i].Text = NoRepeatedName(unescape(s.Facts[i].Text))
	}
}

func unescape(t string) string {
	if !strings.Contains(t, "&") {
		return t
	}
	return html.UnescapeString(html.UnescapeString(t)) // "&amp;#39;" too
}

// NoRepeatedName: a heading joined to its first sentence names the subject
// twice ("Chathoa Chathoa now uses Gifts from Beyond 3 times", v0.92 QA
// B85, 2026-12-15). Keeps one.
func NoRepeatedName(t string) string {
	w := strings.Fields(t)
	for n := 4; n >= 1; n-- { // the longest repeated name first
		if len(w) < 2*n+1 {
			continue
		}
		r, _ := utf8.DecodeRuneInString(w[0])
		if !unicode.IsUpper(r) {
			return t
		}
		same := true
		for i := 0; i < n; i++ {
			a := strings.TrimRight(w[i], "'’s")
			b := strings.TrimRight(w[n+i], "'’s")
			if a != b {
				same = false
				break
			}
		}
		if same {
			return strings.Join(w[n:], " ")
		}
	}
	return t
}

// saidOnce: a line two posts share is said once, by the higher-ranked one,
// in highlights and in parsed changes (R6, 2026-12-15).
func saidOnce(b *Briefing) {
	said := map[string]bool{}
	for i := range b.Stories {
		hs := b.Stories[i].Highlights[:0:0]
		for _, h := range b.Stories[i].Highlights {
			if !b.Stories[i].Official && ReportedSpeech(h) {
				continue // a press story's quote or narration (QA v0.94.6-RC3)
			}
			k := strings.ToLower(strings.Join(strings.Fields(h), " "))
			if len(k) >= 24 && said[k] {
				continue
			}
			said[k] = true
			hs = append(hs, h)
		}
		b.Stories[i].Highlights = hs
	}
	// The same for parsed changes, which What's New shows in place of
	// highlights (the live gate, 2026-12-15: Rocket League's "Season
	// Start" line twice).
	saidFact := map[string]bool{}
	for i := range b.Stories {
		fs := b.Stories[i].Facts[:0:0]
		for _, f := range b.Stories[i].Facts {
			if !b.Stories[i].Official && ReportedSpeech(f.Text) {
				continue // a press story's quote or narration is not a fact (QA v0.94.6-RC3)
			}
			k := strings.ToLower(strings.Join(strings.Fields(f.Text), " "))
			if len(k) >= 24 && saidFact[k] {
				continue
			}
			saidFact[k] = true
			fs = append(fs, f)
		}
		b.Stories[i].Facts = fs
	}
}

// ReportedSpeech: a press story's sentence that reports what someone said
// or narrates ("Blizzard claims the WoW: Forever patch \"reduced…\"", "The
// Wild King, who was supposed to…", "Over on the MMO's forums, one sums
// the situation up"), not a change or fact AFKed can state as its own
// (QA v0.94.6-RC2/RC3: GamesRadar+ on WoW Forever, as the catch-up line,
// in Patch Notes & Hotfixes and on Raids).
func ReportedSpeech(text string) bool { return intel.ReportedSpeech(text) }

// announced: official posts from the last 45 days that the stories don't
// already hold. Coming up reads them for a start date they state (B93).
func announced(in Input, fresh []Story) []Story {
	have := map[string]bool{}
	for _, s := range fresh {
		have[s.ID] = true
		for _, id := range s.MemberIDs {
			have[id] = true
		}
	}
	var out []Story
	for _, it := range in.Items {
		if have[it.ID] || it.Undated || it.Published.IsZero() || !(it.Official || it.Kind == "official") {
			continue
		}
		if it.Published.Before(in.Now.AddDate(0, 0, -45)) {
			// An older post whose date is still ahead or started this week
			// stays known to Coming up, whatever else is on the page (QA
			// v0.94.8-RC2 check: Frostpunk 2's "The Surge: Third Expansion
			// Arrives December 14th", posted Nov 2, left Coming up as soon
			// as three new videos filled the page).
			loc := in.Now.Location()
			start, ok := announcedStart(Story{Item: it}, loc)
			if !ok || it.Published.Before(in.Now.AddDate(-1, 0, 0)) || start.Before(in.Now.AddDate(0, 0, -startedDays)) {
				continue
			}
		}
		out = append(out, Story{Item: it})
	}
	return out
}

// One rule for every change line (v0.93.4 QA B15–B18, LEARNED_RULES R9):
// a change names what changed and, when it gives numbers, they differ.
var (
	// reNoOp: "45% → 45%", "10 ⇒ 10": the same value both sides.
	reNoOp = regexp.MustCompile(`(\d+(?:\.\d+)?%?)\s*(?:→|->|⇒|to)\s*(\d+(?:\.\d+)?%?)`)
	// reCountLine: a tally, not a change ("Over 250 items buffed",
	// "▲ Paladin (3 changes)").
	reCountLine = regexp.MustCompile(`(?i)^(over|more than|nearly|about|around)?\s*\d+\+?\s+(more\s+)?(items?|changes?|buffs?|nerfs?|abilities|talents?|spells?|cards?|heroes|champions?|agents?|weapons?)\b|\(\d+ changes?\)`)
	// reTeaser: a link to another article, not a change ("Related
	// Articles: Warden buffs … coming soon").
	reTeaser = regexp.MustCompile(`(?i)related articles?|coming soon|read more|learn more|^see also`)
)

// reStatFirst: a change that starts with the stat, not the thing
// ("Damage Reduction", "First draw time increased"; R9).
var reStatFirst = regexp.MustCompile(`(?i)^(increased|decreased|reduced|raised|lowered|damage( reduction| mitigated)?|cooldown|duration|range|cost|first draw|fire rate|reload|movement speed|attack speed)\b`)

// ChangeLineOK: a change line may be shown as a change.
func ChangeLineOK(t string) bool {
	if reTeaser.MatchString(t) || reCountLine.MatchString(strings.TrimLeft(t, "▲▼ ")) || reStatFirst.MatchString(strings.TrimLeft(t, "▲▼ ")) {
		return false
	}
	if ms := reNoOp.FindAllStringSubmatch(t, -1); len(ms) > 0 {
		same := true
		for _, m := range ms {
			if m[1] != m[2] {
				same = false
			}
		}
		if same {
			return false // "Topple Percent To AoE 45% → 45%"
		}
	}
	return true
}

// hasOfficial: the page has an official update (a story or the latest
// patch card).
func hasOfficial(b Briefing) bool {
	if b.LatestPatch != nil && (b.LatestPatch.Official || b.LatestPatch.Confidence >= intel.Official) {
		return true
	}
	for _, s := range b.Stories {
		if s.Official || s.Confidence >= intel.Official {
			return true
		}
	}
	return false
}

// eventReports: Briefing.Reports.
func eventReports(in Input, fresh []Story) []Story {
	have := map[string]bool{}
	for _, s := range fresh {
		have[s.ID] = true
		for _, id := range s.MemberIDs {
			have[id] = true
		}
	}
	var out []Story
	for _, it := range in.Items {
		if have[it.ID] || it.Official || it.Kind == "official" || it.Kind == "video" || it.Published.IsZero() || in.Now.Sub(it.Published) > 7*24*time.Hour || it.Published.After(in.Now) {
			continue
		}
		text := it.Title + " " + it.Summary
		if reEventName.MatchString(text) && reEventReport.MatchString(text) {
			out = append(out, Story{Item: it})
		}
	}
	return out
}

var reLowerWord = regexp.MustCompile(`\b[a-z][a-z'’-]{2,}\b`)

// lowerWords: every word the items use in lower case.
func lowerWords(items []sources.Item) map[string]bool {
	m := map[string]bool{}
	for _, it := range items {
		for _, t := range append([]string{it.Title, it.Summary}, it.Highlights...) {
			for _, w := range reLowerWord.FindAllString(t, -1) {
				m[w] = true
			}
		}
		for _, ch := range it.Chapters {
			for _, w := range reLowerWord.FindAllString(ch.Title, -1) {
				m[w] = true
			}
		}
	}
	return m
}

// offVideoOtherGame: an official video from a channel not named after the
// game, whose title and description never name the game.
func offVideoOtherGame(it sources.Item, terms []string) bool {
	if len(terms) == 0 || !(it.Kind == "video" || strings.Contains(it.URL, "youtube.com/")) || !(it.Official || it.Role == "official") {
		return false
	}
	ch := it.Channel + " " + it.Source
	if sources.MentionsAny(ch, terms) || channelNamesGame(ch, terms) {
		return false
	}
	return !sources.MentionsAny(it.Title+" "+it.Summary, terms)
}

// channelNamesGame: the channel's name holds the game's, spaces and
// punctuation aside ("PlayOverwatch", "dota2", "HelloGamesTube" doesn't):
// QA v0.95.2-RC5, Overwatch 2's own "Our Happy Holiday Event is live now!"
// was dropped as another game's video.
func channelNamesGame(ch string, terms []string) bool {
	c := squash(ch)
	for _, t := range terms {
		if q := squash(t); len(q) >= 4 && strings.Contains(c, q) {
			return true
		}
	}
	return false
}

func squash(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// otherEdition: a video about a separate edition of the game (QA v0.95.2-RC3
// and RC4: "APEX LEGENDS MOBILE IS BACK!?" on Apex Legends, "Rust Console"
// on Rust, "PUBG Mobile I BGMI" on PUBG). The catalog game is that edition
// only when its own name says so.
func otherEdition(it sources.Item, name string, terms []string) bool {
	if !(it.Kind == "video" || strings.Contains(it.URL, "youtube.com/")) || reEditionWord.MatchString(name) {
		return false
	}
	t := it.Title
	if reBGMI.MatchString(t) {
		return true
	}
	for _, g := range append([]string{name, ShortName(name)}, terms...) {
		if len(g) < 3 {
			continue
		}
		if re, err := regexp.Compile(`(?i)\b` + regexp.QuoteMeta(g) + `\s+(mobile|console( edition)?|pocket edition|lite|new state)\b`); err == nil && re.MatchString(t) {
			return true
		}
		// As a hashtag too (QA v0.95.2-RC6: "...Delta Force #deltaforcemobile").
		if q := squash(g); len(q) >= 3 {
			for _, tag := range reEdHashtag.FindAllString(t, -1) {
				if h := strings.ToLower(tag[1:]); strings.HasPrefix(h, q) && reEditionTag.MatchString(h[len(q):]) {
					return true
				}
			}
		}
	}
	return false
}

var (
	reEdHashtag  = regexp.MustCompile(`#[\p{L}\p{N}_]+`)
	reEditionTag = regexp.MustCompile(`^(mobile|console(edition)?|pocketedition|lite|newstate)$`)
)

var (
	reEditionWord = regexp.MustCompile(`(?i)\b(mobile|console edition|pocket edition|lite)\b`)
	reBGMI        = regexp.MustCompile(`\bBGMI\b|(?i)\bbattlegrounds mobile\b`)
)

// OtherEdition: the video is about another edition of the game (Apex
// Legends Mobile, Rust Console Edition, BGMI), for the quality gate (R33).
func OtherEdition(it sources.Item, name string) bool { return otherEdition(it, name, nil) }

// ytID: a YouTube link's video ID ("" when it isn't one).
func ytID(u string) string {
	if m := reYTID.FindStringSubmatch(u); m != nil {
		return m[1]
	}
	return ""
}

var reYTID = regexp.MustCompile(`(?:youtube\.com/(?:watch\?(?:.*&)?v=|shorts/|embed/)|youtu\.be/)([A-Za-z0-9_-]{11})`)
