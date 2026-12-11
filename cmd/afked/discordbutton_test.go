package main

import (
	"os"
	"strings"
	"testing"
)

// Founder (2026-12-11): "if I have been doing other things outside the
// game… the discord button doesn't work". Windows can refuse to bring
// Discord forward (focus-stealing protection); the button then checks and
// falls back to Discord's own link, which Discord answers by showing itself.
func TestDiscordButtonFallsBackToItsLink(t *testing.T) {
	src, err := os.ReadFile("main_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(src), "\r\n", "\n") // Windows checkouts use CRLF
	i := strings.Index(s, "showDiscord = func() {")
	j := strings.Index(s[i:], "\n\t}\n")
	if i < 0 || j < 0 {
		t.Fatal("showDiscord not found")
	}
	block := s[i : i+j]
	raise := strings.Index(block, "RaiseWindow(h)")
	check := strings.Index(block, "ForegroundWindow() == h")
	link := strings.Index(block, `OpenURL("discord://`)
	if raise < 0 || check < raise || link < check {
		t.Fatalf("raise, then check it worked, then fall back to discord://:\n%s", block)
	}
}
