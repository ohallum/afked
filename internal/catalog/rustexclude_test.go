package catalog

import "testing"

// QA v0.94.4: Rust's Watch listed "Laravel Rust for PHP Developers" (the
// programming language). The game's profile keeps Rust the game only.
func TestRustIsTheGameNotTheLanguage(t *testing.T) {
	cat, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p := cat.ProfileForKey("steam-252490")
	for _, off := range []string{"Laravel Rust for PHP Developers", "Rust Async Explained in 10 Minutes", "Why Rust's borrow checker hates you", "Rust vs C++ for game engines"} {
		if !p.Excludes(off) {
			t.Errorf("kept %q", off)
		}
	}
	for _, on := range []string{"The BEST Rust Base Design for Solos", "Rust Force Wipe December 2026 Update", "How to Raid in Rust (Beginner Guide)"} {
		if p.Excludes(on) {
			t.Errorf("dropped %q", on)
		}
	}
}
