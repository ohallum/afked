package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/xp"
)

// AFKed XP (founder handoff 2026-12-12): the header shows the level and a
// bar and opens Your Journey; every tab renders; a celebration sits on top
// with Equip now / Later; nothing shows when XP is off.
func TestJourneyAndHeader(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	s := xp.Sample(27, 0, now)
	L := Build(b, UIState{XP: &s}, ApproxMeasurer{}, 760, 600, now)
	found := false
	for _, h := range L.Hits {
		if h.Action == ActXPPanel && h.Index == 0 && strings.Contains(h.Tip, "Level 27") {
			found = true
		}
	}
	if !found || !strings.Contains(texts(L), "Lv 27") {
		t.Fatal("no XP pill in the header")
	}
	off := s
	off.Enabled = false
	if strings.Contains(texts(Build(b, UIState{XP: &off}, ApproxMeasurer{}, 760, 600, now)), "Lv 27") {
		t.Fatal("XP shown while off")
	}
	for tab, want := range []string{"Level 27", "Portrait frame", "earned", "GAMING PASSPORT"} {
		tx := texts(Build(b, UIState{XP: &s, Page: PageJourney, JourneyTab: tab}, ApproxMeasurer{}, 760, 1400, now))
		if !strings.Contains(tx, want) {
			t.Errorf("tab %d missing %q", tab, want)
		}
	}
	c := xp.Celebration{Kind: "milestone", Level: 30, Title: "Level 30 · Grinder", Reward: []string{"theme:cyber"}}
	L = Build(b, UIState{XP: &s, Celebration: &c, CelebrateT: 1}, ApproxMeasurer{}, 760, 700, now)
	if len(L.Hits) == 0 || L.Hits[0].Action != ActCelebrate {
		t.Fatal("celebration buttons aren't on top")
	}
	if !strings.Contains(texts(L), "Equip now") || !strings.Contains(texts(L), "You got:") {
		t.Fatal("the notice says what you got and offers Equip now")
	}
	// Founder, 2026-12-12: a small notice that drops down beneath the
	// level pill, nothing dimmed, no click needed (it fades on its own).
	pill := L.XPPill
	var card *Op
	for i := range L.Top {
		if L.Top[i].Kind == OpRoundRect && L.Top[i].W > 200 {
			card = &L.Top[i]
			break
		}
	}
	// v0.71 P0.6: in the toast lane below the tab bar, never over the
	// header (the game title), still right-aligned under the pill.
	if card == nil || card.H > 80 || card.Y < L.ViewY || card.Y > L.ViewY+20 || card.X+card.W < pill[0]+pill[2]-1 || card.X+card.W > 760 {
		t.Fatalf("notice not a small drop-down under the pill: %+v pill %v", card, pill)
	}
	for _, o := range L.Top {
		if o.Kind == OpRoundRect && o.W >= 700 {
			t.Fatal("no full-screen backdrop")
		}
	}
	// A plain level-up has no button; clicking it only dismisses.
	lv := xp.Celebration{Kind: "level", Level: 12, Title: "Level 12", Detail: "Squad Up"}
	L = Build(b, UIState{XP: &s, Celebration: &lv, CelebrateT: 1}, ApproxMeasurer{}, 760, 700, now)
	if strings.Contains(texts(L), "Equip now") || L.Hits[0].Action != ActCelebrate || L.Hits[0].Index != 0 {
		t.Fatal("plain level-up: no button, click dismisses")
	}
	// At level 100: the prestige card and a confirm step.
	top := xp.Sample(100, 0, now)
	tx := texts(Build(b, UIState{XP: &top, Page: PageJourney}, ApproxMeasurer{}, 760, 1400, now))
	if !strings.Contains(tx, "Prestige I · Veteran") || !strings.Contains(tx, "Prestige…") {
		t.Fatal("no prestige offer at level 100")
	}
	tx = texts(Build(b, UIState{XP: &top, Page: PageJourney, PrestigeAsk: true}, ApproxMeasurer{}, 760, 1400, now))
	if !strings.Contains(tx, "Confirm prestige") {
		t.Fatal("no confirmation step")
	}
}
