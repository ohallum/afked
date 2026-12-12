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
	// Raids: read every raid zone of the expansion (all but Zone) instead
	// of Zone itself.
	Raids     bool
	Expansion int
	Window    string       // describes the samples ("level-60 dungeon logs")
	Endgame   map[int]bool // encounter IDs that count (empty: all)
}

var editions = []Edition{
	{Key: "bnet-wow@forever", Name: "WoW Forever", Host: "www.warcraftlogs.com", Zone: 3000, MinItemLvl: 55, MaxFights: 600, FromReports: true,
		// Level-60 dungeons (Archon's "Endgame Dungeons").
		// Logs use the 6xxxx encounter variants (UBRS 60255), the zone list 1xxxx.
		Endgame: endgameIDs(10230, 10250, 10255, 10239, 10236, 10235, 10289, 10329), Window: "level-60 dungeon logs"},
	// Raids (open since 2026-12-09: Barrow Deeps, Hyjal Summit, Onyxia's
	// Lair): what top raiders wear = BiS as worn. Zones discovered from the
	// Forever expansion (3001), every zone but the dungeon zone.
	{Key: "bnet-wow@forever:raid", Name: "WoW Forever raids", Host: "www.warcraftlogs.com", Zone: 3000, Raids: true, Expansion: 3001, MinItemLvl: 55, MaxFights: 400, FromReports: true, Window: "raid logs"},
}

// PreRaidKey: Forever's pre-raid snapshot, built from dungeon samples seen
// before raids opened and then kept (frozen) once those samples age out.
const (
	PreRaidKey  = "bnet-wow@forever:preraid"
	RaidsOpened = "2026-12-09"
)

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
	Players   int        `json:"players,omitempty"` // players pooled over the window
	Specs     []BuildOut `json:"specs"`
	// Thin: specs seen but with too few players to publish a build yet.
	Thin []ThinSpec `json:"thin,omitempty"`
	// Gear: most-worn item per slot for every spec with MinGearSample
	// players (Build Lab's gear lists).
	Gear []GearOut `json:"gear,omitempty"`
}

// GearOut is one spec's most-worn item per slot.
type GearOut struct {
	Class   string     `json:"class"`
	Spec    string     `json:"spec"`
	Role    string     `json:"role"`
	Sample  int        `json:"sample"`
	Gear    []SlotPick `json:"gear"`
	Enchant []SlotPick `json:"enchants,omitempty"`
}

// ThinSpec is a spec seen in logs with fewer than MinSample players.
type ThinSpec struct {
	Class  string `json:"class"`
	Spec   string `json:"spec"`
	Sample int    `json:"sample"`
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
		} else {
			file[ed.Key] = eo
		}
		if ed.Key == "bnet-wow@forever" {
			if pr, ok := preRaid(ed); ok {
				file[PreRaidKey] = pr
			}
		}
	}
	b, _ := json.MarshalIndent(file, "", " ")
	return os.WriteFile(out, append(b, '\n'), 0o644)
}

func buildEdition(ed Edition, tok string) (EditionOut, error) {
	zones := []int{ed.Zone}
	if ed.Raids {
		zs, err := raidZones(ed, tok)
		if err != nil || len(zs) == 0 {
			return EditionOut{}, fmt.Errorf("raid zones: %v (%d found)", err, len(zs))
		}
		zones = zs
	}
	b, err := gql(ed.Host, tok, `query($z:Int!){ worldData { zone(id:$z) { name encounters { id name } } } }`, map[string]any{"z": zones[0]})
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
	for _, zone := range zones {
		if !ed.FromReports {
			break
		}
		for page := 1; page <= 30 && len(fights) < ed.MaxFights; page++ {
			points(ed.Host, tok)
			b, err := gql(ed.Host, tok, `query($z:Int!,$p:Int!){ reportData { reports(zoneID:$z, limit:100, page:$p) { has_more_pages data { code fights(killType: Kills) { id encounterID } } } } }`, map[string]any{"z": zone, "p": page})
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
	var fresh []Sample
	used := 0
	today := time.Now().UTC().Format("2006-01-02")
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
				spec := p.Icon
				if i := strings.IndexByte(spec, '-'); i > 0 {
					spec = spec[i+1:]
				}
				smp := Sample{Key: playerKey(p.Name, p.Server, p.Type), Class: p.Type, Spec: spec, Role: role, Seen: today,
					Log: fmt.Sprintf("https://forever.warcraftlogs.com/reports/%s#fight=%d", f.code, f.id)}
				for _, t := range p.CombatantInfo.TalentTree {
					smp.Talents = append(smp.Talents, talentPick{t.ID, t.Rank})
				}
				for _, g := range p.CombatantInfo.Gear {
					if g.Name != "" && g.ID != 0 {
						smp.Gear = append(smp.Gear, SampleItem{Slot: g.Slot, Name: g.Name, ID: g.ID, Ench: g.PermanentEnchantName})
					}
				}
				fresh = append(fresh, smp)
			}
		}
	}
	// Founder 2026-12-09 ("not seeing the other class builds"): one week of
	// public logs gave only 3 specs with enough players. Players are pooled
	// over a rolling window (newest sample per player), stored without names.
	store := loadSamples(samplesPath(ed))
	pooled := mergeSamples(store, fresh, time.Now().UTC(), SampleWindowDays)
	if err := saveSamples(samplesPath(ed), pooled); err != nil {
		fmt.Fprintf(os.Stderr, "samples: %v\n", err)
	}
	window := fmt.Sprintf("%s, last %d days", ed.Window, SampleWindowDays)
	if !ed.FromReports {
		window = "top-ranked recent logs"
	}
	eo := aggregate(ed, pooled, window, used)
	if len(eo.Specs) == 0 {
		return eo, fmt.Errorf("no spec with enough samples (%d fights read, %d players pooled)", used, len(pooled))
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

// raidZones: the expansion's zones other than the dungeon zone, not frozen.
func raidZones(ed Edition, tok string) ([]int, error) {
	b, err := gql(ed.Host, tok, `query($x:Int!){ worldData { expansion(id:$x) { zones { id name frozen } } } }`, map[string]any{"x": ed.Expansion})
	if err != nil {
		return nil, err
	}
	var r struct {
		Data struct {
			WorldData struct {
				Expansion struct {
					Zones []struct {
						ID     int
						Name   string
						Frozen bool
					}
				}
			}
		}
	}
	json.Unmarshal(b, &r)
	var out []int
	for _, z := range r.Data.WorldData.Expansion.Zones {
		if z.ID != ed.Zone && !z.Frozen {
			fmt.Fprintf(os.Stderr, "raid zone %d %s\n", z.ID, z.Name)
			out = append(out, z.ID)
		}
	}
	return out, nil
}

// preRaid: the dungeon samples seen before raids opened. ok=false when none
// remain (the previous snapshot is kept).
func preRaid(ed Edition) (EditionOut, bool) {
	var before []Sample
	for _, s := range loadSamples(samplesPath(ed)) {
		if s.Seen <= RaidsOpened {
			before = append(before, s)
		}
	}
	if len(before) == 0 {
		return EditionOut{}, false
	}
	pr := Edition{Key: PreRaidKey, Name: "WoW Forever pre-raid", Window: "level-60 dungeon logs before raids opened"}
	eo := aggregate(pr, before, "level-60 dungeon logs before raids opened ("+RaidsOpened+")", 0)
	return eo, len(eo.Gear) > 0
}

// writePreRaid rebuilds only the pre-raid snapshot in an existing file.
func writePreRaid(out string) error {
	file := map[string]EditionOut{}
	if b, err := os.ReadFile(out); err == nil {
		json.Unmarshal(b, &file)
	}
	pr, ok := preRaid(editions[0])
	if !ok {
		return fmt.Errorf("no pre-raid samples")
	}
	file[PreRaidKey] = pr
	b, _ := json.MarshalIndent(file, "", " ")
	return os.WriteFile(out, append(b, '\n'), 0o644)
}
