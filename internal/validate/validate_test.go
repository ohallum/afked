package validate

import (
	"strings"
	"testing"
)

// CI flagship gate (2026-12-12): YouTube 503s and a cooling Dot Esports
// feed on GitHub's runners blocked releases for hours. A shortfall fully
// explained by upstream outages passes (named); a family that returned
// nothing without such an error still fails.
func TestFlagshipOutage(t *testing.T) {
	r := GameReport{Families: map[string]int{"Steam News": 3, "YouTube creators": 0, "Press": 0}, Useful: 3,
		FamilyErrors: map[string]string{"YouTube creators": "YouTube · X: HTTP 503", "Press": `Get "https://dotesports.com/x": source cooling down (Retry-After / circuit breaker)`}}
	if ok, why := r.Outage(2); !ok || !strings.Contains(why, "Press") {
		t.Fatalf("outage: %v %q", ok, why)
	}
	r.FamilyErrors["Press"] = "parse: no items in feed"
	if ok, _ := r.Outage(2); ok {
		t.Fatal("a non-upstream failure must still fail")
	}
	r.Families["Steam News"] = 0
	r.FamilyErrors = map[string]string{"YouTube creators": "HTTP 503"}
	if ok, _ := r.Outage(2); ok {
		t.Fatal("nothing delivered: fail")
	}
}

// QA v0.95.1-RC3: self-test 59/62. Steam News timed out on QA's PC, and
// Skyrim and Terraria (Steam is their only family) failed with 0 stories.
// When every family failed with a server or network error, the check
// passes and names the outage; one silent family still fails it.
func TestFlagshipAllFamiliesDown(t *testing.T) {
	r := GameReport{Families: map[string]int{}, FamilyErrors: map[string]string{"Steam News": `Get "https://api.steampowered.com/ISteamNews/GetNewsForApp/v2/?appid=489830": context deadline exceeded (Client.Timeout exceeded while awaiting headers)`}}
	if ok, why := r.Outage(1); !ok || !strings.Contains(why, "Steam News") {
		t.Fatalf("a Steam timeout is an outage: %v %q", ok, why)
	}
	r.Families["Official (non-Steam)"] = 0
	if ok, _ := r.Outage(1); ok {
		t.Fatal("a family that gave nothing without an error still fails")
	}
	r = GameReport{Families: map[string]int{}, FamilyErrors: map[string]string{"Steam News": "decode: unexpected end of JSON input"}}
	if ok, _ := r.Outage(1); ok {
		t.Fatal("a parse failure is not an outage")
	}
}
