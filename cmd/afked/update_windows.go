package main

import (
	"afked/internal/safe"
	"context"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"afked/internal/update"
)

// Automatic updates (founder, 2026-12-11): check a few minutes after start
// and every 6 hours; download and verify the signed build in the
// background; swap the .exe only while no game runs and AFKed is closed,
// then restart into the new version. Store builds update through the
// Store; nothing happens until the update key is built in (docs/UPDATES.md).
type updater struct {
	exe     string
	idle    func() bool // no game running and the overlay closed
	logf    func(string, ...any)
	mu      sync.Mutex
	ready   string // verified build waiting to be swapped in
	version string // its version
}

func (u *updater) pending() string { return filepath.Join(filepath.Dir(u.exe), "AFKed.update.exe") }

// check looks for a newer signed build and downloads it. It returns the
// newer version, "" if up to date.
func (u *updater) check(ctx context.Context) (string, error) {
	c := &http.Client{Timeout: 60 * time.Second}
	m, err := update.Fetch(ctx, c, update.ManifestURL, update.PublicKey)
	if err != nil {
		return "", err
	}
	if !update.Newer(m.Version, version) {
		return "", nil
	}
	u.mu.Lock()
	have := u.version == m.Version && u.ready != ""
	u.mu.Unlock()
	if !have {
		if err := update.Download(ctx, c, m, u.pending()); err != nil {
			return "", err
		}
		u.mu.Lock()
		u.ready, u.version = u.pending(), m.Version
		u.mu.Unlock()
		u.logf("update %s downloaded and verified; installs when no game is running", m.Version)
	}
	return m.Version, nil
}

// apply swaps the verified build in and starts it; the new copy asks this
// one to exit (the installer's quitRunning). false if nothing to do.
func (u *updater) apply() bool {
	u.mu.Lock()
	ready := u.ready
	u.mu.Unlock()
	if ready == "" {
		return false
	}
	old := filepath.Join(filepath.Dir(u.exe), "AFKed.old.exe")
	os.Remove(old)
	if err := os.Rename(u.exe, old); err != nil {
		u.logf("update: can't move the running copy aside: %v", err)
		return false
	}
	if err := os.Rename(ready, u.exe); err != nil {
		os.Rename(old, u.exe) // put it back
		u.logf("update: can't place the new copy: %v", err)
		return false
	}
	if err := exec.Command(u.exe, "-after-update", "-background").Start(); err != nil {
		os.Remove(u.exe)
		os.Rename(old, u.exe)
		u.logf("update: can't start the new copy: %v", err)
		return false
	}
	u.mu.Lock()
	u.ready = ""
	u.mu.Unlock()
	u.logf("update installed: restarting into %s", u.version)
	return true
}

// run is the background loop.
func (u *updater) run(ctx context.Context) {
	sleep := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	if !sleep(3*time.Minute + time.Duration(rand.Int63n(int64(5*time.Minute)))) {
		return
	}
	next := time.Now()
	for {
		if time.Now().After(next) {
			if _, err := u.check(ctx); err != nil {
				u.logf("update check: %v", err)
			}
			next = time.Now().Add(6*time.Hour + time.Duration(rand.Int63n(int64(time.Hour))))
		}
		if u.idle() && u.apply() {
			return // the new copy takes over
		}
		if !sleep(time.Minute) {
			return
		}
	}
}

// finishUpdate runs in the new copy: the old one is asked to exit, and
// its file is removed once it has.
func finishUpdate(exe string) {
	quitRunning()
	old := filepath.Join(filepath.Dir(exe), "AFKed.old.exe")
	safe.Go("update_windows.go:126", func() {
		for i := 0; i < 20; i++ { // the old copy may take a moment to exit
			if err := os.Remove(old); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	})
}
