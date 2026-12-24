//go:build windows

package main

import "os"

func crashNow() {
	os.Exit(99)
}
