package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
	"afked/internal/personality"
)

// Organic sharing handoff (founder, 2026-12-11): acceptance criteria at
// the layout level.
func TestShareAFKed(t *testing.T) {
	if ShareURL != "https://afked.ai/download/" {
		t.Fatal("copies exactly https://afked.ai/download/ (no tracking, no referral code)")
	}
	// Success state: ~180 ms in, held, back to the button at two seconds
	// (Personality Engine V2 default).
	if ShareT(0) != 0 || ShareT(90) <= 0 || ShareT(90) >= 1 || ShareT(180) != 1 || ShareT(1999) != 1 || ShareT(2000+ShareFadeMs) != 0 || ShareT(2090) <= 0 {
		t.Fatal("timing: 180 ms in, hold to 2 s, 180 ms back")
	}
	b := briefing.Demo(catchNow)
	m := ApproxMeasurer{}
	find := func(L Layout, a Action) []Hit {
		var out []Hit
		for _, h := range L.Hits {
			if h.Action == a {
				out = append(out, h)
			}
		}
		return out
	}
	// Placement A: the side menu, directly above Settings.
	st := UIState{Expanded: map[int]bool{}, DrawerT: 1}
	L := Build(b, st, m, 760, 1600, catchNow)
	var settings Hit
	for _, h := range L.Hits {
		if h.Action == ActNav && h.Index == NavSettings {
			settings = h
		}
	}
	var side Hit
	for _, h := range find(L, ActShareAFKed) {
		if !h.InContent {
			side = h
		}
	}
	if side.W == 0 || side.Y > settings.Y || settings.Y-(side.Y+side.H) > 20 || side.Tip != ShareTip {
		t.Fatalf("side menu share must sit directly above Settings: share %+v settings %+v", side, settings)
	}
	if !strings.Contains(allText(L), ShareHeadline) || !strings.Contains(allText(L), ShareSidebarLabel) {
		t.Fatal("side menu copy")
	}
	// Placement B: the end of the briefing.
	L = Build(b, UIState{Expanded: map[int]bool{}}, m, 760, 1600, catchNow)
	end := find(L, ActShareAFKed)
	if len(end) != 1 || !end[0].InContent || end[0].Y < L.ContentH-160 {
		t.Fatalf("end-of-briefing share at the end of the content: %+v (content %v)", end, L.ContentH)
	}
	txt := allText(L)
	// No game copy chosen: the universal pair, its AFKed button, the helper.
	f := personality.Footers().UniversalFooter()
	for _, s := range []string{f.Share.Headline, f.Share.Subtitle, f.Button, f.Helper} {
		if !strings.Contains(txt, s) {
			t.Fatalf("missing %q", s)
		}
	}
	// After a successful check: "All caught up" when nothing is unread,
	// "That's everything new" at the end of new stories (2026-12-13).
	if n, _ := unreadSummary(b); b.State == briefing.StateFresh && ((n == 0 && !strings.Contains(txt, "All caught up")) || (n > 0 && (strings.Contains(txt, "All caught up") || !(strings.Contains(txt, "That's everything new") || strings.Contains(txt, "You're caught up on what matters"))))) {
		t.Fatal("the end line contradicts the unread count")
	}
	// Success state: same size and place, the game's confirmation.
	done := Build(b, UIState{Expanded: map[int]bool{}, ShareT: 1}, m, 760, 1600, catchNow)
	d := find(done, ActShareAFKed)
	if len(d) != 1 || d[0].X != end[0].X || d[0].Y != end[0].Y || d[0].W != end[0].W || done.ContentH != L.ContentH || !strings.Contains(allText(done), f.Confirm) {
		t.Fatal("copied state: same button size and place, the confirmation")
	}
	// Never claim "caught up" without a successful check.
	cached := b
	cached.State = briefing.StateCached
	if strings.Contains(allText(Build(cached, UIState{Expanded: map[int]bool{}}, m, 760, 1600, catchNow)), "All caught up") {
		t.Fatal("no 'all caught up' without a successful check")
	}
}

// Personality Engine V2 (founder handoff, 2026-12-12): game-aware footer
// and sharing copy, acceptance tests at the layout level.
func TestFooterPersonality(t *testing.T) {
	lib := personality.Footers()
	seeds := map[string][2]string{ // catalog ID -> community label, button
		"bnet-wow": {"guild", "Buff your guild with AFKed"}, "steam-1938090": {"squad", "Equip your squad with AFKed"},
		"steam-730": {"stack", "Upgrade your stack with AFKed"}, "epic-fortnite": {"squad", "Drop AFKed for your squad"},
		"riot-lol": {"duo", "Buff your duo with AFKed"}, "riot-valorant": {"team", "Clutch up with AFKed"},
		"mojang-minecraft": {"friends", "Gift your friends AFKed"}, "steam-271590": {"crew", "Hook up your crew with AFKed"},
		"steam-252490": {"clan", "Gear up your clan with AFKed"}, "steam-1172470": {"squad", "Revive your squad with AFKed"},
		"bnet-overwatch2": {"team", "Buff your team with AFKed"}, "steam-252950": {"duo", "Boost your duo with AFKed"},
		"steam-3932890": {"squad", "Kit out your squad with AFKed"}, "steam-1245620": {"Tarnished", "Bless a Tarnished with AFKed"},
		"steam-553850": {"squad", "Spread democracy with AFKed"}, "steam-359550": {"squad", "Brief your squad with AFKed"},
		"steam-570": {"party", "Buff your party with AFKed"}, "steam-1240440": {"fireteam", "Reinforce your fireteam with AFKed"},
		"bnet-diablo4": {"party", "Gift your party AFKed"}, "jagex-osrs": {"clan", "Save your clan XP with AFKed"},
	}
	for id, want := range seeds {
		set, level := lib.Resolve(id, nil)
		if level != "game" || set.Label != want[0] || set.Button != want[1] {
			t.Fatalf("%s: %s %q %q", id, level, set.Label, set.Button)
		}
	}
	// Exact IDs, not substrings: another title with "Halo" in a tag or
	// name doesn't match; franchise titles are listed by ID.
	if s, _ := lib.Resolve("steam-2933620", nil); s.ID != "cod" {
		t.Fatal("Black Ops 6 is Call of Duty")
	}
	if _, l := lib.Resolve("steam-999", []string{"moba"}); l != "genre" {
		t.Fatal("unknown title with a genre: genre copy")
	}
	if s, l := lib.Resolve("steam-999", nil); l != "universal" || len(s.Share) < 6 {
		t.Fatal("unknown title: universal fallback")
	}
	// Every button names AFKed; every pair is complete.
	all := append(append([]personality.FooterSet{}, lib.Games...), lib.Genres...)
	all = append(all, lib.Universal)
	for _, s := range all {
		if !strings.Contains(s.Button, "AFKed") || len(s.Confirms) == 0 || s.Label == "" {
			t.Fatalf("%s: button/confirm/label", s.ID)
		}
		for _, p := range append(append([]personality.Pair{}, s.Share...), s.Brief...) {
			if p.ID == "" || p.Headline == "" || p.Subtitle == "" || (p.Button != "" && !strings.Contains(p.Button, "AFKed")) {
				t.Fatalf("%s: incomplete pair %+v", s.ID, p)
			}
		}
	}
	// Rotation avoids recent pairs; an exhausted pool resets.
	var recent []string
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		c := lib.PickFooter("bnet-wow", nil, recent, nil)
		if seen[c.Share.ID] || seen[c.Brief.ID] {
			t.Fatal("repeat before the pool ran out")
		}
		seen[c.Share.ID], seen[c.Brief.ID] = true, true
		recent = personality.Remember(recent, c.IDs, 40)
	}
	if c := lib.PickFooter("bnet-wow", nil, recent, nil); c.Share.ID == "" || c.Brief.ID == "" {
		t.Fatal("exhausted pool must reset, never blank")
	}
	// The layout shows the chosen copy, stable across re-renders.
	b := briefing.Demo(catchNow)
	b.Footer = lib.PickFooter("bnet-wow", nil, nil, nil)
	m := ApproxMeasurer{}
	st := UIState{Expanded: map[int]bool{}, ShareXPEligible: true}
	L1, L2 := Build(b, st, m, 760, 1600, catchNow), Build(b, st, m, 760, 1600, catchNow)
	txt := allText(L1)
	for _, s := range []string{b.Footer.Brief.Headline, b.Footer.Share.Headline, "Buff your guild with AFKed", ShareXPBadge, b.Footer.Helper} {
		if !strings.Contains(txt, s) {
			t.Fatalf("missing %q", s)
		}
	}
	if txt != allText(L2) {
		t.Fatal("copy must be stable across re-renders")
	}
	// +50 XP shows only while eligible; after a copy, the confirmation
	// carries "+50 XP" only when newly awarded.
	if strings.Contains(allText(Build(b, UIState{Expanded: map[int]bool{}}, m, 760, 1600, catchNow)), ShareXPBadge) {
		t.Fatal("+50 XP only while eligible")
	}
	cp := allText(Build(b, UIState{Expanded: map[int]bool{}, ShareT: 1, ShareConfirm: b.Footer.Confirm, ShareXPNew: true}, m, 760, 1600, catchNow))
	if !strings.Contains(cp, b.Footer.Confirm+" +50 XP") {
		t.Fatal("confirmation + newly awarded XP")
	}
	cp = allText(Build(b, UIState{Expanded: map[int]bool{}, ShareT: 1, ShareConfirm: b.Footer.Confirm}, m, 760, 1600, catchNow))
	if strings.Contains(cp, "+50 XP") {
		t.Fatal("no +50 XP on a repeat copy")
	}
	// Failure: recoverable message instead of the helper.
	f := allText(Build(b, UIState{Expanded: map[int]bool{}, ShareFail: true}, m, 760, 1600, catchNow))
	if !strings.Contains(f, "Could not copy link. Try again.") || strings.Contains(f, b.Footer.Confirm) {
		t.Fatal("failure state")
	}
}

// TestCatchUpEndsWithWhatsNew (founder, 2026-12-14: "at bottom of catch up
// rather than saying thats everything new it needs to say you're all
// caught up, take a look at whats new tab"): with unread stories left, the
// end says so and opens What's New.
func TestCatchUpEndsWithWhatsNew(t *testing.T) {
	b := briefing.Demo(catchNow)
	b.State = briefing.StateFresh
	if n, _ := unreadSummary(b); n == 0 {
		t.Skip("demo has no unread stories")
	}
	// D29 (2026-12-15): a game without a What's New tab has that content
	// on Discover above; the unread rest is in its other tabs.
	ops, _, hits := caughtUpEnd(ApproxMeasurer{}, b, personality.FooterCopy{}, 400, 0, true)
	txt := ""
	for _, o := range ops {
		txt += o.Text + "|"
	}
	if !strings.Contains(txt, "You're caught up on what matters") || strings.Contains(txt, "What's New") || strings.Contains(txt, "That's everything new") {
		t.Fatalf("end: %s", txt)
	}
	if len(hits) != 0 {
		t.Fatalf("no link to a missing What's New tab: %+v", hits)
	}
}
