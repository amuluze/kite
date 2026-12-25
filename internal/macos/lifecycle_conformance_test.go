//go:build darwin && !ios

package macos

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

func TestLifecycleConformance(t *testing.T) {
	runMainThreadUnitChild(t, "lifecycle-conformance")
}

func sceneHasText(sc ui.Scene, want string) bool {
	for _, op := range sc.Ops {
		if strings.Contains(op.Text, want) {
			return true
		}
	}
	return false
}

// checkLifecycleConformance runs on the main OS thread via TestMain.
func checkLifecycleConformance(a *App) error {
	if !isMainThread() {
		return fmt.Errorf("lifecycle conformance check is not on the main thread")
	}
	var dateSinceFn func(cls id, s objc.SEL, interval float64) id
	purego.RegisterFunc(&dateSinceFn, msgSendAddr)
	mainLoop := send(class("NSRunLoop"), "mainRunLoop")
	pump := func(seconds float64) {
		deadline := dateSinceFn(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), seconds)
		send(mainLoop, "runUntilDate:", uintptr(deadline))
	}

	s := ui.NewSignal("initial")
	var viewRuns, paintCount, wakeCount int
	view := func() {
		viewRuns++
		ui.Column().Pad(12).Children(func() {
			ui.Text(s)
		})
	}
	eng := ui.NewEngine(view, 360, 240)
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	eng.SetInvalidator(nil) // bound to the real window below

	w, err := a.NewWindow(WindowOptions{
		Title:  "Kite Lifecycle Conformance",
		Width:  360,
		Height: 240,
	}, Callbacks{})
	if err != nil {
		return fmt.Errorf("NewWindow: %w", err)
	}
	defer func() {
		if !w.Closed() {
			w.Close()
			pump(0.05)
		}
		eng.Close()
	}()

	// Wire the callbacks to the real engine and count invocations through the
	// viewState so every native callback path is observed.
	st := lookupView(w.view)
	st.callbacks.OnPaint = func(ctx uintptr, width, height, scale float64) {
		scene := eng.Scene(width, height, scale)
		PaintScene(ctx, width, height, scene)
		paintCount++
	}
	st.callbacks.OnWake = func() {
		eng.DrainPosted()
		wakeCount++
	}
	eng.SetInvalidator(w.Invalidate)

	// Initial presentation and first real drawRect.
	w.Show()
	pump(0.1)
	if paintCount == 0 {
		send(w.view, "setNeedsDisplay:", 1)
		send(w.view, "display")
		pump(0.05)
	}
	if paintCount < 1 {
		return fmt.Errorf("initial drawRect did not run OnPaint (paintCount=%d, isVisible=%v)",
			paintCount, sendBool(w.ns, "isVisible"))
	}
	initialPaints := paintCount

	// 1. Idle window: zero paints, zero wakes, cached scene and single view run.
	p0, wk0, vr0 := paintCount, wakeCount, viewRuns
	pump(0.25)
	if got := paintCount - p0; got != 0 {
		return fmt.Errorf("idle 0.25s produced %d paints, want 0", got)
	}
	if got := wakeCount - wk0; got != 0 {
		return fmt.Errorf("idle 0.25s produced %d wakes, want 0", got)
	}
	for range 3 {
		eng.Scene(360, 240, 1)
	}
	if viewRuns != vr0 {
		return fmt.Errorf("cached Scene rebuilt view closure %d extra times, want 0", viewRuns-vr0)
	}
	if paintCount != p0 || wakeCount != wk0 {
		return fmt.Errorf("cached Scene calls caused paint/wake delta (%d, %d)", paintCount-p0, wakeCount-wk0)
	}

	// 2. Cross-thread Invalidate flood coalesces into very few main-thread wakes.
	s.Set("before-flood")
	pump(0.1)
	floodPaint0, floodWake0 := paintCount, wakeCount
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				w.Invalidate()
			}
		}()
	}
	wg.Wait()
	pump(0.4)
	s.Set("flood-latest")
	pump(0.2)
	floodWakes := wakeCount - floodWake0
	floodPaints := paintCount - floodPaint0
	if floodWakes > 20 || floodWakes < 1 {
		return fmt.Errorf("400 cross-thread Invalidates produced %d OnWake calls, want 1..20", floodWakes)
	}
	if floodPaints >= 50 {
		return fmt.Errorf("flood produced %d paints, want < 50", floodPaints)
	}
	if !sceneHasText(eng.LastScene(), "flood-latest") {
		return fmt.Errorf("last scene after flood does not contain %q", "flood-latest")
	}

	// Second wave after idle must still wake and draw (pending flag resets).
	s.Set("second-wave")
	w.Invalidate()
	pump(0.2)
	if !sceneHasText(eng.LastScene(), "second-wave") {
		return fmt.Errorf("second wave update was not painted (scene missing %q)", "second-wave")
	}

	// 3. Hidden window: wake runs posted work, no paint, Show paints deferred frame.
	w.Hide()
	pump(0.1)
	if sendBool(w.ns, "isVisible") {
		return fmt.Errorf("window still visible after Hide")
	}
	hp0, hwk0 := paintCount, wakeCount
	donePost := make(chan struct{})
	go func() {
		defer close(donePost)
		eng.Post(func() {
			s.Set("from-hidden")
		})
	}()
	<-donePost
	pump(0.25)
	if s.Peek() != "from-hidden" {
		return fmt.Errorf("posted update did not execute while hidden (signal=%q)", s.Peek())
	}
	if wakeCount <= hwk0 {
		return fmt.Errorf("hidden window received no wake (wakeCount=%d, baseline=%d)", wakeCount, hwk0)
	}
	if paintCount != hp0 {
		return fmt.Errorf("hidden window painted %d frames, want 0", paintCount-hp0)
	}
	w.Show()
	pump(0.25)
	if paintCount <= hp0 {
		return fmt.Errorf("Show after hidden wake did not repaint (paintCount=%d, baseline=%d)", paintCount, hp0)
	}
	if !sceneHasText(eng.LastScene(), "from-hidden") {
		return fmt.Errorf("scene after Show does not contain %q", "from-hidden")
	}

	// 4. Close requested from a background goroutine via main-thread selector,
	// plus idempotent repeat Close and post-close Invalidate no-ops.
	// NSWindow.close is main-thread-only at the AppKit level, so a background
	// caller marshals it with performSelectorOnMainThread.
	w2, err := a.NewWindow(WindowOptions{Title: "Kite Close Child", Width: 200, Height: 120}, Callbacks{})
	if err != nil {
		return fmt.Errorf("second NewWindow: %w", err)
	}
	go func() {
		send(w2.ns, "performSelectorOnMainThread:withObject:waitUntilDone:",
			uintptr(sel("close")), 0, 0)
	}()
	pump(0.15)
	if !w2.Closed() {
		return fmt.Errorf("background-requested main-thread close did not mark window closed")
	}
	w2.Close()
	w2.Close()
	w2.Invalidate()
	doneInv := make(chan struct{})
	go func() {
		w2.Invalidate()
		close(doneInv)
	}()
	<-doneInv
	pump(0.05)
	if initialPaints < 1 {
		return fmt.Errorf("unreachable initialPaints guard")
	}
	return nil
}
