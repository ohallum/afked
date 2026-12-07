package briefing

import (
	"strings"
	"testing"

	"afked/internal/sources"
	"afked/internal/store"
)

// Continuous iteration (Discord): CI-verified top servers (Official only when
// Discord marks the server verified/partnered), invites shared
// by official posts (attributed), never invites from unofficial posts, and
// a search link when there is nothing verified.
func TestCommunityLinks(t *testing.T) {
	items := []sources.Item{
		{ID: "o", Title: "Patch notes", Official: true, Source: "Steam News", Publisher: "Facepunch", Published: now, URL: "https://x/o",
			Discord: []string{"https://discord.gg/playrust"}},
		{ID: "p", Title: "Join my clan", Role: "press", Source: "Some Blog", Published: now, URL: "https://x/p",
			Discord: []string{"https://discord.gg/randomclan"}},
	}
	b := Build(Input{GameKey: "rust", GameName: "Rust", Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now,
		Communities: []Link{{Group: "Discord", Label: CommunityLabel("Rust", 250_000, true), URL: "https://discord.gg/playrust"}}})
	var got []string
	for _, l := range b.Communities {
		got = append(got, l.Label+" "+l.URL)
	}
	all := strings.Join(got, " | ")
	if len(b.Communities) != 1 || !strings.Contains(all, "250K members · Official") || strings.Contains(all, "randomclan") {
		t.Fatalf("verified official only, deduped, unofficial ignored: %s", all)
	}
	b2 := Build(Input{GameKey: "rust", GameName: "Rust", Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if len(b2.Communities) != 1 || !strings.Contains(b2.Communities[0].Label, "shared by Facepunch") {
		t.Fatalf("invite published by the official source, attributed: %+v", b2.Communities)
	}
	b3 := Build(Input{GameKey: "x", GameName: "Skyrim", Settings: store.DefaultSettings(), Now: now, CachedAt: now})
	if len(b3.Communities) != 1 || !strings.HasPrefix(b3.Communities[0].Label, "Find Skyrim Discord") {
		t.Fatalf("no verified server: a search link, never a guessed one: %+v", b3.Communities)
	}
	if d := sources.DiscordInvites(`<a href="https://discord.com/invite/AbC-12">join</a> and discord.gg/xyz99`); len(d) != 2 || d[0] != "https://discord.gg/AbC-12" {
		t.Fatalf("invite extraction: %v", d)
	}
}
