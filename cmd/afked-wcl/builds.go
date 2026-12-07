package main

// Weekly class-build job (WoW Forever first). Reads top Warcraft Logs
// rankings for the edition's endgame encounters, opens each sampled fight
// once (all five players' talents and gear come back together), groups
// identical talent builds per class/spec and counts gear and enchants by
// slot. Output: a small static JSON published on afked.ai; players' PCs
// read that file, never Warcraft Logs. Budget: stays under the hourly
// points limit (waits for the next hour when needed).

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Edition describes one game edition's encounters on Warcraft Logs.
type Edition struct {
	Key        string // catalog key, e.g. "bnet-wow@forever"
	Name       string
	Host       string
	Zone       int
	MinItemLvl int // endgame filter
	MaxFights  int
	// FromReports: sample recent public logs for the zone (Forever has no
	// public rankings in the API yet).
	FromReports bool
	Endgame     map[int]bool // encounter IDs that count (empty: all)
}

var editions = []Edition{
	{Key: "bnet-wow@forever", Name: "WoW Forever", Host: "www.warcraftlogs.com", Zone: 3000, MinItemLvl: 55, MaxFights: 220, FromReports: true,
		// Level-60 dungeons (Archon's "Endgame Dungeons").
		// Logs use the 6xxxx encounter variants (UBRS 60255), the zone list 1xxxx.
		Endgame: endgameIDs(10230, 10250, 10255, 10239, 10236, 10235, 10289, 10329)},
}

type talentPick struct {
	ID   int `json:"id"`
	Rank int `json:"rank"`
}

// BuildOut is one class/spec's result.
type BuildOut struct {
	Class   string       `json:"class"`
	Spec    string       `json:"spec"`
	Role    string       `json:"role"`
	Sample  int          `json:"sample"`  // players seen with this spec
	Share   float64      `json:"share"`   // % using the most common build
	Points  int          `json:"points"`  // talent points spent in that build
	TopLog  string       `json:"topLog"`  // a top fight using that build
	Talents []talentPick `json:"talents"` // the build (named once tree data is wired)
	Gear    []SlotPick   `json:"gear"`
	Enchant []SlotPick   `json:"enchants"`
}

// SlotPick is the most used item (or enchant) in a slot.
type SlotPick struct {
	Slot  string  `json:"slot"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
	ID    int     `json:"id,omitempty"`
}

// EditionOut is the published file's per-edition block.
type EditionOut struct {
	Edition   string     `json:"edition"`
	Source    string     `json:"source"`
	SourceURL string     `json:"sourceUrl"`
	Window    string     `json:"window"`
	Generated time.Time  `json:"generated"`
	Fights    int        `json:"fights"`
	Specs     []BuildOut `json:"specs"`
}

var slotNames = []string{"Head", "Neck", "Shoulder", "Shirt", "Chest", "Waist", "Legs", "Feet", "Wrist", "Hands", "Ring 1", "Ring 2", "Trinket 1", "Trinket 2", "Back", "Main hand", "Off hand", "Ranged", "Tabard"}

type player struct {
	Server        string `json:"server"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	Icon          string `json:"icon"`
	MaxItemLevel  int    `json:"maxItemLevel"`
	CombatantInfo struct {
		TalentTree []struct {
			ID   int `json:"id"`
			Rank int `json:"rank"`
		} `json:"talentTree"`
		Gear []struct {
			ID                   int    `json:"id"`
			Slot                 int    `json:"slot"`
			Name                 string `json:"name"`
			PermanentEnchantName string `json:"permanentEnchantName"`
		} `json:"gear"`
	} `json:"combatantInfo"`
}

func points(host, tok string) float64 {
	b, err := gql(host, tok, `{ rateLimitData { limitPerHour pointsSpentThisHour pointsResetIn } }`, nil)
	if err != nil {
		return 0
	}
	var r struct {
		Data struct {
			RateLimitData struct {
				LimitPerHour        float64
				PointsSpentThisHour float64
				PointsResetIn       float64
			}
		}
	}
	json.Unmarshal(b, &r)
	rl := r.Data.RateLimitData
	if rl.LimitPerHour > 0 && rl.PointsSpentThisHour > rl.LimitPerHour*0.9 {
		wait := time.Duration(rl.PointsResetIn+5) * time.Second
		fmt.Fprintf(os.Stderr, "rate budget: waiting %s\n", wait)
		time.Sleep(wait)
	}
	return rl.PointsSpentThisHour
}

func runBuilds(out string) error {
	tok, err := token("www.warcraftlogs.com")
	if err != nil {
		return err
	}
	file := map[string]EditionOut{}
	if b, err := os.ReadFile(out); err == nil {
		json.Unmarshal(b, &file)
	}
	for _, ed := range editions {
		eo, err := buildEdition(ed, tok)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v (keeping the previous data)\n", ed.Key, err)
			continue
		}
		file[ed.Key] = eo
	}
	b, _ := json.MarshalIndent(file, "", " ")
	return os.WriteFile(out, append(b, '\n'), 0o644)
}

func buildEdition(ed Edition, tok string) (EditionOut, error) {
	b, err := gql(ed.Host, tok, `query($z:Int!){ worldData { zone(id:$z) { name encounters { id name } } } }`, map[string]any{"z": ed.Zone})
	if err != nil {
		return EditionOut{}, err
	}
	var z struct {
		Data struct {
			WorldData struct {
				Zone struct {
					Encounters []struct {
						ID   int
						Name string
					}
				}
			}
		}
	}
	json.Unmarshal(b, &z)
	encs := z.Data.WorldData.Zone.Encounters
	if len(encs) == 0 {
		return EditionOut{}, fmt.Errorf("zone %d: no encounters", ed.Zone)
	}
	type fight struct {
		code string
		id   int
		ids  []int // FromReports: all endgame kills in the report
	}
	var fights []fight
	seen := map[string]bool{}
	if ed.FromReports {
		for page := 1; page <= 6 && len(fights) < ed.MaxFights; page++ {
			points(ed.Host, tok)
			b, err := gql(ed.Host, tok, `query($z:Int!,$p:Int!){ reportData { reports(zoneID:$z, limit:100, page:$p) { has_more_pages data { code fights(killType: Kills) { id encounterID } } } } }`, map[string]any{"z": ed.Zone, "p": page})
			if err != nil {
				fmt.Fprintf(os.Stderr, "reports page %d: %v %s\n", page, err, trunc(string(b), 300))
				break
			}
			var rp struct {
				Data struct {
					ReportData struct {
						Reports struct {
							HasMorePages bool `json:"has_more_pages"`
							Data         []struct {
								Code   string
								Fights []struct {
									ID          int
									EncounterID int
								}
							}
						}
					}
				}
			}
			json.Unmarshal(b, &rp)
			if page == 1 {
				fmt.Fprintf(os.Stderr, "reports page 1: %d reports %s\n", len(rp.Data.ReportData.Reports.Data), trunc(string(b), 300))
			}
			for _, r := range rp.Data.ReportData.Reports.Data {
				var ids []int
				for _, f := range r.Fights {
					if len(ed.Endgame) == 0 || ed.Endgame[f.EncounterID] {
						ids = append(ids, f.ID)
					}
				}
				if len(ids) > 0 && !seen[r.Code] {
					seen[r.Code] = true
					fights = append(fights, fight{code: r.Code, id: ids[0], ids: ids})
				}
			}
			if !rp.Data.ReportData.Reports.HasMorePages {
				break
			}
		}
	}
	classes := []string{"Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock", "Druid"}
	per := ed.MaxFights/(len(classes)*len(encs)) + 1
	if ed.FromReports {
		classes = nil // fights come from recent public reports (above)
	}
	for _, cl := range classes {
		for _, e := range encs {
			points(ed.Host, tok)
			b, err := gql(ed.Host, tok, `query($e:Int!,$c:String!){ worldData { encounter(id:$e) { characterRankings(className:$c, page:1) } } }`, map[string]any{"e": e.ID, "c": cl})
			if err != nil {
				fmt.Fprintf(os.Stderr, "rankings %s %s: %v %s\n", cl, e.Name, err, trunc(string(b), 300))
				continue
			}
			if debugN < 3 {
				debugN++
				fmt.Fprintf(os.Stderr, "rankings %s %s: %s\n", cl, e.Name, trunc(string(b), 600))
			}
			var rk struct {
				Data struct {
					WorldData struct {
						Encounter struct {
							CharacterRankings struct {
								Rankings []struct {
									Report struct {
										Code    string
										FightID int
									}
								}
							}
						}
					}
				}
			}
			json.Unmarshal(b, &rk)
			n := 0
			for _, r := range rk.Data.WorldData.Encounter.CharacterRankings.Rankings {
				k := fmt.Sprintf("%s#%d", r.Report.Code, r.Report.FightID)
				if r.Report.Code == "" || seen[k] {
					continue
				}
				seen[k] = true
				fights = append(fights, fight{code: r.Report.Code, id: r.Report.FightID})
				if n++; n >= per {
					break
				}
			}
		}
	}
	if len(fights) > ed.MaxFights {
		fights = fights[:ed.MaxFights]
	}
	type acc struct {
		class, spec, role string
		builds            map[string]int
		buildTal          map[string][]talentPick
		buildLog          map[string]string
		gear              map[int]map[string]int
		gearID            map[string]int
		ench              map[int]map[string]int
		n                 int
	}
	specs := map[string]*acc{}
	used := 0
	players := map[string]bool{} // each player counts once (no single logger dominates)
	for _, f := range fights {
		points(ed.Host, tok)
		ids := f.ids
		if len(ids) == 0 {
			ids = []int{f.id}
		}
		b, err := gql(ed.Host, tok, `query($c:String!,$f:[Int]!){ reportData { report(code:$c) { playerDetails(fightIDs:$f, includeCombatantInfo:true) } } }`, map[string]any{"c": f.code, "f": ids})
		if err != nil {
			continue
		}
		var pd struct {
			Data struct {
				ReportData struct {
					Report struct {
						PlayerDetails struct {
							Data struct {
								PlayerDetails map[string][]player
							}
						}
					}
				}
			}
		}
		if json.Unmarshal(b, &pd) != nil {
			continue
		}
		used++
		for role, ps := range pd.Data.ReportData.Report.PlayerDetails.Data.PlayerDetails {
			for _, p := range ps {
				if p.MaxItemLevel < ed.MinItemLvl || len(p.CombatantInfo.TalentTree) == 0 {
					continue
				}
				if pk := p.Name + "-" + p.Server + "-" + p.Type; players[pk] {
					continue
				} else {
					players[pk] = true
				}
				spec := p.Icon
				if i := strings.IndexByte(spec, '-'); i > 0 {
					spec = spec[i+1:]
				}
				k := p.Type + "/" + spec
				a := specs[k]
				if a == nil {
					a = &acc{class: p.Type, spec: spec, role: role, builds: map[string]int{}, buildTal: map[string][]talentPick{}, buildLog: map[string]string{},
						gear: map[int]map[string]int{}, gearID: map[string]int{}, ench: map[int]map[string]int{}}
					specs[k] = a
				}
				a.n++
				var tp []talentPick
				for _, t := range p.CombatantInfo.TalentTree {
					tp = append(tp, talentPick{t.ID, t.Rank})
				}
				sort.Slice(tp, func(i, j int) bool { return tp[i].ID < tp[j].ID })
				var kb strings.Builder
				for _, t := range tp {
					fmt.Fprintf(&kb, "%d:%d,", t.ID, t.Rank)
				}
				bk := kb.String()
				a.builds[bk]++
				a.buildTal[bk] = tp
				if a.buildLog[bk] == "" {
					a.buildLog[bk] = fmt.Sprintf("https://forever.warcraftlogs.com/reports/%s#fight=%d", f.code, f.id)
				}
				for _, g := range p.CombatantInfo.Gear {
					if g.Name == "" || g.ID == 0 {
						continue
					}
					if a.gear[g.Slot] == nil {
						a.gear[g.Slot] = map[string]int{}
					}
					a.gear[g.Slot][g.Name]++
					a.gearID[g.Name] = g.ID
					if g.PermanentEnchantName != "" {
						if a.ench[g.Slot] == nil {
							a.ench[g.Slot] = map[string]int{}
						}
						a.ench[g.Slot][g.PermanentEnchantName]++
					}
				}
			}
		}
	}
	window := "top-ranked recent logs"
	if ed.FromReports {
		window = "recent level-60 dungeon logs"
	}
	eo := EditionOut{Edition: ed.Name, Source: "Warcraft Logs", SourceURL: "https://forever.warcraftlogs.com", Window: window, Generated: time.Now().UTC(), Fights: used}
	top := func(m map[string]int) (string, int) {
		best, n := "", 0
		for k, v := range m {
			if v > n || (v == n && k < best) {
				best, n = k, v
			}
		}
		return best, n
	}
	for _, a := range specs {
		if a.n < 8 { // §06: insufficient samples are not published
			continue
		}
		bk, bn := top(a.builds)
		pts := 0
		for _, t := range a.buildTal[bk] {
			pts += t.Rank
		}
		bo := BuildOut{Class: a.class, Spec: a.spec, Role: a.role, Sample: a.n, Share: round1(100 * float64(bn) / float64(a.n)), Points: pts, TopLog: a.buildLog[bk], Talents: a.buildTal[bk]}
		for slot := 0; slot < len(slotNames); slot++ {
			if slot == 3 || slot == 18 { // shirt, tabard
				continue
			}
			if m := a.gear[slot]; len(m) > 0 {
				name, n := top(m)
				bo.Gear = append(bo.Gear, SlotPick{Slot: slotNames[slot], Name: name, Share: round1(100 * float64(n) / float64(a.n)), ID: a.gearID[name]})
			}
			if m := a.ench[slot]; len(m) > 0 {
				name, n := top(m)
				bo.Enchant = append(bo.Enchant, SlotPick{Slot: slotNames[slot], Name: name, Share: round1(100 * float64(n) / float64(a.n))})
			}
		}
		eo.Specs = append(eo.Specs, bo)
	}
	sort.Slice(eo.Specs, func(i, j int) bool {
		if eo.Specs[i].Class != eo.Specs[j].Class {
			return eo.Specs[i].Class < eo.Specs[j].Class
		}
		return eo.Specs[i].Spec < eo.Specs[j].Spec
	})
	if len(eo.Specs) == 0 {
		return eo, fmt.Errorf("no spec with enough samples (%d fights read)", used)
	}
	return eo, nil
}

var debugN int

func round1(f float64) float64 { return float64(int(f*10+0.5)) / 10 }

func endgameIDs(ids ...int) map[int]bool {
	m := map[int]bool{}
	for _, id := range ids {
		m[id], m[id+50000] = true, true
	}
	return m
}
