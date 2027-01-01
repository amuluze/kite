//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

var pumpDateSinceFn func(cls id, s objc.SEL, interval float64) id

var pumpDateOnce sync.Once

func pumpMainRunLoopSlice(seconds float64) {
	pumpDateOnce.Do(func() { load(); purego.RegisterFunc(&pumpDateSinceFn, msgSendAddr) })
	mainLoop := send(class("NSRunLoop"), "mainRunLoop")
	d := pumpDateSinceFn(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), seconds)
	send(mainLoop, "runUntilDate:", uintptr(d))
}

func pumpMainRunLoop(seconds float64, each func()) {
	deadline := time.Now().Add(time.Duration(seconds * float64(time.Second)))
	for time.Now().Before(deadline) {
		pumpMainRunLoopSlice(0.004)
		if each != nil {
			each()
		}
	}
}

// pumpMainRunLoopUntil pumps the main run loop in slices, calling each after
// every slice, until pred holds or timeout passes; it reports whether pred
// held. Prefer it over a fixed pump whenever the awaited state depends on the
// window server or on wall-clock time: orderOut/orderFront round trips take
// hundreds of milliseconds on a loaded CI runner.
func pumpMainRunLoopUntil(timeout time.Duration, each func(), pred func() bool) bool {
	deadline := time.Now().Add(timeout)
	for {
		if pred() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		pumpMainRunLoopSlice(0.004)
		if each != nil {
			each()
		}
	}
}

func runDisplayLinkUnitChildOutput(t *testing.T, selector string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), mainThreadUnitEnv+"="+selector)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("main-thread unit check %q timed out: %v\n%s", selector, ctx.Err(), out)
	}
	return string(out), err
}

func TestCVDisplayLinkBoxCoalescingAndClose(t *testing.T) {
	b := newCVDisplayLinkBox(nil)
	var posts atomic.Int32
	b.postFn = func() bool { posts.Add(1); return true }
	defer b.close()

	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			for range 25 {
				runCVDisplayLinkCallback(b.token)
			}
		})
	}
	wg.Wait()
	if got := posts.Load(); got != 1 {
		t.Fatalf("concurrent burst must coalesce into 1 post, got %d", got)
	}
	runCVDisplayLinkCallback(b.token)
	if got := posts.Load(); got != 1 {
		t.Fatalf("pending must stay coalesced until drained, got %d", got)
	}
	b.pending.Store(false)
	runCVDisplayLinkCallback(b.token)
	if got := posts.Load(); got != 2 {
		t.Fatalf("after drain next vsync must post again, got %d", got)
	}

	b.close()
	b.close()
	var wg2 sync.WaitGroup
	for range 16 {
		wg2.Go(func() {
			for range 50 {
				runCVDisplayLinkCallback(b.token)
			}
		})
	}
	wg2.Wait()
	if got := posts.Load(); got != 2 {
		t.Fatalf("closed box posted %d times, want 2", got)
	}
	if b.ref != 0 || b.running {
		t.Fatalf("closed box must have ref=0 and running=false, got ref=%d running=%v", b.ref, b.running)
	}
	if got := runCVDisplayLinkCallback(b.token); got != 0 {
		t.Fatalf("callback return value must be kCVReturnSuccess (0), got %d", got)
	}
}

func TestCVDisplayLinkNativeCadence(t *testing.T) {
	out, err := runDisplayLinkUnitChildOutput(t, "display-link-native")
	if err != nil {
		t.Fatalf("display link native child failed: %v\n%s", err, out)
	}
	t.Logf("native CVDisplayLink cadence output:\n%s", out)
}

func TestCVDisplayLinkWindowLifecycle(t *testing.T) {
	out, err := runDisplayLinkUnitChildOutput(t, "window-display-clock")
	if err != nil {
		t.Fatalf("window display clock child failed: %v\n%s", err, out)
	}
	t.Logf("window display clock child output:\n%s", out)
}

// checkCVDisplayLinkNative runs on the child process's main OS thread.
func checkCVDisplayLinkNative() error {
	if err := loadCVDisplayLink(); err != nil {
		return err
	}
	before := cvBoxCount()
	var mu sync.Mutex
	var stamps []time.Time
	var b *cvDisplayLinkBox
	b = newCVDisplayLinkBox(func() bool {
		mu.Lock()
		stamps = append(stamps, time.Now())
		mu.Unlock()
		b.pending.Store(false)
		return true
	})
	defer b.close()

	pumpDrained := func(seconds float64) {
		pumpMainRunLoop(seconds, func() { b.pending.Store(false) })
	}

	b.start()
	if !b.running || b.ref == 0 {
		return fmt.Errorf("box failed to start: ref=%d running=%v initErr=%v", b.ref, b.running, b.initErr)
	}
	pumpDrained(0.35)
	rawRunning := b.rawTicks.Load()
	mu.Lock()
	var intervals []float64
	for i := 1; i < len(stamps); i++ {
		intervals = append(intervals, float64(stamps[i].Sub(stamps[i-1]).Nanoseconds())/1e6)
	}
	mu.Unlock()
	if rawRunning < 5 || len(intervals) < 3 {
		return fmt.Errorf("too few vsync callbacks in 350ms: raw=%d posts=%d", rawRunning, len(intervals))
	}
	sort.Float64s(intervals)
	medianMs := intervals[len(intervals)/2]
	periodSec := b.actualRefreshPeriod()
	fmt.Printf("CV_DISPLAY_LINK_MEASURE median_interval_ms=%.3f report_period_ms=%.4f report_hz=%.2f callbacks_350ms=%d\n",
		medianMs, periodSec*1000, 1/periodSec, rawRunning)

	b.stop()
	b.stop() // idempotent stop
	stoppedRaw := b.rawTicks.Load()
	pumpDrained(0.2)
	if got := b.rawTicks.Load(); got != stoppedRaw {
		return fmt.Errorf("callbacks continued after stop: before=%d after=%d", stoppedRaw, got)
	}

	b.start()
	if !b.running {
		return fmt.Errorf("restart failed")
	}
	pumpDrained(0.1)
	if b.rawTicks.Load() <= stoppedRaw {
		return fmt.Errorf("restart produced no callbacks")
	}
	b.close()
	closedRaw := b.rawTicks.Load()
	pumpDrained(0.1)
	if b.rawTicks.Load() != closedRaw || b.ref != 0 {
		return fmt.Errorf("box not cleanly closed: rawBefore=%d rawAfter=%d ref=%d", closedRaw, b.rawTicks.Load(), b.ref)
	}
	if after := cvBoxCount(); after != before {
		return fmt.Errorf("registry leaked boxes: before=%d after=%d", before, after)
	}
	return nil
}

func sceneColorOfRect(s ui.Scene, r ui.Rect) (ui.Color, bool) {
	for _, op := range s.Ops {
		if op.Kind == ui.OpRect && op.Rect == r {
			return op.Color, true
		}
	}
	return ui.Color{}, false
}

// checkWindowDisplayClockLifecycle runs on the child process's main OS thread.
func checkWindowDisplayClockLifecycle(a *App) error {
	if err := loadCVDisplayLink(); err != nil {
		return err
	}
	beforeReg := cvBoxCount()
	bg := ui.NewSignal(ui.RGB(255, 0, 0))
	var box, sc *ui.Node
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Pad(10).Gap(8).Children(func() {
			box = ui.Column().Width(100).Height(40).Background(bg).Transition(160*time.Millisecond, ui.TransitionBackground)
			sc = ui.Scroll().Width(200).Height(100).Children(func() { ui.Column().Height(2000) })
		})
	}, 420, 360)
	eng.SetTextMeasurer(TextMeasurer{})
	defer eng.Close()

	w, err := a.NewWindow(WindowOptions{Title: "Display Clock Lifecycle", Width: 420, Height: 360}, Callbacks{
		OnWake: func() { eng.DrainPosted() },
	})
	if err != nil {
		return err
	}
	eng.SetInvalidator(w.Invalidate)
	_ = eng.Scene(420, 360, 2)
	w.EnableDisplayClock(eng)
	w.show()
	pumpMainRunLoop(0.05, func() { eng.DrainPosted(); _ = eng.Scene(420, 360, 2) })
	if w.frameClock == nil || w.frameClock.displayID == 0 {
		return fmt.Errorf("expected window frame clock bound to a concrete screen displayID, got %v", w.frameClock != nil)
	}
	fmt.Printf("WINDOW_DISPLAY_CLOCK_SCREEN displayID=%d\n", w.frameClock.displayID)

	// 1) Smooth scroll on display clock: 220ms duration.
	sc.ScrollToSmooth(400)
	pumpMainRunLoop(0.03, func() { eng.DrainPosted(); _ = eng.Scene(420, 360, 2) })
	if !w.IsDisplayClockRunning() {
		return fmt.Errorf("display clock did not start for smooth scroll")
	}
	pumpMainRunLoop(0.45, func() { eng.DrainPosted(); _ = eng.Scene(420, 360, 2) })
	if sc.ScrollOffset() != 400 {
		return fmt.Errorf("smooth scroll did not settle to target on display clock: got %.2f, want 400", sc.ScrollOffset())
	}
	if w.IsDisplayClockRunning() {
		return fmt.Errorf("display clock still running after smooth scroll settled")
	}

	// 2) Transition + hide pauses clock, show resumes, settle stops clock.
	// Animations are wall-clock bound (Node.Transition clamps at 300ms), so the
	// hide/show round trips are never asked to outlive one: the animation that
	// Show must resume is armed while the window is already hidden.
	each := func() { eng.DrainPosted(); _ = eng.Scene(420, 360, 2) }
	bg.Set(ui.RGB(0, 0, 255))
	if !pumpMainRunLoopUntil(time.Second, each, w.IsDisplayClockRunning) {
		return fmt.Errorf("display clock did not start for transition")
	}
	w.Hide()
	if w.IsDisplayClockRunning() || !w.DisplayClockWanted() {
		return fmt.Errorf("hidden window must pause display clock and keep demand: running=%v wanted=%v", w.IsDisplayClockRunning(), w.DisplayClockWanted())
	}
	armColors := []ui.Color{ui.RGB(0, 255, 255), ui.RGB(255, 0, 255)}
	var target ui.Color
	resumed := false
	for attempt := 0; attempt < 3 && !resumed; attempt++ {
		target = armColors[attempt%len(armColors)]
		bg.Set(target)
		each() // registers the new target: demand is recorded while still hidden
		if !w.DisplayClockWanted() {
			return fmt.Errorf("animation armed while hidden did not demand the display clock")
		}
		w.Show()
		switch {
		case w.IsDisplayClockRunning():
			resumed = true
		case w.DisplayClockWanted():
			return fmt.Errorf("shown window with active transition must resume display clock")
		default:
			// The 300ms animation ended before the resume could be observed
			// (while still hidden or inside orderFront: on this runner); the
			// resume path was not exercised, so arm again on the next attempt.
			w.Hide()
		}
	}
	if !resumed {
		return fmt.Errorf("display clock never resumed after Show: armed animation ended before Show returned on 3 attempts")
	}
	if !pumpMainRunLoopUntil(3*time.Second, each, func() bool { return !w.IsDisplayClockRunning() }) {
		return fmt.Errorf("display clock still running after transition settled")
	}
	cEnd, ok := sceneColorOfRect(eng.Scene(420, 360, 2), box.Bounds())
	if !ok || cEnd != target {
		return fmt.Errorf("transition end color = %+v ok=%v, want %+v", cEnd, ok, target)
	}

	// 3) Idle window: no display link callbacks arrive while idle.
	idleRaw := w.displayClockRawTicks()
	pumpMainRunLoop(0.2, func() { eng.DrainPosted() })
	if got := w.displayClockRawTicks(); got != idleRaw {
		return fmt.Errorf("idle window received %d extra display clock ticks", got-idleRaw)
	}

	// 4) Reduce Motion: transition completes immediately -> display clock never spins.
	eng.SetReduceMotion(true)
	bg.Set(ui.RGB(0, 255, 0))
	pumpMainRunLoop(0.06, func() { eng.DrainPosted(); _ = eng.Scene(420, 360, 2) })
	if w.IsDisplayClockRunning() {
		return fmt.Errorf("Reduce Motion must not leave display clock running")
	}
	eng.SetReduceMotion(false)

	// 5) Close WHILE animation and display clock are actively running.
	bg.Set(ui.RGB(10, 20, 30))
	if !pumpMainRunLoopUntil(time.Second, each, w.IsDisplayClockRunning) {
		return fmt.Errorf("expected display clock running before active close")
	}
	w.Close()
	pumpMainRunLoop(0.08, nil)
	if w.frameClock != nil || w.IsDisplayClockRunning() {
		return fmt.Errorf("active close did not release window frame clock: box=%v running=%v", w.frameClock != nil, w.IsDisplayClockRunning())
	}
	if after := cvBoxCount(); after != beforeReg {
		return fmt.Errorf("window close leaked CVDisplayLink registry entry: before=%d after=%d", beforeReg, after)
	}
	fmt.Printf("WINDOW_DISPLAY_CLOCK_OK smooth=ok hideShow=ok idleTicks0=ok reduceMotion=ok activeCloseClean=ok\n")
	return nil
}

func TestDisplayClockCadenceComparison(t *testing.T) {
	out, err := runDisplayLinkUnitChildOutput(t, "display-clock-cadence-compare")
	if err != nil {
		t.Fatalf("display clock cadence comparison failed: %v\n%s", err, out)
	}
	t.Logf("timer vs vsync cadence comparison:\n%s", out)
}

func checkDisplayClockCadenceCompare(a *App) error {
	type runResult struct {
		p50, p95, p99, paintP50 float64
		steps, paints           int
	}
	intervalsMs := func(ts []time.Time) []float64 {
		var out []float64
		for i := 1; i < len(ts); i++ {
			out = append(out, float64(ts[i].Sub(ts[i-1]).Nanoseconds())/1e6)
		}
		sort.Float64s(out)
		return out
	}
	calc := func(ts []time.Time) (float64, float64, float64, int) {
		v := intervalsMs(ts)
		if len(v) == 0 {
			return 0, 0, 0, 0
		}
		pick := func(p float64) float64 {
			idx := int(float64(len(v)-1)*p + 0.5)
			return v[idx]
		}
		return pick(0.50), pick(0.95), pick(0.99), len(v) + 1
	}

	runOne := func(external bool) (runResult, float64, error) {
		var stepTimes, paintTimes []time.Time
		var sc *ui.Node
		eng := ui.NewEngine(func() {
			ui.Column().Fill().Children(func() {
				sc = ui.Scroll().Width(200).Height(100).Children(func() { ui.Column().Height(2000) })
			})
		}, 360, 300)
		eng.SetTextMeasurer(TextMeasurer{})
		defer eng.Close()
		var w *Window
		var err error
		w, err = a.NewWindow(WindowOptions{Title: "Cadence Compare", Width: 360, Height: 300}, Callbacks{
			OnWake: func() { eng.DrainPosted() },
			OnPaint: func(ctx uintptr, width, height, scale float64) {
				paintTimes = append(paintTimes, time.Now())
				scene := eng.Scene(width, height, scale)
				w.PaintScene(ctx, width, height, scale, scene)
			},
		})
		if err != nil {
			return runResult{}, 0, err
		}
		defer func() {
			if !w.Closed() {
				w.Close()
			}
		}()
		eng.SetInvalidator(w.Invalidate)
		if external {
			w.EnableDisplayClock(eng)
		}
		w.show()
		pumpMainRunLoop(0.06, func() { eng.DrainPosted() })
		stepTimes = nil
		paintTimes = nil
		lastY := sc.ScrollOffset()
		var vsyncMs float64
		finePump := func(seconds float64) {
			deadline := time.Now().Add(time.Duration(seconds * float64(time.Second)))
			mainLoop := send(class("NSRunLoop"), "mainRunLoop")
			for time.Now().Before(deadline) {
				d := pumpDateSinceFn(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), 0.0002)
				send(mainLoop, "runUntilDate:", uintptr(d))
				eng.DrainPosted()
				if vsyncMs == 0 && external && w.IsDisplayClockRunning() {
					vsyncMs = w.frameClock.actualRefreshPeriod() * 1000
				}
				if y := sc.ScrollOffset(); y != lastY {
					stepTimes = append(stepTimes, time.Now())
					lastY = y
				}
			}
		}
		sc.ScrollToSmooth(400)
		finePump(0.4)
		p50, p95, p99, steps := calc(stepTimes)
		tp50, _, _, paints := calc(paintTimes)
		return runResult{p50: p50, p95: p95, p99: p99, paintP50: tp50, steps: steps, paints: paints}, vsyncMs, nil
	}
	timerStats, _, err := runOne(false)
	if err != nil {
		return err
	}
	vsyncStats, vsyncMs, err := runOne(true)
	if err != nil {
		return err
	}
	fmt.Printf("ENGINE_STEP_CADENCE mode=timer p50_ms=%.3f p95_ms=%.3f p99_ms=%.3f steps=%d\n",
		timerStats.p50, timerStats.p95, timerStats.p99, timerStats.steps)
	fmt.Printf("ENGINE_STEP_CADENCE mode=vsync report_period_ms=%.4f p50_ms=%.3f p95_ms=%.3f p99_ms=%.3f steps=%d\n",
		vsyncMs, vsyncStats.p50, vsyncStats.p95, vsyncStats.p99, vsyncStats.steps)
	fmt.Printf("PAINT_CADENCE mode=timer p50_ms=%.3f paints=%d; mode=vsync p50_ms=%.3f paints=%d\n",
		timerStats.paintP50, timerStats.paints, vsyncStats.paintP50, vsyncStats.paints)
	if vsyncMs <= 0 {
		return fmt.Errorf("measured vsync period must be positive, got %f", vsyncMs)
	}
	// Engine steps under vsync must align with the measured display period (±40%),
	// well ahead of timer-only mode on a >90Hz screen.
	lo, hi := 0.6*vsyncMs, 1.4*vsyncMs
	if vsyncStats.p50 < lo || vsyncStats.p50 > hi {
		return fmt.Errorf("vsync engine-step median %.3fms outside [%.3f, %.3f]ms", vsyncStats.p50, lo, hi)
	}
	if vsyncMs < 12 && timerStats.p50 > 0 && vsyncStats.p50 > 0.8*timerStats.p50 {
		return fmt.Errorf("expected vsync engine-step rate faster than timer on high-Hz display: vsync p50=%.3f timer p50=%.3f", vsyncStats.p50, timerStats.p50)
	}
	return nil
}
