package ui

// pointerBlockingNode reports nodes that block pointer events from reaching
// ancestors even while disabled (so a disabled button inside a clickable card
// does not click the card).
func pointerBlockingNode(n *Node) bool {
	if n == nil {
		return false
	}
	if n.inter != nil && (n.inter.overlayPassthrough || n.inter.overlayPanel) {
		return n.inter.overlayPanel
	}
	if n.onClick != nil || n.customInteractive() || n.focusable() {
		return true
	}
	switch n.kind {
	case kindButton, kindTextInput, kindTextArea, kindCheckbox, kindRadio, kindSwitch, kindSlider, kindTabs, kindSelect:
		return true
	default:
		return false
	}
}

// pointerTarget is like hitTest but also returns disabled control nodes so the
// press dispatcher can swallow them explicitly.
func (e *Engine) pointerTarget(x, y float64) *Node {
	if e.overlayLayer != nil && len(e.overlayLayer.children) > 0 {
		if hit := pointerNodeAt(e.overlayLayer, x, y); hit != nil {
			return hit
		}
	}
	return pointerNodeAt(e.root, x, y)
}

func pointerNodeAt(n *Node, x, y float64) *Node {
	return pointerNodeAtMat(n, x, y, IdentityTransform())
}

func pointerNodeAtMat(n *Node, x, y float64, mat AffineTransform) *Node {
	if n == nil || n.detached {
		return nil
	}
	mn := mat.Mul(nodeTransform(n))
	lx, ly := localPointInSpace(mn, x, y)
	if n.kind == kindScroll && !n.contentRect().Contains(lx, ly) {
		return nil
	}
	if n.inter != nil && n.inter.overlayPassthrough {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		if hit := pointerNodeAtMat(n.children[i], x, y, mn); hit != nil {
			return hit
		}
	}
	if n.abs.Contains(lx, ly) && (n.interactive() || pointerBlockingNode(n)) {
		return n
	}
	return nil
}

func (e *Engine) beginTextShiftClickSelection(n *Node, x, y float64) {
	runesLen := len([]rune(n.text))
	anchor := n.selAnchor
	if anchor < 0 {
		anchor = 0
	} else if anchor > runesLen {
		anchor = runesLen
	}
	e.clearMarked(n)
	idx := e.textIndexAtPoint(n, x, y)
	n.caret = idx
	n.selAnchor = anchor
	e.textSelMode = 0
	e.textSelStart, e.textSelEnd = anchor, anchor
	if n.kind == kindTextArea {
		n.textRevealCaret = true
	}
	e.markNodeLayout(n, false)
	e.invalidateNow()
}
