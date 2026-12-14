package overlay

import "afked/internal/layout"

// Where a typed character goes (founder's tester, 2026-12-13, P0: "Build
// Lab text boxes take zero keyboard input": WM_CHAR had no Build Lab route,
// so the Weapon and Build name fields stayed empty).
const (
	charNone   = ""
	charPulse  = "pulse" // the feedback page's message
	charLab    = "lab"   // a Build Lab field
	charSearch = "query" // search, Fix, Resources, a tab's search box
)

// charTarget: the text box a typed character edits, if any.
func charTarget(page, labField string, focus, tabSearch bool) string {
	if !focus {
		return charNone
	}
	switch {
	case page == layout.PageFeedback:
		return charPulse
	case page == layout.PageBuildLab:
		if labField != "" {
			return charLab
		}
		return charNone
	case textPage(page) || tabSearch:
		return charSearch
	}
	return charNone
}

// labShortcut: Ctrl+Z and Ctrl+Y in Build Lab undo and redo the build (the
// Undo button did; the keys did nothing). In a text field they still edit
// the field's text first.
func labShortcut(page string, ctrl bool, vk uint32, typing bool) string {
	if page != layout.PageBuildLab || !ctrl || typing {
		return ""
	}
	switch vk {
	case 'Z':
		return "undo"
	case 'Y':
		return "redo"
	}
	return ""
}

func textPage(p string) bool {
	return p == layout.PageSearch || p == layout.PageFix || p == layout.PageFeedback || p == layout.PageResources || p == layout.PageDiscover
}
