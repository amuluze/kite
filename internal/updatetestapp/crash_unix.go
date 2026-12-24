//go:build !windows

package main

import (
	"syscall"
)

func crashNow() {
	_ = syscall.Kill(syscall.Getpid(), syscall.SIGKILL)
}
