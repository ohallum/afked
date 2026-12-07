// Command afked-probe checks candidate public feeds (RSS/Atom, YouTube
// channel feeds) for complete builds/loadouts: which permitted feeds
// actually publish usable meta. CI only; prints a markdown report.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"afked/internal/sources"
)

func main() {
	list := flag.String("feeds", "", "comma-separated name|url|kind")
	flag.Parse()
	f := sources.NewFeedFetcher(func(string) []sources.Feed { return nil })
	fmt.Println("| feed | items | with loadout | example |\n|---|---|---|---|")
	for _, row := range strings.Split(*list, ",") {
		p := strings.SplitN(row, "|", 3)
		if len(p) < 2 {
			continue
		}
		fd := sources.Feed{ID: "probe", Name: p[0], URL: p[1], Kind: "press", Role: "site", Max: 50}
		if len(p) == 3 {
			fd.Kind = p[2]
		}
		if strings.HasPrefix(p[1], "@") {
			fd.Handle, fd.URL, fd.Kind = strings.TrimPrefix(p[1], "@"), "", "video"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		items, err := f.FetchFeed(ctx, "probe", fd)
		cancel()
		if err != nil {
			fmt.Printf("| %s | error: %v | | |\n", p[0], err)
			continue
		}
		n, ex := 0, ""
		talents := 0
		talentEx := ""
		for _, it := range items {
			if len(it.Loadout) >= 3 {
				n++
				if ex == "" {
					var s []string
					for _, sl := range it.Loadout {
						s = append(s, sl.Name+": "+sl.Value)
					}
					ex = it.Title + " — " + strings.Join(s, "; ")
				}
			}
		}
		for _, it := range items {
			if len(it.Talents) > 0 {
				talents++
				if talentEx == "" {
					talentEx = it.Title + " — " + it.Talents[0].Label + ": " + sources.Truncate(it.Talents[0].Code, 30)
				}
			}
		}
		fmt.Printf("| %s | %d | %d | %s | talents in %d: %s |\n", p[0], len(items), n, strings.ReplaceAll(ex, "|", "/"), talents, talentEx)
		for _, it := range items {
			if strings.Contains(strings.ToLower(it.Title), "loadout") || strings.Contains(strings.ToLower(it.Title), "build") {
				body := sources.Truncate(strings.ReplaceAll(it.Summary+" || "+strings.Join(it.Highlights, " / "), "|", "/"), 500)
				var ch []string
				for _, c := range it.Chapters {
					ch = append(ch, fmt.Sprintf("%d:%02d %s [%s]", c.At/60, c.At%60, c.Title, sources.ChapterWeapon(c.Title, true)))
				}
				fmt.Printf("|  ↳ %s | %s | chapters %d | %s ‖ %s |\n", sources.Truncate(strings.ReplaceAll(it.Title, "|", "/"), 90), it.Published.Format("2006-01-02"), len(it.Chapters), body, strings.ReplaceAll(strings.Join(ch, "; "), "|", "/"))
			}
		}
	}
	os.Exit(0)
}
