package main

import (
	"afked/internal/safe"
	"context"
	"path/filepath"
	"time"

	"afked/internal/pulse"
)

// pulseClient connects the overlay's "Make AFKed Better" page to the local
// outbox (AFKed Pulse, docs/proposals/pulse.md).
type pulseClient struct {
	ob    *pulse.Outbox
	osVer string
}

func newPulse(dataDir, appVersion, osVer string, disabled func() bool) *pulseClient {
	ob := &pulse.Outbox{Path: filepath.Join(dataDir, "pulse.json"), AppVersion: appVersion}
	ob.Config = func() pulse.Config {
		return pulse.Config{Enabled: pulse.Endpoint != "" && !disabled(), Endpoint: pulse.Endpoint}
	}
	return &pulseClient{ob: ob, osVer: osVer}
}

func (p *pulseClient) build(cat pulse.Category, text string, diag *pulse.Diagnostics) pulse.Submission {
	if diag != nil {
		d := *diag
		d.OS = p.osVer
		diag = &d
	}
	return p.ob.Build(cat, text, diag != nil, diag)
}

// Preview is exactly what Send would queue (shown when details are ticked).
func (p *pulseClient) Preview(cat pulse.Category, text string, diag *pulse.Diagnostics) string {
	return pulse.Preview(p.build(cat, text, diag))
}

// Send queues the feedback and tries to deliver it in the background.
func (p *pulseClient) Send(cat pulse.Category, text string, diag *pulse.Diagnostics) (string, string, error) {
	s := p.build(cat, text, diag)
	if err := p.ob.Submit(s); err != nil {
		return "", "", err
	}
	note := "Saved on this PC. AFKed sends it once feedback opens."
	if p.ob.Config().Usable() {
		note = "On its way to the AFKed team."
		safe.Go("p.Flush", func() { p.Flush() })
	}
	return pulse.ConfirmationFor(s.ID), note, nil
}

// Flush delivers queued feedback (never blocks the overlay).
func (p *pulseClient) Flush() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, _ = p.ob.Flush(ctx)
}

// Loop retries queued feedback every 30 minutes (nothing to do, and no
// network use, while the endpoint is unset or switched off).
func (p *pulseClient) Loop() {
	for {
		p.Flush()
		time.Sleep(30 * time.Minute)
	}
}
