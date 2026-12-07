package sources

// Riot Data Dragon: League of Legends' official static data CDN (no key).
// AFKed uses champion names and square icons to make patch movers
// instantly recognizable (Meta V2 §04). Cached on disk, refreshed weekly
// in the background. Rights: Riot's developer policy for game assets.

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type DataDragon struct {
	Dir      string
	Disabled func(id string) bool

	mu       sync.Mutex
	versions *DataFile
	champs   *DataFile
	ver      string
}

// Asset is a rights-recorded image for a game entity (§04 asset record).
type Asset struct {
	Game, Entity, Kind, URL, Source, Rights, Version string
}

// ChampionIcons returns champion name -> icon URL (nil until cached).
func (d *DataDragon) ChampionIcons() map[string]string {
	d.mu.Lock()
	if d.versions == nil {
		d.versions = &DataFile{ID: "ddragon", URL: "https://ddragon.leagueoflegends.com/api/versions.json", Path: filepath.Join(d.Dir, "ddragon-versions.json"), TTL: 7 * 24 * time.Hour, Disabled: d.Disabled}
	}
	d.mu.Unlock()
	var vs []string
	if json.Unmarshal(d.versions.Bytes(), &vs) != nil || len(vs) == 0 {
		return nil
	}
	ver := vs[0]
	d.mu.Lock()
	if d.champs == nil || d.ver != ver {
		d.ver = ver
		d.champs = &DataFile{ID: "ddragon", URL: "https://ddragon.leagueoflegends.com/cdn/" + ver + "/data/en_US/champion.json", Path: filepath.Join(d.Dir, "ddragon-champions-"+ver+".json"), TTL: 30 * 24 * time.Hour, Disabled: d.Disabled}
	}
	cf := d.champs
	d.mu.Unlock()
	return ParseChampions(cf.Bytes(), ver)
}

// ParseChampions maps champion display names to their icon URLs.
func ParseChampions(data []byte, ver string) map[string]string {
	var c struct {
		Data map[string]struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Image struct {
				Full string `json:"full"`
			} `json:"image"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &c) != nil || len(c.Data) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, ch := range c.Data {
		if ch.Name != "" && ch.Image.Full != "" {
			out[ch.Name] = "https://ddragon.leagueoflegends.com/cdn/" + ver + "/img/champion/" + ch.Image.Full
		}
	}
	return out
}

// EntityIn returns the longest known entity name contained in text
// ("Miss Fortune" before "Fortune"), or "".
func EntityIn(text string, names map[string]string) string {
	if len(names) == 0 {
		return ""
	}
	keys := make([]string, 0, len(names))
	for k := range names {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, k := range keys {
		if i := strings.Index(text, k); i >= 0 {
			end := i + len(k)
			if (i == 0 || !isWordByte(text[i-1])) && (end == len(text) || !isWordByte(text[end])) {
				return k
			}
		}
	}
	return ""
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}
