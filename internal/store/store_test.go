package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"afked/internal/sources"
)

func TestSettingsDefaultsAndNormalise(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := s.LoadSettings()
	if !st.Autostart || st.Overlay.Corner != "top-right" || st.Overlay.Width != 760 || !st.Categories[sources.CatPatch] {
		t.Fatalf("defaults = %+v", st)
	}
	st.Overlay.Width = 5000
	st.Overlay.Corner = "middle"
	st.Categories = map[sources.Category]bool{sources.CatSale: false}
	if err := s.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	got := s.LoadSettings()
	if got.Overlay.Width != 760 || got.Overlay.Corner != "top-right" {
		t.Fatalf("invalid values must fall back: %+v", got.Overlay)
	}
	if got.Categories[sources.CatSale] || !got.Categories[sources.CatEvent] {
		t.Fatalf("categories = %v", got.Categories)
	}
}

func TestCorruptFilesFallBack(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{not json"), 0o644)
	os.WriteFile(filepath.Join(dir, "state.json"), []byte("garbage"), 0o644)
	if st := s.LoadSettings(); st.Overlay.Width != 760 {
		t.Fatal("corrupt settings should give defaults")
	}
	if st := s.LoadState(); st.Games == nil {
		t.Fatal("corrupt state should give empty state")
	}
	if _, err := os.Stat(filepath.Join(dir, "settings.json.bad")); err != nil {
		t.Fatal("corrupt file should be preserved for diagnosis")
	}
}

func TestStateRoundTripAndPrune(t *testing.T) {
	s, _ := Open(t.TempDir())
	now := time.Unix(1_765_000_000, 0)
	st := s.LoadState()
	st.Games["steam-730"] = &GameState{Name: "CS2", Launches: 3, Shown: map[string]int64{
		"fresh": now.Unix(), "ancient": now.AddDate(-1, 0, 0).Unix(),
	}}
	st.Clicks[sources.CatPatch] = 2
	if err := s.SaveState(st, now); err != nil {
		t.Fatal(err)
	}
	got := s.LoadState()
	g := got.Games["steam-730"]
	if g == nil || g.Launches != 3 || got.Clicks[sources.CatPatch] != 2 {
		t.Fatalf("round trip = %+v", got)
	}
	if _, ok := g.Shown["ancient"]; ok {
		t.Fatal("old shown records should be pruned")
	}
	if _, ok := g.Shown["fresh"]; !ok {
		t.Fatal("recent shown records kept")
	}
}

func TestNewsCache(t *testing.T) {
	s, _ := Open(t.TempDir())
	if s.LoadNews("steam-730") != nil {
		t.Fatal("empty cache")
	}
	c := CachedNews{FetchedAt: time.Unix(100, 0), Items: []sources.Item{{ID: "a", Title: "T"}}}
	if err := s.SaveNews("epic-Some Game/../x", c); err != nil {
		t.Fatal(err)
	}
	got := s.LoadNews("epic-Some Game/../x")
	if got == nil || len(got.Items) != 1 {
		t.Fatalf("cache = %+v", got)
	}
}

func TestMigratesOldDefaultWidth(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"overlay":{"width":400,"maxHeightPct":80,"corner":"top-right","margin":16}}`), 0o644)
	s, _ := Open(dir)
	if got := s.LoadSettings(); got.Overlay.Width != 760 || got.Overlay.MaxHeightPct != 90 {
		t.Fatalf("old default should migrate to wide: %+v", got.Overlay)
	}
	s.SaveSettings(Settings{Overlay: OverlaySettings{Width: 400, MaxHeightPct: 80}, LayoutRev: 2})
	if got := s.LoadSettings(); got.Overlay.Width != 400 {
		t.Fatal("a width chosen after migration is kept")
	}
}

// TestPillDragKeepsSpot: dragging the minimized icon keeps it where it was
// dropped, even when a corner had been chosen for it.
func TestPillDragKeepsSpot(t *testing.T) {
	o := OverlaySettings{MiniCorner: "bottom-right"}
	o.MovedTo(40, 300, true)
	if !o.Moved || o.X != 40 || o.Y != 300 || o.MiniCorner != "" {
		t.Fatalf("pill drag should move it and drop the corner: %+v", o)
	}
	o.MiniCorner = "top-left"
	o.MovedTo(10, 10, false)
	if o.MiniCorner != "top-left" {
		t.Fatal("moving the full overlay keeps the icon's corner")
	}
}
