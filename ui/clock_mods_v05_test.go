package ui

import (
	"reflect"
	"testing"
	"time"
)

func TestManualClockTimerFrameAndCloseLifecycle(t *testing.T) {
	tt := NewTester(func() { Button("ok") }, 200, 100)
	defer tt.Engine().Close()
	e := tt.Engine()
	t0 := time.Unix(5000, 0)
	tt.SetClock(t0)
	if !tt.ClockNow().Equal(t0) || !e.now().Equal(t0) {
		t.Fatalf("SetClock not reflected in ClockNow/e.now: %v %v", tt.ClockNow(), e.now())
	}

	var order []string
	// Same fire time orders by registration sequence ID.
	e.scheduleClockAfter(100*time.Millisecond, func() { order = append(order, "B100") })
	e.scheduleClockAfter(100*time.Millisecond, func() { order = append(order, "A100") }) // registered after -> ID higher
	e.scheduleClockAfter(50*time.Millisecond, func() { order = append(order, "early50") })
	cancelled := e.scheduleClockAfter(60*time.Millisecond, func() { order = append(order, "SHOULD_NOT_RUN") })
	cancelled()
	cancelled() // idempotent cancel

	repeatRuns := 0
	cancelEvery := e.scheduleClockEvery(1*time.Second, func() { repeatRuns++ })
	// Two frame callbacks queue: only run on Advance, then cleared.
	frames := 0
	e.queueClockFrame(func() { frames++ })
	e.queueClockFrame(func() { frames++ })

	tt.Advance(49 * time.Millisecond)
	if len(order) != 0 || frames != 2 {
		t.Fatalf("Advance(49ms) ran timer tasks too early or frames count wrong: order=%v frames=%d", order, frames)
	}
	tt.Advance(1 * time.Millisecond) // now 50ms -> early50 timer fires (frames already drained)
	if !reflect.DeepEqual(order, []string{"early50"}) || frames != 2 {
		t.Fatalf("at 50ms: order=%v frames=%d, want [early50] frames=2", order, frames)
	}
	// Frame queue drained: another Advance must not run frame callbacks again.
	tt.Advance(50 * time.Millisecond) // now 100ms -> B100 then A100 by registration order (equal `at` tie-break by seq)
	if !reflect.DeepEqual(order, []string{"early50", "B100", "A100"}) {
		t.Fatalf("100ms order = %v, want [early50 B100 A100]", order)
	}
	if frames != 2 {
		t.Fatalf("frame callbacks ran more than once: frames=%d", frames)
	}

	// Repeating timer fires once per due interval in virtual time.
	tt.Advance(3 * time.Second)
	if repeatRuns != 3 {
		t.Fatalf("every(1s) after Advance(3s) ran %d times, want 3", repeatRuns)
	}
	cancelEvery()
	tt.Advance(3 * time.Second)
	if repeatRuns != 3 {
		t.Fatalf("cancelled repeating timer kept firing: runs=%d", repeatRuns)
	}

	// Scheduled task does not run without Advance (no wall-clock sleep timers).
	surprise := 0
	e.scheduleClockAfter(50*time.Millisecond, func() { surprise++ })
	if surprise != 0 {
		t.Fatal("timer ran inline on schedule")
	}
	// Close clears pending clock tasks.
	tt.Engine().Close()
	tt.Advance(time.Second)
	if surprise != 0 {
		t.Fatal("pending clock timer ran after Engine.Close")
	}
}

func TestHandleModifiersDownUpBubbleAndHeldState(t *testing.T) {
	type evRec struct {
		key  string
		mods Modifiers
	}
	var events []evRec
	tt := NewTester(func() {
		Column().Children(func() {
			TextInput(NewSignal("abcdef")).Key("ti").Width(220).Height(30)
			Column().Width(80).Height(24).Key("kb").Focusable(true).OnKey(func(ev KeyEvent) bool {
				events = append(events, evRec{ev.Key, ev.Mods})
				return false
			})
		})
	}, 300, 120)
	defer tt.Engine().Close()
	tt.Press("Tab")
	tt.Press("Tab") // focus kb box (check focused)
	fk := tt.FocusedKey()
	if fk != "kb" {
		// Focus kb directly via click on its bounds.
		n := tt.FindKey("kb")
		if n != nil {
			b := n.Bounds()
			tt.Click(b.X+b.W/2, b.Y+b.H/2)
		}
	}

	tt.HoldModifiers(ModShift)
	if len(events) == 0 || events[0].key != "Shift" || events[0].mods&ModShift == 0 {
		t.Fatalf("HoldModifiers did not emit Shift down KeyEvent: %+v", events)
	}
	// Subsequent Press without explicit mods carries held Shift to OnKey bubble.
	events = nil
	tt.PressWithMods("x", 0)
	// "x" with Shift held -> ev.Mods has ModShift via merge.
	sawShiftX := false
	for _, e := range events {
		if e.key == "" && e.mods&ModShift != 0 {
			sawShiftX = true
		}
	}
	if !sawShiftX {
		t.Fatalf("held Shift did not merge into subsequent key event: %+v", events)
	}

	// Hold Alt additionally then release only Alt -> Shift remains held, emits Alt up and no Shift up.
	tt.HoldModifiers(ModAlt)
	events = nil
	tt.ReleaseModifiers(ModAlt)
	for _, e := range events {
		if e.key == "Shift" {
			t.Fatalf("releasing Alt emitted Shift up event: %+v", events)
		}
	}
	// Release all: Shift up emitted and subsequent events have Mods==0.
	events = nil
	tt.ReleaseModifiers()
	foundShiftUp := false
	for _, e := range events {
		if e.key == "Shift" && e.mods&ModShift == 0 {
			foundShiftUp = true
		}
	}
	if !foundShiftUp {
		t.Fatalf("ReleaseModifiers() did not emit Shift up (bit clear): %+v", events)
	}
	events = nil
	tt.PressWithMods("x", 0)
	for _, e := range events {
		if e.mods != 0 {
			t.Fatalf("after ReleaseModifiers event still has mods: %+v", e)
		}
	}

	// Focus loss clears held modifiers silently without stuck Shift.
	tt.HoldModifiers(ModShift)
	tt.Engine().HandleFocusLoss()
	events = nil
	tt.PressWithMods("z", 0)
	for _, e := range events {
		if e.mods != 0 {
			t.Fatalf("held Shift leaked across HandleFocusLoss: %+v", e)
		}
	}
}

func TestHoldShiftClickSelectsTextViaEngineMerge(t *testing.T) {
	val := NewSignal("hello world")
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			TextInput(val).Key("in").Width(220).Height(30).Pad(0)
		})
	}, 300, 80)
	defer tt.Engine().Close()
	n := tt.FindKey("in")
	tt.ClickKey("in")
	// Place caret at start with Home.
	tt.Press("Home")
	cr := n.contentRect()
	// Measure character width in heuristic (14*0.52 ~ 7.28). Point near char 5 (after "hello" x ~ 5*7.28 = 36.4 -> click at 37 -> nearest boundary 5).
	tt.HoldModifiers(ModShift)
	tt.Click(cr.X+37, cr.Y+cr.H/2)
	tt.ReleaseModifiers()
	_, c, a, _, _ := tt.Engine().FocusedTextState()
	start, end := min(a, c), max(a, c)
	if start != 0 || string([]rune(val.Peek())[start:end]) != "hello" {
		t.Fatalf("plain Click while HoldModifiers(ModShift) did not extend selection from 0: [start,end)=[%d,%d) text=%q caret=%d anchor=%d", start, end, string([]rune(val.Peek())[start:end]), c, a)
	}
}
