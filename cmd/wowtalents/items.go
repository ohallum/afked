package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

// Item data for Build Lab's character panel (founder, 2026-12-12: "the
// gear adder exactly like in the game, with the character panel"): every
// item the published top-player gear lists name, with its stats, armor,
// equip effects and icon, from Blizzard's Game Data API (the item and
// item-media endpoints; the same terms and 30-day limit as the talents).

// ItemFile is wow-items-<edition>.json.
type ItemFile struct {
	Source  string          `json:"source"`
	Fetched string          `json:"fetched"`
	Items   map[string]Item `json:"items"`
}

// Item is one item as the game's tooltip shows it.
type Item struct {
	ID       int        `json:"id"`
	Name     string     `json:"name"`
	Quality  string     `json:"quality"` // POOR … LEGENDARY
	Slot     string     `json:"slot"`    // the API's inventory type name ("Head")
	Level    int        `json:"level"`
	ReqLevel int        `json:"reqLevel"`
	Armor    int        `json:"armor,omitempty"`
	Stats    []ItemStat `json:"stats,omitempty"`
	Equips   []string   `json:"equips,omitempty"` // "Equip: Increases damage and healing done by magical spells and effects by up to 12."
	Set      string     `json:"set,omitempty"`
	Icon     string     `json:"icon,omitempty"`
	// Source: where it drops ("Onyxia · Onyxia's Lair"), from the game's
	// own adventure journal (founder, 2026-12-12: "want to see where the
	// gear is from"). Empty when the journal doesn't list it.
	Source string `json:"source,omitempty"`
	// Data: the namespace the item came from when not the edition's own
	// ("static-classic1x-us"): its stats are that edition's.
	Data string `json:"data,omitempty"`
	// Kind: the armor or weapon type ("Cloth", "Plate", "Staff"), so the
	// picker offers only what the class can wear (tester, 2026-12-13).
	Kind string `json:"kind,omitempty"`
}

// ItemStat: "Intellect" +10.
type ItemStat struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type apiItem struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Level         int    `json:"level"`
	RequiredLevel int    `json:"required_level"`
	Quality       struct {
		Type string `json:"type"`
	} `json:"quality"`
	InventoryType struct {
		Name string `json:"name"`
	} `json:"inventory_type"`
	ItemSubclass struct {
		Name string `json:"name"`
	} `json:"item_subclass"`
	PreviewItem struct {
		Armor struct {
			Value int `json:"value"`
		} `json:"armor"`
		Stats []struct {
			Type struct {
				Name string `json:"name"`
			} `json:"type"`
			Value     int  `json:"value"`
			IsNegated bool `json:"is_negated"`
		} `json:"stats"`
		Spells []struct {
			Description string `json:"description"`
		} `json:"spells"`
		Set struct {
			ItemSet struct {
				Name string `json:"name"`
			} `json:"item_set"`
		} `json:"set"`
	} `json:"preview_item"`
}

type apiMedia struct {
	Assets []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"assets"`
}

func writeItems(get func(string, any) error, buildsPath, edition, out string, fallback []string) error {
	raw, err := os.ReadFile(buildsPath)
	if err != nil {
		return err
	}
	var all map[string]struct {
		Specs []struct {
			Gear []struct {
				ID int `json:"id"`
			} `json:"gear"`
		} `json:"specs"`
		Gear []struct {
			Gear []struct {
				ID int `json:"id"`
			} `json:"gear"`
		} `json:"gear"`
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		return err
	}
	ids := map[int]bool{}
	for _, e := range all {
		for _, s := range e.Specs {
			for _, g := range s.Gear {
				if g.ID > 0 {
					ids[g.ID] = true
				}
			}
		}
		for _, g := range e.Gear {
			for _, it := range g.Gear {
				if it.ID > 0 {
					ids[it.ID] = true
				}
			}
		}
	}
	// Every item the adventure journal lists, with its boss and instance:
	// the picker offers all of a slot's loot, not only what top players
	// wear. Skipped (with a note) when the edition has no journal.
	from := journalSources(get, "")
	for _, ns := range fallback {
		if len(from) > 0 {
			break
		}
		from = journalSources(get, ns)
	}
	for id := range from {
		ids[id] = true
	}
	var list []int
	for id := range ids {
		list = append(list, id)
	}
	sort.Ints(list)
	f := ItemFile{Source: "Blizzard Entertainment (World of Warcraft Game Data API, " + map[bool]string{true: "WoW Forever", false: "Retail"}[edition == "forever"] + ")",
		Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]Item{}}
	miss := 0
	for _, id := range list {
		var a apiItem
		data := ""
		err := get(fmt.Sprintf("/data/wow/item/%d", id), &a)
		for _, ns := range fallback {
			if err == nil {
				break
			}
			a = apiItem{}
			if err = get(fmt.Sprintf("/data/wow/item/%d?namespace=%s", id, ns), &a); err == nil {
				data = ns
			}
		}
		if err != nil {
			miss++
			fmt.Printf("item %d not fetched: %v\n", id, err)
			continue
		}
		it := Item{ID: a.ID, Name: a.Name, Quality: a.Quality.Type, Slot: a.InventoryType.Name, Level: a.Level, ReqLevel: a.RequiredLevel,
			Armor: a.PreviewItem.Armor.Value, Set: a.PreviewItem.Set.ItemSet.Name, Source: from[id], Data: data, Kind: a.ItemSubclass.Name}
		for _, st := range a.PreviewItem.Stats {
			if st.IsNegated || st.Type.Name == "" {
				continue
			}
			it.Stats = append(it.Stats, ItemStat{st.Type.Name, st.Value})
		}
		for _, sp := range a.PreviewItem.Spells {
			if sp.Description != "" {
				it.Equips = append(it.Equips, sp.Description)
			}
		}
		var m apiMedia
		mediaPath := fmt.Sprintf("/data/wow/media/item/%d", id)
		if data != "" {
			mediaPath += "?namespace=" + data
		}
		if get(mediaPath, &m) == nil {
			for _, as := range m.Assets {
				if as.Key == "icon" {
					it.Icon = as.Value
				}
			}
		}
		f.Items[strconv.Itoa(id)] = it
	}
	if len(f.Items) == 0 {
		return fmt.Errorf("no items fetched (%d IDs, %d failed)", len(list), miss)
	}
	b, _ := json.MarshalIndent(f, "", " ")
	fmt.Printf("%d items (%d failed)\n", len(f.Items), miss)
	return os.WriteFile(out, b, 0o644)
}

// journalSources: item ID → "Boss · Instance" from the adventure journal
// (journal-instance index → instance → encounter items).
func journalSources(get func(string, any) error, ns string) map[int]string {
	q := ""
	if ns != "" {
		q = "?namespace=" + ns
	}
	out := map[int]string{}
	var idx struct {
		Instances []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"instances"`
	}
	if err := get("/data/wow/journal-instance/index"+q, &idx); err != nil {
		fmt.Printf("journal: not available (%v); items keep no source\n", err)
		return out
	}
	for _, in := range idx.Instances {
		var inst struct {
			Encounters []struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			} `json:"encounters"`
		}
		if get(fmt.Sprintf("/data/wow/journal-instance/%d%s", in.ID, q), &inst) != nil {
			continue
		}
		for _, en := range inst.Encounters {
			var enc struct {
				Items []struct {
					Item struct {
						ID int `json:"id"`
					} `json:"item"`
				} `json:"items"`
			}
			if get(fmt.Sprintf("/data/wow/journal-encounter/%d%s", en.ID, q), &enc) != nil {
				continue
			}
			for _, it := range enc.Items {
				if it.Item.ID > 0 && out[it.Item.ID] == "" {
					out[it.Item.ID] = en.Name + " · " + in.Name
				}
			}
		}
	}
	fmt.Printf("journal %s: %d instances, %d items with a source\n", firstNS(ns), len(idx.Instances), len(out))
	return out
}

func firstNS(ns string) string {
	if ns == "" {
		return "(edition)"
	}
	return ns
}
