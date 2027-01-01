package briefing

import "testing"

// QA v0.95.2-RC4..RC6, Marvel Rivals: "…at 02 : 00 : 00 (UTC). ." lost its
// time ("at (UTC). ."). A time of day stays and reads as one; video
// timestamps still go; doubled stops collapse even around a no-break space.
func TestTimeOfDayStays(t *testing.T) {
	got, _ := Sanitize("Jeff the Land Shark - New Incognito Dolphin Chroma Incognito Blue. Available From: January 1st, 2027, at 02 : 00 : 00 (UTC) . \u00a0.")
	if want := "Jeff the Land Shark - New Incognito Dolphin Chroma Incognito Blue. Available From: January 1st, 2027, at 02:00:00 (UTC)."; got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	got, _ = Sanitize("Best moments 01:02:06 of the stream")
	if got != "Best moments of the stream" {
		t.Errorf("video timestamp kept: %q", got)
	}
}

// QA v0.95.2-RC5..RC7: "Marvel Rivals Version 20261231 Patch Notes".
func TestDateVersionReadsAsADate(t *testing.T) {
	for in, want := range map[string]string{
		"Marvel Rivals Version 20261231 Patch Notes": "Marvel Rivals Dec 31, 2026 Patch Notes",
		"Version 20261399 Patch Notes":               "Version 20261399 Patch Notes",
		"Patch Version 7.38 Notes":                   "Patch Version 7.38 Notes",
	} {
		if got := DateVersion(in); got != want {
			t.Errorf("DateVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
