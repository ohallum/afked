package layout

import "afked/internal/briefing"

// Contextual categories (UI & Animation Handoff §17): each kind of game
// orders and names its categories for how it is played; categories with
// nothing useful are hidden, except the founder's always-on tabs.
type gameProfile struct {
	kind   string
	order  []string
	always map[string]bool
	labels map[string]string
}

var commonLabels = map[string]string{
	"media": "Videos", "reddit": "Community", "rewards": "Events & Rewards", "updates": "Patches",
}

func profileOf(b briefing.Briefing) gameProfile {
	has := map[string]bool{}
	for _, t := range b.Tags {
		has[t] = true
	}
	p := gameProfile{kind: "default", always: map[string]bool{"meta": true, "guides": true, "media": true, "updates": true}, labels: map[string]string{}}
	switch {
	case has["shooter"] || has["fps"] || has["battle royale"] || has["hero"] || has["tactical"] || has["moba"]:
		p.kind = "shooter"
		p.order = []string{"meta", "updates", "rewards", "guides", "media", "reddit", "discoveries", "coming", "health", "dev", "culture"}
	case has["mmo"] || has["rpg"] || has["action rpg"] || has["looter"]:
		p.kind = "rpg"
		p.order = []string{"meta", "guides", "updates", "rewards", "discoveries", "media", "reddit", "coming", "health", "dev", "culture"}
	case has["sandbox"] || has["crafting"] || has["survival"] || has["building"]:
		p.kind = "sandbox"
		p.order = []string{"updates", "discoveries", "guides", "reddit", "media", "rewards", "coming", "meta", "dev", "health", "culture"}
		p.always = map[string]bool{"guides": true, "media": true, "updates": true}
		p.labels["meta"] = "%s Builds"
	}
	for k, v := range commonLabels {
		p.labels[k] = v
	}
	return p
}

// tabOrder: section indexes in this game's order (unlisted sections last).
func (p gameProfile) tabOrder() []int {
	var out []int
	seen := map[int]bool{}
	for _, id := range p.order {
		if i := secIndex(id); i >= 0 {
			out = append(out, i)
			seen[i] = true
		}
	}
	for i := range Sections {
		if !seen[i] {
			out = append(out, i)
		}
	}
	return out
}

func (p gameProfile) tabLabel(si int, b briefing.Briefing) string {
	if l, ok := p.labels[Sections[si].ID]; ok {
		return label(l, b)
	}
	return label(Sections[si].Tab, b)
}
