package ui

// SetExternalFrameClockHandler enables or disables an external display-clock
// driver (such as a native vsync display link) for transitions and smooth scroll
// animations. When fn is non-nil on a real-clock engine, the engine stops creating
// its internal ~16ms AfterFunc timers for transitions and smooth scrolls and calls
// fn(active) on the UI thread whenever the set of active animations transitions
// between active (true) and settled (false). The handler must only start or stop
// the external clock and should never call back into engine state synchronously;
// frames advance only when TickExternalFrame is called.
//
// Passing nil disables external clock mode and restores the engine's internal
// timer pumps for any animations still in flight (calling fn(false) first if a
// demand was active). Engines with a virtual clock (e.g. NewTester) ignore external
// frame clock mode and keep their deterministic manual-clock frame queue.
func (e *Engine) SetExternalFrameClockHandler(fn func(active bool)) {
	if e == nil || e.closed.Load() {
		return
	}
	if fn != nil {
		if e.clock != nil {
			return
		}
		e.stopTransitionTimer()
		e.stopSmoothTimer()
		e.externalFrameClock = true
		e.frameClockHandler = fn
		e.frameClockDemand = false
		e.syncFrameClockDemand()
		return
	}
	if !e.externalFrameClock && e.frameClockHandler == nil {
		return
	}
	old := e.frameClockHandler
	wasActive := e.frameClockDemand
	e.externalFrameClock = false
	e.frameClockHandler = nil
	e.frameClockDemand = false
	e.stopTransitionTimer()
	e.stopSmoothTimer()
	if old != nil && wasActive {
		old(false)
	}
	if e.transCtl != nil && e.countActiveTransitionChannels() > 0 {
		e.ensureTransitionPump()
	}
	if e.scrollMotion != nil && len(e.scrollMotion.nodes) > 0 && e.activeSmoothScrollCount() > 0 {
		e.ensureSmoothPump()
	}
}

// TickExternalFrame advances transitions and smooth scroll animations by one
// display-clock frame and returns whether animations remain active. Call it on
// the UI/main thread from an external clock started by SetExternalFrameClockHandler.
// It is a safe no-op returning false on nil/closed engines, virtual-clock engines,
// or when external frame clock mode is not enabled.
func (e *Engine) TickExternalFrame() (active bool) {
	if e == nil || e.closed.Load() || !e.externalFrameClock || e.clock != nil {
		return false
	}
	e.tickTransitions()
	e.stepSmoothScrolls(e.now())
	e.syncFrameClockDemand()
	if e.frameClockDemand || e.paintDirty {
		e.invalidateNow()
	}
	return e.frameClockDemand
}

func (e *Engine) frameClockActive() bool {
	if e == nil {
		return false
	}
	return e.countActiveTransitionChannels() > 0 || e.activeSmoothScrollCount() > 0
}

func (e *Engine) syncFrameClockDemand() {
	if e == nil || !e.externalFrameClock || e.frameClockHandler == nil || e.clock != nil || e.closed.Load() {
		return
	}
	active := e.frameClockActive()
	if active == e.frameClockDemand {
		return
	}
	e.frameClockDemand = active
	fn := e.frameClockHandler
	fn(active)
	if active && !e.closed.Load() {
		e.invalidateNow()
	}
}

// closeExternalFrameClock clears external clock state without invoking external
// callbacks; used by Close after e.closed has already been set true.
func (e *Engine) closeExternalFrameClock() {
	if e == nil {
		return
	}
	e.externalFrameClock = false
	e.frameClockHandler = nil
	e.frameClockDemand = false
	e.stopTransitionTimer()
	e.stopSmoothTimer()
}
