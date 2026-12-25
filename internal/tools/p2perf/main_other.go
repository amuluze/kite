//go:build !darwin || ios

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "p2perf measures native AppKit lifecycle metrics on macOS only")
	os.Exit(1)
}
