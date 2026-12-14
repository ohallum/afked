package overlay

// closedRoute: what a background find for a game the app counts as closed
// does on screen.
type closedRoute int

const (
	routeDrop      closedRoute = iota // AFKed open, busy, or another game
	routeMinimized                    // the small icon is up: update it as minimized
	routeBringUp                      // nothing on screen: bring the small icon up
)

// routeClosed (founder, 2026-12-14: "notification sound doesnt seem to be
// working"): Time to Play minimizes, but the app counts that as closed, so
// its finds must update the small icon (count, pulse, sound), not drop.
func routeClosed(visible, minimized, loading, sameGame bool) closedRoute {
	switch {
	case visible && minimized && !loading && sameGame:
		return routeMinimized
	case visible || loading || !sameGame:
		return routeDrop
	}
	return routeBringUp
}
