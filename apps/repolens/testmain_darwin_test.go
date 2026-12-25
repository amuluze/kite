//go:build darwin

package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

// TestMain mirrors internal/macos/main_thread_smoke_test.go: in the opt-in child
// process mode we lock the main goroutine onto the initial OS main thread and
// run the native NSWindow smoke check directly without entering NSApp runloop.
// Normal test runs take the unchanged m.Run() path.
func TestMain(m *testing.M) {
	if os.Getenv(nativeSmokeEnv) == "1" {
		runtime.LockOSThread()
		if err := runNativeSmokeChild(); err != nil {
			fmt.Fprintln(os.Stderr, "REPOLENS_NATIVE_SMOKE_FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("REPOLENS_NATIVE_SMOKE_OK")
		os.Exit(0)
	}
	os.Exit(m.Run())
}
