package ui

import "time"

// TransitionProp selects a paint-only property that Node.Transition animates.
// Geometry and layout-affecting properties (Width, Height, Padding, etc.) are
// deliberately excluded to avoid layout-thrash animations.
type TransitionProp uint8

const (
	// TransitionBackground animates a node's painted background color.
	TransitionBackground TransitionProp = iota
	// TransitionForeground animates a node's painted text/foreground color.
	TransitionForeground
	// TransitionBorderColor animates a node's painted border color.
	TransitionBorderColor
	// TransitionOpacity animates a node's group opacity alpha in [0, 1].
	TransitionOpacity
)

const (
	defaultTransitionDuration = 150 * time.Millisecond
	maxTransitionDuration     = 300 * time.Millisecond
	transitionFrameInterval   = 16 * time.Millisecond
)

// Transition configures short, paint-only state-change transitions on n.
// Changing Background, Foreground, Border color or Opacity afterward animates
// over duration using easeOutCubic, starting from the value currently displayed
// when the target changes (retargeting mid-flight never queues). duration <= 0
// uses 150ms; durations above 300ms are clamped to 300ms. Omitting props (or
// passing only invalid props) animates all four paint properties. Initial mount
// paints target values directly without animating in.
//
// Animations only run while n's Engine is alive and n is attached. Removing n
// via Show/detach, closing the Engine, or enabling Reduce Motion (SetReduceMotion
// or the macOS Reduce Motion setting on native windows) cancels active
// transitions immediately. When Reduce Motion is enabled target values apply at
// once and no frame timer or frame callback is started. Once all transitions
// finish the frame pump/timer stops and Engine no longer marks paint dirty.
func (n *Node) Transition(duration time.Duration, props ...TransitionProp) *Node {
	if n == nil {
		return n
	}
	if duration <= 0 {
		duration = defaultTransitionDuration
	} else if duration > maxTransitionDuration {
		duration = maxTransitionDuration
	}
	var mask uint8
	for _, p := range props {
		if p <= TransitionOpacity {
			mask |= 1 << uint8(p)
		}
	}
	if mask == 0 {
		mask = (1 << uint8(TransitionBackground)) | (1 << uint8(TransitionForeground)) |
			(1 << uint8(TransitionBorderColor)) | (1 << uint8(TransitionOpacity))
	}
	inter := n.ensureInter()
	created := inter.trans == nil
	if created {
		inter.trans = &nodeTransitionState{}
	}
	st := inter.trans
	st.cfgMask = mask
	st.duration = duration
	for p := TransitionBackground; p <= TransitionOpacity; p++ {
		ch := &st.channels[p]
		tc, ta := transitionTargetOf(n, p)
		ch.toC, ch.toA = tc, ta
		if mask&(1<<uint8(p)) == 0 {
			ch.active = false
			st.setOverride(p, false, Color{}, 0)
		}
	}
	if n.engine != nil {
		n.engine.registerTransitionNode(n)
	}
	n.paintChanged()
	return n
}

func (e *Engine) registerTransitionNode(n *Node) {
	if e == nil || n == nil || (n.inter != nil && n.inter.trans != nil && n.inter.trans.registered) {
		return
	}
	if e.transCtl == nil {
		e.transCtl = &transitionController{}
	}
	if n.inter == nil {
		n.ensureInter()
	}
	n.inter.trans.registered = true
	e.transCtl.nodes = append(e.transCtl.nodes, n)
}

// SetReduceMotion enables or disables Reduce Motion for this engine's
// transitions. When enabled, transition targets apply immediately with no
// interpolation and no frame timer is started. Native macOS windows sync this
// from NSWorkspace.accessibilityDisplayShouldReduceMotion automatically.
func (e *Engine) SetReduceMotion(enabled bool) {
	if e == nil {
		return
	}
	if enabled {
		e.snapAllSmoothScrollsToTarget()
	}
	if e.transCtl == nil {
		if !enabled {
			return
		}
		e.transCtl = &transitionController{reduceMotion: enabled}
		return
	}
	tc := e.transCtl
	tc.reduceMotion = enabled
	if enabled && tc.activeCount > 0 {
		for _, n := range tc.nodes {
			if n != nil && n.inter != nil && n.inter.trans != nil {
				st := n.inter.trans
				for p := TransitionBackground; p <= TransitionOpacity; p++ {
					st.channels[p].active = false
					st.channels[p].fromC = st.channels[p].toC
					st.channels[p].fromA = st.channels[p].toA
					st.setOverride(p, false, Color{}, 0)
				}
			}
		}
		tc.activeCount = 0
		e.stopTransitionTimer()
		e.paintDirty = true
	}
}

// ReduceMotion reports whether Reduce Motion is enabled for this engine.
func (e *Engine) ReduceMotion() bool {
	return e != nil && e.transCtl != nil && e.transCtl.reduceMotion
}

// ActiveTransitionCount returns the number of currently animating property
// channels across this engine (0 when idle). Useful for verifying that an
// idle window has no in-flight animations or active frame pumps.
func (e *Engine) ActiveTransitionCount() int {
	if e == nil || e.transCtl == nil {
		return 0
	}
	return e.transCtl.activeCount
}

func (e *Engine) transTimerActiveForTest() bool {
	return e != nil && e.transCtl != nil && e.transCtl.timer != nil
}

type channelTransition struct {
	active     bool
	start      time.Time
	dur        time.Duration
	fromC, toC Color
	fromA, toA float64
}

type nodeTransitionState struct {
	duration   time.Duration
	cfgMask    uint8
	registered bool
	channels   [4]channelTransition

	hasBG, hasFG, hasBorder, hasOpacity bool
	ovBG, ovFG, ovBorder                Color
	ovOpacity                           float64
}

func (st *nodeTransitionState) setOverride(p TransitionProp, on bool, c Color, alpha float64) {
	switch p {
	case TransitionBackground:
		st.hasBG = on
		if on {
			st.ovBG = c
		}
	case TransitionForeground:
		st.hasFG = on
		if on {
			st.ovFG = c
		}
	case TransitionBorderColor:
		st.hasBorder = on
		if on {
			st.ovBorder = c
		}
	case TransitionOpacity:
		st.hasOpacity = on
		if on {
			st.ovOpacity = alpha
		}
	}
}

func (n *Node) transitionColorOverride(p TransitionProp) (Color, bool) {
	if n == nil || n.inter == nil || n.inter.trans == nil {
		return Color{}, false
	}
	st := n.inter.trans
	switch p {
	case TransitionBackground:
		return st.ovBG, st.hasBG
	case TransitionForeground:
		return st.ovFG, st.hasFG
	case TransitionBorderColor:
		return st.ovBorder, st.hasBorder
	}
	return Color{}, false
}

func (n *Node) transitionOpacityOverride() (float64, bool) {
	if n == nil || n.inter == nil || n.inter.trans == nil {
		return 0, false
	}
	st := n.inter.trans
	return st.ovOpacity, st.hasOpacity
}

func (n *Node) paintFg() Color {
	if c, ok := n.transitionColorOverride(TransitionForeground); ok {
		return c
	}
	return n.st.Foreground
}

func nodeOpacityTarget(n *Node) float64 {
	if n != nil && n.inter != nil && n.inter.opacitySet {
		return clampAlpha(n.inter.opacity)
	}
	return 1
}

func transitionTargetOf(n *Node, p TransitionProp) (Color, float64) {
	switch p {
	case TransitionBackground:
		return n.st.Background, 0
	case TransitionForeground:
		return n.st.Foreground, 0
	case TransitionBorderColor:
		return n.st.BorderColor, 0
	case TransitionOpacity:
		return Color{}, nodeOpacityTarget(n)
	}
	return Color{}, 1
}

type transitionController struct {
	nodes        []*Node
	reduceMotion bool
	activeCount  int
	timer        *time.Timer
	clockFrame   bool
}

func easeOutCubic(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := 1 - t
	return 1 - u*u*u
}

func lerpColor(a, b Color, k float64) Color {
	return Color{
		R: a.R + (b.R-a.R)*k,
		G: a.G + (b.G-a.G)*k,
		B: a.B + (b.B-a.B)*k,
		A: clampAlpha(a.A + (b.A-a.A)*k),
	}
}

func hasChannelOverride(st *nodeTransitionState, p TransitionProp) bool {
	switch p {
	case TransitionBackground:
		return st.hasBG
	case TransitionForeground:
		return st.hasFG
	case TransitionBorderColor:
		return st.hasBorder
	case TransitionOpacity:
		return st.hasOpacity
	}
	return false
}

func channelCurrentValue(st *nodeTransitionState, ch *channelTransition, p TransitionProp) (Color, float64) {
	switch p {
	case TransitionBackground:
		if st.hasBG {
			return st.ovBG, 0
		}
	case TransitionForeground:
		if st.hasFG {
			return st.ovFG, 0
		}
	case TransitionBorderColor:
		if st.hasBorder {
			return st.ovBorder, 0
		}
	case TransitionOpacity:
		if st.hasOpacity {
			return Color{}, st.ovOpacity
		}
	}
	return ch.toC, ch.toA
}

// evalNodeTransitions syncs target changes for one node at `now` and updates
// its override values. Returns whether this node's displayed value changed
// this evaluation and how many channels of this node are active.
func (e *Engine) evalNodeTransitions(n *Node, now time.Time, reduce bool) (changed bool, active int) {
	st := n.inter.trans
	for p := TransitionBackground; p <= TransitionOpacity; p++ {
		ch := &st.channels[p]
		if st.cfgMask&(1<<uint8(p)) == 0 {
			if ch.active || hasChannelOverride(st, p) {
				ch.active = false
				st.setOverride(p, false, Color{}, 0)
				changed = true
			}
			continue
		}
		tcVal, taVal := transitionTargetOf(n, p)
		if ch.toC != tcVal || ch.toA != taVal {
			fromC, fromA := channelCurrentValue(st, ch, p)
			ch.toC, ch.toA = tcVal, taVal
			if reduce || st.duration <= 0 || (fromC == tcVal && fromA == taVal) {
				if ch.active || hasChannelOverride(st, p) {
					ch.active = false
					st.setOverride(p, false, Color{}, 0)
				}
				changed = true
				continue
			}
			ch.active = true
			ch.start = now
			ch.dur = st.duration
			ch.fromC, ch.fromA = fromC, fromA
			changed = true
		}
		if !ch.active {
			continue
		}
		t := 1.0
		if ch.dur > 0 {
			t = float64(now.Sub(ch.start)) / float64(ch.dur)
		}
		if t >= 1 {
			ch.active = false
			st.setOverride(p, false, Color{}, 0)
			changed = true
			continue
		}
		if t < 0 {
			t = 0
		}
		k := easeOutCubic(t)
		switch p {
		case TransitionBackground:
			st.setOverride(p, true, lerpColor(ch.fromC, ch.toC, k), 0)
		case TransitionForeground:
			st.setOverride(p, true, lerpColor(ch.fromC, ch.toC, k), 0)
		case TransitionBorderColor:
			st.setOverride(p, true, lerpColor(ch.fromC, ch.toC, k), 0)
		case TransitionOpacity:
			st.setOverride(p, true, Color{}, clampAlpha(ch.fromA+(ch.toA-ch.fromA)*k))
		}
		active++
	}
	return changed, active
}

func (e *Engine) countActiveTransitionChannels() int {
	if e == nil || e.transCtl == nil {
		return 0
	}
	count := 0
	for _, n := range e.transCtl.nodes {
		if n == nil || n.detached || n.inter == nil || n.inter.trans == nil {
			continue
		}
		for p := TransitionBackground; p <= TransitionOpacity; p++ {
			if n.inter.trans.channels[p].active {
				count++
			}
		}
	}
	return count
}

// onTransitionNodeInvalidated is called from Node.paintChanged so target
// changes start (or retarget) at the moment the style mutation happens rather
// than waiting for a later Scene() call.
func (e *Engine) onTransitionNodeInvalidated(n *Node) {
	if e == nil || e.closed.Load() || n == nil || n.inter == nil || n.inter.trans == nil {
		return
	}
	if e.transCtl == nil {
		return
	}
	now := e.now()
	changed, _ := e.evalNodeTransitions(n, now, e.transCtl.reduceMotion)
	active := e.countActiveTransitionChannels()
	e.transCtl.activeCount = active
	if active > 0 {
		e.paintDirty = true
		e.ensureTransitionPump()
		return
	}
	e.stopTransitionTimer()
	if changed {
		e.paintDirty = true
	}
}

// tickTransitions runs on the UI/main thread from Engine.Scene and frame pumps.
func (e *Engine) tickTransitions() {
	if e == nil || e.closed.Load() || e.transCtl == nil {
		return
	}
	defer e.syncFrameClockDemand()
	tc := e.transCtl
	now := e.now()

	kept := tc.nodes[:0]
	for _, n := range tc.nodes {
		if n == nil || n.detached || !nodeAttached(e.root, n) || n.inter == nil || n.inter.trans == nil {
			if n != nil && n.inter != nil && n.inter.trans != nil {
				n.inter.trans.registered = false
				for p := TransitionBackground; p <= TransitionOpacity; p++ {
					n.inter.trans.channels[p].active = false
					n.inter.trans.setOverride(p, false, Color{}, 0)
				}
			}
			continue
		}
		kept = append(kept, n)
	}
	for i := len(kept); i < len(tc.nodes); i++ {
		tc.nodes[i] = nil
	}
	tc.nodes = kept

	active := 0
	changed := false
	for _, n := range tc.nodes {
		c, a := e.evalNodeTransitions(n, now, tc.reduceMotion)
		changed = changed || c
		active += a
	}
	tc.activeCount = active
	if active > 0 {
		e.paintDirty = true
		e.ensureTransitionPump()
		return
	}
	e.stopTransitionTimer()
	if changed {
		e.paintDirty = true
	}
}

func (e *Engine) ensureTransitionPump() {
	tc := e.transCtl
	if e.clock != nil {
		if !tc.clockFrame {
			tc.clockFrame = true
			e.queueClockFrame(func() {
				tc.clockFrame = false
				if e.closed.Load() {
					return
				}
				e.tickTransitions()
			})
		}
		return
	}
	if e.externalFrameClock {
		e.syncFrameClockDemand()
		return
	}
	if tc.timer == nil {
		tc.timer = time.AfterFunc(transitionFrameInterval, func() {
			e.Post(func() {
				if e.closed.Load() {
					return
				}
				// Fired timer is done; tickTransitions allocates next one-shot
				// timer only if channels are still active.
				tc.timer = nil
				e.tickTransitions()
				if tc.activeCount > 0 {
					e.invalidateNow()
				}
			})
		})
	}
}

func (e *Engine) stopTransitionTimer() {
	if e == nil || e.transCtl == nil {
		return
	}
	if e.transCtl.timer != nil {
		e.transCtl.timer.Stop()
		e.transCtl.timer = nil
	}
}

func (e *Engine) pruneDetachedTransitions() {
	if e == nil || e.transCtl == nil {
		return
	}
	for _, node := range e.transCtl.nodes {
		if node == nil || node.inter == nil || node.inter.trans == nil {
			continue
		}
		st := node.inter.trans
		if node.detached || !nodeAttached(e.root, node) {
			for p := TransitionBackground; p <= TransitionOpacity; p++ {
				st.channels[p].active = false
				st.setOverride(p, false, Color{}, 0)
			}
		}
	}
	e.transCtl.activeCount = e.countActiveTransitionChannels()
	if e.transCtl.activeCount == 0 {
		e.stopTransitionTimer()
	}
}

func (e *Engine) stopTransitionsOnClose() {
	if e == nil || e.transCtl == nil {
		return
	}
	e.stopTransitionTimer()
	for _, n := range e.transCtl.nodes {
		if n != nil && n.inter != nil && n.inter.trans != nil {
			for p := TransitionBackground; p <= TransitionOpacity; p++ {
				n.inter.trans.channels[p].active = false
				n.inter.trans.setOverride(p, false, Color{}, 0)
			}
		}
	}
	e.transCtl.nodes = nil
	e.transCtl.activeCount = 0
	e.transCtl.clockFrame = false
}
