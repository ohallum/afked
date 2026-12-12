package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// withOpened: a fixture plus the one fact migration 003 reads from the
// founder's real file (curseforge-wow opened under bnet-wow@forever). The
// public fixtures keep no game list, so the test adds it.
func withOpened(t *testing.T, fixture string) *Store {
	t.Helper()
	s, raw := fixtureStore(t, fixture, true)
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["games"] = map[string]any{"bnet-wow@forever": map[string]any{"name": "WoW Forever", "resOpened": map[string]any{"curseforge-wow": 1797057061}},
		"steam-730": map[string]any{"name": "Counter-Strike 2"}}
	b, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(s.Dir(), "state.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return s
}

// TestMigrateScopedTools (v0.71 P0.5): the global CurseForge pin becomes a
// WoW Forever pin, never CS2's; a second load changes nothing.
func TestMigrateScopedTools(t *testing.T) {
	for _, f := range []string{"state-v069-obie.json", "state-v070-obie.json"} {
		s := withOpened(t, f)
		st := s.LoadState()
		if want := map[string][]string{"bnet-wow@forever": {"curseforge-wow"}}; !reflect.DeepEqual(st.PinToolsByGame, want) {
			t.Errorf("%s: pins %v, want %v", f, st.PinToolsByGame, want)
		}
		if fs := st.FavToolsByGame["bnet-wow@forever"]; len(fs) != 1 || fs[0].ID != "curseforge-wow" || fs[0].URL == "" {
			t.Errorf("%s: stars %+v", f, st.FavToolsByGame)
		}
		if len(st.PinTools) != 0 || len(st.FavTools) != 0 || st.SchemaVersion != 4 {
			t.Errorf("%s: global lists left %v %v (schema %d)", f, st.PinTools, st.FavTools, st.SchemaVersion)
		}
		b1, _ := os.ReadFile(filepath.Join(s.Dir(), "state.json"))
		s.LoadState()
		b2, _ := os.ReadFile(filepath.Join(s.Dir(), "state.json"))
		if string(b1) != string(b2) {
			t.Errorf("%s: second load changed the state", f)
		}
	}
}

// Nothing is lost: a pin with no evidence of where it belongs stays in the
// old list (kept, not shown).
func TestMigrateScopedToolsKeepsUnplaced(t *testing.T) {
	st := &State{Games: map[string]*GameState{}, PinTools: []string{"curseforge-wow", "made-up"}, FavTools: []FavTool{{ID: "made-up", Name: "X"}}}
	rec := MigrationRecord{}
	migrateScopedTools(nil, st, fixtureNow, &rec)
	if !reflect.DeepEqual(st.PinTools, []string{"curseforge-wow", "made-up"}) || len(st.FavTools) != 1 || rec.Unplaced != 3 {
		t.Errorf("unplaced lost: %v %v %+v", st.PinTools, st.FavTools, rec)
	}
}
