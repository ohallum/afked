package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"afked/internal/catalog"
	"afked/internal/detect"
)

// Real-Windows replays of founder-reported detection bugs (docs/REGRESSIONS.md).
// Each scenario copies Windows' own ping.exe to a path laid out like the
// real install, starts it hidden for a minute, and checks what AFKed's real
// process scan (winSystem: Win32 enumeration, image paths) makes of it.
// Unit tests cover the logic; this covers the Windows plumbing.
type detectScenario struct {
	name, path string
	want       string // expected game key; "" = must not be detected as a game
}

var detectScenarios = []detectScenario{
	{"Epic Launcher helper is not a game (2026-12-07)", `Epic Games\Launcher\Engine\Binaries\Win64\UnrealCEFSubProcess.exe`, ""},
	{"Epic Launcher program is not a game (2026-12-07)", `Epic Games\Launcher\Portal\Binaries\Win64\EpicHelperX.exe`, ""},
	{"Riot Client helper is not a game (2026-12-07)", `Riot Games\Riot Client\RiotClientHelper.exe`, ""},
	{"Black Ops 7 (cod25.exe) is recognised (2026-12-07)", `Call of Duty\_retail_\cod25\cod25.exe`, "steam-1938090@bo7"},
	{"Black Ops 7 exe variant is recognised, not shown as cod25 (2026-12-10)", `Call of Duty\_retail_\cod25\cod25_ship.exe`, "steam-1938090@bo7"},
	{"Black Ops 6 in the CoD HQ folder is the hub's BO6 title (v0.71 P0.2)", `Call of Duty\_retail_\cod24\cod24-cod.exe`, "steam-1938090@bo6"},
	{"WoW Classic's own exe is the Classic edition (v0.71 P0.2)", `World of Warcraft\_classic_era_\WowClassic.exe`, "bnet-wow@classic"},
	{"WoW Forever is recognised (2026-12-07)", `World of Warcraft\_forever_\Wow.exe`, "bnet-wow@forever"},
	// Other stores' folder layouts (2026-12-08): their games are found,
	// their own programs are not.
	{"EA app game is recognised", `EA Games\Battlefield 2042\BF2042.exe`, "steam-1517290"},
	{"EA app program is not a game", `Electronic Arts\EA Desktop\EA Desktop\EADesktopHelper.exe`, ""},
	{"Ubisoft Connect game is recognised", `Ubisoft\Ubisoft Game Launcher\games\Tom Clancy's Rainbow Six Siege\RainbowSix.exe`, "steam-359550"},
	{"Ubisoft Connect program is not a game", `Ubisoft\Ubisoft Game Launcher\UbisoftHelper.exe`, ""},
	{"GOG game is recognised", `GOG Galaxy\Games\The Witcher 3 Wild Hunt\bin\x64\witcher3.exe`, "steam-292030"},
	{"GOG Galaxy program is not a game", `GOG Galaxy\GalaxyHelper.exe`, ""},
	{"Xbox app game is recognised", `XboxGames\Forza Horizon 5\Content\ForzaHorizon5.exe`, "steam-1551360"},
}

func runDetectScenarios(cat *catalog.Catalog, root string, check func(string, bool, string, ...any)) {
	ping := filepath.Join(os.Getenv("SystemRoot"), "System32", "PING.EXE")
	var procs []*exec.Cmd
	defer func() {
		for _, c := range procs {
			_ = c.Process.Kill()
			_, _ = c.Process.Wait()
		}
		_ = os.RemoveAll(root)
	}()
	pids := map[uint32]detectScenario{}
	for _, s := range detectScenarios {
		dst := filepath.Join(root, s.path)
		err := os.MkdirAll(filepath.Dir(dst), 0o755)
		if err == nil {
			err = copyFile(ping, dst)
		}
		if err != nil {
			check("scenario: "+s.name, false, "setup: %v", err)
			continue
		}
		c := exec.Command(dst, "-n", "60", "127.0.0.1")
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
		if err := c.Start(); err != nil {
			check("scenario: "+s.name, false, "start: %v", err)
			continue
		}
		procs = append(procs, c)
		pids[uint32(c.Process.Pid)] = s
	}
	time.Sleep(700 * time.Millisecond)
	w := detect.NewWatcher(winSystem{}, cat)
	games, _ := w.Diagnose(time.Now())
	got := map[uint32]detect.Game{}
	for _, g := range games {
		got[g.PID] = g
	}
	for pid, s := range pids {
		g, found := got[pid]
		switch {
		case s.want == "":
			check("scenario: "+s.name, !found, "%s", describe(g, found))
		default:
			check("scenario: "+s.name, found && g.Key == s.want, "%s (want %s)", describe(g, found), s.want)
		}
	}
}

func describe(g detect.Game, found bool) string {
	if !found {
		return "not detected as a game"
	}
	return fmt.Sprintf("detected as %q [%s, key %s]", g.Name, g.Source, g.Key)
}
