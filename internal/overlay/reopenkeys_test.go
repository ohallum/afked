package overlay

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestCtrlKAfterCloseAndTrayReopen (v0.93.1 QA, 2026-12-15): close with X,
// reopen from the tray ("Open latest briefing"), press Ctrl+K: search
// opens. The tray and notification reopens ask for the keyboard before
// showing, the show takes it, a hide forgets the request, and Ctrl+K is
// handled whenever AFKed has the keyboard. Windows-only code: guarded at
// the source on every platform.
func TestCtrlKAfterCloseAndTrayReopen(t *testing.T) {
	ov, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	mainSrc, err := os.ReadFile("../../cmd/afked/main_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s, m := string(ov), string(mainSrc)
	if !regexp.MustCompile(`case cmdShow:\s*\n\s*ov\.WantKeys\(\)[^\n]*\n\s*a\.ShowLast\(\)`).MatchString(m) {
		t.Error(`tray "Open latest briefing" doesn't ask for the keyboard before reopening`)
	}
	if !regexp.MustCompile(`ov\.WantKeys\(\)\s*\n\s*a\.ShowLast\(\)\s*\n\s*\}`).MatchString(m) {
		t.Error("the notification's reopen doesn't ask for the keyboard")
	}
	show := regexp.MustCompile(`(?s)func \(o \*Overlay\) show\(b briefing\.Briefing, keepScroll bool\) \{.*?\n\}`).FindString(s)
	if !strings.Contains(show, "if o.keysOnShow {") || !strings.Contains(show, "o.takeKeys()") {
		t.Error("show() doesn't take the keyboard on a requested reopen")
	}
	hide := regexp.MustCompile(`(?s)func \(o \*Overlay\) hide\(\) \{.*?\n\}`).FindString(s)
	if !strings.Contains(hide, "o.keysOnShow = false") {
		t.Error("hide() must forget a keyboard request")
	}
	if !strings.Contains(s, "if w == 'K' && winapi.KeyDown(winapi.VK_CONTROL) && o.visible {") {
		t.Error("Ctrl+K handler changed: re-check this test")
	}
}

// TestForeignShowRecovers (v0.93.1 QA): a hidden window shown by another
// program's ShowWindow left every header control dead. Every show of
// AFKed's own sets visible first, so WM_SHOWWINDOW with visible false is
// foreign: AFKed reopens through the app (or hides again).
func TestForeignShowRecovers(t *testing.T) {
	ov, _ := os.ReadFile("overlay_windows.go")
	mainSrc, _ := os.ReadFile("../../cmd/afked/main_windows.go")
	s := string(ov)
	blk := regexp.MustCompile(`(?s)case winapi\.WM_SHOWWINDOW:.*?break`).FindString(s)
	if !strings.Contains(blk, "w != 0 && !o.visible") || !strings.Contains(blk, "o.CB.ShowLast()") || !strings.Contains(blk, "msgHide") {
		t.Error("WM_SHOWWINDOW doesn't recover a foreign show")
	}
	if !strings.Contains(string(mainSrc), "ov.CB.ShowLast = a.ShowLast") {
		t.Error("ShowLast isn't wired for the overlay's recovery")
	}
	// Every ShowWindow(SW_SHOW…) of AFKed's own comes after visible = true.
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		if strings.Contains(ln, "winapi.ShowWindow(o.hwnd, winapi.SW_SHOWNOACTIVATE)") {
			ok := false
			for j := i - 1; j >= 0 && j > i-40; j-- {
				if strings.Contains(lines[j], "o.visible = true") {
					ok = true
					break
				}
				if strings.HasPrefix(lines[j], "func ") {
					break
				}
			}
			if !ok {
				t.Errorf("line %d shows the window without setting visible first (it would read as foreign)", i+1)
			}
		}
	}
}

// TestCtrlKEverySearchClose (B101, v0.93.4 QA): tray reopen → Ctrl+K →
// close (icon) → Ctrl+K → close (Ctrl+K) → Ctrl+K opened search only the
// first time. Cause: the reopen's takeKeys stored the taskbar as the window
// to return to, and closing search handed the keyboard to it. Closing
// search now hands the keyboard back only when search itself took it.
func TestCtrlKEverySearchClose(t *testing.T) {
	ov, _ := os.ReadFile("overlay_windows.go")
	s := string(ov)
	cl := regexp.MustCompile(`(?s)func \(o \*Overlay\) closeSearch\(\) \{.*?\n\}`).FindString(s)
	if !strings.Contains(cl, "if o.searchTook && o.prevFG != 0") {
		t.Error("closeSearch hands the keyboard back even when search didn't take it")
	}
	op := regexp.MustCompile(`(?s)func \(o \*Overlay\) openTextPage\(page string\) \{.*?\n\}`).FindString(s)
	if !strings.Contains(op, "o.searchTook = true") {
		t.Error("openTextPage doesn't record that search took the keyboard")
	}
	tk := regexp.MustCompile(`(?s)func \(o \*Overlay\) takeKeys\(\) \{.*?\n\}`).FindString(s)
	if strings.Contains(tk, "searchTook = true") {
		t.Error("takeKeys must not mark search as the keyboard's taker")
	}
}

// TestCtrlKTogglesAndEscReturnsToGame (QA v0.93.5 B111, B112): Ctrl+K
// closes search when it's open; Esc closes it and hands the keyboard to
// the game's window (seen earlier), not just the window before AFKed.
func TestCtrlKTogglesAndEscReturnsToGame(t *testing.T) {
	ov, _ := os.ReadFile("overlay_windows.go")
	s := string(ov)
	ck := regexp.MustCompile(`(?s)if w == 'K' && winapi\.KeyDown\(winapi\.VK_CONTROL\) && o\.visible \{.*?\n\t\t\}`).FindString(s)
	if !strings.Contains(ck, "if o.st.Page == layout.PageSearch {") || !strings.Contains(ck, "o.closeSearch()") {
		t.Error("Ctrl+K doesn't close search")
	}
	esc := regexp.MustCompile(`(?s)if w == 0x1B && o\.visible && textPage\(o\.st\.Page\) \{.*?\n\t\t\}`).FindString(s)
	if !strings.Contains(esc, "o.backToGame()") {
		t.Error("Esc from search doesn't hand the keyboard back to the game")
	}
	gw := regexp.MustCompile(`(?s)func \(o \*Overlay\) gameWindow\(\) uintptr \{.*?\n\}`).FindString(s)
	if !strings.Contains(gw, "o.lastGame = fg") {
		t.Error("the game's window isn't remembered")
	}
}
