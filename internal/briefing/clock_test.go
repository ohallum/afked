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
