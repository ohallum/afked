package overlay

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"strings"
	"time"

	"afked/internal/arcade"
	"afked/internal/layout"
	"afked/internal/winapi"
	"afked/internal/xp"
)

// AFK Arcade in the overlay (founder handoff "AFK Arcade", 2026-12-13).
// The game runs in layout.ArcadeState; the overlay gives it the frame
// clock, the keyboard and the pointer, and files finished runs with the
// app. Rules from the handoff §14, kept here:
//   - a game only starts when the player clicks Play (never on its own);
//   - the keyboard is taken only then, never while a game is in front in
//     exclusive fullscreen, and nothing is ever sent to the game;
//   - losing focus, minimizing or hiding pauses the run;
//   - the frame clock stops whenever no run is on screen;
//   - Time to Play leaves at once, like everywhere else.

// ArcadeCallbacks are the Arcade's app hooks.
type ArcadeCallbacks struct {
	Records   func() *arcade.Records
	Finish    func(arcade.Result) (arcade.Outcome, xp.Result)
	Save      func(*arcade.Records)
	SaveImage func(game string, png []byte) (string, error)
	Reveal    func(path string)
}

// arcadeID: the Arcade's frame timer (60 fps while a run is on screen).
const arcadeID = 0xA4C

func (o *Overlay) arcadeState() *layout.ArcadeState {
	if o.st.Arcade == nil {
		o.st.Arcade = &layout.ArcadeState{}
		if o.Arcade.Records != nil {
			o.st.Arcade.Rec = o.Arcade.Records()
		}
	}
	return o.st.Arcade
}

// openArcade shows the Arcade's landing page.
func (o *Overlay) openArcade() {
	o.activity("arcade")
	s := o.arcadeState()
	if s.Screen == "play" {
		s.Paused = true // coming back to a run: it waits for Resume
	} else {
		// The game's own Side Quests (The Tavern on WoW Forever).
		s.Theme = arcade.ThemeFor(o.b.GameKey).ID
	}
	s.FromTab = false
	s.Now = time.Now()
	o.st.Page, o.st.Scroll = layout.PageArcade, 0
	o.relayout()
}

// arcadeCommand runs a click's command and its effects.
func (o *Overlay) arcadeCommand(cmd string) {
	s := o.arcadeState()
	if o.st.Page == "" && o.st.Tab == layout.TabSideQuests {
		// From the game's Side Quests tab: runs play full-page, and
		// leaving comes back to the tab.
		s.FromTab = true
		s.Theme = arcade.ThemeFor(o.b.GameKey).ID
	}
	before := s.Rec.Mouse
	eff := s.Do(cmd, time.Now())
	if (s.Rec.Mouse != before || eff.Save) && o.Arcade.Save != nil {
		o.Arcade.Save(s.Rec)
	}
	o.arcadeEffect(eff)
	switch {
	case eff.Exit:
		// Back to Azeroth: the game's briefing.
		o.st.Page, o.st.Tab = "", 0
	case eff.Page:
		// "All Side Quests ›" (or a game's own set): its own page. From
		// the Tavern tab it stayed on the tab, which always draws the
		// Tavern (audit v0.86 P0-3: Loot Goblin, Polarity Shift and Four
		// Marks were unreachable).
		o.st.Page = layout.PageArcade
	case s.Screen != "" && s.Screen != "home":
		// A run, its results, the Practice Arena, the character, the camp.
		o.st.Page = layout.PageArcade
	case s.FromTab:
		o.st.Page, o.st.Tab = "", layout.TabSideQuests
	}
	// Opening or closing a mode picker (or the steering toggle) keeps the
	// page where it is; anything that changes screen starts at the top.
	verb, _, _ := strings.Cut(cmd, ":")
	stay := verb == "modes" || verb == "modesclose" || verb == "modesnone" || verb == "mouse"
	if s.Screen != "play" && !stay {
		o.st.Scroll = 0
	}
	o.relayout()
	// A mode picker opening below the fold scrolls into view (founder,
	// 2026-12-14: Loremaster's modes under the bottom row "didn't work").
	if verb == "modes" {
		if b := layout.ModeMenuBottom(o.L); b > o.st.Scroll+o.L.ViewH-12 {
			o.st.Scroll = math.Min(o.L.MaxScroll, b-o.L.ViewH+12)
			o.relayout()
		}
	}
}

func (o *Overlay) arcadeEffect(eff layout.ArcadeEffect) {
	s := o.st.Arcade
	if eff.TakeKeys {
		o.takeKeys()
	}
	if eff.Timer {
		o.arcadeLast = time.Now()
		winapi.SetTimer(o.hwnd, arcadeID, 16)
	}
	if eff.Finished {
		winapi.KillTimer(o.hwnd, arcadeID)
		o.arcadeFinish()
	}
	if eff.CopyText != "" && !winapi.SetClipboardText(o.hwnd, eff.CopyText) {
		s.Copied = false
		s.Saved = "The clipboard was busy. Try again."
	}
	if eff.SaveImage {
		s.Saved = "Couldn't save the picture"
		if data := o.arcadeImage(); data != nil && o.Arcade.SaveImage != nil {
			if p, err := o.Arcade.SaveImage(string(s.Res.Game), data); err == nil {
				s.Saved = "Saved to " + p
				if o.Arcade.Reveal != nil {
					o.Arcade.Reveal(p)
				}
			}
		}
	}
}

// arcadeFinish files the run (records, XP) and shows the results.
func (o *Overlay) arcadeFinish() {
	s := o.st.Arcade
	if o.Arcade.Finish == nil {
		s.Out = s.Rec.Record(s.Res, time.Now())
		return
	}
	out, r := o.Arcade.Finish(s.Res)
	s.Out = out
	s.XP = r.XP + r.Bonus
	s.XPNote = layout.ArcadeXPNote(r)
	s.Unlocks = nil
	for _, id := range r.Achievements {
		for _, a := range xp.AllAchievements() {
			if a.ID == id {
				s.Unlocks = append(s.Unlocks, a.Name)
			}
		}
	}
	if o.Arcade.Records != nil {
		s.Rec = o.Arcade.Records()
	}
	o.syncXP()
}

// arcadeTick: one frame of the run.
func (o *Overlay) arcadeTick() {
	s := o.st.Arcade
	now := time.Now()
	dt := now.Sub(o.arcadeLast).Seconds()
	o.arcadeLast = now
	if s == nil || !s.Running() {
		winapi.KillTimer(o.hwnd, arcadeID)
		return
	}
	if !o.visible || o.st.Minimized || o.st.Page != layout.PageArcade {
		// Minimized, hidden or another page: the run waits, the clock stops.
		s.Paused, s.Keys, s.MouseDown, s.Drag = true, 0, false, nil
		winapi.KillTimer(o.hwnd, arcadeID)
		return
	}
	eff := s.Advance(dt)
	if !eff.Timer && !eff.Finished {
		winapi.KillTimer(o.hwnd, arcadeID)
	}
	if eff.Save && !eff.Finished && o.Arcade.Save != nil {
		o.Arcade.Save(s.Rec) // Adventure loot and levels, kept the moment they happen
	}
	if eff.Finished {
		o.arcadeEffect(eff)
	}
	o.relayout()
}

// arcadePause pauses a run that's on screen (focus lost, minimized,
// hidden). It never resumes by itself.
func (o *Overlay) arcadePause() {
	if s := o.st.Arcade; s != nil && s.Running() {
		s.Paused, s.Keys, s.MouseDown, s.Drag = true, 0, false, nil
		winapi.KillTimer(o.hwnd, arcadeID)
		o.relayout()
	}
}

// arcadeKey: a key for the run on screen (true = used).
func (o *Overlay) arcadeKey(vk uint32, down bool) bool {
	s := o.st.Arcade
	if !o.visible || o.st.Page != layout.PageArcade || s == nil || s.Screen != "play" {
		return false
	}
	if vk == 0x1B { // Esc pauses and resumes
		if down {
			o.arcadeCommand("pause")
		}
		return true
	}
	if s.Paused {
		return false
	}
	if s.Key(vk, down) {
		o.relayout()
		return true
	}
	return false
}

// arcadePointer: the mouse for the run on screen (true = used).
func (o *Overlay) arcadePointer(x, y float64, event string) bool {
	s := o.st.Arcade
	if !o.visible || o.st.Page != layout.PageArcade || s == nil || s.Screen != "play" || s.Paused {
		return false
	}
	used := s.Pointer(x, y, event)
	switch {
	case used && event == "down":
		winapi.SetCapture(o.hwnd)
		o.arcadeCapture = true
	case event == "up" && o.arcadeCapture:
		o.arcadeCapture = false
		winapi.ReleaseCapture()
	}
	if used {
		o.relayout()
	}
	return used
}

// arcadeImage renders the score card to PNG (2× for crisp text).
func (o *Overlay) arcadeImage() []byte {
	const w, h, k = 560.0, 290.0, 2.0
	x := xp.New(time.Now())
	if o.st.XP != nil {
		x = *o.st.XP
	}
	ops := layout.ArcadeCardOps(o.m, o.st.Arcade, x, w, h)
	pw, ph := int(w*k), int(h*k)
	dc, pix, release := winapi.NewDIB(pw, ph)
	if dc == 0 {
		return nil
	}
	defer release()
	saved, savedScale := o.L, o.scale
	o.L = layout.Layout{W: w, H: h, Header: ops, ViewH: h}
	o.scale = k
	o.paintTo(dc, int32(pw), int32(ph))
	o.L, o.scale = saved, savedScale
	img := image.NewNRGBA(image.Rect(0, 0, pw, ph))
	for i := 0; i < pw*ph; i++ {
		b, g, r := pix[i*4], pix[i*4+1], pix[i*4+2]
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = r, g, b, 255
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return nil
	}
	return buf.Bytes()
}
