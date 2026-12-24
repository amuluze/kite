package ui

// pointerBlockingNode reports nodes that block pointer events from reaching
// ancestors even while disabled (so a disabled button inside a clickable card
// does not click the card).
func pointerBlockingNode(n *Node) bool {
	if n == nil {
		return false
	}
	if n.onClick != nil || n.customInteractive() || n.focusable() {
		return true
	}
	switch n.kind {
	case kindButton, kindTextInput, kindTextArea, kindCheckbox, kindSwitch, kindSlider, kindTabs, kindSelect:
		return true
	default:
		return false
	}
}

// pointerTarget is like hitTest but also returns disabled control nodes so the
// press dispatcher can swallow them explicitly.
func (e *Engine) pointerTarget(x, y float64) *Node {
	return pointerNodeAt(e.root, x, y)
}

func pointerNodeAt(n *Node, x, y float64) *Node {
	if n == nil || n.detached {
		return nil
	}
	if n.kind == kindScroll && !n.contentRect().Contains(x, y) {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		if hit := pointerNodeAt(n.children[i], x, y); hit != nil {
			return hit
		}
	}
	if n.abs.Contains(x, y) && (n.interactive() || pointerBlockingNode(n)) {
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
