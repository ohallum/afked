package sources

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestDataFileAsksForNewer (founder, 2026-12-13: a new item file waited a
// day on the player's PC): an hour on, the file is checked with
// If-Modified-Since; 304 keeps it, 200 replaces it.
func TestDataFileAsksForNewer(t *testing.T) {
	body, sawSince := "v1", ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawSince = r.Header.Get("If-Modified-Since")
		if sawSince != "" && body == "v1" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Write([]byte(body))
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "f.json")
	os.WriteFile(path, []byte("v1"), 0o644)
	old := time.Now().Add(-2 * time.Hour)
	os.Chtimes(path, old, old)
	d := &DataFile{URL: srv.URL, Path: path, TTL: time.Hour, Client: srv.Client()}
	wait := func() {
		for i := 0; i < 200; i++ {
			d.mu.Lock()
			r := d.refreshing
			d.mu.Unlock()
			if !r {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	if string(d.Bytes()) != "v1" {
		t.Fatal("cached copy first")
	}
	wait()
	if sawSince == "" {
		t.Fatal("no If-Modified-Since")
	}
	if st, _ := os.Stat(path); time.Since(st.ModTime()) > time.Minute {
		t.Fatal("304 should mark the copy checked")
	}
	// A newer file is published: the next check takes it.
	body = "v2"
	d.mu.Lock()
	d.fetched = time.Now().Add(-2 * time.Hour)
	d.mu.Unlock()
	d.Bytes()
	wait()
	if string(d.Bytes()) != "v2" {
		t.Fatalf("got %q, want the newer file", d.Bytes())
	}
}
