package ui

import "slices"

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

// Tree displays hierarchical items as a flattened, virtualized tree with
// expandable disclosure rows. All nodes start collapsed. Indentation is 16 pt
// per depth level; disclosure triangles toggle expansion without changing
// selection. Selection is bridged by item key to selected (may be nil), and
// Left/Right/Up/Down/Home/End keyboard navigation is supported when the inner
// List (or one of its rows) has focus. RowHeight on the returned node forwards
// to the inner List. When the inner List (or a row) is focused, Cmd/Ctrl+C or
// MenuActionCopy copies the selected row's label text (see CopyText to customize).
func Tree[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, selected *Signal[K]) *Node {
	return newTree(roots, childrenOf, key, label, selected, nil, false)
}

// TreeMulti displays hierarchical items as a flattened, virtualized tree with
// multiple selection bridged by item key to selected (may be nil). Visual
// layout, disclosure triangles, virtualization, keyboard navigation and cycle
// protection match Tree. All nodes start collapsed.
//
// Clicking a plain row replaces the selection with that row; Cmd/Ctrl+Click
// toggles a row; Shift+Click selects the visible range from the anchor to the
// clicked row. Clicking a disclosure triangle only expands or collapses and
// leaves the selection unchanged. Up/Down/Home/End follow List's multi-select
// keyboard semantics (Shift extends from the anchor), and Left/Right
// expand/collapse or move to parent/child like Tree, with the active cursor
// bound through Selection. After user interaction the selected visible row keys
// are written back to selected in visible row order, deduplicated (selected==nil
// keeps selection internal only). External selected updates highlight the
// matching visible rows, ignore unknown or duplicate keys, and set the active
// cursor to the first visible match (or -1). Collapsing or replacing roots hides
// selected rows: only the internal highlight/list selection is pruned while the
// external selected value is preserved. ExpandAll/CollapseAll apply as on Tree.
func TreeMulti[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, selected *Signal[[]K]) *Node {
	return newTree(roots, childrenOf, key, label, nil, selected, true)
}

func newTree[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, singleSel *Signal[K], multiSel *Signal[[]K], multi bool) *Node {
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

	// Multi-select bookkeeping: flatGen tracks flatten refreshes so own
	// writebacks can be distinguished from external selected updates without
	// ignoring collapse/roots pruning; treeKeys mirrors internal selection keys
	// when no external Signal is bound.
	flatGen := 0
	lastWriteFlatGen := -1
	var lastWriteKeys []K
	treeKeys := make(map[K]struct{})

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

	// Multi-select hook: user clicks/keys and multi navigation changed the
	// inner List selection. Write visible selected keys back in visible order,
	// deduplicated; internal-only mode keeps the key mirror for pruning.
	onUserSelectionChanged := func() {
		if !multi || listNode == nil {
			return
		}
		ls, _ := listNode.listData().(*listState[treeVisibleItem[T, K], K])
		if ls == nil {
			return
		}
		flat := flatSig.Peek()
		idxs := ls.selectedIndices()
		keys := make([]K, 0, len(idxs))
		next := make(map[K]struct{}, len(idxs))
		for _, idx := range idxs {
			if idx < 0 || idx >= len(flat) {
				continue
			}
			k := flat[idx].key
			if _, dup := next[k]; dup {
				continue
			}
			next[k] = struct{}{}
			keys = append(keys, k)
		}
		treeKeys = next
		if multiSel == nil {
			return
		}
		lastWriteKeys = append(lastWriteKeys[:0], keys...)
		lastWriteFlatGen = flatGen
		if cur := multiSel.Peek(); !slices.Equal(cur, keys) {
			multiSel.Set(keys)
		}
	}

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
		if multi {
			listNode.MultiSelect(true)
			if ls, ok := listNode.listData().(*listState[treeVisibleItem[T, K], K]); ok && ls != nil {
				ls.setOnSelectionChange(onUserSelectionChanged)
			}
		}
	})
	n.ensureInter().innerList = listNode
	if ls, ok := listNode.listData().(*listState[treeVisibleItem[T, K], K]); ok && ls != nil {
		ls.copyRowDefault = func(vi treeVisibleItem[T, K]) string { return labelOf(vi.item) }
		ls.copyRowAdapter = func(fn any) func(treeVisibleItem[T, K]) string {
			f, ok := fn.(func(T) string)
			if !ok || f == nil {
				return nil
			}
			return func(vi treeVisibleItem[T, K]) string { return f(vi.item) }
		}
	}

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
			if listNode.engine != nil {
				listNode.engine.clearTypeahead(listNode)
			}
			flat := flatSig.Peek()
			if len(flat) == 0 {
				return false
			}
			idx := selIdx.Peek()
			if idx < 0 || idx >= len(flat) {
				idx = 0
			}
			cur := flat[idx]
			moveTo := func(target int) {
				if multi {
					if ls, ok := listNode.listData().(*listState[treeVisibleItem[T, K], K]); ok && ls != nil {
						ls.handleRowClick(target, 0)
					}
					listNode.EnsureVisible(target)
					return
				}
				selectRow(target)
			}
			if ev.Key == "Left" {
				if cur.hasChildren && cur.expanded {
					toggleByKey(cur.key, false)
					if !multi {
						selectRow(idx)
					}
					return true
				}
				for j := idx - 1; j >= 0; j-- {
					if flat[j].depth == cur.depth-1 {
						moveTo(j)
						return true
					}
				}
				return true
			}
			// Right: expand collapsed parent, otherwise step into first child.
			if cur.hasChildren {
				if !cur.expanded {
					toggleByKey(cur.key, true)
					if !multi {
						selectRow(idx)
					}
				} else if idx+1 < len(flat) && flat[idx+1].depth > cur.depth {
					moveTo(idx + 1)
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
		flatGen++
		flatSig.Set(flatten(src))
	})

	if !multi {
		// selIdx -> selected (user clicks / keyboard navigation). Uses Peek on
		// flatSig so flatten refreshes never mis-map a stale row index.
		derivedEffect(func() {
			idx := selIdx.Get()
			if singleSel == nil || idx < 0 {
				return
			}
			flat := flatSig.Peek()
			if idx >= len(flat) {
				return
			}
			k := flat[idx].key
			if singleSel.Peek() != k {
				singleSel.Set(k)
			}
		})

		// selected + flat -> selIdx. Collapsing away or removing the selected key
		// clears only selIdx and leaves the external selected signal untouched.
		if singleSel != nil {
			derivedEffect(func() {
				k := singleSel.Get()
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

	// Multi-select external sync and hidden-row pruning. Own writebacks from
	// user interaction echo back with the same flat generation and keys, so
	// they leave the List cursor/anchor untouched; external updates and flat
	// changes prune only internal highlight and never write multiSel.
	derivedEffect(func() {
		flat := flatSig.Get()
		ls, _ := listNode.listData().(*listState[treeVisibleItem[T, K], K])
		if ls == nil {
			return
		}
		prevCursor := selIdx.Peek()
		if multiSel != nil {
			keys := multiSel.Get()
			if flatGen == lastWriteFlatGen && slices.Equal(keys, lastWriteKeys) {
				return
			}
			want := make(map[K]struct{}, len(keys))
			for _, k := range keys {
				want[k] = struct{}{}
			}
			idxs := make([]int, 0, len(want))
			seen := make(map[K]struct{}, len(want))
			cursor := -1
			for i, vi := range flat {
				if _, ok := want[vi.key]; !ok {
					continue
				}
				if _, dup := seen[vi.key]; dup {
					continue
				}
				seen[vi.key] = struct{}{}
				idxs = append(idxs, i)
				if cursor < 0 {
					cursor = i
				}
			}
			ls.setSelectionIndices(idxs, cursor)
			if cursor >= 0 && prevCursor != cursor {
				// Defer scrolling to layout so the List item update effect (which
				// may run after this bridge) has synced the new row count.
				ls.setPendingScroll(listPendingEnsure, cursor)
				if e := ls.n.engine; e != nil {
					e.layoutNodeChanged(ls.n, false)
				}
			}
			return
		}
		idxs := make([]int, 0, len(treeKeys))
		seen := make(map[K]struct{}, len(treeKeys))
		cursor := -1
		for i, vi := range flat {
			if _, ok := treeKeys[vi.key]; !ok {
				continue
			}
			if _, dup := seen[vi.key]; dup {
				continue
			}
			seen[vi.key] = struct{}{}
			idxs = append(idxs, i)
		}
		if prevCursor >= 0 {
			for _, idx := range idxs {
				if idx == prevCursor {
					cursor = prevCursor
					break
				}
			}
		}
		if cursor < 0 && len(idxs) > 0 {
			cursor = idxs[0]
		}
		ls.setSelectionIndices(idxs, cursor)
		if cursor >= 0 && prevCursor != cursor {
			ls.setPendingScroll(listPendingEnsure, cursor)
			if e := ls.n.engine; e != nil {
				e.layoutNodeChanged(ls.n, false)
			}
		}
	})

	return n
}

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
