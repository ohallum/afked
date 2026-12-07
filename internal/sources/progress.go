package sources

import (
	"context"
	"sync"
)

// Progress counts source checks during a refresh so the briefing can show
// a loading bar that fills as each source finishes (real progress only).
type Progress struct {
	mu          sync.Mutex
	total, done int
	OnChange    func(done, total int)
}

type progressKey struct{}

// WithProgress attaches p to ctx; fetchers report into it.
func WithProgress(ctx context.Context, p *Progress) context.Context {
	return context.WithValue(ctx, progressKey{}, p)
}

// ProgressFrom returns the refresh's progress (nil-safe methods).
func ProgressFrom(ctx context.Context) *Progress {
	p, _ := ctx.Value(progressKey{}).(*Progress)
	return p
}

// Add announces n more checks.
func (p *Progress) Add(n int) {
	if p == nil || n <= 0 {
		return
	}
	p.mu.Lock()
	p.total += n
	d, t := p.done, p.total
	f := p.OnChange
	p.mu.Unlock()
	if f != nil {
		f(d, t)
	}
}

// Step marks one check finished (successful or not).
func (p *Progress) Step() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.done < p.total {
		p.done++
	}
	d, t := p.done, p.total
	f := p.OnChange
	p.mu.Unlock()
	if f != nil {
		f(d, t)
	}
}

type bgKey struct{}

// WithBackground marks a refresh nobody is looking at (background
// preparation): optional extra requests, like Reddit comment threads for
// TL;DRs, are skipped to keep load and cost low (COST-MODEL §5).
func WithBackground(ctx context.Context) context.Context {
	return context.WithValue(ctx, bgKey{}, true)
}

// IsBackground reports whether ctx is a background refresh.
func IsBackground(ctx context.Context) bool { v, _ := ctx.Value(bgKey{}).(bool); return v }
