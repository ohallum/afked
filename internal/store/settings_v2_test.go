package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestSettingsV2Migration (v0.71 P0.9): the founder's v0.70 settings.json
// (implied defaults, maxHeightPct 90, fullscreenNotice off) becomes schema
// 2 with every key written, a backup first, and a second load is a no-op.
func TestSettingsV2Migration(t *testing.T) {
	dir := t.TempDir()
	raw, _ := os.ReadFile(filepath.Join("testdata", "settings-v070-obie.json"))
	os.WriteFile(filepath.Join(dir, "settings.json"), raw, 0o644)
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.AppVersion, s.Now = "0.71.0", func() time.Time { return fixtureNow }
	st := s.LoadSettings()
	if st.SchemaVersion != 2 || st.Overlay.MaxHeightPct != 80 || !st.FullscreenNotice || st.OnClose != CloseTray || st.OnTimeToPlay != ClosePill ||
		st.AlertsPerHour != 4 || st.QuietHours.Enabled || st.QuietHours.From != "22:00" || !st.ShowSponsored {
		t.Fatalf("migrated %+v", st)
	}
	// Kept: the player's own choices.
	if st.Overlay.Width != 773 || !st.Overlay.Moved || st.Overlay.X != 1751 || st.BriefDepth != "full" || st.RefreshIntervalMin != 180 {
		t.Fatalf("player choices lost: %+v", st.Overlay)
	}
	b1, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	var m map[string]any
	json.Unmarshal(b1, &m)
	for _, k := range []string{"schemaVersion", "onClose", "onTimeToPlay", "quietHours", "alertsPerHour", "hotkey", "relaunch", "appearance"} {
		if _, ok := m[k]; !ok {
			t.Errorf("%s not written", k)
		}
	}
	if ov, _ := m["overlay"].(map[string]any); ov["startMini"] == nil || ov["exitMinimize"] == nil || ov["notifyMode"] == nil {
		t.Errorf("overlay keys not all written: %v", ov)
	}
	if bs, _ := filepath.Glob(filepath.Join(dir, "settings.json.bak-*")); len(bs) != 1 {
		t.Errorf("backups %v", bs)
	}
	s.LoadSettings()
	b2, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	if !bytes.Equal(b1, b2) {
		t.Error("second load rewrote settings")
	}
	// "Close AFKed" on Time to Play (v0.70) → the tray.
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"overlay":{"playCloses":true},"layoutRev":2}`), 0o644)
	if st := s.LoadSettings(); st.OnTimeToPlay != CloseTray {
		t.Errorf("playCloses → %q", st.OnTimeToPlay)
	}
}
