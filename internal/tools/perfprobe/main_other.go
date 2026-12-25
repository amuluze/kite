//go:build !darwin || ios

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "perfprobe measures native AppKit lifecycle metrics on macOS only")
	os.Exit(1)
}
