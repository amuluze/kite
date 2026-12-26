package ui

import (
	"strconv"
	"testing"
	"time"
)

func scrollbarThumbPainted(tt *Tester, s *Node, ax Direction) bool {
	g, ok := scrollbarGeometryFor(s, ax)
	if !ok {
		return false
	}
	col := s.resolvedTheme().Muted.WithAlpha(0.36)
	activeCol := s.resolvedTheme().Muted.WithAlpha(0.62)
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpRect && op.Rect == g.thumb && (op.Color == col || op.Color == activeCol) {
			return true
		}
	}
	return false
}

func TestSmoothScrollToInterpolatesRetargetsAndStopsPump(t *testing.T) {
	var s *Node
	tt := NewTester(func() {
		s = Scroll().Width(160).Height(100).Children(func() {
			Column().Height(500)
		}).Key("s")
	}, 200, 140)
	defer tt.Engine().Close()
	e := tt.Engine()
	tt.SetClock(time.Unix(1000, 0))
	tt.Scene()
	if s.ScrollOffset() != 0 {
		t.Fatalf("initial offset = %v", s.ScrollOffset())
	}

	s.ScrollToSmooth(200)
	if s.ScrollOffset() != 0 {
		t.Fatalf("ScrollToSmooth jumped immediately to %v instead of animating", s.ScrollOffset())
	}
	tt.Advance(80 * time.Millisecond)
	mid := s.ScrollOffset()
	if mid <= 0 || mid >= 200 {
		t.Fatalf("mid-animation offset = %v, want in (0, 200)", mid)
	}
	// Retarget mid-flight from current position to a new higher target without backward jump.
	s.ScrollToSmooth(260)
	if s.ScrollOffset() < mid-0.001 {
		t.Fatalf("retarget caused backward jump: before %v after %v", mid, s.ScrollOffset())
	}
	tt.Advance(100 * time.Millisecond)
	between := s.ScrollOffset()
	if between <= mid || between >= 260 {
		t.Fatalf("retarget mid-way offset = %v, want in (%v, 260)", between, mid)
	}
	// Large Advance crossing remaining duration converges exactly to target and stops pump.
	tt.Advance(500 * time.Millisecond)
	if got := s.ScrollOffset(); got != 260 {
		t.Fatalf("final smooth offset = %v, want 260", got)
	}
	if e.activeSmoothScrollCount() != 0 || e.smoothScrollPumpActive() {
		t.Fatalf("smooth scroll still active/pumping after settle: count=%d pump=%v",
			e.activeSmoothScrollCount(), e.smoothScrollPumpActive())
	}
}

func TestSmoothScrollReduceMotionAndInputInterruptions(t *testing.T) {
	var s, sx, tabStrip *Node
	tt := NewTester(func() {
		Column().Children(func() {
			s = Scroll().Width(150).Height(80).Children(func() { Column().Height(600) }).Key("s")
			sx = HorizontalScroll().Width(150).Height(60).Children(func() { Row().Width(600).Height(40) }).Key("sx")
			tabStrip = Tabs([]string{"One", "Two", "Three", "Four", "Five", "Six", "Seven"}, NewSignal("One")).Width(120)
		})
	}, 200, 260)
	defer tt.Engine().Close()
	e := tt.Engine()
	tt.SetClock(time.Unix(2000, 0))
	tt.Scene()

	// ReduceMotion ON at call time: immediate snap, no pump.
	e.SetReduceMotion(true)
	s.ScrollToSmooth(140)
	if s.ScrollOffset() != 140 || e.smoothScrollPumpActive() {
		t.Fatalf("ReduceMotion smooth scroll = %v pump=%v, want immediate 140 & no pump", s.ScrollOffset(), e.smoothScrollPumpActive())
	}
	s.ScrollToXSmooth(50) // vertical Scroll: ScrollToXSmooth only applies to horizontal kindScroll/Tabs -> ignored for s
	if s.ScrollOffset() != 140 {
		t.Fatalf("vertical-only guard failed on ScrollToXSmooth: scrollY=%v", s.ScrollOffset())
	}
	e.SetReduceMotion(false)

	// Enabling ReduceMotion MID-animation snaps to target immediately and stops pump.
	s.ScrollToSmooth(300)
	tt.Advance(40 * time.Millisecond)
	if s.ScrollOffset() == 140 {
		t.Fatal("expected offset moved from 140 before enabling ReduceMotion")
	}
	e.SetReduceMotion(true)
	if s.ScrollOffset() != 300 || e.activeSmoothScrollCount() != 0 || e.smoothScrollPumpActive() {
		t.Fatalf("ReduceMotion enable did not snap/clear: off=%v active=%d pump=%v",
			s.ScrollOffset(), e.activeSmoothScrollCount(), e.smoothScrollPumpActive())
	}
	e.SetReduceMotion(false)

	// Horizontal smooth scroll works on HorizontalScroll.
	sx.ScrollToXSmooth(100)
	tt.Advance(time.Second)
	if sx.ScrollXOffset() != 100 {
		t.Fatalf("ScrollToXSmooth on HorizontalScroll = %v, want 100", sx.ScrollXOffset())
	}
	// Tabs smooth horizontal scroll supported.
	tabStrip.ScrollToXSmooth(40)
	tt.Advance(time.Second)
	if tabStrip.ScrollXOffset() != 40 {
		t.Fatalf("ScrollToXSmooth on Tabs = %v, want 40", tabStrip.ScrollXOffset())
	}

	// Wheel input cancels in-flight smooth animation so target does not resume.
	s.ScrollTo(0)
	tt.Scene()
	s.ScrollToSmooth(300)
	tt.Advance(50 * time.Millisecond)
	offBeforeWheel := s.ScrollOffset()
	if offBeforeWheel <= 0 || offBeforeWheel >= 300 {
		t.Fatalf("expected smooth offset in (0,300) before wheel, got %v", offBeforeWheel)
	}
	scr := s.Bounds()
	e.HandleScrollDelta(scr.X+10, scr.Y+10, 0, -15) // wheel upward (negative dy decreases scrollY)
	afterWheel := s.ScrollOffset()
	if afterWheel >= offBeforeWheel || afterWheel < 0 {
		t.Fatalf("wheel up did not apply over smooth target: before=%v afterWheel=%v", offBeforeWheel, afterWheel)
	}
	tt.Advance(time.Second)
	if got := s.ScrollOffset(); got != afterWheel {
		t.Fatalf("smooth animation resumed after wheel: offset %v -> %v", afterWheel, got)
	}
	if e.smoothScrollPumpActive() {
		t.Fatal("smooth pump still running after wheel cancellation")
	}

	// Immediate ScrollTo cancels in-flight smooth animation.
	s.ScrollToSmooth(400)
	tt.Advance(40 * time.Millisecond)
	s.ScrollTo(25)
	tt.Advance(time.Second)
	if s.ScrollOffset() != 25 {
		t.Fatalf("immediate ScrollTo was overridden by running smooth anim: got %v, want 25", s.ScrollOffset())
	}

	// Momentum tail suppression: programmatic smooth scroll marks programmatic scroll like ScrollTo.
	e.HandleScrollDeltaPhase(scr.X+10, scr.Y+10, 0, 10, ScrollPhaseChanged)
	s.ScrollToSmooth(120)
	if !e.scrollSuppressMomentum {
		t.Fatal("ScrollToSmooth during momentum did not suppress trailing momentum deltas")
	}
	e.HandleScrollDeltaPhase(scr.X+10, scr.Y+10, 0, 10, ScrollPhaseEnded)

	// Engine.Close mid-animation stops pump cleanly.
	s.ScrollToSmooth(300)
	tt.Advance(30 * time.Millisecond)
	e.Close()
	if e.smoothScrollPumpActive() {
		t.Fatal("Engine.Close left smooth scroll timer/frame pump active")
	}
}

func TestScrollbarAutoHideOnIdleActivityAndOptOut(t *testing.T) {
	const idle = 800 * time.Millisecond
	var s, fixed *Node
	tt := NewTester(func() {
		Row().Children(func() {
			s = Scroll().Width(120).Height(100).Children(func() { Column().Height(400) }).Key("s")
			fixed = Scroll().Width(120).Height(100).ScrollbarAutoHide(false).Children(func() { Column().Height(400) }).Key("fixed")
		})
	}, 280, 130)
	defer tt.Engine().Close()
	e := tt.Engine()
	tt.SetClock(time.Unix(3000, 0))
	tt.Scene()

	if !scrollbarThumbPainted(tt, s, Vertical) || !scrollbarThumbPainted(tt, fixed, Vertical) {
		t.Fatal("initial Scene should paint visible scrollbar thumbs before any scroll activity")
	}
	if e.scrollHideTimerCount() != 0 {
		t.Fatalf("expected zero scrollbar hide timers before scroll activity, got %d", e.scrollHideTimerCount())
	}

	// Wheel activity shows bar and arms one-shot hide timer.
	scr := s.Bounds()
	e.HandleScrollDelta(scr.X+20, scr.Y+20, 0, 30)
	if e.scrollHideTimerCount() != 1 {
		t.Fatalf("after wheel hide timers = %d, want 1", e.scrollHideTimerCount())
	}
	// Repeated wheel activity within window resets timer; bar remains visible at 600ms.
	tt.Advance(400 * time.Millisecond)
	e.HandleScrollDelta(scr.X+20, scr.Y+20, 0, 20)
	tt.Advance(600 * time.Millisecond)
	if !scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("scrollbar hidden too early despite recent scroll activity")
	}
	// Advance past idle window -> hides and clears timer; hidden track does not intercept clicks.
	tt.Advance(idle) // 600ms after last activity + 800ms = well past 800ms
	if scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("scrollbar still painted after idle timeout")
	}
	if e.scrollHideTimerCount() != 0 {
		t.Fatalf("hide timer count after firing = %d, want 0", e.scrollHideTimerCount())
	}
	// Clicking where the hidden track used to be must not start scrollbar drag or jump scroll.
	g, _ := scrollbarGeometryFor(s, Vertical)
	offBeforeHiddenClick := s.ScrollOffset()
	e.HandleMouseDown(g.track.X+5, g.track.Y+g.track.H-2, 0)
	if e.scrollDrag != nil {
		t.Fatal("beginScrollbarDrag started drag on invisible scrollbar track")
	}
	e.HandleMouseUp(g.track.X+5, g.track.Y+g.track.H-2, 0)
	if s.ScrollOffset() != offBeforeHiddenClick {
		t.Fatalf("click on hidden scrollbar track changed offset: %v -> %v", offBeforeHiddenClick, s.ScrollOffset())
	}

	// Another wheel delta re-shows immediately.
	e.HandleScrollDelta(scr.X+20, scr.Y+20, 0, 10)
	if !scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("scrollbar did not reappear on new wheel activity")
	}
	e.HandleMouseUp(g.track.X+5, g.track.Y+5, 0)

	// Thumb drag holds bar visible past idle timeout.
	g, _ = scrollbarGeometryFor(s, Vertical)
	e.HandleMouseDown(g.thumb.X+g.thumb.W/2, g.thumb.Y+g.thumb.H/2, 0)
	tt.Advance(3 * time.Second)
	if e.scrollDrag != s || !scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("active scrollbar thumb drag did not hold scrollbar visible past idle window")
	}
	e.HandleMouseUp(g.thumb.X+g.thumb.W/2, g.thumb.Y+g.thumb.H/2, 0)
	tt.Advance(idle + 50*time.Millisecond)
	if scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("scrollbar did not hide after thumb drag ended and idle window elapsed")
	}

	// Opt-out .ScrollbarAutoHide(false) stays visible after activity + long idle.
	fscr := fixed.Bounds()
	e.HandleScrollDelta(fscr.X+20, fscr.Y+20, 0, 30)
	tt.Advance(5 * time.Second)
	if !scrollbarThumbPainted(tt, fixed, Vertical) {
		t.Fatal("ScrollbarAutoHide(false) container still hid scrollbar after idle")
	}
	// Turning auto-hide back on after previously hidden/unhidden state works cleanly.
	s.ScrollbarAutoHide(false)
	s.ScrollbarAutoHide(true)
	e.HandleScrollDelta(scr.X+20, scr.Y+20, 0, -20)
	tt.Advance(idle + 50*time.Millisecond)
	if scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("re-enabling ScrollbarAutoHide(true) failed to hide after idle")
	}
}

func TestSmoothScrollRealClockPumpSettlesAndStops(t *testing.T) {
	var s *Node
	tt := NewTester(func() {
		s = Scroll().Width(120).Height(80).Children(func() { Column().Height(500) })
	}, 160, 120)
	defer tt.Engine().Close()
	e := tt.Engine()
	tt.Scene()
	if e.clock != nil {
		t.Fatal("manual clock unexpectedly enabled before SetClock")
	}
	s.ScrollToSmooth(150)
	if e.scrollMotion == nil || e.scrollMotion.timer == nil {
		t.Fatal("real-clock ScrollToSmooth did not start a frame timer")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (s.ScrollOffset() != 150 || e.smoothScrollPumpActive()) {
		time.Sleep(8 * time.Millisecond)
		tt.Pump()
	}
	if s.ScrollOffset() != 150 || e.activeSmoothScrollCount() != 0 || e.smoothScrollPumpActive() {
		t.Fatalf("real-clock smooth scroll did not settle/stop pump: offset=%v active=%d pump=%v",
			s.ScrollOffset(), e.activeSmoothScrollCount(), e.smoothScrollPumpActive())
	}
}

func TestScrollbarKeyboardRevealOnListAndTable(t *testing.T) {
	const idle = 800 * time.Millisecond
	rows := make([]string, 60)
	for i := range rows {
		rows[i] = "row-" + strconv.Itoa(i)
	}
	cols := []TableColumn[tableRowItem]{{Title: "A", Weight: 1, Value: func(r tableRowItem) string { return strconv.Itoa(r.ID) }}}
	titems := make([]tableRowItem, 60)
	for i := range titems {
		titems[i] = tableRowItem{ID: i + 1, Name: "t", Score: i}
	}
	var ln, tn *Node
	tt := NewTester(func() {
		Column().Children(func() {
			ln = List(rows, func(s string) string { return s }, func(r ListRow[string]) {
				Text(r.Item()).Height(24)
			}).RowHeight(24).Height(120).Width(200).Key("lst")
			tn = Table(cols, titems, func(r tableRowItem) int { return r.ID }, NewSignal(-1)).RowHeight(24).Height(120).Width(240).Key("tbl")
		})
	}, 300, 280)
	defer tt.Engine().Close()
	e := tt.Engine()
	tt.SetClock(time.Unix(4000, 0))
	tt.Scene()

	hideViaWheel := func(n *Node) {
		b := n.Bounds()
		e.HandleScrollDelta(b.X+10, b.Y+10, 0, 24)
		tt.Advance(idle + 50*time.Millisecond)
		if !scrollbarHidden(n) || scrollbarThumbPainted(tt, n, Vertical) {
			t.Fatal("precondition failed: scrollbar not hidden after wheel + idle timeout")
		}
	}

	// 1. Plain List keyboard End/Home reveals a hidden scrollbar and re-arms hide timer.
	ln.RequestFocus()
	hideViaWheel(ln)
	tt.Press("End")
	if scrollbarHidden(ln) || !scrollbarThumbPainted(tt, ln, Vertical) {
		t.Fatal("keyboard End reveal did not wake hidden List scrollbar")
	}
	// Fresh idle timer was re-armed: still visible before deadline, hides after it.
	tt.Advance(idle - 50*time.Millisecond)
	if scrollbarHidden(ln) {
		t.Fatal("keyboard reveal timer expired too early (was not re-armed)")
	}
	tt.Advance(100 * time.Millisecond)
	if !scrollbarHidden(ln) {
		t.Fatal("List scrollbar did not hide again after fresh idle window")
	}
	// Home scrolling back to top also reveals.
	tt.Press("Home")
	if scrollbarHidden(ln) || !scrollbarThumbPainted(tt, ln, Vertical) {
		t.Fatal("keyboard Home reveal did not wake hidden List scrollbar")
	}

	// 2. Table inner List keyboard reveal shares the same listState path.
	tList := innerListOf(tn)
	if tList == nil {
		t.Fatal("Table inner List missing")
	}
	tList.RequestFocus()
	hideViaWheel(tList)
	tt.Press("End")
	if scrollbarHidden(tList) || !scrollbarThumbPainted(tt, tList, Vertical) {
		t.Fatal("Table keyboard End reveal did not wake hidden scrollbar")
	}
}

func TestScrollbarHoverRevealHoldAndLeaveHide(t *testing.T) {
	const idle = 800 * time.Millisecond
	var s *Node
	tt := NewTester(func() {
		s = Scroll().Width(140).Height(120).Children(func() { Column().Height(500) }).Key("hover-s")
	}, 200, 160)
	defer tt.Engine().Close()
	e := tt.Engine()
	tt.SetClock(time.Unix(5000, 0))
	tt.Scene()

	// Hide scrollbar via wheel + idle timeout.
	scr := s.Bounds()
	e.HandleScrollDelta(scr.X+20, scr.Y+20, 0, 40)
	tt.Advance(idle + 50*time.Millisecond)
	if !scrollbarHidden(s) || scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("scrollbar should be hidden after wheel idle timeout")
	}

	// Hover over track strip reveals without moving scroll offset.
	g, ok := scrollbarGeometryFor(s, Vertical)
	if !ok {
		t.Fatal("missing scrollbar geometry for overflowing Scroll")
	}
	tx := g.track.X + g.track.W/2
	ty := g.track.Y + g.track.H*0.4
	offBefore := s.ScrollOffset()
	e.HandleMouseMove(tx, ty)
	if scrollbarHidden(s) || !scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("hovering hidden scrollbar track did not reveal it")
	}
	if s.ScrollOffset() != offBefore {
		t.Fatalf("hover reveal changed scroll offset: %v -> %v", offBefore, s.ScrollOffset())
	}

	// Stationary pointer over track keeps bar visible past multiple idle windows.
	tt.Advance(idle + 200*time.Millisecond)
	if scrollbarHidden(s) {
		t.Fatal("scrollbar hid while pointer remained parked over its track")
	}

	// Move pointer off the track (still inside viewport) -> hides after next idle window.
	e.HandleMouseMove(scr.X+20, scr.Y+20)
	tt.Advance(idle + 50*time.Millisecond)
	if !scrollbarHidden(s) || scrollbarThumbPainted(tt, s, Vertical) {
		t.Fatal("scrollbar did not hide after pointer left track and idle window elapsed")
	}

	// Hover track to reveal, then leave window entirely (HandleMouseLeave) -> hides after idle.
	g, _ = scrollbarGeometryFor(s, Vertical)
	e.HandleMouseMove(g.track.X+g.track.W/2, g.track.Y+g.track.H*0.3)
	if scrollbarHidden(s) {
		t.Fatal("expected track hover to re-reveal scrollbar")
	}
	e.HandleMouseLeave()
	tt.Advance(idle + 50*time.Millisecond)
	if !scrollbarHidden(s) {
		t.Fatal("scrollbar stayed visible after pointer left window (pointerInside not cleared)")
	}
}
