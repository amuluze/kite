//go:build darwin && !ios

package macos

import (
	"fmt"
	"testing"
)

func TestWindowShouldCloseCallbackAndReentrancy(t *testing.T) {
	runMainThreadUnitChild(t, "window-close")
}

func checkWindowShouldClose(a *App) error {
	if !sendBool(a.delegate, "respondsToSelector:", uintptr(sel("windowShouldClose:"))) {
		return fmt.Errorf("KiteAppDelegate does not implement windowShouldClose:")
	}
	if !sendBool(a.delegate, "windowShouldClose:", 0) {
		return fmt.Errorf("windowShouldClose for unknown window should default to true")
	}

	w := &Window{}
	if !w.shouldClose() {
		return fmt.Errorf("window without OnShouldClose should allow closing")
	}
	w.state = &viewState{callbacks: Callbacks{OnShouldClose: func() bool { return false }}}
	if w.shouldClose() {
		return fmt.Errorf("OnShouldClose false should veto close")
	}
	if w.closing.Load() {
		return fmt.Errorf("closing guard not reset after veto")
	}

	reentrantAllowed := true
	outerRan := false
	w.state.callbacks.OnShouldClose = func() bool {
		outerRan = true
		reentrantAllowed = w.shouldClose()
		return true
	}
	if !w.shouldClose() || !outerRan {
		return fmt.Errorf("outer close should be allowed")
	}
	if reentrantAllowed {
		return fmt.Errorf("reentrant shouldClose while confirming must return false")
	}

	w.closed.Store(true)
	if w.shouldClose() {
		return fmt.Errorf("already closed window should report false")
	}
	return nil
}

func TestMinDimensionsAndClampHelpers(t *testing.T) {
	for _, tc := range []struct {
		w, h         int
		minW, minH   int
		wantW, wantH int
	}{
		{300, 200, 120, 80, 300, 200},
		{50, 40, 120, 80, 120, 80},
		{50, 200, 120, 80, 120, 200},
		{50, 40, 0, 0, 50, 40},
	} {
		gotW, gotH := clampMinDimensions(tc.w, tc.h, tc.minW, tc.minH)
		if gotW != tc.wantW || gotH != tc.wantH {
			t.Fatalf("clampMinDimensions(%d, %d, %d, %d) = (%d, %d), want (%d, %d)",
				tc.w, tc.h, tc.minW, tc.minH, gotW, gotH, tc.wantW, tc.wantH)
		}
	}
	mw, mh := minDimensions(-5, -10)
	if mw != 0 || mh != 0 {
		t.Fatalf("negative min dimensions not normalized: %d x %d", mw, mh)
	}
}
