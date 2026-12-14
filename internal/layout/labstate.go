package layout

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"afked/internal/briefing"
	"afked/internal/buildlab"
)

// Build Lab interaction state (ADR-0023). Platform-neutral: the overlay
// forwards clicks as commands and performs the Effects (saving, copying,
// files), so the whole flow is testable here.

// PageBuildLab is the Build Lab page.
const PageBuildLab = "buildlab"

// LabGame: a game Build Lab can work on.
type LabGame struct {
	Key, Name string
	Soon      bool // a popular game whose Build Lab is coming soon
	Tags      []string
	Kinds     []string // the game's intelligence topic kinds
	Modes     []string // modes whose advice doesn't mix
}

// LabState is Build Lab's UI state.
type LabState struct {
	Game        LabGame
	Games       []LabGame // games to pick from (yours first)
	PickGame    bool      // the game picker is open
	Tool        string
	View        string // edit | library | compare | share | import | creators
	Draft       buildlab.Build
	Dirty       bool
	Undo, Redo  []buildlab.Config
	Field       string // focused text field ("name" = the build name)
	LibQuery    string
	LibAll      bool // My Builds: every game (default: every game)
	FavOnly     bool
	CmpA, CmpB  string
	ConfirmDel  string
	ConfirmOpen string // a saved build waiting while the draft has unsaved changes
	// Kept: each game and tool's unsaved draft, set aside when the player
	// switches tool or game and given back on return (audit v0.86 P0-4:
	// going back to Gear Progression had silently reset it).
	Kept        map[string]KeptDraft
	SugIdx      int // the highlighted weapon suggestion
	ImportText  string
	ImportErr   string
	Preview     *buildlab.Payload
	Notice      string
	CascadeNote string
	// Retail talent calculator: the tree on screen (class | spec | hero),
	// remove mode (taps take a rank back), the class picker's open class.
	TalTree   string
	TalRemove bool
	TalClass  string
	// Gear progression: the class picker's open class.
	GearClass string
	// TalFocus: the WoW Forever talent last clicked (its details show when
	// nothing is hovered).
	TalFocus int
	// TalCmp: what the Forever build is compared with ("top:<spec>" or a
	// saved build's ID; "" = nothing).
	TalCmp string
	// ForeverView: "" talents, "char" the character panel (gear);
	// GearSlot: the slot whose item list is open.
	ForeverView string
	GearSlot    string
	// SwitchClass: a class switch waiting for a second click (talents spent).
	SwitchClass int
	// Picks: the ranked published loadouts (Gunsmith, set by the layout
	// from the briefing); GsCmp: the rank compared with the draft (0 none).
	Picks []buildlab.LoadoutPick
	GsCmp int
	// StatScope: what the build stats count and compare: "" talents and
	// gear together, "talents", "gear".
	StatScope string
	// Src: the picked game's own briefing when it isn't the one on screen
	// (its top loadouts; audit P0-2). Set by the overlay.
	Src *briefing.Briefing
	// OnScreen: the game whose briefing is on screen (set by the layout).
	OnScreen string
}

// SameGame: two game keys name the same game (editions "@bo7" aside).
func SameGame(a, b string) bool {
	x, _, _ := strings.Cut(a, "@")
	y, _, _ := strings.Cut(b, "@")
	return x != "" && x == y
}

// EscBack closes Build Lab's innermost layer, one per Esc (audit P0-1,
// P2: Esc in a field or a picker used to leave the whole Build Lab).
// Reports false when nothing is open (the next Esc leaves Build Lab).
func (s *LabState) EscBack() bool {
	switch {
	case s.Field != "":
		s.Field = "" // blur the field; the text stays
	case s.ConfirmDel != "":
		s.ConfirmDel = ""
	case s.ConfirmOpen != "":
		s.ConfirmOpen = ""
	case s.PickGame:
		s.PickGame = false
	case s.GearSlot != "":
		s.GearSlot = ""
	case s.TalClass != "":
		s.TalClass = ""
	case s.GearClass != "":
		s.GearClass = ""
	case s.View == "compare" || s.View == "share" || s.View == "import" || s.View == "creators":
		s.View, s.Preview, s.ImportErr = "edit", nil, ""
	default:
		return false
	}
	return true
}

// FieldOrder: the text fields on screen, in visual order (Tab moves
// through them; audit P0-1: Tab used to jump to the menu).
func FieldOrder(L Layout) []string {
	var hs []Hit
	seen := map[string]bool{}
	for _, h := range L.Hits {
		if h.Action == ActLabField && !seen[h.URL] {
			seen[h.URL] = true
			hs = append(hs, h)
		}
	}
	sort.SliceStable(hs, func(i, j int) bool {
		if math.Abs(hs[i].Y-hs[j].Y) > 4 {
			return hs[i].Y < hs[j].Y
		}
		return hs[i].X < hs[j].X
	})
	out := make([]string, len(hs))
	for i, h := range hs {
		out[i] = h.URL
	}
	return out
}

// Effect: what the overlay must do after a command.
type Effect struct {
	Save, Duplicate, Delete, Favorite, Import, UseTool bool
	CopyCode, CopyLink, SaveFile, SaveImage            bool
	Compared                                           bool
	ID                                                 string
	OpenAfter                                          string // after saving, open this saved build
	Text                                               string
}

// Tools for the current game.
func (s *LabState) Tools() []*buildlab.Tool {
	return buildlab.For(s.Game.Key, s.Game.Tags, s.Game.Kinds)
}

// Ensure: a tool and a draft exist for the current game.
func (s *LabState) Ensure() {
	if s.View == "" {
		s.View = "edit"
	}
	ts := s.Tools()
	ok := false
	for _, t := range ts {
		ok = ok || t.ID == s.Tool
	}
	if !ok && len(ts) > 0 {
		s.Tool = ts[0].ID
	}
	if s.Draft.Tool != s.Tool || s.Draft.Game != s.Game.Key {
		s.restoreOrNew()
	}
}

// KeptDraft: an unsaved draft and its undo history.
type KeptDraft struct {
	Draft      buildlab.Build
	Undo, Redo []buildlab.Config
}

// keep sets an unsaved draft aside (nothing to keep when it's saved).
func (s *LabState) keep() {
	if !s.Dirty || s.Draft.Tool == "" {
		return
	}
	if s.Kept == nil {
		s.Kept = map[string]KeptDraft{}
	}
	s.Kept[s.Draft.Game+"|"+s.Draft.Tool] = KeptDraft{Draft: s.Draft, Undo: s.Undo, Redo: s.Redo}
}

// restoreOrNew gives back the tool's kept draft, or starts a new one.
func (s *LabState) restoreOrNew() {
	k := s.Game.Key + "|" + s.Tool
	if d, ok := s.Kept[k]; ok {
		delete(s.Kept, k)
		s.Draft, s.Undo, s.Redo, s.Dirty, s.Field = d.Draft, d.Undo, d.Redo, true, ""
		s.Notice = "Your unsaved changes are back"
		return
	}
	s.newDraft()
}

func (s *LabState) newDraft() {
	name := "New build"
	if t := buildlab.Tools[s.Tool]; t != nil {
		name = "My " + strings.ToLower(t.Name)
	}
	s.Draft = buildlab.Build{Name: name, Game: s.Game.Key, GameName: s.Game.Name, Tool: s.Tool, Config: buildlab.Config{}}
	s.Undo, s.Redo, s.Dirty, s.Field = nil, nil, false, ""
}

// WeaponKey: Enter takes the highlighted suggestion, Up/Down move the
// highlight. Reports whether the key was used.
func (s *LabState) WeaponKey(vk uint32) bool {
	sug := WeaponSuggestions(s, s.Draft.Config["weapon"])
	if len(sug) == 0 {
		return false
	}
	switch vk {
	case 0x28: // Down
		s.SugIdx = (s.SugIdx + 1) % len(sug)
		return true
	case 0x26: // Up
		s.SugIdx = (s.SugIdx - 1 + len(sug)) % len(sug)
		return true
	case 0x0D: // Enter
		s.Do("gsweapon:"+sug[min(s.SugIdx, len(sug)-1)], nil)
		return true
	}
	return false
}

// LabKeepsField: a click that belongs to the focused field (a weapon
// suggestion) doesn't blur it first (audit 2026-12-14 v0.81.1 P0-2: the
// blur removed the suggestions before the click could land).
func LabKeepsField(h Hit) bool {
	return h.Action == ActLab && strings.HasPrefix(h.URL, "gsweapon:")
}

// LabFieldLimit: how many characters a Build Lab text box takes. The
// Import box holds a whole code or link (up to buildlab.MaxCode plus the
// link's address).
func LabFieldLimit(field string) int {
	if field == "import" {
		return buildlab.MaxCode + 100
	}
	return buildlab.MaxFieldLen
}

// SetField changes one value (undo-able).
func (s *LabState) SetField(id, v string) {
	if id == "name" {
		if len([]rune(v)) <= buildlab.MaxNameLen {
			s.Draft.Name = v
			s.Dirty = true
		}
		return
	}
	if len([]rune(v)) > buildlab.MaxFieldLen {
		return
	}
	if id == "weapon" {
		s.SugIdx = 0 // typing starts the suggestions over
	}
	if s.Draft.Config == nil {
		s.Draft.Config = buildlab.Config{}
	}
	if s.Draft.Config[id] == v {
		return
	}
	s.Undo = append(s.Undo, s.Draft.Config.Clone())
	if len(s.Undo) > 100 {
		s.Undo = s.Undo[1:]
	}
	s.Redo = nil
	if v == "" {
		delete(s.Draft.Config, id)
	} else {
		s.Draft.Config[id] = v
	}
	s.Dirty = true
}

// FieldValue: the current text of a field.
func (s *LabState) FieldValue(id string) string {
	if id == "name" {
		return s.Draft.Name
	}
	return s.Draft.Config[id]
}

// PickListed: the game shown is one the list offers; otherwise the first
// (a live one). A game no longer listed (Bad Company 2 picked before
// v0.86) isn't kept.
func (s *LabState) PickListed() {
	if len(s.Games) == 0 {
		return
	}
	for _, g := range s.Games {
		if g.Key == s.Game.Key {
			s.Game = g
			return
		}
	}
	s.Game = s.Games[0]
}

// Open a saved build in the editor.
func (s *LabState) Open(b buildlab.Build) {
	if b.ID == "" || b.ID != s.Draft.ID {
		s.keep() // another build: unsaved work waits for its tool
	}
	delete(s.Kept, b.Game+"|"+b.Tool) // the opened build is this tool's draft now
	s.Draft = b
	s.Draft.Config = b.Config.Clone()
	s.Tool, s.View, s.Undo, s.Redo, s.Dirty, s.Field = b.Tool, "edit", nil, nil, false, ""
	for _, g := range s.Games {
		if g.Key == b.Game {
			s.Game = g
		}
	}
	if s.Game.Key != b.Game {
		s.Game = LabGame{Key: b.Game, Name: b.GameName}
	}
}

// Do runs one command (from a click) and says what the overlay must do.
func (s *LabState) Do(cmd string, lib []buildlab.Build) Effect {
	s.Notice = ""
	name, arg, _ := strings.Cut(cmd, ":")
	find := func(id string) (buildlab.Build, bool) {
		for _, b := range lib {
			if b.ID == id {
				return b, true
			}
		}
		return buildlab.Build{}, false
	}
	if name == "talmode" { // remove mode: both talent calculators
		s.TalRemove = !s.TalRemove
		return Effect{}
	}
	if strings.HasPrefix(name, "tal") {
		s.talent(name, arg)
		return Effect{}
	}
	switch name {
	case "fview":
		s.ForeverView, s.GearSlot = arg, ""
		return Effect{}
	case "gsweapon":
		// A suggested weapon picked: set it and leave the field.
		before := s.Draft.Config.Clone()
		if s.Draft.Config == nil {
			s.Draft.Config = buildlab.Config{}
		}
		s.Draft.Config["weapon"], s.Field, s.SugIdx = arg, "", 0
		s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
		return Effect{}
	case "gslot":
		if s.GearSlot == arg {
			arg = ""
		}
		s.GearSlot = arg
		return Effect{}
	case "gset":
		// Wear a whole set (gear and enchants); talents stay.
		if cl := buildlab.Classic(); cl != nil {
			if c := cl.Class(buildlab.ReadCAlloc(s.Draft.Config).Class); c != nil {
				for _, gs := range buildlab.GearSets(c.Name) {
					if gs.ID == arg {
						before := s.Draft.Config.Clone()
						s.Draft.Config = buildlab.ApplySet(s.Draft.Config, gs)
						s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
						s.Notice = gs.Label + " equipped. Change any piece, then save."
					}
				}
			}
		}
		return Effect{}
	case "genc", "gencclear":
		if s.GearSlot != "" {
			before := s.Draft.Config.Clone()
			if s.Draft.Config == nil {
				s.Draft.Config = buildlab.Config{}
			}
			if name == "gencclear" {
				delete(s.Draft.Config, "e."+s.GearSlot)
			} else {
				s.Draft.Config["e."+s.GearSlot] = arg
			}
			s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
		}
		return Effect{}
	case "fscope":
		s.StatScope = arg
		return Effect{}
	case "gpick", "gclear":
		if s.GearSlot != "" {
			before := s.Draft.Config.Clone()
			if s.Draft.Config == nil {
				s.Draft.Config = buildlab.Config{}
			}
			if name == "gclear" {
				delete(s.Draft.Config, "g."+s.GearSlot)
			} else if o := buildlab.PairedSlot(s.GearSlot); o != "" && buildlab.SameItem(s.Draft.Config["g."+o], arg) {
				// Unique: one copy per character (audit 2026-12-14 v0.81.1).
				s.Notice = "That item is unique-equipped: it's already in " + o + "."
				return Effect{}
			} else {
				s.Draft.Config["g."+s.GearSlot] = arg
			}
			s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
			// The slot stays open for its enchant (founder, 2026-12-12).
		}
		return Effect{}
	}
	if name == "gsuse" || name == "gscmp" {
		i, _ := strconv.Atoi(arg)
		if i < 1 || i > len(s.Picks) {
			return Effect{}
		}
		if name == "gscmp" {
			if s.GsCmp == i {
				i = 0
			}
			s.GsCmp = i
			return Effect{}
		}
		p := s.Picks[i-1]
		before := s.Draft.Config.Clone()
		s.Draft.Config = buildlab.LoadoutConfig(p)
		if s.Draft.Name == "" {
			s.Draft.Name = p.Weapon
		}
		s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
		s.GsCmp = 0
		s.Notice = p.Weapon + " is in the Gunsmith. Change any slot, then save."
		return Effect{}
	}
	if name == "fcmp" {
		if s.TalCmp == arg {
			arg = ""
		}
		s.TalCmp = arg
		return Effect{}
	}
	if name == "fclass" || name == "ftal" || name == "ftalrm" {
		s.forever(name, arg)
		return Effect{}
	}
	if strings.HasPrefix(name, "gear") {
		s.gear(name, arg)
		return Effect{}
	}
	switch name {
	case "view":
		s.View, s.ConfirmDel, s.Field = arg, "", ""
		if arg == "import" {
			s.Field = "import"
		}
	case "pickgame":
		s.PickGame = !s.PickGame
	case "game":
		s.keep()
		for _, g := range s.Games {
			if g.Key == arg {
				s.Game = g
			}
		}
		s.PickGame = false
		s.Tool = ""
		s.Ensure()
		return Effect{UseTool: true}
	case "tool":
		if arg == s.Draft.Tool && s.Draft.Game == s.Game.Key {
			return Effect{} // already here: nothing to reset
		}
		s.keep()
		s.Tool = arg
		s.restoreOrNew()
		return Effect{UseTool: true}
	case "choice":
		id, v, _ := strings.Cut(arg, "=")
		if s.Draft.Config[id] == v {
			v = "" // tap again to clear
		}
		s.SetField(id, v)
	case "multi":
		// Toggle a pick in a multi field (field=value): add to the first
		// free slot, or remove it and close the gap.
		id, v, _ := strings.Cut(arg, "=")
		max := 5
		if t := buildlab.Tools[s.Tool]; t != nil {
			for _, f := range t.Fields(s.Game.Key, s.Draft.Config) {
				if f.ID == id && f.Max > 0 {
					max = int(f.Max)
				}
			}
		}
		var picks []string
		removed := false
		for i := 1; i <= max; i++ {
			x := s.Draft.Config[fmt.Sprintf("%s.%d", id, i)]
			if x == v {
				removed = true
				continue
			}
			if x != "" {
				picks = append(picks, x)
			}
		}
		if !removed {
			if len(picks) >= max {
				s.Notice = "Five picks already: tap one to swap it out"
				return Effect{}
			}
			picks = append(picks, v)
		}
		before := s.Draft.Config.Clone()
		for i := 1; i <= max; i++ {
			k := fmt.Sprintf("%s.%d", id, i)
			if i <= len(picks) {
				s.Draft.Config[k] = picks[i-1]
			} else {
				delete(s.Draft.Config, k)
			}
		}
		s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
	case "mode":
		if s.Draft.Mode == arg {
			arg = ""
		}
		s.Draft.Mode = arg
		s.Dirty = true
	case "undo":
		if n := len(s.Undo); n > 0 {
			s.Redo = append(s.Redo, s.Draft.Config.Clone())
			s.Draft.Config = s.Undo[n-1]
			s.Undo = s.Undo[:n-1]
			s.Dirty = true
		}
	case "redo":
		if n := len(s.Redo); n > 0 {
			s.Undo = append(s.Undo, s.Draft.Config.Clone())
			s.Draft.Config = s.Redo[n-1]
			s.Redo = s.Redo[:n-1]
			s.Dirty = true
		}
	case "reset":
		if len(s.Draft.Config) > 0 {
			s.Undo = append(s.Undo, s.Draft.Config.Clone())
			s.Draft.Config = buildlab.Config{}
			s.Dirty = true
		}
	case "new":
		s.View = "edit"
		s.newDraft()
	case "save":
		s.Dirty = false
		s.Notice = "Saved to My Builds"
		return Effect{Save: true}
	case "dup":
		if s.Draft.ID == "" {
			return Effect{Save: true}
		}
		s.Notice = "Duplicated"
		return Effect{Duplicate: true, ID: s.Draft.ID}
	case "share":
		s.View = "share"
		if s.Draft.ID == "" || s.Dirty {
			return Effect{Save: true} // share what's saved
		}
	case "copycode":
		s.Notice = "Build code copied"
		return Effect{CopyCode: true}
	case "copylink":
		s.Notice = "Share link copied"
		return Effect{CopyLink: true}
	case "file":
		return Effect{SaveFile: true}
	case "image":
		return Effect{SaveImage: true}
	case "open", "openok":
		// Unsaved changes ask first (audit 2026-12-14 v0.81.1: opening a
		// saved build silently threw them away): Save and open, Discard
		// and open, or Keep editing (audit v0.86 P0-4).
		if name == "open" && s.Dirty && arg != s.Draft.ID {
			s.ConfirmOpen = arg
			return Effect{}
		}
		s.ConfirmOpen = ""
		if b, ok := find(arg); ok {
			if name == "openok" {
				s.Dirty = false // discarded: nothing to set aside
			}
			s.Open(b)
			return Effect{UseTool: true}
		}
	case "opensave":
		// Save the current build, then open the other one.
		s.ConfirmOpen = ""
		return Effect{Save: true, OpenAfter: arg}
	case "openno":
		s.ConfirmOpen, s.View = "", "edit" // back to the unsaved build
	case "fav":
		return Effect{Favorite: true, ID: arg}
	case "del":
		s.ConfirmDel = arg
	case "delok":
		s.ConfirmDel = ""
		if s.Draft.ID == arg {
			s.newDraft()
		}
		s.Notice = "Deleted"
		return Effect{Delete: true, ID: arg}
	case "delno":
		s.ConfirmDel = ""
	case "cmp":
		switch {
		case s.CmpA == "" || s.CmpA == arg:
			s.CmpA = arg
		default:
			s.CmpB = arg
		}
		if s.CmpA != "" && s.CmpB != "" {
			s.View = "compare"
			return Effect{Compared: true}
		}
		s.Notice = "Pick a second build to compare"
	case "cmpclear":
		s.CmpA, s.CmpB = "", ""
		s.View = "library"
	case "lib":
		switch arg {
		case "fav":
			s.FavOnly = !s.FavOnly
		case "all":
			s.LibAll = !s.LibAll
		}
	case "field":
		s.Field = arg
	case "doimport":
		if s.Preview == nil {
			p, err := decodeAny(s.ImportText)
			if err != nil {
				s.ImportErr = err.Error()
				return Effect{}
			}
			s.ImportErr, s.Preview = "", &p
			return Effect{}
		}
		text := s.ImportText
		s.Preview, s.ImportText = nil, ""
		return Effect{Import: true, Text: text}
	case "importcancel":
		s.Preview, s.ImportErr, s.ImportText = nil, "", ""
	}
	return Effect{}
}

func decodeAny(t string) (buildlab.Payload, error) {
	if strings.HasPrefix(strings.TrimSpace(t), "{") {
		return buildlab.ReadFile([]byte(t))
	}
	return buildlab.Decode(t)
}

// LabFromStory: a recommended build from Discover as a Build Lab draft
// (credited to its source; edits save as the player's own copy). Loadout
// slots become the loadout tool's fields; other builds a Build Sheet.
func LabFromStory(s briefing.Story, game LabGame) buildlab.Build {
	b := buildlab.Build{Game: game.Key, GameName: game.Name, Name: trimRunes(s.Title, buildlab.MaxNameLen), Config: buildlab.Config{},
		Source: &buildlab.Source{Kind: "recommended", Creator: s.Source, URL: s.URL, Published: s.Published.Format("Jan 2, 2006")}}
	if len(s.Modes) == 1 {
		b.Mode = s.Modes[0]
	}
	loadout := false
	for _, k := range game.Kinds {
		loadout = loadout || k == "loadout"
	}
	if loadout {
		b.Tool = "loadout"
		n := 0
		for _, sl := range s.Loadout {
			name := strings.ToLower(sl.Name)
			switch {
			case name == "weapon" || name == "primary" || name == "gun":
				b.Config["weapon"] = sl.Value
			case name == "secondary":
				b.Config["secondary"] = sl.Value
			case strings.Contains(name, "perk"):
				b.Config["perks"] = strings.Trim(b.Config["perks"]+", "+sl.Value, ", ")
			case name == "lethal" || name == "tactical":
				b.Config[name] = sl.Value
			case buildlab.GunsmithSlot(sl.Name) != "" && b.Config["gs."+buildlab.GunsmithSlot(sl.Name)] == "":
				b.Config["gs."+buildlab.GunsmithSlot(sl.Name)] = sl.Value
			default:
				if n < 8 {
					n++
					b.Config[fmt.Sprintf("att.%d", n)] = sl.Name + ": " + sl.Value
				}
			}
		}
		return b
	}
	b.Tool = "sheet"
	for i, sl := range s.Loadout {
		if i == 10 {
			break
		}
		b.Config[fmt.Sprintf("k.%d", i+1)] = sl.Name
		b.Config[fmt.Sprintf("v.%d", i+1)] = sl.Value
	}
	return b
}

func trimRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

// talent handles the Retail talent calculator's commands:
// talclass:<class>, talspec:<id>, talhero:<id>, taltree:<tree>,
// talmode, tal:<node>:<option>.
func (s *LabState) talent(name, arg string) {
	d := buildlab.Retail()
	if d == nil {
		s.Notice = "Talent data isn't available right now."
		return
	}
	a := buildlab.ReadAlloc(s.Draft.Config)
	apply := func(b buildlab.RAlloc) {
		before := s.Draft.Config.Clone()
		b.Write(s.Draft.Config)
		s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
	}
	switch name {
	case "talclass":
		if s.TalClass == arg {
			arg = ""
		}
		s.TalClass = arg
	case "talspec":
		id, _ := strconv.Atoi(arg)
		if sp := d.Spec(id); sp != nil && id != a.Spec {
			apply(d.Seed(id, 0)) // a new spec starts clean
			s.TalClass, s.TalTree = "", "class"
			if s.Draft.Name == "" || strings.HasSuffix(s.Draft.Name, " talents") {
				s.Draft.Name = sp.Name + " " + sp.Class + " talents"
			}
		}
	case "talhero":
		id, _ := strconv.Atoi(arg)
		if id != a.Hero {
			apply(d.SetHero(a, id))
		}
		s.TalTree = "hero"
	case "taltree":
		s.TalTree = arg
	case "talmode":
		s.TalRemove = !s.TalRemove
	case "tal":
		ns, os, _ := strings.Cut(arg, ":")
		id, _ := strconv.Atoi(ns)
		opt, _ := strconv.Atoi(os)
		var b buildlab.RAlloc
		var err error
		if s.TalRemove {
			b, err = d.Remove(a, id)
		} else {
			b, err = d.Add(a, id, opt)
		}
		if err != nil {
			s.Notice = strings.ToUpper(err.Error()[:1]) + err.Error()[1:] + "."
			return
		}
		apply(b)
	}
}

// gear handles the gear-progression tool: gearclass:<class>,
// gearspec:<spec>, gearphase:<phase>. The chosen list is written into the
// draft so Save keeps it in My Builds.
func (s *LabState) gear(name, arg string) {
	c := s.Draft.Config
	class, spec, phase := c["class"], c["spec"], c["phase"]
	if phase == "" {
		phase = "preraid"
	}
	switch name {
	case "gearclass":
		if s.GearClass == arg {
			arg = ""
		}
		s.GearClass = arg
		return
	case "gearspec":
		class, spec = s.GearClass, arg
		s.GearClass = ""
		// Keep the phase when it has this spec's list; otherwise open the
		// first phase that does (audit 2026-12-14 P1-3: Rogue's only list
		// was Dungeon gear).
		if buildlab.GearFor(phase, class, spec) == nil {
			for _, p := range buildlab.GearPhases {
				if buildlab.GearFor(p.ID, class, spec) != nil {
					phase = p.ID
					break
				}
			}
		}
	case "gearphase":
		phase = arg
	}
	before := c.Clone()
	buildlab.WriteGear(c, phase, class, spec)
	if class != "" && (s.Draft.Name == "" || strings.HasPrefix(s.Draft.Name, "My ") || strings.HasSuffix(s.Draft.Name, " gear")) {
		label := phase
		for _, p := range buildlab.GearPhases {
			if p.ID == phase {
				label = p.Label
			}
		}
		s.Draft.Name = buildlab.SpecName(spec) + " " + class + " " + label
		if !strings.HasSuffix(strings.ToLower(label), "gear") {
			s.Draft.Name += " gear" // "Dungeon gear" isn't "Dungeon gear gear" (audit v0.81.1)
		}
	}
	s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
}

// forever: the WoW Forever talent calculator's commands: fclass:<id>
// (a new class starts clean), ftal:<node> (add a rank, or take one back
// in remove mode; refusals say why).
func (s *LabState) forever(name, arg string) {
	d := buildlab.Classic()
	if d == nil {
		s.Notice = "Talent data isn't available right now."
		return
	}
	a := buildlab.ReadCAlloc(s.Draft.Config)
	apply := func(b buildlab.CAlloc) {
		before := s.Draft.Config.Clone()
		b.Write(s.Draft.Config)
		s.Undo, s.Redo, s.Dirty = append(s.Undo, before), nil, true
	}
	id, _ := strconv.Atoi(arg)
	if name == "ftal" {
		s.TalFocus = id
	}
	switch name {
	case "fclass":
		if id != a.Class {
			// Spent talents aren't thrown away silently (audit 2026-12-14
			// P2): the first click asks, the second switches.
			spent := 0
			for _, r := range a.Rank {
				spent += r
			}
			if spent > 0 && s.SwitchClass != id {
				s.SwitchClass = id
				s.Notice = "Switching class clears your talents. Click the class again to switch, or Ctrl+Z after."
				return
			}
			s.SwitchClass = 0
			apply(buildlab.CAlloc{Class: id, Rank: map[int]int{}})
			if c := d.Class(id); c != nil && (s.Draft.Name == "" || strings.HasPrefix(s.Draft.Name, "My ") || strings.HasSuffix(s.Draft.Name, " talents")) {
				s.Draft.Name = c.Name + " talents"
			}
		}
	case "ftal", "ftalrm":
		var b buildlab.CAlloc
		var err error
		// Right-click takes a rank back (audit 2026-12-14 P1-1), as remove
		// mode does; a talent others depend on says so.
		if s.TalRemove || name == "ftalrm" {
			b, err = d.CRemove(a, id)
		} else {
			b, err = d.CAdd(a, id)
		}
		if err != nil {
			s.Notice = strings.ToUpper(err.Error()[:1]) + err.Error()[1:] + "."
			return
		}
		apply(b)
	}
}
