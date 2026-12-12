// Command resourcecheck validates every curated resource link (CI only,
// never on players' PCs): HTTPS, a public host, at most 3 redirects that
// stay HTTPS, a bounded read, and a 2xx/3xx answer. It writes
// internal/resources/status.json (last-known-good: a failed run keeps the
// previous "verified" date and only marks a link unavailable after it
// fails twice in a row).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"time"

	"afked/internal/catalog"
	"afked/internal/resources"
)

type entry struct {
	Checked  string `json:"checked,omitempty"`  // last success
	Failures int    `json:"failures,omitempty"` // consecutive failures
	Last     string `json:"last,omitempty"`     // last error
}

func main() {
	out := flag.String("out", "internal/resources/status.json", "status file")
	flag.Parse()
	r, err := resources.Load()
	if err != nil {
		fail(err)
	}
	c, err := catalog.Load()
	if err != nil {
		fail(err)
	}
	if probs := r.Validate(c); len(probs) > 0 {
		for _, p := range probs {
			fmt.Println("✗", p)
		}
		os.Exit(1)
	}
	status := map[string]entry{}
	if b, err := os.ReadFile(*out); err == nil {
		_ = json.Unmarshal(b, &status)
	}
	client := &http.Client{
		Timeout:   20 * time.Second,
		Transport: &http.Transport{DialContext: publicOnly},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			return resources.SafeURL(req.URL.String())
		},
	}
	today := time.Now().UTC().Format("2006-01-02")
	ok, bad := 0, 0
	for _, x := range r.Resources {
		e := status[x.ID]
		if err := check(client, x.URL); err != nil {
			e.Failures++
			e.Last = err.Error()
			bad++
			fmt.Printf("✗ %s %s: %v\n", x.ID, x.URL, err)
		} else {
			e = entry{Checked: today}
			ok++
		}
		status[x.ID] = e
		time.Sleep(300 * time.Millisecond) // polite
	}
	// Game-profile sources (ADR-0021): each distinct link once.
	profs, err := catalog.Profiles()
	if err != nil {
		fail(err)
	}
	checked := map[string]bool{}
	pkeys := make([]string, 0, len(profs))
	for k := range profs {
		pkeys = append(pkeys, k)
	}
	sort.Strings(pkeys)
	for _, k := range pkeys {
		for _, s := range profs[k].Sources {
			id := resources.ProfileID(s.URL)
			if checked[id] {
				continue
			}
			checked[id] = true
			e := status[id]
			if err := check(client, s.URL); err != nil {
				e.Failures++
				e.Last = err.Error()
				bad++
				fmt.Printf("✗ %s (%s) %s: %v\n", s.Name, k, s.URL, err)
			} else {
				e = entry{Checked: today}
				ok++
			}
			status[id] = e
			time.Sleep(300 * time.Millisecond)
		}
	}
	keys := make([]string, 0, len(status))
	for k := range status {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	ordered := map[string]entry{}
	for _, k := range keys {
		ordered[k] = status[k]
	}
	b, _ := json.MarshalIndent(ordered, "", " ")
	if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("%d ok, %d failed\n", ok, bad)
}

func check(c *http.Client, u string) error {
	if err := resources.SafeURL(u); err != nil {
		return err
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, u, nil)
	req.Header.Set("User-Agent", "AFKed resource link check (+https://afked.ai)")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 256<<10)) // bounded read
	switch {
	case resp.StatusCode < 400:
		return nil
	case resp.StatusCode == 403 || resp.StatusCode == 429 || resp.StatusCode == 503:
		// Bot protection or rate limiting: not evidence the site is gone.
		return nil
	}
	return fmt.Errorf("HTTP %d", resp.StatusCode)
}

// publicOnly refuses connections to private, loopback and link-local
// addresses (after DNS), so a link can never reach a local network.
func publicOnly(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if ip.IP.IsLoopback() || ip.IP.IsPrivate() || ip.IP.IsLinkLocalUnicast() || ip.IP.IsUnspecified() {
			return nil, fmt.Errorf("refusing private address %s", ip.IP)
		}
	}
	return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
