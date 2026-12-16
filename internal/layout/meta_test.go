package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

func TestMetaV2OverviewAndTab(t *testing.T) {
	now := time.Now()
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	ov := Build(b, UIState{}, m, 760, 2000, now).SVG(0)
	if !strings.Contains(ov, "Top picks right now") || !strings.Contains(ov, "View complete build") {
		t.Error("Overview should show Top picks with deep links")
	}
	if strings.Contains(ov, "Featured Loadout") {
		t.Error("Featured Loadout duplicates the picks")
	}
	L := Build(b, UIState{Tab: MetaTabIndex(), BuildOpen: 1}, m, 760, 2000, now)
	tab := L.SVG(0)
	for _, want := range []string{"Top builds &amp; picks", "Copy build", "Hush-9 Compensator", "Patch movers", "not performance rankings"} {
		if !strings.Contains(tab, want) {
			t.Errorf("Meta tab missing %q", want)
		}
	}
	copyHit := false
	for _, h := range L.Hits {
		if h.Action == ActCopy && strings.Contains(h.URL, "Muzzle: Hush-9 Compensator") {
			copyHit = true
		}
	}
	if !copyHit {
		t.Error("Copy build hit carries the build text")
	}
	// Overview pick hits deep-link to the Meta tab.
	deep := false
	for _, h := range Build(b, UIState{}, m, 760, 2000, now).Hits {
		if h.Action == ActBuild {
			deep = true
		}
	}
	if !deep {
		t.Error("no ActBuild deep link on the Overview")
	}
}

// A game with no builds and no patch: no Meta header, no picks section.
func TestMetaV2HiddenWithoutData(t *testing.T) {
	now := time.Now()
	b := briefing.Briefing{GameName: "Quiet Game"}
	ops, h, _ := metaHeader(ApproxMeasurer{}, b, UIState{}, 700, now)
	if len(ops) != 0 || h != 0 {
		t.Error("metaHeader should hide without data")
	}
}

// Founder 2026-12-07: the Overview opens with "While you were AFK".
func TestOverviewStartsWithWhileYouWereAFK(t *testing.T) {
	now := time.Now()
	b := briefing.Demo(now)
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 1600, now)
	first := ""
	for _, op := range L.Content {
		if op.Kind == OpText {
			first = op.Text
			break
		}
	}
	if !strings.HasPrefix(first, "Back from AFK: ") && first != "Since your last session" { // D29
		t.Fatalf("first content text = %q", first)
	}
	// One count everywhere (2026-12-13): the new patch is one of the updates.
	if !strings.Contains(L.SVG(0), " new updates") {
		t.Error("summary line says how much is new")
	}
}

// TestClassBuildsNameMissingClasses: founder 2026-12-09 "I am not seeing the
// other class builds on WoW Forever in Meta". Classes without a build are
// named (too few players, or no logs yet), never silently left out.
func TestClassBuildsNameMissingClasses(t *testing.T) {
	b := briefing.Briefing{ClassBuilds: &briefing.ClassBuilds{Edition: "WoW Forever", Source: "Warcraft Logs", Window: "level-60 dungeon logs, last 28 days", Players: 120,
		Specs: []briefing.ClassBuild{{Class: "Priest", Spec: "Holy", Share: 40, Sample: 12, Points: 51}},
		Thin:  []briefing.ThinSpec{{Class: "Mage", Spec: "Frost", Sample: 5}}}}
	ops, _, _ := classBuildsSection(ApproxMeasurer{}, b, UIState{}, 700, time.Now())
	var all strings.Builder
	for _, o := range ops {
		all.WriteString(o.Text + " ")
	}
	got := all.String()
	for _, want := range []string{"Frost Mage (5)", "No logs yet:", "Warrior", "Druid", "120 players"} {
		if !strings.Contains(got, want) {
			t.Errorf("Meta class builds lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Priest.") || strings.Contains(got, "Mage, ") && strings.Contains(got, "No logs yet: Druid, Hunter, Mage") {
		t.Error("classes with a build or thin data are not listed as having no logs")
	}
}
