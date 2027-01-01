package layout

import (
	"testing"
	"time"

	"afked/internal/briefing"
)

// QA v0.95.2-RC5/RC6: Diablo IV's Patch Notes card said "Released Nov 24,
// 2026" while Discover's latest patch was Dec 15 (the living notes page
// added build 3.3.1 that day). Both say the same day.
func TestPatchNotesDateMatchesDiscover(t *testing.T) {
	now := time.Date(2027, 1, 1, 16, 0, 0, 0, time.UTC)
	p := &briefing.Story{}
	p.Dated = []string{"3.3.1 Build #74542 (All Platforms)—December 15, 2026"}
	p.Published = time.Date(2026, 11, 24, 19, 38, 0, 0, time.UTC)
	got := patchWhen(p, now)
	if want := "Updated " + briefing.Ago(briefing.PatchDate(p), now); got != want || briefing.PatchDate(p).Day() != 15 {
		t.Fatalf("got %q, want %q (Dec 15)", got, want)
	}
	p2 := &briefing.Story{}
	p2.Published = time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	if got := patchWhen(p2, now); got != "Released "+briefing.Ago(p2.Published, now) {
		t.Fatalf("a plain post keeps Released: %q", got)
	}
}
