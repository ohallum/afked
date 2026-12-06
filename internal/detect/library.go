package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// InstalledGame is a game found in a local launcher library.
type InstalledGame struct {
	Key        string    // stable id, e.g. "steam-730", "epic-Fortnite"
	Name       string    // display name
	Launcher   string    // "steam" | "epic"
	SteamAppID int       // 0 if not a Steam game
	InstallDir string    // normalised (see NormPath)
	LastPlayed time.Time // zero if unknown
	Tool       bool      // a launcher tool/runtime, not a game (never briefed or prefetched)
}

// NormPath lower-cases a path and unifies separators so Windows paths can be
// compared by prefix regardless of how a process reports them.
func NormPath(p string) string {
	p = strings.ToLower(strings.ReplaceAll(p, `\`, "/"))
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	return strings.TrimSuffix(p, "/")
}

// ScanSteam reads Steam's own library files (read-only) and returns every
// installed app. steamPath is the Steam install dir (from the registry on
// Windows). Missing or unreadable files are skipped, never fatal.
func ScanSteam(steamPath string) []InstalledGame {
	if steamPath == "" {
		return nil
	}
	libs := map[string]bool{filepath.Clean(steamPath): true}
	if b, err := os.ReadFile(filepath.Join(steamPath, "steamapps", "libraryfolders.vdf")); err == nil {
		if kv, err := ParseVDF(string(b)); err == nil {
			if lf := kv.Get("libraryfolders"); lf != nil {
				for _, k := range lf.Order {
					n := lf.Children[k]
					if p := n.Str("path"); p != "" {
						libs[filepath.Clean(fromWin(p))] = true
					} else if n.Value != "" && strings.ContainsAny(n.Value, `:/\`) {
						libs[filepath.Clean(fromWin(n.Value))] = true // old format: "1" "D:\\Games"
					}
				}
			}
		}
	}
	var out []InstalledGame
	seen := map[int]bool{}
	for lib := range libs {
		matches, _ := filepath.Glob(filepath.Join(lib, "steamapps", "appmanifest_*.acf"))
		for _, m := range matches {
			b, err := os.ReadFile(m)
			if err != nil {
				continue
			}
			kv, err := ParseVDF(string(b))
			if err != nil {
				continue
			}
			st := kv.Get("AppState")
			if st == nil {
				continue
			}
			id, _ := strconv.Atoi(st.Str("appid"))
			dir := st.Str("installdir")
			if id == 0 || dir == "" || seen[id] {
				continue
			}
			seen[id] = true
			g := InstalledGame{
				Key:        "steam-" + strconv.Itoa(id),
				Name:       st.Str("name"),
				Launcher:   "steam",
				SteamAppID: id,
				InstallDir: NormPath(filepath.Join(lib, "steamapps", "common", dir)),
			}
			if ts, err := strconv.ParseInt(st.Str("LastPlayed"), 10, 64); err == nil && ts > 0 {
				g.LastPlayed = time.Unix(ts, 0)
			}
			if g.Name == "" {
				g.Name = dir
			}
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SteamAppID < out[j].SteamAppID })
	return out
}

type epicManifest struct {
	DisplayName      string   `json:"DisplayName"`
	InstallLocation  string   `json:"InstallLocation"`
	AppName          string   `json:"AppName"`
	AppCategories    []string `json:"AppCategories"`
	LaunchExecutable string   `json:"LaunchExecutable"`
}

// ScanEpic reads Epic Games Launcher install manifests (*.item JSON files).
func ScanEpic(manifestDir string) []InstalledGame {
	if manifestDir == "" {
		return nil
	}
	matches, _ := filepath.Glob(filepath.Join(manifestDir, "*.item"))
	var out []InstalledGame
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		var em epicManifest
		if json.Unmarshal(b, &em) != nil || em.InstallLocation == "" || em.AppName == "" {
			continue
		}
		if len(em.AppCategories) > 0 && !contains(em.AppCategories, "games") {
			continue // e.g. Unreal Engine, plugins
		}
		name := em.DisplayName
		if name == "" {
			name = em.AppName
		}
		out = append(out, InstalledGame{
			Key:        "epic-" + em.AppName,
			Name:       name,
			Launcher:   "epic",
			InstallDir: NormPath(fromWin(em.InstallLocation)),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// fromWin converts a Windows path into the host separator so filepath
// functions work in tests on Linux; on Windows it is a no-op.
func fromWin(p string) string {
	if filepath.Separator == '/' {
		return strings.ReplaceAll(p, `\`, "/")
	}
	return p
}
