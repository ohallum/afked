package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/buildlab"
)

// build turns Blizzard's talent-tree responses into AFKed's compact file
// (buildlab.RetailData): nodes once in a dictionary, specs referencing them.
func build(index map[string]any, get func(string, any) error) (*buildlab.RetailData, error) {
	d := &buildlab.RetailData{
		Source:  buildlab.RetailSource,
		Fetched: time.Now().UTC().Format(time.RFC3339),
		Budget:  buildlab.RetailBudget,
		Nodes:   map[int]*buildlab.RNode{},
	}
	specs, _ := index["spec_talent_trees"].([]any)
	if len(specs) == 0 {
		return nil, fmt.Errorf("index has no spec trees")
	}
	reBuild := regexp.MustCompile(`namespace=static-([0-9._]+)-`)
	for _, sp := range specs {
		href := str(dig(sp, "key", "href"))
		if m := reBuild.FindStringSubmatch(href); m != nil {
			d.GameBuild = m[1]
		}
		var t map[string]any
		if err := get(href, &t); err != nil {
			return nil, err
		}
		s := buildlab.RSpec{
			ID:      num(dig(t, "playable_specialization", "id")),
			Name:    loc(dig(t, "playable_specialization", "name")),
			ClassID: num(dig(t, "playable_class", "id")),
			Class:   loc(dig(t, "playable_class", "name")),
			Tree:    num(t["id"]),
		}
		if s.ID == 0 || s.Name == "" {
			continue
		}
		s.ClassNodes = nodes(d, t["class_talent_nodes"])
		s.SpecNodes = nodes(d, t["spec_talent_nodes"])
		for _, h := range list(t["hero_talent_trees"]) {
			s.Hero = append(s.Hero, buildlab.RHero{ID: num(dig(h, "id")), Name: loc(dig(h, "name")), Nodes: nodes(d, dig(h, "hero_talent_nodes"))})
		}
		for _, r := range list(t["restriction_lines"]) {
			tree := "spec"
			if b, _ := dig(r, "is_for_class").(bool); b {
				tree = "class"
			}
			s.Gates = append(s.Gates, buildlab.RGate{Tree: tree, Row: num(dig(r, "restricted_row")), Points: num(dig(r, "required_points"))})
		}
		d.Specs = append(d.Specs, s)
	}
	sort.Slice(d.Specs, func(i, j int) bool {
		if d.Specs[i].Class != d.Specs[j].Class {
			return d.Specs[i].Class < d.Specs[j].Class
		}
		return d.Specs[i].Name < d.Specs[j].Name
	})
	// Fill nodes the spec view returned without tooltips (some choice
	// nodes) from the class trees.
	missing := 0
	for _, n := range d.Nodes {
		if len(n.Opts) == 0 {
			missing++
		}
	}
	if missing > 0 {
		for _, ct := range list(index["class_talent_trees"]) {
			var t map[string]any
			if err := get(str(dig(ct, "key", "href")), &t); err != nil {
				continue
			}
			for _, k := range []string{"class_talent_nodes", "talent_nodes", "spec_talent_nodes"} {
				for _, raw := range list(t[k]) {
					id := num(dig(raw, "id"))
					if n := d.Nodes[id]; n != nil && len(n.Opts) == 0 {
						full := node(raw)
						n.Opts = full.Opts
					}
				}
			}
		}
	}
	d.Normalize() // hero nodes out of the spec lists; hero entry nodes granted
	if err := buildlab.CheckRetail(d); err != nil {
		return nil, err
	}
	return d, nil
}

func nodes(d *buildlab.RetailData, v any) []int {
	var ids []int
	for _, raw := range list(v) {
		n := node(raw)
		if n.ID == 0 {
			continue
		}
		if old := d.Nodes[n.ID]; old == nil || len(old.Opts) < len(n.Opts) {
			d.Nodes[n.ID] = n
		}
		ids = append(ids, n.ID)
	}
	return ids
}

func node(raw any) *buildlab.RNode {
	n := &buildlab.RNode{
		ID: num(dig(raw, "id")), Row: num(dig(raw, "display_row")), Col: num(dig(raw, "display_col")),
		X: num(dig(raw, "raw_position_x")), Y: num(dig(raw, "raw_position_y")),
		Type: str(dig(raw, "node_type", "type")), Free: num(dig(raw, "default_points")),
	}
	for _, u := range list(dig(raw, "unlocks")) {
		n.Unlocks = append(n.Unlocks, num(u))
	}
	for _, u := range list(dig(raw, "locked_by")) {
		n.After = append(n.After, num(u))
	}
	ranks := list(dig(raw, "ranks"))
	n.Max = len(ranks)
	for ri, r := range ranks {
		tips := []any{}
		if tt := dig(r, "tooltip"); tt != nil {
			tips = append(tips, tt)
		}
		tips = append(tips, list(dig(r, "choice_of_tooltips"))...)
		for oi, tt := range tips {
			if oi >= len(n.Opts) {
				n.Opts = append(n.Opts, buildlab.ROpt{
					Talent: num(dig(tt, "talent", "id")),
					Name:   loc(dig(tt, "talent", "name")),
					Spell:  num(dig(tt, "spell_tooltip", "spell", "id")),
					Cast:   loc(dig(tt, "spell_tooltip", "cast_time")),
				})
			}
			o := &n.Opts[oi]
			for len(o.Desc) < ri {
				o.Desc = append(o.Desc, "")
			}
			o.Desc = append(o.Desc, strings.TrimSpace(loc(dig(tt, "spell_tooltip", "description"))))
			if o.Name == "" {
				o.Name = loc(dig(tt, "spell_tooltip", "spell", "name"))
			}
		}
	}
	if n.Max == 0 {
		n.Max = 1
	}
	return n
}

// JSON helpers.
func dig(v any, path ...string) any {
	for _, k := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	return v
}

func list(v any) []any { l, _ := v.([]any); return l }

func str(v any) string { s, _ := v.(string); return s }

func num(v any) int { f, _ := v.(float64); return int(f) }

// loc: a plain string (locale requested) or a map of locales.
func loc(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case map[string]any:
		if s, ok := x["en_US"].(string); ok {
			return s
		}
	}
	return ""
}
