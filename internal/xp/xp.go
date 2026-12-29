// Package xp is AFKed XP (founder handoff "AFKed XP", 2026-12-12; ADR-0022):
// one universal level that follows the player across every game. XP comes
// from using AFKed the way it's meant to be used (launch, read, play), with
// daily caps so nobody grinds AFKed instead of their games. Everything is
// local, deterministic and cosmetic: no intelligence is ever gated, no
// network request is made, nothing here is a verified entitlement.
package xp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// RuleVersion: bump when XP values change (stored with the state).
// 2 (2026-12-12): one daily ceiling on all XP; level 100 takes a year.
// 3 (v0.71 P0.4): XP only for real play (check-in, launches of 5+ min,
// finished briefings, complete useful actions, challenges); nothing for
// browsing tiles; no single event over MaxEventXP; a faster start (Lv 10
// in about 10 normal days) and still a year to 100 (founder, 2026-12-12).
const RuleVersion = 3

// MaxEventXP: no single event, achievement or reward pays more (P0.4:
// one build_tool event paid +1600).
const MaxEventXP = 100

// MaxLevel: base levels; prestige unlocks at MaxLevel.
const MaxLevel = 100

// Daily ceilings (founder, 2026-12-12: "it would take 365 days to get lvl
// 100"). TotalTo(100) = 169,400 XP; DailyCap + ExtraCap = 465 a day, so
// earning the most possible every single day reaches level 100 on day 365.
//   - DailyCap: everyday actions (launches, briefings, reads…); over it
//     they pay nothing.
//   - ExtraCap: one-time rewards, sharing, Build Lab firsts and
//     achievements; over it they're carried (Carry) and paid on the next
//     days, never lost and never faster. Two budgets so a big unlock never
//     crowds out the day's everyday XP.
//
// v3: DailyCap is exactly the everyday sources' own daily limits added up
// (check-in 25 + 3 launches 60 + 3 briefings 45 + 5 useful actions 50 +
// share 25 = 205); with ExtraCap that's 305 a day, and TotalTo(100) =
// 111,075 = day 365.
const (
	DailyCap = 205
	ExtraCap = 100
)

// Need: XP to advance from level L (rule 3): round to the nearest 5 of
// 100 + 14.75(L−1) + 0.093(L−1)². Lv 10 at 1,450 XP, Lv 20 at 4,615.
func Need(level int) int {
	if level < 1 {
		level = 1
	}
	l := float64(level - 1)
	v := 100 + 14.75*l + 0.093*l*l
	return int(math.Round(v/5)) * 5
}

// needV2: the rule-2 curve (migrations from it).
func needV2(level int) int {
	l := float64(max(level, 1) - 1)
	return int(math.Round((100+25*l+0.12*l*l)/25)) * 25
}

// TotalTo: XP from level 1 to reach level L.
func TotalTo(level int) int {
	t := 0
	for l := 1; l < level && l < MaxLevel+1; l++ {
		t += Need(l)
	}
	return t
}

// Kind is a qualifying event type.
type Kind string

const (
	AppLaunch      Kind = "app_launch"      // AFKed opened (once per local day)
	GameLaunch     Kind = "game_launch"     // a detected game launched
	BriefDone      Kind = "brief_done"      // a fresh briefing was read
	TimeToPlay     Kind = "time_to_play"    // Time to Play from a briefing
	ContentView    Kind = "content_view"    // a build, guide or patch opened
	LinkClick      Kind = "link_click"      // a creator or Toolkit link opened
	Save           Kind = "save"            // content saved (first save per item)
	FavCreator     Kind = "fav_creator"     // a creator favorited (first time)
	DiscoverGame   Kind = "discover_game"   // a game's briefing opened for the first time
	FirstLaunch    Kind = "first_launch"    // a game launched for the first time with AFKed
	Share          Kind = "share"           // AFKed's link copied to share
	Return         Kind = "return"          // back after time away (Touch Grass)
	BuildTool      Kind = "build_tool"      // Build Lab: first use of a tool for a game
	BuildValid     Kind = "build_valid"     // Build Lab: a valid build saved (unique)
	BuildImport    Kind = "build_import"    // Build Lab: a creator or shared build imported
	BuildCustomize Kind = "build_customize" // Build Lab: an imported build changed and saved
	BuildCompare   Kind = "build_compare"   // Build Lab: two builds compared
	BuildShare     Kind = "build_share"     // Build Lab: a build shared
	// Activity signals (no XP of their own; daily challenges count them).
	VideoWatch  Kind = "video_watch" // a video opened (YouTube)
	Minimize    Kind = "minimize"    // AFKed minimized to its small icon
	Restore     Kind = "restore"     // brought back up from the small icon
	SearchUsed  Kind = "search"      // a search run
	BuildLabUse Kind = "buildlab"    // Build Lab opened
	MetaView    Kind = "meta_view"   // a game's Meta tab opened
	// FeedbackOpen: the feedback or "Request a game" email opened in the
	// player's email app (v0.95.2). AFKed can't know whether it was sent,
	// and never says so.
	FeedbackOpen Kind = "feedback_open"
)

// Rule: XP for one event and how often it may pay.
type Rule struct {
	XP int
	// DayMax: awards per local day for this kind (0 = no daily limit).
	DayMax int
	// Group: kinds sharing a daily limit (content_view+…); "" = own.
	Group      string
	GroupMax   int
	PerGameDay bool // at most once per game per day
	Unique     bool // once per content ID, ever
	Once       bool // once per game (or once ever without a game)
	WeekMax    int  // per ISO week
	Repeatable bool // counts toward DailyCap
}

// Rules: the handoff's XP table (tunable defaults; values in ADR-0022).
// Rule 3 (v0.71 P0.4). Everything else is a signal: counted for
// challenges and achievements, 0 XP (browsing Discover or My Games tiles,
// reading, links, first opens of a tool).
var Rules = map[Kind]Rule{
	AppLaunch:      {XP: 25, DayMax: 1, Repeatable: true},                   // daily check-in; feeds the streak
	GameLaunch:     {XP: 20, DayMax: 3, PerGameDay: true, Repeatable: true}, // the game ran 5+ minutes (app)
	TimeToPlay:     {XP: 15, DayMax: 3, Unique: true, Repeatable: true},     // a briefing finished (10+ s on screen, app)
	Save:           {XP: 10, Group: "useful", GroupMax: 5, Unique: true, Repeatable: true},
	BuildValid:     {XP: 10, Group: "useful", GroupMax: 5, Unique: true, Repeatable: true}, // complete builds only
	BuildImport:    {XP: 10, Group: "useful", GroupMax: 5, Unique: true, Repeatable: true},
	BuildCustomize: {XP: 10, Group: "useful", GroupMax: 5, Unique: true, Repeatable: true},
	BuildCompare:   {XP: 10, Group: "useful", GroupMax: 5, Unique: true, Repeatable: true},
	BuildShare:     {XP: 10, Group: "useful", GroupMax: 5, Unique: true, Repeatable: true},
	Share:          {XP: ShareXP, DayMax: 1, Repeatable: true}, // first successful copy per local day (Personality Engine V2)
	BriefDone:      {XP: 0, Unique: true},
	ContentView:    {XP: 0, Unique: true},
	LinkClick:      {XP: 0, Unique: true},
	FavCreator:     {XP: 0, Unique: true},
	DiscoverGame:   {XP: 0, Once: true},
	FirstLaunch:    {XP: 0, Once: true},
	BuildTool:      {XP: 0, Unique: true},
	Return:         {XP: 0, Unique: true},
	VideoWatch:     {XP: 0},
	Minimize:       {XP: 0},
	Restore:        {XP: 0},
	SearchUsed:     {XP: 0},
	BuildLabUse:    {XP: 0},
	MetaView:       {XP: 0},
	FeedbackOpen:   {XP: 0}, // a quest signal: the weekly quest pays, not the event
}

// ShareXP: AFKed's link copied, once per local calendar day.
const ShareXP = 25

// FirstValidBuildBonus: none since rule 3 (one event, one small reward).
const FirstValidBuildBonus = 0

// Event is one qualifying action, emitted after the action succeeded.
type Event struct {
	ID      string    // idempotency key (deduplicated)
	Kind    Kind      //
	At      time.Time //
	Game    string    // canonical game ID ("" = none)
	Content string    // stable content ID (story, resource, creator…)
	// Genre and Topic: the game's catalog tags and the content's topic kind
	// (from the game's intelligence profile), for achievements.
	Genre []string
	Topic string
	// Days: for Return, whole days away.
	Days int
	// Name: the game's display name (Passport).
	Name string
}

// State is the player's progression (stored locally, versioned).
type State struct {
	Version     int    `json:"version"`
	RuleVersion int    `json:"ruleVersion"`
	Enabled     bool   `json:"enabled"`
	Lifetime    int    `json:"lifetime"` // all XP ever
	Cycle       int    `json:"cycle"`    // XP into the current level
	Level       int    `json:"level"`
	Prestige    int    `json:"prestige"`    // 0..9; 10 = Prestige Master
	MasterLevel int    `json:"masterLevel"` // after Prestige IX
	Banked      int    `json:"banked"`      // XP earned at level 100 before prestige
	Started     string `json:"started"`     // local date of the first XP
	FirstVer    string `json:"firstVersion,omitempty"`
	// Mastery XP by canonical game ID (AFKed engagement, not game skill).
	Mastery map[string]int `json:"mastery,omitempty"`
	// Unlocked reward/achievement IDs -> unix time.
	Unlocked map[string]int64 `json:"unlocked,omitempty"`
	// Equipped: slot -> reward ID ("badges" holds up to 3, comma-separated).
	Equipped map[string]string `json:"equipped,omitempty"`
	Counters map[string]int    `json:"counters,omitempty"`
	// Day / week buckets (local calendar).
	Day      string `json:"day"`
	DayXP    int    `json:"dayXP"`              // everyday XP paid today (≤ DailyCap)
	DayExtra int    `json:"dayExtra,omitempty"` // other XP paid today (≤ ExtraCap)
	// Carry: one-time XP over the daily ceiling, paid on the next days.
	Carry    int            `json:"carry,omitempty"`
	DayCount map[string]int `json:"dayCount,omitempty"`
	Week     string         `json:"week"`
	WeekCnt  map[string]int `json:"weekCount,omitempty"`
	// Seen: unique-content and once-per-game keys (bounded; see trim).
	Seen map[string]int64 `json:"seen,omitempty"`
	// Recent event IDs (dedupe across windows and retries).
	Recent []string `json:"recent,omitempty"`
	// ActiveDays and the games visited / launched (Passport).
	ActiveDays int               `json:"activeDays"`
	Explored   map[string]bool   `json:"explored,omitempty"`
	Names      map[string]string `json:"names,omitempty"`
	Launched   map[string]bool   `json:"launched,omitempty"`
	LastActive string            `json:"lastActive"` // local date
	// Pending celebrations, shown when AFKed is in front.
	Pending []Celebration `json:"pending,omitempty"`
	// History: the last few XP awards, newest first (the progression
	// panel's "Recent XP earned"; display only).
	History []Gain `json:"history,omitempty"`
	// Daily challenges and the day streak (daily.go).
	Daily  Daily  `json:"daily"`
	Streak Streak `json:"streak"`
	// Grandfathered: a level kept across an XP rule change (v0.71 P0.1).
	Grandfathered *Grandfathered `json:"grandfathered,omitempty"`
	// Weekly: this ISO week's challenge (rule 3).
	Weekly Weekly `json:"weekly"`

	eventLeft *int // XP one event may still pay (Apply); nil outside Apply
}

// Gain is one XP award as the panel lists it.
type Gain struct {
	Kind Kind   `json:"kind"`
	XP   int    `json:"xp"`
	At   int64  `json:"at"`
	Note string `json:"note,omitempty"` // achievement name, when it's one
	// Sig: HMAC-SHA256 of the entry with this PC's install salt (v0.71
	// P0.4: local for now, but not trivially editable; see Verify).
	Sig string `json:"sig,omitempty"`
}

// HistoryMax: awards the panel remembers.
const HistoryMax = 8

// KindLabels: how the panel names each award.
var KindLabels = map[Kind]string{
	AppLaunch: "Daily check-in", GameLaunch: "Launched a game", BriefDone: "Finished a briefing", TimeToPlay: "Time to Play",
	ContentView: "Read a story", LinkClick: "Opened a source", Save: "Saved something", FavCreator: "Followed a creator",
	DiscoverGame: "Discovered a game", FirstLaunch: "First launch of a game", Share: "Shared AFKed",
	BuildTool: "Tried a Build Lab tool", BuildValid: "Finished a build", BuildImport: "Imported a build",
	BuildCustomize: "Customized a build", BuildCompare: "Compared builds", BuildShare: "Shared a build",
}

func (s *State) remember(g Gain) {
	if g.XP <= 0 {
		return
	}
	if len(s.History) > 0 && s.History[0].Kind == g.Kind && s.History[0].Note == g.Note && g.At-s.History[0].At < 60 && s.History[0].XP+g.XP <= MaxEventXP {
		s.History[0].XP += g.XP // closely timed awards of one kind read as one
		s.History[0].At = g.At
		s.History[0].Sig = sign(s.History[0])
		return
	}
	g.Sig = sign(g)
	s.History = append([]Gain{g}, s.History...)
	if len(s.History) > HistoryMax {
		s.History = s.History[:HistoryMax]
	}
}

// Celebration: a level-up, unlock or achievement to show.
type Celebration struct {
	Kind   string   `json:"kind"` // level | milestone | achievement | prestige | mastery
	Level  int      `json:"level,omitempty"`
	Title  string   `json:"title"`
	Detail string   `json:"detail,omitempty"`
	Reward []string `json:"reward,omitempty"` // reward IDs to offer (Equip now / Later)
	At     int64    `json:"at"`
}

// Result: what one event did.
type Result struct {
	XP           int    // from the event itself, paid now
	Carried      int    // over today's ceiling: paid on the next days
	Bonus        int    // from achievements it unlocked
	Reason       string // why it paid or didn't ("daily cap", "duplicate"…)
	LevelsGained int
	Unlocked     []string
	Achievements []string
}

// New: a fresh state (XP on by default; the feature flag can turn it off).
func New(now time.Time) State {
	s := State{Version: 1, RuleVersion: RuleVersion, Enabled: true, Level: 1}
	s.norm()
	for _, id := range levelRewards[1] {
		s.Unlocked[id] = now.Unix() // the defaults are yours from the start
	}
	return s
}

func (s *State) norm() {
	if s.Level < 1 {
		s.Level = 1
	}
	if s.Version == 0 {
		s.Version = 1
	}
	if s.Mastery == nil {
		s.Mastery = map[string]int{}
	}
	if s.Unlocked == nil {
		s.Unlocked = map[string]int64{}
	}
	if s.Equipped == nil {
		s.Equipped = map[string]string{}
	}
	if s.Counters == nil {
		s.Counters = map[string]int{}
	}
	if s.DayCount == nil {
		s.DayCount = map[string]int{}
	}
	if s.WeekCnt == nil {
		s.WeekCnt = map[string]int{}
	}
	if s.Seen == nil {
		s.Seen = map[string]int64{}
	}
	if s.Explored == nil {
		s.Explored = map[string]bool{}
	}
	if s.Launched == nil {
		s.Launched = map[string]bool{}
	}
	if s.Names == nil {
		s.Names = map[string]string{}
	}
	for _, l := range FreeLogos {
		if _, ok := s.Unlocked[l.ID]; !ok {
			s.Unlocked[l.ID] = 1 // everyone's, from the start (not a new unlock)
		}
	}
	s.migrate()
}

// migrate: rule version 2 slowed leveling to a year for level 100. A
// player who earned faster under version 1 keeps every XP point, but only
// what version 2 allows for their active days counts now; the rest is
// carried and paid on the next days. Unlocked rewards stay unlocked.
// v0.71 (P0.1): a rule change never lowers the level, so the old level is
// held, paid from that carry (HoldLevel).
func (s *State) migrate() {
	if s.RuleVersion == 2 {
		s.migrateV3()
		return
	}
	if s.RuleVersion >= 2 {
		return
	}
	defer s.migrateV3()
	prev := s.Level
	defer func() { s.HoldLevel(prev, clock()) }()
	s.RuleVersion = 2
	if s.Prestige > 0 || s.Lifetime == 0 {
		return
	}
	allowed := (DailyCap + ExtraCap) * max(s.ActiveDays, 1)
	if s.Lifetime <= allowed {
		return
	}
	s.Carry += s.Lifetime - allowed
	s.Lifetime, s.Level, s.Cycle, s.Banked = allowed, 1, allowed, 0
	for s.Level < MaxLevel && s.Cycle >= Need(s.Level) {
		s.Cycle -= Need(s.Level)
		s.Level++
	}
	if s.Level >= MaxLevel {
		s.Banked, s.Cycle = s.Cycle, 0
	}
	s.DayXP, s.DayExtra = min(s.DayXP, DailyCap), ExtraCap // today's extra room went to the old pace
	s.Pending = nil                                        // old level-up notices no longer match
	s.Cycle = max(s.Cycle, 0)
}

// dayOf: the local calendar day. Clock rollback: a date earlier than the
// last bucket keeps the current bucket (no fresh caps from turning the
// clock back; travel forward is just a new day).
func (s *State) roll(now time.Time) {
	day := now.Format("2006-01-02")
	y, w := now.ISOWeek()
	week := fmt.Sprintf("%d-W%02d", y, w)
	if s.Day == "" || day > s.Day {
		s.Day, s.DayXP, s.DayExtra, s.DayCount = day, 0, 0, map[string]int{}
	}
	if s.Week == "" || week > s.Week {
		s.Week, s.WeekCnt = week, map[string]int{}
	}
	if s.LastActive != s.Day {
		if s.LastActive == "" || s.Day > s.LastActive {
			s.ActiveDays++
			s.LastActive = s.Day
		}
	}
	if s.Started == "" {
		s.Started = day
	}
}

const recentMax = 400

// Apply processes one event: eligibility, XP, level, mastery, unlocks and
// achievements, all at once. The same event ID never pays twice.
func (s *State) Apply(e Event, now time.Time) Result {
	s.norm()
	if !s.Enabled {
		return Result{Reason: "XP off"}
	}
	if e.ID != "" {
		for _, id := range s.Recent {
			if id == e.ID {
				return Result{Reason: "duplicate"}
			}
		}
		s.Recent = append(s.Recent, e.ID)
		if len(s.Recent) > recentMax {
			s.Recent = s.Recent[len(s.Recent)-recentMax:]
		}
	}
	s.roll(now)
	if e.Game != "" && e.Name != "" {
		s.Names[e.Game] = e.Name
	}
	r, ok := Rules[e.Kind]
	if !ok {
		return Result{Reason: "unknown event"}
	}
	res := Result{}
	// One event pays at most MaxEventXP, its achievements included; an
	// event that pays nothing (browsing a tile, reading) unlocks
	// achievements but pays no XP through them either (v0.71 P0.4).
	budget := MaxEventXP
	if r.XP == 0 {
		budget = 0
	}
	s.eventLeft = &budget
	defer func() { s.eventLeft = nil }()
	// Per-kind eligibility.
	key := ""
	switch {
	case r.Once:
		key = "once:" + string(e.Kind) + ":" + e.Game
	case r.Unique && e.Content != "":
		key = "u:" + string(e.Kind) + ":" + e.Content
	}
	if key != "" {
		if _, done := s.Seen[key]; done {
			res.Reason = "already counted"
			s.track(e, &res, now)
			return res
		}
	}
	if r.PerGameDay {
		k := "gd:" + string(e.Kind) + ":" + e.Game
		if s.DayCount[k] > 0 {
			res.Reason = "once per game per day"
			return res
		}
		s.DayCount[k]++
	}
	if e.Kind == GameLaunch {
		s.launchGenres(e.Game, e.Genre)
	}
	// Daily challenges count every event that counts at all (also past
	// a daily XP limit: the 4th read still counts toward "Read 3").
	s.progressDaily(e, now, &res)
	if r.XP == 0 && !r.Unique { // activity signals: counted, nothing to pay
		s.track(e, &res, now)
		return res
	}
	if r.DayMax > 0 && s.DayCount[string(e.Kind)] >= r.DayMax {
		res.Reason = "daily limit"
		s.track(e, &res, now)
		return res
	}
	if r.Group != "" && s.DayCount["g:"+r.Group] >= r.GroupMax {
		res.Reason = "daily limit"
		s.track(e, &res, now)
		return res
	}
	if r.WeekMax > 0 && s.WeekCnt[string(e.Kind)] >= r.WeekMax {
		res.Reason = "weekly limit"
		s.track(e, &res, now)
		return res
	}
	xp := r.XP
	if r.Repeatable {
		left := DailyCap - s.DayXP
		if left <= 0 {
			res.Reason = "daily cap"
			s.track(e, &res, now)
			return res
		}
		if xp > left {
			xp = left
		}
	}
	// Bonuses (one-time, outside the cap).
	if e.Kind == BuildValid && s.Counters["builds_valid"] == 0 {
		xp += FirstValidBuildBonus
	}
	if key != "" {
		s.Seen[key] = now.Unix()
		s.trimSeen()
	}
	s.DayCount[string(e.Kind)]++
	if r.Group != "" {
		s.DayCount["g:"+r.Group]++
	}
	if r.WeekMax > 0 {
		s.WeekCnt[string(e.Kind)]++
	}
	paid := s.grant(xp, e.Game, r.Repeatable, now, &res)
	res.XP, res.Carried = paid, xp-paid
	s.remember(Gain{Kind: e.Kind, XP: paid, At: now.Unix()})
	s.track(e, &res, now)
	s.eventLeft = nil     // carry isn't this event's XP
	s.payCarry(now, &res) // carried XP fills what this event left
	return res
}

// payCarry: carried XP fills what's left of today's extra ceiling.
func (s *State) payCarry(now time.Time, res *Result) {
	if s.Carry <= 0 || s.DayExtra >= ExtraCap {
		return
	}
	p := min(s.Carry, ExtraCap-s.DayExtra)
	s.Carry -= p
	s.DayExtra += p
	s.give(p, "", now, res)
}

// track: counters and achievements (paid or not: reading the 51st guide
// still counts toward Lore Accurate even after the day's cap).
func (s *State) track(e Event, res *Result, now time.Time) {
	c := s.Counters
	switch e.Kind {
	case GameLaunch:
		c["game_launches"]++
		if e.Game != "" && !s.Launched[e.Game] {
			s.Launched[e.Game] = true
			s.Explored[e.Game] = true
		}
	case FirstLaunch:
		if e.Game != "" {
			s.Launched[e.Game] = true
			s.Explored[e.Game] = true
		}
	case DiscoverGame:
		if e.Game != "" {
			s.Explored[e.Game] = true
		}
	case BriefDone:
		c["briefs"]++
	case TimeToPlay:
		c["time_to_play"]++
	case ContentView:
		if res.Reason == "already counted" {
			break
		}
		c["views"]++
		switch e.Topic {
		case "build", "loadout":
			c["view_builds"]++
		case "patch":
			c["view_patches"]++
		case "boss":
			c["view_boss"]++
		case "farm", "economy":
			c["view_farm"]++
		case "base":
			c["view_base"]++
		case "deck":
			c["view_decks"]++
		case "setup":
			c["view_setups"]++
		case "mods":
			c["view_mods"]++
		case "map":
			c["view_maps"]++
		case "discovery":
			c["view_secrets"]++
		case "meta":
			c["view_meta"]++
		}
		if e.Topic != "patch" {
			c["guides"]++
		}
		for _, g := range e.Genre {
			c["genre:"+g]++
		}
	case LinkClick:
		if res.Reason != "already counted" {
			c["links"]++
		}
	case Save:
		if res.Reason != "already counted" {
			c["saves"]++
			if e.Topic == "farm" || e.Topic == "build" || e.Topic == "loadout" {
				c["save_gear"]++
			}
		}
	case FavCreator:
		if res.Reason != "already counted" {
			c["favorites"]++
		}
	case Share:
		if res.XP > 0 || res.Reason == "weekly limit" {
			c["shares"]++
		}
	case Return:
		if e.Days >= 7 {
			c["away7"]++
		}
		if e.Days >= 30 {
			c["away30"]++
		}
	case BuildTool:
		c["build_tools"]++
	case BuildValid:
		if res.Reason != "already counted" {
			c["builds_valid"]++
			if e.Game != "" {
				c["build_game:"+e.Game]++
			}
		}
	case BuildImport:
		c["builds_imported"]++
	case BuildCustomize:
		c["builds_customized"]++
	case BuildCompare:
		c["builds_compared"]++
	case BuildShare:
		c["builds_shared"]++
	}
	s.checkAchievements(res, now)
}

// grant adds XP: lifetime, level progress (with overflow), banked XP at
// the top, Prestige Master levels after Prestige IX, and game mastery.
//
// Every award passes the daily ceiling here: what fits is paid now, the
// rest is carried. Returns the XP paid now.
func (s *State) grant(xp int, game string, everyday bool, now time.Time, res *Result) int {
	xp = min(xp, MaxEventXP) // no single reward over the cap (P0.4)
	if s.eventLeft != nil {
		xp = min(xp, *s.eventLeft) // one event's XP and its achievements together
		*s.eventLeft -= max(xp, 0)
	}
	if xp <= 0 {
		return 0
	}
	if everyday { // already clipped to DailyCap by Apply
		pay := max(min(xp, DailyCap-s.DayXP), 0)
		s.DayXP += pay
		s.give(pay, game, now, res)
		return pay
	}
	pay := max(min(xp, ExtraCap-s.DayExtra), 0)
	s.Carry += xp - pay
	s.DayExtra += pay
	s.give(pay, game, now, res)
	return pay
}

// MasteryKey maps a game key to the key its mastery adds up under (set
// from the catalog: Call of Duty's titles share the hub's). nil: the key.
var MasteryKey func(string) string

// give applies paid XP.
func (s *State) give(xp int, game string, now time.Time, res *Result) {
	if xp <= 0 {
		return
	}
	if MasteryKey != nil && game != "" {
		game = MasteryKey(game)
	}
	s.Lifetime += xp
	if game != "" {
		before := MasteryTier(s.Mastery[game])
		s.Mastery[game] += xp
		if t := MasteryTier(s.Mastery[game]); t > before {
			id := fmt.Sprintf("mastery:%s:%d", game, t)
			s.Unlocked[id] = now.Unix()
			res.Unlocked = append(res.Unlocked, id)
			s.Counters["mastery_tiers"]++
			s.Pending = append(s.Pending, Celebration{Kind: "mastery", Title: MasteryNames[t-1] + " mastery", Detail: game, Reward: []string{id}, At: now.Unix()})
		}
	}
	if s.Prestige > PrestigeMax {
		s.Cycle += xp
		for s.Cycle >= MasterNeed {
			s.Cycle -= MasterNeed
			s.MasterLevel++
			res.LevelsGained++
			s.Pending = append(s.Pending, Celebration{Kind: "level", Level: s.MasterLevel, Title: fmt.Sprintf("Prestige Master %d", s.MasterLevel), At: now.Unix()})
		}
		return
	}
	if s.Level >= MaxLevel {
		s.Banked += xp
		return
	}
	s.Cycle += xp
	for s.Level < MaxLevel && s.Cycle >= Need(s.Level) {
		s.Cycle -= Need(s.Level)
		s.Level++
		res.LevelsGained++
		s.levelUp(now, res)
	}
	if s.Level >= MaxLevel {
		s.Banked += s.Cycle
		s.Cycle = 0
	}
}

// MasterNeed: XP per Prestige Master level (uncapped).
const MasterNeed = 5000

// PrestigeMax: Prestige IX; after it, Prestige Master.
const PrestigeMax = 9

func (s *State) levelUp(now time.Time, res *Result) {
	rewards := RewardsAtLevel(s.Level, s.Prestige)
	for _, id := range rewards {
		if _, ok := s.Unlocked[id]; !ok {
			s.Unlocked[id] = now.Unix()
			res.Unlocked = append(res.Unlocked, id)
		}
	}
	rk := RankAt(s.Level)
	c := Celebration{Kind: "level", Level: s.Level, Title: fmt.Sprintf("Level %d", s.Level), Detail: rk.Name, At: now.Unix()}
	if len(rewards) > 0 {
		c.Kind, c.Reward = "milestone", rewards
		if rk.Level == s.Level {
			c.Title = fmt.Sprintf("Level %d · %s", s.Level, rk.Name)
		}
	}
	// Coalesce: several plain level-ups in one grant show as the last.
	if n := len(s.Pending); n > 0 && s.Pending[n-1].Kind == "level" && c.Kind == "level" && s.Pending[n-1].At == c.At {
		s.Pending[n-1] = c
	} else {
		s.Pending = append(s.Pending, c)
	}
	if s.Level >= MaxLevel {
		s.Counters["reached_100"] = 1
	}
}

// CanPrestige: level 100 and prestiges left.
func (s *State) CanPrestige() bool { return s.Level >= MaxLevel && s.Prestige < PrestigeMax }

// DoPrestige: the player confirmed. Level back to 1, everything earned kept
// (titles, rewards, mastery, lifetime XP); banked XP applies once.
func (s *State) DoPrestige(now time.Time) (Result, error) {
	s.norm()
	if !s.CanPrestige() {
		return Result{}, fmt.Errorf("not eligible")
	}
	s.Prestige++
	s.Level, s.Cycle = 1, 0
	res := Result{}
	for _, id := range PrestigeRewards(s.Prestige) {
		s.Unlocked[id] = now.Unix()
		res.Unlocked = append(res.Unlocked, id)
	}
	s.Counters["prestiges"] = s.Prestige
	s.Pending = append(s.Pending, Celebration{Kind: "prestige", Title: "Prestige " + Roman(s.Prestige) + " · " + PrestigeNames[s.Prestige-1], Reward: PrestigeRewards(s.Prestige), At: now.Unix()})
	bank := s.Banked
	s.Banked = 0
	if s.Prestige >= PrestigeMax {
		// Prestige IX done: the next level-100 becomes Prestige Master.
	}
	if bank > 0 {
		// Banked XP is applied once, without counting as lifetime again.
		// It passed the daily ceiling when it was earned.
		s.Lifetime -= bank
		s.give(bank, "", now, &res)
	}
	s.checkAchievements(&res, now)
	return res, nil
}

// EnterMaster: after Prestige IX at level 100, Prestige Master (uncapped).
func (s *State) EnterMaster(now time.Time) bool {
	if s.Prestige != PrestigeMax || s.Level < MaxLevel {
		return false
	}
	s.Prestige = PrestigeMax + 1
	s.Cycle, s.MasterLevel = s.Banked, 0
	s.Banked = 0
	res := Result{}
	for s.Cycle >= MasterNeed {
		s.Cycle -= MasterNeed
		s.MasterLevel++
		res.LevelsGained++
	}
	s.Unlocked["title:prestige-master"] = now.Unix()
	s.Pending = append(s.Pending, Celebration{Kind: "prestige", Title: "Prestige Master", Detail: "Uncapped levels from here.", Reward: []string{"title:prestige-master"}, At: now.Unix()})
	return true
}

// Progress: XP into the level and XP needed (Need of the level; at 100
// waiting to prestige, the banked XP over 0).
func (s State) Progress() (have, need int) {
	switch {
	case s.Prestige > PrestigeMax:
		return s.Cycle, MasterNeed
	case s.Level >= MaxLevel:
		return s.Banked, 0
	}
	return s.Cycle, Need(s.Level)
}

func (s *State) trimSeen() {
	const max = 6000
	if len(s.Seen) <= max {
		return
	}
	type kv struct {
		k string
		t int64
	}
	var all []kv
	for k, t := range s.Seen {
		if strings.HasPrefix(k, "once:") || strings.HasPrefix(k, "lg:") || strings.HasPrefix(k, "streak:") {
			continue // durable flags (one-time awards, genres played, streak milestones) stay
		}
		all = append(all, kv{k, t})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].t < all[j].t })
	// Down to 80%, so the sort runs once per 1,200 new entries, not on
	// every one (it made a year of events take 49 s in tests).
	for i := 0; i < len(all) && len(s.Seen) > max*4/5; i++ {
		delete(s.Seen, all[i].k)
	}
}

// PopCelebrations returns and clears pending celebrations.
func (s *State) PopCelebrations() []Celebration {
	c := s.Pending
	s.Pending = nil
	return c
}

// Roman numerals for prestige I–IX.
func Roman(n int) string {
	r := []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX"}
	if n >= 0 && n < len(r) {
		return r[n]
	}
	return fmt.Sprint(n)
}

// Sample: a deterministic state at a level and prestige, for previews and
// screenshots only (never saved as a player's progress).
func Sample(level, prestige int, now time.Time) State {
	s := New(now)
	res := Result{}
	for p := 0; p < prestige; p++ {
		s.give(TotalTo(MaxLevel), "", now, &res)
		s.DoPrestige(now)
	}
	if level > 1 {
		s.give(TotalTo(level)+Need(level)/3, "", now, &res)
	}
	s.Pending = nil
	return s
}

// ShareEligible: today's share XP hasn't been awarded yet (shows "+50 XP"
// beside the share button only while true).
func (s *State) ShareEligible(now time.Time) bool {
	s.norm()
	if !s.Enabled {
		return false
	}
	if s.Day != now.Format("2006-01-02") {
		return true
	}
	return s.DayCount[string(Share)] == 0
}

// installSalt: this PC's random salt (store.InstallSalt), for history
// signatures. Empty: entries aren't signed.
var installSalt []byte

// SetInstallSalt sets the salt history entries are signed with.
func SetInstallSalt(b []byte) { installSalt = append([]byte(nil), b...) }

func sign(g Gain) string {
	if len(installSalt) == 0 {
		return ""
	}
	m := hmac.New(sha256.New, installSalt)
	fmt.Fprintf(m, "%s|%d|%d|%s", g.Kind, g.XP, g.At, g.Note)
	return hex.EncodeToString(m.Sum(nil))[:32]
}

// UnsignedHistory counts history entries whose signature doesn't match
// (edited by hand, or written before signing existed).
func (s State) UnsignedHistory() int {
	n := 0
	for _, g := range s.History {
		if want := sign(g); want == "" || !hmac.Equal([]byte(want), []byte(g.Sig)) {
			n++
		}
	}
	return n
}

// Normalize: fills missing maps and grants what everyone owns (the free
// logo themes) for a state saved by an earlier version.
func (s *State) Normalize() { s.norm() }
