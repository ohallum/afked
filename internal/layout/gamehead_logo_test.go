package layout

import (
	"testing"

	"afked/internal/briefing"
)

// The header falls back to the brand logo when the Steam logo can't be
// shown (founder, 2026-12-11: logos everywhere).
func TestHeaderUsesBrandLogoWhenSteamHasNone(t *testing.T) {
	b := briefing.Briefing{GameKey: "g", GameName: "Some Game", Logo: "steam-logo", LogoAlt: "brand-logo", State: briefing.StateFresh}
	st := UIState{HasImage: func(u string) bool { return u == "brand-logo" }}
	L := Build(b, st, ApproxMeasurer{}, 760, 1e5, catchNow)
	for _, op := range append(L.Header, L.Content...) {
		if op.Kind == OpImage && op.Text == "brand-logo" {
			return
		}
	}
	t.Fatal("no logo drawn")
}
