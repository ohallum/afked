package app

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"afked/internal/arcade"
	"afked/internal/xp"
)

// AFK Arcade (founder handoff "AFK Arcade", 2026-12-13): personal records
// live in arcade.json beside state.json; XP goes through the one AFKed
// XP state. Nothing is sent anywhere (local first, founder 2026-12-13).

const arcadeFile = "arcade.json"

// ArcadeRecords: the player's records (a copy the overlay keeps).
func (a *App) ArcadeRecords() *arcade.Records {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.arcadeLocked().Copy()
}

func (a *App) arcadeLocked() *arcade.Records {
	if a.arcadeRec == nil {
		r := arcade.NewRecords()
		if a.Store != nil {
			_ = a.Store.LoadJSON(arcadeFile, r)
		}
		a.arcadeRec = r
	}
	return a.arcadeRec
}

// ArcadeSave stores settings the overlay changed (controls).
func (a *App) ArcadeSave(r *arcade.Records) {
	a.mu.Lock()
	cur := a.arcadeLocked()
	cur.Mouse, cur.Mute = r.Mouse, r.Mute
	a.saveArcadeLocked()
	a.mu.Unlock()
}

func (a *App) saveArcadeLocked() {
	if a.Store != nil {
		if err := a.Store.SaveJSON(arcadeFile, a.arcadeRec); err != nil {
			a.Log("arcade: couldn't save records: %v", err)
		}
	}
}

// ArcadeFinish files a finished run: records, then XP.
func (a *App) ArcadeFinish(res arcade.Result) (arcade.Outcome, xp.Result) {
	now := a.Now()
	a.mu.Lock()
	rec := a.arcadeLocked()
	out := rec.Record(res, now)
	if len(res.Asked) > 0 {
		rec.NoteAsked(res.Game, res.Asked)
	}
	a.xpInitLocked()
	award := xp.ArcadeAward{ID: fmt.Sprintf("arcade:%s:%d", res.Game, now.UnixNano()), Game: arcade.InfoOf(res.Game).Name,
		Seconds: res.Seconds, FirstToday: out.FirstToday, NewBest: out.NewBest, AllFour: out.AllFour,
		SweatDone: out.SweatDone, Quests: out.Quests, Correct: res.Correct, Streak7: out.Streak7, Day: arcade.Day(now), Counters: out.Counters, Adds: out.Adds}
	var r xp.Result
	if res.Completed {
		r = a.state.XP.ApplyArcade(award, now)
		for _, id := range r.Achievements {
			for _, ac := range xp.ArcadeAchievements() {
				if ac.ID == id {
					rec.Note(id, ac.Name, now)
				}
			}
		}
		if total := r.XP + r.Bonus; total > 0 {
			a.lastGain = xpGain{n: total, at: now}
		}
	}
	a.saveArcadeLocked()
	a.mu.Unlock()
	a.Log("arcade: %s %s (%d), +%d XP", res.Game, map[bool]string{true: "daily", false: "practice"}[res.Daily], res.Score, r.XP+r.Bonus)
	a.saveState()
	if u, ok := a.UI.(XPUI); ok {
		u.XPChanged()
	}
	return out, r
}

// ExportArcadeImage saves a score card to Pictures\AFKed.
func (a *App) ExportArcadeImage(game string, png []byte) (string, error) {
	if len(png) == 0 {
		return "", fmt.Errorf("no image")
	}
	dir := filepath.Join(userDir("Pictures"), "AFKed")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, safeName("AFK Arcade "+arcade.InfoOf(arcade.GameID(game)).Name+" "+time.Now().Format("2006-01-02 1504"))+".png")
	if err := os.WriteFile(p, png, 0o644); err != nil {
		return "", err
	}
	return p, nil
}
