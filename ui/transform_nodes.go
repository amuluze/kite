package ui

// nodeTransform returns the node's effective non-identity painting transform.
// Singular or non-finite matrices were already rejected by Node.Transform, but
// re-check defensively so hand-built internal structs never corrupt CTM state.
func nodeTransform(n *Node) AffineTransform {
	if n != nil && n.inter != nil && n.inter.transformSet && n.inter.transform.invertible() && !n.inter.transform.IsIdentity() {
		return n.inter.transform
	}
	return IdentityTransform()
}

// matrixToView returns the affine matrix mapping coordinates in n's painted
// layout space (the coordinate space of n.abs and its descendant abs values)
// to root view coordinates. n's own Transform is included because OpPushTransform
// wraps both n's own background and all of n's descendants.
func (n *Node) matrixToView() AffineTransform {
	if n == nil {
		return IdentityTransform()
	}
	var chain [64]*Node
	depth := 0
	for p := n; p != nil && p.parent != nil; p = p.parent {
		if depth < len(chain) {
			chain[depth] = p
			depth++
		} else {
			break
		}
	}
	m := IdentityTransform()
	// Walk from root-most ancestor down to n (and n's own transform last).
	for i := depth - 1; i >= 0; i-- {
		m = m.Mul(nodeTransform(chain[i]))
	}
	return m
}

// viewPointToLocal converts a root view point (vx, vy) into n's local layout
// coordinate space (the coordinate space of n.contentRect and n.abs). When no
// transform applies this is the identity and returns (vx, vy) directly.
func (e *Engine) viewPointToLocal(n *Node, vx, vy float64) (float64, float64) {
	if n == nil {
		return vx, vy
	}
	m := n.matrixToView()
	if m.IsIdentity() {
		return vx, vy
	}
	inv, ok := m.Inverse()
	if !ok {
		return vx, vy
	}
	return inv.Apply(vx, vy)
}

// mapRectToView maps a rectangle expressed in n's local layout space to an
// axis-aligned bounding rectangle in root view coordinates under n's matrix.
func (e *Engine) mapRectToView(n *Node, r Rect) Rect {
	if n == nil {
		return r
	}
	m := n.matrixToView()
	if m.IsIdentity() {
		return r
	}
	return m.ApplyRect(r)
}

// localPointInSpace maps root view point (vx, vy) into the layout space
// described by matrix m (which maps that space to root view).
func localPointInSpace(m AffineTransform, vx, vy float64) (float64, float64) {
	if m.IsIdentity() {
		return vx, vy
	}
	inv, ok := m.Inverse()
	if !ok {
		return vx, vy
	}
	return inv.Apply(vx, vy)
}

func (e *Engine) nodeContainsViewPoint(n *Node, x, y float64) bool {
	if n == nil {
		return false
	}
	lx, ly := e.viewPointToLocal(n, x, y)
	return n.abs.Contains(lx, ly)
}
