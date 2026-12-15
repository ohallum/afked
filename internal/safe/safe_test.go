package safe

import (
	"strings"
	"sync"
	"testing"
)

// TestPanicIsRecovered: a goroutine's panic is reported with the last
// action and AFKed keeps running (B64/B76, 2026-12-15).
func TestPanicIsRecovered(t *testing.T) {
	var wg sync.WaitGroup
	var got string
	SetReporter(func(s string) { got = s; wg.Done() })
	Did("feed Fortnite (Epic)")
	wg.Add(1)
	Go("feed fetch", func() { var m map[string]int; m["x"] = 1 })
	wg.Wait()
	if !strings.Contains(got, "feed fetch") || !strings.Contains(got, "feed Fortnite (Epic)") || !strings.Contains(got, "assignment to entry in nil map") {
		t.Errorf("report: %s", got)
	}
	if Recovered() != 1 {
		t.Errorf("count %d", Recovered())
	}
}
