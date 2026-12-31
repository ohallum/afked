package detect

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Generic game recognition for games that no launcher library or curated
// catalog knows about (DRM-free copies, itch.io, indie builds, unknown
// launchers). It only looks at files next to the executable on disk and at
// the exe path itself — never at the running process.

// launcherDirHints are path fragments that only game launchers install into.
// A match is a strong signal on its own.
var launcherDirHints = []string{
	"/steamapps/common/",
	"/epic games/",
	"/gog galaxy/games/",
	"/gog games/",
	"/xboxgames/",
	"/ea games/",
	"/origin games/",
	"/ubisoft game launcher/games/",
	"/rockstar games/",
	"/riot games/",
	"/amazon games/library/",
	"/itch/apps/",
	"/battle.net/games/",
}

// launcherAppDirs are the launchers' own program folders. Nothing in them is
// a game, even though some sit inside a launcher's games folder
// (founder, 2026-12-07: a friend playing WoW Forever got "Epic Games
// Launcher" because "/epic games/" counted as a game folder). unless: the
// launcher's games subfolder inside the same tree.
var launcherAppDirs = []struct{ part, unless string }{
	{"/epic games/launcher/", ""},
	{"/epic games/epic online services/", ""},
	{"/epic online services/", ""},
	{"/epic games/directxredist/", ""},
	{"/rockstar games/launcher/", ""},
	{"/rockstar games/social club/", ""},
	{"/riot games/riot client/", ""},
	{"/riot client/", ""},
	{"/ea desktop/", ""},
	{"/electronic arts/ea desktop/", ""},
	{"/origin/", "/origin games/"},
	{"/gog galaxy/", "/gog galaxy/games/"},
	{"/ubisoft game launcher/", "/ubisoft game launcher/games/"},
	{"/battle.net/", "/battle.net/games/"},
	{"/steam/", "/steamapps/"},
	{"/amazon games/app/", ""},
	{"/overwolf/", ""},
	{"/xbox app/", ""},
	{"/microsoft.gamingapp_", ""},
}

// InLauncherApp reports whether a normalised exe path is inside a game
// launcher's own program folder (never a game).
func InLauncherApp(n string) bool {
	for _, d := range launcherAppDirs {
		if strings.Contains(n, d.part) && (d.unless == "" || !strings.Contains(n, d.unless)) {
			return true
		}
	}
	return false
}

// gameDirHints are weaker: common "Games" folders people install into.
var gameDirHints = []string{"/games/", "/my games/", "/spiele/", "/jeux/", "/juegos/"}

// engineFiles are files that game engines and game SDKs ship next to (or near)
// the game executable.
var engineFiles = []string{
	"unityplayer.dll", "gameassembly.dll", "unitycrashhandler64.exe",
	"steam_api64.dll", "steam_api.dll", "galaxy64.dll", "galaxy.dll",
	"eossdk-win64-shipping.dll", "bink2w64.dll", "binkw64.dll",
	"fmod.dll", "fmodstudio.dll", "fmod64.dll", "physx3_x64.dll", "physx_64.dll",
	"nvngx_dlss.dll", "amd_fidelityfx_dx12.dll", "libxess.dll",
	"xinput1_3.dll", "d3dcompiler_47.dll", "sdl2.dll", "openal32.dll",
	"godotsteam.dll", "renpy.exe",
}

var reShipping = regexp.MustCompile(`(?i)-(win64|wingdk|win32)-(shipping|test)\.exe$`)

// Probe scores how game-like an executable path is.
type Probe struct {
	Strong bool // launcher install folder or Unreal shipping build
	Score  int  // weak evidence count
}

// IsGame reports whether the evidence is enough without other signals.
func (p Probe) IsGame() bool { return p.Strong || p.Score >= 2 }

// ProbeExe scores an exe from its path alone (always) and, only when
// readDir is true, from the names of files next to it. The master handoff
// (§02) rules out game-file inspection, so readDir is off unless the player
// enables "deep detection" in settings.
func ProbeExe(exePath string, readDir bool) Probe {
	var p Probe
	n := NormPath(exePath)
	if n == "" {
		return p
	}
	if InLauncherApp(n) {
		return p
	}
	for _, h := range launcherDirHints {
		if strings.Contains(n, h) {
			p.Strong = true
		}
	}
	if reShipping.MatchString(n) {
		p.Strong = true
	}
	for _, h := range gameDirHints {
		if strings.Contains(n, h) {
			p.Score++
			break
		}
	}
	if !readDir {
		return p
	}
	dir := filepath.Dir(exePath)
	base := strings.TrimSuffix(filepath.Base(exePath), filepath.Ext(exePath))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return p
	}
	names := make(map[string]bool, len(entries))
	for _, e := range entries {
		names[strings.ToLower(e.Name())] = true
	}
	hits := 0
	for _, f := range engineFiles {
		if names[f] {
			hits++
		}
	}
	if names[strings.ToLower(base)+"_data"] { // Unity player data folder
		hits += 2
	}
	if names["engine"] || names["content"] || names["paks"] { // Unreal-style layout
		hits++
	}
	if hits > 2 {
		hits = 2
	}
	p.Score += hits
	return p
}

var (
	reNameJunk = regexp.MustCompile(`(?i)((-(win64|wingdk|win32)-(shipping|test))|([_-](x64|x86|dx11|dx12|vulkan|win64|win32|64|launcher)))$`)
	reSlug     = regexp.MustCompile(`[^a-z0-9]+`)
)

// GuessName derives a display name from an exe path when the exe carries no
// product name: Unreal builds use the folder above Binaries; otherwise the
// install folder, falling back to the exe name.
func GuessName(exePath string) string {
	parts := strings.Split(strings.ReplaceAll(exePath, `\`, "/"), "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if strings.EqualFold(parts[i], "binaries") && i >= 2 {
			return tidy(parts[i-2]) // <Game>/<Project>/Binaries/Win64/x.exe
		}
	}
	generic := map[string]bool{"bin": true, "bin64": true, "binaries": true, "x64": true, "x86": true,
		"win64": true, "win32": true, "game": true, "retail": true, "live": true, "release": true, "client": true}
	for i := len(parts) - 2; i >= 0; i-- {
		d := parts[i]
		if d == "" || strings.HasSuffix(d, ":") || generic[strings.ToLower(d)] {
			continue
		}
		return tidy(d)
	}
	return tidy(strings.TrimSuffix(parts[len(parts)-1], filepath.Ext(parts[len(parts)-1])))
}

func tidy(s string) string {
	s = BaseGameName(s)
	s = reNameJunk.ReplaceAllString(s, "")
	s = strings.NewReplacer("_", " ", ".", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

var reTestBuild = regexp.MustCompile(`(?i)\s*[-–:(]?\s*(insider|insiders|playtest|public test( server| realm)?|pts|ptr|test server|beta|demo|dedicated server)\)?\s*$`)

// BaseGameName strips test-build suffixes: "Halo Infinite - Insider" ->
// "Halo Infinite", "Overwatch 2 PTR" -> "Overwatch 2".
func BaseGameName(name string) string {
	for {
		n := strings.TrimSpace(reBuildTag.ReplaceAllString(reTestBuild.ReplaceAllString(name, ""), ""))
		if n == name || n == "" {
			return n
		}
		name = n
	}
}

// reBuildTag: a build's version, release candidate or client tag at the end
// of a folder or saved name ("Faraway-v0.0.6l-RC3-WindowsClient", saved as
// "Faraway-v0 0 6l-RC3-WindowsClient"; QA v0.95.2-RC3 saw four such builds
// as four games).
var reBuildTag = regexp.MustCompile(`(?i)[-_ ]+(v\d+([ .]\d+)+[a-z]?|\d+([ .]\d+){2,}[a-z]?|rc\d+|windows ?client|win(64|32)|shipping|build ?\d+)$`)

// Slug makes a stable key fragment from a name ("Hades II" -> "hades-ii").
func Slug(name string) string {
	return strings.Trim(reSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// NormName is used to match names across launchers ("HELLDIVERS™ 2" ==
// "Helldivers 2").
func NormName(name string) string {
	return reSlug.ReplaceAllString(strings.ToLower(name), "")
}

// LauncherName: a name earlier versions could give a launcher's helper
// when it was mistaken for a game ("Launcher", "Epic Games Launcher",
// "Riot Client", "Overlay"). Used to hide those saved entries.
func LauncherName(name string) bool {
	n := " " + strings.ToLower(strings.TrimSpace(name)) + " "
	for _, w := range []string{" launcher ", " epic games ", " riot client ", " social club ", " overlay ", " portal ", " epic online services "} {
		if strings.Contains(n, w) {
			return true
		}
	}
	return false
}
