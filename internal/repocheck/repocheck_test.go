// Package repocheck holds repo-wide checks that run with the tests.
package repocheck

import (
	"os/exec"
	"strings"
	"testing"
)

// Every tracked file can be checked out on Windows (2026-12-12: a ":" in a
// data file name failed CI's Windows checkout and blocked a release).
func TestTrackedFileNamesWindowsSafe(t *testing.T) {
	out, err := exec.Command("git", "-C", "../..", "ls-files").Output()
	if err != nil {
		t.Skip("not a git checkout")
	}
	reserved := map[string]bool{"con": true, "prn": true, "aux": true, "nul": true}
	for _, p := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		for _, part := range strings.Split(p, "/") {
			if strings.ContainsAny(part, `<>:"\|?*`) || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
				t.Errorf("not valid on Windows: %s", p)
			}
			base := strings.ToLower(strings.SplitN(part, ".", 2)[0])
			if reserved[base] || (len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) && base[3] >= '1' && base[3] <= '9') {
				t.Errorf("reserved name on Windows: %s", p)
			}
		}
	}
}
