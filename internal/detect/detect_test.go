package detect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
)

func TestParseVDF(t *testing.T) {
	src := `// comment
"libraryfolders"
{
	"0"
	{
		"path"		"C:\\Program Files (x86)\\Steam"
		"apps" { "730" "123" }
	}
	"1" { "path" "D:\\SteamLibrary" "label" "" }
	"contentstatsid" "-123"
	"cond" "x" [$WIN32]
}`
	kv, err := ParseVDF(src)
	if err != nil {
		t.Fatal(err)
	}
	if got := kv.Str("libraryfolders", "0", "path"); got != `C:\Program Files (x86)\Steam` {
		t.Fatalf("path = %q", got)
	}
	if got := kv.Str("LibraryFolders", "1", "PATH"); got != `D:\SteamLibrary` {
		t.Fatalf("case-insensitive lookup failed: %q", got)
	}
	if got := kv.Str("libraryfolders", "0", "apps", "730"); got != "123" {
		t.Fatalf("nested = %q", got)
	}
	if len(kv.Get("libraryfolders").Order) != 4 {
		t.Fatalf("order = %v", kv.Get("libraryfolders").Order)
	}
	if _, err := ParseVDF(`"a" { "b" "c"`); err != nil {
		t.Fatalf("unterminated object should be tolerated: %v", err)
	}
	if _, err := ParseVDF(`"a" "b`); err == nil {
		t.Fatal("unterminated string should error")
	}
	if _, err := ParseVDF(`}`); err == nil {
		t.Fatal("unbalanced brace should error")
	}
}

type fakeSys struct {
	procs    []Process
	paths    map[uint32]string
	steamApp int
	steam    string
	epic     string
	pathHits int
	launch   []InstalledGame
	winGames []string
	names    map[string]string
	fullPID  uint32
	fsCalls  int
}

func (f *fakeSys) Processes() ([]Process, error)  { return f.procs, nil }
func (f *fakeSys) ProcessPath(pid uint32) string  { f.pathHits++; return f.paths[pid] }
func (f *fakeSys) SteamRunningAppID() int         { return f.steamApp }
func (f *fakeSys) SteamPath() string              { return f.steam }
func (f *fakeSys) EpicManifestDir() string        { return f.epic }
func (f *fakeSys) LauncherGames() []InstalledGame { return f.launch }
func (f *fakeSys) WindowsGameExes() []string      { return f.winGames }
func (f *fakeSys) ExeDisplayName(p string) string { return f.names[p] }
func (f *fakeSys) ForegroundFullscreenPID() uint32 {
	f.fsCalls++
	return f.fullPID
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func acf(id, name, dir string) string {
	return `"AppState"
{
	"appid"		"` + id + `"
	"name"		"` + name + `"
	"installdir"		"` + dir + `"
	"LastPlayed"		"1764000000"
}`
}

// fixture builds a fake Steam install with a second library and an Epic
// manifest dir, returning a fakeSys pointing at them.
func fixture(t *testing.T) (*fakeSys, string, string) {
	root := t.TempDir()
	steam := filepath.Join(root, "Steam")
	lib2 := filepath.Join(root, "SteamLibrary")
	// Steam writes Windows paths with escaped backslashes ("D:\\SteamLibrary").
	esc := func(p string) string { return strings.ReplaceAll(p, `\`, `\\`) }
	write(t, filepath.Join(steam, "steamapps", "libraryfolders.vdf"), `"libraryfolders"
{
	"0" { "path" "`+esc(steam)+`" }
	"1" { "path" "`+esc(lib2)+`" }
}`)
	write(t, filepath.Join(steam, "steamapps", "appmanifest_730.acf"), acf("730", "Counter-Strike 2", "Counter-Strike Global Offensive"))
	write(t, filepath.Join(lib2, "steamapps", "appmanifest_1086940.acf"), acf("1086940", "Baldur's Gate 3", "Baldurs Gate 3"))
	write(t, filepath.Join(lib2, "steamapps", "appmanifest_431960.acf"), acf("431960", "Wallpaper Engine", "wallpaper_engine"))
	epic := filepath.Join(root, "Manifests")
	write(t, filepath.Join(epic, "a.item"), `{"DisplayName":"Fortnite","InstallLocation":"`+filepath.ToSlash(filepath.Join(root, "Epic", "Fortnite"))+`","AppName":"Fortnite","AppCategories":["public","games","applications"]}`)
	write(t, filepath.Join(epic, "b.item"), `{"DisplayName":"Unreal Engine","InstallLocation":"C:/UE","AppName":"UE_5.4","AppCategories":["engines"]}`)
	return &fakeSys{paths: map[uint32]string{}, names: map[string]string{}, steam: steam, epic: epic}, steam, lib2
}

func TestScanLibraries(t *testing.T) {
	sys, _, _ := fixture(t)
	st := ScanSteam(sys.steam)
	if len(st) != 3 {
		t.Fatalf("steam games = %d, want 3: %+v", len(st), st)
	}
	if st[0].SteamAppID != 730 || st[0].LastPlayed.IsZero() {
		t.Fatalf("first = %+v", st[0])
	}
	ep := ScanEpic(sys.epic)
	if len(ep) != 1 || ep[0].Name != "Fortnite" {
		t.Fatalf("epic = %+v (engine should be filtered)", ep)
	}
	if ScanSteam("") != nil || ScanEpic(filepath.Join(t.TempDir(), "nope")) != nil {
		t.Fatal("missing launchers must yield nothing, not error")
	}
}

func cat(t *testing.T) *catalog.Catalog {
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestWatcherStartStopWithDebounce(t *testing.T) {
	sys, steam, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	now := time.Unix(1_765_000_000, 0)
	tick := func() []Event { now = now.Add(2 * time.Second); return w.Poll(now) }

	sys.procs = []Process{{PID: 100, Exe: "explorer.exe"}}
	sys.paths[100] = `C:\Windows\explorer.exe`
	if ev := tick(); len(ev) != 0 {
		t.Fatalf("no game expected: %+v", ev)
	}

	// Game process appears inside the CS2 install dir (Windows-style path).
	gamePath := filepath.Join(steam, "steamapps", "common", "Counter-Strike Global Offensive", "game", "bin", "win64", "cs2.exe")
	sys.procs = append(sys.procs, Process{PID: 200, Exe: "cs2.exe"})
	sys.paths[200] = gamePath
	if ev := tick(); len(ev) != 0 {
		t.Fatalf("first sighting must be debounced: %+v", ev)
	}
	ev := tick()
	if len(ev) != 1 || ev[0].Type != GameStarted || ev[0].Game.Key != "steam-730" || ev[0].Game.Name != "Counter-Strike 2" {
		t.Fatalf("start event = %+v", ev)
	}
	hits := sys.pathHits
	for i := 0; i < 5; i++ {
		if ev := tick(); len(ev) != 0 {
			t.Fatalf("steady state should be quiet: %+v", ev)
		}
	}
	if sys.pathHits != hits {
		t.Fatalf("process paths must be cached per PID; extra lookups = %d", sys.pathHits-hits)
	}

	// Game exits.
	sys.procs = sys.procs[:1]
	if ev := tick(); len(ev) != 0 {
		t.Fatalf("stop must be debounced: %+v", ev)
	}
	ev = tick()
	if len(ev) != 1 || ev[0].Type != GameStopped {
		t.Fatalf("stop event = %+v", ev)
	}
	if w.Active() != nil {
		t.Fatal("active should be cleared")
	}
}

func TestWatcherIgnoresToolsAndHelpers(t *testing.T) {
	sys, _, lib2 := fixture(t)
	w := NewWatcher(sys, cat(t))
	now := time.Unix(1_765_000_000, 0)
	sys.procs = []Process{
		{PID: 10, Exe: "wallpaper64.exe"},
		{PID: 11, Exe: "UnityCrashHandler64.exe"},
		{PID: 12, Exe: "ui32.exe"},
	}
	sys.paths[10] = filepath.Join(lib2, "steamapps", "common", "wallpaper_engine", "wallpaper64.exe")
	sys.paths[11] = filepath.Join(lib2, "steamapps", "common", "Baldurs Gate 3", "UnityCrashHandler64.exe")
	sys.paths[12] = filepath.Join(lib2, "steamapps", "common", "wallpaper_engine", "ui32.exe")
	for i := 0; i < 4; i++ {
		now = now.Add(2 * time.Second)
		if ev := w.Poll(now); len(ev) != 0 {
			t.Fatalf("tools/helpers must not trigger: %+v", ev)
		}
	}
}

func TestWatcherSteamFlagAndCatalog(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)

	sys.steamApp = 1086940 // Steam says BG3 is running; exe not seen yet
	ev := w.Poll(now)
	if len(ev) != 1 || ev[0].Game.Key != "steam-1086940" || ev[0].Game.Source != "steam-flag" {
		t.Fatalf("steam flag start = %+v", ev)
	}
	sys.steamApp = 0
	ev = w.Poll(now.Add(time.Second))
	if len(ev) != 1 || ev[0].Type != GameStopped {
		t.Fatalf("steam flag stop = %+v", ev)
	}

	sys.steamApp = 431960 // tool, ignored
	if ev := w.Poll(now.Add(2 * time.Second)); len(ev) != 0 {
		t.Fatalf("ignored app via flag: %+v", ev)
	}
	sys.steamApp = 0

	// Non-Steam game recognised by catalog exe name.
	sys.procs = []Process{{PID: 300, Exe: "VALORANT-Win64-Shipping.exe"}}
	sys.paths[300] = `C:\Riot Games\VALORANT\live\ShooterGame\Binaries\Win64\VALORANT-Win64-Shipping.exe`
	ev = w.Poll(now.Add(3 * time.Second))
	if len(ev) != 1 || ev[0].Game.Key != "riot-valorant" || ev[0].Game.Source != "catalog" {
		t.Fatalf("catalog = %+v", ev)
	}
}

func TestWatcherPicksUpNewInstall(t *testing.T) {
	sys, steam, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	w.Poll(now) // loads library without the new game

	write(t, filepath.Join(steam, "steamapps", "appmanifest_553850.acf"), acf("553850", "HELLDIVERS™ 2", "Helldivers 2"))
	sys.procs = []Process{{PID: 400, Exe: "helldivers2.exe"}}
	sys.paths[400] = filepath.Join(steam, "steamapps", "common", "Helldivers 2", "bin", "helldivers2.exe")
	ev := w.Poll(now.Add(2 * time.Second))
	if len(ev) != 1 || ev[0].Game.Key != "steam-553850" || ev[0].Game.Name != "HELLDIVERS 2" {
		t.Fatalf("new install = %+v", ev)
	}
}

func TestEpicDetection(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	root := filepath.Dir(sys.epic)
	sys.procs = []Process{{PID: 500, Exe: "FortniteClient-Win64-Shipping.exe"}}
	sys.paths[500] = filepath.Join(root, "Epic", "Fortnite", "FortniteGame", "Binaries", "Win64", "FortniteClient-Win64-Shipping.exe")
	ev := w.Poll(time.Unix(1_765_000_000, 0))
	if len(ev) != 1 || ev[0].Game.Key != "epic-Fortnite" || ev[0].Game.Source != "library" {
		t.Fatalf("epic = %+v", ev)
	}
}

func TestOtherLaunchersAndSteamNewsMapping(t *testing.T) {
	sys, _, _ := fixture(t)
	root := t.TempDir()
	// Battle.net and GOG installs arrive from the Windows registry readers.
	sys.launch = []InstalledGame{
		{Key: "bnet-diablo-iv", Name: "Diablo IV", Launcher: "battlenet", InstallDir: NormPath(filepath.Join(root, "Diablo IV"))},
		{Key: "gog-1207664663", Name: "The Witcher 3: Wild Hunt", Launcher: "gog", InstallDir: NormPath(filepath.Join(root, "GOG Games", "The Witcher 3"))},
	}
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	sys.procs = []Process{{PID: 10, Exe: "Diablo IV.exe"}}
	sys.paths[10] = filepath.Join(root, "Diablo IV", "Diablo IV.exe")
	ev := w.Poll(now)
	if len(ev) != 1 || ev[0].Game.Key != "bnet-diablo-iv" || ev[0].Game.SteamAppID != 2344520 {
		t.Fatalf("battle.net game should map to Steam news by name: %+v", ev)
	}
	sys.procs = nil
	w.Poll(now.Add(time.Second))
	sys.procs = []Process{{PID: 11, Exe: "witcher3.exe"}}
	sys.paths[11] = filepath.Join(root, "GOG Games", "The Witcher 3", "bin", "x64", "witcher3.exe")
	ev = w.Poll(now.Add(2 * time.Second))
	if len(ev) != 1 || ev[0].Game.Key != "gog-1207664663" || ev[0].Game.SteamAppID != 292030 {
		t.Fatalf("GOG game = %+v", ev)
	}
}

func TestLeagueAndCounterStrike(t *testing.T) {
	sys, steam, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	// League: the client is ignored, the game process is recognised.
	sys.procs = []Process{{PID: 1, Exe: "LeagueClient.exe"}, {PID: 2, Exe: "RiotClientServices.exe"}}
	sys.paths[1] = `C:\Riot Games\League of Legends\LeagueClient.exe`
	sys.paths[2] = `C:\Riot Games\Riot Client\RiotClientServices.exe`
	if ev := w.Poll(now); len(ev) != 0 {
		t.Fatalf("launcher clients must not trigger a briefing: %+v", ev)
	}
	sys.procs = append(sys.procs, Process{PID: 3, Exe: "League of Legends.exe"})
	sys.paths[3] = `C:\Riot Games\League of Legends\Game\League of Legends.exe`
	ev := w.Poll(now.Add(time.Second))
	if len(ev) != 1 || ev[0].Game.Name != "League of Legends" {
		t.Fatalf("league = %+v", ev)
	}
	sys.procs = nil
	w.Poll(now.Add(2 * time.Second))
	sys.procs = []Process{{PID: 44, Exe: "cs2.exe"}}
	sys.paths[44] = filepath.Join(steam, "steamapps", "common", "Counter-Strike Global Offensive", "game", "bin", "win64", "cs2.exe")
	ev = w.Poll(now.Add(3 * time.Second))
	if len(ev) != 1 || ev[0].Game.Name != "Counter-Strike 2" || ev[0].Game.SteamAppID != 730 {
		t.Fatalf("cs2 = %+v", ev)
	}
}

func TestWindowsGameListAndEngineHeuristics(t *testing.T) {
	sys, _, _ := fixture(t)
	root := t.TempDir()
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)

	// A DRM-free game Windows' Game Bar already knows.
	known := filepath.Join(root, "Apps", "Tiny Lantern Quest", "tiny_lantern.exe")
	write(t, known, "")
	sys.winGames = []string{known}
	sys.names[known] = "Tiny Lantern Quest"
	sys.procs = []Process{{PID: 20, Exe: "tiny_lantern.exe"}}
	sys.paths[20] = known
	ev := w.Poll(now)
	if len(ev) != 1 || ev[0].Game.Key != "local-tiny-lantern-quest" || ev[0].Game.Source != "windows" {
		t.Fatalf("windows game list = %+v", ev)
	}
	sys.procs = nil
	w.Poll(now.Add(time.Second))

	// An itch.io Unity game: exe + <name>_Data + UnityPlayer.dll. Engine
	// evidence needs the opt-in deep inspection; off by default.
	w.DeepInspection = false
	sys.procs = []Process{{PID: 21, Exe: "TinyRogue.exe"}}
	sys.paths[21] = filepath.Join(root, "Downloads", "Tiny Rogue", "TinyRogue.exe")
	write(t, sys.paths[21], "")
	write(t, filepath.Join(root, "Downloads", "Tiny Rogue", "UnityPlayer.dll"), "")
	write(t, filepath.Join(root, "Downloads", "Tiny Rogue", "TinyRogue_Data", "globalgamemanagers"), "")
	if ev := w.Poll(now.Add(1500 * time.Millisecond)); len(ev) != 0 {
		t.Fatalf("without deep inspection, folder contents must not be read: %+v", ev)
	}
	sys.procs = nil
	w.Poll(now.Add(1600 * time.Millisecond))
	w.pidCache = map[uint32]pidInfo{}
	w.DeepInspection = true
	unity := filepath.Join(root, "Downloads", "Tiny Rogue", "TinyRogue.exe")
	write(t, unity, "")
	write(t, filepath.Join(root, "Downloads", "Tiny Rogue", "UnityPlayer.dll"), "")
	write(t, filepath.Join(root, "Downloads", "Tiny Rogue", "TinyRogue_Data", "globalgamemanagers"), "")
	sys.procs = []Process{{PID: 21, Exe: "TinyRogue.exe"}}
	sys.paths[21] = unity
	ev = w.Poll(now.Add(2 * time.Second))
	if len(ev) != 1 || ev[0].Game.Name != "Tiny Rogue" || ev[0].Game.Source != "engine" {
		t.Fatalf("unity heuristic = %+v", ev)
	}
	sys.procs = nil
	w.Poll(now.Add(3 * time.Second))

	// Unreal shipping build anywhere on disk.
	ue := filepath.Join(root, "Indie", "Skyfall", "Skyfall", "Binaries", "Win64", "Skyfall-Win64-Shipping.exe")
	write(t, ue, "")
	sys.procs = []Process{{PID: 22, Exe: "Skyfall-Win64-Shipping.exe"}}
	sys.paths[22] = ue
	ev = w.Poll(now.Add(4 * time.Second))
	if len(ev) != 1 || ev[0].Game.Name != "Skyfall" {
		t.Fatalf("unreal heuristic = %+v", ev)
	}
}

func TestWeakEvidenceNeedsFullscreen(t *testing.T) {
	sys, _, _ := fixture(t)
	root := t.TempDir()
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)

	w.DeepInspection = true
	// One weak signal (a bundled SDL2.dll): not a game until it goes fullscreen.
	exe := filepath.Join(root, "Tools", "Emu", "pixel.exe")
	write(t, exe, "")
	write(t, filepath.Join(root, "Tools", "Emu", "SDL2.dll"), "")
	sys.procs = []Process{{PID: 30, Exe: "pixel.exe"}}
	sys.paths[30] = exe
	if ev := w.Poll(now); len(ev) != 0 {
		t.Fatalf("weak evidence alone must not trigger: %+v", ev)
	}
	sys.fullPID = 30
	ev := w.Poll(now.Add(time.Second))
	if len(ev) != 1 || ev[0].Game.Source != "fullscreen" {
		t.Fatalf("weak + fullscreen = %+v", ev)
	}

	// A fullscreen browser or video player never counts.
	sys2, _, _ := fixture(t)
	w2 := NewWatcher(sys2, cat(t))
	w2.Confirm = 1
	sys2.procs = []Process{{PID: 40, Exe: "chrome.exe"}, {PID: 41, Exe: "notepad.exe"}}
	sys2.paths[40] = `C:\Program Files\Google\Chrome\Application\chrome.exe`
	sys2.paths[41] = `C:\Windows\System32\notepad.exe`
	sys2.fullPID = 40
	if ev := w2.Poll(now); len(ev) != 0 {
		t.Fatalf("browser fullscreen must not trigger: %+v", ev)
	}
	if sys2.fsCalls != 0 {
		t.Fatal("fullscreen state should only be queried when a game-like process exists")
	}
}

func TestRiotAndXboxScanners(t *testing.T) {
	root := t.TempDir()
	meta := filepath.Join(root, "Metadata")
	write(t, filepath.Join(meta, "valorant.live", "valorant.live.product_settings.yaml"), "product_install_full_path: \"C:/Riot Games/VALORANT/live\"\nproduct_install_root: \"C:/Riot Games\"\n")
	write(t, filepath.Join(meta, "league_of_legends.live", "league_of_legends.live.product_settings.yaml"), "product_install_full_path: \"C:/Riot Games/League of Legends\"\n")
	write(t, filepath.Join(meta, "Riot Client", "Riot Client.product_settings.yaml"), "product_install_full_path: \"C:/Riot Games/Riot Client\"\n")
	r := ScanRiot(meta)
	if len(r) != 2 {
		t.Fatalf("riot = %+v", r)
	}
	names := r[0].Name + "|" + r[1].Name
	if !strings.Contains(names, "VALORANT") || !strings.Contains(names, "League of Legends") {
		t.Fatalf("riot names = %s", names)
	}

	xb := filepath.Join(root, "XboxGames")
	write(t, filepath.Join(xb, "Forza Horizon 5", "Content", "MicrosoftGame.config"),
		`<?xml version="1.0"?><Game configVersion="1"><Identity Name="Microsoft.624F8B84B80" Publisher="CN=x" Version="1.0.0.0"/><ShellVisuals DefaultDisplayName="Forza Horizon 5"/></Game>`)
	x := ScanXbox([]string{xb, filepath.Join(root, "missing")})
	if len(x) != 1 || x[0].Name != "Forza Horizon 5" || x[0].Key != "xbox-Microsoft.624F8B84B80" {
		t.Fatalf("xbox = %+v", x)
	}
}

func TestGuessName(t *testing.T) {
	cases := map[string]string{
		`D:\Games\Skyfall\Skyfall\Binaries\Win64\Skyfall-Win64-Shipping.exe`: "Skyfall",
		`D:\Games\Hollow Knight\hollow_knight.exe`:                           "Hollow Knight",
		`C:\Games\Cool Game\bin\x64\coolgame_dx12.exe`:                       "Cool Game",
		`C:\Riot Games\VALORANT\live\VALORANT.exe`:                           "VALORANT",
	}
	for in, want := range cases {
		if got := GuessName(in); got != want {
			t.Errorf("GuessName(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestPathOnlyDetectionWithoutFileInspection(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	// Exe names in a launcher folder are recognised from the path string alone.
	sys.procs = []Process{{PID: 70, Exe: "Odyssey.exe"}, {PID: 71, Exe: "Skyfall-Win64-Shipping.exe"}, {PID: 72, Exe: "pixel.exe"}}
	sys.paths[70] = `D:\GOG Games\Odyssey\Odyssey.exe`
	sys.paths[71] = `E:\Indie\Skyfall\Skyfall\Binaries\Win64\Skyfall-Win64-Shipping.exe`
	sys.paths[72] = `D:\Games\Pixel Quest\pixel.exe`
	ev := w.Poll(now)
	if len(ev) != 1 {
		t.Fatalf("one game becomes active: %+v", ev)
	}
	games, weak := w.Diagnose(now)
	if len(games) != 2 || len(weak) != 1 || weak[0].Name != "Pixel Quest" {
		t.Fatalf("games=%+v weak=%+v", games, weak)
	}
	for _, g := range games {
		if g.Name == "" {
			t.Fatal("names come from the path, not the exe file")
		}
	}
}

func TestSteamToolsIgnoredWithoutLibrary(t *testing.T) {
	sys := &fakeSys{paths: map[uint32]string{}, names: map[string]string{}} // no Steam library at all
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	sys.procs = []Process{{PID: 90, Exe: "ui32.exe"}, {PID: 91, Exe: "vrmonitor.exe"}}
	sys.paths[90] = `D:\SteamLibrary\steamapps\common\wallpaper_engine\ui32.exe`
	sys.paths[91] = `C:\Program Files (x86)\Steam\steamapps\common\SteamVR\bin\win64\vrmonitor.exe`
	if ev := w.Poll(time.Unix(1_765_000_000, 0)); len(ev) != 0 {
		t.Fatalf("Steam tools must never be briefed: %+v", ev)
	}
}

func TestTestBuildsUseMainGameNews(t *testing.T) {
	for in, want := range map[string]string{
		"Halo Infinite - Insider": "Halo Infinite", "Overwatch 2 PTR": "Overwatch 2", "Rust - Staging Branch": "Rust - Staging Branch",
		"THE FINALS Playtest": "THE FINALS", "Skyrim": "Skyrim", "Marvel Rivals (Beta)": "Marvel Rivals",
	} {
		if got := BaseGameName(in); got != want {
			t.Errorf("BaseGameName(%q) = %q, want %q", in, got, want)
		}
	}
	sys, steam, _ := fixture(t)
	write(t, filepath.Join(steam, "steamapps", "appmanifest_1695310.acf"), acf("1695310", "Halo Infinite - Insider", "Halo Infinite Insider"))
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	sys.procs = []Process{{PID: 80, Exe: "HaloInfinite.exe"}}
	sys.paths[80] = filepath.Join(steam, "steamapps", "common", "Halo Infinite Insider", "HaloInfinite.exe")
	ev := w.Poll(time.Unix(1_765_000_000, 0))
	// Founder, 2026-12-14: "halo infinite insider isnt a game": the test
	// build is Halo Infinite, by name and key, not a game of its own.
	if len(ev) != 1 || ev[0].Game.Key != "steam-1240440" || ev[0].Game.SteamAppID != 1240440 || ev[0].Game.Name != "Halo Infinite" {
		t.Fatalf("insider build should be Halo Infinite (1240440): %+v", ev)
	}
}

// Founder: exit the game and reopen it, the overlay must come up again,
// even when the relaunch is quick or Steam's running flag lags.
func TestWatcherRelaunchIsANewLaunch(t *testing.T) {
	sys, steam, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	now := time.Unix(1_765_000_000, 0)
	tick := func() []Event { now = now.Add(2 * time.Second); return w.Poll(now) }
	gamePath := filepath.Join(steam, "steamapps", "common", "Counter-Strike Global Offensive", "game", "bin", "win64", "cs2.exe")
	sys.procs = []Process{{PID: 200, Exe: "cs2.exe"}}
	sys.paths[200] = gamePath
	sys.steamApp = 730
	tick()
	if ev := tick(); len(ev) != 1 || ev[0].Type != GameStarted {
		t.Fatalf("start: %+v", ev)
	}
	// Exit and immediately relaunch (new PID); Steam's flag never drops.
	sys.procs = []Process{{PID: 300, Exe: "cs2.exe"}}
	sys.paths[300] = gamePath
	var got []EventType
	for i := 0; i < 6; i++ {
		for _, e := range tick() {
			got = append(got, e.Type)
		}
	}
	if len(got) != 2 || got[0] != GameStopped || got[1] != GameStarted {
		t.Fatalf("relaunch must be stop + start, got %v", got)
	}
	// Exit with Steam's flag lagging: still a stop.
	sys.procs = nil
	got = nil
	for i := 0; i < 4; i++ {
		for _, e := range tick() {
			got = append(got, e.Type)
		}
	}
	if len(got) != 1 || got[0] != GameStopped {
		t.Fatalf("exit with a stale Steam flag must stop, got %v", got)
	}
}

// Founder: WoW Forever must not show Retail WoW (editions share wow.exe).
func TestWoWEditionFromInstallPath(t *testing.T) {
	c := cat(t)
	g := c.LookupKey("bnet-wow")
	cases := map[string]string{
		`C:/Program Files (x86)/World of Warcraft/_retail_/Wow.exe`:      "retail",
		`C:/Program Files (x86)/World of Warcraft/_classic_era_/Wow.exe`: "classic",
		`D:/Games/World of Warcraft/_forever_/Wow.exe`:                   "forever",
		`D:/Games/WoW Forever/WowForever.exe`:                            "forever",
	}
	for path, want := range cases {
		ed := g.EditionForPath(path)
		if ed == nil || ed.ID != want {
			t.Errorf("%s -> %+v, want %s", path, ed, want)
		}
	}
	if c.LookupKey("bnet-wow@forever") == nil {
		t.Fatal("edition keys resolve to the game")
	}
}

// Founder 2026-12-07: COD left running in the background kept the briefing
// on COD. The game on screen is the one being played.
func TestForegroundGameWins(t *testing.T) {
	sys, steam, lib2 := fixture(t)
	w := NewWatcher(sys, cat(t))
	now := time.Unix(1_765_000_000, 0)
	tick := func() []Event { now = now.Add(2 * time.Second); return w.Poll(now) }
	cs2 := filepath.Join(steam, "steamapps", "common", "Counter-Strike Global Offensive", "game", "bin", "win64", "cs2.exe")
	bg3 := filepath.Join(lib2, "steamapps", "common", "Baldurs Gate 3", "bin", "bg3.exe")
	sys.procs = []Process{{PID: 200, Exe: "cs2.exe"}}
	sys.paths[200] = cs2
	tick()
	if ev := tick(); len(ev) != 1 || ev[0].Game.Key != "steam-730" {
		t.Fatalf("CS2 starts: %+v", ev)
	}
	// BG3 starts and takes the screen; CS2 keeps running behind it.
	sys.procs = append(sys.procs, Process{PID: 300, Exe: "bg3.exe"})
	sys.paths[300] = bg3
	sys.fullPID = 300
	if ev := tick(); len(ev) != 0 {
		t.Fatalf("switch is debounced: %+v", ev)
	}
	ev := tick()
	if len(ev) != 1 || ev[0].Type != GameStarted || ev[0].Game.Key != "steam-1086940" {
		t.Fatalf("BG3 on screen becomes the game: %+v", ev)
	}
	if a := w.Active(); a == nil || a.Key != "steam-1086940" {
		t.Fatalf("active = %+v", a)
	}
	// Back to CS2 on screen.
	sys.fullPID = 200
	tick()
	if ev := tick(); len(ev) != 1 || ev[0].Game.Key != "steam-730" {
		t.Fatalf("back to CS2: %+v", ev)
	}
	// Not fullscreen (alt-tabbed to the desktop): no flapping.
	sys.fullPID = 0
	for i := 0; i < 3; i++ {
		if ev := tick(); len(ev) != 0 {
			t.Fatalf("desktop focus changes nothing: %+v", ev)
		}
	}

	// Both already running when AFKed looks: the one on screen is picked.
	sys2, steam2, lib22 := fixture(t)
	w2 := NewWatcher(sys2, cat(t))
	sys2.procs = []Process{{PID: 200, Exe: "cs2.exe"}, {PID: 300, Exe: "bg3.exe"}}
	sys2.paths[200] = filepath.Join(steam2, "steamapps", "common", "Counter-Strike Global Offensive", "game", "bin", "win64", "cs2.exe")
	sys2.paths[300] = filepath.Join(lib22, "steamapps", "common", "Baldurs Gate 3", "bin", "bg3.exe")
	sys2.fullPID = 300
	w2.Poll(now)
	if ev := w2.Poll(now.Add(2 * time.Second)); len(ev) != 1 || ev[0].Game.Key != "steam-1086940" {
		t.Fatalf("foreground game picked at start: %+v", ev)
	}
}

// Founder 2026-12-07: a friend playing WoW Forever got only "Epic Games
// Launcher". A launcher's own programs are never games, and a recognised
// game always beats a guessed one.
func TestLauncherProgramsNeverGames(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	for pid, p := range map[uint32]string{
		10: `C:\Program Files (x86)\Epic Games\Launcher\Engine\Binaries\Win64\UnrealCEFSubProcess.exe`,
		11: `C:\Program Files (x86)\Epic Games\Launcher\Portal\Binaries\Win64\EpicHelperX.exe`,
		12: `C:\Program Files (x86)\Epic Games\Launcher\Portal\Extras\Overlay\EOSOverlayRenderer-Win64-Shipping.exe`,
		13: `C:\Program Files\Rockstar Games\Launcher\LauncherHelper.exe`,
		14: `C:\Riot Games\Riot Client\RiotClientHelper.exe`,
		15: `C:\Program Files (x86)\Steam\bin\cef\cef.win7x64\steamhelper.exe`,
	} {
		exe := filepath.Base(strings.ReplaceAll(p, `\`, "/"))
		sys.procs = append(sys.procs, Process{PID: pid, Exe: exe})
		sys.paths[pid] = p
	}
	for i := 0; i < 3; i++ {
		if ev := w.Poll(now.Add(time.Duration(i) * time.Second)); len(ev) != 0 {
			t.Fatalf("a launcher's own programs are not games: %+v", ev)
		}
	}
	// WoW Forever starts (windowed: no fullscreen hint).
	sys.procs = append(sys.procs, Process{PID: 20, Exe: "Wow.exe"})
	sys.paths[20] = `C:\Program Files (x86)\World of Warcraft\_forever_\Wow.exe`
	ev := w.Poll(now.Add(5 * time.Second))
	if len(ev) != 1 || ev[0].Game.Key != "bnet-wow@forever" {
		t.Fatalf("WoW Forever detected: %+v", ev)
	}
	// Games inside a launcher's games folder still count.
	if InLauncherApp(NormPath(`C:\Program Files (x86)\Ubisoft\Ubisoft Game Launcher\games\Far Cry 6\bin\FarCry6.exe`)) ||
		InLauncherApp(NormPath(`D:\SteamLibrary\steamapps\common\Hades\Hades.exe`)) ||
		InLauncherApp(NormPath(`C:\Program Files\Epic Games\Fortnite\FortniteGame\Binaries\Win64\FortniteClient-Win64-Shipping.exe`)) {
		t.Fatal("games in launcher game folders are still games")
	}
}

func TestRecognisedGameBeatsGuess(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	// A guessed game (Unreal shipping build) is running...
	sys.procs = []Process{{PID: 30, Exe: "Thing-Win64-Shipping.exe"}}
	sys.paths[30] = `D:\Stuff\Thing\Binaries\Win64\Thing-Win64-Shipping.exe`
	if ev := w.Poll(now); len(ev) != 1 || ev[0].Game.Source != "engine" {
		t.Fatalf("guess: %+v", ev)
	}
	// ...then WoW starts windowed: the recognised game takes over.
	sys.procs = append(sys.procs, Process{PID: 20, Exe: "Wow.exe"})
	sys.paths[20] = `C:\Program Files (x86)\World of Warcraft\_forever_\Wow.exe`
	if ev := w.Poll(now.Add(2 * time.Second)); len(ev) != 1 || ev[0].Game.Key != "bnet-wow@forever" {
		t.Fatalf("recognised game wins: %+v", ev)
	}
	// Both present from the start: the recognised one is picked.
	w2 := NewWatcher(sys, cat(t))
	w2.Confirm = 1
	if ev := w2.Poll(now.Add(4 * time.Second)); len(ev) != 1 || ev[0].Game.Key != "bnet-wow@forever" {
		t.Fatalf("recognised first: %+v", ev)
	}
}

// Founder 2026-12-07: Black Ops 7 showed as "cod25" with no sources.
func TestBlackOps7(t *testing.T) {
	sys, steam, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	sys.procs = []Process{{PID: 50, Exe: "cod25.exe"}}
	sys.paths[50] = `C:\Program Files (x86)\Call of Duty\_retail_\cod25\cod25.exe`
	ev := w.Poll(now)
	if len(ev) != 1 || ev[0].Game.Key != "steam-1938090@bo7" || ev[0].Game.Name != "Call of Duty: Black Ops 7" {
		t.Fatalf("Battle.net install: %+v", ev)
	}
	// Steam: inside the Call of Duty HQ folder, still Black Ops 7.
	write(t, filepath.Join(steam, "steamapps", "appmanifest_1938090.acf"), acf("1938090", "Call of Duty", "Call of Duty HQ"))
	sys2, _, _ := sys, 0, 0
	w2 := NewWatcher(sys2, cat(t))
	w2.Confirm = 1
	sys2.procs = []Process{{PID: 51, Exe: "cod25.exe"}}
	sys2.paths[51] = filepath.Join(steam, "steamapps", "common", "Call of Duty HQ", "cod25.exe")
	ev = w2.Poll(now)
	if len(ev) != 1 || ev[0].Game.Key != "steam-1938090@bo7" {
		t.Fatalf("Steam HQ install: %+v", ev)
	}
}

// COD: Black Ops 7 never hands back to the Call of Duty HQ shell.
func TestNoSwitchBackToFamilyHub(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	now := time.Unix(1_765_000_000, 0)
	sys.procs = []Process{{PID: 50, Exe: "cod25.exe"}, {PID: 51, Exe: "cod.exe"}}
	sys.paths[50] = `C:\Program Files (x86)\Call of Duty\_retail_\cod25\cod25.exe`
	sys.paths[51] = `C:\Program Files (x86)\Call of Duty\_retail_\cod.exe`
	sys.fullPID = 50
	if ev := w.Poll(now); len(ev) != 1 || ev[0].Game.Key != "steam-1938090@bo7" {
		t.Fatalf("Black Ops 7 on screen: %+v", ev)
	}
	sys.fullPID = 51 // the HQ shell takes the screen for a moment
	for i := 1; i < 4; i++ {
		if ev := w.Poll(now.Add(time.Duration(i) * 2 * time.Second)); len(ev) != 0 {
			t.Fatalf("no hand-back to the hub: %+v", ev)
		}
	}
}

// Real-Windows self-test 2026-12-08: Diagnose (used by the self-test and
// reports) said "World of Warcraft" for WoW Forever while Poll said WoW
// Forever. Both must resolve editions the same way.
func TestDiagnoseResolvesEditions(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	sys.procs = []Process{{PID: 20, Exe: "Wow.exe"}}
	sys.paths[20] = `C:\Users\runner\selftest\scenarios\World of Warcraft\_forever_\Wow.exe`
	games, _ := w.Diagnose(time.Unix(1_765_000_000, 0))
	if len(games) != 1 || games[0].Key != "bnet-wow@forever" {
		t.Fatalf("Diagnose: %+v", games)
	}
}

// Other stores' folder layouts (mirrors the real-Windows self-test).
func TestOtherStoresLayouts(t *testing.T) {
	sys, _, _ := fixture(t)
	w := NewWatcher(sys, cat(t))
	cases := []struct{ path, want string }{
		{`C:\Program Files\EA Games\Battlefield 2042\BF2042.exe`, "steam-1517290"},
		{`C:\Program Files\Electronic Arts\EA Desktop\EA Desktop\EADesktopHelper.exe`, ""},
		{`C:\Program Files (x86)\Ubisoft\Ubisoft Game Launcher\games\Tom Clancy's Rainbow Six Siege\RainbowSix.exe`, "steam-359550"},
		{`C:\Program Files (x86)\Ubisoft\Ubisoft Game Launcher\UbisoftHelper.exe`, ""},
		{`C:\Program Files (x86)\GOG Galaxy\Games\The Witcher 3 Wild Hunt\bin\x64\witcher3.exe`, "steam-292030"},
		{`C:\Program Files (x86)\GOG Galaxy\GalaxyHelper.exe`, ""},
		{`C:\XboxGames\Forza Horizon 5\Content\ForzaHorizon5.exe`, "steam-1551360"},
	}
	for i, c := range cases {
		pid := uint32(900 + i)
		sys.procs = append(sys.procs, Process{PID: pid, Exe: filepath.Base(strings.ReplaceAll(c.path, `\`, "/"))})
		sys.paths[pid] = c.path
	}
	games, _ := w.Diagnose(time.Unix(1_765_000_000, 0))
	got := map[uint32]string{}
	for _, g := range games {
		got[g.PID] = g.Key
	}
	for i, c := range cases {
		if k := got[uint32(900+i)]; k != c.want {
			t.Errorf("%s: got %q, want %q", c.path, k, c.want)
		}
	}
}

// TestCod25IsBlackOps7 (founder, 2026-12-10: "why does this say COD 25?"):
// Black Ops 7 runs as cod25.exe inside Call of Duty HQ. A Battle.net
// "Call of Duty" install, a product-code library name and an exe variant
// all name the specific game.
func TestCod25IsBlackOps7(t *testing.T) {
	root := t.TempDir()
	for name, tc := range map[string]struct {
		lib InstalledGame
		exe string
	}{
		"battle.net hub":       {InstalledGame{Key: "bnet-call-of-duty", Name: "Call of Duty", Launcher: "battlenet", InstallDir: NormPath(filepath.Join(root, "Call of Duty"))}, "cod25.exe"},
		"product code library": {InstalledGame{Key: "bnet-cod25", Name: "cod25", Launcher: "battlenet", InstallDir: NormPath(filepath.Join(root, "Call of Duty"))}, "cod25.exe"},
		"exe variant":          {InstalledGame{}, "cod25_ship.exe"},
	} {
		sys, _, _ := fixture(t)
		if tc.lib.Key != "" {
			sys.launch = []InstalledGame{tc.lib}
		}
		w := NewWatcher(sys, cat(t))
		w.Confirm = 1
		sys.procs = []Process{{PID: 25, Exe: tc.exe}}
		sys.paths[25] = filepath.Join(root, "Call of Duty", "_retail_", tc.exe)
		ev := w.Poll(time.Unix(1_765_000_000, 0))
		if len(ev) != 1 || ev[0].Game.Name != "Call of Duty: Black Ops 7" {
			t.Errorf("%s: got %+v", name, ev)
		}
	}
}

// TestOneIdentityPerGame (v0.71 P0.2): Black Ops 7 is a title of the Call
// of Duty hub, whichever way it's seen; launcher entries that aren't games
// stay out of My Games.
func TestOneIdentityPerGame(t *testing.T) {
	sys, _, _ := fixture(t)
	now := time.Unix(1_765_000_000, 0)
	// Steam flags the hub app while Black Ops 7 runs: one game, the title.
	w := NewWatcher(sys, cat(t))
	w.Confirm = 1
	sys.procs = []Process{{PID: 50, Exe: "cod25.exe"}}
	sys.paths[50] = `C:\Games\Call of Duty\_retail_\cod25\cod25.exe`
	sys.steamApp = 1938090
	if ev := w.Poll(now); len(ev) != 1 || ev[0].Game.Key != "steam-1938090@bo7" {
		t.Fatalf("hub flag + BO7: %+v", ev)
	}
	// Steam flags Black Ops 7's own app with nothing else seen: still the title.
	sys.procs, sys.steamApp = nil, 3606480
	w2 := NewWatcher(sys, cat(t))
	w2.Confirm = 1
	if ev := w2.Poll(now); len(ev) != 1 || ev[0].Game.Key != "steam-1938090@bo7" || ev[0].Game.Name != "Call of Duty: Black Ops 7" {
		t.Fatalf("BO7 app flag: %+v", ev)
	}
	// Black Ops 6 inside the HQ folder is the hub's other title.
	sys.steamApp = 0
	sys.procs = []Process{{PID: 52, Exe: "cod24-cod.exe"}}
	sys.paths[52] = `C:\Games\Call of Duty\_retail_\cod24\cod24-cod.exe`
	w3 := NewWatcher(sys, cat(t))
	w3.Confirm = 1
	if ev := w3.Poll(now); len(ev) != 1 || ev[0].Game.Key != "steam-1938090@bo6" {
		t.Fatalf("BO6: %+v", ev)
	}
	// Library: canonical keys, no playtests or raw Epic IDs, no duplicates.
	sys.procs = nil
	sys.launch = []InstalledGame{
		{Key: "steam-3606480", Name: "Call of Duty: Black Ops 7", InstallDir: "c:/a", Launcher: "steam", SteamAppID: 3606480},
		{Key: "bnet-cod25", Name: "Black Ops 7", InstallDir: "c:/b"},
		{Key: "ea-battlefield-2042-technical-playtest", Name: "Battlefield 2042 Technical Playtest", InstallDir: "c:/c"},
		{Key: "epic-0a2d9f6403244d12969e11da6713137b", Name: "0a2d9f6403244d12969e11da6713137b", InstallDir: "c:/d"},
	}
	w4 := NewWatcher(sys, cat(t))
	var keys []string
	for _, g := range w4.Library(now) {
		if g.InstallDir >= "c:/a" && g.InstallDir <= "c:/d" {
			keys = append(keys, g.Key)
		}
	}
	if len(keys) != 1 || keys[0] != "steam-1938090@bo7" {
		t.Errorf("library: %v", keys)
	}
}

// TestNotAGame: servers and tools aren't games; real games with such
// words in their name still are. (Test builds are the main game:
// TestTestBuildsUseMainGameNews.)
func TestNotAGame(t *testing.T) {
	for _, n := range []string{"ARK Dedicated Server", "Palworld Dedicated Server", "Skyrim Creation Kit", "Source SDK", "DOOM Soundtrack"} {
		if !NotAGame(n) {
			t.Errorf("%q isn't a game", n)
		}
	}
	for _, n := range []string{"Halo Infinite", "Insider Trading Simulator", "Counter-Strike 2", "Test Drive Unlimited Solar Crown", "Escape from Tarkov", "Server Simulator", "Halo Infinite - Insider"} {
		if NotAGame(n) {
			t.Errorf("%q is a game", n)
		}
	}
}
