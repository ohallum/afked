package layout

import (
	"afked/internal/store"
	"fmt"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
)

// Game intelligence module (ADR-0021; founder brief 2026-12-12): the game's
// own primary categories, in its own words, right after what changed. Topic
// chips switch the category; a mode switch keeps Warzone advice away from
// Multiplayer. Rows lead with the answer (the change, the configuration),
// never with a bare headline. Empty topics don't appear; nothing is made up.

const intelRowsMax = 4

// intelTopicsOn: the indexes of the topics switched on; none on (or none
// of them here) means every topic shows (founder, 2026-12-14).
func intelTopicsOn(b briefing.Briefing, ts []briefing.IntelTopic) (on map[int]bool, all bool) {
	on = map[int]bool{}
	for i, t := range ts {
		for _, id := range b.IntelPrefs.Topics {
			if t.Topic.ID == id {
				on[i] = true
			}
		}
	}
	return on, len(on) == 0
}

// intelShownTopics: the topics whose rows the module shows, and how many
// rows each.
func intelShownTopics(b briefing.Briefing, ts []briefing.IntelTopic) ([]int, int) {
	on, all := intelTopicsOn(b, ts)
	var shown []int
	for i := range ts {
		if all || on[i] {
			shown = append(shown, i)
		}
	}
	if len(shown) > 1 {
		return shown, 2
	}
	return shown, intelRowsMax
}

// ToggleTopic switches a topic on or off; several can be on.
func ToggleTopic(p store.IntelPrefs, id string) store.IntelPrefs {
	var out []string
	found := false
	for _, t := range p.Topics {
		if t == id {
			found = true
			continue
		}
		out = append(out, t)
	}
	if !found {
		out = append(out, id)
	}
	p.Topics, p.Topic = out, id
	return p
}

// intelModule draws the module; zero height when the game has no profile
// or no topic has content.
func intelModule(m Measurer, b briefing.Briefing, st UIState, skip map[int]bool, w float64, now time.Time) ([]Op, float64, []Hit) {
	ts := b.IntelTopics(skip, b.IntelPrefs.Mode, now)
	if len(ts) == 0 {
		return nil, 0, nil
	}
	if len(ts) > 6 {
		ts = ts[:6]
	}
	T := Theme
	ip := 14.0
	bg := T.CardBg
	var ops []Op
	var hits []Hit
	y := ip
	// Title: the game's own primary categories, e.g. "Builds · Farming ·
	// Raids" (what this screen is for, in the game's words).
	var names []string
	for _, t := range b.Intel.Primary {
		names = append(names, t.Label)
		if len(names) == 3 {
			break
		}
	}
	title := "For " + briefing.ShortName(b.GameName)
	ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: title, Font: FontTitle, Color: T.Text})
	// Mode switch (right): only for games whose modes don't mix.
	if len(b.Intel.Modes) > 0 {
		mops, mhits, _ := intelModes(m, b, st, ip, y-2, w-2*ip)
		ops = append(ops, mops...)
		hits = append(hits, mhits...)
	}
	y += lineH(FontTitle) + 2
	// A game with its own menu has those topics as tabs: no chip row and
	// no topic list repeating them (QA v0.93.7: 11 tabs + 5 chips on WoW
	// Forever; founder: "adaptive menus, but simple").
	_, menu := navFor(b.GameKey)
	if !menu {
		for _, ln := range Wrap(m, strings.Join(names, " · "), FontSmall, w-2*ip, 1) {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		}
		y += lineH(FontSmall) + 10
	} else {
		y += 6
	}
	// Topic chips, wrapping: each switches on or off, several at once.
	on, _ := intelTopicsOn(b, ts)
	x := ip
	ch := 28.0
	for i, t := range ts {
		if menu {
			break
		}
		// No counts on the tabs (founder, 2026-12-12: they read like
		// unread badges).
		label := t.Topic.Label
		cw := m.Width(label, FontSmallB) + 22
		if x+cw > w-ip && x > ip {
			x = ip
			y += ch + 6
		}
		fill := Mix(0xFFFFFF, bg, 0.04)
		col := T.Text2
		if on[i] {
			fill = Mix(TokBrandAfkPurple, bg, 0.45)
			col = T.Text
		} else if st.Hover.Action == ActIntelTopic && st.Hover.Index == i {
			col = T.Text
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: x, Y: y, W: cw, H: ch, Radius: ch / 2, Fill: fill, Border: T.Divider, HasBorder: !on[i]},
			Op{Kind: OpText, X: x + 11, Y: y + (ch-lineH(FontSmallB))/2, Text: label, Font: FontSmallB, Color: col})
		hits = append(hits, Hit{X: x, Y: y, W: cw, H: ch, Action: ActIntelTopic, Index: i, URL: t.Topic.ID, Tip: map[bool]string{true: "Hide ", false: "Show "}[on[i]] + t.Topic.Label, Key: true})
		x += cw + 6
	}
	if !menu {
		y += ch + 12
	}
	// Rows for each topic switched on (every topic when none is), each
	// under its name when more than one shows.
	shown, rowsMax := intelShownTopics(b, ts)
	mb := briefing.MetaFor(b)
	for n, ti := range shown {
		t := ts[ti]
		if len(shown) > 1 {
			// Each topic its own block (founder, 2026-12-14: "it feels
			// like one big mesh"): a full-width rule between topics, and
			// a real heading with a purple marker, not a grey label.
			if n > 0 {
				y += 6
				ops = append(ops, Op{Kind: OpLine, X: ip, Y: y, W: w - 2*ip, H: 1, Fill: Mix(0xFFFFFF, bg, 0.14)})
				y += 18
			}
			hh := lineH(FontHeadline)
			ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y + 2, W: 3, H: hh - 4, Radius: 1.5, Fill: TokBrandAfkPurple},
				Op{Kind: OpText, X: ip + 11, Y: y, Text: t.Topic.Label, Font: FontHeadline, Color: T.Text})
			y += hh + 10
		}
		for k, r := range t.Rows {
			if k == rowsMax {
				break
			}
			if k > 0 {
				ops = append(ops, Op{Kind: OpLine, X: ip, Y: y - 8, W: w - 2*ip, H: 1, Fill: T.Divider})
			}
			rops, rh, rhit := intelRow(m, b, mb, r, t.Topic, st, w-2*ip, now)
			for _, op := range rops {
				op.X += ip
				op.Y += y
				if op.Kind == OpEdit && op.W == -1 && strings.HasPrefix(op.Text, "lab:") {
					hits = append(hits, Hit{X: op.X, Y: op.Y, W: w - ip - op.X, H: op.H, Action: ActLab, URL: "fromstory:" + strings.TrimPrefix(op.Text, "lab:"), Key: true, Tip: "Open this build in Build Lab"})
					continue
				}
				ops = append(ops, op)
			}
			rhit.X, rhit.Y, rhit.W, rhit.H = 0, y-4, w, rh+6
			hits = append(hits, rhit)
			y += rh + 16
		}
		if more := len(t.Rows) - rowsMax; more > 0 {
			ops = append(ops, Op{Kind: OpText, X: ip, Y: y - 4, Text: fmt.Sprintf("+%d more in %s", more, t.Topic.Label), Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall) + 4
		}
		// Where this game's players look for more on the topic (link-out,
		// secondary; read in AFKed first).
		if len(t.Sources) > 0 && len(shown) == 1 {
			x := ip
			lbl := "More on"
			ops = append(ops, Op{Kind: OpText, X: x, Y: y + 2, Text: lbl, Font: FontSmall, Color: T.Text2})
			x += m.Width(lbl, FontSmall) + 8
			for k, s := range t.Sources {
				if k == 3 {
					break
				}
				lw := m.Width(s.Name, FontSmallB)
				if x+lw > w-ip {
					break
				}
				ops = append(ops, Op{Kind: OpText, X: x, Y: y + 2, Text: s.Name, Font: FontSmallB, Color: T.AccentSoft})
				hits = append(hits, Hit{X: x - 4, Y: y - 2, W: lw + 8, H: 24, Action: ActOpen, Index: -1, URL: s.URL, Tip: "Open " + s.Name})
				x += lw + 14
			}
			y += lineH(FontSmallB) + 6
		}
	}
	y += ip - 6
	bgOp := Op{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: T.CardRadius, Fill: bg, Border: T.Divider, HasBorder: true}
	return append([]Op{bgOp}, ops...), y, hits
}

// intelModes: All | Warzone | Multiplayer… right-aligned at x+w.
func intelModes(m Measurer, b briefing.Briefing, st UIState, x, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	f := FontSmallB
	h := 26.0
	if ps := b.Intel.Pins; ps != nil && ps.Filter {
		return nil, nil, 0 // the title bar under the page heading has them
	}
	labels := []string{"All"}
	vals := []string{""}
	for _, md := range b.Intel.Modes {
		labels = append(labels, md.Name)
		vals = append(vals, md.Name)
	}
	var ws []float64
	total := 4.0
	for _, l := range labels {
		lw := m.Width(l, f) + 18
		ws = append(ws, lw)
		total += lw
	}
	if total > w*0.62 {
		return nil, nil, 0 // too narrow: the chips still work, the switch hides
	}
	cx := x + w - total
	ops := []Op{{Kind: OpRoundRect, X: cx, Y: y, W: total, H: h, Radius: h / 2, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}
	var hits []Hit
	px := cx + 2
	for i, l := range labels {
		sel := strings.EqualFold(vals[i], b.IntelPrefs.Mode)
		col := T.Text2
		if sel {
			ops = append(ops, Op{Kind: OpRoundRect, X: px, Y: y + 2, W: ws[i], H: h - 4, Radius: (h - 4) / 2, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.45)})
			col = T.Text
		}
		ops = append(ops, Op{Kind: OpText, X: px + 9, Y: y + (h-lineH(f))/2, Text: l, Font: f, Color: col})
		tip := "Only " + l + " advice"
		if vals[i] == "" {
			tip = "Every mode"
		}
		hits = append(hits, Hit{X: px, Y: y, W: ws[i], H: h, Action: ActIntelMode, Index: i, URL: vals[i], Tip: tip, Key: true})
		px += ws[i]
	}
	return ops, hits, total
}

// intelRow: one answer. Relative coordinates; the caller offsets them.
func intelRow(m Measurer, b briefing.Briefing, mb briefing.MetaBrief, r briefing.IntelRow, t catalog.Topic, st UIState, w float64, now time.Time) ([]Op, float64, Hit) {
	T := Theme
	var ops []Op
	y := 0.0
	bold := Font{Size: FontBody.Size, Line: FontBody.Line, Weight: 600}
	if r.Pick != nil {
		p := *r.Pick
		cops, cw := chipOp(m, 0, y, strings.ToUpper(briefing.EvidenceLabel(p.Evidence)), evColor(p.Evidence), T.CardBg)
		ops = append(ops, cops...)
		name := p.Name
		if p.UseCase != "" {
			name += " · " + p.UseCase
		}
		for _, ln := range Wrap(m, name, bold, w-cw-10, 1) {
			ops = append(ops, Op{Kind: OpText, X: cw + 10, Y: y, Text: ln, Font: bold, Color: T.Text})
		}
		y += lineH(bold) + 2
		if p.Why != "" {
			for _, ln := range Wrap(m, p.Why, FontSmall, w, 2) {
				ops = append(ops, Op{Kind: OpText, X: 0, Y: y, Text: ln, Font: FontSmall, Color: T.Text})
				y += lineH(FontSmall)
			}
		}
		meta := p.Source
		if p.Sample != "" {
			meta = p.Sample
		}
		ops = append(ops, Op{Kind: OpText, X: 0, Y: y + 2, Text: meta + " · " + pickCTA(p), Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 2
		return ops, y, Hit{Action: ActBuild, Index: r.Index, InContent: true, Tip: pickCTA(p), Key: true}
	}
	s := *r.Story
	// Changes lead with the change ("Buffed: …"); a guide leads with what it
	// answers (its headline), then the facts it gives (a hidden spoiler's
	// lines are already neutral).
	text := s.Line()
	guide := t.Kind != "patch" && t.Kind != "meta" && len(s.Loadout) == 0
	if guide {
		text = s.Title
	}
	tx := 0.0
	if r.Established {
		cops, cw := chipOp(m, 0, y, "ESTABLISHED", T.Text2, T.CardBg)
		ops = append(ops, cops...)
		tx = cw + 8
	} else if (s.Fresh || (!s.Earlier && !s.Older)) && !b.IsViewed(s) {
		// Read stories lose NEW (founder, 2026-12-14: "when I scroll
		// through and see it, the new things should no longer have the new
		// bubble by it when I click it").
		cops, cw := chipOp(m, 0, y, "NEW", T.Success, T.CardBg)
		ops = append(ops, cops...)
		tx = cw + 8
	}
	for i, ln := range Wrap(m, text, bold, w-tx, 2) {
		x := tx
		if i > 0 {
			x = 0
		}
		ops = append(ops, Op{Kind: OpText, X: x, Y: y, Text: ln, Font: bold, Color: T.Text})
		y += lineH(bold)
	}
	// The answer's parts: the configuration, or the changes, at a glance.
	var parts []string
	var marks []string
	if len(s.Loadout) > 0 {
		for _, sl := range s.Loadout {
			parts = append(parts, sl.Name+": "+sl.Value)
			marks = append(marks, "")
			if len(parts) == 4 {
				break
			}
		}
	} else if s.Unmasked == nil {
		// Complete lines first: a line the source cut off ("…") only when
		// nothing whole is left (audit 2026-12-14, rule 4).
		facts := append([]intel.Fact(nil), s.Facts...)
		sort.SliceStable(facts, func(i, j int) bool {
			return !strings.HasSuffix(facts[i].Text, "…") && strings.HasSuffix(facts[j].Text, "…")
		})
		for _, f := range facts {
			if f.Text == text || len(parts) == 3 {
				continue
			}
			parts = append(parts, f.Text)
			marks = append(marks, f.Kind)
		}
		if guide {
			for _, h := range s.Highlights {
				if len(parts) == 2 {
					break
				}
				dup := false
				for _, p := range parts {
					dup = dup || p == h
				}
				if !dup && h != text && !intel.JunkLine(h) {
					parts = append(parts, "• "+h)
					marks = append(marks, "")
				}
			}
		}
	}
	for i, p := range parts {
		x := 0.0
		if mk, mc := factMark(marks[i]); marks[i] != "" && mk != "" {
			ops = append(ops, Op{Kind: OpText, X: 0, Y: y, Text: mk, Font: FontSmall, Color: mc})
			x = 16
		}
		for _, ln := range Wrap(m, p, FontSmall, w-x, 2) {
			ops = append(ops, Op{Kind: OpText, X: x, Y: y, Text: ln, Font: FontSmall, Color: T.Text})
			y += lineH(FontSmall)
		}
	}
	meta := s.Source
	if !s.Published.IsZero() {
		meta += " · " + briefing.Ago(s.Published, now)
	}
	if len(s.Modes) == 1 {
		meta += " · " + s.Modes[0]
	}
	ops = append(ops, Op{Kind: OpText, X: 0, Y: y + 2, Text: meta, Font: FontSmall, Color: T.Text2})
	if len(s.Loadout) > 0 && !r.Established && !BuildLabArchived {
		// Discover → Build Lab (founder, 2026-12-12): customize it.
		lbl := "Open in Build Lab →"
		lw := m.Width(lbl, FontSmallB)
		ops = append(ops, Op{Kind: OpText, X: w - lw, Y: y + 2, Text: lbl, Font: FontSmallB, Color: T.AccentSoft})
		ops = append(ops, Op{Kind: OpEdit, X: w - lw - 4, Y: y - 2, W: -1, H: 24, Text: fmt.Sprintf("lab:%d", r.Index)}) // marker for the hit below
	}
	y += lineH(FontSmall) + 2
	_ = mb
	return ops, y, Hit{Action: ActOpen, Index: r.Index, InContent: true, Tip: "Read it in AFKed", Key: true}
}

// intelHasPicks: the module already shows the published builds, so the
// separate Top picks module would repeat them.
func intelHasPicks(b briefing.Briefing, now time.Time) bool {
	for _, t := range b.IntelTopics(nil, b.IntelPrefs.Mode, now) {
		for _, r := range t.Rows {
			if r.Pick != nil {
				return true
			}
		}
	}
	return false
}

// titleChips: a hub's titles as toggles (audit 2026-12-14 P0-3: "filter
// offers titles (BO7 / MW4 / Warzone / BO6)", not modes). Lit: the titles
// in effect (yours, else what the install plays); none lit = every title.
// titleBar: the title choice on its own row, under the page heading
// (QA v0.94.3: Call of Duty's BO7 / WZ / MW4 / BO6 / CDL buttons were only
// on the "For Call of Duty" card, which a title choice can empty; they
// belong on the briefing and on Watch). Zero height for games without a
// title choice.
func titleBar(m Measurer, b briefing.Briefing, w float64) ([]Op, float64, []Hit) {
	if b.Intel == nil || b.Intel.Pins == nil || !b.Intel.Pins.Filter {
		return nil, 0, nil
	}
	ops, hits, total := titleChipsMax(m, b, 0, 0, w, 0.82)
	if total == 0 {
		return nil, 0, nil
	}
	lbl := "All titles"
	if len(b.Titles) > 0 {
		lbl = "Showing " + strings.Join(b.Titles, ", ")
	}
	ops = append(ops, Op{Kind: OpText, X: 2, Y: (26 - lineH(FontSmall)) / 2, Text: line1(m, lbl, FontSmall, w-total-12), Font: FontSmall, Color: Theme.Text2})
	return ops, 26, hits
}

func titleChipsMax(m Measurer, b briefing.Briefing, x, y, w, maxFrac float64) ([]Op, []Hit, float64) {
	T := Theme
	f := FontSmallB
	h := 26.0
	ps := b.Intel.Pins
	on := map[string]bool{}
	for _, t := range b.Titles {
		on[strings.ToLower(t)] = true
	}
	short := ps.Short
	// The install's own titles first (content audit 2026-12-14 §1).
	vals := append([]string{}, b.TitleFirst...)
	for _, v := range ps.Values {
		dup := false
		for _, f := range vals {
			dup = dup || f == v
		}
		if !dup {
			vals = append(vals, v)
		}
	}
	var ws []float64
	total := 4.0
	for _, v := range vals {
		lw := m.Width(short(v), f) + 18
		ws = append(ws, lw)
		total += lw
	}
	if total > w*maxFrac {
		return nil, nil, 0
	}
	cx := x + w - total
	ops := []Op{{Kind: OpRoundRect, X: cx, Y: y, W: total, H: h, Radius: h / 2, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}
	var hits []Hit
	px := cx + 2
	for i, v := range vals {
		col := T.Text3
		if on[strings.ToLower(v)] || len(on) == 0 {
			ops = append(ops, Op{Kind: OpRoundRect, X: px, Y: y + 2, W: ws[i], H: h - 4, Radius: (h - 4) / 2, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.45)})
			col = T.Text
		}
		ops = append(ops, Op{Kind: OpText, X: px + 9, Y: y + (h-lineH(f))/2, Text: short(v), Font: f, Color: col})
		tip := "Show " + v + " news"
		if on[strings.ToLower(v)] {
			tip = "Hide " + v + " news"
		}
		hits = append(hits, Hit{X: px, Y: y, W: ws[i], H: h, Action: ActIntelPin, URL: v, Tip: tip, Key: true})
		px += ws[i]
	}
	return ops, hits, total
}
