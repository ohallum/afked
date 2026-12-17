package sources

import "testing"

// QA v0.94.5: "BATTLEFIELD 6 GAME UPDATE 2.1.3.0" came without Steam's
// patchnotes tag and was filed as a content update.
func TestVersionedUpdateIsAPatch(t *testing.T) {
	for _, s := range []string{"BATTLEFIELD 6 GAME UPDATE 2.1.3.0", "Title Update 1.08", "Game Update v2.3", "Update 12.6.0"} {
		if c := Classify(s, "", nil); c != CatPatch {
			t.Errorf("%q: %s", s, c)
		}
	}
	for _, s := range []string{"The Winter Update is out now", "Update 2026 roadmap", "Map Service Report - Update 44.2"} {
		if c := Classify(s, "", nil); c == CatPatch {
			t.Errorf("%q filed as a patch", s)
		}
	}
}
