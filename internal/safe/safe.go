// Package safe keeps one failure from ending AFKed (v0.91 audit class 7,
// 2026-12-15: B64/B76 silent exits). Every background goroutine starts
// through Go, and every window procedure defers Recover. A panic is written
// to crash.log and afked.log with its stack and the last action, then
// AFKed carries on.
package safe

import (
	"fmt"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

var (
	mu     sync.Mutex
	report func(string)
	last   atomic.Value // string: the last thing AFKed started doing
	count  atomic.Int64
)

// SetReporter sets where recovered panics are written (crash.log + log).
func SetReporter(f func(string)) { mu.Lock(); report = f; mu.Unlock() }

// Did records the last action, so a crash report says what was happening.
func Did(action string) { last.Store(time.Now().Format("15:04:05") + " " + action) }

// Last returns the last recorded action.
func Last() string { s, _ := last.Load().(string); return s }

// Recovered returns how many panics were recovered this run.
func Recovered() int64 { return count.Load() }

// Go runs f on a new goroutine; a panic is recovered and reported.
func Go(name string, f func()) {
	go func() {
		defer Recover(name)
		f()
	}()
}

// Recover must be deferred directly: defer safe.Recover("where").
func Recover(where string) {
	if r := recover(); r != nil {
		Report(where, r)
	}
}

// Report writes a recovered panic.
func Report(where string, r any) {
	count.Add(1)
	msg := fmt.Sprintf("recovered panic in %s: %v (last action: %s)\n%s", where, r, Last(), debug.Stack())
	mu.Lock()
	f := report
	mu.Unlock()
	if f != nil {
		f(msg)
	}
}
