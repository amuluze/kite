//go:build darwin && !ios

package kite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

func TestRootNewAppOffMainThreadReturnsErrorHandle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), rootMainSmokeEnv+"=off-main-newapp")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("off-main NewApp check timed out: %v\n%s", ctx.Err(), out)
	}
	if err != nil {
		t.Fatalf("off-main NewApp check failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "KITE_ROOT_OFFMAIN_OK") {
		t.Fatalf("off-main NewApp check missing OK marker:\n%s", out)
	}
}

// runRootOffMainNewAppCheck runs in TestMain on the child process's main
// goroutine after TestMain has locked it to the initial OS thread. Blocking on
// ch keeps that thread unavailable to the Go scheduler, so the worker goroutine
// is deterministically scheduled on a non-initial OS thread without a
// probabilistic parking loop. The worker verifies its own OS thread identity.
func runRootOffMainNewAppCheck() error {
	pthreadMainNP, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		return fmt.Errorf("resolve pthread_main_np: %w", err)
	}
	r, _, _ := purego.SyscallN(pthreadMainNP)
	if int32(r) == 0 {
		return fmt.Errorf("checker itself is not running on the initial OS thread")
	}

	type outcome struct {
		a         *App
		winErr    error
		runErr    error
		initialOK bool
	}
	ch := make(chan outcome, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		r, _, _ := purego.SyscallN(pthreadMainNP)
		onMain := int32(r) != 0
		a := NewApp()
		_, winErr := a.NewWindow(Config{}, func() {})
		runErr := a.Run()
		a.Quit()
		ch <- outcome{a: a, winErr: winErr, runErr: runErr, initialOK: onMain}
	}()

	select {
	case got := <-ch:
		if got.initialOK {
			return fmt.Errorf("worker goroutine unexpectedly ran on the initial OS thread")
		}
		if got.a == nil {
			return fmt.Errorf("NewApp returned nil handle")
		}
		if got.a.initErr == nil {
			return fmt.Errorf("off-main NewApp did not record initErr")
		}
		if got.winErr == nil || !strings.Contains(got.winErr.Error(), "main thread") {
			return fmt.Errorf("NewWindow error = %v, want main thread error", got.winErr)
		}
		if got.runErr == nil || !strings.Contains(got.runErr.Error(), "main thread") {
			return fmt.Errorf("Run error = %v, want main thread error", got.runErr)
		}
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("off-main NewApp timed out")
	}
}
