package ui

import (
	"math"
	"slices"
	"sort"
	"strings"
)

// TableColumn describes one column of a Table. Weight is the relative width
// weight (values <= 0 count as 1); Value supplies cell text and the default
// lexicographical sort key (nil renders as ""); Less, when non-nil, is the
// ascending comparator used instead of Value; Sortable enables header-click
// sorting for the column; Resizable makes the column's right edge draggable in
// the header (columns with a right neighbor only), changing this column's
// width and compensating in the next; MinWidth is the minimum width in points
// used while resizing (values <= 0 default to 48).
type TableColumn[T any] struct {
	Title     string
	Weight    float64
	Value     func(T) string
	Less      func(a, b T) bool
	Sortable  bool
	Resizable bool
	MinWidth  float64
}

const (
	tableCellPadX      = 8.0
	tableArrowReserve  = 16.0
	tableMinWidth      = 48.0
	tableResizeHitSlop = 4.0
)

// tableState is the non-generic controller handle stored in widgetState so
// the non-generic (*Node).TableSort method can reach any Table's sort signals.
type tableState struct {
	sortCol  *Signal[int]
	sortDesc *Signal[bool]
	colCount int
	header   *Node
}

func tableColumnWeight(w float64) float64 {
	if w <= 0 {
		return 1
	}
	return w
}

func tableColumnMinWidth(w float64) float64 {
	if w <= 0 || math.IsNaN(w) {
		return tableMinWidth
	}
	return w
}

// tableResizeDrag holds the captured header resize gesture state.
type tableResizeDrag struct {
	active bool
	col    int
	startX float64
	startW []float64
	crW    float64
	totalW float64
	lastPx float64
}

// Table builds a sortable, multi-column table backed by a virtualized List.
// Column widths follow Weight proportionally and row cells align with the
// fixed caption header. Sorting never mutates the caller's input slice.
// Header clicks only sort Sortable columns (first click ascending, next click
// descending); TableSort can programmatically sort any valid column regardless
// of its Sortable flag. Clicking an already-sorted column toggles direction and
// never clears sorting. Selection is bridged by item key to selected (which
// may be nil); when the selected key disappears from items, the row highlight
// is cleared while the external selected signal keeps its value.
// When the inner List (or a row) is focused, Cmd/Ctrl+C or MenuActionCopy copies
// selected rows in current display order as tab-separated column Value texts
// (see CopyText to customize).
func Table[T any, K comparable, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[K]) *Node {
	return newTable(columns, items, key, selected, nil, false)
}

// Experimental: selection bridge and interaction contract is still stabilizing before G8 promotion.
//
// TableMulti builds a sortable, multi-column table with multiple row selection
// bridged by item key to selected (may be nil for internal-only selection).
// Visual layout, Weight/Resizable column sizing, header sorting and TableSort
// match Table. Clicking a plain row replaces the selection; Cmd/Ctrl+Click
// toggles a row; Shift+Click selects the range from the anchor to the clicked
// row. Up/Down/Home/End navigate (Shift extends from the anchor) and
// Cmd/Ctrl+A (or MenuActionSelectAll) selects all current visible rows.
// After user interaction selected receives the visible selected row keys in
// current display (sorted) order, deduplicated. External selected updates
// highlight matching visible rows; re-sorting preserves selected keys and
// updates visible indices; removing rows clears only internal highlight and
// never overwrites the external selected value. Selected rows copy to the
// clipboard as tab-separated column Value texts in display order via
// Cmd/Ctrl+C or MenuActionCopy (customizable with CopyText).
func TableMulti[T any, K comparable, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[[]K]) *Node {
	return newTable(columns, items, key, nil, selected, true)
}

func newTable[T any, K comparable, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[K], multiSel *Signal[[]K], multi bool) *Node {
	if key == nil {
		panic("ui: Table key function must not be nil")
	}
	cols := append([]TableColumn[T](nil), columns...)
	ws := make([]float64, len(cols))
	totalW := 0.0
	for i := range cols {
		ws[i] = tableColumnWeight(cols[i].Weight)
		totalW += ws[i]
	}
	if totalW <= 0 {
		totalW = 1
	}
	weights := NewSignalFunc[[]float64](ws, nil)
	var drag tableResizeDrag

	var initial []T
	switch x := any(items).(type) {
	case []T:
		initial = append([]T(nil), x...)
	case func() []T:
		initial = append([]T(nil), x()...)
	case *Signal[[]T]:
		initial = append([]T(nil), x.Peek()...)
	case *Memo[[]T]:
		initial = append([]T(nil), x.Peek()...)
	}
	srcSig := NewSignalFunc[[]T](initial, nil)
	sortCol := NewSignal(-1)
	sortDesc := NewSignal(false)
	sortedSig := NewSignalFunc[[]T](nil, nil)
	selIdx := NewSignal(-1)
	sortGen := 0
	lastWriteSortGen := -1
	var lastWriteKeys []K
	tableKeys := make(map[K]struct{})
	var listNode *Node
	onUserSelectionChanged := func() {
		if !multi || listNode == nil {
			return
		}
		ls, _ := listNode.listData().(*listState[T, K])
		if ls == nil {
			return
		}
		sorted := sortedSig.Peek()
		idxs := ls.selectedIndices()
		keys := make([]K, 0, len(idxs))
		next := make(map[K]struct{}, len(idxs))
		for _, idx := range idxs {
			if idx < 0 || idx >= len(sorted) {
				continue
			}
			k := key(sorted[idx])
			if _, dup := next[k]; dup {
				continue
			}
			next[k] = struct{}{}
			keys = append(keys, k)
		}
		tableKeys = next
		if multiSel == nil {
			return
		}
		lastWriteKeys = append(lastWriteKeys[:0], keys...)
		lastWriteSortGen = sortGen
		if !slices.Equal(multiSel.Peek(), keys) {
			multiSel.Set(keys)
		}
	}

	n := Column().FillWidth().Gap(0)
	st := &tableState{sortCol: sortCol, sortDesc: sortDesc, colCount: len(cols)}
	n.ensureInter().widgetState = st

	var header *Node
	n.Children(func() {
		th := n.resolvedTheme()
		header = newElement(kindBox).Background(ThemeSurface).FillWidth().Shrink(0)
		header.st.Height = Dim{Mode: DimFixed, Value: th.Metrics.ControlHeight}
		header.st.FontSize = th.Metrics.FontSizeCaption
		header.st.FontWeight = WeightMedium
		header.ensureInter().roles.fontRole = 1

		header.OnPointerDown(func(pe PointerEvent) bool {
			if n.effectiveDisabled() {
				return false
			}
			drag = tableResizeDrag{}
			cr := header.contentRect()
			relX := pe.LocalX - (cr.X - header.abs.X)
			if relX < 0 || relX >= cr.W || cr.W <= 0 {
				return false
			}
			w := weights.Peek()
			idx := -1
			off := 0.0
			for i := range cols {
				cw := cr.W * w[i] / totalW
				if i < len(cols)-1 && cols[i].Resizable && math.Abs(relX-(off+cw)) <= tableResizeHitSlop {
					drag = tableResizeDrag{
						active: true,
						col:    i,
						startX: pe.X,
						startW: append([]float64(nil), w...),
						crW:    cr.W,
						totalW: totalW,
						lastPx: w[i] * (cr.W / totalW),
					}
					return true
				}
				if idx < 0 && relX >= off && relX < off+cw {
					idx = i
				}
				off += cw
			}
			if idx >= 0 && cols[idx].Sortable {
				Batch(func() {
					if sortCol.Peek() == idx {
						sortDesc.Set(!sortDesc.Peek())
					} else {
						sortCol.Set(idx)
						sortDesc.Set(false)
					}
				})
			}
			header.paintChanged()
			return true
		})

		header.OnPointerMove(func(pe PointerEvent) bool {
			if n.effectiveDisabled() || header.effectiveDisabled() {
				return false
			}
			e := header.engine
			if e == nil || e.PointerCapture() != header || !drag.active {
				return false
			}
			i := drag.col
			if i < 0 || i+1 >= len(cols) || len(drag.startW) != len(cols) {
				return true
			}
			if !(drag.crW > 0) || !(drag.totalW > 0) {
				return true
			}
			scale := drag.crW / drag.totalW
			if !(scale > 0) || math.IsNaN(scale) || math.IsInf(scale, 0) {
				return true
			}
			spanPx := (drag.startW[i] + drag.startW[i+1]) * scale
			if !(spanPx > 0) || math.IsNaN(spanPx) || math.IsInf(spanPx, 0) {
				return true
			}
			minI := tableColumnMinWidth(cols[i].MinWidth)
			minJ := tableColumnMinWidth(cols[i+1].MinWidth)
			if spanPx < minI+minJ {
				return true
			}
			targetPx := drag.startW[i]*scale + (pe.X - drag.startX)
			if math.IsNaN(targetPx) {
				return true
			}
			targetPx = clamp(targetPx, minI, spanPx-minJ)
			if targetPx == drag.lastPx {
				return true
			}
			drag.lastPx = targetPx
			next := append([]float64(nil), drag.startW...)
			next[i] = targetPx / scale
			next[i+1] = (spanPx - targetPx) / scale
			weights.Set(next)
			return true
		})

		header.OnPointerUp(func(pe PointerEvent) bool {
			drag = tableResizeDrag{}
			return false
		})

		header.Draw(func(c *Canvas, cr Rect) {
			th := header.resolvedTheme()
			e := header.engine
			col := sortCol.Peek()
			desc := sortDesc.Peek()
			w := weights.Peek()
			x := cr.X
			for i := range cols {
				cw := cr.W * w[i] / totalW
				reserve := 0.0
				if i == col {
					reserve = tableArrowReserve
				}
				tw := max(0.0, cw-2*tableCellPadX-reserve)
				if e != nil {
					e.emitText(c.s, header, cols[i].Title, Rect{X: x + tableCellPadX, Y: cr.Y, W: tw, H: cr.H}, TextStart, th.Muted)
					if i == col {
						arrow := "↑"
						if desc {
							arrow = "↓"
						}
						ar := Rect{X: x + cw - tableCellPadX - tableArrowReserve, Y: cr.Y, W: tableArrowReserve, H: cr.H}
						e.emitText(c.s, header, arrow, ar, TextCenter, th.Muted)
					}
				}
				if i > 0 {
					c.FillRect(Rect{X: x, Y: cr.Y, W: 1, H: cr.H}, th.Border)
				}
				x += cw
			}
			c.FillRect(Rect{X: cr.X, Y: cr.Y + cr.H - 1, W: cr.W, H: 1}, th.Border)
		})

		listNode = List[T, K, *Signal[[]T]](sortedSig, key, func(r ListRow[T]) {
			row := Row().FillWidth().Gap(0)
			row.Children(func() {
				for j := range cols {
					col := cols[j]
					cell := Text(func() string {
						if col.Value == nil {
							return ""
						}
						return col.Value(r.Item())
					}).Width(func() Dim {
						w := weights.Get()
						if j >= len(w) || totalW <= 0 {
							return Percent(0)
						}
						return Percent(w[j] * 100 / totalW)
					}).Shrink(0).MaxLines(1, true)
					cell.st.PaddingLeft = tableCellPadX
					cell.st.PaddingRight = tableCellPadX
				}
			})
		}).Fill().Selection(selIdx)
		if multi {
			listNode.MultiSelect(true)
			if ls, ok := listNode.listData().(*listState[T, K]); ok && ls != nil {
				ls.setOnSelectionChange(onUserSelectionChanged)
			}
		}
		if ls, ok := listNode.listData().(*listState[T, K]); ok && ls != nil {
			ls.copyRowDefault = func(row T) string {
				parts := make([]string, len(cols))
				for j, col := range cols {
					if col.Value != nil {
						parts[j] = col.Value(row)
					}
				}
				return strings.Join(parts, "\t")
			}
		}
	})
	st.header = header
	n.ensureInter().innerList = listNode

	derivedEffect(func() {
		_ = weights.Get()
		if header != nil {
			header.paintChanged()
			if e := header.engine; e != nil {
				e.markNodeLayout(header, false)
			}
		}
		if listNode != nil {
			listNode.paintChanged()
			if e := listNode.engine; e != nil {
				e.markNodeLayout(listNode, false)
			}
		}
		n.layoutDirty = true
		if e := n.engine; e != nil {
			e.markNodeLayout(n, false)
		}
	})

	switch x := any(items).(type) {
	case func() []T:
		derivedEffect(func() { srcSig.Set(append([]T(nil), x()...)) })
	case *Signal[[]T]:
		derivedEffect(func() { srcSig.Set(append([]T(nil), x.Get()...)) })
	case *Memo[[]T]:
		derivedEffect(func() { srcSig.Set(append([]T(nil), x.Get()...)) })
	}

	// Compute sorted copy from srcSig/sortCol/sortDesc. Never reads sortedSig,
	// so writing sortedSig cannot re-trigger this effect.
	derivedEffect(func() {
		src := srcSig.Get()
		colIdx := sortCol.Get()
		desc := sortDesc.Get()
		out := append([]T(nil), src...)
		if colIdx >= 0 && colIdx < len(cols) {
			col := cols[colIdx]
			if col.Less != nil {
				less := col.Less
				sort.SliceStable(out, func(i, j int) bool {
					if desc {
						return less(out[j], out[i])
					}
					return less(out[i], out[j])
				})
			} else {
				type keyed struct {
					item T
					s    string
				}
				ks := make([]keyed, len(src))
				for i, it := range src {
					var s string
					if col.Value != nil {
						s = col.Value(it)
					}
					ks[i] = keyed{item: it, s: s}
				}
				sort.SliceStable(ks, func(i, j int) bool {
					if desc {
						return ks[i].s > ks[j].s
					}
					return ks[i].s < ks[j].s
				})
				for i, kv := range ks {
					out[i] = kv.item
				}
			}
		}
		sortGen++
		sortedSig.Set(out)
	})

	if !multi {
		// selIdx -> selected: reads sortedSig via Peek so a re-sort never maps a
		// stale index to a different key and overwrites the external selection.
		derivedEffect(func() {
			idx := selIdx.Get()
			if selected == nil || idx < 0 {
				return
			}
			sorted := sortedSig.Peek()
			if idx >= len(sorted) {
				return
			}
			k := key(sorted[idx])
			if selected.Peek() != k {
				selected.Set(k)
			}
		})

		// selected + sorted -> selIdx: remaps key position on external key change
		// or re-sort, and clears only the row highlight when the key disappears.
		if selected != nil {
			derivedEffect(func() {
				k := selected.Get()
				sorted := sortedSig.Get()
				found := -1
				for i, it := range sorted {
					if key(it) == k {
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

	// Multi-select external sync: own writebacks echo with the same sort
	// generation and keys, leaving the cursor/anchor untouched; external
	// selected updates or re-sorts remap selected indices in visible order
	// and prune only the internal highlight when keys disappear.
	derivedEffect(func() {
		sorted := sortedSig.Get()
		ls, _ := listNode.listData().(*listState[T, K])
		if ls == nil {
			return
		}
		prevCursor := selIdx.Peek()
		if multiSel != nil {
			keys := multiSel.Get()
			if sortGen == lastWriteSortGen && slices.Equal(keys, lastWriteKeys) {
				return
			}
			want := make(map[K]struct{}, len(keys))
			for _, k := range keys {
				want[k] = struct{}{}
			}
			idxs := make([]int, 0, len(want))
			seen := make(map[K]struct{}, len(want))
			cursor := -1
			for i, it := range sorted {
				k := key(it)
				if _, ok := want[k]; !ok {
					continue
				}
				if _, dup := seen[k]; dup {
					continue
				}
				seen[k] = struct{}{}
				idxs = append(idxs, i)
				if cursor < 0 {
					cursor = i
				}
			}
			ls.setSelectionIndices(idxs, cursor)
			if cursor >= 0 && prevCursor != cursor {
				ls.setPendingScroll(listPendingEnsure, cursor)
				if e := ls.n.engine; e != nil {
					e.layoutNodeChanged(ls.n, false)
				}
			}
			return
		}
		idxs := make([]int, 0, len(tableKeys))
		seen := make(map[K]struct{}, len(tableKeys))
		for i, it := range sorted {
			if _, ok := tableKeys[key(it)]; !ok {
				continue
			}
			if _, dup := seen[key(it)]; dup {
				continue
			}
			seen[key(it)] = struct{}{}
			idxs = append(idxs, i)
		}
		cursor := -1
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

// TableSort programmatically sorts a Table by the given 0-based column index.
// descending defaults to false. Unlike header clicks, TableSort works on any
// valid column regardless of its Sortable flag. Out-of-range column indices
// and non-Table nodes (including nil) are ignored without panicking.
func (n *Node) TableSort(column int, descending ...bool) *Node {
	if n == nil || n.inter == nil {
		return n
	}
	st, ok := n.inter.widgetState.(*tableState)
	if !ok || st == nil || column < 0 || column >= st.colCount {
		return n
	}
	desc := false
	if len(descending) > 0 {
		desc = descending[0]
	}
	Batch(func() {
		st.sortCol.Set(column)
		st.sortDesc.Set(desc)
	})
	if st.header != nil {
		st.header.paintChanged()
	}
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, false)
	}
	n.paintChanged()
	return n
}
