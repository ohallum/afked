package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

var now = time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

func TestWrap(t *testing.T) {
	m := ApproxMeasurer{}
	f := Font{Size: 12}
	lines := Wrap(m, strings.Repeat("alpha beta gamma ", 20), f, 120, 3)
	if len(lines) != 3 || !strings.HasSuffix(lines[2], "…") {
		t.Fatalf("lines = %q", lines)
	}
	for _, l := range lines {
		if m.Width(l, f) > 120.01 {
			t.Fatalf("line too wide: %q", l)
		}
	}
	if got := Wrap(m, "short", f, 120, 2); len(got) != 1 || got[0] != "short" {
		t.Fatalf("short = %q", got)
	}
	long := Wrap(m, strings.Repeat("x", 200), f, 60, 4)
	if len(long) != 4 {
		t.Fatalf("hard-break = %q", long)
	}
	if got := Wrap(m, "", f, 100, 2); len(got) != 0 {
		t.Fatalf("empty = %q", got)
	}
}

// Founder, 2026-12-07: the Overview opens on every launch, with the game's
// tabs in a bar under the banner that stays put while the content scrolls.
func TestBuildFitsAndScrolls(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	L := Build(b, UIState{}, m, 760, 600, now)
	if L.H != 600 || L.MaxScroll <= 0 || L.BarH <= 0 {
		t.Fatalf("long briefing must cap at max height and scroll: H=%v maxScroll=%v", L.H, L.MaxScroll)
	}
	if L.ViewY+L.ViewH > L.H {
		t.Fatal("viewport overflows panel")
	}
	// Compact Time to Play (§28: 36–40 px high, ~120–140 wide), always visible.
	h, ok := L.HitTest(L.W-40, L.H-30, 0)
	if !ok || h.Action != ActDismiss || h.H < 36 || h.H > 40 || h.W > 140 {
		t.Fatalf("compact dismiss button = %+v %v", h, ok)
	}
	if h, ok := L.HitTest(L.W-25, 18, 0); !ok || h.Action != ActClose {
		t.Fatalf("close hit = %+v %v", h, ok)
	}
	// Tab bar: in the fixed header, Overview selected, still there when scrolled.
	tabs := 0
	for _, h := range L.Hits {
		if h.Action == ActTab && !h.InContent && h.Y < L.ViewY {
			tabs++
		}
	}
	if tabs < 3 || !hasHit(L, ActWatch) { // Watch and Toolkit are fixed buttons, not tabs (founder, 2026-12-16)
		t.Fatalf("persistent tab bar under the banner: %d tabs", tabs)
	}
	// Content is clickable and scrolled content maps correctly.
	first, later := false, false
	for dy := 5.0; dy < L.ViewH; dy += 5 {
		for x := 40.0; x < L.W-40; x += 40 {
			if h, ok := L.HitTest(x, L.ViewY+dy, 0); ok && h.InContent {
				first = true
			}
			if h, ok := L.HitTest(x, L.ViewY+dy, L.MaxScroll); ok && h.InContent {
				later = true
			}
		}
	}
	if !first || !later {
		t.Fatal("content should be clickable at the top and when scrolled")
	}
	if h, ok := L.HitTest(100, L.ViewY-5, 200); ok && h.InContent {
		t.Fatalf("content leaked above viewport: %+v", h)
	}
}

func TestExpandGrowsCard(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.Stories[0].Summary = strings.Repeat("Lots of detail about this change. ", 12)
	tab := secIndex(string(b.Stories[0].Section)) + 1
	for si, g := range GroupStories(b) {
		for _, k := range g {
			if k == 0 {
				tab = si + 1
			}
		}
	}
	for _, sid := range moreSections {
		if tab == secIndex(sid)+1 {
			tab = TabMore // e.g. Game Health lives under More
		}
	}
	a := Build(b, UIState{Tab: tab}, m, 760, 5000, now)
	e := Build(b, UIState{Tab: tab, Expanded: map[int]bool{0: true}}, m, 760, 5000, now)
	// Cards already show the excerpt in full (In-App Content Mandate);
	// expanding may add the highlights but never shrinks the card.
	if e.ContentH < a.ContentH {
		t.Fatalf("expanded %v < collapsed %v", e.ContentH, a.ContentH)
	}
}

func TestCaughtUpIsCompact(t *testing.T) {
	m := ApproxMeasurer{}
	L := Build(briefing.DemoCaughtUp(now), UIState{}, m, 760, 900, now)
	// Compact: no scrolling. (The end-of-briefing share block, founder
	// handoff 2026-12-11, adds its ~120 px.)
	if L.H > 660 || L.MaxScroll != 0 {
		t.Fatalf("caught-up should be compact: H=%v", L.H)
	}
	svg := L.SVG(0)
	// v0.71 P0.3: said once in the body; the footer says when it updated.
	if !strings.Contains(svg, "All caught up. Time to play.") || !strings.Contains(svg, ">Time to Play<") || !strings.Contains(svg, WordmarkAfk[:30]) || !strings.Contains(svg, ">Updated ") {
		t.Fatal("caught-up copy missing from render")
	}
}

func TestWidthBoundsRender(t *testing.T) {
	m := ApproxMeasurer{}
	for _, w := range []float64{320, 400, 480} {
		L := Build(briefing.Demo(now), UIState{}, m, w, 820, now)
		for _, op := range append(append(L.Header, L.Footer...), L.Content...) {
			if op.Kind == OpText && op.X+m.Width(op.Text, op.Font) > w-TokOverlayInset+12.5 {
				t.Errorf("width %v: text overflows: %q", w, op.Text)
			}
		}
	}
}

func TestParseWordmarkPaths(t *testing.T) {
	for name, d := range map[string]string{"afk": WordmarkAfk, "ed": WordmarkEd, "dot": WordmarkDot} {
		segs := ParsePath(d)
		if len(segs) < 3 || segs[0].Cmd != 'M' {
			t.Fatalf("%s: parsed %d segments", name, len(segs))
		}
		closes := 0
		for _, s := range segs {
			if s.Cmd == 'Z' {
				closes++
			}
			for _, p := range s.Pts {
				if p[0] < -5 || p[0] > WordmarkWidth+5 || p[1] < WordmarkTop-5 || p[1] > WordmarkBottom+5 {
					t.Fatalf("%s: point out of bounds %v", name, p)
				}
			}
		}
		if closes == 0 {
			t.Fatalf("%s: no closed contours", name)
		}
	}
	got := ParsePath("M0 0H10V5L0 5Q5 10 10 5C1 2 3 4 5 6Z")
	if len(got) != 7 || got[1].Pts[0] != [2]float64{10, 0} || got[2].Pts[0] != [2]float64{10, 5} || got[4].Cmd != 'C' {
		t.Fatalf("parse = %+v", got)
	}
}

// Founder: no duplicate content. The Overview's lower half leaves out the
// stories already shown in its curated top.
func TestOverviewNoDuplicates(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	L := Build(b, UIState{}, m, 760, 9000, now)
	seen := map[int]int{}
	for _, h := range L.Hits {
		if h.InContent && h.Action == ActToggle {
			seen[h.Index]++
		}
	}
	for i, n := range seen {
		if n > 1 {
			t.Errorf("story %d (%q) appears %d times in the Overview", i, b.Stories[i].Title, n)
		}
	}
	if got := excludeGroups([][]int{{0, 1, 2}}, map[int]bool{1: true}); len(got[0]) != 2 || got[0][1] != 2 {
		t.Fatalf("excludeGroups: %v", got)
	}
}

// The launch overlay (visual handoff v1.1 §05): curated, slim footer.
func TestLaunchBriefing(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	for _, w := range []float64{320, 400, 760} {
		L := Build(b, UIState{}, m, w, 900, now)
		svg := L.SVG(0)
		if strings.Contains(svg, "Open AFKed") {
			t.Fatal("no Open AFKed link: the briefing is always fully open")
		}
		if strings.Contains(svg, "Your Gaming Intelligence Agent") {
			t.Fatal("no permanent tagline in the header (layout refinement)")
		}
		for _, want := range []string{">Time to Play<"} {
			if !strings.Contains(svg, want) {
				t.Fatalf("width %v: missing %q", w, want)
			}
		}
		var dismiss, app *Hit
		for i := range L.Hits {
			switch L.Hits[i].Action {
			case ActDismiss:
				dismiss = &L.Hits[i]
			case ActApp:
				app = &L.Hits[i]
			}
		}
		if dismiss == nil || dismiss.W < 90 || dismiss.W > 140 || dismiss.H < 36 || dismiss.H > 40 {
			t.Fatalf("width %v: compact Time to Play 90-140 x 36-40, got %+v", w, dismiss)
		}
		_ = app
		if L.H-dismiss.Y > 50 || L.H-(dismiss.Y+dismiss.H) < 8 {
			t.Fatalf("width %v: slim footer (~60px)", w)
		}
	}
	svg := Build(b, UIState{}, m, 760, 2000, now).SVG(0)
	// Intelligence 2.0: one 30-second catch-up and one Your Next Move
	// replace Before You Play, the Edge card, Opportunity Radar and What to
	// Try Today at the top.
	for _, want := range []string{">While you were AFK<", ">Your Next Move<"} {
		if n := strings.Count(svg, want); n != 1 {
			t.Fatalf("want one %s, got %d", want, n)
		}
	}
	// Founder: everything is open on launch; no click on "Open AFKed".
	for _, want := range []string{"Patches &amp; developer news"} { // What's New on Discover (D29)
		if !strings.Contains(svg, want) {
			t.Fatalf("launch overlay should already show %q", want)
		}
	}
}

// UI & Animation Handoff §2–§4: the orbital animation shows only the
// wordmark, rings, particles and one phrase; completion is driven by real
// readiness and only then shows Update Complete + 100%.
func TestLoadingScreen(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.State, b.Complete = briefing.StateRefreshing, false
	b.LoadingPhrases = []string{"Standing in Reddit. Not standing in fire.", "Doing your information dailies."}
	// Zero-friction: cached intelligence being re-checked shows at once…
	if IsLoading(b) || !strings.Contains(Build(b, UIState{}, m, 760, 900, now).SVG(0), CatchUpTitle) {
		t.Fatal("a cached briefing being refreshed shows immediately, without the animation")
	}
	// …the animation is for a manual refresh (or a first look, StateLoading).
	b.Animate = true
	texts := func(st UIState) string {
		L := Build(b, st, m, 560, 900, now)
		var out []string
		for _, op := range L.Header {
			if op.Kind == OpText && op.Color != Mix(TokMuted, TokCanvas, 0) {
				out = append(out, op.Text)
			}
		}
		return strings.Join(out, "|")
	}
	t0 := texts(UIState{AnimT: 0.5})
	if !strings.Contains(t0, "Standing in Reddit") || strings.Contains(t0, "Doing your") {
		t.Fatalf("one phrase at a time: %q", t0)
	}
	if t1 := texts(UIState{AnimT: PhraseEvery + 1}); !strings.Contains(t1, "Doing your information dailies.") || strings.Contains(t1, "Standing") {
		t.Fatalf("phrases rotate: %q", t1)
	}
	for _, st := range []UIState{{AnimT: 0.5}, {AnimT: 30}} {
		svg := Build(b, st, m, 560, 900, now).SVG(0)
		for _, banned := range []string{"Update Complete.", "100%", "%", "Checking sources", "Before You Play", "THE AFKED EDGE"} {
			if strings.Contains(svg, banned) {
				t.Fatalf("while loading, never %q (no fake progress, nothing else)", banned)
			}
		}
	}
	// Rings and particles move between frames; reduced motion holds still.
	a, c := Build(b, UIState{AnimT: 0.5}, m, 560, 900, now).SVG(0), Build(b, UIState{AnimT: 1.0}, m, 560, 900, now).SVG(0)
	if a == c {
		t.Fatal("the orbits animate")
	}
	ra, rc := Build(b, UIState{AnimT: 0.5, ReduceMotion: true}, m, 560, 900, now), Build(b, UIState{AnimT: 0.9, ReduceMotion: true}, m, 560, 900, now)
	if ra.SVG(0) != rc.SVG(0) {
		t.Fatal("reduced motion: no movement")
	}
	// Ready: the completion plays, then hands over; no artificial wait.
	done := Build(b, UIState{AnimT: 0.3, Ready: true, ReadyT: 1.2}, m, 560, 900, now).SVG(0)
	if !strings.Contains(done, "Update Complete.") || !strings.Contains(done, "100%") {
		t.Fatal("completion shows Update Complete. and 100%")
	}
	if LoadingDone(UIState{Ready: true, ReadyT: 0.5}) || !LoadingDone(UIState{Ready: true, ReadyT: CompleteDur}) || LoadingDone(UIState{AnimT: 99}) {
		t.Fatal("completion is driven by readiness only")
	}
	if !LoadingDone(UIState{Ready: true, ReadyT: CompleteCalm, ReduceMotion: true}) {
		t.Fatal("reduced motion completes quickly")
	}
	// A new game opens with the discovery line.
	nb := b
	nb.LoadingIntro = "New game unlocked: Starfall Arena."
	if !strings.Contains(Build(nb, UIState{AnimT: 0.2}, m, 560, 900, now).SVG(0), "New game unlocked: Starfall Arena.") {
		t.Fatal("new game unlocked")
	}
}

// §14: the drawer is hidden by default, slides out from the menu icon, and
// a click outside it closes it.
func TestNavigationDrawer(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.MyGames = []briefing.GameRef{{Key: "g", Name: "Starfall Arena", Current: true}}
	L := Build(b, UIState{}, m, 760, 900, now)
	if len(L.Top) != 0 {
		t.Fatal("hidden by default")
	}
	menu := false
	for _, h := range L.Hits {
		if h.Action == ActMenu && h.X < 60 && h.Y < 40 {
			menu = true
		}
	}
	if !menu {
		t.Fatal("menu icon beside the wordmark")
	}
	L = Build(b, UIState{DrawerT: 1}, m, 760, 900, now)
	svg := L.SVG(0)
	// Navigation handoff: the sidebar is for games, Discover, feedback,
	// Settings and About; content lives in the tabs (no duplicates).
	for _, want := range []string{"My Games", "Help make AFKed better", "Settings", "About AFKed"} {
		if !strings.Contains(svg, ">"+want+"<") {
			t.Fatalf("drawer item %q missing", want)
		}
	}
	for _, gone := range []string{"Home", "Guides", "Videos", "Resources"} {
		if strings.Contains(svg, ">"+gone+"<") {
			t.Fatalf("drawer duplicates a tab: %q", gone)
		}
	}
	if h, ok := L.HitTest(700, 500, 0); !ok || h.Action != ActMenu {
		t.Fatalf("click outside closes the drawer: %+v", h)
	}
	if h, ok := L.HitTest(60, 76, 0); !ok || h.Action != ActNav || h.Index != NavHome {
		t.Fatalf("first item is Briefing (like the logo): %+v", h)
	}
	g := Build(b, UIState{Full: true, Page: PageGames}, m, 760, 900, now).SVG(0)
	if !strings.Contains(g, "Starfall Arena") || !strings.Contains(g, "Playing now") {
		t.Fatal("My Games page")
	}
}

// §17: categories follow the kind of game; empty ones are hidden.
func TestContextualCategories(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	tabsOf := func(tags []string) []string {
		bb := b
		bb.Tags = tags
		L := Build(bb, UIState{}, m, 900, 1200, now)
		var out []string
		for _, h := range L.Hits {
			if h.Action == ActTab && !h.InContent {
				for _, op := range L.Header {
					if op.Kind == OpText && op.X > h.X && op.X < h.X+h.W && op.Y > h.Y && op.Y < h.Y+h.H {
						out = append(out, op.Text) // the label (an indicator count follows it)
						break
					}
				}
			}
		}
		return out
	}
	// Approved order (founder, 2026-12-07): the same for every kind of
	// game; tabs with nothing are hidden without reordering the rest.
	order := []string{"Discover", "Meta", "Events", "Community"} // D29: What's New is on Discover; Watch and Toolkit are fixed buttons (founder, 2026-12-16)
	pos := map[string]int{}
	for i, l := range order {
		pos[l] = i
	}
	for _, got := range [][]string{tabsOf([]string{"shooter"}), tabsOf([]string{"sandbox", "crafting"}), tabsOf([]string{"rpg"}), tabsOf(nil)} {
		for i := 1; i < len(got); i++ {
			if pos[got[i-1]] >= pos[got[i]] {
				t.Fatalf("tabs out of the approved order: %s", strings.Join(got, "|"))
			}
		}
		if len(got) < 2 || len(got) > 6 { // v0.71 L1: empty Events/Community hide
			t.Fatalf("tabs: %v", got)
		}
		if got[0] != "Discover" {
			t.Fatalf("Overview first: %v", got)
		}
	}
	if s := strings.Join(tabsOf([]string{"shooter"}), "|"); s != "Discover|Meta|Events" { // no discussions: no Community (v0.71 L1); Watch/Toolkit are fixed buttons
		t.Fatalf("shooter tabs: %s", s)
	}
}

// Founder screenshot: the "While You Were AFK — 6 days (Nov 30 – Dec 6)"
// line overlapped "Update Complete." in the header.
func TestHeaderNoOverlap(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.GameName = "Halo: The Master Chief Collection"
	for _, w := range []float64{600, 760, 900} {
		L := Build(b, UIState{Full: true}, m, w, 1200, now)
		var texts []Op
		for _, op := range L.Header {
			if op.Kind == OpText {
				texts = append(texts, op)
			}
		}
		for i := range texts {
			for j := i + 1; j < len(texts); j++ {
				a, c := texts[i], texts[j]
				aw, cw := m.Width(a.Text, a.Font), m.Width(c.Text, c.Font)
				ah, ch := lineH(a.Font), lineH(c.Font)
				if a.X < c.X+cw && c.X < a.X+aw && a.Y < c.Y+ch-2 && c.Y < a.Y+ah-2 {
					t.Fatalf("width %v: header texts overlap: %q and %q", w, a.Text, c.Text)
				}
			}
		}
	}
}

// Retention handoff: refresh icon in the header, shortcut hint beside Time
// to Play, a real Settings page, NEW chips, refresh notes, game switching.
func TestRetentionControls(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	L := Build(b, UIState{HotkeyHint: "Alt+Shift+A reopens AFKed"}, m, 760, 900, now)
	// Founder: refresh sits in the footer by Update Complete, away from the
	// window controls (lock, search, settings, close).
	refresh := false
	for _, h := range L.Hits {
		if h.Action == ActRefresh && h.Index != 1 { // Index 1: the logo (founder, 2026-12-10)
			if h.Y < 50 {
				t.Fatal("refresh must not be among the header's window controls")
			}
			if h.Y > L.ViewY+L.ViewH {
				refresh = true
			}
		}
	}
	if !refresh {
		t.Fatal("refresh button in the footer")
	}
	if !strings.Contains(L.SVG(0), "Alt+Shift+A reopens AFKed") {
		t.Fatal("shortcut hint beside Time to Play")
	}
	rows := []SettingRow{{Group: "This game", Label: "Automatic briefings for Starfall Arena", Toggle: true, On: true, Cmd: 7},
		{Group: "Shortcut", Label: "Reopen or close AFKed", Note: "Alt+Shift+A is used by another app", Choices: []SettingChoice{{Label: "Alt+Shift+A", Cmd: 8, On: true}, {Label: "Off", Cmd: 9}}}}
	S := Build(b, UIState{Page: PageSettings, Settings: rows}, m, 760, 900, now)
	svg := S.SVG(0)
	for _, want := range []string{"Settings", "Automatic briefings for Starfall Arena", "Alt+Shift+A is used by another app", ">Off<"} {
		if !strings.Contains(svg, want) {
			t.Fatalf("settings page missing %q", want)
		}
	}
	cmds := map[int]bool{}
	for _, h := range S.Hits {
		if h.Action == ActCommand {
			cmds[h.Index] = true
		}
	}
	if !cmds[7] || !cmds[8] || !cmds[9] {
		t.Fatalf("settings rows are clickable: %v", cmds)
	}
	nb := b
	nb.Stories = append([]briefing.Story{}, b.Stories...)
	// TabMore's old route opens Discover (D29); its hotfix card there is NEW.
	for i := range nb.Stories {
		if strings.HasPrefix(nb.Stories[i].Title, "Hotfix 3.2.1") {
			nb.Stories[i].Fresh = true
		}
	}
	nb.Note, nb.NoteKind = "1 new since you last looked", "new"
	if s := Build(nb, UIState{Tab: TabMore}, m, 760, 3000, now).SVG(0); !strings.Contains(s, ">NEW<") || !strings.Contains(s, "1 new since you last looked") {
		t.Fatal("refresh highlights new intelligence")
	}
	tr := Build(b, UIState{TransitionTo: "Skyward Tactics", Ready: true, ReadyT: TransitionStart + 0.5}, m, 760, 900, now).SVG(0)
	if !strings.Contains(tr, "Skyward Tactics") || strings.Contains(tr, "Update Complete.") {
		t.Fatal("game switch shows the next game's name, not Update Complete")
	}
	if LoadingDone(UIState{TransitionTo: "x", Ready: true, ReadyT: TransitionStart}) || !LoadingDone(UIState{TransitionTo: "x", Ready: true, ReadyT: TransitionEnd}) {
		t.Fatal("switch lasts lock + ripple only")
	}
}

// Founder: a lock/unlock button at the top; locked by default.
func TestLockButton(t *testing.T) {
	// Founder 2026-12-07 (again): the lock/unlock button is back in the
	// header (closed padlock while locked); also in the profile menu.
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	L := Build(b, UIState{}, m, 760, 900, now)
	inHeader := false
	for _, h := range L.Hits {
		inHeader = inHeader || (h.Action == ActLock && h.Y < TokChromeHeaderHeight && strings.HasPrefix(h.Tip, "Unlock to move the overlay"))
	}
	if !inHeader {
		t.Fatal("locked by default, with an unlock button in the header")
	}
	P := Build(b, UIState{ProfileOpen: true}, m, 760, 900, now)
	if P.Hits[0].Action != ActLock || !strings.Contains(P.SVG(0), "Unlock to move (or Ctrl+drag)") {
		t.Fatal("profile menu offers unlocking the overlay position")
	}
	U := Build(b, UIState{Unlocked: true}, m, 760, 900, now)
	if !strings.Contains(U.SVG(0), ">Drag to move<") {
		t.Fatal("unlocked says how to move it")
	}
	lock := false
	for _, h := range U.Hits {
		lock = lock || (h.Action == ActLock && h.Y < TokChromeHeaderHeight)
	}
	if !lock {
		t.Fatal("unlocked: one click in the header locks it again")
	}
}

// Intelligence upgrade §6/§14: no redundant session wording; each patch
// change appears once; "Updates" tab; last-checked status in the footer.
func TestUpgradePhase1(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	svg := Build(b, UIState{}, m, 760, 9000, now).SVG(0)
	if strings.Contains(svg, "Since your last session since") || strings.Contains(svg, "since last played") {
		t.Fatal("redundant session wording")
	}
	if !strings.Contains(svg, "Last played") || !strings.Contains(svg, "Updated ") {
		t.Fatal("banner says when last played; footer says when last checked")
	}
	if strings.Contains(svg, ">100%<") {
		t.Fatal("the completed bar + 100% belongs to the animation, not the footer")
	}
	if !strings.Contains(svg, ">Discover<") || strings.Contains(svg, ">What's New<") || strings.Contains(svg, ">What&#39;s New<") || strings.Contains(svg, ">Patches<") {
		t.Fatal("Patches became What's New, and What's New is on Discover (D29)")
	}
	up := Build(b, UIState{Tab: secIndex("updates") + 1}, m, 760, 9000, now).SVG(0)
	if n := strings.Count(up, "Warden shield health"); n > 2 {
		t.Fatalf("a patch change should not repeat across TL;DR, balance list and full list (%d)", n)
	}
}

// Founder screenshot 2026-12-07: My Games read "Played Since your last
// session ago", and non-Steam games had no art.
func TestMyGamesTiles(t *testing.T) {
	b := briefing.Demo(now)
	b.MyGames = []briefing.GameRef{
		{Key: "bnet-wow", Name: "World of Warcraft", Logo: "https://afked.ai/brand/wow.png", LastPlayed: now.Add(-3 * time.Hour)},
		{Key: "x", Name: "Battlefield - Bad Company 2", LastPlayed: now.Add(-30 * time.Hour)},
	}
	L := Build(b, UIState{Page: PageGames, HasImage: func(u string) bool { return strings.Contains(u, "/brand/") }}, ApproxMeasurer{}, 760, 600, now)
	svg := L.SVG(0)
	if strings.Contains(svg, "Since your last session") || !strings.Contains(svg, "Played 3h ago") || !strings.Contains(svg, "Played yesterday") {
		t.Fatal("played times read naturally")
	}
	logo, mono := false, false
	for _, op := range L.Content {
		logo = logo || (op.Kind == OpImage && op.Text == "https://afked.ai/brand/wow.png" && op.Contain)
		mono = mono || (op.Kind == OpText && op.Text == "BB")
	}
	if !logo || !mono {
		t.Fatalf("official logo tile and initials tile (logo %v, initials %v)", logo, mono)
	}
}

// "We need a solution to finding all games": an unrecognised game offers
// "Not the right game?", which opens a search the player picks from.
func TestNotTheRightGame(t *testing.T) {
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	has := func(L Layout, a Action) bool {
		for _, h := range L.Hits {
			if h.Action == a {
				return true
			}
		}
		return false
	}
	if has(Build(b, UIState{Full: true}, m, 760, 900, now), ActFix) {
		t.Fatal("recognised games don't show the link")
	}
	b.Unrecognised, b.GameName = true, "cod25"
	L := Build(b, UIState{Full: true}, m, 760, 900, now)
	if !has(L, ActFix) || !strings.Contains(L.SVG(0), "Not the right game?") {
		t.Fatal("unrecognised game: link in the header")
	}
	b.Fix = briefing.FixSearch{Query: "black ops 7", Results: []briefing.GameRef{
		{Key: "steam-3606480", Name: "Call of Duty: Black Ops 7", SteamAppID: 3606480},
		{Key: "steam-1938090", Name: "Call of Duty", SteamAppID: 1938090},
	}}
	F := Build(b, UIState{Page: PageFix, Query: "black ops 7", SearchFocus: true}, m, 760, 900, now)
	svg := F.SVG(0)
	if !strings.Contains(svg, "Which game is this?") || !strings.Contains(svg, "cod25") || !strings.Contains(svg, "Call of Duty: Black Ops 7") {
		t.Fatal("fix page content")
	}
	picks := 0
	for _, h := range F.Hits {
		if h.Action == ActFixPick {
			picks++
		}
	}
	if picks != 2 {
		t.Fatalf("one pick per result, got %d", picks)
	}
	b.Fix = briefing.FixSearch{Query: "zzz"}
	if !strings.Contains(Build(b, UIState{Page: PageFix}, m, 760, 900, now).SVG(0), "No games found") {
		t.Fatal("honest empty result")
	}
}

func TestReaderFeedbackWhyAndHeaderSummary(t *testing.T) {
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	L := Build(b, UIState{Full: true}, m, 760, 900, now)
	if !strings.Contains(L.SVG(0), "min read") {
		t.Fatal("header: new stories and reading time")
	}
	idx := 0
	for i, s := range b.Stories {
		if !s.Sponsored {
			idx = i
			break
		}
	}
	R := Build(b, UIState{Reader: idx + 1, ReaderWhy: true}, m, 760, 2400, now)
	svg := R.SVG(0)
	for _, want := range []string{"Was this useful?", "seeing this", "Rank score", "Confidence"} {
		if !strings.Contains(svg, want) {
			t.Fatalf("reader lacks %q", want)
		}
	}
	yes := 0
	for _, h := range R.Hits {
		if h.Action == ActUseful {
			yes++
		}
	}
	if yes != 2 {
		t.Fatalf("Yes and No, got %d", yes)
	}
	b.Rated = map[string]int8{b.Stories[idx].ID: 1}
	if !strings.Contains(Build(b, UIState{Reader: idx + 1}, m, 760, 2400, now).SVG(0), "show more stories like this") {
		t.Fatal("thanks after rating")
	}
	cs := b.Stories[idx]
	cs.Changed, cs.Fresh = true, false
	ops, _, _ := card(m, cs, idx, UIState{}, 700, now)
	found := false
	for _, op := range ops {
		found = found || (op.Kind == OpText && op.Text == "UPDATED")
	}
	if !found {
		t.Fatal("changed story badged UPDATED")
	}
}

func TestReadTimeCanBeHidden(t *testing.T) {
	b := briefing.Demo(now)
	b.HideReadTime = true
	if strings.Contains(Build(b, UIState{Full: true}, ApproxMeasurer{}, 760, 900, now).SVG(0), "min read") {
		t.Fatal("Settings: reading time off")
	}
}

// TestQuickResize (founder, 2026-12-10): the overlay resizes without a
// trip to Settings: a draggable inner edge and Compact / Standard / Large
// in the avatar menu, with the current size marked.
func TestQuickResize(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := pulseBriefing()
	for _, edge := range []string{"left", "right"} {
		L := Build(b, UIState{ResizeEdge: edge}, ApproxMeasurer{}, 760, 900, now)
		h, ok := L.HitTest(map[string]float64{"left": 2, "right": 757}[edge], L.H/2, 0)
		if !ok || h.Action != ActResize {
			t.Fatalf("%s edge: got %+v", edge, h)
		}
	}
	if L := Build(b, UIState{}, ApproxMeasurer{}, 760, 900, now); hasHit(L, ActResize) {
		t.Fatal("no resize edge unless the overlay asks for one")
	}
	L := Build(b, UIState{ProfileOpen: true, OverlayWidth: 812}, ApproxMeasurer{}, 760, 900, now)
	n := 0
	for _, h := range L.Hits {
		if h.Action == ActSize {
			n++
		}
	}
	if n != 3 || !strings.Contains(allText(L), "Standard") || !strings.Contains(allText(L), "drag the edge") {
		t.Fatalf("quick sizes: %d", n)
	}
	if SizeIndex(812) != 1 || SizeIndex(380) != 0 || SizeIndex(1000) != 2 {
		t.Fatal("dragged widths map to the nearest quick size")
	}
}

// TestQuietGameArchiveOnScreen (founder, 2026-12-10, Oblivion Remastered):
// a game with nothing new in months shows its dated history under the
// caught-up message, with no NEW badge and no "new story" count.
func TestQuietGameArchiveOnScreen(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	items := []sources.Item{
		{ID: "q1", Title: "Update 1.4: stability and performance fixes", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -3, -12), URL: "https://example.com/q1", Source: "Steam News"},
		{ID: "q2", Title: "Update 1.3 adds ultrawide support", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -5, 0), URL: "https://example.com/q2", Source: "Steam News"},
		{ID: "q3", Title: "Hotfix for crashes on launch", Category: sources.CatPatch, Official: true, Published: now.AddDate(0, -9, 0), URL: "https://example.com/q3", Source: "Steam News"},
	}
	b := briefing.Build(briefing.Input{GameKey: "steam-2623190", GameName: "Oblivion Remastered", Items: items, Now: now, CachedAt: now,
		Settings: store.DefaultSettings(), Game: &store.GameState{Launches: 8, LastEnd: now.AddDate(0, 0, -2)}})
	txt := allText(Build(b, UIState{}, ApproxMeasurer{}, 760, 3000, now))
	for _, want := range []string{briefing.SubtitleArchive, "Update 1.4", "ultrawide", "Hotfix for crashes"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %q:\n%s", want, txt)
		}
	}
	for _, bad := range []string{"NEW", "new story", "new stories"} {
		if strings.Contains(txt, bad) {
			t.Fatalf("history presented as new (%q)", bad)
		}
	}
}

// TestNarrowTabsScroll (navigation handoff): narrow widths keep one row of
// tabs that scrolls with ‹ ›; no wrapping, no More, active tab in view.
func TestNarrowTabsScroll(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := pulseBriefing()
	// Enough tabs to overflow 400 px (empty ones hide since v0.71).
	b.LatestPatch = &briefing.Story{Item: sources.Item{ID: "p", Title: "Patch 1.2", Published: now}}
	// What's New is on Discover since D29: an event and a discussion bring
	// the bar back over 320 px.
	b.Stories = []briefing.Story{
		{Item: sources.Item{ID: "e", Title: "Winter event is live until January 4", Published: now}, Section: intel.Events},
		{Item: sources.Item{ID: "r", Title: "Players debate the ranked rework", Published: now, Kind: "community"}, Section: intel.Community},
	}
	rows := func(L Layout) map[float64]bool {
		ys := map[float64]bool{}
		for _, h := range L.Hits {
			if h.Action == ActTab && h.Index != TabToolkit { // the header's Toolkit icon isn't a tab
				ys[h.Y] = true
			}
		}
		return ys
	}
	L := Build(b, UIState{}, ApproxMeasurer{}, 320, 900, now)
	if len(rows(L)) != 1 || !hasHit(L, ActTabScroll) {
		t.Fatalf("one scrolling row at 400px: rows=%d arrows=%v", len(rows(L)), hasHit(L, ActTabScroll))
	}
	last := GameTabs(b)[len(GameTabs(b))-1].ID
	L = Build(b, UIState{Tab: last}, ApproxMeasurer{}, 320, 900, now)
	found := false
	for _, h := range L.Hits {
		found = found || (h.Action == ActTab && h.Index == last)
	}
	if !found {
		t.Fatal("the active tab (the last) must be in view")
	}
	if L := Build(b, UIState{}, ApproxMeasurer{}, 900, 900, now); hasHit(L, ActTabScroll) || len(rows(L)) != 1 {
		t.Fatal("wide: all tabs, no arrows")
	}
}

// TestDiscoverOpensBriefings (founder, 2026-12-10: "discover games still
// not working"): the page lists your games and suggestions, and every row
// is a click target that opens that game's briefing.
func TestDiscoverOpensBriefings(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := pulseBriefing()
	b.MyGames = []briefing.GameRef{
		{Key: b.GameKey, Name: b.GameName, Current: true},
		{Key: "steam-730", Name: "Counter-Strike 2", LastPlayed: now.AddDate(0, 0, -3)},
		{Key: "bnet-wow@forever", Name: "WoW Forever", LastPlayed: now.AddDate(0, 0, -1)},
	}
	b.Discover = []intel.Suggestion{{GameID: "steam-2623190", Name: "Oblivion Remastered", Reason: "Open-world RPG"}, {GameID: "steam-620", Name: "Portal 2"}}
	for _, w := range []float64{440, 760} {
		L := Build(b, UIState{Page: PageDiscover}, ApproxMeasurer{}, w, 1200, now)
		games, sug := 0, 0
		for _, h := range L.Hits {
			switch {
			case h.Action == ActGame && h.Index > 0:
				games++
			case h.Action == ActDiscoverGame && h.URL != "":
				sug++
			}
		}
		txt := allText(L)
		if games != 2 || sug != 2 || !strings.Contains(txt, "Your games") || !strings.Contains(txt, "WoW Forever") {
			t.Fatalf("w=%v: games=%d suggestions=%d\n%s", w, games, sug, txt)
		}
	}
	found := false
	for _, it := range navItems(b) {
		found = found || it.id == NavDiscover
	}
	if !found {
		t.Fatal("Discover games is in the drawer")
	}
}

// TestLogoRefreshes (founder, 2026-12-10): clicking the AFKed logo
// refreshes like the refresh button, except while a check already runs.
func TestLogoRefreshes(t *testing.T) {
	b := briefing.Demo(now)
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 900, now)
	logo := false
	for _, h := range L.Hits {
		logo = logo || (h.Action == ActRefresh && h.Index == 1 && h.Y < 50)
	}
	if !logo {
		t.Fatal("the logo refreshes")
	}
}
