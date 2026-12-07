// Command siteexport writes site/public/index.html from the marketing
// site's canvas source. -check fails when the committed page is stale.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"afked/internal/siteexport"
)

func main() {
	check := flag.Bool("check", false, "fail if site/public/index.html is out of date")
	flag.Parse()
	src, err := os.ReadFile("site/marketing/project/Main.dc.html")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, err := siteexport.Export(src)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	const dst = "site/public/index.html"
	if *check {
		cur, _ := os.ReadFile(dst)
		if !bytes.Equal(cur, out) {
			fmt.Fprintln(os.Stderr, "site/public/index.html is stale: run go run ./cmd/siteexport")
			os.Exit(1)
		}
		return
	}
	if err := os.WriteFile(dst, out, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile("site/public/CNAME", []byte("afked.ai\n"), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
