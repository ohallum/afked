package catalog

import (
	"strings"
	"testing"
)

// TestCreatorProfiles: every entry is evidenced and links are well formed.
func TestCreatorProfiles(t *testing.T) {
	c, ok := CreatorProfileFor("@sypherpk")
	if !ok || len(c.Links()) < 5 {
		t.Fatalf("SypherPK: %+v", c)
	}
	if _, ok := CreatorProfileFor("SypherPK"); !ok {
		t.Fatal("lookup by name")
	}
	for k, p := range creatorsBy {
		if p.Checked == "" {
			t.Fatalf("%s: no evidence recorded", k)
		}
		for _, l := range p.Links() {
			if !strings.HasPrefix(l[1], "https://") {
				t.Fatalf("%s: %s link %q", k, l[0], l[1])
			}
		}
	}
}
