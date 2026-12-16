package safe

import "testing"

// TestDidPersists (QA v0.94.0 B136): the last action is handed to the
// on-disk keeper, so a run killed or crashed in native code says what it
// was doing; nothing after the keeper is removed.
func TestDidPersists(t *testing.T) {
	var got string
	SetPersist(func(s string) { got = s })
	Did("click open game Battlefield 6")
	if got == "" || got[len(got)-len("Battlefield 6"):] != "Battlefield 6" {
		t.Fatalf("kept %q", got)
	}
	SetPersist(nil)
	Did("after shutdown")
	if got[len(got)-len("Battlefield 6"):] != "Battlefield 6" {
		t.Errorf("written after the keeper was removed: %q", got)
	}
}
