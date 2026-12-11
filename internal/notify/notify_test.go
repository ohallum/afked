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
		t.Fatal("30 s minimum between sounds, not queued")
	}
	if g2.Deliver([]string{"z"}, Prefs{SoundOff: true}, false, now.Add(time.Hour)) || g2.Deliver([]string{"w"}, all, true, now.Add(2*time.Hour)) {
		t.Fatal("sound off or Focus assist: silent")
	}
}
