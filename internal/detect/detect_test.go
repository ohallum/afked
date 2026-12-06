package detect

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gameintel/internal/catalog"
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
}

func (f *fakeSys) Processes() ([]Process, error) { return f.procs, nil }
func (f *fakeSys) ProcessPath(pid uint32) string { f.pathHits++; return f.paths[pid] }
func (f *fakeSys) SteamRunningAppID() int        { return f.steamApp }
func (f *fakeSys) SteamPath() string             { return f.steam }
func (f *fakeSys) EpicManifestDir() string       { return f.epic }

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
	write(t, filepath.Join(steam, "steamapps", "libraryfolders.vdf"), `"libraryfolders"
{
	"0" { "path" "`+steam+`" }
	"1" { "path" "`+lib2+`" }
}`)
	write(t, filepath.Join(steam, "steamapps", "appmanifest_730.acf"), acf("730", "Counter-Strike 2", "Counter-Strike Global Offensive"))
	write(t, filepath.Join(lib2, "steamapps", "appmanifest_1086940.acf"), acf("1086940", "Baldur's Gate 3", "Baldurs Gate 3"))
	write(t, filepath.Join(lib2, "steamapps", "appmanifest_431960.acf"), acf("431960", "Wallpaper Engine", "wallpaper_engine"))
	epic := filepath.Join(root, "Manifests")
	write(t, filepath.Join(epic, "a.item"), `{"DisplayName":"Fortnite","InstallLocation":"`+filepath.ToSlash(filepath.Join(root, "Epic", "Fortnite"))+`","AppName":"Fortnite","AppCategories":["public","games","applications"]}`)
	write(t, filepath.Join(epic, "b.item"), `{"DisplayName":"Unreal Engine","InstallLocation":"C:/UE","AppName":"UE_5.4","AppCategories":["engines"]}`)
	return &fakeSys{paths: map[uint32]string{}, steam: steam, epic: epic}, steam, lib2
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
