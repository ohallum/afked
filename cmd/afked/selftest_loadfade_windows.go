package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"time"

	"afked/internal/briefing"
	"afked/internal/layout"
	"afked/internal/overlay"
	"afked/internal/winapi"
)

// loadFadeProof drives the real overlay window through a normal refresh
// (briefing → Refresh → loading screen → ready → fade → briefing) and
// captures what WM_PAINT would draw about every 15 ms, on real Windows.
// QA v0.95.2-RC4..RC6: "Update Complete. 100%" faded over the briefing
// after a refresh. Founder, 2027-01-01: check whether the seasonal theme
// switch (Christmas → New Year's Fireworks at midnight, Fireworks →
// Frostbite on Jan 2) re-shows the loading screen or restarts its fade.
//
// Three runs: no theme change; the theme changes the moment the check
// completes; the theme changes in the middle of the fade. Each must:
// never show the loading screen again once it has ended; finish its fade
// within 400 ms; and draw nothing of the loading screen (logo, "Update
// Complete.", bar) under or over the briefing during the fade.
func loadFadeProof(ov *overlay.Overlay, now time.Time, outDir string) (ok bool, detail string) {
	// Control first: RC6's fade (from the loading frame) must be caught.
	ov.SetOldFadeForTest(true)
	cOK, cDetail := loadFadeRuns(ov, now, outDir, true)
	ov.SetOldFadeForTest(false)
	rOK, rDetail := loadFadeRuns(ov, now, outDir, false)
	return !cOK && rOK, "RC7 fade: " + rDetail + " | control (RC6 fade, must fail): " + cDetail
}

func loadFadeRuns(ov *overlay.Overlay, now time.Time, outDir string, control bool) (ok bool, detail string) {
	demo := briefing.Demo(now)
	type run struct {
		name     string
		from, to time.Time // the logo's calendar before and after the switch
		at       string    // "", "ready" or "fade"
	}
	loc := time.Local
	prefix := "loading-fade"
	if control {
		prefix = "loading-fade-control"
	}
	runs := []run{
		{"no theme change", time.Date(2027, 1, 1, 12, 0, 0, 0, loc), time.Time{}, ""},
		{"Christmas→Fireworks at ready", time.Date(2026, 12, 30, 23, 59, 59, 0, loc), time.Date(2026, 12, 31, 0, 0, 1, 0, loc), "ready"},
		{"Fireworks→Frostbite mid-fade", time.Date(2027, 1, 1, 23, 59, 59, 0, loc), time.Date(2027, 1, 2, 0, 0, 1, 0, loc), "fade"},
	}
	allOK := true
	var parts []string
	for ri, rn := range runs {
		clock := rn.from
		ov.SetLogoClock(func() time.Time { return clock })
		ov.Show(demo)
		pumpFor(900 * time.Millisecond)
		ov.Show(layout.LoadingFor(demo)) // the footer's Refresh: a manual refresh
		pumpFor(400 * time.Millisecond)
		if rn.at == "ready" {
			clock = rn.to
		}
		ov.Update(demo) // the check is done
		var (
			lastLoading        *image.RGBA
			fades              []*image.RGBA
			fadeT              []float64
			fadeOps            int
			ended, reshown     bool
			fadeStart, fadeEnd time.Time
			logos              = map[string]bool{}
			switched           bool
		)
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			winapi.PumpPending()
			img, fs := ov.CaptureFrame()
			logos[fs.Logo] = true
			switch {
			case fs.Loading && ended:
				reshown = true
			case fs.Loading:
				lastLoading = img
			case fs.Fading:
				ended = true
				if fadeStart.IsZero() {
					fadeStart = time.Now()
				}
				if img != nil {
					fades, fadeT = append(fades, img), append(fadeT, fs.FadeT)
				}
				if fs.FadeFromOps > fadeOps {
					fadeOps = fs.FadeFromOps
				}
				if rn.at == "fade" && !switched && fs.FadeT > 0.3 {
					clock, switched = rn.to, true
				}
			default:
				if ended && fadeEnd.IsZero() {
					fadeEnd = time.Now()
				}
				ended = true
			}
			if !fadeEnd.IsZero() && time.Since(fadeEnd) > 1500*time.Millisecond {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		settled, _ := ov.CaptureFrame()
		excess := loadingShowsThrough(lastLoading, settled, fades, fadeT)
		fadeMS := fadeEnd.Sub(fadeStart).Milliseconds()
		okRun := ended && !reshown && !fadeEnd.IsZero() && fadeMS <= 400 && fadeOps == 0 && excess < 8 && lastLoading != nil
		if rn.at != "" && len(logos) < 2 && !winapi.ReduceMotion() {
			okRun = false // the theme never changed: the run proved nothing
		}
		if !okRun {
			allOK = false
		}
		var ls []string
		for l := range logos {
			ls = append(ls, l)
		}
		sort.Strings(ls)
		parts = append(parts, fmt.Sprintf("%s: %d fade frames over %d ms, loading screen after the fade=%v, fade starts from %d loading ops, loading-content brightness in fade frames %.1f (limit 8), logos %v",
			rn.name, len(fades), fadeMS, reshown, fadeOps, excess, ls))
		if len(fades) > 0 {
			if f, err := os.Create(filepath.Join(outDir, fmt.Sprintf("%s-%d-mid.png", prefix, ri+1))); err == nil {
				_ = png.Encode(f, fades[len(fades)/2])
				f.Close()
			}
		}
		if lastLoading != nil {
			if f, err := os.Create(filepath.Join(outDir, fmt.Sprintf("%s-%d-100pct.png", prefix, ri+1))); err == nil {
				_ = png.Encode(f, lastLoading)
				f.Close()
			}
		}
		pumpFor(300 * time.Millisecond)
	}
	ov.SetLogoClock(nil)
	return allOK, fmt.Sprintf("%v", parts)
}

// loadingShowsThrough: how much of the loading screen's own drawing (its
// logo, words and bar: pixels much brighter there than on the briefing
// and its panel) is visible in the fade frames, as mean excess brightness
// (0–255) over what a fade from an empty panel gives. ~0 when the briefing
// fades in on an empty panel; tens when it fades over the loading frame.
func loadingShowsThrough(loading, settled *image.RGBA, fades []*image.RGBA, ts []float64) float64 {
	if loading == nil || settled == nil || len(fades) == 0 {
		return 999
	}
	lum := func(img *image.RGBA, x, y int) float64 {
		c := img.RGBAAt(x, y)
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	w, h := loading.Bounds().Dx(), loading.Bounds().Dy()
	for _, im := range append([]*image.RGBA{settled}, fades...) {
		if im.Bounds().Dx() < w {
			w = im.Bounds().Dx()
		}
		if im.Bounds().Dy() < h {
			h = im.Bounds().Dy()
		}
	}
	// The panel's own shade: the briefing's most common brightness.
	var hist [256]int
	for y := 0; y < h; y += 3 {
		for x := 0; x < w; x += 3 {
			hist[int(lum(settled, x, y))]++
		}
	}
	panel := 0
	for i := range hist {
		if hist[i] > hist[panel] {
			panel = i
		}
	}
	worst := 0.0
	for k, f := range fades {
		t := ts[k]
		a := t * t * (3 - 2*t) // the fade's smoothstep
		if a > 0.85 {
			continue // nearly done: nothing left to see either way
		}
		sum, n := 0.0, 0
		for y := 2; y < h-2; y += 2 {
			for x := 2; x < w-2; x += 2 {
				l, b := lum(loading, x, y), lum(settled, x, y)
				if l-maxf(b, float64(panel)) < 60 {
					continue // not the loading screen's own drawing
				}
				want := a*b + (1-a)*float64(panel)
				sum += lum(f, x, y) - want
				n++
			}
		}
		if n > 50 {
			if e := sum / float64(n); e > worst {
				worst = e
			}
		}
	}
	return worst
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
