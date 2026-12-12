package xp

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// v0.71.0 P0.1 (founder, 2026-12-12): an XP rule change never lowers a
// player's level, and the streak follows the days AFKed was really used.
// The v0.68 pace change re-derived Obie's level from Lv 15 to Lv 4 and kept
// the difference in Carry; these helpers put the level back, paying the XP
// it represents out of Carry so nothing is counted twice.

// Grandfathered: a level kept across a rule change (state.json → xp).
type Grandfathered struct {
	Level           int   `json:"level"`
	FromRuleVersion int   `json:"fromRuleVersion"`
	FromCarry       int   `json:"fromCarry,omitempty"` // XP taken out of Carry to restore it
	Granted         int   `json:"granted,omitempty"`   // XP added beyond what Carry held
	At              int64 `json:"at,omitempty"`
}

// RestoredKind: the one "Progress restored" notice (never a level-down).
const RestoredKind = "restored"

// clock: time for rule migrations that run inside norm() (tests replace it).
var clock = time.Now

// HoldLevel raises the level back to prev when a rule change left it lower.
// The XP that the missing levels represent is paid from Carry first (it is
// the player's own XP, queued); any shortfall is granted, because a rule
// change must never cost a level. Unlocks, equipped items, mastery and
// prestige are untouched; level rewards up to prev are made sure of,
// silently. Returns the XP restored (0: nothing to do).
func (s *State) HoldLevel(prev int, now time.Time) int {
	prev = min(prev, MaxLevel)
	if prev <= s.Level || s.Prestige > PrestigeMax {
		return 0
	}
	need := TotalTo(prev) - (TotalTo(s.Level) + s.Cycle)
	need = max(need, 0)
	fromCarry := min(need, s.Carry)
	s.Carry -= fromCarry
	s.Lifetime += need
	s.Level, s.Cycle = prev, 0
	if s.Level >= MaxLevel {
		s.Banked = 0
	}
	for l := 2; l <= prev; l++ {
		for _, id := range RewardsAtLevel(l, s.Prestige) {
			if _, ok := s.Unlocked[id]; !ok {
				s.Unlocked[id] = now.Unix()
			}
		}
	}
	g := &Grandfathered{Level: prev, FromRuleVersion: s.RuleVersion, At: now.Unix()}
	if s.Grandfathered != nil && s.Grandfathered.Level > prev {
		g.Level = s.Grandfathered.Level
	}
	if s.Grandfathered != nil {
		g.FromCarry, g.Granted = s.Grandfathered.FromCarry, s.Grandfathered.Granted
	}
	g.FromCarry += fromCarry
	g.Granted += need - fromCarry
	s.Grandfathered = g
	s.restoredNotice(now)
	return need
}

// restoredNotice: drop queued level notices at or below the level (they'd
// read as a level-down) and queue the single "Progress restored" notice.
func (s *State) restoredNotice(now time.Time) {
	kept := s.Pending[:0]
	for _, c := range s.Pending {
		if c.Kind == RestoredKind || ((c.Kind == "level" || c.Kind == "milestone") && c.Level <= s.Level) {
			continue
		}
		kept = append(kept, c)
	}
	s.Pending = append(kept, Celebration{Kind: RestoredKind, Level: s.Level,
		Title:  "Progress restored",
		Detail: fmt.Sprintf("Lv %d carried over from your last version.", s.Level),
		At:     now.Unix()})
}

// ProvenLevel: the highest level the unlocks prove (ach:level-N).
func ProvenLevel(unlocked map[string]int64) int {
	best := 0
	for id := range unlocked {
		if n, err := strconv.Atoi(strings.TrimPrefix(id, "ach:level-")); err == nil && strings.HasPrefix(id, "ach:level-") {
			best = max(best, n)
		}
	}
	return min(best, MaxLevel)
}

// RebuildStreak recomputes the streak from the days AFKed was used
// (founder, 2026-12-12: a briefing day or a challenge day both count).
// days: local dates (YYYY-MM-DD) a briefing was shown. The challenge days
// already in the streak are kept. Milestones the rebuilt streak passes are
// paid once (as everywhere else), quietly: the restored notice covers them.
// Returns true when the streak changed.
func (s *State) RebuildStreak(days []string, now time.Time) bool {
	set := map[string]bool{}
	for _, d := range days {
		if _, err := time.Parse("2006-01-02", d); err == nil {
			set[d] = true
		}
	}
	if last, err := time.ParseInLocation("2006-01-02", s.Streak.Last, now.Location()); err == nil {
		for i := 0; i < s.Streak.Count; i++ {
			set[last.AddDate(0, 0, -i).Format("2006-01-02")] = true
		}
	}
	if len(set) == 0 {
		return false
	}
	all := make([]string, 0, len(set))
	for d := range set {
		all = append(all, d)
	}
	sort.Strings(all)
	longest, run, cur, curEnd := 0, 0, 0, ""
	today := now.Format("2006-01-02")
	yest := now.AddDate(0, 0, -1).Format("2006-01-02")
	for i, d := range all {
		if d > today {
			break // a clock turned forward earlier doesn't count
		}
		if i > 0 && nextDay(all[i-1]) == d {
			run++
		} else {
			run = 1
		}
		longest = max(longest, run)
		if d == today || d == yest {
			cur, curEnd = run, d
		}
	}
	old := s.Streak
	if curEnd != "" {
		s.Streak.Count, s.Streak.Last = cur, curEnd
	}
	s.Streak.Best = max(s.Streak.Best, longest, s.Streak.Count)
	var res Result
	for _, r := range StreakRewards {
		key := fmt.Sprintf("streak:%d", r.Days)
		if r.Days > s.Streak.Best {
			break
		}
		if _, got := s.Seen[key]; got {
			continue
		}
		s.Seen[key] = now.Unix()
		paid := s.grant(r.XP, "", false, now, &res)
		s.remember(Gain{Kind: "streak", XP: paid, At: now.Unix(), Note: fmt.Sprintf("%d-day streak", r.Days)})
		if r.Reward != "" {
			if _, ok := s.Unlocked[r.Reward]; !ok {
				s.Unlocked[r.Reward] = now.Unix()
			}
		}
	}
	return s.Streak != old
}

func nextDay(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}

// MarkActiveDay: AFKed briefed the player today, which keeps the streak
// alive (founder, 2026-12-12: a briefing day or a challenge done).
func (s *State) MarkActiveDay(now time.Time) Result {
	s.norm()
	var res Result
	s.streakDay(now, &res)
	return res
}

// RepairReport: what Repair changed (for metrics.migrations).
type RepairReport struct {
	RestoredLevel int
	FromCarry     int
	Granted       int
	StreakChanged bool
}

// Repair is the v0.71 one-time repair (P0.1): the level goes back to the
// highest proven one (an ach:level-N unlock, or logPeak: the highest
// "→ level L" in the player's own afked.log), and the streak is rebuilt
// from the briefing days. Running it again changes nothing.
func (s *State) Repair(logPeak int, activeDays []string, now time.Time) RepairReport {
	s.norm()
	var rep RepairReport
	if s.Prestige == 0 && s.MasterLevel == 0 {
		target := max(ProvenLevel(s.Unlocked), min(logPeak, MaxLevel))
		carryBefore := s.Carry
		if n := s.HoldLevel(target, now); n > 0 {
			rep.RestoredLevel = s.Level
			rep.FromCarry = carryBefore - s.Carry
			rep.Granted = n - rep.FromCarry
		}
	}
	rep.StreakChanged = s.RebuildStreak(activeDays, now)
	return rep
}

// migrateV3 (v0.71 P0.4): rule 3's curve starts faster. The level is
// re-derived from lifetime XP on the new curve and never lowered (a player
// the new curve puts lower keeps their level: HoldLevel). A player it puts
// higher gets the levels and their rewards at once, with one notice.
func (s *State) migrateV3() {
	if s.RuleVersion >= 3 {
		return
	}
	s.RuleVersion = 3
	s.DayXP, s.DayExtra = min(s.DayXP, DailyCap), min(s.DayExtra, ExtraCap)
	if s.Prestige > 0 || s.MasterLevel > 0 {
		return // prestige levels aren't derived from lifetime XP
	}
	now := clock()
	prev := s.Level
	s.Level, s.Cycle, s.Banked = 1, s.Lifetime, 0
	for s.Level < MaxLevel && s.Cycle >= Need(s.Level) {
		s.Cycle -= Need(s.Level)
		s.Level++
	}
	if s.Level >= MaxLevel {
		s.Banked, s.Cycle = s.Cycle, 0
	}
	switch {
	case s.Level < prev:
		s.HoldLevel(prev, now)
	case s.Level > prev:
		for l := 2; l <= s.Level; l++ {
			for _, id := range RewardsAtLevel(l, s.Prestige) {
				if _, ok := s.Unlocked[id]; !ok {
					s.Unlocked[id] = now.Unix()
				}
			}
		}
		s.Pending = append(s.Pending, Celebration{Kind: "level", Level: s.Level,
			Title: fmt.Sprintf("Level %d", s.Level), Detail: "New XP rules: a faster start", At: now.Unix()})
	}
}
