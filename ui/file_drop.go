package ui

// OnDropFiles marks a node as a drop target for files dragged from Finder (or
// other apps) and sets its handler. Dropping files calls fn with a copy of the
// absolute file paths. Passing nil removes the node as a drop target. While a
// file drag hovers this node and it is not disabled, an Accent highlight ring
// is drawn inside its bounds.
func (n *Node) OnDropFiles(fn func(paths []string)) *Node {
	if n == nil {
		return n
	}
	n.onDropFiles = fn
	if n.engine != nil {
		if fn == nil && n.engine.fileDropTarget == n {
			n.engine.fileDropTarget = nil
		}
		n.engine.invalidateNow()
	}
	return n
}

func dropTargetAt(n *Node, x, y float64) *Node {
	return dropTargetAtMat(n, x, y, IdentityTransform())
}

func dropTargetAtMat(n *Node, x, y float64, mat AffineTransform) *Node {
	if n == nil || n.detached || n.effectiveDisabled() {
		return nil
	}
	mn := mat.Mul(nodeTransform(n))
	lx, ly := localPointInSpace(mn, x, y)
	if n.kind == kindScroll && !n.contentRect().Contains(lx, ly) {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		if hit := dropTargetAtMat(n.children[i], x, y, mn); hit != nil {
			return hit
		}
	}
	if n.onDropFiles != nil && n.abs.Contains(lx, ly) {
		return n
	}
	return nil
}

// HandleFilesDragMove updates the drop-target highlight for a file drag moving
// over view point (x, y) and reports whether a drop target is under the point.
func (e *Engine) HandleFilesDragMove(x, y float64) bool {
	if e == nil || e.closed.Load() {
		return false
	}
	e.ensureLayout()
	t := dropTargetAt(e.root, x, y)
	if t != e.fileDropTarget {
		e.fileDropTarget = t
		e.invalidateNow()
	}
	return t != nil
}

// HandleFilesDragExit clears any active file-drop target highlight.
func (e *Engine) HandleFilesDragExit() {
	if e == nil {
		return
	}
	if e.fileDropTarget != nil {
		e.fileDropTarget = nil
		e.invalidateNow()
	}
}

// HandleDropFiles delivers dropped file paths to the innermost enabled drop
// target under (x, y). It clears the drop highlight first and passes a copy of
// paths to the handler. Returns false when no target handles the drop or paths
// is empty. Reentrant drop delivery from inside a handler is ignored.
func (e *Engine) HandleDropFiles(x, y float64, paths []string) bool {
	if e == nil || e.closed.Load() || len(paths) == 0 || e.dropDispatching {
		return false
	}
	e.ensureLayout()
	t := dropTargetAt(e.root, x, y)
	if t != e.fileDropTarget {
		e.fileDropTarget = t
	}
	e.HandleFilesDragExit()
	if t == nil || t.onDropFiles == nil {
		return false
	}
	cb := t.onDropFiles
	copied := append([]string(nil), paths...)
	e.dropDispatching = true
	defer func() { e.dropDispatching = false }()
	cb(copied)
	e.invalidateNow()
	return true
}
