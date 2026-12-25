//go:build darwin && !ios

package kite

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

func TestRootNewAppOffMainThreadReturnsErrorHandle(t *testing.T) {
	pthreadMainNP, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		t.Fatalf("resolve pthread_main_np: %v", err)
	}
	// Park a locked goroutine on the initial OS thread so the test worker is
	// guaranteed to run on a different OS thread while locked.
	var releases []chan struct{}
	defer func() {
		for _, r := range releases {
			close(r)
		}
	}()
	parkedMain := false
	for range 50 {
		release := make(chan struct{})
		onMainCh := make(chan bool, 1)
		go func() {
			runtime.LockOSThread()
			r, _, _ := purego.SyscallN(pthreadMainNP)
			onMainCh <- int32(r) != 0
			<-release
			runtime.UnlockOSThread()
		}()
		if <-onMainCh {
			releases = append(releases, release)
			parkedMain = true
			break
		}
		releases = append(releases, release)
	}
	if !parkedMain {
		t.Fatal("could not park initial OS thread")
	}

	type outcome struct {
		winErr error
		runErr error
		a      *App
	}
	ch := make(chan outcome, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		a := NewApp()
		_, winErr := a.NewWindow(Config{}, func() {})
		runErr := a.Run()
		a.Quit()
		ch <- outcome{a: a, winErr: winErr, runErr: runErr}
	}()

	select {
	case got := <-ch:
		if got.a == nil {
			t.Fatal("NewApp returned nil handle")
		}
		if got.a.initErr == nil {
			t.Fatal("off-main NewApp did not record initErr")
		}
		if got.winErr == nil || !strings.Contains(got.winErr.Error(), "main thread") {
			t.Fatalf("NewWindow error = %v, want main thread error", got.winErr)
		}
		if got.runErr == nil || !strings.Contains(got.runErr.Error(), "main thread") {
			t.Fatalf("Run error = %v, want main thread error", got.runErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("off-main NewApp timed out")
	}
}
