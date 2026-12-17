package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// Game intelligence profiles (founder brief "Master Player Intelligence &
// Discover Screen Refinement", 2026-12-12; ADR-0021). One locally stored
// profile per catalog game says what that game's players care about most,
// in their own words, and the existing engine uses it to tag, rank and
// showcase what the permitted sources found. Data only: no per-game code.
//
//go:embed profiles.json
var embeddedProfiles []byte

// IntelProfile is one game's (or edition's) intelligence profile.
type IntelProfile struct {
	// Game: the catalog id, or "id@edition" for an edition's own profile.
	Game string `json:"game"`
	// Why: why people play it, one plain line (research summary).
	Why string `json:"why"`
	// Primary: the 4–6 things players care about most, most important
	// first. They get the strongest placement on Catch Up.
	Primary []Topic `json:"primary"`
	// Secondary: supporting categories, shown after the primary ones.
	Secondary []Topic `json:"secondary,omitempty"`
	// Exclude: headlines that belong to another game or platform even on
	// this game's own feeds (audit 2026-12-14: an RS3 promo on OSRS's
	// official news, a Battle.net recap in Call of Duty), every surface.
	Exclude []ExcludeRule `json:"exclude,omitempty"`
	// Modes: game modes whose advice doesn't mix (Warzone vs Multiplayer).
	Modes []Mode `json:"modes,omitempty"`
	// NoWatch: no Watch button (founder decision 2026-12-16 12:44 PM,
	// restated QA v0.94.4: Oblivion Remastered's Watch comes off).
	NoWatch bool `json:"noWatch,omitempty"`
	// Pins: what a player can pin to see first (WoW: classes). Pinned
	// changes lead; nothing else is hidden (founder, 2026-12-12).
	Pins *PinSet `json:"pins,omitempty"`
	// Filters: the optional lightweight filters that apply (class, role…).
	Filters []string `json:"filters,omitempty"`
	// Terms: words the community uses for this game (they make a story
	// about this game's topics; also the research record).
	Terms []string `json:"terms,omitempty"`
	// Spoilers: story-driven; possible spoilers are hidden by default.
	Spoilers bool `json:"spoilers,omitempty"`
	// Evergreen: rarely patched or single-player; established guides and
	// builds lead when nothing is new (never presented as news).
	Evergreen bool `json:"evergreen,omitempty"`
	// Notify: topic ids whose new stories are notification-worthy (the
	// player's notification settings still decide).
	Notify []string `json:"notify,omitempty"`
	// Sources: where players of this game look for each topic, best first.
	Sources []ProfileSource `json:"sources,omitempty"`
	// Assets: the recognizable art this game's cards would use, and its
	// rights status ("permitted: …" or "needs permission: …").
	Assets string `json:"assets,omitempty"`
	// Limits: what can't be populated today, honestly.
	Limits string `json:"limits,omitempty"`
}

// Topic is one intelligence category for a game.
type Topic struct {
	ID    string `json:"id"`    // stable key within the profile ("loadouts")
	Label string `json:"label"` // the game's own words ("Best Loadouts")
	Kind  string `json:"kind"`  // presentation and default matching (Kinds)
	// Match: extra words that put a story in this topic for this game
	// (class names, weapon types, activities), on top of the kind's own.
	Match []string `json:"match,omitempty"`
}

// Mode is a game mode whose advice must not be mixed with another's.
type Mode struct {
	Name  string   `json:"name"`
	Match []string `json:"match"`
}

// ProfileSource is a trusted place players look for a topic.
type ProfileSource struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Topics []string `json:"topics"` // topic ids it's trusted for
	// Kind: official | specialist | database | stats | wiki | creator | community
	Kind string `json:"kind"`
	// Access: how AFKed may use it: feed (already a permitted source),
	// link (link-out only), api-needs-approval.
	Access string `json:"access"`
}

// Kinds: the shared presentation components and the words that put a
// story in a topic of that kind, in any game. Game-specific Match words
// add to these.
var Kinds = map[string]string{
	"patch":       `patch(es)?( notes?)?|hot ?fix(es)?|balance (changes?|update)|buff(s|ed)?|nerf(s|ed)?|update \d|title update|known issues|changelog|adjustments`,
	"loadout":     `loadouts?|class setups?|attachments?|best (guns?|weapons?|ars?|assault rifles?|smgs?|snipers?|lmgs?|shotguns?|pistols?|marksman)|meta (guns?|weapons?)|weapon (tier|rankings?)|ttk|time to kill|stratagems?|inventory`,
	"build":       `builds?|talents?|specs?|skill trees?|passive tree|rotations?|bis|best in slot|gear(ing)?|enchants?|runes?|setups?|skills?|perks?|mods? (setup|loadout)|ascendancy|paragon|glyphs?|aspects?`,
	"farm":        `farm(s|ing)?|grind(ing)?|gold|xp|exp(erience)?|leveling|levelling|per hour|/h(ou)?r|spots?|materials?|mats|loot routes?|routes?|resources?`,
	"boss":        `boss(es)?|raids?|dungeons?|strikes?|nightfall|mythic\+?|mechanics|encounters?|clear|trials?|savage|ultimate|pinnacle|uber`,
	"meta":        `tier lists?|meta|best (champions?|agents?|heroes?|legends?|operators?|characters?|pals?|decks?|classes?|specs?|cars?|units?|civs?|factions?)|win ?rates?|pick ?rates?|op\b|overpowered|strongest`,
	"economy":     `money|make money|cash|gp\b|currency|bonus(es)?|2x|3x|double (money|rp|gta\$|rewards?)|discounts?|profit|income|prices?|market|grand exchange|economy`,
	"event":       `events?|limited[- ]time|double xp|2xp|weekend|rewards?|free|drops?|twitch drops|ends|expires|season(al)?|battle pass|login|festival|anniversary|celebration|weekly (reset|challenges?|bonus(es)?)|daily`,
	"map":         `maps?|landing spots?|drop spots?|hot drops?|lineups?|smokes?|utility|callouts?|setups?|strats?|strategy|rotations?|routes?|locations?|where to find|map changes?`,
	"mods":        `mods?|modding|modded|workshop|add-?ons?|plugins?|custom content|\bcc\b|textures?|reshade|modpacks?|shaders?|datapacks?`,
	"base":        `bases?( designs?| builds?)?|bunkers?|honeycomb|blueprints?|layouts?|schematics?|designs?|factory|ratios?|production|automation|redstone`,
	"deck":        `decks?|deck ?codes?|lists?|archetypes?|ladder|legend rank|card(s)? (reveal|changes?)|expansion`,
	"setup":       `tunes?|tuning|share ?codes?|setups?|settings|sensitivity|crosshairs?|graphics|fps|performance|optimi[sz](e|ation)|controller|keybinds?`,
	"progression": `progression|beginners?|early game|new players?|tips|tricks|checklists?|walkthroughs?|how to (unlock|get|beat|start)|unlocks?|order|routes?|roadmap|endgame`,
	"discovery":   `secrets?|hidden|easter eggs?|discover(ed|y)|found|tricks?|glitch(es)?|exploits?|seeds?|rare|you (didn'?t|never) know|unknown`,
	"creations":   `creations?|showcase|tours?|ships?|cities|city|interiors?|exteriors?|houses?|island|world|maps? (codes?|made)|creative|build ideas?`,
	"esports":     `esports|tournaments?|majors?|champions|worlds|playoffs|finals|vct|pro (league|scene)|roster|transfers?|qualifiers?`,
	"story":       `story|lore|endings?|dlc|expansion|chapters?|quests?|characters?|companions?|romance`,
}

// Spoiler words: a story naming these is a possible spoiler in a
// story-driven game (hidden by default; the player can reveal it).
// SpoilerWords: story spoilers, not ordinary news words. "Ending" as a
// verb ("support was ending") and "reveals" ("reveals a new raid") are news
// (audit 2026-12-14 P2: Destiny 2's end-of-support story was masked).
var SpoilerWords = regexp.MustCompile(`(?i)\b(spoilers?|(the|true|secret|good|bad|alternate|alternative|hidden|final|every|all|both|multiple|campaign|story) endings?|endings? explained|final boss|plot|twist|dies|death of|identity (of|revealed)|reveals? (the )?(identity|villain|traitor|killer)|story reveal|post-?game|epilogue|lore explained)\b`)

var (
	profOnce sync.Once
	profs    map[string]*IntelProfile
	profErr  error
	topicRe  sync.Map // profile game + topic id -> *regexp.Regexp
)

// Profiles returns every profile by key (catalog id or id@edition).
func Profiles() (map[string]*IntelProfile, error) {
	profOnce.Do(func() {
		var list []IntelProfile
		if err := json.Unmarshal(embeddedProfiles, &list); err != nil {
			profErr = fmt.Errorf("profiles.json: %w", err)
			return
		}
		profs = map[string]*IntelProfile{}
		for i := range list {
			p := &list[i]
			if _, dup := profs[p.Game]; dup {
				profErr = fmt.Errorf("profiles.json: %s twice", p.Game)
				return
			}
			profs[p.Game] = p
		}
		// An edition shares its game's titles and exclusions unless it has
		// its own (audit 2026-12-14 P0-3: a Black Ops 7 install had no
		// title filter, so Modern Warfare 4 filled it).
		for k, p := range profs {
			if i := strings.Index(k, "@"); i > 0 {
				if base := profs[k[:i]]; base != nil {
					if p.Pins == nil {
						p.Pins = base.Pins
					}
					if len(p.Exclude) == 0 {
						p.Exclude = base.Exclude
					}
				}
			}
		}
	})
	return profs, profErr
}

// ProfileFor returns a game key's profile: the edition's own, else the
// base game's, else nil.
func ProfileFor(key string) *IntelProfile {
	ps, err := Profiles()
	if err != nil {
		return nil
	}
	if p := ps[key]; p != nil {
		return p
	}
	if i := strings.Index(key, "@"); i > 0 {
		return ps[key[:i]]
	}
	return nil
}

// Topics: primary then secondary.
func (p *IntelProfile) Topics() []Topic {
	if p == nil {
		return nil
	}
	return append(append([]Topic{}, p.Primary...), p.Secondary...)
}

// Matcher: the topic's words (the kind's plus the game's own).
func (p *IntelProfile) Matcher(t Topic) *regexp.Regexp {
	key := p.Game + "\x00" + t.ID
	if r, ok := topicRe.Load(key); ok {
		return r.(*regexp.Regexp)
	}
	var alts []string
	if borrowsKind(t) {
		alts = append(alts, Kinds[t.Kind])
	}
	for _, m := range t.Match {
		alts = append(alts, regexp.QuoteMeta(strings.ToLower(m)))
	}
	r := regexp.MustCompile(`(?i)\b(` + strings.Join(alts, "|") + `)\b`)
	topicRe.Store(key, r)
	return r
}

// broadKinds: kinds whose words are catch-alls ("tips", "how to get",
// "free", "rewards", "found", "story"). A topic of one of these kinds
// borrows them only when its own name is about the kind ("Beginner Tips",
// "Events"); a specific topic ("Ranked Play", "Item Shop & Collabs",
// "Collectibles") matches its own words only. Founder, 2026-12-12: "How to
// get your Battle.net 30-year recap" landed under CoD's Ranked Play.
var broadKinds = map[string]bool{"progression": true, "discovery": true, "event": true, "story": true}

var kindLabelRe sync.Map // kind -> *regexp.Regexp

// borrowsKind: whether a topic's matcher includes its kind's words.
func borrowsKind(t Topic) bool {
	if !broadKinds[t.Kind] || len(t.Match) == 0 {
		return true
	}
	r, ok := kindLabelRe.Load(t.Kind)
	if !ok {
		r = regexp.MustCompile(`(?i)\b(` + Kinds[t.Kind] + `)\b`)
		kindLabelRe.Store(t.Kind, r)
	}
	return r.(*regexp.Regexp).MatchString(t.Label)
}

// TopicOf: the first topic (primary first, in order) whose words the text
// matches; "" when none. Deterministic, local, no model.
func (p *IntelProfile) TopicOf(text string) string {
	if p == nil {
		return ""
	}
	// A topic's own words decide first (founder, 2026-12-14: "How to beat
	// Ancient of Decay in Hyjal Summit, the first real gear check" sat
	// under Best Builds: "gear" is a generic build word, "Hyjal Summit"
	// names Raid Guides). The kind's generic words only decide when no
	// topic names the story.
	for _, t := range p.Topics() {
		if r := ownMatcher(p.Game, t); r != nil && r.MatchString(text) {
			return t.ID
		}
	}
	for _, t := range p.Topics() {
		if p.Matcher(t).MatchString(text) {
			return t.ID
		}
	}
	return ""
}

var ownRe sync.Map // game + topic -> *regexp.Regexp (nil when it has no words)

// ownMatcher: a topic's own words only (nil when it lists none).
func ownMatcher(game string, t Topic) *regexp.Regexp {
	key := game + "\x00" + t.ID
	if r, ok := ownRe.Load(key); ok {
		return r.(*regexp.Regexp)
	}
	var r *regexp.Regexp
	if len(t.Match) > 0 {
		var alts []string
		for _, m := range t.Match {
			alts = append(alts, regexp.QuoteMeta(strings.ToLower(m)))
		}
		r = regexp.MustCompile(`(?i)\b(` + strings.Join(alts, "|") + `)\b`)
	}
	ownRe.Store(key, r)
	return r
}

// Topic returns a topic by id.
func (p *IntelProfile) Topic(id string) (Topic, bool) {
	for _, t := range p.Topics() {
		if t.ID == id {
			return t, true
		}
	}
	return Topic{}, false
}

// IsPrimary: the topic is one of the game's primary categories; rank is
// its position (0 = most important).
func (p *IntelProfile) IsPrimary(id string) (rank int, ok bool) {
	if p == nil {
		return 0, false
	}
	for i, t := range p.Primary {
		if t.ID == id {
			return i, true
		}
	}
	return 0, false
}

// ModeOf: the modes a text names ("" none).
func (p *IntelProfile) ModeOf(text string) []string {
	if p == nil {
		return nil
	}
	t := " " + strings.ToLower(text) + " "
	var out []string
	for _, m := range p.Modes {
		for _, w := range m.Match {
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(strings.ToLower(w)) + `\b`).MatchString(t) {
				out = append(out, m.Name)
				break
			}
		}
	}
	return out
}

// Notifies: new stories in this topic are notification-worthy.
func (p *IntelProfile) Notifies(topic string) bool {
	if p == nil {
		return false
	}
	for _, n := range p.Notify {
		if n == topic {
			return true
		}
	}
	return false
}

// SourcesFor: the trusted sources for a topic, best first.
func (p *IntelProfile) SourcesFor(topic string) []ProfileSource {
	if p == nil {
		return nil
	}
	var out []ProfileSource
	for _, s := range p.Sources {
		for _, t := range s.Topics {
			if t == topic {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// ProfileForKey resolves a runtime game key ("steam-730", "bnet-wow@forever")
// to its profile through the catalog entry, edition first.
func (c *Catalog) ProfileForKey(key string) *IntelProfile {
	g := c.LookupKey(key)
	if g == nil {
		return nil
	}
	if _, ed := SplitKey(key); ed != "" {
		if p := ProfileFor(g.ID + "@" + ed); p != nil {
			return p
		}
	}
	return ProfileFor(g.ID)
}

// PinSet: the values a player can pin ("Classes": Mage, Priest…).
type PinSet struct {
	Label  string   `json:"label"`
	Values []string `json:"values"`
	// Filter: the chosen values decide what shows (a hub's titles: "I
	// only play Black Ops 7 and Warzone"; founder 2026-12-12), instead of
	// only coming first. Terms: how each value is named in headlines.
	Filter bool                `json:"filter,omitempty"`
	Terms  map[string][]string `json:"terms,omitempty"`
	// Defaults: what an install of an edition plays when the player hasn't
	// chosen (audit 2026-12-14 P0-3: a Black Ops 7 install showed
	// Modern Warfare 4 everywhere because nothing was chosen).
	Defaults map[string][]string `json:"defaults,omitempty"`
}

// Chosen: the player's choice, else none (every title). An install's
// own title only comes first (content audit 2026-12-14 §1, overriding
// the earlier default filter: Modern Warfare 4 is a current Call of Duty
// and a Black Ops 7 install hid it).
func (p *PinSet) Chosen(chosen []string, edition string) []string {
	if p == nil || !p.Filter {
		return nil
	}
	if len(chosen) == 1 && chosen[0] == AllTitles {
		return nil // every title: nothing filtered
	}
	if len(chosen) > 0 {
		return chosen
	}
	return nil
}

// Short: a title's shortest name that reads as one ("BO7", "MW4"), for
// chips and story labels.
func (p *PinSet) Short(v string) string {
	best := v
	if p == nil {
		return best
	}
	for _, t := range p.Terms[v] {
		if len(t) >= 2 && len(t) < len(best) && strings.ToUpper(t) == t {
			best = t
		}
	}
	return best
}

// TitleOf: the title a headline is about, by any of its names ("DMZ gets
// PvE mode" is Modern Warfare 4), or "" (general news).
func (p *PinSet) TitleOf(text string) string {
	if p == nil {
		return ""
	}
	t := " " + strings.ToLower(text) + " "
	for _, v := range p.Values {
		for _, n := range append([]string{v}, p.Terms[v]...) {
			n = strings.ToLower(strings.TrimSpace(n))
			if n == "" {
				continue
			}
			for i := strings.Index(t, n); i >= 0; {
				a, z := t[i-1], byte(' ')
				if i+len(n) < len(t) {
					z = t[i+len(n)]
				}
				if !isAlnum(a) && !isAlnum(z) {
					return v
				}
				j := strings.Index(t[i+1:], n)
				if j < 0 {
					break
				}
				i += 1 + j
			}
		}
	}
	return ""
}

// AllTitles: the player switched every title off, which shows them all
// (founder, 2026-12-14: "when I unclick all of them it goes away, it
// needs to show all"); distinct from never choosing (the install's
// defaults).
const AllTitles = "*"

// Keeps: with a filter pin set and the player's choices, whether a
// headline stays. Nothing chosen keeps everything; a headline naming a
// chosen title stays; one naming only titles not chosen goes; one naming
// no title (general news) stays.
func (p *PinSet) Keeps(chosen []string, title string) bool {
	if p == nil || !p.Filter || len(chosen) == 0 || (len(chosen) == 1 && chosen[0] == AllTitles) {
		return true
	}
	on := map[string]bool{}
	for _, c := range chosen {
		on[strings.ToLower(c)] = true
	}
	lt := " " + strings.ToLower(title) + " "
	names := func(v string) bool {
		terms := p.Terms[v]
		if len(terms) == 0 {
			terms = []string{v}
		}
		for _, t := range terms {
			if strings.Contains(lt, strings.ToLower(t)) && wordAt(lt, strings.ToLower(t)) {
				return true
			}
		}
		return false
	}
	other := false
	for _, v := range p.Values {
		if names(v) {
			if on[strings.ToLower(v)] {
				return true
			}
			other = true
		}
	}
	return !other
}

// wordAt: t occurs in s as whole words ("BO7", not "BO70").
func wordAt(s, t string) bool {
	for i := strings.Index(s, t); i >= 0; {
		before, after := s[max(i-1, 0)], byte(' ')
		if i+len(t) < len(s) {
			after = s[i+len(t)]
		}
		if (i == 0 || !isAlnum(before)) && !isAlnum(after) {
			return true
		}
		j := strings.Index(s[i+1:], t)
		if j < 0 {
			break
		}
		i += j + 1
	}
	return false
}

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

// ExcludeRule: a headline naming any of Terms and none of Unless goes.
type ExcludeRule struct {
	Terms  []string `json:"terms"`
	Unless []string `json:"unless,omitempty"`
}

// Excludes: whether a headline goes by the profile's exclude rules.
func (p *IntelProfile) Excludes(title string) bool {
	if p == nil {
		return false
	}
	t := " " + topicWords(title) + " "
	for _, r := range p.Exclude {
		hit := false
		for _, w := range r.Terms {
			hit = hit || strings.Contains(t, " "+topicWords(w)+" ")
		}
		if !hit {
			continue
		}
		keep := false
		for _, w := range r.Unless {
			keep = keep || strings.Contains(t, " "+topicWords(w)+" ")
		}
		if !keep {
			return true
		}
	}
	return false
}

// OwnWords: whether text names a topic by the topic's own words (not its
// kind's generic words).
func (p *IntelProfile) OwnWords(t Topic, text string) bool {
	if p == nil {
		return false
	}
	r := ownMatcher(p.Game, t)
	return r != nil && r.MatchString(text)
}
