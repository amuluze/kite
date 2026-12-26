package ui

import (
	"math"
	"time"
)

const defaultTooltipDelay = 500 * time.Millisecond

type tooltipController struct {
	n      *Node
	text   string
	delay  time.Duration
	cancel func()
	panel  *Node
}

func (st *tooltipController) cancelTimer() {
	if st.cancel != nil {
		st.cancel()
		st.cancel = nil
	}
}

func (st *tooltipController) closeBubble(e *Engine) {
	st.cancelTimer()
	if st.panel != nil {
		p := st.panel
		st.panel = nil
		e.dismissOverlay(p, overlayDismissProgrammatic)
	}
}

func (st *tooltipController) cleanup() {
	st.cancelTimer()
	if st.n != nil && st.n.engine != nil {
		st.closeBubble(st.n.engine)
	}
}

func (st *tooltipController) onHover(inside bool) {
	if st.n == nil {
		return
	}
	if !inside {
		if st.n.engine != nil {
			st.closeBubble(st.n.engine)
		} else {
			st.cancelTimer()
		}
		return
	}
	st.schedule()
}

// cancelHoveredTooltipTimers cancels pending (not yet shown) tooltip timers on
// the current hover chain when a mouse press happens; visible bubbles are
// already dismissed by the overlay manager's passthrough press handling.
func (e *Engine) cancelHoveredTooltipTimers() {
	if e == nil {
		return
	}
	for _, n := range e.hoverChain {
		if n != nil && n.inter != nil && n.inter.tooltip != nil {
			n.inter.tooltip.cancelTimer()
		}
	}
}

func (st *tooltipController) schedule() {
	n := st.n
	if n == nil || n.engine == nil {
		return
	}
	e := n.engine
	if st.panel != nil && e.isOverlayOpen(st.panel) {
		return
	}
	st.cancelTimer()
	if st.text == "" || n.detached || n.effectiveDisabled() || !nodeAttached(e.root, n) {
		return
	}
	st.cancel = e.scheduleUIDelay(st.delay, func() {
		st.cancel = nil
		st.show()
	})
}

func tooltipBubbleSize(e *Engine, text string, th *Theme, mono bool) (w, h float64) {
	m := e.measureTextMode(text, th.Metrics.FontSizeCaption, WeightRegular, mono)
	padX := 2 * (th.Metrics.SpaceSM + 2)
	padY := 2 * th.Metrics.SpaceXS
	w = m.Width + padX + 2
	h = math.Ceil(m.Ascent+m.Descent) + padY + 2
	if h < th.Metrics.FontSizeCaption+padY {
		h = th.Metrics.FontSizeCaption + padY
	}
	return w, h
}

func (st *tooltipController) show() {
	n := st.n
	if n == nil || n.engine == nil {
		return
	}
	e := n.engine
	if e.closed.Load() || st.text == "" || n.detached || !nodeAttached(e.root, n) || n.effectiveDisabled() {
		return
	}
	if e.hovered == nil || !nodeWithinSubtree(n, e.hovered) {
		return
	}
	// Only one tooltip bubble at a time: close existing passthrough bubbles
	// (their onDismiss callbacks also cancel their controllers' timers).
	if e.overlayLayer != nil {
		for _, other := range append([]*Node(nil), e.overlayLayer.children...) {
			if other != nil && other.inter != nil && other.inter.overlayPassthrough {
				e.dismissOverlay(other, overlayDismissProgrammatic)
			}
		}
	}
	text := st.text
	pos := func(anchor Rect, winW, winH float64, panel *Node) Rect {
		cw := panel.resolvedTheme()
		if cw == nil {
			cw = n.resolvedTheme()
		}
		nw, nh := tooltipBubbleSize(e, text, cw, n.st.Monospace)
		w := nw
		if maxW := winW - 16; w > maxW {
			w = maxW
		}
		if w < 0 {
			w = 0
		}
		h := nh
		x := anchor.X + (anchor.W-w)/2
		x = math.Min(math.Max(x, 8), math.Max(8, winW-w-8))
		y := anchor.Y - h - 6
		if y < 4 {
			belowY := anchor.Y + anchor.H + 6
			if belowY+h <= winH || winH-belowY > anchor.Y {
				y = belowY
			}
		}
		y = math.Min(math.Max(y, 0), math.Max(0, winH-h))
		return Rect{X: x, Y: y, W: w, H: h}
	}
	p := e.mountOverlay(n, n.owner, pos, func(overlayDismissReason) {
		st.cancelTimer()
		st.panel = nil
	}, func() {
		th2 := n.resolvedTheme()
		Column().Background(ThemeSurface).Border(1, ThemeBorder).Radius(th2.Metrics.RadiusControl).Children(func() {
			Text(text).MaxLines(1, true)
		})
	})
	if p == nil {
		return
	}
	pth := n.resolvedTheme()
	p.st.PaddingLeft = pth.Metrics.SpaceSM + 2
	p.st.PaddingRight = pth.Metrics.SpaceSM + 2
	p.st.PaddingTop = pth.Metrics.SpaceXS
	p.st.PaddingBottom = pth.Metrics.SpaceXS
	p.st.Radius = pth.Metrics.RadiusControl
	p.ensureInter().roles.paddingYSpaceXS = true
	p.ensureInter().overlayPassthrough = true
	if len(p.children) > 0 {
		tc := p.children[0]
		tc.ensureInter().roles.fontRole = 1
		tc.st.FontSize = pth.Metrics.FontSizeCaption
		tc.st.FontWeight = WeightRegular
		tc.st.Monospace = n.st.Monospace
	}
	st.panel = p
	e.markLayoutDirty()
	e.ensureLayout()
}

func getTooltipController(n *Node) *tooltipController {
	inter := n.ensureInter()
	if inter.tooltip != nil {
		return inter.tooltip
	}
	st := &tooltipController{n: n, delay: defaultTooltipDelay}
	inter.tooltip = st
	prevHover := n.onHover
	n.onHover = func(inside bool) {
		st.onHover(inside)
		if prevHover != nil {
			prevHover(inside)
		}
	}
	if n.owner != nil {
		registerOwnerCleanup(n.owner, func() { st.cleanup() })
	}
	return st
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Tooltip shows a floating caption bubble after a hover delay when the pointer
// rests on n (or its descendants). Passing an empty text disables the bubble.
func (n *Node) Tooltip(text string) *Node {
	if n == nil {
		return n
	}
	st := getTooltipController(n)
	st.text = text
	if text == "" {
		if n.engine != nil {
			st.closeBubble(n.engine)
		} else {
			st.cancelTimer()
		}
	}
	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// TooltipDelay sets the hover delay before the tooltip bubble appears (default
// 500ms). Negative durations are treated as zero.
func (n *Node) TooltipDelay(d time.Duration) *Node {
	if n == nil {
		return n
	}
	if d < 0 {
		d = 0
	}
	getTooltipController(n).delay = d
	return n
}
