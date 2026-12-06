//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "AFKed's desktop app runs on Windows. Use `go run ./cmd/afked-preview` to render the overlay design on this OS.")
	os.Exit(1)
}
