package main

import (
	"fmt"
	"time"
)

// withRetry: one API call, retried with a backoff when throttled (429),
// failing (5xx) or unreachable (founder, 2026-12-13: weapons missing from
// BiS sets; 21 of 266 items failed in one run). A 404 or other 4xx is an
// answer, not a failure, and isn't retried.
func withRetry(do func() (int, []byte, error), sleep func(time.Duration)) ([]byte, error) {
	for try := 0; ; try++ {
		code, body, err := do()
		if err == nil && code == 200 {
			return body, nil
		}
		final := try >= 3 || (err == nil && code != 429 && code < 500)
		if final {
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("HTTP %d", code)
		}
		sleep(time.Duration(1<<try) * time.Second)
	}
}
