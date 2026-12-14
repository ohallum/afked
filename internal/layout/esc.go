package layout

// EscLayer: what one press of Esc closes (v0.71 P0.6: Esc from Settings
// closed the whole overlay). Esc is a stack: each press pops exactly one
// layer, top first; only an empty stack collapses the overlay.
type EscLayer int

const (
	EscNone     EscLayer = iota
	EscSearch            // clear the search text, then close search
	EscMenu              // a menu or chip row (profile menu, pin chips)
	EscReader            // the open story
	EscExpanded          // an expanded card
	EscPopover           // the XP / daily challenges panel
	EscDrawer            // the side menu
	EscPage              // Settings, My Games, Your Journey… back to the briefing
	EscCollapse          // (no longer chosen: audit v0.86, Esc on home does nothing)
	EscTab               // another tab: back to Catch Up
)

// EscStep picks the layer for this press. drawerOpen: the side menu is
// shown (overlay-side state).
func EscStep(st UIState, drawerOpen bool) EscLayer {
	switch {
	case st.Minimized:
		return EscNone
	case st.Page == PageSearch || st.Page == PageFix || st.Page == PageFeedback:
		return EscSearch
	case st.ProfileOpen || st.PinOpen || (st.Arcade != nil && st.Arcade.ModeFor != "" && st.Arcade.Screen != "play"):
		return EscMenu
	case st.Reader != 0:
		return EscReader
	case len(st.Expanded) > 0 && anyTrue(st.Expanded):
		return EscExpanded
	case st.XPPanel:
		return EscPopover
	case drawerOpen:
		return EscDrawer
	case st.Page != "":
		return EscPage
	case st.Tab != 0:
		return EscTab
	}
	// The briefing's home: nothing (audit v0.86: three presses collapsed
	// it to the small icon; Time to Play and "–" do that).
	return EscNone
}

func anyTrue(m map[int]bool) bool {
	for _, v := range m {
		if v {
			return true
		}
	}
	return false
}
