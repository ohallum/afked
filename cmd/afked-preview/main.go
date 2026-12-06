// afked-preview renders the overlay layout to SVG on any OS, for design review
// and visual checks without a Windows machine.
//
//	go run ./cmd/afked-preview -out docs/design
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"afked/internal/briefing"
	"afked/internal/layout"
)

func main() {
	out := flag.String("out", "preview", "output directory")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	now := time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)
	m := layout.ApproxMeasurer{}
	write := func(name string, L layout.Layout, scroll float64) {
		p := filepath.Join(*out, name)
		if err := os.WriteFile(p, []byte(L.SVG(scroll)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s  %.0fx%.0f  content=%.0f maxScroll=%.0f\n", p, L.W, L.H, L.ContentH, L.MaxScroll)
	}
	b := briefing.Demo(now)
	write("overlay-wide-overview.svg", layout.Build(b, layout.UIState{}, m, 760, 1000, now), 0)
	write("overlay-wide-overview-full.svg", layout.Build(b, layout.UIState{}, m, 760, 2400, now), 0)
	write("overlay-wide-tab-dev.svg", layout.Build(b, layout.UIState{Tab: 7}, m, 760, 1000, now), 0)
	write("overlay-wide-tab-updates.svg", layout.Build(b, layout.UIState{Tab: 1}, m, 760, 1000, now), 0)
	write("overlay-wide-caught-up.svg", layout.Build(briefing.DemoCaughtUp(now), layout.UIState{}, m, 760, 1000, now), 0)
	write("overlay-briefing.svg", layout.Build(b, layout.UIState{}, m, 400, 820, now), 0)
	st := layout.UIState{Expanded: map[int]bool{1: true}, Hover: layout.HoverKey{Action: layout.ActDismiss}}
	L := layout.Build(b, st, m, 400, 820, now)
	write("overlay-scrolled-expanded.svg", L, L.MaxScroll)
	write("overlay-sponsored-slot.svg", layout.Build(briefing.DemoWithSponsor(now), layout.UIState{}, m, 400, 820, now), 0)
	write("overlay-caught-up.svg", layout.Build(briefing.DemoCaughtUp(now), layout.UIState{}, m, 400, 820, now), 0)
}
