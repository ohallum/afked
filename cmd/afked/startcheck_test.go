package main

import "testing"

// TestStartupStatus: founder debug 2026-12-09 (AFKed not running the next
// morning). Windows' own Startup-apps switch (StartupApproved, odd first
// byte = disabled) must be reported, as must a missing or stale entry.
func TestStartupStatus(t *testing.T) {
	exe := `C:\Users\p\AppData\Local\Programs\AFKed\AFKed.exe`
	cmd := `"` + exe + `" --background`
	for _, c := range []struct {
		want     bool
		reg      string
		approval []byte
		ok       bool
	}{
		{true, cmd, nil, true},
		{true, cmd, []byte{2, 0, 0}, true},
		{true, cmd, []byte{3, 0, 0}, false},
		{true, "", nil, false},
		{true, `"C:\old\AFKed.exe" --background`, nil, false},
		{false, "", nil, true},
	} {
		if ok, why := startupStatus(c.want, c.reg, c.approval, exe); ok != c.ok {
			t.Errorf("%+v: ok=%v (%s)", c, ok, why)
		}
	}
}
