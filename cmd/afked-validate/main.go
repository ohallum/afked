// Command afked-validate runs the live flagship validation (directive §37)
// and prints a Markdown report: go run ./cmd/afked-validate > report.md
package main

import (
	"context"
	"encoding/json"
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
	comm := flag.String("communities", "", "write the verified top Discord servers per game to this JSON file and exit")
	health := flag.Bool("health", false, "check every source AFKed uses (catalog feeds + Steam News) and print a Markdown report; exit 1 if over 10% are broken")
	flag.Parse()
	cat, err := catalog.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *health {
		now := time.Now()
		hs := validate.Health(context.Background(), cat, now)
		fmt.Print(validate.HealthMarkdown(hs, now))
		if br := validate.Broken(hs, now); br > 0.10 {
			fmt.Fprintf(os.Stderr, "%.0f%% of sources are broken (limit 10%%)\n", br*100)
			os.Exit(1)
		}
		return
	}
	if *comm != "" {
		top, log := validate.TopCommunities(context.Background(), cat, time.Now().UTC())
		for _, l := range log {
			fmt.Println(l)
		}
		b, _ := json.MarshalIndent(top, "", "  ")
		if err := os.WriteFile(*comm, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	reps := validate.Run(context.Background(), cat, strings.Split(*games, ","), time.Now())
	fmt.Printf("# AFKed flagship validation — %s\n\n", time.Now().UTC().Format("2006-01-02 15:04 UTC"))
	fmt.Print(validate.Markdown(reps))
	fmt.Print("\n" + validate.CommunitiesMarkdown(validate.VerifyCommunities(context.Background(), cat)))
}
