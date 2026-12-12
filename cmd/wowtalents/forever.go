package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/buildlab"
)

// buildForever: WoW Forever's three trees per class from the static-forever
// namespace (spec trees carry the nodes; classes group them).
func buildForever(index map[string]any, get func(string, any) error) (*buildlab.ClassicData, error) {
	d := &buildlab.ClassicData{Source: buildlab.ForeverSource, Fetched: time.Now().UTC().Format(time.RFC3339), Nodes: map[int]*buildlab.RNode{}}
	reBuild := regexp.MustCompile(`namespace=static-([0-9._]+)-`)
	byClass := map[int]*buildlab.CClass{}
	for _, sp := range list(index["spec_talent_trees"]) {
		href := str(dig(sp, "key", "href"))
		if m := reBuild.FindStringSubmatch(href); m != nil {
			d.GameBuild = m[1]
		}
		var t map[string]any
		if err := get(href, &t); err != nil {
			return nil, err
		}
		cid := num(dig(t, "playable_class", "id"))
		c := byClass[cid]
		if c == nil {
			c = &buildlab.CClass{ID: cid, Name: loc(dig(t, "playable_class", "name"))}
			byClass[cid] = c
		}
		tr := buildlab.CTree{ID: num(t["id"]), Name: loc(dig(t, "playable_specialization", "name")), Spec: num(dig(t, "playable_specialization", "id"))}
		for _, raw := range list(t["spec_talent_nodes"]) {
			n := node(raw)
			if n.ID == 0 || len(n.Opts) == 0 {
				continue
			}
			d.Nodes[n.ID] = n
			tr.Nodes = append(tr.Nodes, n.ID)
		}
		c.Trees = append(c.Trees, tr)
	}
	for _, c := range byClass {
		d.Classes = append(d.Classes, *c)
	}
	d.Normalize() // trees left to right, as in the game
	// Icons: each talent's spell icon from the API's media endpoint.
	icons, misses := 0, 0
	for _, n := range d.Nodes {
		for i := range n.Opts {
			o := &n.Opts[i]
			if o.Spell == 0 {
				continue
			}
			var m map[string]any
			if err := get(fmt.Sprintf("/data/wow/media/spell/%d", o.Spell), &m); err != nil {
				misses++
				continue
			}
			for _, a := range list(m["assets"]) {
				if str(dig(a, "key")) == "icon" {
					if u := str(dig(a, "value")); strings.HasPrefix(u, "https://render.worldofwarcraft.com/") {
						o.Icon = u
						icons++
					}
				}
			}
		}
	}
	fmt.Printf("forever: %d icons (%d not found)\n", icons, misses)
	sort.Slice(d.Classes, func(i, j int) bool { return d.Classes[i].Name < d.Classes[j].Name })
	if err := buildlab.CheckClassic(d); err != nil {
		return nil, err
	}
	fmt.Printf("forever: %d classes, %d talents (build %s)\n", len(d.Classes), len(d.Nodes), d.GameBuild)
	return d, nil
}
