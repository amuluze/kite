//go:build windows

package update

import (
	"os"
	"syscall"
)

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	defer p.Release()
	err = p.Signal(syscall.Signal(0))
	return err == nil
}

func setsidSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{}
}
