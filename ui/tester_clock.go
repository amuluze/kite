package ui

import (
	"runtime"
	"slices"
	"time"
)

// SetClock switches the Tester (and its Engine's now() clock source) to a
// manual virtual clock initialized at t. After SetClock, time-based behavior
// such as Select typeahead windows and clock timer/frame queues advance only
// via Advance (or explicit SetClock), never by real wall-clock time or
// time.Sleep. Re-calling SetClock resets current clock time while keeping
// already queued virtual timer tasks.
func (t *Tester) SetClock(tm time.Time) {
	if t == nil || t.e == nil {
		return
	}
	c := t.e.ensureManualClock()
	c.now = tm
	t.e.nowFn = func() time.Time { return c.now }
}

// ClockNow returns the Tester's current virtual clock time when SetClock or
// Advance has activated the manual clock; otherwise it returns the Engine's
// current clock source (time.Now by default).
func (t *Tester) ClockNow() time.Time {
	if t == nil || t.e == nil {
		return time.Time{}
	}
	if t.e.clock != nil {
		return t.e.clock.now
	}
	return t.e.now()
}

// Advance moves the manual virtual clock forward by d (negative d treated as 0)
// and synchronously fires all timer callbacks due within the new window in
// chronological (deadline, registration-order) order, then runs queued frame
// callbacks once and calls Pump to drain Post queues and rebuild the scene.
// No wall-clock sleeping occurs and no real timers are started.
func (t *Tester) Advance(d time.Duration) {
	if t == nil || t.e == nil {
		return
	}
	if !t.e.closed.Load() {
		t.e.advanceManualClock(d)
	}
	t.Pump()
}

// HoldModifiers holds keyboard modifier flags (ModShift, ModCtrl, ModAlt,
// ModCmd or combinations) on the Engine as if physical keys are held down,
// emitting modifier down KeyEvents for newly pressed bits. Subsequent key and
// mouse-down events merge these held bits into their Mods until ReleaseModifiers
// is called (or HandleFocusLoss clears them).
func (t *Tester) HoldModifiers(mods Modifiers) {
	if t == nil || t.e == nil {
		return
	}
	t.e.HandleModifiers(t.e.heldMods | mods)
}

// ReleaseModifiers releases held modifier flags. With no arguments it releases
// all held modifiers; when given flags it clears only the specified bits,
// emitting modifier up KeyEvents (whose KeyEvent.Mods omit the released bit).
func (t *Tester) ReleaseModifiers(mods ...Modifiers) {
	if t == nil || t.e == nil {
		return
	}
	next := t.e.heldMods
	if len(mods) == 0 {
		next = 0
	} else {
		for _, m := range mods {
			next &^= m
		}
	}
	t.e.HandleModifiers(next)
}

// AssertTexts reports whether the currently drawn text strings (t.Texts(), in
// scene order) exactly equal want. It performs no sleeping; pair with Pump or
// WaitFor when expecting asynchronous updates.
func (t *Tester) AssertTexts(want ...string) bool {
	if t == nil || t.e == nil {
		return len(want) == 0
	}
	return slices.Equal(t.Texts(), want)
}

// WaitFor deterministically waits for cond to become true using Pump + Advance
// cycles with NO time.Sleep and no wall-clock timer. It calls Pump and checks
// cond immediately; on each failed check it advances virtual clock time by
// step (default budget: 5s of virtual time, overridable via optional timeout[0])
// and yields via runtime.Gosched() so background goroutines can post results.
// step <= 0 is normalized to 1ms to guarantee forward progress. Returns true
// when cond holds, false once the virtual time budget is exhausted.
//
// Note: timeout is virtual clock time, not wall-clock time. The loop does not
// sleep, so background goroutines that do real I/O (such as spawning external
// subprocesses) may not finish before a small virtual budget is consumed; for
// subprocess or real I/O waits use a wall-clock deadline loop calling Pump().
func (t *Tester) WaitFor(cond func() bool, step time.Duration, timeout ...time.Duration) bool {
	if cond == nil || t == nil || t.e == nil {
		return false
	}
	if step <= 0 {
		step = time.Millisecond
	}
	budget := 5 * time.Second
	if len(timeout) > 0 && timeout[0] >= 0 {
		budget = timeout[0]
	}
	// Ensure a manual clock is active so Advance moves e.now() even when the
	// caller did not explicitly call SetClock first.
	if t.e.clock == nil {
		t.SetClock(t.e.now())
	}
	elapsed := time.Duration(0)
	for {
		t.Pump()
		if cond() {
			return true
		}
		if elapsed >= budget {
			return cond()
		}
		t.Advance(step)
		elapsed += step
		runtime.Gosched()
	}
}
