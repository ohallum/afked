// Package catalog holds the curated list of known games, the exe names used
// to recognise them when no launcher library is readable, and the mapping
// from a game to its approved content sources.
//
// The catalog ships embedded in the binary so the app works offline on first
// run. A later milestone adds signed updates fetched from a static file host
// (see docs/adr/0004-catalog-updates.md); there is no server-side component.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

//go:embed catalog.json
var embedded []byte

// communities.json is generated in CI by cmd/afked-validate -communities
// (top Discord servers per game, verified with Discord's invite lookup).
//
//go:embed communities.json
var embeddedCommunities []byte

//go:embed discord_candidates.json
var embeddedCandidates []byte

// DiscordCandidates returns the candidate invites per game key.
func DiscordCandidates() (map[string][]DiscordCandidate, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(embeddedCandidates, &raw); err != nil {
		return nil, err
	}
	out := map[string][]DiscordCandidate{}
	for k, v := range raw {
		if strings.HasPrefix(k, "_") {
			continue
		}
		var cs []DiscordCandidate
		if err := json.Unmarshal(v, &cs); err != nil {
			return nil, fmt.Errorf("discord_candidates %s: %w", k, err)
		}
		out[k] = cs
	}
	return out, nil
}

// CommunitiesFor returns the verified top Discord servers for a game key
// (edition keys fall back to the base game), most members first.
func (c *Catalog) CommunitiesFor(key string) []Community {
	// Another game's community never lists here (audit 2026-12-14: a GTA
	// VI Discord in GTA V's Community tab): the same off-topic check as
	// the news.
	g0 := c.LookupKey(key)
	own := func(cs []Community) []Community {
		var out []Community
		for _, cm := range cs {
			// A series-wide server ("Age of Empires" for Age of Empires II)
			// is the game's own.
			series := false
			if g0 != nil {
				own, name := topicWords(g0.Name), " "+topicWords(cm.Name)+" "
				base := own
				if i := strings.LastIndexByte(own, ' '); i > 0 {
					base = own[:i] // "monster hunter wilds" → "monster hunter"
				}
				series = strings.HasPrefix(" "+own+" ", name) || (strings.Contains(base, " ") && strings.Contains(name, " "+base+" "))
			}
			if series || !c.OffTopic(key, cm.Name) {
				out = append(out, cm)
			}
		}
		return out
	}
	if cs, ok := c.top[key]; ok {
		return own(cs)
	}
	if i := strings.Index(key, "@"); i > 0 {
		if cs, ok := c.top[key[:i]]; ok {
			return own(cs)
		}
	}
	if g := c.LookupKey(key); g != nil {
		var out []Community
		for _, cm := range g.Communities {
			if cm.Verified != "" {
				out = append(out, cm)
			}
		}
		return own(out)
	}
	return nil
}

// Game is one curated catalog entry.
type Game struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SteamAppID int    `json:"steamAppID,omitempty"`
	// Developer: the studio that posts the game's official Steam news,
	// credited on those posts ("Psyonix on Steam", QA v0.94.3).
	Developer string   `json:"developer,omitempty"`
	Exe       []string `json:"exe,omitempty"`
	Aliases   []string `json:"aliases,omitempty"`
	// Siblings: other games of the same franchise or publisher whose news
	// lands in this game's sources (official posts included): a headline
	// naming one and not this game is about that one (PQ-11, 2026-12-14).
	Siblings []string `json:"siblings,omitempty"`
	// Content sources beyond Steam News (founder decision 2026-12-06).
	Subreddits []string `json:"subreddits,omitempty"`
	YouTube    []string `json:"youtube,omitempty"` // channel usernames (feeds/videos.xml?user=)
	// Creators: YouTube handles of the creators who cover this game; their
	// recent videos are ranked by views for the Media tab.
	Creators []string     `json:"creators,omitempty"`
	Feeds    []FeedSource `json:"feeds,omitempty"`    // game-specific sites (e.g. Wowhead)
	Keywords []string     `json:"keywords,omitempty"` // for filtering general news sites; default: name + aliases
	// Search: extra names players type to find the game in AFKed's search
	// ("r6", "siege", "dbd"); search only, never detection or news terms.
	Search []string `json:"search,omitempty"`
	// Tags describe the game for Game Discovery ("shooter", "battle royale").
	Tags []string `json:"tags,omitempty"`
	// Blurb: one factual line used in Game Discovery.
	Blurb string `json:"blurb,omitempty"`
	// Editions of the same game (WoW Retail / Classic / Forever): resolved
	// from the running exe's path; each keeps only its own intelligence.
	Editions []Edition `json:"editions,omitempty"`
	// SkipNewsSites: general news sites are not useful for this game.
	SkipNewsSites bool `json:"skipNewsSites,omitempty"`
	// Communities: official community servers (Discord). Shown only once
	// Verified holds the date a check confirmed Discord marks the server
	// as verified/official (cmd/afked-validate, once per CI run).
	Communities []Community `json:"communities,omitempty"`
	// Family: games that run as one product (Call of Duty HQ and the
	// games inside it). Detection never treats a hand-off within a family
	// as a new game; Hub marks the family's launcher-like shell.
	Family string `json:"family,omitempty"`
	// NewsSteamAppID: the Steam app this game's news is posted under, when
	// it isn't its own (DLC-style entries such as Black Ops 7).
	NewsSteamAppID int  `json:"newsSteamAppID,omitempty"`
	Hub            bool `json:"hub,omitempty"`
	// Canonical: the key this entry resolves to when it is a title or
	// edition of another game (v0.71 P0.2: Black Ops 7 → steam-1938090@bo7,
	// WoW Classic's own exe → bnet-wow@classic). Kept as an entry for its
	// exe names, its site page and its profile.
	Canonical string `json:"canonical,omitempty"`
	// Status: where the game stands, when that's the most important thing
	// to know (live service ended, servers closing, early access). Stated
	// in AFKed's words from the developer's own post, which is linked.
	Status *GameStatus `json:"status,omitempty"`
	// PC: "unreleased" for a game that is not out on PC yet (GTA VI,
	// PS5 and Xbox only). Kept so its news is still recognized as another
	// game's (a GTA VI trailer never lands in GTA V's briefing), but never
	// listed as a PC game to open: search, Discover, Build Lab, the site's
	// game pages and counts, and the quality gate skip it (v0.95.0 R27).
	PC string `json:"pc,omitempty"`
}

// PCUnreleased is the PC value of a game that is not out on PC yet.
const PCUnreleased = "unreleased"

// OnPC: the game is out on PC, so it belongs in the playable PC catalog.
func (g *Game) OnPC() bool { return g.PC != PCUnreleased }

// Playable: the catalog games that are out on PC (the playable PC
// catalog). Every list a player browses or opens comes from here.
func (c *Catalog) Playable() []*Game {
	out := make([]*Game, 0, len(c.Games))
	for i := range c.Games {
		if c.Games[i].OnPC() {
			out = append(out, &c.Games[i])
		}
	}
	return out
}

// GameStatus is a curated, sourced line about the game's state.
type GameStatus struct {
	Text   string `json:"text"`
	Source string `json:"source"` // who said it ("Bungie")
	URL    string `json:"url"`    // the developer's post
	Date   string `json:"date"`   // YYYY-MM-DD of that post
}

// FamilyOf returns a game's family ("" = none) and whether it is the hub.
func (c *Catalog) FamilyOf(key string) (string, bool) {
	if g := c.LookupKey(key); g != nil {
		_, ed := SplitKey(key)
		return g.Family, g.Hub && ed == "" // a hub's title is not the hub
	}
	return "", false
}

// Community is an official community destination (link-out only).
type Community struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Verified string `json:"verified,omitempty"` // YYYY-MM-DD of the last successful verification
	Members  int    `json:"members,omitempty"`  // approximate, from Discord's invite lookup
	Official bool   `json:"official,omitempty"` // Discord marks it VERIFIED or PARTNERED
}

// DiscordCandidate is an invite to check (discord_candidates.json).
type DiscordCandidate struct {
	Code   string `json:"code"`
	Expect string `json:"expect,omitempty"` // the server name must contain this (else a game term)
}

// FeedSource is a public RSS/Atom feed.
type FeedSource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	Kind string `json:"kind"` // official | community | press | video
	// Role in the game's ecosystem, used by the intelligence engine:
	// official | dev | site (dedicated game site) | meta | guide | press | creator | community
	Role string `json:"role,omitempty"`
	// Verified: date the feed was confirmed to return items ("" = unverified;
	// the self-test reports every feed on a real PC).
	Verified string `json:"verified,omitempty"`
	Max      int    `json:"max,omitempty"`
	// LinkPattern: for official news pages without RSS (see sources/page.go).
	LinkPattern string `json:"linkPattern,omitempty"`
	// TitlesOnly: read only the list's headlines, dates and links; never
	// open the articles (a site whose terms restrict reproducing content:
	// Ubisoft, founder 2026-12-16).
	TitlesOnly bool `json:"titlesOnly,omitempty"`
	// PostPath: a news page whose list is in its page data (PUBG's Nuxt
	// state: postId, title, createdAt); articles live at PostPath+postId.
	PostPath string `json:"postPath,omitempty"`
}

// Catalog is the parsed catalog with lookup indexes.
type Catalog struct {
	// top: verified top Discord servers per game key (communities.json).
	top               map[string][]Community
	Version           int          `json:"version"`
	Updated           string       `json:"updated"`
	IgnoreSteamAppIDs []int        `json:"ignoreSteamAppIDs"`
	IgnoreExeNames    []string     `json:"ignoreExeNames"`
	DisabledSources   []string     `json:"disabledSources"`        // kill switch, shipped with catalog updates
	IgnoreSteamDirs   []string     `json:"ignoreSteamInstallDirs"` // Steam tool folders (never games)
	NewsSites         []FeedSource `json:"newsSites"`              // general gaming news, filtered per game by keywords
	Games             []Game       `json:"games"`

	byExe      map[string]*Game
	byName     map[string]*Game
	bySteam    map[int]*Game
	ignoreExe  map[string]bool
	ignoreApps map[int]bool
	// OffTopic index (topic.go), built on first use.
	topicOnce  sync.Once
	topicOwn   map[string][]string
	topicOther map[string][]string
}

// Load parses the embedded catalog.
func Load() (*Catalog, error) {
	c, err := Parse(embedded)
	if err != nil {
		return nil, err
	}
	if len(embeddedCommunities) > 0 {
		if err := json.Unmarshal(embeddedCommunities, &c.top); err != nil {
			return nil, fmt.Errorf("communities.json: %w", err)
		}
	}
	return c, nil
}

// Parse parses catalog JSON and builds indexes.
func Parse(data []byte) (*Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	c.byExe = map[string]*Game{}
	c.byName = map[string]*Game{}
	c.bySteam = map[int]*Game{}
	c.ignoreExe = map[string]bool{}
	c.ignoreApps = map[int]bool{}
	for i := range c.Games {
		g := &c.Games[i]
		if g.ID == "" || g.Name == "" {
			return nil, fmt.Errorf("catalog: entry %d missing id or name", i)
		}
		for _, e := range g.Exe {
			c.byExe[strings.ToLower(e)] = g
		}
		if g.SteamAppID != 0 {
			c.bySteam[g.SteamAppID] = g
		}
		c.byName[normName(g.Name)] = g
		for _, a := range g.Aliases {
			c.byName[normName(a)] = g
		}
	}
	for _, e := range c.IgnoreExeNames {
		c.ignoreExe[strings.ToLower(e)] = true
	}
	for _, id := range c.IgnoreSteamAppIDs {
		c.ignoreApps[id] = true
	}
	return &c, nil
}

// ByExe returns the catalog game for an exe file name (case-insensitive).
func (c *Catalog) ByExe(exe string) *Game { return c.byExe[strings.ToLower(exe)] }

// DeveloperFor: the studio behind a Steam app ("" when unknown).
func (c *Catalog) DeveloperFor(appID int) string {
	if g := c.bySteam[appID]; g != nil {
		return g.Developer
	}
	return ""
}

// BySteamAppID returns the curated entry for a Steam app, if any.
func (c *Catalog) BySteamAppID(id int) *Game { return c.bySteam[id] }

// LookupKey maps a detected game key to its catalog entry: catalog IDs,
// "steam-<appid>", or "<launcher>-<name-slug>" (battlenet-world-of-warcraft,
// epic-Fortnite, local-…).
func (c *Catalog) LookupKey(key string) *Game {
	key, _ = SplitKey(key)
	for i := range c.Games {
		if c.Games[i].ID == key {
			return &c.Games[i]
		}
	}
	if strings.HasPrefix(key, "steam-") {
		if id, err := strconv.Atoi(strings.TrimPrefix(key, "steam-")); err == nil {
			if g := c.BySteamAppID(id); g != nil {
				return g
			}
		}
	}
	if i := strings.IndexByte(key, '-'); i > 0 {
		return c.byName[normName(key[i+1:])]
	}
	return nil
}

// ByName finds a game by display name, ignoring case, spacing, punctuation
// and trademark symbols.
func (c *Catalog) ByName(name string) *Game { return c.byName[normName(name)] }

func normName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// IgnoredSteamDir reports whether a steamapps/common folder name is a known
// Steam tool (Wallpaper Engine, SteamVR, runtimes, Proton…).
func (c *Catalog) IgnoredSteamDir(dir string) bool {
	for _, d := range c.IgnoreSteamDirs {
		if strings.EqualFold(d, dir) {
			return true
		}
	}
	return false
}

// SourceDisabled reports whether a content source is switched off.
func (c *Catalog) SourceDisabled(id string) bool {
	for _, s := range c.DisabledSources {
		if s == id {
			return true
		}
	}
	return false
}

// IgnoredExe reports whether an exe is a known launcher/helper, never a game.
func (c *Catalog) IgnoredExe(exe string) bool { return c.ignoreExe[strings.ToLower(exe)] }

// IgnoredSteamApp reports whether a Steam app ID is a tool/runtime, never a game.
func (c *Catalog) IgnoredSteamApp(id int) bool { return c.ignoreApps[id] }

// Edition is one release of a game sharing its sources (WoW Forever vs
// Retail). Path: lower-case substrings of the exe path that identify it.
// Include: an item must mention one of these (empty = no requirement).
// Exclude: an item mentioning any of these belongs to another edition.
type Edition struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases,omitempty"` // other names players search by
	Path    []string `json:"path"`
	Include []string `json:"include,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
	// Strict: every item must name this title (an Include term), and an
	// Exclude term in a headline that doesn't name it drops the item (v0.71
	// P0.2: Black Ops 7 showed Modern Warfare 4 news). Applied to every
	// source, Steam News included.
	Strict bool `json:"strict,omitempty"`
	// Feeds: sources for this edition only (Wowhead Classic for WoW
	// Classic), read in full: they aren't held to the include terms.
	Feeds []FeedSource `json:"feeds,omitempty"`
}

// SplitKey separates "bnet-wow@forever" into the game key and edition ID.
func SplitKey(key string) (string, string) {
	if i := strings.LastIndex(key, "@"); i > 0 {
		return key[:i], key[i+1:]
	}
	return key, ""
}

// EditionOf returns the game's edition for a key ("" edition = none).
func (g *Game) EditionOf(key string) *Edition {
	_, ed := SplitKey(key)
	for i := range g.Editions {
		if g.Editions[i].ID == ed {
			return &g.Editions[i]
		}
	}
	return nil
}

// EditionForPath picks the edition whose path marker appears in the exe path.
func (g *Game) EditionForPath(path string) *Edition {
	p := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	for i := range g.Editions {
		for _, m := range g.Editions[i].Path {
			if m != "" && strings.Contains(p, strings.ToLower(m)) {
				return &g.Editions[i]
			}
		}
	}
	return nil
}

// NewsAppFor returns the Steam app a game's news is posted under (0 = its own).
func (c *Catalog) NewsAppFor(appID int) int {
	if g := c.BySteamAppID(appID); g != nil {
		return g.NewsSteamAppID
	}
	return 0
}

// Edition returns the game's edition with this id, or nil.
func (g *Game) Edition(id string) *Edition {
	for i := range g.Editions {
		if g.Editions[i].ID == id {
			return &g.Editions[i]
		}
	}
	return nil
}
