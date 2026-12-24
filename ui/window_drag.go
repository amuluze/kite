package ui

// WindowDrag marks a node (typically a custom header bar inside a
// TitleBarHidden window) as a window drag surface. Pressing and dragging on
// it moves the native window; interactive controls placed inside it (buttons,
// inputs, tabs, etc.) take precedence and remain clickable, while plain text
// labels or decorative children fall through to the drag surface.
func (n *Node) WindowDrag(enable ...bool) *Node {
	if n == nil {
		return n
	}
	b := true
	if len(enable) > 0 {
		b = enable[0]
	}
	n.windowDrag = b
	return n
}

// WindowDragAt reports whether a primary-button press at view point (x, y)
// should initiate a native window drag instead of normal widget interaction.
func (e *Engine) WindowDragAt(x, y float64) bool {
	if e == nil || e.closed.Load() {
		return false
	}
	e.ensureLayout()
	n := windowDragCandidateAt(e.root, x, y)
	return n != nil && n.windowDrag && !n.effectiveDisabled()
}

// windowDragCandidateAt returns the deepest node under (x, y) that is either
// a WindowDrag surface or an interactive/blocking widget, pruning clipped
// Scroll viewports. Non-interactive labels inside a WindowDrag node resolve
// to that ancestor drag surface.
func windowDragCandidateAt(n *Node, x, y float64) *Node {
	return windowDragCandidateAtMat(n, x, y, IdentityTransform())
}

func windowDragCandidateAtMat(n *Node, x, y float64, mat AffineTransform) *Node {
	if n == nil || n.detached || n.effectiveDisabled() {
		return nil
	}
	mn := mat.Mul(nodeTransform(n))
	lx, ly := localPointInSpace(mn, x, y)
	if n.kind == kindScroll && !n.contentRect().Contains(lx, ly) {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		if hit := windowDragCandidateAtMat(n.children[i], x, y, mn); hit != nil {
			return hit
		}
	}
	if n.abs.Contains(lx, ly) && (n.windowDrag || n.interactive() || pointerBlockingNode(n)) {
		return n
	}
	return nil
}
