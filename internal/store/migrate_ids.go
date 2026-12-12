package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
	"afked/internal/xp"
)

// Migration 002 (v0.71 P0.2): one identity per game. Keys saved before the
// catalog knew a game, or before a hub's games became its titles, are
// merged into the canonical key everywhere they appear:
//   local-cod25, steam-3606480 → steam-1938090@bo7 (Black Ops 7)
//   steam-2933620              → steam-1938090@bo6
//   bnet-wowclassic            → bnet-wow@classic
// Mastery of a hub's titles adds up under the hub (215 + 165 = 380).

// canonicalCatalog: the embedded catalog (tests may replace it).
var canonicalCatalog = func() *catalog.Catalog {
	c, err := catalog.Load()
	if err != nil {
		return nil
	}
	return c
}

func migrateCanonicalIDs(s *Store, st *State, now time.Time, rec *MigrationRecord) {
	cat := canonicalCatalog()
	if cat == nil {
		return
	}
	re := func(k string) string {
		if k == "" {
			return k
		}
		return cat.Canonical(k)
	}
	mk := cat.MasteryKey
	merged := map[string]bool{}

	// Games.
	keys := make([]string, 0, len(st.Games))
	for k := range st.Games {
		keys = append(keys, k)
	}
	sort.Strings(keys) // deterministic merge order (idempotent output)
	for _, k := range keys {
		nk := re(k)
		if nk == k {
			continue
		}
		merged[k] = true
		src := st.Games[k]
		delete(st.Games, k)
		if src == nil {
			continue
		}
		if n := cat.NameFor(nk); n != "" {
			src.Name = n
		}
		if g := cat.LookupKey(nk); g != nil && g.SteamAppID != 0 {
			src.SteamAppID = g.SteamAppID
		}
		if dst := st.Games[nk]; dst != nil {
			mergeGame(dst, src)
		} else {
			st.Games[nk] = src
		}
	}

	st.FavGames = remapList(st.FavGames, re)
	st.PinTools = remapList(st.PinTools, re)
	for id, sp := range st.Sponsorship {
		if sp != nil {
			sp.ByGame = remapCounts(sp.ByGame, re)
		}
		st.Sponsorship[id] = sp
	}

	// XP: mastery adds up under the mastery key; tier unlocks follow it.
	x := &st.XP
	if x.Version != 0 {
		x.Mastery = remapCounts(x.Mastery, mk)
		un := map[string]int64{}
		for id, at := range x.Unlocked {
			if strings.HasPrefix(id, "mastery:") {
				if i := strings.LastIndexByte(id, ':'); i > len("mastery:") {
					id = "mastery:" + mk(id[len("mastery:"):i]) + id[i:]
				}
			}
			if old, ok := un[id]; !ok || at < old {
				un[id] = at
			}
		}
		x.Unlocked = un
		for g, v := range x.Mastery {
			for t := 1; t <= xp.MasteryTier(v); t++ {
				id := "mastery:" + g + ":" + itoa(t)
				if _, ok := x.Unlocked[id]; !ok {
					x.Unlocked[id] = now.Unix()
				}
			}
		}
		for slot, v := range x.Equipped {
			parts := remapList(strings.Split(v, ","), func(id string) string {
				if i := strings.LastIndexByte(id, ':'); strings.HasPrefix(id, "mastery:") && i > len("mastery:") {
					return "mastery:" + mk(id[len("mastery:"):i]) + id[i:]
				}
				return id
			})
			x.Equipped[slot] = strings.Join(parts, ",")
		}
		x.Launched = remapBools(x.Launched, re)
		x.Explored = remapBools(x.Explored, re)
		x.Recent = remapList(x.Recent, func(id string) string { return remapTokens(id, re) })
		x.Names = remapNames(x.Names, re, cat)
		seen := map[string]int64{}
		for k, v := range x.Seen {
			nk := remapTokens(k, re)
			if old, ok := seen[nk]; !ok || v < old {
				seen[nk] = v
			}
		}
		x.Seen = seen
	}

	rec.Merged = len(merged)
	s.migrateBuildsFile(re, now)
}

func mergeGame(dst, src *GameState) {
	dst.Launches += src.Launches
	if !src.FirstSeen.IsZero() && (dst.FirstSeen.IsZero() || src.FirstSeen.Before(dst.FirstSeen)) {
		dst.FirstSeen = src.FirstSeen
	}
	if src.LastStart.After(dst.LastStart) {
		dst.LastStart = src.LastStart
	}
	if src.LastEnd.After(dst.LastEnd) {
		dst.LastEnd = src.LastEnd
	}
	if !src.AwaySince.IsZero() && (dst.AwaySince.IsZero() || src.AwaySince.Before(dst.AwaySince)) {
		dst.AwaySince = src.AwaySince
	}
	dst.LookOnly = dst.LookOnly && src.LookOnly
	dst.Shown = mergeTimes(dst.Shown, src.Shown)
	dst.Viewed = mergeTimes(dst.Viewed, src.Viewed)
	dst.ResOpened = mergeTimes(dst.ResOpened, src.ResOpened)
	if dst.ViewedSig == nil && len(src.ViewedSig) > 0 {
		dst.ViewedSig = map[string]string{}
	}
	for k, v := range src.ViewedSig {
		if _, ok := dst.ViewedSig[k]; !ok {
			dst.ViewedSig[k] = v
		}
	}
	if dst.Rated == nil && len(src.Rated) > 0 {
		dst.Rated = map[string]int8{}
	}
	for k, v := range src.Rated {
		if _, ok := dst.Rated[k]; !ok {
			dst.Rated[k] = v
		}
	}
	dst.ResFav = remapList(append(dst.ResFav, src.ResFav...), func(s string) string { return s })
	dst.ResPin = remapList(append(dst.ResPin, src.ResPin...), func(s string) string { return s })
	if dst.Intel.Mode == "" && dst.Intel.Topic == "" {
		dst.Intel = src.Intel
	}
}

func mergeTimes(dst, src map[string]int64) map[string]int64 {
	if len(src) == 0 {
		return dst
	}
	if dst == nil {
		dst = map[string]int64{}
	}
	for k, v := range src {
		if old, ok := dst[k]; !ok || v < old {
			dst[k] = v
		}
	}
	return dst
}

// remapList renames and de-duplicates, keeping the first occurrence.
func remapList(in []string, re func(string) string) []string {
	if in == nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, k := range in {
		k = re(k)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
}

func remapCounts(in map[string]int, re func(string) string) map[string]int {
	if in == nil {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[re(k)] += v
	}
	return out
}

func remapBools(in map[string]bool, re func(string) string) map[string]bool {
	if in == nil {
		return nil
	}
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[re(k)] = out[re(k)] || v
	}
	return out
}

func remapNames(in map[string]string, re func(string) string, cat *catalog.Catalog) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		nk := re(k)
		if nk != k {
			if n := cat.NameFor(nk); n != "" {
				v = n
			}
		}
		if _, ok := out[nk]; !ok || nk != k {
			out[nk] = v
		}
	}
	return out
}

// remapTokens renames game keys inside a compound ID
// ("once:discover_game:local-cod25", "tool:ttk|local-cod25").
func remapTokens(id string, re func(string) string) string {
	var b strings.Builder
	start := 0
	flush := func(end int) {
		tok := id[start:end]
		if strings.Contains(tok, "-") {
			tok = re(tok)
		}
		b.WriteString(tok)
	}
	for i := 0; i < len(id); i++ {
		if id[i] == ':' || id[i] == '|' {
			flush(i)
			b.WriteByte(id[i])
			start = i + 1
		}
	}
	flush(len(id))
	return b.String()
}

// migrateBuildsFile rewrites builds.json's game keys (Build Lab, P0.2).
// Unknown fields are kept; a backup is written first.
func (s *Store) migrateBuildsFile(re func(string) string, now time.Time) {
	p := filepath.Join(s.dir, "builds.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return
	}
	changed := false
	if bs, ok := doc["builds"].([]any); ok {
		for _, b := range bs {
			m, ok := b.(map[string]any)
			if !ok {
				continue
			}
			if g, ok := m["game"].(string); ok && re(g) != g {
				m["game"] = re(g)
				changed = true
			}
		}
	}
	if used, ok := doc["used"].(map[string]any); ok {
		nu := map[string]any{}
		for k, v := range used {
			nk := remapTokens(k, re)
			changed = changed || nk != k
			nu[nk] = v
		}
		doc["used"] = nu
	}
	if !changed {
		return
	}
	s.backup("builds.json", raw, "", now)
	if b, err := json.MarshalIndent(doc, "", "  "); err == nil {
		_ = atomicWrite(p, b)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
