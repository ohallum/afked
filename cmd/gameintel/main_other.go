//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "GameIntel's desktop app runs on Windows. Use `go run ./cmd/gi-preview` to render the overlay design on this OS.")
	os.Exit(1)
}
