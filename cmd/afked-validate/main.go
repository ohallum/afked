// Command afked-validate runs the live flagship validation (directive §37)
// and prints a Markdown report: go run ./cmd/afked-validate > report.md
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"afked/internal/catalog"
	"afked/internal/validate"
)

func main() {
	games := flag.String("games", strings.Join(validate.Flagship, ","), "catalog game IDs")
	flag.Parse()
	cat, err := catalog.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	reps := validate.Run(context.Background(), cat, strings.Split(*games, ","), time.Now())
	fmt.Printf("# AFKed flagship validation — %s\n\n", time.Now().UTC().Format("2006-01-02 15:04 UTC"))
	fmt.Print(validate.Markdown(reps))
	fmt.Print("\n" + validate.CommunitiesMarkdown(validate.VerifyCommunities(context.Background(), cat)))
}
