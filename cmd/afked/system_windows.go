package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"afked/internal/detect"
	"afked/internal/winapi"
)

// winSystem implements detect.System with read-only OS queries: the process
// list, process image paths, and launcher/Windows records in the registry and
// on disk. Nothing here touches a game process.
type winSystem struct{}

func (winSystem) Processes() ([]detect.Process, error) {
	ps, err := winapi.Processes()
	if err != nil {
		return nil, err
	}
	out := make([]detect.Process, len(ps))
	for i, p := range ps {
		out[i] = detect.Process{PID: p.PID, Exe: p.Exe}
	}
	return out, nil
}

func (winSystem) ProcessPath(pid uint32) string { return winapi.ProcessPath(pid) }

func (winSystem) SteamRunningAppID() int {
	return int(winapi.RegDWORD(`Software\Valve\Steam`, "RunningAppID"))
}

func (winSystem) SteamPath() string {
	return filepath.FromSlash(winapi.RegString(`Software\Valve\Steam`, "SteamPath"))
}

func programData() string {
	if pd := os.Getenv("ProgramData"); pd != "" {
		return pd
	}
	return `C:\ProgramData`
}

func (winSystem) EpicManifestDir() string {
	return filepath.Join(programData(), "Epic", "EpicGamesLauncher", "Data", "Manifests")
}

func (winSystem) ExeDisplayName(path string) string { return winapi.ExeProductName(path) }

func (winSystem) ForegroundFullscreenPID() uint32 { return winapi.ForegroundFullscreenPID() }

// WindowsGameExes reads the games Windows' Game Bar / Game Mode has
// recognised on this PC (HKCU\System\GameConfigStore\Children\*).
func (winSystem) WindowsGameExes() []string {
	const base = `System\GameConfigStore\Children`
	var out []string
	for _, k := range winapi.RegSubkeys(winapi.HKCU, base) {
		if p := winapi.RegStr(winapi.HKCU, base+`\`+k, "MatchedExeFullPath"); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Publishers whose uninstall entries are games (Battle.net games, Riot, and
// standalone installs register here). Launchers themselves are filtered out
// by name below and by the catalog's ignore list.
var gamePublishers = []string{
	"blizzard entertainment", "riot games", "electronic arts", "ubisoft", "rockstar games",
	"gog.com", "bethesda", "activision", "square enix", "cd projekt", "mojang", "mihoyo",
	"hoyoverse", "cognosphere", "grinding gear games", "bungie", "wargaming", "bandai namco",
	"capcom", "sega", "2k", "bethesda softworks", "warner bros", "krafton", "nexon", "pearl abyss",
	"smilegate", "kakao games", "ncsoft", "jagex", "digital extremes", "hi-rez", "epic games, inc. (game)",
}

var launcherWords = []string{"launcher", "battle.net", "client", "galaxy", "connect", "origin", "redistributable", "app", "updater", "uninstall", "tool", "editor", "sdk", "runtime", "driver"}

func isGamePublisher(p string) bool {
	p = strings.ToLower(p)
	for _, g := range gamePublishers {
		if strings.Contains(p, g) {
			return true
		}
	}
	return false
}

// looksLikeLauncher matches whole words, so "Assassin's Creed Origins" is a
// game while "Origin" is a launcher.
func looksLikeLauncher(name string) bool {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.')
	})
	for _, w := range words {
		for _, l := range launcherWords {
			if w == l {
				return true
			}
		}
	}
	return false
}

func add(out *[]detect.InstalledGame, key, name, launcher, dir string) {
	dir = strings.TrimSpace(strings.Trim(dir, `"`))
	n := detect.NormPath(dir)
	// Refuse drive roots and very shallow folders (e.g. "C:\Games") so one
	// entry can't claim every program under it.
	if name == "" || n == "" || strings.Count(n, "/") < 2 {
		return
	}
	*out = append(*out, detect.InstalledGame{Key: key, Name: name, Launcher: launcher, InstallDir: n})
}

// LauncherGames reads GOG, EA, Ubisoft, Rockstar, uninstall entries
// (Battle.net and other publishers), Riot and Xbox/Game Pass installs.
func (winSystem) LauncherGames() []detect.InstalledGame {
	var out []detect.InstalledGame
	views := []string{`SOFTWARE\WOW6432Node\`, `SOFTWARE\`}

	for _, v := range views {
		// GOG Galaxy and standalone GOG installers.
		for _, id := range winapi.RegSubkeys(winapi.HKLM, v+`GOG.com\Games`) {
			k := v + `GOG.com\Games\` + id
			add(&out, "gog-"+id, winapi.RegStr(winapi.HKLM, k, "gameName"), "gog", winapi.RegStr(winapi.HKLM, k, "path"))
		}
		// Ubisoft Connect.
		for _, id := range winapi.RegSubkeys(winapi.HKLM, v+`Ubisoft\Launcher\Installs`) {
			dir := winapi.RegStr(winapi.HKLM, v+`Ubisoft\Launcher\Installs\`+id, "InstallDir")
			add(&out, "ubisoft-"+id, filepath.Base(filepath.Clean(filepath.FromSlash(dir))), "ubisoft", dir)
		}
		// EA app / Origin.
		for _, root := range []string{`Electronic Arts\`, `EA Games\`} {
			for _, name := range winapi.RegSubkeys(winapi.HKLM, v+root) {
				if looksLikeLauncher(name) {
					continue
				}
				dir := winapi.RegStr(winapi.HKLM, v+root+name, "Install Dir")
				add(&out, "ea-"+detect.Slug(name), name, "ea", dir)
			}
		}
		// Rockstar Games Launcher.
		for _, name := range winapi.RegSubkeys(winapi.HKLM, v+`Rockstar Games`) {
			if looksLikeLauncher(name) || strings.EqualFold(name, "Rockstar Games Social Club") {
				continue
			}
			dir := winapi.RegStr(winapi.HKLM, v+`Rockstar Games\`+name, "InstallFolder")
			add(&out, "rockstar-"+detect.Slug(name), name, "rockstar", dir)
		}
	}

	// Uninstall entries: Battle.net games (Overwatch, Diablo, WoW, CoD via
	// Battle.net) and other publishers' standalone installs.
	type root struct {
		h    syscall.Handle
		path string
	}
	for _, r := range []root{
		{winapi.HKLM, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{winapi.HKLM, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{winapi.HKCU, `Software\Microsoft\Windows\CurrentVersion\Uninstall`},
	} {
		for _, id := range winapi.RegSubkeys(r.h, r.path) {
			k := r.path + `\` + id
			if !isGamePublisher(winapi.RegStr(r.h, k, "Publisher")) {
				continue
			}
			name := winapi.RegStr(r.h, k, "DisplayName")
			if looksLikeLauncher(name) {
				continue
			}
			launcher := "app"
			if strings.Contains(strings.ToLower(winapi.RegStr(r.h, k, "Publisher")), "blizzard") {
				launcher = "battlenet"
			}
			add(&out, launcher+"-"+detect.Slug(name), name, launcher, winapi.RegStr(r.h, k, "InstallLocation"))
		}
	}

	// Riot Client (League of Legends, VALORANT, LoR, 2XKO).
	out = append(out, detect.ScanRiot(filepath.Join(programData(), "Riot Games", "Metadata"))...)

	// Xbox app / Game Pass installs on any drive.
	var roots []string
	for _, d := range winapi.FixedDrives() {
		if d == `A:\` || d == `B:\` {
			continue
		}
		p := filepath.Join(d, "XboxGames")
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			roots = append(roots, p)
		}
	}
	out = append(out, detect.ScanXbox(roots)...)
	return out
}
