package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"afked/internal/xp"
)

// v0.71 P0.1 fixtures (docs/REGRESSIONS.md):
//   - state-v070-obie.json: the founder's real v0.70.0 state.json (personal
//     reading history and game list removed): Lv 5, lifetime 585,
//     ach:level-10 unlocked, carry 7945, activeDays 12-09..12-12.
//   - state-v069-obie.json: the same at v0.69.0 as the handoff observed it
//     (Lv 4, lifetime 535, carry 5345).
//   - state-v067.json: rule version 1, Lv 15, best streak 3.
//   - afked-v067-v070.log: the XP lines of the founder's afked.log (Lv 15
//     at 07:36, Lv 4 at 09:07 after the update).

var fixtureNow = time.Date(2026, 12, 12, 15, 0, 0, 0, time.Local)

func fixtureStore(t *testing.T, fixture string, withLog bool) (*Store, []byte) {
	t.Helper()
	dir := t.TempDir()
	raw, err := os.ReadFile(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if withLog {
		lg, err := os.ReadFile(filepath.Join("testdata", "afked-v067-v070.log"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "afked.log"), lg, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.AppVersion = "0.71.0"
	s.Now = func() time.Time { return fixtureNow }
	return s, raw
}

func unlockedOf(t *testing.T, raw []byte) map[string]int64 {
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	return st.XP.Unlocked
}

// canonUnlock: an unlock ID after migration 002 (mastery keys move to the
// game's canonical / hub key).
func canonUnlock(id string) string {
	if !strings.HasPrefix(id, "mastery:") {
		return id
	}
	i := strings.LastIndexByte(id, ':')
	return "mastery:" + canonicalCatalog().MasteryKey(id[len("mastery:"):i]) + id[i:]
}

func noLevelDown(t *testing.T, st *State, before int) {
	t.Helper()
	restored := 0
	for _, c := range st.XP.Pending {
		if (c.Kind == "level" || c.Kind == "milestone") && c.Level < before {
			t.Errorf("level-down notice queued: %+v", c)
		}
		if c.Kind == xp.RestoredKind {
			restored++
			if !strings.Contains(c.Detail, "carried over") {
				t.Errorf("restored notice copy: %q", c.Detail)
			}
		}
	}
	if restored > 1 {
		t.Errorf("%d restored notices, want one", restored)
	}
}

func TestMigrateV070ObieFixture(t *testing.T) {
	s, raw := fixtureStore(t, "state-v070-obie.json", true)
	st := s.LoadState()
	x := st.XP
	if st.SchemaVersion != SchemaVersion || st.AppVersionLastRun != "0.71.0" {
		t.Errorf("schema %d app %q", st.SchemaVersion, st.AppVersionLastRun)
	}
	// The log proves Lv 15 (founder decision 2026-12-12: restore it, paid from carry).
	if x.Level != 15 || x.Cycle != 0 {
		t.Errorf("level %d cycle %d, want 15/0", x.Level, x.Cycle)
	}
	if x.Grandfathered == nil || x.Grandfathered.Level != 15 || x.Grandfathered.FromRuleVersion < 2 {
		t.Errorf("grandfathered %+v", x.Grandfathered)
	}
	need := xp.TotalTo(15) - 585
	if x.Lifetime != xp.TotalTo(15) || x.Grandfathered.FromCarry != need || x.Grandfathered.Granted != 0 {
		t.Errorf("lifetime %d fromCarry %+v, want %d from carry", x.Lifetime, x.Grandfathered, need)
	}
	// Nothing double-counted: lifetime + carry only grew by the 3-day streak reward (50).
	if got, want := x.Lifetime+x.Carry, 585+7945+50; got != want {
		t.Errorf("lifetime+carry %d, want %d", got, want)
	}
	if x.Streak.Count != 4 || x.Streak.Best < 4 || x.Streak.Last != "2026-12-12" {
		t.Errorf("streak %+v, want 4/4", x.Streak)
	}
	for id := range unlockedOf(t, raw) {
		if _, ok := x.Unlocked[canonUnlock(id)]; !ok {
			t.Errorf("unlock %s lost", id)
		}
	}
	if x.Mastery["bnet-wow@forever"] != 260 || x.Equipped["title"] != "title:side-quest-enjoyer" {
		t.Error("mastery or equipped changed")
	}
	noLevelDown(t, st, 15)
	m := st.Metrics.Migrations
	if len(m) != 3 || !m[0].OK || m[0].RestoredLevel != 15 || m[0].FromCarry != need || m[0].From != 0 || m[0].To != 2 || m[1].To != 3 || m[2].To != 4 {
		t.Errorf("metrics.migrations %+v", m)
	}
	// Second launch: a no-op, byte for byte.
	b1, _ := os.ReadFile(filepath.Join(s.Dir(), "state.json"))
	st2 := s.LoadState()
	b2, _ := os.ReadFile(filepath.Join(s.Dir(), "state.json"))
	if !bytes.Equal(b1, b2) || st2.XP.Level != 15 || len(st2.Metrics.Migrations) != 3 {
		t.Error("second load changed the state")
	}
}

func TestMigrateV070ObieWithoutLog(t *testing.T) {
	// No log evidence left: the ach:level-10 floor wins.
	s, _ := fixtureStore(t, "state-v070-obie.json", false)
	x := s.LoadState().XP
	if x.Level != 10 || x.Grandfathered == nil || x.Grandfathered.Level != 10 {
		t.Errorf("level %d grandfathered %+v, want 10", x.Level, x.Grandfathered)
	}
	if x.Streak.Count != 4 {
		t.Errorf("streak %+v", x.Streak)
	}
}

func TestMigrateV069ObieFixture(t *testing.T) {
	s, _ := fixtureStore(t, "state-v069-obie.json", true)
	st := s.LoadState()
	if st.XP.Level < 10 || st.XP.Level != 15 {
		t.Errorf("level %d, want 15", st.XP.Level)
	}
	if st.XP.Streak.Count != 4 || st.XP.Streak.Best < 4 {
		t.Errorf("streak %+v", st.XP.Streak)
	}
	if st.XP.Carry < 0 || st.XP.Cycle < 0 {
		t.Errorf("negative carry/cycle: %+v", st.XP)
	}
	noLevelDown(t, st, 15)
}

func TestMigrateV067Fixture(t *testing.T) {
	s, raw := fixtureStore(t, "state-v067.json", false)
	st := s.LoadState()
	x := st.XP
	if x.RuleVersion != xp.RuleVersion || x.Level < 15 {
		t.Errorf("rule %d level %d, want ≥15", x.RuleVersion, x.Level)
	}
	if x.Streak.Best < 3 {
		t.Errorf("best streak %d < 3", x.Streak.Best)
	}
	for id := range unlockedOf(t, raw) {
		if _, ok := x.Unlocked[canonUnlock(id)]; !ok {
			t.Errorf("unlock %s lost", id)
		}
	}
	if x.Cycle < 0 || x.Carry < 0 {
		t.Errorf("negative: %+v", x)
	}
	noLevelDown(t, st, 15)
}

func TestMigrationIdempotent(t *testing.T) {
	s, _ := fixtureStore(t, "state-v070-obie.json", true)
	st := s.LoadState()
	once, _ := json.Marshal(st.XP)
	// Run the migration again on the migrated state.
	st.SchemaVersion = 1
	s.migrateState(st, []byte("{}"), fixtureNow.Add(time.Hour))
	twice, _ := json.Marshal(st.XP)
	if !bytes.Equal(once, twice) {
		t.Errorf("second run changed xp:\n%s\n%s", once, twice)
	}
}

func TestBackupWritten(t *testing.T) {
	s, raw := fixtureStore(t, "state-v070-obie.json", false)
	// Seven older backups: only the newest five may remain.
	for i := 0; i < 7; i++ {
		p := filepath.Join(s.Dir(), "state.json.bak-vold-2026120"+string(rune('1'+i))+"000000")
		_ = os.WriteFile(p, []byte("{}"), 0o644)
		mt := fixtureNow.Add(-time.Duration(10-i) * time.Hour)
		_ = os.Chtimes(p, mt, mt)
	}
	st := s.LoadState()
	bn := st.Metrics.Migrations[0].Backup
	if !strings.HasPrefix(bn, "state.json.bak-vpre0.71-20261212150000") {
		t.Errorf("backup name %q", bn)
	}
	b, err := os.ReadFile(filepath.Join(s.Dir(), bn))
	if err != nil || !bytes.Equal(b, raw) {
		t.Fatal("backup isn't the original file")
	}
	ents, _ := os.ReadDir(s.Dir())
	n := 0
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "state.json.bak-") {
			n++
		}
	}
	if n != KeepBackups {
		t.Errorf("%d backups kept, want %d", n, KeepBackups)
	}
}

func TestAtomicWrite(t *testing.T) {
	s, _ := fixtureStore(t, "state-v070-obie.json", false)
	st := s.LoadState()
	p := filepath.Join(s.Dir(), "state.json")
	good, _ := os.ReadFile(p)
	// A crash mid-write leaves a half-written .tmp; the real file is intact.
	_ = os.WriteFile(p+".tmp", good[:len(good)/2], 0o644)
	if got := s.LoadState(); got.XP.Level != st.XP.Level {
		t.Error("half-written tmp file was read")
	}
	// A write that fails before the rename leaves the old file untouched.
	_ = os.Remove(p + ".tmp")
	_ = os.Mkdir(p+".tmp", 0o755) // the tmp path can't be opened as a file
	if err := s.SaveState(st, fixtureNow); err == nil {
		t.Error("save should fail")
	}
	if b, _ := os.ReadFile(p); !bytes.Equal(b, good) {
		t.Error("failed write changed state.json")
	}
	_ = os.Remove(p + ".tmp")
	if err := s.SaveState(st, fixtureNow); err != nil {
		t.Fatal(err)
	}
	var back State
	if b, _ := os.ReadFile(p); json.Unmarshal(b, &back) != nil || back.XP.Level != st.XP.Level {
		t.Error("saved file doesn't parse")
	}
	if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
		t.Error(".tmp left behind")
	}
}

func TestFirstRunNoMigration(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := s.LoadState()
	if st.SchemaVersion != SchemaVersion || len(st.Metrics.Migrations) != 0 {
		t.Errorf("first run: schema %d migrations %d", st.SchemaVersion, len(st.Metrics.Migrations))
	}
	if ents, _ := os.ReadDir(s.Dir()); len(ents) != 1 { // just cache/
		t.Errorf("first run wrote files: %v", ents)
	}
}

func TestFixturesHaveNoReadingHistory(t *testing.T) {
	// The repo is public: fixtures from a real PC keep no URLs, video IDs or
	// game list (see the header comment).
	for _, f := range []string{"state-v067.json", "state-v069-obie.json", "state-v070-obie.json"} {
		b, _ := os.ReadFile(filepath.Join("testdata", f))
		for _, bad := range []string{"://", "yt:video", "\"games\"", "\"sponsorship\"", "\"sponsorSeen\""} {
			if bytes.Contains(b, []byte(bad)) {
				t.Errorf("%s contains %q", f, bad)
			}
		}
	}
}

// TestMigrateCanonicalIDs (v0.71 P0.2): the founder's three Call of Duty
// identities (steam-1938090, local-cod25, steam-3606480) become the hub and
// its Black Ops 7 title everywhere, once.
func TestMigrateCanonicalIDs(t *testing.T) {
	s, raw := fixtureStore(t, "state-v070-obie.json", false)
	var doc map[string]any
	_ = json.Unmarshal(raw, &doc)
	t0 := "2026-12-07T17:40:00Z"
	if x, ok := doc["xp"].(map[string]any); ok {
		x["recent"] = []any{"discover:local-cod25", "tool:ttk|local-cod25"} // the founder's real file had these
	}
	doc["games"] = map[string]any{
		"local-cod25":    map[string]any{"name": "cod25", "launches": 5, "firstSeen": t0, "lastStart": "2026-12-12T07:30:00Z", "shown": map[string]any{"a": 1}},
		"steam-3606480":  map[string]any{"name": "Call of Duty: Black Ops 7", "launches": 2, "firstSeen": "2026-12-10T10:00:00Z", "shown": map[string]any{"b": 2}},
		"steam-1938090":  map[string]any{"name": "Call of Duty", "launches": 1, "firstSeen": "2026-12-11T16:03:04Z"},
		"local-my-indie": map[string]any{"name": "My Indie", "launches": 1},
	}
	b, _ := json.Marshal(doc)
	_ = os.WriteFile(filepath.Join(s.Dir(), "state.json"), b, 0o644)
	builds := `{"version":1,"builds":[{"id":"x","game":"local-cod25","tool":"ttk","extra":"kept"}],"used":{"ttk|local-cod25":true,"loadout|steam-1938090":true}}`
	_ = os.WriteFile(filepath.Join(s.Dir(), "builds.json"), []byte(builds), 0o644)

	st := s.LoadState()
	g := st.Games["steam-1938090@bo7"]
	if g == nil || g.Launches != 7 || g.Name != "Call of Duty: Black Ops 7" || len(g.Shown) != 2 || g.FirstSeen.Format(time.RFC3339) != t0 {
		t.Fatalf("Black Ops 7 merged: %+v", g)
	}
	if st.Games["steam-1938090"] == nil || st.Games["local-my-indie"] == nil {
		t.Error("the hub and an uncatalogued game stay")
	}
	for _, k := range []string{"local-cod25", "steam-3606480"} {
		if st.Games[k] != nil {
			t.Errorf("%s still a game", k)
		}
	}
	x := st.XP
	if x.Mastery["steam-1938090"] != 380 || x.Mastery["local-cod25"] != 0 {
		t.Errorf("mastery %v, want CoD 165+215 = 380", x.Mastery)
	}
	if _, ok := x.Unlocked["mastery:steam-1938090:1"]; !ok {
		t.Error("mastery tier lost")
	}
	for id := range x.Unlocked {
		if strings.Contains(id, "local-cod25") {
			t.Errorf("unlock %s not moved", id)
		}
	}
	if strings.Contains(x.Equipped["badge"], "local-cod25") || strings.Count(x.Equipped["badge"], "mastery:steam-1938090:1") != 1 {
		t.Errorf("badge %q", x.Equipped["badge"])
	}
	for k := range x.Seen {
		if strings.Contains(k, "local-cod25") {
			t.Errorf("seen %s not moved", k)
		}
	}
	all, _ := json.Marshal(st)
	if strings.Contains(string(all), "local-cod25") || strings.Contains(string(all), "steam-3606480") {
		t.Error("an old CoD key is left in state.json")
	}
	if n := st.Metrics.Migrations[1].Merged; n != 2 {
		t.Errorf("merged %d, want 2", n)
	}
	nb, _ := os.ReadFile(filepath.Join(s.Dir(), "builds.json"))
	if strings.Contains(string(nb), "local-cod25") || !strings.Contains(string(nb), `"steam-1938090@bo7"`) || !strings.Contains(string(nb), `"kept"`) {
		t.Errorf("builds.json: %s", nb)
	}
	ents, _ := os.ReadDir(s.Dir())
	bk := false
	for _, e := range ents {
		bk = bk || strings.HasPrefix(e.Name(), "builds.json.bak-")
	}
	if !bk {
		t.Error("builds.json backup missing")
	}
	// Idempotent: running 002 again changes nothing.
	once, _ := json.Marshal(st)
	st.SchemaVersion = 2
	st.Metrics.Migrations = st.Metrics.Migrations[:1]
	s.migrateState(st, []byte("{}"), fixtureNow)
	st.Metrics.Migrations[1].At, st.Metrics.Migrations[1].Backup = fixtureNow.Unix(), ""
	var a1, a2 State
	_ = json.Unmarshal(once, &a1)
	twice, _ := json.Marshal(st)
	_ = json.Unmarshal(twice, &a2)
	a1.Metrics.Migrations, a2.Metrics.Migrations = nil, nil
	j1, _ := json.Marshal(a1)
	j2, _ := json.Marshal(a2)
	if !bytes.Equal(j1, j2) {
		t.Error("second run of 002 changed the state")
	}
}
