package main

import (
	"errors"
	"testing"
	"time"
)

// TestRetryThrottled (founder, 2026-12-13: weapons missing from BiS sets):
// a throttled or failing call is tried again; a 404 is final.
func TestRetryThrottled(t *testing.T) {
	codes := []int{429, 503, 200}
	n := 0
	b, err := withRetry(func() (int, []byte, error) { c := codes[n]; n++; return c, []byte("ok"), nil }, func(time.Duration) {})
	if err != nil || string(b) != "ok" || n != 3 {
		t.Fatalf("throttled call not retried: %v after %d tries", err, n)
	}
	n = 0
	if _, err := withRetry(func() (int, []byte, error) { n++; return 404, nil, nil }, func(time.Duration) {}); err == nil || n != 1 {
		t.Fatalf("404 retried or accepted: %v after %d tries", err, n)
	}
	n = 0
	if _, err := withRetry(func() (int, []byte, error) { n++; return 0, nil, errors.New("reset") }, func(time.Duration) {}); err == nil || n != 4 {
		t.Fatalf("network errors: %v after %d tries", err, n)
	}
}
