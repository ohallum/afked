package sources

import (
	"encoding/json"
	"hash/fnv"
	"math/rand"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Automatic refresh rules (founder, 2026-12-11). They apply to background
// refreshes only: a launch or a click on Refresh reads every source again
// (reuseCached), within each source's own limits (guard caps, Retry-After,
// backoff).
//
//	official game news, Steam news   30 min (was 60; founder 2026-12-11)
//	patch notes and hotfixes          30 min (was 2 h; founder 2026-12-11)
//	a meta site's news feed           30 min (Wowhead news carries patch notes)
//	Reddit, YouTube, creators, Twitch 2 h
//	events and rewards                4 h
//	Wowhead, Icy Veins, meta sites    6 h
//	game guides                       24 h
//	recommended settings              48 h
//	Toolkit, Discord links            7 days
const (
	// Official news and patch notes: every 30 minutes (founder,
	// 2026-12-11: "a big new wow update came out like 10 minutes ago, it
	// should be skimming patch notes on games more frequent").
	EveryNews     = 30 * time.Minute
	EveryPatch    = 30 * time.Minute
	EveryVideo    = 2 * time.Hour
	EveryEvents   = 4 * time.Hour
	EveryMeta     = 6 * time.Hour
	EveryGuides   = 24 * time.Hour
	EverySettings = 48 * time.Hour
	EveryToolkit  = 7 * 24 * time.Hour
	// AutoCheck: how often AFKed looks for anything due (a local check;
	// only due sources are fetched). 10 min so 30-minute sources aren't
	// pushed to 60 by the per-install stagger.
	AutoCheck = 10 * time.Minute
)

var metaHosts = []string{"wowhead.com", "icy-veins.com", "mobalytics.gg", "u.gg", "op.gg", "lolalytics.com", "dotabuff.com",
	"opendota.com", "metafy.gg", "wzstats.gg", "sym.gg", "truegamedata.com", "codmunity.gg", "maxroll.gg", "murlok.io",
	"archon.gg", "warcraftlogs.com", "blitz.gg", "tracker.gg", "tftactics.gg", "metatft.com", "vlr.gg", "thespike.gg"}
var guideHosts = []string{"game8.co", "fextralife.com", "fandom.com", "wiki.gg", "warcraft.wiki.gg", "ign.com/wikis", "warcrafttavern.com", "pcgamesn.com/guides"}

// AutoEvery is how often a feed may be re-read by an automatic refresh.
func AutoEvery(fd Feed) time.Duration {
	u := strings.ToLower(fd.URL + " " + fd.Name)
	host := ""
	if pu, err := url.Parse(fd.URL); err == nil {
		host = strings.ToLower(pu.Hostname())
	}
	has := func(list []string) bool {
		for _, h := range list {
			if strings.Contains(h, "/") {
				if strings.Contains(u, h) {
					return true
				}
			} else if host == h || strings.HasSuffix(host, "."+h) {
				return true
			}
		}
		return false
	}
	switch {
	case fd.Subreddit != "" || fd.ID == "reddit", fd.Kind == "video", fd.Handle != "", strings.Contains(host, "twitch.tv"):
		return EveryVideo
	case strings.Contains(u, "/news") || strings.Contains(u, "patch") || strings.Contains(u, "hotfix"):
		// A meta site's news feed is news (Wowhead news carries WoW's
		// patch notes and hotfixes first), not its 6-hour guides.
		if strings.Contains(u, "patch") || strings.Contains(u, "hotfix") {
			return EveryPatch
		}
		return EveryNews
	case has(metaHosts):
		return EveryMeta
	case has(guideHosts) || strings.Contains(u, "guide"):
		return EveryGuides
	case strings.Contains(u, "setting"):
		return EverySettings
	case strings.Contains(u, "event") || strings.Contains(u, "reward"):
		return EveryEvents
	case strings.Contains(u, "patch") || strings.Contains(u, "hotfix"):
		return EveryPatch
	}
	return EveryNews // official news, press and dedicated game sites
}

// Schedule remembers when each source was last read by any refresh, on
// disk, so launching a game, reopening AFKed or restarting it doesn't
// reset the intervals. Safe for concurrent use.
type Schedule struct {
	Path string
	Salt string // per install: staggers requests between PCs

	mu   sync.Mutex
	last map[string]time.Time
	deny map[string]time.Time // host -> automatic retrieval suspended until
	same map[string]int       // consecutive unchanged reads (backoff)
	hash map[string]uint64    // last content hash
	load bool
}

// MaxBackoff: an unchanged source's interval doubles per unchanged read,
// up to 4× its tier (v0.71 §2C.6; reset on change).
const MaxBackoff = 4

// DefaultSchedule is used by every fetcher (Path set at startup).
var DefaultSchedule = &Schedule{}

type scheduleFile struct {
	Salt string               `json:"salt"`
	Last map[string]time.Time `json:"last"`
	Deny map[string]time.Time `json:"deny,omitempty"`
	// DenyV 2: site-wide denials need three refused addresses (v0.86).
	// Older files denied a whole site for one refused address (one Steam
	// app's 403 cut all Steam news): those are cleared once.
	DenyV int               `json:"denyV,omitempty"`
	Same  map[string]int    `json:"same,omitempty"`
	Hash  map[string]uint64 `json:"hash,omitempty"`
}

func (s *Schedule) loadLocked() {
	if s.load {
		return
	}
	s.load = true
	s.last, s.deny = map[string]time.Time{}, map[string]time.Time{}
	s.same, s.hash = map[string]int{}, map[string]uint64{}
	if s.Path == "" {
		return
	}
	if b, err := os.ReadFile(s.Path); err == nil {
		var f scheduleFile
		if json.Unmarshal(b, &f) == nil {
			if f.Last != nil {
				s.last = f.Last
			}
			if f.Deny != nil && f.DenyV >= 2 {
				s.deny = f.Deny
			}
			if f.Same != nil {
				s.same = f.Same
			}
			if f.Hash != nil {
				s.hash = f.Hash
			}
			if s.Salt == "" {
				s.Salt = f.Salt
			}
		}
	}
	if s.Salt == "" { // random per install, kept with the schedule
		s.Salt = strconv.FormatInt(rand.Int63(), 36)
	}
}

func (s *Schedule) saveLocked() {
	if s.Path == "" {
		return
	}
	b, _ := json.Marshal(scheduleFile{Salt: s.Salt, Last: s.last, Deny: s.deny, DenyV: 2, Same: s.same, Hash: s.hash})
	tmp := s.Path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, s.Path)
	}
}

// stagger: a stable per-install, per-source offset of up to a tenth of the
// interval, so installs that refreshed together drift apart.
func (s *Schedule) stagger(key string, every time.Duration) time.Duration {
	h := fnv.New32a()
	h.Write([]byte(s.Salt + key))
	return time.Duration(int64(h.Sum32()) % int64(every/10+1))
}

// Due reports whether key may be read again by an automatic refresh.
func (s *Schedule) Due(key string, every time.Duration, now time.Time) bool {
	if s == nil {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	t, ok := s.last[key]
	return !ok || now.Sub(t) >= s.everyLocked(key, every)+s.stagger(key, every)
}

// everyLocked: the interval with the unchanged-content backoff applied.
func (s *Schedule) everyLocked(key string, every time.Duration) time.Duration {
	k := 1
	for i := 0; i < s.same[key] && k < MaxBackoff; i++ {
		k *= 2
	}
	return every * time.Duration(k)
}

// MarkContent records a read and whether its content changed (hash of
// what came back; notModified: a 304). Unchanged reads back the source off.
func (s *Schedule) MarkContent(key string, now time.Time, h uint64, notModified bool) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.loadLocked()
	if notModified || (h != 0 && s.hash[key] == h) {
		s.same[key]++
	} else {
		delete(s.same, key)
		if h != 0 {
			s.hash[key] = h
		}
	}
	s.mu.Unlock()
	s.Mark(key, now)
}

// ItemsHash: a content hash of what a source returned (titles, links and
// dates), so an identical answer counts as unchanged.
func ItemsHash(items []Item) uint64 {
	if len(items) == 0 {
		return 0
	}
	h := fnv.New64a()
	for _, it := range items {
		h.Write([]byte(it.Title + "\x00" + it.URL + "\x00" + it.Published.UTC().Format(time.RFC3339) + "\x00" + Truncate(it.Summary, 300) + "\x01"))
	}
	return h.Sum64()
}

// Mark records that key was just read (by any refresh).
func (s *Schedule) Mark(key string, now time.Time) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	s.last[key] = now
	for k, t := range s.last { // forget sources unused for a month
		if now.Sub(t) > 30*24*time.Hour {
			delete(s.last, k)
			delete(s.same, k)
			delete(s.hash, k)
		}
	}
	s.saveLocked()
}

// Deny suspends automatic retrieval from a host that refused automated
// access (401/403/451) instead of retrying it.
func (s *Schedule) Deny(host string, until time.Time) {
	if s == nil || host == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	if until.After(s.deny[host]) {
		s.deny[host] = until
		s.saveLocked()
	}
}

// Denied reports whether automatic retrieval from host is suspended.
func (s *Schedule) Denied(host string, now time.Time) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	return now.Before(s.deny[host])
}
