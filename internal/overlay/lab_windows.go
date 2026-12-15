package overlay

import (
	"afked/internal/briefing"
	"afked/internal/safe"
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"time"

	"afked/internal/buildlab"
	"afked/internal/layout"
	"afked/internal/winapi"
)

// Build Lab in the overlay (ADR-0023): the page's state lives in
// layout.LabState; the overlay performs its effects (save through the app,
// clipboard, files, the share image).

// LabCallbacks are Build Lab's app hooks.
type LabCallbacks struct {
	Library   func() buildlab.Library
	Save      func(buildlab.Build) buildlab.Build
	Duplicate func(id string) (buildlab.Build, bool)
	Delete    func(id string) bool
	Favorite  func(id string)
	Import    func(text string) (buildlab.Build, error)
	UseTool   func(tool, game string)
	Compared  func(a, b buildlab.Build)
	Shared    func(buildlab.Build)
	SaveFile  func(buildlab.Build) (string, error)
	SaveImage func(buildlab.Build, []byte) (string, error)
	Games     func(current string) []layout.LabGame
	Creators  func() []buildlab.Build
	Reveal    func(path string) // show a saved file in Explorer
	// Briefing: a game's saved briefing, for a Build Lab game that isn't
	// the one on screen (its top loadouts; audit P0-2).
	Briefing func(key string) (briefing.Briefing, bool)
}

// labSource makes sure Build Lab reads the picked game's own briefing.
func (o *Overlay) labSource() {
	s := o.st.Lab
	if s == nil || s.Game.Key == "" || o.Lab.Briefing == nil {
		return
	}
	if layout.SameGame(s.Game.Key, o.b.GameKey) {
		s.Src = nil
		return
	}
	if s.Src != nil && layout.SameGame(s.Game.Key, s.Src.GameKey) {
		return
	}
	key := s.Game.Key
	safe.Go("lab_windows.go:56", func() {
		b, ok := o.Lab.Briefing(key)
		if !ok {
			return
		}
		o.mu.Lock()
		o.labSrc = &b
		o.mu.Unlock()
		winapi.PostMessage(o.hwnd, msgLabSrc, 0, 0)
	})
}

// OpenBuildLab opens Build Lab with a build ready to customize (from
// Discover's "Open in Build Lab"). Any thread.
func (o *Overlay) openLab(game string) {
	o.activity("buildlab")
	if o.st.Lab == nil {
		o.st.Lab = &layout.LabState{}
	}
	s := o.st.Lab
	if o.Lab.Games != nil {
		s.Games = o.Lab.Games(o.b.GameKey)
	}
	key := game
	if key == "" {
		key = s.Game.Key
	}
	if key == "" {
		key = o.b.GameKey
	}
	for _, g := range s.Games {
		if g.Key == key {
			s.Game = g
		}
	}
	s.PickListed()
	s.Ensure()
	o.st.Page, o.st.Scroll = layout.PageBuildLab, 0
	o.syncLab()
	o.labSource()
	if o.Lab.UseTool != nil && s.Tool != "" {
		safe.Go("o.Lab.UseTool", func() { o.Lab.UseTool(s.Tool, s.Game.Key) })
	}
	o.relayout()
}

// syncLab: My Builds and creator builds for the page.
func (o *Overlay) syncLab() {
	if o.Lab.Library != nil {
		o.st.LabLibrary = o.Lab.Library().Builds
	}
	if o.Lab.Creators != nil {
		o.st.LabCreators = o.Lab.Creators()
	}
}

func (o *Overlay) labFieldText() string {
	s := o.st.Lab
	switch s.Field {
	case "libq":
		return s.LibQuery
	case "import":
		return s.ImportText
	}
	return s.FieldValue(s.Field)
}

func (o *Overlay) setLabFieldText(t string) {
	s := o.st.Lab
	switch s.Field {
	case "libq":
		s.LibQuery = t
	case "import":
		s.ImportText, s.ImportErr, s.Preview = t, "", nil
	default:
		s.SetField(s.Field, t)
	}
}

// labCommand runs a Build Lab command and its effects.
func (o *Overlay) labCommand(cmd string) {
	if strings.HasPrefix(cmd, "fromstory:") {
		var i int
		for _, r := range strings.TrimPrefix(cmd, "fromstory:") {
			i = i*10 + int(r-'0')
		}
		if st, ok := o.b.StoryAt(i); ok {
			o.openLab(o.b.GameKey)
			s := o.st.Lab
			d := layout.LabFromStory(st, s.Game)
			s.Open(d)
			s.Dirty = true
			s.Notice = "Make it yours, then Save"
			if o.Lab.UseTool != nil {
				safe.Go("o.Lab.UseTool", func() { o.Lab.UseTool(d.Tool, d.Game) })
			}
			o.relayout()
		}
		return
	}
	s := o.st.Lab
	if s == nil {
		o.openLab("")
		s = o.st.Lab
	}
	o.st.SearchFocus = false
	if strings.HasPrefix(cmd, "creator:") {
		var i int
		for _, r := range strings.TrimPrefix(cmd, "creator:") {
			i = i*10 + int(r-'0')
		}
		if i >= 0 && i < len(o.st.LabCreators) {
			c := o.st.LabCreators[i]
			if code, err := buildlab.Encode(buildlab.PayloadOf(c)); err == nil && o.Lab.Import != nil {
				if b, err := o.Lab.Import(code); err == nil {
					s.Open(b)
					s.Notice = "Your copy of " + c.Name
				}
			}
		}
		o.syncLab()
		o.relayout()
		return
	}
	lib := o.st.LabLibrary
	if cmd == "game:" || strings.HasPrefix(cmd, "pickgame") {
		if o.Lab.Games != nil {
			s.Games = o.Lab.Games(o.b.GameKey)
		}
	}
	eff := s.Do(cmd, lib)
	o.labSource()
	o.prefetchTalentIcons()
	cur := s.Draft
	switch {
	case eff.UseTool && o.Lab.UseTool != nil:
		safe.Go("o.Lab.UseTool", func() { o.Lab.UseTool(s.Tool, s.Game.Key) })
	case eff.Save && o.Lab.Save != nil:
		s.Draft = o.Lab.Save(cur)
		s.Dirty = false
		if eff.OpenAfter != "" { // Save and open (audit v0.86 P0-4)
			for _, b := range lib {
				if b.ID == eff.OpenAfter {
					s.Open(b)
					s.Notice = "Saved, then opened " + b.Name
				}
			}
			if o.Lab.UseTool != nil {
				safe.Go("o.Lab.UseTool", func() { o.Lab.UseTool(s.Tool, s.Game.Key) })
			}
		}
	case eff.Duplicate && o.Lab.Duplicate != nil:
		if b, ok := o.Lab.Duplicate(eff.ID); ok {
			s.Open(b)
			s.Notice = "Duplicated"
		}
	case eff.Delete && o.Lab.Delete != nil:
		o.Lab.Delete(eff.ID)
	case eff.Favorite && o.Lab.Favorite != nil:
		o.Lab.Favorite(eff.ID)
	case eff.Import && o.Lab.Import != nil:
		if b, err := o.Lab.Import(eff.Text); err == nil {
			s.Open(b)
			s.Notice = "Imported as a new build"
		} else {
			s.ImportErr = err.Error()
			s.View = "import"
		}
	case eff.Compared && o.Lab.Compared != nil:
		var a, b buildlab.Build
		for _, x := range lib {
			if x.ID == s.CmpA {
				a = x
			}
			if x.ID == s.CmpB {
				b = x
			}
		}
		safe.Go("o.Lab.Compared", func() { o.Lab.Compared(a, b) })
	case eff.CopyCode, eff.CopyLink:
		p := buildlab.PayloadOf(cur)
		var text string
		var err error
		if eff.CopyCode {
			text, err = buildlab.Encode(p)
		} else {
			text, err = buildlab.Link(p)
		}
		if err != nil || !winapi.SetClipboardText(o.hwnd, text) {
			s.Notice = "Couldn't copy (the clipboard was busy)"
		} else if o.Lab.Shared != nil {
			safe.Go("o.Lab.Shared", func() { o.Lab.Shared(cur) })
		}
	case eff.SaveFile && o.Lab.SaveFile != nil:
		if p, err := o.Lab.SaveFile(cur); err == nil {
			s.Notice = "Saved to Documents › AFKed Builds"
			if o.Lab.Reveal != nil {
				o.Lab.Reveal(p)
			}
		} else {
			s.Notice = "Couldn't save the file"
		}
	case eff.SaveImage && o.Lab.SaveImage != nil:
		if data := o.shareImage(cur); len(data) > 0 {
			if p, err := o.Lab.SaveImage(cur, data); err == nil {
				s.Notice = "Saved to Pictures › AFKed"
				if o.Lab.Reveal != nil {
					o.Lab.Reveal(p)
				}
				break
			}
		}
		s.Notice = "Couldn't make the image"
	}
	o.syncLab()
	o.relayout()
}

// shareImage renders the build's share card to PNG bytes (2× for crisp
// text), off screen, with the same painter as the overlay.
func (o *Overlay) shareImage(b buildlab.Build) []byte {
	const w, k = 560.0, 2.0
	ops := layout.ShareCardOps(o.m, b, 0, 0, w, o.st)
	h := ops[0].H // the card grows with the build's fields
	pw, ph := int(w*k), int(h*k)
	dc, pix, release := winapi.NewDIB(pw, ph)
	if dc == 0 {
		return nil
	}
	defer release()
	saved, savedScale := o.L, o.scale
	o.L = layout.Layout{W: w, H: h, Panel: []layout.Op{{Kind: layout.OpRoundRect, X: 0, Y: 0, W: w, H: h, Fill: 0x0B0B12}}, Header: ops, ViewH: h}
	o.scale = k
	o.paintTo(dc, int32(pw), int32(ph))
	o.L, o.scale = saved, savedScale
	img := image.NewNRGBA(image.Rect(0, 0, pw, ph))
	for i := 0; i < pw*ph; i++ {
		b, g, r := pix[i*4], pix[i*4+1], pix[i*4+2]
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = r, g, b, 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

// prefetchTalentIcons: the open WoW Forever class's talent icons, from
// Blizzard's image server into the local cache (≤30 days), then a redraw.
// Only the class on screen; nothing in the background otherwise.
func (o *Overlay) prefetchTalentIcons() {
	s := o.st.Lab
	if s == nil || o.Images == nil || s.Tool != buildlab.ForeverTalentToolID {
		return
	}
	d := buildlab.Classic()
	if d == nil {
		return
	}
	cl := d.Class(buildlab.ReadCAlloc(s.Draft.Config).Class)
	if cl == nil {
		return
	}
	var urls []string
	for _, t := range cl.Trees {
		for _, id := range t.Nodes {
			if n := d.Nodes[id]; n != nil && len(n.Opts) > 0 && n.Opts[0].Icon != "" && !o.Images.Has(n.Opts[0].Icon) {
				urls = append(urls, n.Opts[0].Icon)
			}
		}
	}
	// The character panel's item icons: equipped ones and the open slot's.
	if items := buildlab.Items(); items != nil {
		want := map[int]bool{}
		for _, id := range buildlab.GearOf(s.Draft.Config) {
			want[id] = true
		}
		if s.GearSlot != "" {
			for i, it := range items.ForSlot(s.GearSlot) {
				if i < 12 {
					want[it.ID] = true
				}
			}
		}
		for id := range want {
			if it, ok := items.Item(id); ok && it.Icon != "" && !o.Images.Has(it.Icon) {
				urls = append(urls, it.Icon)
			}
		}
	}
	if len(urls) == 0 || !o.iconsLoading.CompareAndSwap(false, true) {
		return
	}
	safe.Go("lab_windows.go:349", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		o.Images.Prefetch(ctx, urls)
		o.iconsLoading.Store(false)
		winapi.PostMessage(o.hwnd, msgXP, 0, 0) // redraw with the icons
	})
}
