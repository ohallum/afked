package sources

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// QA, 2026-12-18: a release candidate's Watch data comes from a local
// file in the test kit, never from afked.ai, and never touches the cache.
// Deleting the file goes back to the normal file.
func TestDataFileOverride(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "top-videos.json")
	over := filepath.Join(dir, "top-videos.test.json")
	os.WriteFile(cache, []byte(`{"cached":1}`), 0o644)
	os.WriteFile(over, []byte(`{"kit":1}`), 0o644)
	var logged []string
	d := &DataFile{ID: "top-videos", URL: "http://127.0.0.1:1/never", Path: cache, TTL: time.Hour, Override: over,
		Logf: func(f string, a ...any) { logged = append(logged, f) }}
	if got := string(d.Bytes()); got != `{"kit":1}` {
		t.Fatalf("override not used: %s", got)
	}
	if b, _ := os.ReadFile(cache); string(b) != `{"cached":1}` {
		t.Errorf("cache changed: %s", b)
	}
	if len(logged) != 1 || !strings.Contains(logged[0], "local file") {
		t.Errorf("override not logged once: %v", logged)
	}
	d.Bytes()
	if len(logged) != 1 {
		t.Errorf("logged again: %v", logged)
	}
	os.Remove(over)
	if got := string(d.Bytes()); got != `{"cached":1}` {
		t.Errorf("after the kit file is removed: %s", got)
	}
}
