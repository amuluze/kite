package ui

type splitterState struct {
	dir      Direction
	ratio    *Signal[float64]
	minFirst float64
	minSec   float64
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Splitter creates a two-pane resizable split container. Horizontal places
// first and second side by side; Vertical stacks them top to bottom. A 9 pt
// draggable divider separates them, and ratio (or an internal 0.5 signal when
// nil) holds the fraction of the available main-axis space given to first.
func Splitter(dir Direction, first, second *Node, ratio *Signal[float64]) *Node {
	if dir != Horizontal && dir != Vertical {
		panic("ui: Splitter direction must be Horizontal or Vertical")
	}
	if ratio == nil {
		ratio = NewSignal(0.5)
	}
	if first != nil && first == second {
		panic("ui: Splitter panes must be distinct nodes")
	}

	n := newElement(kindBox)
	n.dir = dir
	st := &splitterState{dir: dir, ratio: ratio, minFirst: 48, minSec: 48}
	n.ensureInter().widgetState = st

	detachInto := func(c *Node) {
		if c == nil {
			return
		}
		if c.parent != nil {
			c.parent.children = removeChildNode(c.parent.children, c)
		}
		if p := n.parent; p != nil {
			p.children = removeChildNode(p.children, c)
		}
		c.parent = n
		c.detached = false
	}
	detachInto(first)
	detachInto(second)

	// Build the divider inside the outer builder context, then reparent it.
	div := newElement(kindBox)
	detachInto(div)
	div.Focusable(true)
	inter := div.ensureInter()
	inter.focusableSet = true
	inter.focusable = true
	inter.cursorSet = true
	if dir == Horizontal {
		inter.cursorKind = CursorResizeLeftRight
	} else {
		inter.cursorKind = CursorResizeUpDown
	}
	div.Role(AXRoleSplitter).AccessibilityLabel("Splitter")

	if first != nil {
		n.children = append(n.children, first)
	}
	if second != nil {
		n.children = append(n.children, second)
	}
	n.children = append(n.children, div)

	// Bounds returns the pane bounds from the current main-axis span.
	paneMetrics := func(cr Rect) (avail, lo, hi float64) {
		mainLen := cr.W
		if dir == Vertical {
			mainLen = cr.H
		}
		avail = mainLen - 9
		if avail < 0 {
			avail = 0
		}
		lo = min(st.minFirst, avail)
		if lo < 0 {
			lo = 0
		}
		hi = max(lo, avail-st.minSec)
		return avail, lo, hi
	}

	clampRatio := func(r float64) float64 {
		// Layout-independent clamp is refined against n.contentRect on input.
		if r < 0 {
			return 0
		}
		if r > 1 {
			return 1
		}
		return r
	}

	clampRatioIn := func(r float64) float64 {
		cr := n.contentRect()
		avail, lo, hi := paneMetrics(cr)
		r = clampRatio(r)
		if avail <= 0 {
			return r
		}
		r = clamp(r*avail, lo, hi) / avail
		return clampRatio(r)
	}

	setRatioFromPos := func(pos float64) {
		cr := n.contentRect()
		origin, length := cr.X, cr.W
		if dir == Vertical {
			origin, length = cr.Y, cr.H
		}
		span := length - 9
		r := 0.0
		if span > 0 {
			r = (pos - origin) / span
		}
		ratio.Set(clampRatioIn(r))
		n.layoutDirty = true
		if e := n.engine; e != nil {
			e.markNodeLayout(n, false)
		}
	}

	n.ensureInter().placeFn = func(e *Engine, _ *Node, cr Rect) {
		avail, lo, hi := paneMetrics(cr)
		r := clampRatio(ratio.Peek())
		aMain := clamp(avail*r, lo, hi)
		bMain := max(0, avail-aMain)
		if dir == Horizontal {
			if first != nil {
				e.placeTree(first, Rect{X: cr.X, Y: cr.Y, W: aMain, H: cr.H})
			}
			if second != nil {
				e.placeTree(second, Rect{X: cr.X + aMain + 9, Y: cr.Y, W: bMain, H: cr.H})
			}
			e.placeTree(div, Rect{X: cr.X + aMain, Y: cr.Y, W: 9, H: cr.H})
		} else {
			if first != nil {
				e.placeTree(first, Rect{X: cr.X, Y: cr.Y, W: cr.W, H: aMain})
			}
			if second != nil {
				e.placeTree(second, Rect{X: cr.X, Y: cr.Y + aMain + 9, W: cr.W, H: bMain})
			}
			e.placeTree(div, Rect{X: cr.X, Y: cr.Y + aMain, W: cr.W, H: 9})
		}
	}

	n.ensureInter().measureFn = func(e *Engine, _ *Node, maxW, maxH float64) (float64, float64, bool) {
		na, nb := e.measure(first, maxW, maxH), e.measure(second, maxW, maxH)
		if dir == Horizontal {
			return na.W + nb.W + 9, max(na.H, nb.H), true
		}
		return max(na.W, nb.W), na.H + nb.H + 9, true
	}

	NewEffect(func() {
		_ = ratio.Get()
		n.layoutDirty = true
		if e := n.engine; e != nil {
			n.layoutDirty = true
			e.markNodeLayout(n, false)
		}
		n.paintChanged()
	})

	div.OnPointerDown(func(pe PointerEvent) bool {
		if n.effectiveDisabled() || div.effectiveDisabled() {
			return false
		}
		div.RequestFocus()
		if dir == Horizontal {
			setRatioFromPos(pe.X)
		} else {
			setRatioFromPos(pe.Y)
		}
		return true
	})
	div.OnPointerMove(func(pe PointerEvent) bool {
		e := n.engine
		if e == nil || e.PointerCapture() != div || n.effectiveDisabled() || div.effectiveDisabled() {
			return false
		}
		if dir == Horizontal {
			setRatioFromPos(pe.X)
		} else {
			setRatioFromPos(pe.Y)
		}
		return true
	})
	div.OnPointerUp(func(pe PointerEvent) bool {
		return false
	})
	div.OnKey(func(ev KeyEvent) bool {
		if n.effectiveDisabled() || div.effectiveDisabled() {
			return false
		}
		stepKey, growKey := "Left", "Right"
		if dir == Vertical {
			stepKey, growKey = "Up", "Down"
		}
		cr := n.contentRect()
		avail, lo, hi := paneMetrics(cr)
		loR, hiR := 0.0, 1.0
		if avail > 0 {
			loR, hiR = lo/avail, hi/avail
		}
		next := ratio.Peek()
		switch ev.Key {
		case stepKey:
			next = clampRatioIn(next - 0.02)
		case growKey:
			next = clampRatioIn(next + 0.02)
		case "Home":
			next = clampRatioIn(loR)
		case "End":
			next = clampRatioIn(hiR)
		default:
			return false
		}
		ratio.Set(clampRatioIn(next))
		n.layoutDirty = true
		if e := n.engine; e != nil {
			e.markNodeLayout(n, false)
		}
		return true
	})

	div.Draw(func(c *Canvas, r Rect) {
		th := div.resolvedTheme()
		dragging := div.engine != nil && div.engine.PointerCapture() == div
		col := th.Border
		if div.hovered || div.focused || dragging {
			col = th.Focus
		}
		if dir == Horizontal {
			c.FillRect(Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, col)
		} else {
			c.FillRect(Rect{X: r.X, Y: r.Y + (r.H-1)/2, W: r.W, H: 1}, col)
		}
		if div.focused && !div.effectiveDisabled() && !n.effectiveDisabled() {
			c.StrokeRect(r, th.Focus, 1)
		}
	})

	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// MinPane sets the minimum main-axis sizes of the first and second Splitter
// panes (default 48 pt, negative values treated as 0). It is a no-op on nodes
// that were not created by Splitter.
func (n *Node) MinPane(minFirst, minSecond float64) *Node {
	if n == nil || n.inter == nil {
		return n
	}
	st, ok := n.inter.widgetState.(*splitterState)
	if !ok || st == nil {
		return n
	}
	st.minFirst = max(0, minFirst)
	st.minSec = max(0, minSecond)
	n.layoutDirty = true
	if e := n.engine; e != nil {
		e.markNodeLayout(n, false)
	}
	return n
}
