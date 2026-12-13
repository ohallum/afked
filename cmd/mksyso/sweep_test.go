package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestNoCompiledProgramsTracked (cleaning sweep, founder 2026-12-11): no
// compiled program is committed, whatever its name. A Linux build of
// afked-capture (no file extension) sat in the public repo from v0.45.0 to
// v0.78.1 because the sweep only looked at extensions; this checks what
// each tracked file actually is (Windows, Linux and macOS programs).
func TestNoCompiledProgramsTracked(t *testing.T) {
	root, _ := filepath.Abs("../..")
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Skip("not a git checkout")
	}
	magics := [][]byte{{0x7F, 'E', 'L', 'F'}, {'M', 'Z'}, {0xCF, 0xFA, 0xED, 0xFE}, {0xFE, 0xED, 0xFA, 0xCF}, {0xCE, 0xFA, 0xED, 0xFE}, {0xCA, 0xFE, 0xBA, 0xBE}}
	for _, f := range bytes.Split(out, []byte{0}) {
		if len(f) == 0 {
			continue
		}
		h, err := os.Open(filepath.Join(root, string(f)))
		if err != nil {
			continue
		}
		head := make([]byte, 4)
		n, _ := h.Read(head)
		h.Close()
		for _, m := range magics {
			if n >= len(m) && bytes.Equal(head[:len(m)], m) {
				t.Errorf("%s is a compiled program; it must not be committed", f)
			}
		}
	}
}
