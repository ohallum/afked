package sources

// DataFile: a static file AFKed publishes on afked.ai (GitHub Pages, free),
// built by its own CI jobs from permitted sources (e.g. weekly WoW class
// builds from Warcraft Logs). Cache-first: the cached copy is served, a
// background refresh runs when it is older than TTL; launch never waits.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type DataFile struct {
	URL      string
	Path     string // on-disk cache
	TTL      time.Duration
	Client   *http.Client
	Disabled func(id string) bool
	ID       string // registry/kill-switch id

	mu         sync.Mutex
	data       []byte
	fetched    time.Time
	loaded     bool
	refreshing bool
	failedAt   time.Time
}

// Bytes returns the cached file (nil when none yet), refreshing it in the
// background when stale.
func (d *DataFile) Bytes() []byte {
	if d.Disabled != nil && d.Disabled(d.ID) {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.loaded {
		d.loaded = true
		if b, err := os.ReadFile(d.Path); err == nil && len(b) > 0 {
			d.data = b
			if st, err := os.Stat(d.Path); err == nil {
				d.fetched = st.ModTime()
			}
		}
	}
	if (d.data == nil || time.Since(d.fetched) > d.TTL) && !d.refreshing && time.Since(d.failedAt) > time.Hour {
		d.refreshing = true
		go d.refresh()
	}
	return d.data
}

func (d *DataFile) refresh() {
	b, err := d.fetch()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.refreshing = false
	if err != nil {
		d.failedAt = time.Now()
		return
	}
	d.data, d.fetched = b, time.Now()
	if d.Path != "" {
		_ = os.WriteFile(d.Path, b, 0o644)
	}
}

func (d *DataFile) fetch() ([]byte, error) {
	c := d.Client
	if c == nil {
		c = PoliteClient(15 * time.Second)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", d.URL, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
