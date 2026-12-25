package ui

type treeVisibleItem[T any, K comparable] struct {
	item        T
	key         K
	depth       int
	hasChildren bool
	expanded    bool
}

// treeController is the non-generic handle stored in widgetState so the
// non-generic ExpandAll/CollapseAll methods can dispatch on Tree nodes only.
type treeController struct {
	expandAll   func()
	collapseAll func()
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Tree displays hierarchical items as a flattened, virtualized tree with
// expandable disclosure rows. All nodes start collapsed. Indentation is 16 pt
// per depth level; disclosure triangles toggle expansion without changing
// selection. Selection is bridged by item key to selected (may be nil), and
// Left/Right/Up/Down/Home/End keyboard navigation is supported when the inner
// List (or one of its rows) has focus. RowHeight on the returned node forwards
// to the inner List.
func Tree[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, selected *Signal[K]) *Node {
	if key == nil {
		panic("ui: Tree key function must not be nil")
	}
	labelOf := func(t T) string {
		if label == nil {
			return ""
		}
		return label(t)
	}
	kidsOf := func(t T) []T {
		if childrenOf == nil {
			return nil
		}
		return childrenOf(t)
	}

	var initialRoots []T
	switch x := any(roots).(type) {
	case []T:
		initialRoots = append([]T(nil), x...)
	case func() []T:
		initialRoots = append([]T(nil), x()...)
	case *Signal[[]T]:
		initialRoots = append([]T(nil), x.Peek()...)
	case *Memo[[]T]:
		initialRoots = append([]T(nil), x.Peek()...)
	}
	rootsSig := NewSignalFunc[[]T](initialRoots, nil)
	ver := NewSignal(0)
	expanded := make(map[K]bool)
	selIdx := NewSignal(-1)

	flatten := func(src []T) []treeVisibleItem[T, K] {
		out := make([]treeVisibleItem[T, K], 0)
		var walk func(items []T, depth int, ancestors map[K]bool)
		walk = func(items []T, depth int, ancestors map[K]bool) {
			for _, it := range items {
				k := key(it)
				if ancestors[k] {
					continue
				}
				kids := kidsOf(it)
				exp := expanded[k]
				out = append(out, treeVisibleItem[T, K]{
					item:        it,
					key:         k,
					depth:       depth,
					hasChildren: len(kids) > 0,
					expanded:    exp,
				})
				if exp && len(kids) > 0 {
					nextAnc := make(map[K]bool, len(ancestors)+1)
					for ak, av := range ancestors {
						nextAnc[ak] = av
					}
					nextAnc[k] = true
					walk(kids, depth+1, nextAnc)
				}
			}
		}
		walk(src, 0, map[K]bool{})
		return out
	}

	flatSig := NewSignalFunc[[]treeVisibleItem[T, K]](flatten(initialRoots), nil)
	n := Column().FillWidth().Gap(0)
	n.ensureInter().widgetState = &treeController{
		expandAll: func() {
			next := make(map[K]bool, len(expanded))
			for k, v := range expanded {
				next[k] = v
			}
			var walk func(items []T, ancestors map[K]bool)
			walk = func(items []T, ancestors map[K]bool) {
				for _, it := range items {
					k := key(it)
					if ancestors[k] {
						continue
					}
					kids := kidsOf(it)
					if len(kids) > 0 {
						next[k] = true
						nextAnc := make(map[K]bool, len(ancestors)+1)
						for ak, av := range ancestors {
							nextAnc[ak] = av
						}
						nextAnc[k] = true
						walk(kids, nextAnc)
					}
				}
			}
			walk(rootsSig.Peek(), map[K]bool{})
			expanded = next
			endScope := derivedWriteScope()
			ver.Set(ver.Peek() + 1)
			endScope()
		},
		collapseAll: func() {
			expanded = make(map[K]bool)
			endScope := derivedWriteScope()
			ver.Set(ver.Peek() + 1)
			endScope()
		},
	}

	var listNode *Node
	n.Children(func() {
		listNode = List[treeVisibleItem[T, K], K, *Signal[[]treeVisibleItem[T, K]]](flatSig, func(v treeVisibleItem[T, K]) K { return v.key }, func(r ListRow[treeVisibleItem[T, K]]) {
			row := Row().FillWidth().Gap(0).Align(AlignCenter)
			row.Children(func() {
				Spacer().Width(func() float64 { return float64(r.Item().depth) * 16 }).Grow(0).Shrink(0)
				if r.Item().hasChildren {
					btn := ButtonBase().Width(20).Height(20).Shrink(0).Focusable(false).AccessibilityLabel("Toggle")
					btn.Draw(func(c *Canvas, _ Rect) {
						th := btn.resolvedTheme()
						b := c.Bounds()
						cx := b.X + b.W/2
						cy := b.Y + b.H/2
						var p Path
						if r.ItemSignal().Peek().expanded {
							p = Path{}.MoveTo(cx-4, cy-3).LineTo(cx+4, cy-3).LineTo(cx, cy+4).Close()
						} else {
							p = Path{}.MoveTo(cx-3, cy-4).LineTo(cx-3, cy+4).LineTo(cx+4, cy).Close()
						}
						c.FillPath(p, th.Muted)
					})
					btn.OnClick(func() {
						if n.effectiveDisabled() {
							return
						}
						k := r.ItemSignal().Peek().key
						expanded[k] = !expanded[k]
						ver.Set(ver.Peek() + 1)
						listNode.RequestFocus()
					})
				} else {
					Spacer().Width(20).Grow(0).Shrink(0)
				}
				Text(func() string { return labelOf(r.Item().item) }).Grow(1).MaxLines(1, true)
			})
		}).Fill().Selection(selIdx)
	})
	n.ensureInter().innerList = listNode

	toggleByKey := func(k K, expand bool) {
		if expanded[k] == expand {
			return
		}
		expanded[k] = expand
		ver.Set(ver.Peek() + 1)
	}
	selectRow := func(idx int) {
		selIdx.Set(idx)
		listNode.EnsureVisible(idx)
	}

	listNode.OnKey(func(ev KeyEvent) bool {
		if listNode.effectiveDisabled() {
			return false
		}
		switch ev.Key {
		case "Left", "Right":
			flat := flatSig.Peek()
			if len(flat) == 0 {
				return false
			}
			idx := selIdx.Peek()
			if idx < 0 || idx >= len(flat) {
				idx = 0
			}
			cur := flat[idx]
			if ev.Key == "Left" {
				if cur.hasChildren && cur.expanded {
					toggleByKey(cur.key, false)
					selectRow(idx)
					return true
				}
				for j := idx - 1; j >= 0; j-- {
					if flat[j].depth == cur.depth-1 {
						selectRow(j)
						return true
					}
				}
				return true
			}
			// Right: expand collapsed parent, otherwise step into first child.
			if cur.hasChildren {
				if !cur.expanded {
					toggleByKey(cur.key, true)
					selectRow(idx)
				} else if idx+1 < len(flat) && flat[idx+1].depth > cur.depth {
					selectRow(idx + 1)
				}
			}
			return true
		case "Up", "Down", "Home", "End":
			return listNode.listData().handleListKey(ev)
		}
		return false
	})

	switch x := any(roots).(type) {
	case func() []T:
		derivedEffect(func() { rootsSig.Set(append([]T(nil), x()...)) })
	case *Signal[[]T]:
		derivedEffect(func() { rootsSig.Set(append([]T(nil), x.Get()...)) })
	case *Memo[[]T]:
		derivedEffect(func() { rootsSig.Set(append([]T(nil), x.Get()...)) })
	}

	derivedEffect(func() {
		src := rootsSig.Get()
		ver.Get()
		flatSig.Set(flatten(src))
	})

	// selIdx -> selected (user clicks / keyboard navigation). Uses Peek on
	// flatSig so flatten refreshes never mis-map a stale row index.
	derivedEffect(func() {
		idx := selIdx.Get()
		if selected == nil || idx < 0 {
			return
		}
		flat := flatSig.Peek()
		if idx >= len(flat) {
			return
		}
		k := flat[idx].key
		if selected.Peek() != k {
			selected.Set(k)
		}
	})

	// selected + flat -> selIdx. Collapsing away or removing the selected key
	// clears only selIdx and leaves the external selected signal untouched.
	if selected != nil {
		derivedEffect(func() {
			k := selected.Get()
			flat := flatSig.Get()
			found := -1
			for i, vi := range flat {
				if vi.key == k {
					found = i
					break
				}
			}
			if found >= 0 {
				if selIdx.Peek() != found {
					selIdx.Set(found)
					listNode.EnsureVisible(found)
				}
			} else if selIdx.Peek() != -1 {
				selIdx.Set(-1)
			}
		})
	}

	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// ExpandAll expands every reachable non-leaf node in a Tree. It is a no-op on
// nil receivers and nodes not created by Tree.
func (n *Node) ExpandAll() *Node {
	if n != nil && n.inter != nil {
		if tc, ok := n.inter.widgetState.(*treeController); ok && tc != nil && tc.expandAll != nil {
			tc.expandAll()
		}
	}
	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// CollapseAll collapses all nodes in a Tree so only root nodes remain visible.
// It is a no-op on nil receivers and nodes not created by Tree.
func (n *Node) CollapseAll() *Node {
	if n != nil && n.inter != nil {
		if tc, ok := n.inter.widgetState.(*treeController); ok && tc != nil && tc.collapseAll != nil {
			tc.collapseAll()
		}
	}
	return n
}
