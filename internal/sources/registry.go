package sources

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"
)

// SourceInfo is a content adapter's registry entry (master handoff §06):
// terms, allowed fields, attribution, refresh TTL, request limits and a
// kill switch. A source not in the registry can't ship (docs/SOURCES.md).
type SourceInfo struct {
	ID            string
	Name          string
	TermsURL      string
	TermsChecked  string // date the terms were last read
	AllowedFields []string
	Attribution   string
	TTL           time.Duration // don't refetch a game sooner than this
	MaxPerDay     int           // per install
}

// Registry lists every approved adapter.
var Registry = map[string]SourceInfo{
	"steam-news": {
		ID:            "steam-news",
		Name:          "Steam News",
		TermsURL:      "https://steamcommunity.com/dev/apiterms",
		TermsChecked:  "2026-12-06",
		AllowedFields: []string{"title", "excerpt (≤3 sentences of ≤200 chars, cleaned; founder text rule 2026-12-07)", "date", "link to original"},
		Attribution:   "Steam News · Official",
		TTL:           20 * time.Minute,
		MaxPerDay:     300,
	},
	"game-feeds": {
		ID:            "game-feeds",
		Name:          "Public game feeds (RSS/Atom)",
		TermsURL:      "docs/SOURCES.md#public-feeds",
		TermsChecked:  "2026-12-06",
		AllowedFields: []string{"title", "excerpt (≤3 sentences of ≤200 chars, cleaned; founder text rule 2026-12-07)", "date", "link to original", "site name"},
		Attribution:   "site name on every card",
		TTL:           30 * time.Minute,
		MaxPerDay:     400,
	},
	// AFKed's own static data on afked.ai (built in CI from permitted
	// sources, e.g. weekly WoW class builds from Warcraft Logs).
	"afked-data": {
		ID:            "afked-data",
		Name:          "AFKed data (afked.ai)",
		TermsURL:      "https://afked.ai/terms/",
		TermsChecked:  "2026-12-07",
		AllowedFields: []string{"class/spec build shares, sample sizes, most-used gear and enchants, top-log links (from Warcraft Logs, attributed)", "WoW Retail talent trees (Blizzard Game Data API via CI, credited to Blizzard, never older than 30 days, never in ads)"},
		Attribution:   "Warcraft Logs (via AFKed's weekly summary), linked",
		TTL:           24 * time.Hour,
		MaxPerDay:     4,
	},
	// Top videos per game from the YouTube Data API, built once a day in CI
	// (cmd/videosnap) and served as one file on afked.ai: players' PCs
	// never call YouTube or hold a key (founder, 2026-12-14).
	"top-videos": {
		ID:            "top-videos",
		Name:          "Top videos (YouTube Data API, via afked.ai)",
		TermsURL:      "https://developers.google.com/youtube/terms/api-services-terms-of-service",
		TermsChecked:  "2026-12-14",
		AllowedFields: []string{"video title, channel name, view count, publish date and thumbnail, unaltered, linked to the video on YouTube; refreshed within 30 days"},
		Attribution:   "YouTube and the channel on every video",
		TTL:           12 * time.Hour,
		MaxPerDay:     4,
	},
	// Riot Data Dragon: League of Legends official static data (no key).
	"ddragon": {
		ID:            "ddragon",
		Name:          "Riot Data Dragon",
		TermsURL:      "https://developer.riotgames.com/policies/general",
		TermsChecked:  "2026-12-07",
		AllowedFields: []string{"champion names", "champion square icons (shown next to patch changes)"},
		Attribution:   "Riot Games (game assets), per Riot's developer policies",
		TTL:           7 * 24 * time.Hour,
		MaxPerDay:     4,
	},
	// Meta V2 statistical source (Dota 2). Free public API, no key; one
	// cached heroStats call per 12 h per PC. docs/SOURCE-VALIDATION.md.
	"steamsearch": {
		ID:            "steamsearch",
		Name:          "Steam store search (game identity)",
		TermsURL:      "https://store.steampowered.com/subscriber_agreement/",
		TermsChecked:  "2026-12-08",
		AllowedFields: []string{"Steam app ID and store name for a game AFKed detected but doesn't recognise (identity only; news comes from Steam News)"},
		Attribution:   "Valve / Steam (store data)",
		TTL:           30 * 24 * time.Hour,
		MaxPerDay:     20,
	},
	"opendota": {
		ID:            "opendota",
		Name:          "OpenDota",
		TermsURL:      "https://www.opendota.com/api-keys",
		TermsChecked:  "2026-12-07",
		AllowedFields: []string{"hero name", "roles", "aggregate win rate and match count by rank bracket", "link to OpenDota"},
		Attribution:   "OpenDota (public match statistics), linked",
		TTL:           6 * time.Hour, // meta sites: 6 h (founder, 2026-12-11)
		MaxPerDay:     4,
	},
}

// Errors from Guard.
var (
	ErrDisabled    = errors.New("source disabled by kill switch")
	ErrBackoff     = errors.New("source backing off after errors")
	ErrDailyLimit  = errors.New("daily request limit reached")
	ErrNotModified = errors.New("not modified")
)

// Guard wraps a Fetcher with the registry's limits: kill switch, daily cap
// and exponential backoff with jitter after failures (max 6 h).
type Guard struct {
	Fetcher
	Info     SourceInfo
	Disabled func(id string) bool // kill switch (catalog "disabledSources")
	Now      func() time.Time

	mu       sync.Mutex
	next     time.Time
	failures int
	day      string
	count    int
}

// NewGuard wraps f using its registry entry.
func NewGuard(f Fetcher, id string) *Guard {
	return &Guard{Fetcher: f, Info: Registry[id], Now: time.Now}
}

// Covers reports whether the wrapped fetcher has content for this game.
func (g *Guard) Covers(gameKey string, appID int) bool { return Covers(g.Fetcher, gameKey, appID) }

// Covers asks a fetcher whether it has content for a game. Fetchers that
// don't say are assumed to cover Steam games only.
func Covers(f Fetcher, gameKey string, appID int) bool {
	if c, ok := f.(interface{ Covers(string, int) bool }); ok {
		return c.Covers(gameKey, appID)
	}
	return appID != 0
}

// Fetch implements Fetcher with limits applied.
func (g *Guard) Fetch(ctx context.Context, gameKey string, appID int) ([]Item, error) {
	if g.Disabled != nil && g.Disabled(g.Info.ID) {
		return nil, ErrDisabled
	}
	now := g.Now()
	g.mu.Lock()
	if now.Before(g.next) {
		g.mu.Unlock()
		return nil, ErrBackoff
	}
	if d := now.Format("2006-01-02"); d != g.day {
		g.day, g.count = d, 0
	}
	if g.Info.MaxPerDay > 0 && g.count >= g.Info.MaxPerDay {
		g.mu.Unlock()
		return nil, ErrDailyLimit
	}
	g.count++
	g.mu.Unlock()

	items, err := g.Fetcher.Fetch(ctx, gameKey, appID)

	g.mu.Lock()
	defer g.mu.Unlock()
	if err != nil && !errors.Is(err, ErrNotModified) && ctx.Err() == nil {
		g.failures++
		d := time.Minute << min(g.failures-1, 9) // 1m, 2m, 4m … capped below
		if d > 6*time.Hour {
			d = 6 * time.Hour
		}
		d += time.Duration(rand.Int63n(int64(d / 4))) // jitter: installs don't retry in lockstep
		g.next = now.Add(d)
	} else if err == nil || errors.Is(err, ErrNotModified) {
		g.failures, g.next = 0, time.Time{}
	}
	return items, err
}
