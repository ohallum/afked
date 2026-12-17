package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"afked/internal/detect"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.6-RC: replays of the cache file didn't reproduce the screen,
// and Call of Duty's title choice changed between passes with no record.
// After a check, AFKed records which tabs had something (a tab stays 7
// days after), logs the tab line when it changes, saves what the
// briefing was built from (shown/<game>.json), and logs title-choice
// changes.
func TestTabsAndTitleChoicesAreRecorded(t *testing.T) {
	f := &fakeFetcher{items: []sources.Item{it("p", sources.CatPatch, 3), it("n", sources.CatNews, 10)}}
	a, ui, p, _ := newApp(t, f)
	var mu sync.Mutex
	var lines []string
	a.Log = func(fm string, x ...any) { mu.Lock(); lines = append(lines, fmt.Sprintf(fm, x...)); mu.Unlock() }
	cod := detect.Game{Key: "steam-1938090", Name: "Call of Duty", Source: "catalog", SteamAppID: 1938090}
	p.queue = [][]detect.Event{{{Type: detect.GameStarted, Game: cod}}}
	a.Tick(context.Background())
	waitUpdate(t, a, ui)
	a.SetIntelPrefs(cod.Key, store.IntelPrefs{Pins: []string{"*"}})
	a.Wait()
	mu.Lock()
	all := strings.Join(lines, "\n")
	mu.Unlock()
	for _, want := range []string{"tabs Call of Duty: filled [", "title choice for steam-1938090: [] -> [*]"} {
		if !strings.Contains(all, want) {
			t.Errorf("log lacks %q:\n%s", want, all)
		}
	}
	a.mu.Lock()
	n := len(a.state.Games[cod.Key].TabsSeen)
	a.mu.Unlock()
	if n == 0 {
		t.Error("no tab recorded as having something")
	}
	if _, err := os.Stat(filepath.Join(a.Store.Dir(), "shown", "steam-1938090.json")); err != nil {
		t.Errorf("no shown snapshot: %v", err)
	}
}
