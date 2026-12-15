package sources

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrCoolingDown: AFKed is leaving a site alone for now (it asked us to
// wait, or kept failing). The cached intelligence is used instead.
var ErrCoolingDown = errors.New("source cooling down (Retry-After / circuit breaker)")

// Polite is the shared HTTP layer for every source request (Founder Cost
// Mandate §12): it honours Retry-After, records Cache-Control max-age /
// Expires so fresh responses aren't re-requested, and opens a per-site
// circuit breaker after repeated failures (exponential backoff, 15 min to
// 6 h). One site failing never stops the others.
type Polite struct {
	Base http.RoundTripper
	h1   map[string]bool // hosts that reset HTTP/2 streams: ask over HTTP/1.1
	Now  func() time.Time

	mu    sync.Mutex
	hosts map[string]*hostState
	fresh map[string]time.Time // URL -> fresh until (from Cache-Control/Expires)
	// deniedURL: addresses that refused us (403/401/451), left alone for a
	// week. One refused address never blocks its whole site (founder,
	// 2026-12-14: one Steam app's 403 cut every game's Steam news for a
	// week); three different ones do.
	deniedURL map[string]time.Time
	refused   map[string]map[string]time.Time // host -> URL -> when refused
}

type hostState struct {
	fails int
	until time.Time
}

// DefaultPolite is shared by all source fetchers in the process.
var DefaultPolite = &Polite{}

// PoliteClient returns an http.Client using the shared polite transport.
func PoliteClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: DefaultPolite}
}

func (p *Polite) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// RoundTrip implements http.RoundTripper.
func (p *Polite) RoundTrip(req *http.Request) (*http.Response, error) {
	host := req.URL.Hostname()
	p.mu.Lock()
	if p.hosts == nil {
		p.hosts, p.fresh = map[string]*hostState{}, map[string]time.Time{}
	}
	hs := p.hosts[host]
	if hs == nil {
		hs = &hostState{}
		p.hosts[host] = hs
	}
	if p.now().Before(hs.until) {
		p.mu.Unlock()
		return nil, ErrCoolingDown
	}
	if p.now().Before(p.deniedURL[urlKey(req.URL)]) {
		p.mu.Unlock()
		return nil, ErrCoolingDown
	}
	p.mu.Unlock()

	base := p.Base
	if base == nil {
		base = http.DefaultTransport
		p.mu.Lock()
		if p.h1[host] {
			base = http1Transport // this host refuses HTTP/2
		}
		p.mu.Unlock()
	}
	resp, err := base.RoundTrip(req)
	if err != nil && isHTTP2Refusal(err) && req.Body == nil {
		// Some sites reset Go's HTTP/2 streams (Minecraft.net, every fetch
		// since v0.89: "stream error: INTERNAL_ERROR"). Ask once more over
		// HTTP/1.1, and remember the host (2026-12-15).
		p.mu.Lock()
		if p.h1 == nil {
			p.h1 = map[string]bool{}
		}
		p.h1[host] = true
		p.mu.Unlock()
		resp, err = http1Transport.RoundTrip(req)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if err != nil && errors.Is(req.Context().Err(), context.Canceled) {
		// AFKed stopped asking (the player moved to another game): not
		// the site's failure, so no cooldown (founder, 2026-12-14: ten
		// briefs in a row left the next one unable to check).
		return resp, err
	}
	fail := err != nil
	if resp != nil {
		switch {
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable:
			fail = true
			if d := retryAfter(resp.Header.Get("Retry-After"), now); d > 0 {
				hs.until = now.Add(minDur(d, 24*time.Hour))
				hs.fails++
				return resp, err
			}
		case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusUnavailableForLegalReasons:
			// The site refuses automated access: leave it alone for a day
			// (automatic refreshes skip it for a week) instead of retrying.
			if p.siteRefusesLocked(host, urlKey(req.URL), now) {
				hs.fails++
				hs.until = now.Add(24 * time.Hour)
				DefaultSchedule.Deny(host, now.Add(7*24*time.Hour))
			}
			return resp, err
		case resp.StatusCode >= 500:
			fail = true
		case resp.StatusCode < 400:
			if t := freshUntil(resp.Header, now); !t.IsZero() {
				p.fresh[req.URL.String()] = t
			}
		}
	}
	if fail {
		hs.fails++
		if hs.fails >= 3 {
			back := 15 * time.Minute << uint(minInt(hs.fails-3, 5)) // 15 min … 8 h
			hs.until = now.Add(minDur(back, 6*time.Hour))
		}
	} else {
		hs.fails, hs.until = 0, time.Time{}
	}
	return resp, err
}

// FreshUntil: when the source said its response stays fresh (zero = unknown).
func (p *Polite) FreshUntil(u string) time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fresh[u]
}

// Cooling reports whether a URL's site is being left alone right now.
func (p *Polite) Cooling(u string) bool {
	pu, err := url.Parse(u)
	if err != nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	hs := p.hosts[pu.Hostname()]
	return (hs != nil && p.now().Before(hs.until)) || p.now().Before(p.deniedURL[urlKey(pu)])
}

func retryAfter(v string, now time.Time) time.Duration {
	if v == "" {
		return 0
	}
	if s, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		return t.Sub(now)
	}
	return 0
}

func freshUntil(h http.Header, now time.Time) time.Time {
	cc := strings.ToLower(h.Get("Cache-Control"))
	if strings.Contains(cc, "no-store") || strings.Contains(cc, "no-cache") {
		return time.Time{}
	}
	for _, part := range strings.Split(cc, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "max-age=") {
			if s, err := strconv.Atoi(strings.TrimPrefix(part, "max-age=")); err == nil && s > 0 {
				return now.Add(minDur(time.Duration(s)*time.Second, 24*time.Hour))
			}
		}
	}
	if e := h.Get("Expires"); e != "" {
		if t, err := http.ParseTime(e); err == nil && t.After(now) {
			if t.Sub(now) > 24*time.Hour {
				return now.Add(24 * time.Hour)
			}
			return t
		}
	}
	return time.Time{}
}

func minDur(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// siteRefusesLocked records a refused address; the whole site counts as
// refusing once three different addresses refused within a day.
func (p *Polite) siteRefusesLocked(host, u string, now time.Time) bool {
	if p.deniedURL == nil {
		p.deniedURL, p.refused = map[string]time.Time{}, map[string]map[string]time.Time{}
	}
	p.deniedURL[u] = now.Add(7 * 24 * time.Hour)
	r := p.refused[host]
	if r == nil {
		r = map[string]time.Time{}
		p.refused[host] = r
	}
	r[u] = now
	n := 0
	for k, at := range r {
		if now.Sub(at) > 24*time.Hour {
			delete(r, k)
			continue
		}
		n++
	}
	return n >= 3
}

// urlKey: an address without its key or session parameters.
func urlKey(u *url.URL) string {
	c := *u
	q := c.Query()
	q.Del("key")
	c.RawQuery = q.Encode()
	c.Fragment = ""
	return c.String()
}

// http1Transport: the default transport with HTTP/2 turned off.
var http1Transport = func() http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ForceAttemptHTTP2 = false
	t.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	return t
}()

// isHTTP2Refusal: the server reset or refused the HTTP/2 stream.
func isHTTP2Refusal(err error) bool {
	s := err.Error()
	return strings.Contains(s, "stream error") || strings.Contains(s, "http2:") || strings.Contains(s, "INTERNAL_ERROR") || strings.Contains(s, "PROTOCOL_ERROR")
}
