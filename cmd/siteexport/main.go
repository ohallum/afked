// Command siteexport writes site/public from the marketing site's canvas
// source. -check fails when the committed pages are stale.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"afked/internal/siteexport"
)

func main() {
	check := flag.Bool("check", false, "fail if site/public is out of date")
	flag.Parse()
	files, assets, err := siteexport.Load("site/marketing")
	if err != nil {
		fail(err)
	}
	out, err := siteexport.ExportSite(files, assets)
	if err != nil {
		fail(err)
	}
	stale := false
	for p, b := range out {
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
		extra := map[string]string{
			"CNAME":       "afked.ai\n",
			"robots.txt":  "User-agent: *\nAllow: /\nSitemap: https://afked.ai/sitemap.xml\n",
			"sitemap.xml": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n<url><loc>https://afked.ai/</loc></url>\n<url><loc>https://afked.ai/download/</loc></url>\n<url><loc>https://afked.ai/privacy/</loc></url>\n<url><loc>https://afked.ai/terms/</loc></url>\n<url><loc>https://afked.ai/contact/</loc></url>\n</urlset>\n",
		}
		for n, c := range extra {
			if err := os.WriteFile(filepath.Join("site/public", n), []byte(c), 0o644); err != nil {
				fail(err)
			}
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
