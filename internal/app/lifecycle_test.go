package app

import (
	"testing"
	"time"

	"afked/internal/store"
)

// v0.71 P0.8 (N1): "AFKed is still running in the tray" shows once ever;
// over a game it waits without being used up; Reset tips shows it again.
func TestTrayHintOnce(t *testing.T) {
	a, _, _, c := newApp(t, &fakeFetcher{})
	if a.TrayHintDue(false) || a.TrayHintDue(false) || a.TrayHintDue(false) {
		t.Fatal("never over a game")
	}
	n := 0
	for i := 0; i < 10; i++ {
		c.add(time.Minute)
		if a.TrayHintDue(true) {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d hints in 10 tray-minimizes, want 1", n)
	}
	// A restart (state reloaded) still remembers it.
	a.saveState()
	b := New(a.Store, &fakePoller{}, &fakeUI{upd: make(chan struct{}, 4)}, &fakeFetcher{})
	b.Now = c.now
	if b.TrayHintDue(true) {
		t.Fatal("hint again after restart")
	}
	b.ResetTips()
	if !b.TrayHintDue(true) || b.TrayHintDue(true) {
		t.Fatal("Reset tips: once more")
	}
	b.ResetTips()
	b.MarkTrayHintKnown() // chose the tray in Settings: they know
	if b.TrayHintDue(true) {
		t.Fatal("skipped when the player chose the tray")
	}
}

// v0.71 P0.8: the gate in the app: quiet hours and the hourly cap.
func TestNotifyGateSettings(t *testing.T) {
	a, _, _, c := newApp(t, &fakeFetcher{})
	st := a.Settings()
	if st.OnClose != store.CloseTray || st.OnTimeToPlay != store.ClosePill || st.AlertsPerHour != 4 {
		t.Fatalf("defaults %+v", st)
	}
	if ok, _ := a.NotifyGate(true, false); ok {
		t.Fatal("fullscreen: held back")
	}
	shown := 0
	for i := 0; i < 20; i++ {
		c.add(3 * time.Minute)
		if ok, _ := a.NotifyGate(false, false); ok {
			shown++
		}
	}
	if shown > 4 {
		t.Fatalf("%d pulses in an hour, cap 4", shown)
	}
	st.QuietHours = store.QuietHours{Enabled: true, From: "00:00", To: "23:59"}
	a.SetSettings(st)
	c.add(2 * time.Hour)
	if ok, why := a.NotifyGate(false, false); ok || why != "your quiet hours" {
		t.Fatalf("quiet hours: %v %q", ok, why)
	}
}
