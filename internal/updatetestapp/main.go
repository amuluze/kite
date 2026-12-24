// Command updatetestapp is a test-only fixture binary used by update package
// end-to-end helper tests to exercise real process launch, PID exit waiting,
// startup marker handshake and crash rollback inside built .app bundles.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/amuluze/kite/update" // exercise real updater init() launch marker hook
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	appDir := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	modeRaw, _ := os.ReadFile(filepath.Join(appDir, "Contents", "mode.txt"))
	mode := strings.TrimSpace(string(modeRaw))
	verRaw, _ := os.ReadFile(filepath.Join(appDir, "Contents", "version.txt"))
	ver := strings.TrimSpace(string(verRaw))

	if logPath := os.Getenv("KITE_TEST_LAUNCH_LOG"); logPath != "" {
		f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(f, "launch:%s:%s\n", mode, ver)
			f.Close()
		}
	}
	switch mode {
	case "exit1":
		os.Exit(1)
	case "crash":
		time.Sleep(30 * time.Millisecond)
		crashNow()
	case "hang":
		time.Sleep(30 * time.Second)
		os.Exit(0)
	default:
		pidFile := filepath.Join(appDir, "Contents", "running.pid")
		_ = os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0o644)
		// Simulate a long-running GUI event loop; exit cleanly on SIGTERM default.
		time.Sleep(120 * time.Second)
	}
}
