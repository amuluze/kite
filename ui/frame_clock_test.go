package ui

import (
	"testing"
	"time"
)

func newRealClockTestEngine(t *testing.T, view func()) (*Engine, *time.Time) {
	t.Helper()
	now := time.Unix(1700000000, 0)
	e := NewEngine(view, 400, 300)
	e.nowFn = func() time.Time { return now }
	t.Cleanup(func() { e.Close() })
	return e, &now
}

func TestExternalFrameClockTransitionLifecycle(t *testing.T) {
	bg := NewSignal(RGB(255, 0, 0))
	var box *Node
	e, now := newRealClockTestEngine(t, func() {
		Column().Pad(20).Children(func() {
			box = Column().Width(100).Height(60).Background(bg).
				Transition(100*time.Millisecond, TransitionBackground)
		})
	})

	var events []bool
	e.SetExternalFrameClockHandler(func(active bool) {
		events = append(events, active)
	})
	if !e.externalFrameClock {
		t.Fatal("external frame clock mode not enabled")
	}
	_ = e.Scene(400, 300, 1)

	// Change background -> demand active once, no AfterFunc timer created.
	bg.Set(RGB(0, 0, 255))
	if len(events) != 1 || events[0] != true {
		t.Fatalf("expected single [true] demand notification, got %v", events)
	}
	if e.transCtl.timer != nil {
		t.Fatal("transition AfterFunc timer must not be created in external clock mode")
	}

	// Scene at unchanged now (t=0) evaluates transition baseline without advancing.
	cStart, _ := sceneRectColorFor(e.Scene(400, 300, 1), box.Bounds())
	if cStart != RGB(255, 0, 0) {
		t.Fatalf("expected baseline red before any time elapsed, got %+v", cStart)
	}

	// At t=50ms (easeOutCubic(0.5)=0.875), external frame tick drives frame repaint.
	*now = now.Add(50 * time.Millisecond)
	invalidates := 0
	e.SetInvalidator(func() { invalidates++ })
	if active := e.TickExternalFrame(); !active {
		t.Fatal("expected animation still active at t=50ms")
	}
	if invalidates != 1 {
		t.Fatalf("expected one frame invalidation from TickExternalFrame, got %d", invalidates)
	}
	cMid, ok := sceneRectColorFor(e.Scene(400, 300, 1), box.Bounds())
	if !ok || cMid.B < 0.8 || cMid.B > 0.9 || cMid.R > 0.2 {
		t.Fatalf("expected halfway blue-ish color (~B=0.875) after TickExternalFrame, got %+v", cMid)
	}
	// Demand unchanged -> handler not called again.
	if len(events) != 1 {
		t.Fatalf("demand unchanged must not re-invoke handler, events=%v", events)
	}

	// Advance past duration -> TickExternalFrame returns false and handler notified false once.
	*now = now.Add(80 * time.Millisecond)
	if active := e.TickExternalFrame(); active {
		t.Fatal("expected animation completed after 130ms total")
	}
	if len(events) != 2 || events[1] != false {
		t.Fatalf("expected [true false] demand events, got %v", events)
	}
	cEnd, _ := sceneRectColorFor(e.Scene(400, 300, 1), box.Bounds())
	if cEnd != RGB(0, 0, 255) {
		t.Fatalf("final background = %+v, want pure blue", cEnd)
	}
	if e.transCtl.timer != nil {
		t.Fatal("timer must remain nil after settle in external clock mode")
	}
}

func TestExternalFrameClockSmoothScrollAndDisable(t *testing.T) {
	var sc *Node
	e, now := newRealClockTestEngine(t, func() {
		Column().Children(func() {
			sc = Scroll().Width(200).Height(100).Children(func() {
				Column().Height(2000)
			})
		})
	})
	_ = e.Scene(400, 300, 1)

	var events []bool
	e.SetExternalFrameClockHandler(func(active bool) { events = append(events, active) })

	sc.ScrollToSmooth(400)
	if e.activeSmoothScrollCount() == 0 {
		t.Fatal("expected smooth scroll animation active")
	}
	if len(events) == 0 || events[len(events)-1] != true {
		t.Fatalf("expected active demand notification, got %v", events)
	}
	if e.scrollMotion.timer != nil {
		t.Fatal("smooth scroll AfterFunc timer must not be created in external clock mode")
	}

	*now = now.Add(80 * time.Millisecond)
	_ = e.Scene(400, 300, 1)
	if sc.scrollY != 0 {
		t.Fatalf("smooth scroll must only advance on frame ticks, got scrollY=%.2f before TickExternalFrame", sc.scrollY)
	}
	if active := e.TickExternalFrame(); !active {
		t.Fatal("expected smooth scroll still active at t=80ms")
	}
	midY := sc.scrollY
	if midY <= 0 || midY >= 400 {
		t.Fatalf("expected intermediate scrollY in (0,400), got %.2f", midY)
	}

	*now = now.Add(200 * time.Millisecond)
	if active := e.TickExternalFrame(); active {
		t.Fatal("expected smooth scroll settled after 280ms total")
	}
	if sc.scrollY != 400 {
		t.Fatalf("final scrollY = %.2f, want 400", sc.scrollY)
	}
	if len(events) < 2 || events[len(events)-1] != false {
		t.Fatalf("expected final false demand event, got %v", events)
	}

	// Disable while active -> internal AfterFunc pump resumes.
	sc.ScrollToSmooth(50)
	e.SetExternalFrameClockHandler(nil)
	if e.externalFrameClock {
		t.Fatal("external clock must be disabled")
	}
	if e.scrollMotion.timer == nil {
		t.Fatal("disabling external clock while animating must restore AfterFunc pump")
	}
	// Clean up restored timer immediately via Close so no goroutine leaks.
	e.Close()
	e.Close() // idempotent
}

func TestExternalFrameClockIgnoredForManualClock(t *testing.T) {
	bg := NewSignal(RGB(10, 0, 0))
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Width(50).Height(50).Background(bg).Transition(100*time.Millisecond, TransitionBackground)
		})
	}, 200, 200)
	calls := 0
	e := tt.Engine()
	tt.SetClock(time.Unix(1700000000, 0))
	e.SetExternalFrameClockHandler(func(active bool) { calls++ })
	if e.externalFrameClock {
		t.Fatal("virtual-clock engine must ignore external frame clock mode")
	}
	e.TickExternalFrame() // safe no-op
	if calls != 0 {
		t.Fatalf("manual clock engine must not invoke external frame handler, got %d", calls)
	}
}
