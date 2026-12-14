package detect

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"afked/internal/catalog"
)

// Process is the minimum we learn about a running process: its id and image
// file name. The full image path is fetched lazily, once per new process.
// Nothing else is ever read from another process — no memory, no handles
// beyond PROCESS_QUERY_LIMITED_INFORMATION, no injection.
type Process struct {
	PID uint32
	Exe string
}

// System abstracts the OS so detection logic is testable on any platform.
type System interface {
	Processes() ([]Process, error)
	ProcessPath(pid uint32) string // "" if unavailable
	SteamRunningAppID() int        // Steam's own "game running" flag; 0 if none
	SteamPath() string
	EpicManifestDir() string

	// LauncherGames returns installs from other launchers (GOG, EA, Ubisoft,
	// Rockstar, Battle.net, Riot, Xbox/Game Pass). Read-only.
	LauncherGames() []InstalledGame
	// WindowsGameExes returns exe paths Windows itself has recognised as
	// games (Game Bar / Game Mode list, HKCU\System\GameConfigStore).
	WindowsGameExes() []string
	// ExeDisplayName returns the product name stored in an exe file's
	// version resource ("" if none). Reads the file on disk, not the process.
	ExeDisplayName(path string) string
	// ForegroundFullscreenPID returns the PID owning the foreground window
	// when it is fullscreen (exclusive or borderless), else 0.
	ForegroundFullscreenPID() uint32
}

// Game is a recognised, running game.
type Game struct {
	Key        string
	Name       string
	SteamAppID int
	PID        uint32 // 0 when known only via Steam's running flag
	Source     string // "steam-flag" | "library" | "catalog" | "windows" | "engine" | "fullscreen"
}

// EventType distinguishes game start and stop.
type EventType int

const (
	GameStarted EventType = iota + 1
	GameStopped
)

// Event is emitted by the watcher when the active game changes.
type Event struct {
	Type EventType
	Game Game
	At   time.Time
}

// Watcher polls the process list and emits start/stop events. One game is
// "active" at a time; that is the game the overlay briefs.
type Watcher struct {
	notGames     map[int]bool    // library apps that are servers or tools by name
	staleSteamID int             // Steam still flags an app whose processes exited
	activePIDs   map[uint32]bool // processes of the active game (exit/relaunch detection)
	sys          System
	cat          *catalog.Catalog

	// Confirm is how many consecutive polls a change must persist before it
	// is reported. Filters out launcher stubs and crash-and-restart blips.
	Confirm int
	// DeepInspection allows reading file names next to an unknown exe and
	// its version resource. Off by default (no game-file inspection).
	DeepInspection bool

	mu        sync.Mutex
	library   []InstalledGame
	byAppID   map[int]InstalledGame
	libLoaded time.Time
	libForced time.Time
	pidCache  map[uint32]pidInfo
	winGames  map[string]bool // normalised exe paths from Windows' game list
	active    *Game
	candKey   string
	candCount int
	missCount int
	// switchKey/switchCount: another running game holding the foreground
	// (the player moved on while the previous game is still running).
	switchKey   string
	switchCount int
	LibraryTTL  time.Duration
}

type pidInfo struct {
	exe   string
	match *Game
	weak  *Game // game-like but unconfirmed: becomes a game if it goes fullscreen
}

// NewWatcher creates a watcher.
func NewWatcher(sys System, cat *catalog.Catalog) *Watcher {
	return &Watcher{sys: sys, cat: cat, Confirm: 2, pidCache: map[uint32]pidInfo{}, LibraryTTL: 15 * time.Minute}
}

// Library returns the current installed-games snapshot (refreshing if stale).
func (w *Watcher) Library(now time.Time) []InstalledGame {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ensureLibrary(now, false)
	// One identity per game (v0.71 P0.2): canonical keys, no duplicates,
	// no playtests or servers. The scan itself keeps launcher keys (it
	// matches install folders).
	out := make([]InstalledGame, 0, len(w.library))
	seen := map[string]bool{}
	for _, g := range w.library {
		if w.cat.NotAGame(g.Key, g.Name) {
			continue
		}
		if ck := w.cat.Canonical(g.Key); ck != g.Key {
			g.Key = ck
			if n := w.cat.NameFor(ck); n != "" {
				g.Name = n
			}
		}
		if seen[g.Key] {
			continue
		}
		seen[g.Key] = true
		out = append(out, g)
	}
	return out
}

func (w *Watcher) ensureLibrary(now time.Time, force bool) {
	if !force && !w.libLoaded.IsZero() && now.Sub(w.libLoaded) < w.LibraryTTL {
		return
	}
	lib := append(ScanSteam(w.sys.SteamPath()), ScanEpic(w.sys.EpicManifestDir())...)
	lib = append(lib, w.sys.LauncherGames()...)
	w.winGames = map[string]bool{}
	for _, p := range w.sys.WindowsGameExes() {
		if n := NormPath(p); n != "" {
			w.winGames[n] = true
		}
	}
	// One entry per install dir; earlier sources (Steam, Epic) win over
	// registry duplicates of the same install.
	seen := map[string]bool{}
	uniq := lib[:0]
	for _, g := range lib {
		if g.InstallDir == "" || seen[g.InstallDir] {
			continue
		}
		seen[g.InstallDir] = true
		uniq = append(uniq, g)
	}
	lib = uniq
	// Longest install dir first so nested installs match the most specific.
	sort.SliceStable(lib, func(i, j int) bool { return len(lib[i].InstallDir) > len(lib[j].InstallDir) })
	w.library = lib
	w.byAppID = map[int]InstalledGame{}
	w.notGames = map[int]bool{}
	for i := range lib {
		if NotAGame(lib[i].Name) {
			lib[i].Tool = true // a server or tool, never briefed (founder, 2026-12-14)
			if lib[i].SteamAppID != 0 {
				w.notGames[lib[i].SteamAppID] = true
			}
		}
		if lib[i].SteamAppID != 0 && w.cat.IgnoredSteamApp(lib[i].SteamAppID) {
			lib[i].Tool = true
		}
	}
	for _, g := range lib {
		if g.SteamAppID != 0 {
			w.byAppID[g.SteamAppID] = g
		}
	}
	w.libLoaded = now
	w.pidCache = map[uint32]pidInfo{} // re-identify with fresh library
}

// identify maps one process to a game. It returns (game, nil) when
// confirmed, (nil, weak) when the exe looks like a game but needs the
// fullscreen signal, or (nil, nil).
func (w *Watcher) identify(p Process, now time.Time) (*Game, *Game) {
	exe := strings.ToLower(p.Exe)
	if exe == "" || w.cat.IgnoredExe(exe) {
		return nil, nil
	}
	raw := w.sys.ProcessPath(p.PID)
	full := NormPath(raw)
	if full != "" {
		if strings.Contains(full, ":/windows/") || strings.HasPrefix(full, "/windows/") {
			return nil, nil // OS components are never games
		}
		if InLauncherApp(full) {
			return nil, nil // a launcher's own programs (helpers, overlays, web views)
		}
		// Steam tools stay ignored even when Steam's library can't be read.
		if i := strings.Index(full, "/steamapps/common/"); i >= 0 {
			rest := full[i+len("/steamapps/common/"):]
			if j := strings.IndexByte(rest, '/'); j > 0 && w.cat.IgnoredSteamDir(rest[:j]) {
				return nil, nil
			}
		}
		// 1. Launcher libraries (Steam, Epic, GOG, EA, Ubisoft, Rockstar,
		//    Battle.net, Riot, Xbox).
		for _, g := range w.library {
			if g.InstallDir != "" && strings.HasPrefix(full, g.InstallDir+"/") {
				if w.ignored(g.SteamAppID) {
					return nil, nil
				}
				// Hubs install several games in one folder (Call of Duty HQ:
				// cod24 = Black Ops 6, cod25 = Black Ops 7): the catalog's exact
				// exe match names the specific game.
				// The catalog's exact exe match also beats a non-Steam library
				// entry (Battle.net lists Call of Duty HQ installs by product
				// code: founder 2026-12-10, "why does this say COD 25?").
				if cg, hub := w.cat.ByExe(exe), w.cat.BySteamAppID(g.SteamAppID); cg != nil && cg.SteamAppID != 0 && cg.SteamAppID != g.SteamAppID && (hub == nil || !hasExe(hub.Exe, exe)) && (hub != nil || (g.SteamAppID == 0 && w.cat.ByName(g.Name) != cg)) {
					return &Game{Key: "steam-" + strconv.Itoa(cg.SteamAppID), Name: cg.Name, SteamAppID: cg.SteamAppID, PID: p.PID, Source: "library"}, nil
				}
				id := g.SteamAppID
				if id == 0 {
					id = w.steamIDFor(g.Name)
				} else if base := BaseGameName(g.Name); base != g.Name {
					// Test builds (e.g. "Halo Infinite - Insider") have their own,
					// usually empty, Steam news page: use the main game's news.
					// It isn't a game of its own (founder, 2026-12-14: "halo
					// infinite insider isnt a game"): it is briefed, and
					// listed, as the main game.
					if main := w.steamIDFor(base); main != 0 {
						return &Game{Key: "steam-" + strconv.Itoa(main), Name: base, SteamAppID: main, PID: p.PID, Source: "library"}, nil
					}
				}
				return &Game{Key: g.Key, Name: w.displayName(g), SteamAppID: id, PID: p.PID, Source: "library"}, nil
			}
		}
		// Unknown install under a Steam library: the library is stale
		// (game installed since last scan). Rescan at most once a minute.
		if strings.Contains(full, "/steamapps/common/") && now.Sub(w.libForced) > time.Minute {
			w.libForced = now
			w.ensureLibrary(now, true)
			return w.identify(p, now)
		}
	}
	// 2. Curated catalog (exe names for launchers without readable
	// libraries). A close variant ("cod25_ship.exe") matches by its stem
	// against the catalog's names and aliases ("cod25" = Black Ops 7).
	cg := w.cat.ByExe(exe)
	if cg == nil {
		if stem := exeStem(exe); len(stem) >= 4 {
			cg = w.cat.ByName(stem)
		}
	}
	if cg != nil {
		g := &Game{Key: cg.ID, Name: cg.Name, SteamAppID: cg.SteamAppID, PID: p.PID, Source: "catalog"}
		if cg.SteamAppID != 0 {
			g.Key = "steam-" + strconv.Itoa(cg.SteamAppID)
		}
		return g, nil
	}
	if full == "" {
		return nil, nil
	}
	// 3. Windows' own game list, 4. engine/launcher-folder evidence.
	generic := func(source string) *Game {
		name := ""
		if w.DeepInspection {
			name = strings.TrimSpace(w.sys.ExeDisplayName(raw))
		}
		if name == "" || len(name) > 60 {
			name = GuessName(raw)
		}
		if name == "" {
			return nil
		}
		// A guessed name that is a catalog name or alias is that game.
		if cg := w.cat.ByName(name); cg != nil {
			g := &Game{Key: cg.ID, Name: cg.Name, SteamAppID: cg.SteamAppID, PID: p.PID, Source: source}
			if cg.SteamAppID != 0 {
				g.Key = "steam-" + strconv.Itoa(cg.SteamAppID)
			}
			return g
		}
		return &Game{Key: "local-" + Slug(name), Name: name, SteamAppID: w.steamIDFor(name), PID: p.PID, Source: source}
	}
	if w.winGames[full] {
		return generic("windows"), nil
	}
	pr := ProbeExe(raw, w.DeepInspection)
	if pr.IsGame() {
		return generic("engine"), nil
	}
	if pr.Score >= 1 {
		return nil, generic("fullscreen")
	}
	return nil, nil
}

// steamIDFor maps a game name to a Steam app so games bought elsewhere still
// get official Steam News (same game, same publisher announcements).
func (w *Watcher) steamIDFor(name string) int {
	n := NormName(name)
	if n == "" {
		return 0
	}
	if cg := w.cat.ByName(name); cg != nil && cg.SteamAppID != 0 {
		return cg.SteamAppID
	}
	for _, g := range w.library {
		if g.SteamAppID != 0 && NormName(g.Name) == n && !w.ignored(g.SteamAppID) {
			return g.SteamAppID
		}
	}
	return 0
}

func (w *Watcher) displayName(g InstalledGame) string {
	if g.SteamAppID != 0 {
		if cg := w.cat.BySteamAppID(g.SteamAppID); cg != nil {
			return cg.Name
		}
	}
	// A launcher's product code that is a catalog alias ("cod25") shows
	// as the game's real name (Call of Duty: Black Ops 7).
	if cg := w.cat.ByName(g.Name); cg != nil && !strings.EqualFold(cg.Name, g.Name) && len(strings.Fields(g.Name)) == 1 {
		return cg.Name
	}
	return g.Name
}

// Poll inspects the system once and returns any confirmed events.
func (w *Watcher) Poll(now time.Time) []Event {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ensureLibrary(now, false)

	procs, err := w.sys.Processes()
	if err != nil {
		return nil
	}
	live := make(map[uint32]bool, len(procs))
	var found []*Game
	pidsFor := map[string][]uint32{} // game key -> its running processes
	weakCount := 0
	for _, p := range procs {
		if p.PID == 0 || p.PID == 4 {
			continue
		}
		live[p.PID] = true
		info, ok := w.pidCache[p.PID]
		if !ok || info.exe != p.Exe { // new process (or PID reused)
			m, weak := w.identifyEdition(p, now)
			info = pidInfo{exe: p.Exe, match: m, weak: weak}
			w.pidCache[p.PID] = info
		}
		if info.match != nil {
			found = append(found, info.match)
			pidsFor[info.match.Key] = append(pidsFor[info.match.Key], p.PID)
		} else if info.weak != nil {
			weakCount++
		}
	}
	// Game-like exes with only one piece of evidence count once they take
	// over the screen. Checked only when such a process exists.
	if weakCount > 0 {
		if fp := w.sys.ForegroundFullscreenPID(); fp != 0 {
			if info := w.pidCache[fp]; info.weak != nil {
				g := *info.weak
				info.match, info.weak = &g, nil // sticky for the process lifetime
				w.pidCache[fp] = info
				found = append(found, &g)
				pidsFor[g.Key] = append(pidsFor[g.Key], fp)
			}
		}
	}
	for pid := range w.pidCache {
		if !live[pid] {
			delete(w.pidCache, pid)
		}
	}

	// Steam's own running-app flag: authoritative for Steam launches and
	// catches games whose exe lives outside the install dir.
	sid := w.sys.SteamRunningAppID()
	if sid != w.staleSteamID {
		w.staleSteamID = 0 // Steam cleared (or changed) its flag
	}
	if id := sid; id != 0 && !w.ignored(id) && id != w.staleSteamID {
		key := w.cat.Canonical("steam-" + strconv.Itoa(id))
		kb, _ := catalog.SplitKey(key)
		has := false
		for _, g := range found {
			// The running title already names it (Steam flags the hub app
			// while Black Ops 7 runs inside it).
			if gb, _ := catalog.SplitKey(g.Key); g.Key == key || gb == kb {
				has = true
				break
			}
		}
		if !has {
			name := "Steam app " + strconv.Itoa(id)
			if lg, ok := w.byAppID[id]; ok {
				name = w.displayName(lg)
			} else if cg := w.cat.BySteamAppID(id); cg != nil {
				name = cg.Name
			}
			if n := w.cat.NameFor(key); n != "" {
				name = n
			}
			found = append([]*Game{{Key: key, Name: name, SteamAppID: id, Source: "steam-flag"}}, found...)
		}
	}

	var events []Event
	if w.active != nil {
		still := false
		for _, g := range found {
			if g.Key == w.active.Key {
				still = true
				break
			}
		}
		// Process-level tracking: when every process we saw for the game has
		// exited, the game was closed, even if Steam's running flag lags or
		// the player relaunched within seconds (then it's a new launch and
		// the briefing shows again).
		if len(w.activePIDs) > 0 {
			alive := false
			for pid := range w.activePIDs {
				if live[pid] {
					alive = true
					break
				}
			}
			if !alive {
				w.missCount++ // debounced like any exit
				if w.missCount >= w.Confirm {
					if w.active.SteamAppID != 0 && sid == w.active.SteamAppID {
						w.staleSteamID = sid // the game's processes are gone; Steam's flag lags
					}
					events = append(events, Event{Type: GameStopped, Game: *w.active, At: now})
					w.active, w.activePIDs, w.missCount = nil, nil, 0
					w.candKey, w.candCount = "", 0
				}
				return events // a relaunch is picked up on the next polls
			}
			for _, pid := range pidsFor[w.active.Key] {
				w.activePIDs[pid] = true // helper processes the game spawns later
			}
		} else if ps := pidsFor[w.active.Key]; len(ps) > 0 {
			w.activePIDs = map[uint32]bool{}
			for _, pid := range ps {
				w.activePIDs[pid] = true
			}
		}
		if still {
			w.missCount = 0
			// Another recognised game took over the screen while this one
			// keeps running in the background (founder, 2026-12-07: COD left
			// open, the briefing kept showing COD): follow the player.
			g := w.foregroundOther(found, w.active.Key)
			if g == nil && guessed(w.active.Source) {
				g = firstConfirmed(found) // a recognised game beats a guess
			}
			if g != nil && w.handOffToHub(w.active.Key, g.Key) {
				g = nil // COD's game -> its launcher shell is not a new game
			}
			if g != nil {
				if g.Key == w.switchKey {
					w.switchCount++
				} else {
					w.switchKey, w.switchCount = g.Key, 1
				}
				if w.switchCount >= w.Confirm {
					ng := *g
					w.active, w.activePIDs = &ng, nil
					if ps := pidsFor[ng.Key]; len(ps) > 0 {
						w.activePIDs = map[uint32]bool{}
						for _, pid := range ps {
							w.activePIDs[pid] = true
						}
					}
					w.switchKey, w.switchCount = "", 0
					w.candKey, w.candCount = "", 0
					return []Event{{Type: GameStarted, Game: ng, At: now}}
				}
			} else {
				w.switchKey, w.switchCount = "", 0
			}
			return nil
		}
		w.missCount++
		if w.missCount >= w.Confirm {
			events = append(events, Event{Type: GameStopped, Game: *w.active, At: now})
			w.active, w.activePIDs = nil, nil
			w.missCount = 0
			w.candKey, w.candCount = "", 0
		}
		return events
	}

	if len(found) == 0 {
		w.candKey, w.candCount = "", 0
		return nil
	}
	// Recognised games (launcher library, catalog, Steam's flag) come
	// before guesses (Windows' game list, engine folders, fullscreen).
	sort.SliceStable(found, func(i, j int) bool { return !guessed(found[i].Source) && guessed(found[j].Source) })
	pick := found[0]
	// Several games running: the one on screen is the one being played.
	if g := w.foregroundOther(found, ""); g != nil {
		pick = g
	}
	if pick.Key == w.candKey {
		w.candCount++
	} else {
		w.candKey, w.candCount = pick.Key, 1
	}
	if w.candCount >= w.Confirm {
		g := *pick
		w.active = &g
		w.activePIDs = nil
		if ps := pidsFor[g.Key]; len(ps) > 0 {
			w.activePIDs = map[uint32]bool{}
			for _, pid := range ps {
				w.activePIDs[pid] = true
			}
		}
		w.candKey, w.candCount = "", 0
		events = append(events, Event{Type: GameStarted, Game: g, At: now})
	}
	return events
}

// guessed: detected from indirect evidence rather than a launcher library,
// the catalog or Steam's own running flag.
func guessed(source string) bool {
	return source == "windows" || source == "engine" || source == "fullscreen"
}

// firstConfirmed returns the first recognised (not guessed) game.
func firstConfirmed(found []*Game) *Game {
	for _, g := range found {
		if !guessed(g.Source) {
			return g
		}
	}
	return nil
}

// foregroundOther returns the recognised game (other than skip) that owns
// the fullscreen foreground window, when more than one game is running.
// Asks Windows only in that case.
func (w *Watcher) foregroundOther(found []*Game, skip string) *Game {
	other := false
	first := ""
	for _, g := range found {
		if first == "" {
			first = g.Key
		}
		if g.Key != first || (skip != "" && g.Key != skip) {
			other = true
			break
		}
	}
	if !other {
		return nil
	}
	fp := w.sys.ForegroundFullscreenPID()
	if fp == 0 {
		return nil
	}
	info := w.pidCache[fp]
	if info.match == nil || info.match.Key == skip {
		return nil
	}
	for _, g := range found {
		if g.Key == info.match.Key {
			return g
		}
	}
	return nil
}

// Active returns the currently active game, if any.
func (w *Watcher) Active() *Game {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active == nil {
		return nil
	}
	g := *w.active
	return &g
}

// Diagnose identifies every running process from scratch and returns the
// confirmed games and the game-like processes still waiting for the
// fullscreen signal. Used by the self-test; not on the hot path.
func (w *Watcher) Diagnose(now time.Time) (games, weak []Game) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ensureLibrary(now, false)
	procs, err := w.sys.Processes()
	if err != nil {
		return nil, nil
	}
	for _, p := range procs {
		if p.PID == 0 || p.PID == 4 {
			continue
		}
		m, wk := w.identifyEdition(p, now)
		if m != nil {
			games = append(games, *m)
		} else if wk != nil {
			weak = append(weak, *wk)
		}
	}
	return games, weak
}

// WindowsGameCount returns how many exes Windows lists as games.
func (w *Watcher) WindowsGameCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.winGames)
}

func hasExe(list []string, exe string) bool {
	for _, e := range list {
		if strings.EqualFold(e, exe) {
			return true
		}
	}
	return false
}

// handOffToHub: switching from a family member to that family's hub
// (e.g. Black Ops 7 -> Call of Duty HQ) is the same play session.
func (w *Watcher) handOffToHub(from, to string) bool {
	ff, _ := w.cat.FamilyOf(from)
	tf, hub := w.cat.FamilyOf(to)
	return ff != "" && ff == tf && hub
}

// identifyEdition is identify plus the edition (WoW Retail / Classic /
// Forever share an exe name; the install path says which one runs). Poll
// and Diagnose both use it, so diagnostics match what the app detects.
func (w *Watcher) identifyEdition(p Process, now time.Time) (*Game, *Game) {
	m, weak := w.identify(p, now)
	m, weak = w.canonical(m), w.canonical(weak)
	if m != nil {
		if _, ed := catalog.SplitKey(m.Key); ed != "" {
			return m, weak // the title is already known (Black Ops 7's exe)
		}
		if cg := w.cat.LookupKey(m.Key); cg != nil && len(cg.Editions) > 0 {
			path := w.sys.ProcessPath(p.PID)
			if ed := cg.EditionForPath(path + "/" + p.Exe); ed != nil {
				g := *m
				g.Key, g.Name = cg.ID+"@"+ed.ID, ed.Name
				m = &g
			}
		}
	}
	return m, weak
}

// canonical: one identity per game (v0.71 P0.2). A key the catalog knows
// (by ID, Steam app, name, alias or exe) becomes its canonical key, so a
// title of a hub is never a game of its own (cod25 → steam-1938090@bo7)
// and "local-…" is only for games the catalog doesn't know. Launcher
// entries that aren't games (playtests, servers, Epic IDs) are dropped.
func (w *Watcher) canonical(g *Game) *Game {
	if g == nil {
		return nil
	}
	if w.cat.NotAGame(g.Key, g.Name) {
		return nil
	}
	ck := w.cat.Canonical(g.Key)
	if ck == g.Key {
		return g
	}
	n := *g
	n.Key = ck
	if name := w.cat.NameFor(ck); name != "" {
		n.Name = name
	}
	if cg := w.cat.LookupKey(ck); cg != nil && cg.SteamAppID != 0 {
		n.SteamAppID = cg.SteamAppID
	}
	return &n
}

// exeStem: an exe name without its extension and build suffix
// ("cod25_ship.exe", "cod25-cod.exe" → "cod25").
func exeStem(exe string) string {
	e := strings.ToLower(strings.TrimSuffix(strings.ToLower(exe), ".exe"))
	if i := strings.IndexAny(e, "_-. "); i > 0 {
		e = e[:i]
	}
	return e
}

// ignored: a Steam app that is never a game: the catalog's list, or a
// library app named as a server or tool.
func (w *Watcher) ignored(id int) bool {
	return id != 0 && (w.cat.IgnoredSteamApp(id) || w.notGames[id])
}

// reNotAGame: launcher entries that install a game's server or tools
// rather than the game. Test builds (Insider, PTR, Playtest) are the game
// itself: see BaseGameName.
var reNotAGame = regexp.MustCompile(`(?i)(\bdedicated server\b|\bserver (tool|manager)s?\b|\b(mod|creation|level|map) (kit|tools?|editor)\b|\bSDK\b|\bbenchmark( tool)?$|\bsoundtrack\b)`)

// NotAGame: the launcher entry is a server or tool, never a game.
func NotAGame(name string) bool { return reNotAGame.MatchString(strings.TrimSpace(name)) }
