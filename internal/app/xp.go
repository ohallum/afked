package app

import (
	"fmt"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/xp"
)

// AFKed XP (ADR-0022): events come from actions that already succeeded in
// the app (a launch detected, a briefing read, Time to Play, a guide
// opened), never from screens being drawn. Everything is local.

// XPUI is optionally implemented by the overlay: called after XP changes
// (a gain to float, celebrations to queue). It must not steal focus.
type XPUI interface {
	XPChanged()
}

// xpGain: the last award, for the header's "+XP" float.
type xpGain struct {
	n  int
	at time.Time
}

func (a *App) xpInitLocked() {
	if a.state.XP.Version == 0 {
		a.state.XP = xp.New(a.Now())
	}
	a.state.XP.Normalize() // the free logo themes, for players from before them
}

// awardLocked applies one event (a.mu held).
func (a *App) awardLocked(e xp.Event) xp.Result {
	a.xpInitLocked()
	now := a.Now()
	if e.At.IsZero() {
		e.At = now
	}
	if e.Game != "" && e.Name == "" {
		if gs := a.state.Games[e.Game]; gs != nil {
			e.Name = gs.Name
		}
	}
	if e.Game != "" && a.GameTags != nil && e.Genre == nil {
		e.Genre = xp.NormalizeGenres(a.GameTags(e.Game))
	}
	if e.Game != "" && (e.Kind == xp.DiscoverGame || e.Kind == xp.GameLaunch || e.Kind == xp.FirstLaunch) {
		a.state.XP.ExploreGenres(e.Game, e.Genre)
	}
	r := a.state.XP.Apply(e, now)
	if total := r.XP + r.Bonus; total > 0 {
		a.lastGain = xpGain{n: total, at: now}
		a.Log("xp +%d (%s%s) → level %d", total, e.Kind, ifStr(r.Bonus > 0, ", achievement", ""), a.state.XP.Level)
	}
	return r
}

func ifStr(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}

// Award records an event, saves and tells the overlay.
func (a *App) Award(e xp.Event) xp.Result {
	a.mu.Lock()
	r := a.awardLocked(e)
	a.mu.Unlock()
	if r.XP+r.Bonus > 0 || len(r.Unlocked) > 0 || len(r.Achievements) > 0 {
		a.saveState()
		if u, ok := a.UI.(XPUI); ok {
			u.XPChanged()
		}
	}
	return r
}

// XPState: a copy of the player's progression for the overlay.
func (a *App) XPState() xp.State {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.xpInitLocked()
	return a.state.XP
}

// XPGain: the last award and when (the header floats it briefly).
func (a *App) XPGain() (int, time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastGain.n, a.lastGain.at
}

// XPEquip / XPUnequip: the Locker.
func (a *App) XPEquip(id string) error {
	a.mu.Lock()
	a.xpInitLocked()
	err := a.state.XP.Equip(id)
	a.mu.Unlock()
	if err == nil {
		a.saveState()
	}
	return err
}

func (a *App) XPUnequip(slot, id string) {
	a.mu.Lock()
	a.xpInitLocked()
	a.state.XP.Unequip(slot, id)
	a.mu.Unlock()
	a.saveState()
}

// XPPrestige: the player confirmed a prestige (or Prestige Master).
func (a *App) XPPrestige() error {
	a.mu.Lock()
	a.xpInitLocked()
	var err error
	if a.state.XP.Prestige == xp.PrestigeMax && a.state.XP.Level >= xp.MaxLevel {
		if !a.state.XP.EnterMaster(a.Now()) {
			err = fmt.Errorf("not eligible")
		}
	} else {
		_, err = a.state.XP.DoPrestige(a.Now())
	}
	a.mu.Unlock()
	if err == nil {
		a.saveState()
		if u, ok := a.UI.(XPUI); ok {
			u.XPChanged()
		}
	}
	return err
}

// XPCelebrations: pending celebrations, cleared (shown when AFKed is in
// front; the overlay asks only then).
func (a *App) XPCelebrations() []xp.Celebration {
	a.mu.Lock()
	c := a.state.XP.PopCelebrations()
	a.mu.Unlock()
	if len(c) > 0 {
		a.saveState()
	}
	return c
}

// SetXPEnabled: the feature flag (Settings).
func (a *App) SetXPEnabled(on bool) {
	a.mu.Lock()
	a.xpInitLocked()
	a.state.XP.Enabled = on
	a.mu.Unlock()
	a.saveState()
}

// xpAppStart: AFKed opened today; back after time away; legacy history.
func (a *App) xpAppStart() {
	a.mu.Lock()
	a.xpInitLocked()
	now := a.Now()
	last := a.state.XP.LastActive
	day := now.Format("2006-01-02")
	if last != "" && last < day {
		if t, err := time.ParseInLocation("2006-01-02", last, now.Location()); err == nil {
			if days := int(now.Sub(t).Hours() / 24); days >= 7 {
				a.awardLocked(xp.Event{ID: "return:" + day, Kind: xp.Return, Content: "return:" + day, Days: days})
			}
		}
	}
	a.awardLocked(xp.Event{ID: "app:" + day, Kind: xp.AppLaunch})
	if a.Version != "" {
		a.state.XP.CheckLegacy(a.Version, now, a.OriginalRoster)
	}
	a.mu.Unlock()
	a.saveState()
}

// storyEvent: XP for opening a build, guide or patch (unique per story),
// or a video/creator link.
func (a *App) storyEvent(s briefing.Story) {
	if s.Sponsored || s.ID == "" {
		return
	}
	a.mu.Lock()
	key := a.onScreen
	if key == "" {
		key = a.last.GameKey
	}
	kind := ""
	if a.IntelProfile != nil && s.Topic != "" {
		if p := a.IntelProfile(key); p != nil {
			if t, ok := p.Topic(s.Topic); ok {
				kind = t.Kind
			}
		}
	}
	a.mu.Unlock()
	game := gameIDOf(key)
	if strings.Contains(s.URL, "youtube.com") || s.Section == intel.Media {
		a.Award(xp.Event{ID: "link:" + s.ID, Kind: xp.LinkClick, Game: game, Content: "story:" + s.ID})
		a.Award(xp.Event{ID: "video:" + s.ID, Kind: xp.VideoWatch, Game: game}) // daily challenge "Watch 2 videos"
		return
	}
	if kind == "" {
		switch s.Section {
		case intel.Updates:
			kind = "patch"
		case intel.Meta:
			kind = "meta"
		case intel.Guides, intel.Discoveries:
			kind = "progression"
		default:
			return // news and community posts don't pay
		}
	}
	a.Award(xp.Event{ID: "view:" + s.ID, Kind: xp.ContentView, Game: game, Content: "story:" + s.ID, Topic: kind})
}

// gameIDOf: the canonical game for mastery (editions share their game:
// WoW Forever and Retail both build World of Warcraft mastery? No: each
// edition is its own canonical game, as in the catalog's briefings).
func gameIDOf(key string) string { return key }

// Shared: AFKed's link was copied to share (once a week; the first share
// ever carries a bonus). A copy isn't proof anyone opened it.
// Shared: AFKed's link was copied (only after the clipboard write worked).
// +50 XP on the first copy of the local day; reports whether it was
// awarded now. Idempotent: the event ID is the day.
func (a *App) Shared() bool {
	day := a.Now().Format("2006-01-02")
	g := a.Award(xp.Event{ID: "share:" + day, Kind: xp.Share, Content: "share:" + day})
	return g.XP > 0
}

// ShareXPEligible: "+50 XP" may show beside the share button.
func (a *App) ShareXPEligible() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state.XP.ShareEligible(a.Now())
}

// BriefRead: the player saw a fresh briefing's catch-up (once per brief).
func (a *App) briefReadLocked(key, sig string) {
	a.awardLocked(xp.Event{ID: "brief:" + key + ":" + sig, Kind: xp.BriefDone, Game: key, Content: "brief:" + key + ":" + sig})
}

// Activity: a challenge-counted action from the overlay (minimize,
// restore, search, buildlab, meta). No XP of its own; each one counts once.
func (a *App) Activity(kind string) {
	k := map[string]xp.Kind{"minimize": xp.Minimize, "restore": xp.Restore, "search": xp.SearchUsed, "buildlab": xp.BuildLabUse, "meta": xp.MetaView}[kind]
	if k == "" {
		return
	}
	a.Award(xp.Event{ID: fmt.Sprintf("%s:%d", kind, a.Now().UnixNano()), Kind: k})
}

// FeedbackOpened: the player opened the feedback or "Request a game" email
// (v0.95.2). It counts toward the weekly "Help make AFKed better" quest,
// once a day at most; AFKed never knows whether the email was sent.
func (a *App) FeedbackOpened() xp.Result {
	return a.Award(xp.Event{ID: "feedback:" + a.Now().Format("2006-01-02"), Kind: xp.FeedbackOpen})
}
