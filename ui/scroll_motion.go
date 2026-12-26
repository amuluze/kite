package ui

import (
	"time"
)

const (
	scrollbarIdleDelay        = 800 * time.Millisecond
	smoothScrollDuration      = 220 * time.Millisecond
	smoothScrollFrameInterval = 16 * time.Millisecond
)

type smoothAxisState struct {
	active   bool
	start    time.Time
	dur      time.Duration
	from, to float64
}

type scrollbarHideTimer struct {
	cancel func()
	done   bool
}

type scrollChromeState struct {
	autoHideOff bool
	hidden      bool
	hideTok     *scrollbarHideTimer
	anim        [2]smoothAxisState // 0 = Vertical, 1 = Horizontal
	tracked     bool
}

func (n *Node) ensureScrollFx() *scrollChromeState {
	if n.scrollFx == nil {
		n.scrollFx = &scrollChromeState{}
	}
	return n.scrollFx
}

type engineScrollMotion struct {
	nodes        []*Node // nodes with at least one active smooth axis
	timer        *time.Timer
	clockFrame   bool
	hideTimerCnt int
}

func (e *Engine) ensureScrollMotion() *engineScrollMotion {
	if e.scrollMotion == nil {
		e.scrollMotion = &engineScrollMotion{}
	}
	return e.scrollMotion
}

// ScrollbarAutoHide configures idle auto-hide for a Scroll/HorizontalScroll
// container's overlay scrollbars (enabled by default). When enabled, scrolling
// activity, keyboard selection reveal or hovering the scrollbar track reveals
// the bars and hides them after ~800ms without further activity (active thumb
// drags and pointers parked over the track keep them visible);
// ScrollbarAutoHide(false) keeps them permanently visible. Non-Scroll nodes
// ignore it. Included in the G8 stable API baseline (main G8 917).
func (n *Node) ScrollbarAutoHide(on ...bool) *Node {
	if n == nil || n.kind != kindScroll {
		return n
	}
	b := true
	if len(on) > 0 {
		b = on[0]
	}
	fx := n.ensureScrollFx()
	fx.autoHideOff = !b
	if !b {
		if n.engine != nil {
			n.engine.cancelScrollHideTimer(n)
		}
		if fx.hidden {
			fx.hidden = false
			if n.engine != nil {
				n.engine.invalidateNow()
			}
		}
	}
	return n
}

// Experimental: duration (220ms) and curve are part of the initial contract.
//
// ScrollToSmooth smoothly animates a vertical Scroll container's vertical
// offset to target (clamped to [0, scrollMax]) over ~220ms with easeOutCubic,
// easing from the current on-screen offset on mid-flight retargets. Unlike
// ScrollTo (which jumps immediately and stays unchanged), ScrollToSmooth
// suppresses trailing trackpad momentum just like ScrollTo. When Reduce Motion
// is enabled it applies immediately without starting any timer or frame pump;
// enabling Reduce Motion mid-animation snaps to the target and stops the pump.
// User wheel scrolling, scrollbar dragging, or immediate ScrollTo/ScrollToX
// cancels an in-flight smooth scroll. Once settled or cancelled no timer or
// frame pump remains active. Safe on nil, non-Scroll, or detached nodes.
func (n *Node) ScrollToSmooth(offset float64) *Node {
	if n == nil || n.kind != kindScroll {
		return n
	}
	return n.startSmoothScrollAxis(Vertical, offset)
}

// Experimental: duration (220ms) and curve are part of the initial contract.
//
// ScrollToXSmooth smoothly animates the horizontal offset of a horizontal
// Scroll container (dir == Horizontal) or horizontal Tabs strip. Vertical
// Scroll containers and TextArea ignore it. Timing, Reduce Motion, momentum
// suppression and interruption rules match ScrollToSmooth.
func (n *Node) ScrollToXSmooth(offset float64) *Node {
	if n == nil {
		return n
	}
	if n.kind == kindScroll {
		if n.dir != Horizontal {
			return n
		}
	} else if n.kind != kindTabs {
		return n
	}
	return n.startSmoothScrollAxis(Horizontal, offset)
}

func (n *Node) startSmoothScrollAxis(axis Direction, target float64) *Node {
	e := n.engine
	if e != nil {
		prevCtx := e.enterEngineContext()
		defer prevCtx.restore()
		e.DrainPosted()
		e.ensureLayout()
	}
	idx := 0
	cur, maxOff := n.scrollY, n.scrollMax
	if axis == Horizontal {
		idx = 1
		cur, maxOff = n.scrollX, n.scrollXMax
	}
	target = clamp(target, 0, max(maxOff, 0))

	// Only one axis smooth-animates per node at a time.
	if e != nil {
		otherIdx := 1 - idx
		e.cancelSmoothAxis(n, otherIdx)
	}

	fx := n.ensureScrollFx()
	immediate := target == cur
	if e != nil {
		immediate = immediate || e.ReduceMotion()
	}
	if axis == Vertical {
		n.scrollFollow = false
		n.textRevealCaret = false
	} else {
		n.textRevealCaret = false
	}
	if immediate {
		if e != nil {
			e.cancelSmoothAxis(n, idx)
		}
		fx.anim[idx].active = false
		if axis == Vertical {
			n.scrollY = target
		} else {
			n.scrollX = target
		}
		if e != nil {
			e.markProgrammaticScroll()
			e.markNodeLayout(n, false)
			scrollbarActivity(n, scrollbarIdleDelay)
			e.invalidateNow()
		}
		return n
	}
	if e == nil || e.closed.Load() {
		return n
	}
	fx.anim[idx] = smoothAxisState{
		active: true,
		start:  e.now(),
		dur:    smoothScrollDuration,
		from:   cur,
		to:     target,
	}
	if !fx.tracked {
		fx.tracked = true
		sm := e.ensureScrollMotion()
		sm.nodes = append(sm.nodes, n)
	}
	e.markProgrammaticScroll()
	scrollbarActivity(n, smoothScrollDuration+scrollbarIdleDelay)
	e.ensureSmoothPump()
	e.markNodeLayout(n, false)
	e.invalidateNow()
	return n
}

// scrollbarActivity wakes a Scroll container's hidden overlay scrollbar and
// (re)arms a single idle-hide timer to fire after hold. Scroll containers with
// ScrollbarAutoHide(false) stay visible and never allocate hide timers.
func scrollbarActivity(n *Node, hold time.Duration) {
	if n == nil || n.kind != kindScroll || n.engine == nil {
		return
	}
	e := n.engine
	if e.closed.Load() {
		return
	}
	fx := n.ensureScrollFx()
	if fx.autoHideOff {
		e.cancelScrollHideTimer(n)
		if fx.hidden {
			fx.hidden = false
			e.invalidateNow()
		}
		return
	}
	wasHidden := fx.hidden
	fx.hidden = false
	if wasHidden {
		e.invalidateNow()
	}
	e.armScrollHideTimer(n, hold)
}

func scrollbarHidden(n *Node) bool {
	return n != nil && n.scrollFx != nil && n.scrollFx.hidden
}

// revealScrollbarAtPoint reveals Scroll container overlay bars whose track
// strip is under view point (x, y), without changing any scroll offset.
func (e *Engine) revealScrollbarAtPoint(x, y float64) {
	if e == nil || e.closed.Load() {
		return
	}
	chain := scrollChainAt(e.root, x, y)
	for _, sc := range chain {
		if sc.kind != kindScroll {
			continue
		}
		lx, ly := e.viewPointToLocal(sc, x, y)
		for _, ax := range [2]Direction{Vertical, Horizontal} {
			g, ok := scrollbarGeometryFor(sc, ax)
			if ok && g.track.Contains(lx, ly) {
				scrollbarActivity(sc, scrollbarIdleDelay)
				break
			}
		}
	}
}

// pointerOverScrollbarTrack reports whether the tracked pointer position is
// currently inside one of n's scrollable-axis track rectangles.
func (e *Engine) pointerOverScrollbarTrack(n *Node) bool {
	if e == nil || n == nil || n.kind != kindScroll || !e.pointerInside {
		return false
	}
	lx, ly := e.viewPointToLocal(n, e.pointerX, e.pointerY)
	for _, ax := range [2]Direction{Vertical, Horizontal} {
		g, ok := scrollbarGeometryFor(n, ax)
		if ok && g.track.Contains(lx, ly) {
			return true
		}
	}
	return false
}

func (e *Engine) armScrollHideTimer(n *Node, delay time.Duration) {
	if e == nil || e.closed.Load() || n == nil || n.scrollFx == nil {
		return
	}
	e.cancelScrollHideTimer(n)
	if delay < 0 {
		delay = 0
	}
	sm := e.ensureScrollMotion()
	tok := &scrollbarHideTimer{}
	n.scrollFx.hideTok = tok
	sm.hideTimerCnt++
	tok.cancel = e.scheduleUIDelay(delay, func() {
		e.onScrollHideTimerFired(n, tok)
	})
}

func (e *Engine) cancelScrollHideTimer(n *Node) {
	if e == nil || n == nil || n.scrollFx == nil || n.scrollFx.hideTok == nil {
		return
	}
	tok := n.scrollFx.hideTok
	n.scrollFx.hideTok = nil
	if !tok.done {
		tok.done = true
		if tok.cancel != nil {
			tok.cancel()
			tok.cancel = nil
		}
		if e.scrollMotion != nil && e.scrollMotion.hideTimerCnt > 0 {
			e.scrollMotion.hideTimerCnt--
		}
	}
}

func (e *Engine) onScrollHideTimerFired(n *Node, tok *scrollbarHideTimer) {
	if e == nil || tok == nil || tok.done {
		return
	}
	tok.done = true
	tok.cancel = nil
	if e.scrollMotion != nil && e.scrollMotion.hideTimerCnt > 0 {
		e.scrollMotion.hideTimerCnt--
	}
	if n == nil || n.scrollFx == nil || n.scrollFx.hideTok != tok {
		return
	}
	n.scrollFx.hideTok = nil
	if n.detached || e.closed.Load() || n.scrollFx.autoHideOff {
		return
	}
	if e.scrollDrag == n {
		// Keep chrome visible while the user is actively dragging it.
		e.armScrollHideTimer(n, scrollbarIdleDelay)
		return
	}
	if e.pointerOverScrollbarTrack(n) {
		// Keep chrome visible while the pointer hovers over its track.
		e.armScrollHideTimer(n, scrollbarIdleDelay)
		return
	}
	n.scrollFx.hidden = true
	n.paintChanged()
	e.invalidateNow()
}

func (e *Engine) scrollHideTimerCount() int {
	if e == nil || e.scrollMotion == nil {
		return 0
	}
	return e.scrollMotion.hideTimerCnt
}

func (e *Engine) ensureSmoothPump() {
	if e == nil || e.closed.Load() {
		return
	}
	sm := e.ensureScrollMotion()
	if len(sm.nodes) == 0 {
		e.stopSmoothTimer()
		return
	}
	if e.clock != nil {
		if !sm.clockFrame {
			sm.clockFrame = true
			e.queueClockFrame(func() {
				sm.clockFrame = false
				if e.closed.Load() {
					return
				}
				e.stepSmoothScrolls(e.now())
			})
		}
		return
	}
	if sm.timer == nil {
		sm.timer = time.AfterFunc(smoothScrollFrameInterval, func() {
			e.Post(func() {
				if e.scrollMotion != nil {
					e.scrollMotion.timer = nil
				}
				if e.closed.Load() {
					return
				}
				e.stepSmoothScrolls(e.now())
			})
		})
	}
}

func (e *Engine) stopSmoothTimer() {
	if e == nil || e.scrollMotion == nil {
		return
	}
	if e.scrollMotion.timer != nil {
		e.scrollMotion.timer.Stop()
		e.scrollMotion.timer = nil
	}
}

func (e *Engine) stepSmoothScrolls(now time.Time) {
	if e == nil || e.scrollMotion == nil {
		return
	}
	sm := e.scrollMotion
	if e.closed.Load() {
		sm.nodes = nil
		e.stopSmoothTimer()
		return
	}
	kept := sm.nodes[:0]
	anyChanged := false
	for _, n := range sm.nodes {
		if n == nil || n.detached || n.scrollFx == nil {
			if n != nil && n.scrollFx != nil {
				n.scrollFx.anim[0].active = false
				n.scrollFx.anim[1].active = false
				n.scrollFx.tracked = false
			}
			continue
		}
		fx := n.scrollFx
		nodeChanged := false
		for idx := range 2 {
			an := &fx.anim[idx]
			if !an.active {
				continue
			}
			axis := Vertical
			if idx == 1 {
				axis = Horizontal
			}
			t := 1.0
			if an.dur > 0 {
				t = float64(now.Sub(an.start)) / float64(an.dur)
			}
			var val float64
			if t >= 1 {
				val = an.to
				an.active = false
			} else {
				if t < 0 {
					t = 0
				}
				val = an.from + (an.to-an.from)*easeOutCubic(t)
			}
			maxOff := n.scrollMax
			if axis == Horizontal {
				maxOff = n.scrollXMax
			}
			val = clamp(val, 0, max(maxOff, 0))
			if axis == Vertical {
				if n.scrollY != val {
					n.scrollY = val
					nodeChanged = true
				}
			} else if n.scrollX != val {
				n.scrollX = val
				nodeChanged = true
			}
		}
		if fx.anim[0].active || fx.anim[1].active {
			kept = append(kept, n)
		} else {
			fx.tracked = false
		}
		if nodeChanged {
			e.markNodeLayout(n, false)
			anyChanged = true
		}
	}
	// Zero out stale tail pointers before reslicing.
	for i := len(kept); i < len(sm.nodes); i++ {
		sm.nodes[i] = nil
	}
	sm.nodes = kept
	if anyChanged {
		e.invalidateNow()
	}
	if len(sm.nodes) > 0 {
		e.ensureSmoothPump()
	} else {
		e.stopSmoothTimer()
	}
}

func (e *Engine) cancelSmoothAxis(n *Node, idx int) {
	if e == nil || n == nil || n.scrollFx == nil {
		return
	}
	fx := n.scrollFx
	fx.anim[idx].active = false
	if !fx.anim[0].active && !fx.anim[1].active {
		fx.tracked = false
	}
	e.compactSmoothNodes()
}

func (e *Engine) cancelSmoothScrollForNode(n *Node) {
	if e == nil || n == nil || n.scrollFx == nil {
		return
	}
	fx := n.scrollFx
	fx.anim[0].active = false
	fx.anim[1].active = false
	fx.tracked = false
	e.compactSmoothNodes()
}

func (e *Engine) compactSmoothNodes() {
	if e == nil || e.scrollMotion == nil {
		return
	}
	sm := e.scrollMotion
	kept := sm.nodes[:0]
	for _, n := range sm.nodes {
		if n != nil && !n.detached && n.scrollFx != nil && (n.scrollFx.anim[0].active || n.scrollFx.anim[1].active) {
			kept = append(kept, n)
		}
	}
	for i := len(kept); i < len(sm.nodes); i++ {
		sm.nodes[i] = nil
	}
	sm.nodes = kept
	if len(sm.nodes) == 0 {
		e.stopSmoothTimer()
		sm.clockFrame = false
	}
}

// snapAllSmoothScrollsToTarget finishes every active smooth scroll immediately
// at its target offset (used when Reduce Motion is enabled mid-animation).
func (e *Engine) snapAllSmoothScrollsToTarget() {
	if e == nil || e.scrollMotion == nil || len(e.scrollMotion.nodes) == 0 {
		return
	}
	sm := e.scrollMotion
	for _, n := range sm.nodes {
		if n == nil || n.scrollFx == nil {
			continue
		}
		fx := n.scrollFx
		for idx := range 2 {
			an := &fx.anim[idx]
			if !an.active {
				continue
			}
			an.active = false
			if idx == 0 {
				n.scrollY = clamp(an.to, 0, max(n.scrollMax, 0))
			} else {
				n.scrollX = clamp(an.to, 0, max(n.scrollXMax, 0))
			}
		}
		fx.tracked = false
		if !n.detached {
			e.markNodeLayout(n, false)
		}
	}
	sm.nodes = nil
	e.stopSmoothTimer()
	sm.clockFrame = false
	e.invalidateNow()
}

func (e *Engine) stopScrollMotionOnClose() {
	if e == nil || e.scrollMotion == nil {
		return
	}
	for _, n := range e.scrollMotion.nodes {
		if n != nil && n.scrollFx != nil {
			n.scrollFx.anim[0].active = false
			n.scrollFx.anim[1].active = false
			n.scrollFx.tracked = false
		}
	}
	e.stopSmoothTimer()
	e.scrollMotion.nodes = nil
	e.scrollMotion.clockFrame = false
	e.scrollMotion.hideTimerCnt = 0
}

// activeSmoothScrollCount returns the number of axis animations currently in
// flight across this engine (0 when settled).
func (e *Engine) activeSmoothScrollCount() int {
	if e == nil || e.scrollMotion == nil {
		return 0
	}
	count := 0
	for _, n := range e.scrollMotion.nodes {
		if n == nil || n.scrollFx == nil {
			continue
		}
		for idx := range 2 {
			if n.scrollFx.anim[idx].active {
				count++
			}
		}
	}
	return count
}

func (e *Engine) smoothScrollPumpActive() bool {
	if e == nil || e.scrollMotion == nil {
		return false
	}
	return e.scrollMotion.timer != nil || e.scrollMotion.clockFrame
}
