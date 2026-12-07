// Command siteexport writes site/public (canvas pages, game pages, games
// hub, 404, sitemap, robots, manifest) from the repo's own data.
// -check fails when the committed site is stale.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"afked/internal/siteexport"
)

func main() {
	check := flag.Bool("check", false, "fail if site/public is out of date")
	flag.Parse()
	out, err := siteexport.Build(".")
	if err != nil {
		fail(err)
	}
	paths := make([]string, 0, len(out))
	for p := range out {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	stale := false
	for _, p := range paths {
		b := out[p]
		dst := filepath.Join("site/public", p)
		if *check {
			cur, _ := os.ReadFile(dst)
			if !bytes.Equal(bytes.ReplaceAll(cur, []byte("\r\n"), []byte("\n")), b) {
				fmt.Fprintln(os.Stderr, "stale:", dst)
				stale = true
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			fail(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			fail(err)
		}
	}
	if stale {
		fail(fmt.Errorf("site/public is stale: run go run ./cmd/siteexport"))
	}
	if !*check {
		fmt.Printf("wrote %d files\n", len(out))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
