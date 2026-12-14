package app

import (
	"afked/internal/briefing"
	"afked/internal/detect"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"afked/internal/buildlab"
	"afked/internal/xp"
)

// Build Lab (ADR-0023): the universal My Builds library (builds.json, local)
// and its XP. Every change goes through here so XP stays idempotent: it pays
// for a unique valid configuration, never for autosaves or renames.

var labMu sync.Mutex

const buildsFile = "builds.json"

func (a *App) lab() *buildlab.Library {
	if a.library == nil {
		var l buildlab.Library
		_ = a.Store.LoadJSON(buildsFile, &l)
		l.Version = 1
		if l.Used == nil {
			l.Used = map[string]bool{}
		}
		a.library = &l
	}
	return a.library
}

func (a *App) saveLab() {
	if err := a.Store.SaveJSON(buildsFile, a.library); err != nil {
		a.Log("save builds: %v", err)
	}
}

// Library: a copy of every build.
func (a *App) Library() buildlab.Library {
	labMu.Lock()
	defer labMu.Unlock()
	l := *a.lab()
	l.Builds = append([]buildlab.Build{}, l.Builds...)
	return l
}

// UseTool: the player opened a tool for a game (first use pays once).
func (a *App) UseTool(tool, game string) {
	labMu.Lock()
	l := a.lab()
	k := tool + "|" + game
	first := !l.Used[k]
	l.Used[k] = true
	if first {
		a.saveLab()
	}
	labMu.Unlock()
	if first {
		a.Award(xp.Event{ID: "tool:" + k, Kind: xp.BuildTool, Game: game, Content: "tool:" + k})
	}
}

// SaveBuild stores a build (new or edited) and returns the saved copy.
func (a *App) SaveBuild(b buildlab.Build) buildlab.Build {
	labMu.Lock()
	l := a.lab()
	_, old := l.Find(b.ID)
	wasImported := old != nil && old.Imported
	oldHash := ""
	if old != nil {
		oldHash = old.Config.Hash(old.Tool, old.Game)
	}
	saved := l.Save(b, a.Now())
	a.saveLab()
	labMu.Unlock()
	h := saved.Config.Hash(saved.Tool, saved.Game)
	if saved.Status == buildlab.Valid && h != oldHash {
		a.Award(xp.Event{ID: "build:" + h, Kind: xp.BuildValid, Game: saved.Game, Content: "build:" + h})
		if wasImported {
			a.Award(xp.Event{ID: "custom:" + saved.ID + ":" + h, Kind: xp.BuildCustomize, Game: saved.Game, Content: "custom:" + saved.ID})
		}
	}
	return saved
}

// DuplicateBuild / DeleteBuild / FavoriteBuild.
func (a *App) DuplicateBuild(id string) (buildlab.Build, bool) {
	labMu.Lock()
	defer labMu.Unlock()
	b, ok := a.lab().Duplicate(id, a.Now())
	if ok {
		a.saveLab()
	}
	return b, ok
}

func (a *App) DeleteBuild(id string) bool {
	labMu.Lock()
	defer labMu.Unlock()
	ok := a.lab().Delete(id)
	if ok {
		a.saveLab()
	}
	return ok
}

func (a *App) FavoriteBuild(id string) {
	labMu.Lock()
	defer labMu.Unlock()
	if _, b := a.lab().Find(id); b != nil {
		b.Favorite = !b.Favorite
		a.saveLab()
	}
}

// ImportBuild: a code, a link or a file's contents, as a new build.
func (a *App) ImportBuild(text string) (buildlab.Build, error) {
	var p buildlab.Payload
	var err error
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		p, err = buildlab.ReadFile([]byte(text))
	} else {
		p, err = buildlab.Decode(text)
	}
	if err != nil {
		return buildlab.Build{}, err
	}
	name := p.Game
	if a.CatalogGame != nil {
		if n, _, ok := a.CatalogGame(p.Game); ok {
			name = n
		}
	}
	labMu.Lock()
	b, err := a.lab().Import(p, name, a.Now())
	if err == nil {
		a.saveLab()
	}
	labMu.Unlock()
	if err == nil {
		h := b.Config.Hash(b.Tool, b.Game)
		a.Award(xp.Event{ID: "import:" + h, Kind: xp.BuildImport, Game: b.Game, Content: "import:" + h})
	}
	return b, err
}

// BuildCompared: two builds were compared (unique pair).
func (a *App) BuildCompared(x, y buildlab.Build) {
	h1, h2 := x.Config.Hash(x.Tool, x.Game), y.Config.Hash(y.Tool, y.Game)
	if h2 < h1 {
		h1, h2 = h2, h1
	}
	a.Award(xp.Event{ID: "cmp:" + h1 + h2, Kind: xp.BuildCompare, Game: x.Game, Content: "cmp:" + h1 + h2})
}

// BuildShared: a build's code, link, file or image was made (a copy isn't
// proof anyone opened it; once a week pays).
func (a *App) BuildShared(b buildlab.Build) {
	h := b.Config.Hash(b.Tool, b.Game)
	a.Award(xp.Event{ID: "bshare:" + h, Kind: xp.BuildShare, Game: b.Game, Content: "bshare:" + h})
}

// ExportBuildFile writes a .afkedbuild file to Documents\AFKed Builds and
// returns its path.
func (a *App) ExportBuildFile(b buildlab.Build) (string, error) {
	data, err := buildlab.FileOf(b)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(userDir("Documents"), "AFKed Builds")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, safeName(b.Name)+".afkedbuild")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return "", err
	}
	a.BuildShared(b)
	return p, nil
}

// ExportBuildImage writes a share image (PNG bytes from the overlay's
// renderer) next to the files.
func (a *App) ExportBuildImage(b buildlab.Build, png []byte) (string, error) {
	if len(png) == 0 {
		return "", fmt.Errorf("no image")
	}
	dir := filepath.Join(userDir("Pictures"), "AFKed")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, safeName(b.Name)+".png")
	if err := os.WriteFile(p, png, 0o644); err != nil {
		return "", err
	}
	a.BuildShared(b)
	return p, nil
}

func userDir(name string) string {
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, name)
	}
	return os.TempDir()
}

// safeName: letters, digits, spaces and . _ - only.
func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == ' ', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		out = "AFKed build"
	}
	if len(out) > 60 {
		out = out[:60]
	}
	return out
}

// labLive: the games Build Lab's tools are ready for (founder, 2026-12-14:
// "I only want COD and WOW Forever build lab showing right now").
func labLive(key string) bool {
	base, _, _ := strings.Cut(key, "@")
	return base == "steam-1938090" || key == "bnet-wow@forever"
}

// labSoon: popular games listed as "Coming soon"; any other game isn't
// listed at all ("it should only be popular games, not like bad company
// 2"). Path of Exile 2, not the original: "path of exile 2 is what most
// people play now".
var labSoon = map[string]bool{
	"bnet-wow": true, "ggg-poe2": true, "epic-fortnite": true, "riot-lol": true, "riot-valorant": true, "riot-tft": true,
	"steam-730": true, "steam-570": true, "steam-1172470": true, "bnet-overwatch2": true, "steam-2767030": true,
	"steam-1085660": true, "bnet-diablo4": true, "steam-1422450": true, "steam-359550": true, "steam-578080": true,
	"steam-230410": true, "steam-3932890": true, "steam-252490": true, "steam-1245620": true, "steam-553850": true,
	"steam-2246340": true, "steam-1808500": true, "steam-2073850": true, "bnet-wowclassic": true,
}

// LabSoon: a popular game whose Build Lab is still to come.
func LabSoon(key string) bool {
	base, _, _ := strings.Cut(key, "@")
	return !labLive(key) && labSoon[base]
}

// LabGames: games Build Lab can work on (the live ones, the current game
// first), then the popular games still to come; yours first in each.
func (a *App) LabGames(current string, all []LabGameInfo) []LabGameInfo {
	var live, soon []LabGameInfo
	for _, g := range a.labGamesAll(current, all) {
		switch {
		case labLive(g.Key):
			live = append(live, g)
		case LabSoon(g.Key):
			g.Soon = true
			soon = append(soon, g)
		}
	}
	return append(live, soon...)
}

func (a *App) labGamesAll(current string, all []LabGameInfo) []LabGameInfo {
	a.mu.Lock()
	mine := a.myGamesLocked()
	a.mu.Unlock()
	seen := map[string]bool{}
	var out []LabGameInfo
	byKey := map[string]LabGameInfo{}
	for _, g := range all {
		byKey[g.Key] = g
	}
	add := func(key, name string) {
		if seen[key] {
			return
		}
		seen[key] = true
		g, ok := byKey[key]
		if !ok {
			g = LabGameInfo{Key: key}
			if a.GameTags != nil {
				g.Tags = a.GameTags(key)
			}
		}
		if name != "" {
			g.Name = name
		}
		if g.Name == "" {
			g.Name = key
		}
		out = append(out, g)
	}
	if current != "" {
		name := ""
		for _, g := range mine {
			if g.Key == current {
				name = g.Name
			}
		}
		add(current, name)
	}
	for _, g := range mine {
		add(g.Key, g.Name)
	}
	for _, g := range all {
		add(g.Key, g.Name)
	}
	return out
}

// LabGameInfo: a game as Build Lab sees it.
type LabGameInfo struct {
	Key, Name string
	Soon      bool // listed, its tools still to come
	Tags      []string
	Kinds     []string
	Modes     []string
}

// LabBriefing: a game's saved briefing for Build Lab, when the game picked
// in Build Lab isn't the one on screen (audit P0-2: "Top loadouts right
// now" read the open game's briefing, so another game showed none). From
// the local cache only: nothing is fetched.
func (a *App) LabBriefing(key string) (briefing.Briefing, bool) {
	base, _, _ := strings.Cut(key, "@")
	a.mu.Lock()
	if a.active != nil && a.active.current.GameKey != "" {
		if k, _, _ := strings.Cut(a.active.current.GameKey, "@"); k == base {
			b := a.active.current
			a.mu.Unlock()
			return b, true
		}
	}
	gs := a.state.Games[base]
	if gs == nil {
		gs = a.state.Games[key]
	}
	a.mu.Unlock()
	if gs == nil {
		return briefing.Briefing{}, false
	}
	c := a.Store.LoadNews(base)
	if c == nil || len(c.Items) == 0 {
		return briefing.Briefing{}, false
	}
	return a.build(detect.Game{Key: base, Name: gs.Name, SteamAppID: gs.SteamAppID}, c.Items, c.FetchedAt, false, false), true
}
