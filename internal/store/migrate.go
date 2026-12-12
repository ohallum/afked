package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// v0.71.0 P0.1: state.json is versioned (root schemaVersion, separate from
// xp.ruleVersion). Migrations run once, in order, when the state is loaded,
// before any XP code reads it. Each one writes a backup first, the result
// is written atomically, and running them again changes nothing.

// SchemaVersion: the state.json schema this build writes.
const SchemaVersion = 4

// MigrationRecord: one migration that ran on this PC (metrics.migrations).
type MigrationRecord struct {
	From          int    `json:"from"`
	To            int    `json:"to"`
	Name          string `json:"name"`
	At            int64  `json:"at"`
	OK            bool   `json:"ok"`
	Backup        string `json:"backup,omitempty"`
	RestoredLevel int    `json:"restoredLevel,omitempty"`
	FromCarry     int    `json:"fromCarry,omitempty"`
	Granted       int    `json:"granted,omitempty"`
	Streak        int    `json:"streak,omitempty"`
	Merged        int    `json:"merged,omitempty"` // game keys merged into their canonical key
	Scoped        int    `json:"scoped,omitempty"` // tool stars/pins placed on games (003)
	Unplaced      int    `json:"unplaced,omitempty"`
}

type migration struct {
	to   int
	name string
	run  func(s *Store, st *State, now time.Time, rec *MigrationRecord)
}

// migrations, oldest first. A new schema change appends one entry and
// bumps SchemaVersion; never edit a shipped one.
var migrations = []migration{
	{2, "001_xp_repair_v071", migrateXPRepair},
	{3, "002_canonical_game_ids", migrateCanonicalIDs},
	{4, "003_scoped_tools", migrateScopedTools},
}

// migrateXPRepair: the v0.67→v0.69 level loss (P0.1). The level goes back
// to the highest one the unlocks or the player's own log prove, paid from
// carry, and the streak is rebuilt from the briefing days.
func migrateXPRepair(s *Store, st *State, now time.Time, rec *MigrationRecord) {
	if st.XP.Version == 0 {
		return // XP never started on this PC
	}
	rep := st.XP.Repair(s.logPeakLevel(), st.ActiveDays, now)
	rec.RestoredLevel, rec.FromCarry, rec.Granted = rep.RestoredLevel, rep.FromCarry, rep.Granted
	rec.Streak = st.XP.Streak.Count
}

// levelLine: the app's XP log line ("xp +N (kind) → level L").
var levelLine = regexp.MustCompile(`xp \+\d+ \(.*\) → level (\d+)\s*$`)

// logPeakLevel: the highest level afked.log (and its rotated .old) shows.
// It's the player's own record on this PC; nothing leaves it.
func (s *Store) logPeakLevel() int {
	peak := 0
	for _, n := range []string{"afked.log.old", "afked.log"} {
		f, err := os.Open(filepath.Join(s.dir, n))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		for sc.Scan() {
			if m := levelLine.FindStringSubmatch(sc.Text()); m != nil {
				if v, err := strconv.Atoi(m[1]); err == nil {
					peak = max(peak, v)
				}
			}
		}
		f.Close()
	}
	return peak
}

// migrateState runs pending migrations on a loaded state. raw: the file as
// read (nil on first run). Returns true when the state must be saved.
func (s *Store) migrateState(st *State, raw []byte, now time.Time) bool {
	if st.SchemaVersion >= SchemaVersion {
		return false
	}
	if raw == nil { // first run: nothing to migrate
		st.SchemaVersion = SchemaVersion
		return true
	}
	backup := s.backup("state.json", raw, st.AppVersionLastRun, now)
	for _, m := range migrations {
		if st.SchemaVersion >= m.to {
			continue
		}
		rec := MigrationRecord{From: st.SchemaVersion, To: m.to, Name: m.name, At: now.Unix(), Backup: backup}
		m.run(s, st, now, &rec)
		rec.OK = true
		st.SchemaVersion = m.to
		st.Metrics.Migrations = append(st.Metrics.Migrations, rec)
		if s.Logf != nil {
			s.Logf("migration %s: schema %d → %d (restored level %d, from carry %d, streak %d)", m.name, rec.From, rec.To, rec.RestoredLevel, rec.FromCarry, rec.Streak)
		}
	}
	if n := len(st.Metrics.Migrations); n > 20 {
		st.Metrics.Migrations = st.Metrics.Migrations[n-20:]
	}
	return true
}

// KeepBackups: backups kept per file.
const KeepBackups = 5

// backup writes name.bak-v{app}-{yyyyMMddHHmmss} and keeps the newest
// KeepBackups. Returns the backup's file name ("" if it couldn't be
// written; the migration still runs, the original is replaced atomically).
func (s *Store) backup(name string, raw []byte, appVer string, now time.Time) string {
	if appVer == "" {
		appVer = "pre0.71"
	}
	appVer = strings.TrimPrefix(unsafeChars.ReplaceAllString(appVer, "_"), "v")
	bn := fmt.Sprintf("%s.bak-v%s-%s", name, appVer, now.Format("20060102150405"))
	if err := writeFileSync(filepath.Join(s.dir, bn), raw); err != nil {
		return ""
	}
	s.pruneBackups(name)
	return bn
}

func (s *Store) pruneBackups(name string) {
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	type bk struct {
		n string
		t time.Time
	}
	var bs []bk
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), name+".bak-") {
			if fi, err := e.Info(); err == nil {
				bs = append(bs, bk{e.Name(), fi.ModTime()})
			}
		}
	}
	sort.Slice(bs, func(i, j int) bool {
		if !bs[i].t.Equal(bs[j].t) {
			return bs[i].t.After(bs[j].t)
		}
		return bs[i].n > bs[j].n
	})
	for _, b := range bs[min(len(bs), KeepBackups):] {
		_ = os.Remove(filepath.Join(s.dir, b.n))
	}
}

// writeFileSync: write, flush to disk, close.
func writeFileSync(p string, b []byte) error {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// atomicWrite: name.tmp → fsync → rename over name. A crash at any point
// leaves either the old file or the new one, never a half-written file.
func atomicWrite(p string, b []byte) error {
	tmp := p + ".tmp"
	if err := writeFileSync(tmp, b); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func marshalState(v any) ([]byte, error) { return json.MarshalIndent(v, "", "  ") }
