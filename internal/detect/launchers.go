package detect

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// File-based launcher libraries beyond Steam and Epic. Registry-based ones
// (GOG, EA, Ubisoft, Rockstar, Battle.net) are read by the Windows System
// implementation and handed over as InstalledGame values.

var reRiotPath = regexp.MustCompile(`(?m)^\s*product_install_full_path:\s*"?([^"\r\n]+)"?`)

// ScanRiot reads Riot Client product settings
// (%ProgramData%\Riot Games\Metadata\*\*.product_settings.yaml).
func ScanRiot(metadataDir string) []InstalledGame {
	if metadataDir == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(metadataDir, "*", "*.product_settings.yaml"))
	var out []InstalledGame
	seen := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		m := reRiotPath.FindStringSubmatch(string(b))
		if m == nil {
			continue
		}
		dir := NormPath(fromWin(strings.TrimSpace(m[1])))
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		// .../Riot Games/VALORANT/live -> "VALORANT"
		parts := strings.Split(dir, "/")
		name := parts[len(parts)-1]
		if (name == "live" || name == "pbe") && len(parts) > 1 {
			name = parts[len(parts)-2]
		}
		root := filepath.Base(filepath.Dir(f))
		if strings.Contains(strings.ToLower(root), "riot_client") || strings.EqualFold(name, "riot client") {
			continue // the launcher itself
		}
		disp := displayRiot(name)
		out = append(out, InstalledGame{Key: "riot-" + Slug(disp), Name: disp, Launcher: "riot", InstallDir: dir})
	}
	return out
}

func displayRiot(folder string) string {
	switch strings.ToLower(folder) {
	case "valorant":
		return "VALORANT"
	case "league of legends":
		return "League of Legends"
	case "legends of runeterra", "lor":
		return "Legends of Runeterra"
	case "2xko":
		return "2XKO"
	}
	return folder
}

type msGameConfig struct {
	Identity struct {
		Name string `xml:"Name,attr"`
	} `xml:"Identity"`
	ShellVisuals struct {
		DefaultDisplayName string `xml:"DefaultDisplayName,attr"`
	} `xml:"ShellVisuals"`
}

// ScanXbox reads Xbox app / Game Pass installs: <drive>:\XboxGames\<Game>\Content\MicrosoftGame.config.
func ScanXbox(roots []string) []InstalledGame {
	var out []InstalledGame
	for _, root := range roots {
		cfgs, _ := filepath.Glob(filepath.Join(root, "*", "Content", "MicrosoftGame.config"))
		for _, c := range cfgs {
			b, err := os.ReadFile(c)
			if err != nil {
				continue
			}
			var g msGameConfig
			_ = xml.Unmarshal(b, &g)
			name := g.ShellVisuals.DefaultDisplayName
			if name == "" || strings.HasPrefix(name, "ms-resource:") {
				name = filepath.Base(filepath.Dir(filepath.Dir(c)))
			}
			id := g.Identity.Name
			if id == "" {
				id = Slug(name)
			}
			out = append(out, InstalledGame{
				Key: "xbox-" + id, Name: name, Launcher: "xbox",
				InstallDir: NormPath(filepath.Dir(filepath.Dir(c))),
			})
		}
	}
	return out
}
