package ui

import (
	"math"
	"testing"
	"time"
)

func sceneRectColorFor(s Scene, r Rect) (Color, bool) {
	for _, op := range s.Ops {
		if op.Kind == OpRect && op.Rect == r {
			return op.Color, true
		}
	}
	return Color{}, false
}

func sceneStrokeColor(s Scene) (Color, bool) {
	for _, op := range s.Ops {
		if op.Kind == OpStrokeRect {
			return op.Color, true
		}
	}
	return Color{}, false
}

func sceneFirstTextColor(s Scene) (Color, bool) {
	for _, op := range s.Ops {
		if op.Kind == OpText {
			return op.Color, true
		}
	}
	return Color{}, false
}

func sceneFirstPushAlpha(s Scene) (float64, bool) {
	for _, op := range s.Ops {
		if op.Kind == OpPushLayer {
			return op.Value, true
		}
	}
	return 0, false
}

func TestTransitionColorOpacityAndTimingWithVirtualClock(t *testing.T) {
	t0 := time.Unix(1700000000, 0)
	bg := NewSignal(RGB(255, 0, 0))
	fg := NewSignal(RGB(0, 0, 0))
	op := NewSignal(1.0)
	bc := NewSignal(RGB(10, 20, 30))
	var box *Node
	tt := NewTester(func() {
		Column().Pad(20).Children(func() {
			box = Column().Width(120).Height(60).
				Background(bg).
				Border(2, bc).
				Transition(100*time.Millisecond, TransitionBackground, TransitionOpacity, TransitionBorderColor).
				Children(func() {
					Text("T").Foreground(fg).Transition(100*time.Millisecond, TransitionForeground)
				})
			NewEffect(func() {
				box.Opacity(op.Get())
			})
		})
	}, 400, 300)
	e := tt.Engine()
	tt.SetClock(t0)
	_ = tt.Scene()
	// Baseline build must not animate from zero on mount.
	c0, _ := sceneRectColorFor(tt.Scene(), box.Bounds())
	if c0 != RGB(255, 0, 0) {
		t.Fatalf("initial background = %+v, want red 255,0,0 (no mount animation)", c0)
	}

	// Change all four channels.
	bg.Set(RGB(0, 0, 255))
	fg.Set(RGB(200, 100, 50))
	bc.Set(RGB(50, 60, 70))
	op.Set(0.2)
	tt.Advance(50 * time.Millisecond) // halfway at t=50ms: easeOutCubic(0.5) = 0.875

	c, ok := sceneRectColorFor(tt.Scene(), box.Bounds())
	if !ok {
		t.Fatal("no OpRect in scene")
	}
	// Red->Blue at k=0.875 (Color channels in 0..1): R = 1*0.125, B = 1*0.875.
	wantR := 0.125
	wantB := 0.875
	if math.Abs(c.R-wantR) > 1e-4 || math.Abs(c.B-wantB) > 1e-4 {
		t.Fatalf("halfway background R=%v B=%v, want easeOutCubic values R=%v B=%v", c.R, c.B, wantR, wantB)
	}
	// Opacity target is 0.2 from 1.0: alpha = 1 + (0.2-1)*0.875 = 0.3.
	alpha, hasAlpha := sceneFirstPushAlpha(tt.Scene())
	if !hasAlpha || math.Abs(alpha-0.3) > 1e-6 {
		t.Fatalf("halfway opacity push layer = %v (present=%v), want 0.3", alpha, hasAlpha)
	}
	// Geometry width must NOT animate (paint-only properties only).
	// Verify border color and foreground also transition toward their new targets.
	bcol, foundStroke := sceneStrokeColor(tt.Scene())
	if !foundStroke || math.Abs(bcol.R-(10.0/255+(40.0/255)*0.875)) > 1e-4 {
		t.Fatalf("border color did not transition: %+v found=%v", bcol, foundStroke)
	}
	if tc, ok := sceneFirstTextColor(tt.Scene()); !ok || math.Abs(tc.R-((200.0/255)*0.875)) > 1e-4 {
		t.Fatalf("foreground did not transition to target: R=%v ok=%v", tc.R, ok)
	}

	// Advance to exact end: overrides cleared, exact targets drawn, timer/frame pump stopped.
	tt.Advance(50 * time.Millisecond)
	sAfter := tt.Scene()
	cEnd, _ := sceneRectColorFor(sAfter, box.Bounds())
	if cEnd != RGB(0, 0, 255) {
		t.Fatalf("final background = %+v, want exact blue 0,0,255", cEnd)
	}
	if a, pushed := sceneFirstPushAlpha(sAfter); !pushed || math.Abs(a-0.2) > 1e-9 {
		t.Fatalf("final PushLayer alpha = %v (present=%v), want 0.2", a, pushed)
	}
	if got := e.ActiveTransitionCount(); got != 0 {
		t.Fatalf("ActiveTransitionCount after completion = %d, want 0", got)
	}
	// Scene already built -> paintDirty must be false now, and advancing more time must not dirty it.
	if e.paintDirty {
		t.Fatal("engine still paintDirty right after clean Scene() post-transition")
	}
	tt.Advance(200 * time.Millisecond)
	if e.paintDirty {
		t.Fatal("engine marked paintDirty after terminal transition state (idle redraw loop!)")
	}
	if e.clock != nil && len(e.clock.frames) != 0 {
		t.Fatalf("clock frame queue not empty after transition end: %d", len(e.clock.frames))
	}
	if e.transTimerActiveForTest() {
		t.Fatal("real time.Timer still active after transition end")
	}
	_ = alpha
}

func TestTransitionDurationClampAndOpacityCompletion(t *testing.T) {
	t0 := time.Unix(1700000000, 0)
	op := NewSignal(1.0)
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			box := Column().Width(80).Height(40).Opacity(1.0).Transition(2*time.Second, TransitionOpacity)
			NewEffect(func() { box.Opacity(op.Get()) })
		})
	}, 300, 200)
	e := tt.Engine()
	tt.SetClock(t0)
	_ = tt.Scene()
	op.Set(0.2)
	tt.Advance(150 * time.Millisecond) // at 150ms of max-clamped 300ms
	_, hasPush := sceneFirstPushAlpha(tt.Scene())
	if !hasPush || e.ActiveTransitionCount() != 1 {
		t.Fatalf("2s duration should have been clamped to 300ms (still animating at 150ms), active=%d hasPush=%v", e.ActiveTransitionCount(), hasPush)
	}
	tt.Advance(150 * time.Millisecond) // now 300ms -> complete to target 0.2
	a, has := sceneFirstPushAlpha(tt.Scene())
	if !has || math.Abs(a-0.2) > 1e-9 {
		t.Fatalf("completed opacity push alpha = %v (present=%v), want 0.2", a, has)
	}
	if e.ActiveTransitionCount() != 0 {
		t.Fatalf("opacity transition still active at end: %d", e.ActiveTransitionCount())
	}
}

func TestTransitionRetargetMidFlightStartsFromCurrentValueWithoutQueue(t *testing.T) {
	t0 := time.Unix(1700000000, 0)
	bg := NewSignal(RGB(255, 0, 0))
	var box *Node
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			box = Column().Width(100).Height(40).Background(bg).Transition(100*time.Millisecond, TransitionBackground)
		})
	}, 300, 200)
	e := tt.Engine()
	tt.SetClock(t0)
	_ = tt.Scene()
	bg.Set(RGB(0, 0, 255))
	tt.Advance(50 * time.Millisecond) // R ~ 0.125 heading to blue
	mid, _ := sceneRectColorFor(tt.Scene(), box.Bounds())
	if math.Abs(mid.R-0.125) > 1e-4 {
		t.Fatalf("pre-retarget mid color R = %v, want ~0.125 (in 0..1 units)", mid.R)
	}
	// Retarget mid-flight to green: new animation starts from current displayed R (~31.875) to 0.
	bg.Set(RGB(0, 255, 0))
	tt.Pump()
	if got := e.ActiveTransitionCount(); got != 1 {
		t.Fatalf("retarget created %d active transition channels, want 1 (no stacking/queue)", got)
	}
	tt.Advance(50 * time.Millisecond)
	c, _ := sceneRectColorFor(tt.Scene(), box.Bounds())
	// Halfway of second leg from ~31.875 to 0 at k=0.875 -> R = 31.875*0.125 ~ 3.98.
	// Halfway of second leg from ~0.125 to 0 at k=0.875 -> R = 0.125*0.125 = 0.015625.
	if c.R < 0 || c.R > 0.025 {
		t.Fatalf("retarget halfway R = %v, want ~0.0156 (started from current displayed ~0.125, not restarted from 1.0)", c.R)
	}
	if math.Abs(c.G-0.875) > 1e-3 {
		t.Fatalf("retarget halfway G = %v, want ~0.875", c.G)
	}
	tt.Advance(50 * time.Millisecond)
	end, _ := sceneRectColorFor(tt.Scene(), box.Bounds())
	if end != RGB(0, 255, 0) {
		t.Fatalf("retarget end color = %+v, want green 0,255,0", end)
	}
}

func TestTransitionReduceMotionAndDetachCloseCancel(t *testing.T) {
	t0 := time.Unix(1700000000, 0)
	bg := NewSignal(RGB(255, 0, 0))
	show := NewSignal(true)
	var box *Node
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			Show(show, func() {
				box = Column().Width(100).Height(40).Background(bg).Transition(200*time.Millisecond, TransitionBackground)
			})
		})
	}, 300, 200)
	e := tt.Engine()
	tt.SetClock(t0)
	_ = tt.Scene()

	// Reduce Motion ON: target change applies immediately with zero active channels and no timer.
	e.SetReduceMotion(true)
	if !e.ReduceMotion() {
		t.Fatal("ReduceMotion() did not return true after SetReduceMotion(true)")
	}
	bg.Set(RGB(0, 0, 255))
	tt.Pump()
	c, _ := sceneRectColorFor(tt.Scene(), box.Bounds())
	if c != RGB(0, 0, 255) || e.ActiveTransitionCount() != 0 {
		t.Fatalf("Reduce Motion transition should jump immediately to blue: got %+v active=%d", c, e.ActiveTransitionCount())
	}
	if e.transTimerActiveForTest() {
		t.Fatal("Reduce Motion path started a real timer")
	}

	// Reduce Motion OFF: start animation, detach via Show -> cancels and stops pump.
	e.SetReduceMotion(false)
	bg.Set(RGB(0, 255, 0))
	tt.Advance(50 * time.Millisecond)
	if e.ActiveTransitionCount() != 1 {
		t.Fatalf("expected 1 active transition before Show removal, got %d", e.ActiveTransitionCount())
	}
	show.Set(false)
	_ = tt.Scene()
	if got := e.ActiveTransitionCount(); got != 0 {
		t.Fatalf("detached node left %d active transitions running after Show removal", got)
	}
	if e.transTimerActiveForTest() {
		t.Fatal("timer still active after all nodes removed")
	}

	// Engine.Close cancels remaining transitions and timers.
	show.Set(true)
	_ = tt.Scene()
	bg.Set(RGB(200, 0, 200))
	tt.Advance(20 * time.Millisecond)
	if e.ActiveTransitionCount() == 0 {
		t.Fatal("expected active transition before Engine.Close")
	}
	e.Close()
	if e.ActiveTransitionCount() != 0 || e.transTimerActiveForTest() {
		t.Fatal("Engine.Close left active transitions or live timer")
	}
}

func TestTransitionRealTimeTimerPumpStopsAtEnd(t *testing.T) {
	bg := NewSignal(RGB(255, 0, 0))
	var box *Node
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			box = Column().Width(100).Height(40).Background(bg).Transition(80*time.Millisecond, TransitionBackground)
		})
	}, 300, 200)
	e := tt.Engine()
	_ = tt.Scene()
	bg.Set(RGB(0, 0, 255))
	if !e.transTimerActiveForTest() {
		t.Fatal("real-time transition did not start timer on signal change")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		e.DrainPosted()
		_ = e.Scene(e.width, e.height, 1)
		if e.ActiveTransitionCount() == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e.ActiveTransitionCount() != 0 {
		t.Fatalf("real-time transition did not finish within budget, active=%d", e.ActiveTransitionCount())
	}
	// Drain any already-posted final tick and rebuild clean scene.
	e.DrainPosted()
	_ = e.Scene(e.width, e.height, 1)
	if e.transTimerActiveForTest() {
		t.Fatal("timer still pending after real-time transition finished")
	}
	if e.paintDirty {
		t.Fatal("paintDirty still true after post-transition clean Scene")
	}
	time.Sleep(40 * time.Millisecond)
	e.DrainPosted()
	if e.paintDirty || e.transTimerActiveForTest() {
		t.Fatalf("idle engine after transition end dirtied=%v timerActive=%v", e.paintDirty, e.transTimerActiveForTest())
	}
	c, ok := sceneRectColorFor(e.Scene(e.width, e.height, 1), box.Bounds())
	if !ok || c != RGB(0, 0, 255) {
		t.Fatalf("real-time transition final color = %+v ok=%v, want blue", c, ok)
	}
}
