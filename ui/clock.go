package ui

import "time"

// manualClock is an Engine's optional virtual clock with a deterministic timer
// and frame-callback queue. No real time.Timer or wall-clock goroutine is ever
// created for these tasks: they only fire when Tester.Advance advances now.
type manualClock struct {
	now    time.Time
	nextID uint64
	tasks  []*clockTask
	frames []func()
}

type clockTask struct {
	id        uint64
	at        time.Time
	interval  time.Duration // >0 means repeating
	fn        func()
	cancelled bool
}

func (e *Engine) ensureManualClock() *manualClock {
	if e.clock == nil {
		c := &manualClock{now: time.Now(), nextID: 1}
		e.clock = c
		e.nowFn = func() time.Time { return c.now }
	}
	return e.clock
}

func (e *Engine) scheduleClockTask(d, interval time.Duration, fn func()) (cancel func()) {
	c := e.ensureManualClock()
	if d < 0 {
		d = 0
	}
	t := &clockTask{id: c.nextID, at: c.now.Add(d), interval: interval, fn: fn}
	c.nextID++
	c.tasks = append(c.tasks, t)
	return func() { t.cancelled = true }
}

func (e *Engine) scheduleClockAfter(d time.Duration, fn func()) (cancel func()) {
	return e.scheduleClockTask(d, 0, fn)
}

func (e *Engine) scheduleClockEvery(interval time.Duration, fn func()) (cancel func()) {
	if interval <= 0 {
		interval = time.Millisecond
	}
	return e.scheduleClockTask(interval, interval, fn)
}

func (e *Engine) queueClockFrame(fn func()) {
	if fn == nil {
		return
	}
	c := e.ensureManualClock()
	c.frames = append(c.frames, fn)
}

func (e *Engine) advanceManualClock(d time.Duration) {
	if d < 0 {
		d = 0
	}
	c := e.ensureManualClock()
	c.now = c.now.Add(d)
	target := c.now

	const maxClockFiresPerAdvance = 100000
	fires := 0
	for fires < maxClockFiresPerAdvance {
		var best *clockTask
		for _, t := range c.tasks {
			if t == nil || t.cancelled || t.fn == nil || t.at.After(target) {
				continue
			}
			if best == nil || t.at.Before(best.at) || (t.at.Equal(best.at) && t.id < best.id) {
				best = t
			}
		}
		if best == nil {
			break
		}
		fires++
		if best.interval > 0 {
			best.at = best.at.Add(best.interval)
		} else {
			best.cancelled = true // one-shot consumed (cancel flag reused as done flag)
		}
		best.fn()
	}

	// Compact completed/cancelled tasks so their closures can be GC'd.
	kept := c.tasks[:0]
	for _, t := range c.tasks {
		if t != nil && !t.cancelled && t.fn != nil {
			kept = append(kept, t)
		}
	}
	for i := len(kept); i < len(c.tasks); i++ {
		c.tasks[i] = nil
	}
	c.tasks = kept

	// Drain frame callbacks registered before this Advance; callbacks that
	// queue new frames run on the next Advance.
	if len(c.frames) > 0 {
		frames := append([]func(){}, c.frames...)
		for i := range c.frames {
			c.frames[i] = nil
		}
		c.frames = c.frames[:0]
		for _, fn := range frames {
			if fn != nil {
				fn()
			}
		}
	}
}

func (e *Engine) clearManualClock() {
	if e.clock == nil {
		return
	}
	c := e.clock
	for i, t := range c.tasks {
		if t != nil {
			t.cancelled = true
			t.fn = nil
			c.tasks[i] = nil
		}
	}
	c.tasks = nil
	for i := range c.frames {
		c.frames[i] = nil
	}
	c.frames = nil
}

// HandleModifiers updates the Engine's held keyboard modifier flags and
// delivers modifier down/up KeyEvents for each changed bit (in fixed order
// Shift, Control, Alt, Command) to OnKey bubble handlers starting at the focused
// node (or root when nothing is focused). Convention: ev.Key is one of
// "Shift", "Control", "Alt", "Command"; a down event's ev.Mods contains that
// modifier bit, and an up event's ev.Mods does NOT contain it (ev.Mods is the
// post-transition held state). Subsequent HandleKey and HandleMouseDownWithMods
// merge e's held modifiers with the event's explicit Mods.
func (e *Engine) HandleModifiers(mods Modifiers) {
	if e == nil || e.closed.Load() {
		return
	}
	prev := e.heldMods
	e.heldMods = mods
	changed := prev ^ mods
	if changed == 0 {
		return
	}
	target := e.focused
	if target == nil || target.detached {
		target = e.root
	}
	entries := []struct {
		bit Modifiers
		key string
	}{
		{ModShift, "Shift"},
		{ModCtrl, "Control"},
		{ModAlt, "Alt"},
		{ModCmd, "Command"},
	}
	for _, en := range entries {
		if changed&en.bit != 0 {
			e.bubbleKey(target, KeyEvent{Key: en.key, Mods: mods})
		}
	}
	e.invalidateNow()
}
