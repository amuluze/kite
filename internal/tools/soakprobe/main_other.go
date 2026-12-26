//go:build !darwin || ios

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "soakprobe requires darwin")
	os.Exit(1)
}
