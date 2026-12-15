package validate

import (
	"testing"
	"time"
)

// TestSourceCadence: source intel B1-13 (2026-12-14). A press site quiet
// for 10 days is stale (PC Invasion's 2025 items went unnoticed); a patch
// feed quiet for 30 days is fine, at 50 it's stale.
func TestSourceCadence(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	if (SourceHealth{Kind: "Gaming press", Items: 5, Newest: now.AddDate(0, 0, -10)}).Status(now) != "stale" {
		t.Error("10-day-old press feed not stale")
	}
	if (SourceHealth{Kind: "Official (non-Steam)", Items: 5, Newest: now.AddDate(0, 0, -30)}).Status(now) != "ok" {
		t.Error("30-day-old patch feed flagged")
	}
	if (SourceHealth{Kind: "Steam", Items: 5, Newest: now.AddDate(0, 0, -50)}).Status(now) != "stale" {
		t.Error("50-day-old patch feed not stale")
	}
}
