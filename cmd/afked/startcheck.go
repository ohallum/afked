package main

import "strings"

// startupStatus explains whether AFKed will start with Windows (founder
// debug 2026-12-09: AFKed hadn't started since the previous afternoon).
// registered: the Run-key command; approval: Windows' StartupApproved bytes
// (Task Manager › Startup apps), nil if never toggled; exe: this program.
// ok=false means AFKed won't be running at the next sign-in.
func startupStatus(want bool, registered string, approval []byte, exe string) (ok bool, why string) {
	switch {
	case !want:
		return true, "off in AFKed settings"
	case registered == "":
		return false, "startup entry missing"
	case !strings.Contains(strings.ToLower(registered), strings.ToLower(exe)):
		return false, "startup entry points to another copy: " + registered
	case len(approval) > 0 && approval[0]&1 == 1:
		return false, "turned off in Windows (Task Manager › Startup apps)"
	}
	return true, "on"
}
