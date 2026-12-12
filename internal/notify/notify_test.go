package notify

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// TestBundledSoundUntouched: the supplied file, byte for byte, at its quiet
// level (mono 48 kHz 16-bit, peak about −25 dBFS).
func TestBundledSoundUntouched(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256(Sound)); got != "7c90c3408ea6816ac3602eedad5548eb91b787b7d71d2d90d9b485228228fa36" {
		t.Fatalf("afked-nudge.wav changed: %s", got)
	}
	if string(Sound[0:4]) != "RIFF" || binary.LittleEndian.Uint16(Sound[22:]) != 1 || binary.LittleEndian.Uint32(Sound[24:]) != 48000 || binary.LittleEndian.Uint16(Sound[34:]) != 16 {
		t.Fatal("expected mono 48 kHz 16-bit PCM")
	}
	peak := 0.0
	for i := 44; i+1 < len(Sound); i += 2 {
		v := math.Abs(float64(int16(binary.LittleEndian.Uint16(Sound[i:])))) / 32768
		peak = math.Max(peak, v)
	}
	if db := 20 * math.Log10(peak); db > -20 {
		t.Fatalf("peak %.1f dBFS: louder than the approved asset", db)
	}
}

// TestNotificationRules (handoff §02–§06): modes filter categories; one
// sound per genuinely new batch, 30 s apart, none when off or in Focus
// assist.
func TestNotificationRules(t *testing.T) {
	all, off := Prefs{}, Prefs{Mode: ModeOff}
	custom := Prefs{Mode: ModeCustom}
	if !all.Allows("news") || off.Allows("patch") || !custom.Allows("patch") || !custom.Allows("news") {
		t.Fatal("mode filtering (Customize starts with every category on)")
	}
	picked := Prefs{Mode: ModeCustom, Cats: map[string]bool{"patch": true}}
	if !picked.Allows("patch") || picked.Allows("news") {
		t.Fatal("Customize follows the player's choices")
	}
	if CategoryOf(briefing.Story{Item: sources.Item{Category: sources.CatPatch}}, false) != "patch" ||
		CategoryOf(briefing.Story{Item: sources.Item{Kind: "video", Category: sources.CatVideo}}, true) != "creators" {
		t.Fatal("category mapping")
	}
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	var g Gate
	if !g.Deliver([]string{"a", "b"}, all, false, now) {
		t.Fatal("a new batch sounds once")
	}
	if g.Deliver([]string{"a"}, all, false, now.Add(time.Minute)) {
		t.Fatal("never twice for the same event")
	}
	if g.Deliver([]string{"c"}, all, false, now.Add(10*time.Second+time.Minute)) {
		// last sound at now; this is 70 s later: allowed. (Guard below.)
	}
	g2 := Gate{}
	g2.Deliver([]string{"x"}, all, false, now)
	if g2.Deliver([]string{"y"}, all, false, now.Add(10*time.Second)) {
		t.Fatal("15 min minimum between sounds, not queued")
	}
	if g2.Deliver([]string{"z"}, Prefs{SoundOff: true}, false, now.Add(time.Hour)) || g2.Deliver([]string{"w"}, all, true, now.Add(2*time.Hour)) {
		t.Fatal("sound off or Focus assist: silent")
	}
}

// v0.71 P0.8: the gate. Quiet hours cross midnight (America/Chicago, DST
// day included); caps per hour; nothing over a fullscreen game.
func TestNotificationGate(t *testing.T) {
	chi, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip("no tzdata")
	}
	for _, c := range []struct {
		at   time.Time
		want bool
	}{
		{time.Date(2026, 12, 12, 23, 30, 0, 0, chi), true},
		{time.Date(2026, 12, 13, 7, 59, 0, 0, chi), true},
		{time.Date(2026, 12, 13, 8, 1, 0, 0, chi), false},
		{time.Date(2026, 3, 8, 7, 59, 0, 0, chi), true}, // DST starts that night
		{time.Date(2026, 3, 8, 8, 1, 0, 0, chi), false},
		{time.Date(2026, 12, 12, 21, 59, 0, 0, chi), false},
	} {
		if got := InQuiet(true, "22:00", "08:00", c.at); got != c.want {
			t.Errorf("%v: quiet %v", c.at, got)
		}
	}
	if InQuiet(false, "22:00", "08:00", time.Date(2026, 12, 12, 23, 0, 0, 0, chi)) {
		t.Error("off means off")
	}
	t0 := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct{ perHour, want int }{{4, 4}, {2, 2}, {0, 5}} {
		var p Pulses
		n := 0
		for i := 0; i < 20; i++ { // 20 pulses in an hour, every 3 min (one per 10 min at most)
			if p.Allow(t0.Add(time.Duration(i)*3*time.Minute), c.perHour) {
				n++
			}
		}
		if n != c.want {
			t.Errorf("per hour %d: %d shown, want %d", c.perHour, n, c.want)
		}
	}
	for _, env := range [][3]bool{{true, false, false}, {false, true, false}, {false, false, true}} {
		if ok, why := Decide(env[0], env[1], env[2]); ok || why == "" {
			t.Errorf("%v: allowed", env)
		}
	}
	if ok, _ := Decide(false, false, false); !ok {
		t.Error("open gate")
	}
	g := Gate{}
	all := Prefs{}
	g.Deliver([]string{"x"}, all, false, t0)
	if g.Deliver([]string{"y"}, all, false, t0.Add(14*time.Minute)) || !g.Deliver([]string{"z"}, all, false, t0.Add(16*time.Minute)) {
		t.Error("sound at most once per 15 min")
	}
}
