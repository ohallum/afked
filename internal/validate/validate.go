// Package validate runs AFKed's full intelligence pipeline live for the
// founder's flagship games (directive v2 §37–38) and reports what a real
// briefing contains: working source families, items per section, share of
// non-Steam intelligence, duplicates merged, evidence links, examples.
package validate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

// Flagship games (§37).
// Phase 2 §29 validation games first: WoW, CoD, Fortnite, Minecraft, CS2,
// Rust, GTA, LoL, OSRS, Elden Ring; then WoW Forever and Halo MCC.
var Flagship = []string{"bnet-wow", "steam-1938090", "epic-fortnite", "mojang-minecraft", "steam-730", "steam-252490",
	"steam-271590", "riot-lol", "jagex-osrs", "steam-1245620", "bnet-wow@forever", "steam-976730",
	// Older games (continuous iteration: evergreen content must still help).
	"steam-489830", "steam-292030", "steam-105600", "steam-413150"}

// Family groups sources into independent source families.
func Family(fd sources.Feed) string {
	switch {
	case fd.Subreddit != "":
		return "Reddit"
	case fd.Handle != "":
		return "YouTube creators"
	case fd.Role == "official" || fd.Kind == "official":
		return "Official (non-Steam)"
	case fd.Role == "site":
		return "Game sites"
	}
	return "Gaming press"
}

// GameReport is one flagship game's live result.
type GameReport struct {
	Game         string
	Families     map[string]int    // family -> items fetched
	FamilyErrors map[string]string // family -> first error (when no items)
	// Feed counts: all fetched, failed with a server or network error,
	// failed any other way (RC3 CI: 14 of Minecraft's YouTube feeds
	// answered 503 and the one that answered had nothing current).
	FeedsTotal, FeedsUpstream, FeedsOtherErr int
	Feeds                                    []string // per-feed lines
	Items                                    int
	Stories                                  int
	NonSteamPct                              float64
	EvidencePct                              float64
	Merged                                   int // reports merged into other stories (duplicates suppressed)
	Sections                                 map[string]int
	BeforeYouPlay                            []string
	TryToday                                 []string
	LatestPatch                              string
	TopVideos                                []string
	Reddit                                   []string
	GenMS                                    int64
	// Audit: the intelligence rules this game's live briefing breaks
	// (briefing.Audit; founder 2026-12-12: every rule, every game).
	Audit []string
	// Quality: the briefing quality benchmark (BACKLOG P1-1): a 0–100
	// score and what cost points. Reported, never failing.
	Quality         float64
	QualityFindings []string
	Dropped         map[string]int
	Examples        map[string][]string
	// Coverage: the source coverage matrix row (Phase 2 §23): per intelligence
	// family, items/stories found or the blocker.
	Coverage map[string]string
	Useful   int  // stories + latest patch + videos + guides/meta library
	Older    bool // an older/quiet game (OlderGames)
	Checked  time.Time
}

// CoverageFamilies are the matrix columns.
var CoverageFamilies = []string{"Official", "Community", "Video", "Builds & meta", "Optimization", "Events & rewards"}

// Run evaluates the given catalog games live.
func Run(ctx context.Context, cat *catalog.Catalog, ids []string, now time.Time) []GameReport {
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	steam := sources.NewSteamNews()
	steam.NewsApp = cat.NewsAppFor
	var out []GameReport
	for _, id := range ids {
		g := cat.LookupKey(id)
		if g == nil {
			continue
		}
		name := g.Name
		if ed := g.EditionOf(id); ed != nil {
			name = ed.Name
		}
		rep := GameReport{Game: name, Families: map[string]int{}, FamilyErrors: map[string]string{}, Sections: map[string]int{}}
		var mu sync.Mutex
		var all []sources.Item
		var wg sync.WaitGroup
		sem := make(chan struct{}, 6)
		for _, fd := range feeds.FeedsFor(id) {
			wg.Add(1)
			go func(fd sources.Feed) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				c, cancel := context.WithTimeout(ctx, 20*time.Second)
				items, err := feeds.FetchFeed(c, id, fd)
				cancel()
				fam := Family(fd)
				mu.Lock()
				defer mu.Unlock()
				rep.FeedsTotal++
				if err != nil {
					if upstreamErr.MatchString(err.Error()) {
						rep.FeedsUpstream++
					} else {
						rep.FeedsOtherErr++
					}
					if rep.Families[fam] == 0 && rep.FamilyErrors[fam] == "" {
						rep.FamilyErrors[fam] = err.Error()
					}
					rep.Feeds = append(rep.Feeds, fmt.Sprintf("%s [%s]: ERROR %v", fd.Name, fam, err))
					return
				}
				rep.Families[fam] += len(items)
				if len(items) > 0 {
					delete(rep.FamilyErrors, fam)
				}
				img, hl, tl := 0, 0, 0
				for _, it := range items {
					if it.Image != "" {
						img++
					}
					if len(it.Highlights) > 0 {
						hl++
					}
					if len(it.TLDR) > 0 {
						tl++
					}
				}
				rep.Feeds = append(rep.Feeds, fmt.Sprintf("%s [%s]: %d items, %d images, %d with changes, %d with comment TL;DR", fd.Name, fam, len(items), img, hl, tl))
				all = append(all, items...)
			}(fd)
		}
		wg.Wait()
		if g.SteamAppID != 0 {
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			items, err := steam.Fetch(c, id, g.SteamAppID)
			cancel()
			// One retry on a server or network error (QA v0.95.1-RC3: a
			// Steam News timeout left Skyrim and Terraria with nothing).
			if err != nil && upstreamErr.MatchString(err.Error()) {
				time.Sleep(retryWait)
				c, cancel := context.WithTimeout(ctx, 20*time.Second)
				items, err = steam.Fetch(c, id, g.SteamAppID)
				cancel()
			}
			if err != nil {
				rep.FamilyErrors["Steam News"] = err.Error()
			} else {
				rep.Families["Steam News"] = len(items)
				all = append(all, items...)
			}
		}
		sort.Strings(rep.Feeds)
		rep.Items = len(all)
		t0 := time.Now()
		b := BuildFor(cat, g, id, name, all, now)
		rep.GenMS = time.Since(t0).Milliseconds()
		rep.Coverage, rep.Checked = coverage(rep, all, b), now
		rep.Older = OlderGames[id]
		rep.Stories = len(b.Stories)
		for _, v := range briefing.Audit(b, now) {
			rep.Audit = append(rep.Audit, v.String())
		}
		q := briefing.Quality(b, now)
		rep.Quality = q.Score
		for _, f := range q.Findings {
			rep.QualityFindings = append(rep.QualityFindings, f.String())
		}
		// Useful: everything the briefing shows (a quiet week still has the
		// latest patch, current guides/meta and relevant videos).
		rep.Useful = len(b.Stories) + len(b.TopVideos) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
		if b.LatestPatch != nil {
			rep.Useful++
		}
		rep.Dropped, rep.Examples = b.Dropped, b.Examples
		nonSteam, withURL, members := 0, 0, 0
		for _, s := range b.Stories {
			if s.Source != "Steam News" && !strings.HasSuffix(s.Source, " on Steam") {
				nonSteam++
			}
			if strings.HasPrefix(s.URL, "http") {
				withURL++
			}
			members += len(s.MemberIDs)
			rep.Sections[string(s.Section)]++
			if s.Kind == "community" && len(rep.Reddit) < 3 {
				line := fmt.Sprintf("%s (%s, ▲%d, %d comments)", s.Title, s.Source, s.Engagement, s.Comments)
				if len(s.TLDR) > 0 {
					line += " TL;DR: " + s.TLDR[0]
				}
				rep.Reddit = append(rep.Reddit, line)
			}
		}
		if rep.Stories > 0 {
			rep.NonSteamPct = 100 * float64(nonSteam) / float64(rep.Stories)
			rep.EvidencePct = 100 * float64(withURL) / float64(rep.Stories)
		}
		rep.Merged = members - rep.Stories
		for _, t := range b.BeforeYouPlay {
			rep.BeforeYouPlay = append(rep.BeforeYouPlay, fmt.Sprintf("[%s] %s (%s)", t.Section, t.Text, t.Source))
		}
		for _, t := range b.TryToday {
			rep.TryToday = append(rep.TryToday, t.Verb+" "+t.Text+" ("+t.Source+")")
		}
		if p := b.LatestPatch; p != nil {
			sum := intel.Summarize(p.Facts)
			rep.LatestPatch = fmt.Sprintf("%s (%s, %s): %d buffs, %d nerfs, %d fixes, %d listed changes", p.Title, p.Source, p.Published.Format("Jan 2"), sum.Buffs, sum.Nerfs, sum.Fixes, len(p.Facts))
		}
		for i, v := range b.TopVideos {
			if i == 3 {
				break
			}
			rep.TopVideos = append(rep.TopVideos, fmt.Sprintf("%s (%s, %d views)", v.Title, v.Source, v.Views))
		}
		out = append(out, rep)
	}
	return out
}

// Working counts source families that returned items.
func (r GameReport) Working() int {
	n := 0
	for _, c := range r.Families {
		if c > 0 {
			n++
		}
	}
	return n
}

// Markdown renders reports for docs and the CI job summary.
func Markdown(reps []GameReport) string {
	var b strings.Builder
	b.WriteString("## Source coverage matrix\n\n" + CoverageMarkdown(reps) + "\n## Flagship results\n\n")
	b.WriteString("| Game | Source families working | Items | Stories | Non-Steam | With link | Duplicates merged | Build ms |\n|---|---|---|---|---|---|---|---|\n")
	for _, r := range reps {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %.0f%% | %.0f%% | %d | %d |\n", r.Game, r.Working(), r.Items, r.Stories, r.NonSteamPct, r.EvidencePct, r.Merged, r.GenMS)
	}
	for _, r := range reps {
		fmt.Fprintf(&b, "\n### %s\n\n**Families:** ", r.Game)
		var fams []string
		for f, n := range r.Families {
			fams = append(fams, fmt.Sprintf("%s %d", f, n))
		}
		sort.Strings(fams)
		b.WriteString(strings.Join(fams, " · "))
		if len(r.FamilyErrors) > 0 {
			var errs []string
			for f, e := range r.FamilyErrors {
				errs = append(errs, f+": "+e)
			}
			sort.Strings(errs)
			b.WriteString("\n\n**Not working:** " + strings.Join(errs, "; "))
		}
		var secs []string
		for s, n := range r.Sections {
			secs = append(secs, fmt.Sprintf("%s %d", s, n))
		}
		sort.Strings(secs)
		b.WriteString("\n\n**Sections:** " + strings.Join(secs, " · ") + "\n")
		list := func(h string, xs []string) {
			if len(xs) == 0 {
				fmt.Fprintf(&b, "\n**%s:** none\n", h)
				return
			}
			fmt.Fprintf(&b, "\n**%s:**\n", h)
			for _, x := range xs {
				fmt.Fprintf(&b, "- %s\n", x)
			}
		}
		list("Before You Play", r.BeforeYouPlay)
		list("What to Try Today", r.TryToday)
		if r.LatestPatch != "" {
			fmt.Fprintf(&b, "\n**Latest patch:** %s\n", r.LatestPatch)
		}
		list("Top videos", r.TopVideos)
		list("Trending on Reddit", r.Reddit)
		if len(r.Audit) == 0 {
			fmt.Fprintf(&b, "\n**Intelligence rules:** all pass (docs/INTEL-RULES.md)\n")
		} else {
			fmt.Fprintf(&b, "\n**Intelligence rules broken (%d):**\n", len(r.Audit))
			for _, v := range r.Audit {
				fmt.Fprintf(&b, "- ✗ %s\n", v)
			}
		}
		fmt.Fprintf(&b, "\n**Quality benchmark:** %.0f/100 (automated, BACKLOG P1-1)\n", r.Quality)
		for _, f := range r.QualityFindings {
			fmt.Fprintf(&b, "- · %s\n", f)
		}
		if len(r.Dropped) > 0 {
			fmt.Fprintf(&b, "\n**Not shown, and why:**\n")
			var rs []string
			for k := range r.Dropped {
				rs = append(rs, k)
			}
			sort.Slice(rs, func(i, j int) bool { return r.Dropped[rs[i]] > r.Dropped[rs[j]] })
			for _, k := range rs {
				fmt.Fprintf(&b, "- %s: %d (e.g. %s)\n", k, r.Dropped[k], strings.Join(r.Examples[k], " | "))
			}
		}
		fmt.Fprintf(&b, "\n<details><summary>Every feed</summary>\n\n")
		for _, f := range r.Feeds {
			fmt.Fprintf(&b, "- %s\n", f)
		}
		b.WriteString("\n</details>\n")
	}
	return b.String()
}

// coverage builds one row of the source coverage matrix. A family with no
// content reports its blocker (error) or "gap" (no source configured);
// missing coverage is never filled with unrelated content.
func coverage(r GameReport, all []sources.Item, b briefing.Briefing) map[string]string {
	n := map[string]int{}
	for _, it := range all {
		switch {
		case it.Kind == "video":
			n["Video"]++
		case it.Role == "community":
			n["Community"]++
		case it.Official || it.Role == "official" || it.Role == "dev":
			n["Official"]++
		}
		if intel.IsOptimizeTitle(it.Title) {
			n["Optimization"]++
		}
	}
	for _, s := range b.Stories {
		switch s.Section {
		case intel.Meta, intel.Guides:
			n["Builds & meta"]++
		case intel.Events:
			n["Events & rewards"]++
		}
	}
	n["Builds & meta"] += len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
	errOf := map[string]string{"Community": r.FamilyErrors["Reddit"], "Video": r.FamilyErrors["YouTube creators"],
		"Official": r.FamilyErrors["Official (non-Steam)"] + r.FamilyErrors["Steam News"]}
	out := map[string]string{}
	for _, f := range CoverageFamilies {
		switch {
		case n[f] > 0:
			out[f] = fmt.Sprintf("✅ %d", n[f])
		case errOf[f] != "":
			e := errOf[f]
			if len(e) > 60 {
				e = e[:60] + "…"
			}
			out[f] = "⚠️ " + e
		default:
			out[f] = "— gap"
		}
	}
	return out
}

// CoverageMarkdown renders the source coverage matrix.
func CoverageMarkdown(reps []GameReport) string {
	var b strings.Builder
	b.WriteString("| Game | " + strings.Join(CoverageFamilies, " | ") + " | Checked |\n|---|" + strings.Repeat("---|", len(CoverageFamilies)+1) + "\n")
	for _, r := range reps {
		row := []string{r.Game}
		for _, f := range CoverageFamilies {
			row = append(row, r.Coverage[f])
		}
		row = append(row, r.Checked.UTC().Format("2006-01-02 15:04"))
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	b.WriteString("\n✅ items or stories found in this live check · ⚠️ source failed (blocker shown) · — gap: no source for this family yet. Gaps are never filled with unrelated content.\n")
	return b.String()
}

func verifiedCommunities(cat *catalog.Catalog, key string) []briefing.Link {
	var out []briefing.Link
	for _, c := range cat.CommunitiesFor(key) {
		out = append(out, briefing.Link{Group: "Discord", Label: briefing.CommunityLabel(c.Name, c.Members, c.Official), URL: c.URL})
	}
	return out
}

// OlderGames are validated for useful evergreen content; a single working
// source family is expected (quiet by nature, documented in the coverage matrix).
var OlderGames = map[string]bool{"steam-489830": true, "steam-292030": true, "steam-105600": true, "steam-413150": true}

// BuildFor builds the briefing exactly as the app does for a player who
// last played 7 days ago (the validation profile), from fetched items.
func BuildFor(cat *catalog.Catalog, g *catalog.Game, id, name string, all []sources.Item, now time.Time) briefing.Briefing {
	return BuildForState(cat, g, id, name, all, now, nil)
}

// BuildForState builds as BuildFor does, with a player's own game state
// (what they've seen, when they last played) when gs isn't nil, so a
// replay matches that player's screen (quality gate -state, 2026-12-15).
func BuildForState(cat *catalog.Catalog, g *catalog.Game, id, name string, all []sources.Item, now time.Time, gs *store.GameState) briefing.Briefing {
	if gs == nil {
		gs = &store.GameState{Name: name, Launches: 2, LastEnd: now.AddDate(0, 0, -7), Shown: map[string]int64{}}
	}
	terms, others := sources.GameTermsForKey(cat, g, id)
	// Exactly the app's relevance step, with the player's own title choice
	// (QA v0.93.9 B122: replays ignored "Black Ops 7 only", so a card shown
	// here was missing on the player's screen).
	all = sources.Relevant(cat, id, "", gs.Intel.Pins, all)
	return briefing.Build(briefing.Input{GameKey: id, GameName: name, Items: all, Game: gs, Settings: store.DefaultSettings(),
		Now: now, CachedAt: now, SteamAppID: g.SteamAppID, Discover: intel.Recommend(cat, id, nil, 3),
		GameTerms: terms, OtherGames: others, Subreddits: g.Subreddits, Communities: verifiedCommunities(cat, id), MetaStats: liveMetaStats(id, now), EntityIcons: liveEntityIcons(id), Intel: cat.ProfileForKey(id), Status: g.Status, IntelPrefs: gs.Intel})
}

// Live fetches one game's approved sources and builds its real briefing
// (used by cmd/afked-capture for genuine marketing screenshots).
func Live(ctx context.Context, cat *catalog.Catalog, id string, now time.Time) (briefing.Briefing, []sources.Item, error) {
	g := cat.LookupKey(id)
	if g == nil {
		return briefing.Briefing{}, nil, fmt.Errorf("unknown game %q", id)
	}
	name := g.Name
	if ed := g.EditionOf(id); ed != nil {
		name = ed.Name
	}
	feeds := sources.NewFeedFetcher(sources.CatalogFeeds(cat))
	var mu sync.Mutex
	var all []sources.Item
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for _, fd := range feeds.FeedsFor(id) {
		wg.Add(1)
		go func(fd sources.Feed) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			items, err := feeds.FetchFeed(c, id, fd)
			cancel()
			if err == nil {
				mu.Lock()
				all = append(all, items...)
				mu.Unlock()
			}
		}(fd)
	}
	wg.Wait()
	if g.SteamAppID != 0 {
		c, cancel := context.WithTimeout(ctx, 20*time.Second)
		sn := sources.NewSteamNews()
		sn.NewsApp = cat.NewsAppFor
		if items, err := sn.Fetch(c, id, g.SteamAppID); err == nil {
			all = append(all, items...)
		}
		cancel()
	}
	return BuildFor(cat, g, id, name, all, now), all, nil
}

// liveMetaStats fetches permitted statistics live (CI validation/capture:
// the app itself serves them from its cache).
func liveMetaStats(id string, now time.Time) *briefing.MetaStats {
	if id != "steam-570" {
		return nil
	}
	o := &sources.OpenDota{Path: filepath.Join(os.TempDir(), "afked-validate-opendota.json"), Now: func() time.Time { return now }}
	_ = os.Remove(o.Path)
	o.Snapshot() // starts the fetch
	for i := 0; i < 40; i++ {
		time.Sleep(500 * time.Millisecond)
		if s := o.Snapshot(); s != nil {
			ms := &briefing.MetaStats{Source: "OpenDota", URL: sources.OpenDotaURL, Bracket: s.Bracket, Window: "recent public matches", Fetched: s.Fetched}
			for k, h := range s.Heroes {
				if k == 10 {
					break
				}
				role := ""
				if len(h.Roles) > 0 {
					role = h.Roles[0]
				}
				ms.Picks = append(ms.Picks, briefing.StatPick{Name: h.Name, Role: role, WinRate: h.WinRate, Matches: h.Matches, PickRate: h.PickRate})
			}
			return ms
		}
	}
	return nil
}

// liveEntityIcons loads official entity icons live (CI capture).
func liveEntityIcons(id string) map[string]string {
	if id != "riot-lol" {
		return nil
	}
	d := &sources.DataDragon{Dir: os.TempDir()}
	for i := 0; i < 40; i++ {
		if m := d.ChampionIcons(); len(m) > 0 {
			return m
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil
}

// upstreamErr: an error that says the source's server or the network was
// unavailable (not that AFKed failed to read what it returned).
// retryWait: the pause before the one retry of a failed Steam request.
var retryWait = 3 * time.Second

var upstreamErr = regexp.MustCompile(`(?i)HTTP 5\d\d|HTTP 429|cooling down|circuit breaker|context deadline exceeded|timeout|connection reset|no such host|i/o timeout|web page, not its feed`)

// Outage reports whether the shortfall below need is fully explained by
// upstream outages: at least one family delivered, the briefing has useful
// items, and every family that delivered nothing failed with a server or
// network error. Code bugs (a parse that silently returns nothing) still
// fail, because they don't produce such errors.
func (r GameReport) Outage(need int) (bool, string) {
	if r.Working() >= need && r.Useful > 0 {
		return false, ""
	}
	// Every family failed with a server or network error (QA v0.95.1-RC3:
	// Steam News timed out for Skyrim and Terraria, whose only family it
	// is): an outage, named, not a fault in AFKed.
	// Most of the game's feeds down upstream, none failing any other way:
	// what answered can't stand for the game (RC3 CI, Minecraft).
	if r.Useful == 0 && r.FeedsOtherErr == 0 && r.FeedsTotal > 0 && 2*r.FeedsUpstream >= r.FeedsTotal {
		return true, fmt.Sprintf("upstream outage, nothing to check: %d of %d feeds down", r.FeedsUpstream, r.FeedsTotal)
	}
	if r.Working() == 0 || r.Useful == 0 {
		if len(r.FamilyErrors) == 0 {
			return false, ""
		}
		var why []string
		for f, n := range r.Families { // a family that silently gave nothing is a fault
			// ...except the general press, read for every game and kept
			// only where it names this one: none this month is normal
			// (RC3 CI: Minecraft, whose own feed and creators were down).
			if f == "Gaming press" {
				continue
			}
			if _, failed := r.FamilyErrors[f]; n == 0 && !failed {
				return false, ""
			}
		}
		for f, e := range r.FamilyErrors {
			if !upstreamErr.MatchString(e) {
				return false, ""
			}
			why = append(why, f)
		}
		sort.Strings(why)
		return true, "upstream outage, nothing to check: " + strings.Join(why, ", ")
	}
	var why []string
	for f, e := range r.FamilyErrors {
		if r.Families[f] > 0 {
			continue
		}
		if !upstreamErr.MatchString(e) {
			return false, ""
		}
		why = append(why, f)
	}
	if len(why) == 0 {
		return false, ""
	}
	sort.Strings(why)
	return true, "upstream outage: " + strings.Join(why, ", ")
}
