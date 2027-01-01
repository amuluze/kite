package ui

import (
	"math"
	"sort"
	"strings"
)

// listBridge abstracts the generic virtualized list controller stored in the
// non-generic nodeInteraction side table so ordinary Scroll nodes stay compact.
type listBridge interface {
	rowHeightValue() float64
	totalItemCount() int
	syncAndPlaceList(e *Engine, cr Rect)
	handleListKey(ev KeyEvent) bool
	handleRowClick(idx int, mods Modifiers)
	isListIndexSelected(idx int) bool
	listRowMeta(child *Node) (idx int, selected bool, setSize int, ok bool)
	pressListRowNode(child *Node) bool
	paintListSelection(e *Engine, s *Scene, clip Rect)
	paintListFocusRing(n *Node, s *Scene)
	copySelectionText() (string, bool)
	canSelectAllRows() bool
	selectAllRows() bool
}

func (n *Node) listData() listBridge {
	if n == nil || n.inter == nil {
		return nil
	}
	return n.inter.list
}

// ListRow is the row handle passed to List's row builder. It is a lightweight
// value handle around two signals owned by the row scope: read Index() or Item()
// inside reactive bindings (Text(func() string ...), Textf args, Style, etc.)
// so a row updates its label without being rebuilt when its position or item
// value changes. ItemSignal returns the underlying item signal for direct
// binding. Rows are keyed by key: keys overlapping the new window keep their
// row owner, nodes and input state while indexSig/itemSig update in place.
type ListRow[T any] struct {
	indexSig *Signal[int]
	itemSig  *Signal[T]
}

// Index returns the row's current 0-based index in items. When called inside a
// binding or computation it subscribes to index changes (so reordering updates
// the binding without rebuilding the row). Outside a computation it returns a
// snapshot read.
func (r ListRow[T]) Index() int {
	if r.indexSig == nil {
		return 0
	}
	return r.indexSig.Get()
}

// Item returns the current item for this row key. When called inside a binding
// it subscribes to item value changes for this key without rebuilding the row.
func (r ListRow[T]) Item() T {
	if r.itemSig == nil {
		var zero T
		return zero
	}
	return r.itemSig.Get()
}

// ItemSignal returns the row's item signal directly. Callers may pass derived
// strings via closures into Text or TextInput bindings. The signal is replaced
// per row lifetime (one signal instance per mounted row key slot).
func (r ListRow[T]) ItemSignal() *Signal[T] {
	return r.itemSig
}

type listSlot[T any, K comparable] struct {
	key      K
	idx      int
	pos      int // index in ls.slots from last sync
	node     *Node
	ro       *owner
	indexSig *Signal[int]
	itemSig  *Signal[T]
	itemsGen uint64
}

const (
	listPendingNone = iota
	listPendingEnsure
	listPendingScrollTo
)

type listState[T any, K comparable] struct {
	n          *Node
	keyOf      func(T) K
	rowBuilder func(ListRow[T])

	rowH     float64
	overscan int
	items    []T
	itemsGen uint64

	windowStart  int
	slots        []*listSlot[T, K]
	nextSlots    []*listSlot[T, K]
	byKey        map[K]*listSlot[T, K]
	nextByKey    map[K]*listSlot[T, K]
	used         []bool
	rowIdxByNode map[*Node]int

	multi             bool
	selSig            *Signal[int]
	selectedSet       map[int]struct{}
	anchor            int
	onSelectionChange func()

	copyRowDefault func(T) string
	copyRowCustom  func(T) string
	// copyRowAdapter adapts a public row callback (func(T) string of a wrapper
	// component's item type) to the inner List's item type when they differ
	// (e.g. Tree wraps T inside treeVisibleItem). Returns nil on type mismatch.
	copyRowAdapter func(fn any) func(T) string

	typeahead bool

	pendingMode  int
	pendingIndex int
}

// List creates a virtualized vertical list inside a Scroll container. Only rows
// intersecting the viewport plus `overscan` extra rows above and below (default
// 3, configurable via Overscan) are mounted; scrolling disposes rows that leave
// the window along with their row owner and cleanups, and mounts entering rows.
//
// Row identity is keyed by key(item) among mounted rows: overlapping keys keep
// their row *Node and row owner across scroll and reorder, while row.Index() and
// row.Item() signals update in place. Row builders run once per newly mounted
// key slot (unlike Each which rebuilds a row when its item value changes under
// the same key). T is not required to be comparable.
//
// v0.5 supports fixed row heights (RowHeight, default Theme.Metrics.RowHeight)
// with O(1) offset math and exact scrollMax; variable estimated row heights are
// out of scope. Callers must give the List a definite viewport Height or .Fill()
// (otherwise a natural viewport up to 240 pt is used). List manages its own row
// children: do not call .Children() on the returned node. Slices supplied as
// items are treated as read-only and never copied per update (or mutated by
// List); update items via a new slice on a Signal/Memo for immutable updates.
func List[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(ListRow[T])) *Node {
	n := newElement(kindScroll)
	n.dir = Vertical
	th := n.resolvedTheme()
	rowH := 24.0
	if th != nil && th.Metrics.RowHeight > 0 {
		rowH = th.Metrics.RowHeight
	}
	ls := &listState[T, K]{
		n:            n,
		keyOf:        key,
		rowBuilder:   row,
		rowH:         rowH,
		overscan:     3,
		slots:        make([]*listSlot[T, K], 0, 32),
		nextSlots:    make([]*listSlot[T, K], 0, 32),
		byKey:        make(map[K]*listSlot[T, K], 64),
		nextByKey:    make(map[K]*listSlot[T, K], 64),
		rowIdxByNode: make(map[*Node]int, 64),
		selSig:       NewSignal(-1),
		selectedSet:  make(map[int]struct{}),
		anchor:       -1,
	}
	if key == nil {
		panic("ui: List key function must not be nil")
	}
	if row == nil {
		panic("ui: List row builder must not be nil")
	}
	if _, isStr := any(*new(T)).(string); isStr {
		ls.copyRowDefault = func(v T) string { return any(v).(string) }
	}
	n.ensureInter().list = ls

	switch x := any(items).(type) {
	case []T:
		ls.items = x
	case func() []T:
		ls.bindReactiveItems(n, func() []T { return x() })
	case *Signal[[]T]:
		ls.bindReactiveItems(n, x.Get)
	case *Memo[[]T]:
		ls.bindReactiveItems(n, x.Get)
	default:
		// Nil interface or unexpected type: treat as empty list (ListValue type
		// set prevents other compile-time types).
		ls.items = nil
	}
	return n
}

func (ls *listState[T, K]) bindReactiveItems(n *Node, read func() []T) {
	// Bind the subscription to the List's owner so removing the List stops it.
	prev := captureContext()
	currentOwner = n.owner
	curEngine = n.engine
	NewEffect(func() {
		ls.items = read()
		ls.itemsGen++
		ls.pruneSelection()
		if ls.anchor >= len(ls.items) {
			ls.anchor = len(ls.items) - 1
		}
		if n.engine != nil {
			n.engine.layoutNodeChanged(n, true)
		}
	})
	prev.restore()
}

func (ls *listState[T, K]) pruneSelection() {
	total := len(ls.items)
	for k := range ls.selectedSet {
		if k < 0 || k >= total {
			delete(ls.selectedSet, k)
		}
	}
}

func (ls *listState[T, K]) rowHeightValue() float64 { return ls.rowH }
func (ls *listState[T, K]) totalItemCount() int     { return len(ls.items) }

func (ls *listState[T, K]) buildSlot(idx int, item T, k K) *listSlot[T, K] {
	n := ls.n
	ro := newOwner(n.owner)
	indexSig := NewSignal(idx)
	itemSig := NewSignalFunc[T](item, safeEqual[T])
	holder := &Node{kind: kindBox, dir: Vertical, engine: n.engine, theme: n.theme, owner: ro, st: defaultStyleFor(n.theme)}

	completed := false
	prev := captureContext()
	currentOwner = ro
	curEngine = n.engine
	curBuilder = &builder{engine: n.engine, parent: holder, owner: ro, prev: prev.builder}
	defer func() {
		prev.restore()
		if !completed {
			for _, c := range holder.children {
				markDetached(c)
			}
			ro.dispose()
		}
	}()
	ls.rowBuilder(ListRow[T]{indexSig: indexSig, itemSig: itemSig})
	completed = true

	built := holder.children
	var rowNode *Node
	if len(built) == 1 && built[0].kind != kindDynamic {
		rowNode = built[0]
		rowNode.parent = n
	} else {
		rowNode = &Node{kind: kindBox, dir: Vertical, engine: n.engine, theme: n.theme, owner: ro, st: defaultStyleFor(n.theme)}
		rowNode.parent = n
		rowNode.children = built
		for _, c := range rowNode.children {
			c.parent = rowNode
		}
	}
	rowNode.st.Height = Dim{Mode: DimFixed, Value: ls.rowH}
	rowNode.layoutDirty = true
	rowNode.measureDirty = true

	return &listSlot[T, K]{key: k, idx: idx, node: rowNode, ro: ro, indexSig: indexSig, itemSig: itemSig, itemsGen: ls.itemsGen}
}

func (ls *listState[T, K]) computeWindow(cr Rect) (start, end int) {
	total := len(ls.items)
	if total == 0 || cr.H <= 0 || cr.W <= 0 || ls.rowH <= 0 {
		return 0, 0
	}
	firstVis := int(math.Floor(ls.n.scrollY / ls.rowH))
	firstVis = max(0, min(firstVis, total-1))
	lastVisEx := int(math.Ceil((ls.n.scrollY + cr.H) / ls.rowH))
	lastVisEx = max(firstVis, min(lastVisEx, total))
	start = max(0, firstVis-ls.overscan)
	end = min(total, lastVisEx+ls.overscan)
	return start, end
}

func (ls *listState[T, K]) syncSlots(cr Rect) {
	start, end := ls.computeWindow(cr)
	n := ls.n

	Batch(func() {
		if cap(ls.used) < len(ls.slots) {
			ls.used = make([]bool, len(ls.slots))
		} else {
			ls.used = ls.used[:len(ls.slots)]
			clear(ls.used)
		}
		clear(ls.nextByKey)
		next := ls.nextSlots[:0]

		for i := start; i < end; i++ {
			item := ls.items[i]
			k := ls.keyOf(item)
			_, dupKey := ls.nextByKey[k]
			var slot *listSlot[T, K]
			if !dupKey {
				if old := ls.byKey[k]; old != nil && old.pos >= 0 && old.pos < len(ls.used) && !ls.used[old.pos] {
					slot = old
					ls.used[old.pos] = true
				}
			}
			if slot != nil {
				if slot.idx != i {
					slot.idx = i
					slot.indexSig.Set(i)
				}
				if slot.itemsGen != ls.itemsGen {
					slot.itemsGen = ls.itemsGen
					slot.itemSig.Set(item)
				}
				if slot.node.st.Height.Value != ls.rowH || slot.node.st.Height.Mode != DimFixed {
					slot.node.st.Height = Dim{Mode: DimFixed, Value: ls.rowH}
					slot.node.layoutDirty = true
				}
			} else {
				slot = ls.buildSlot(i, item, k)
			}
			next = append(next, slot)
			if _, exists := ls.nextByKey[k]; !exists {
				ls.nextByKey[k] = slot
			}
		}

		// Dispose rows that are no longer in the window; move focus to the List
		// container (roving focus) if focus was inside a disposed row.
		e := n.engine
		for j, old := range ls.slots {
			if ls.used[j] {
				continue
			}
			if e != nil && e.focused != nil && nodeWithinSubtree(old.node, e.focused) {
				e.setFocused(n)
			}
			markDetached(old.node)
			old.ro.dispose()
		}

		// Rebuild List direct children in window order; recycle backing slices.
		out := ls.n.children[:0]
		for j, s := range next {
			s.pos = j
			s.node.parent = n
			s.node.detached = false
			out = append(out, s.node)
		}
		ls.n.children = out
		ls.windowStart = start

		oldSlotsBacking := ls.slots
		clear(oldSlotsBacking)
		ls.nextSlots = oldSlotsBacking[:0]
		ls.slots = next

		oldByKey := ls.byKey
		ls.byKey = ls.nextByKey
		ls.nextByKey = oldByKey
		clear(ls.nextByKey)

		clear(ls.rowIdxByNode)
		for _, s := range ls.slots {
			ls.rowIdxByNode[s.node] = s.idx
		}
	})

	if e := n.engine; e != nil {
		e.dropDetached()
		n.paintChanged()
	}
}

func nodeWithinSubtree(ancestor, target *Node) bool {
	for p := target; p != nil; p = p.parent {
		if p == ancestor {
			return true
		}
	}
	return false
}

func (ls *listState[T, K]) applyPendingScroll(cr Rect) {
	if ls.pendingMode == listPendingNone {
		return
	}
	total := len(ls.items)
	if total > 0 && cr.H > 0 {
		idx := max(0, min(ls.pendingIndex, total-1))
		if ls.pendingMode == listPendingEnsure {
			rowTop := float64(idx) * ls.rowH
			rowBottom := rowTop + ls.rowH
			y := ls.n.scrollY
			if rowTop < y {
				y = rowTop
			} else if rowBottom > y+cr.H {
				y = rowBottom - cr.H
			}
			if ny := clamp(y, 0, ls.n.scrollMax); ny != ls.n.scrollY {
				ls.n.scrollY = ny
				scrollbarActivity(ls.n, scrollbarIdleDelay)
			}
		} else if ls.pendingMode == listPendingScrollTo {
			if ny := clamp(float64(idx)*ls.rowH, 0, ls.n.scrollMax); ny != ls.n.scrollY {
				ls.n.scrollY = ny
				scrollbarActivity(ls.n, scrollbarIdleDelay)
			}
			ls.n.scrollFollow = false
		}
	}
	ls.pendingMode = listPendingNone
}

func (ls *listState[T, K]) syncAndPlaceList(e *Engine, cr Rect) {
	total := len(ls.items)
	contentH := float64(total) * ls.rowH
	n := ls.n
	n.scrollMax = math.Max(0, contentH-cr.H)
	n.scrollXMax = 0
	n.scrollX = 0
	if n.scrollFollow {
		n.scrollY = n.scrollMax
	} else {
		n.scrollY = clamp(n.scrollY, 0, n.scrollMax)
	}
	ls.applyPendingScroll(cr)
	ls.syncSlots(cr)
	for _, slot := range ls.slots {
		r := Rect{
			X: cr.X,
			Y: cr.Y + float64(slot.idx)*ls.rowH - n.scrollY,
			W: cr.W,
			H: ls.rowH,
		}
		e.placeTree(slot.node, r)
	}
}

func (ls *listState[T, K]) isListIndexSelected(idx int) bool {
	_, ok := ls.selectedSet[idx]
	return ok
}

func (ls *listState[T, K]) listRowMeta(child *Node) (idx int, selected bool, setSize int, ok bool) {
	if child == nil || ls.n.children == nil {
		return 0, false, 0, false
	}
	// Direct row child check via parent identity.
	if child.parent != ls.n {
		return 0, false, 0, false
	}
	i, found := ls.rowIdxByNode[child]
	if !found {
		return 0, false, 0, false
	}
	return i, ls.isListIndexSelected(i), len(ls.items), true
}

func (ls *listState[T, K]) pressListRowNode(child *Node) bool {
	idx, _, _, ok := ls.listRowMeta(child)
	if !ok || ls.n.effectiveDisabled() {
		return false
	}
	ls.handleRowClick(idx, 0)
	if e := ls.n.engine; e != nil {
		e.setFocused(ls.n)
		e.invalidateNow()
	}
	return true
}

func (ls *listState[T, K]) handleRowClick(idx int, mods Modifiers) {
	if idx < 0 || idx >= len(ls.items) || ls.n.effectiveDisabled() {
		return
	}
	if ls.multi {
		switch {
		case mods&ModShift != 0:
			a := ls.anchor
			if a < 0 || a >= len(ls.items) {
				if cur := ls.selSig.Peek(); cur >= 0 && cur < len(ls.items) {
					a = cur
				} else {
					a = idx
				}
			}
			lo, hi := min(a, idx), max(a, idx)
			clear(ls.selectedSet)
			for k := lo; k <= hi; k++ {
				ls.selectedSet[k] = struct{}{}
			}
			ls.selSig.Set(idx)
		case mods&(ModCmd|ModCtrl) != 0:
			if _, on := ls.selectedSet[idx]; on {
				delete(ls.selectedSet, idx)
			} else {
				ls.selectedSet[idx] = struct{}{}
			}
			ls.selSig.Set(idx)
		default:
			clear(ls.selectedSet)
			ls.selectedSet[idx] = struct{}{}
			ls.anchor = idx
			ls.selSig.Set(idx)
		}
	} else {
		clear(ls.selectedSet)
		ls.selectedSet[idx] = struct{}{}
		ls.anchor = idx
		ls.selSig.Set(idx)
	}
	if ls.n.engine != nil {
		ls.n.engine.invalidateNow()
	}
	ls.n.paintChanged()
	if ls.onSelectionChange != nil {
		ls.onSelectionChange()
	}
}

func (ls *listState[T, K]) handleListKey(ev KeyEvent) bool {
	total := len(ls.items)
	if total == 0 || ls.n.effectiveDisabled() {
		return false
	}
	if ls.multi && isModKeyEvent(ev, "a") {
		return ls.selectAllRows()
	}
	if ev.Key != "" {
		if e := ls.n.engine; e != nil {
			e.clearTypeahead(ls.n)
		}
	}
	switch ev.Key {
	case "Up", "Down", "Home", "End", "PageUp", "PageDown":
	default:
		if ls.typeahead && ev.Key == "" && ev.Text != "" && ev.Mods&(ModCmd|ModCtrl|ModAlt) == 0 {
			return ls.handleListTypeahead(ev.Text)
		}
		return false
	}
	cur := ls.selSig.Peek()
	next := cur
	rowH := ls.rowH
	if rowH <= 0 {
		rowH = 1
	}
	pageStep := max(1, int(ls.n.contentRect().H/rowH)-1)
	switch ev.Key {
	case "Up":
		if cur <= 0 {
			next = 0
		} else {
			next = cur - 1
		}
	case "Down":
		if cur < 0 {
			next = 0
		} else {
			next = min(total-1, cur+1)
		}
	case "PageUp":
		if cur <= 0 {
			next = 0
		} else {
			next = max(0, cur-pageStep)
		}
	case "PageDown":
		if cur < 0 {
			next = min(total-1, pageStep)
		} else {
			next = min(total-1, cur+pageStep)
		}
	case "Home":
		next = 0
	case "End":
		next = total - 1
	}

	return ls.commitListKeyboardSelection(next, ls.multi && ev.Mods&ModShift != 0)
}

// commitListKeyboardSelection applies a keyboard-driven cursor move to row next
// (collapsing a range from the anchor when shiftExtend is true, otherwise
// selecting just next), ensures it is scrolled into view, refreshes layout/paint
// and notifies selection observers.
func (ls *listState[T, K]) commitListKeyboardSelection(next int, shiftExtend bool) bool {
	total := len(ls.items)
	if total == 0 || next < 0 || next >= total {
		return false
	}
	if ls.multi && shiftExtend {
		a := ls.anchor
		if a < 0 || a >= total {
			if cur := ls.selSig.Peek(); cur >= 0 && cur < total {
				a = cur
			} else {
				a = next
			}
		}
		lo, hi := min(a, next), max(a, next)
		clear(ls.selectedSet)
		for k := lo; k <= hi; k++ {
			ls.selectedSet[k] = struct{}{}
		}
		ls.selSig.Set(next)
	} else {
		clear(ls.selectedSet)
		ls.selectedSet[next] = struct{}{}
		ls.anchor = next
		ls.selSig.Set(next)
	}

	ls.pendingMode = listPendingEnsure
	ls.pendingIndex = next
	ls.n.scrollFollow = false
	if e := ls.n.engine; e != nil {
		e.ensureLayout()
	}
	ls.applyPendingScroll(ls.n.contentRect())
	if e := ls.n.engine; e != nil {
		e.markNodeLayout(ls.n, false)
		e.invalidateNow()
	}
	ls.n.paintChanged()
	if ls.onSelectionChange != nil {
		ls.onSelectionChange()
	}
	return true
}

func (ls *listState[T, K]) setOnSelectionChange(fn func()) {
	ls.onSelectionChange = fn
}

func (ls *listState[T, K]) setCopyTextFn(fn any) {
	switch f := fn.(type) {
	case nil:
		ls.copyRowCustom = nil
	case func(T) string:
		ls.copyRowCustom = f
	default:
		if ls.copyRowAdapter != nil {
			if adapted := ls.copyRowAdapter(fn); adapted != nil {
				ls.copyRowCustom = adapted
			}
		}
	}
}

func (ls *listState[T, K]) rowCopyTextFunc() func(T) string {
	if ls.copyRowCustom != nil {
		return ls.copyRowCustom
	}
	return ls.copyRowDefault
}

func (ls *listState[T, K]) copySelectionText() (string, bool) {
	fn := ls.rowCopyTextFunc()
	if fn == nil || ls.n.effectiveDisabled() {
		return "", false
	}
	idxs := ls.selectedIndices()
	if len(idxs) == 0 {
		return "", false
	}
	lines := make([]string, 0, len(idxs))
	for _, idx := range idxs {
		lines = append(lines, fn(ls.items[idx]))
	}
	return strings.Join(lines, "\n"), true
}

func (ls *listState[T, K]) canSelectAllRows() bool {
	return ls.multi && len(ls.items) > 0 && !ls.n.effectiveDisabled()
}

func (ls *listState[T, K]) selectAllRows() bool {
	if !ls.canSelectAllRows() {
		return false
	}
	clear(ls.selectedSet)
	for i := range ls.items {
		ls.selectedSet[i] = struct{}{}
	}
	cur := ls.selSig.Peek()
	if cur < 0 || cur >= len(ls.items) {
		cur = 0
		ls.selSig.Set(cur)
	}
	ls.n.paintChanged()
	if e := ls.n.engine; e != nil {
		e.invalidateNow()
	}
	if ls.onSelectionChange != nil {
		ls.onSelectionChange()
	}
	return true
}

// isModKeyEvent reports whether ev carries Cmd or Ctrl (without Alt) and matches
// the single letter ch (case-insensitive), accepting either Text or Key forms.
func isModKeyEvent(ev KeyEvent, ch string) bool {
	if ev.Mods&(ModCmd|ModCtrl) == 0 || ev.Mods&ModAlt != 0 {
		return false
	}
	s := ev.Text
	if s == "" {
		s = ev.Key
	}
	return strings.EqualFold(s, ch)
}

// setSelectionIndices replaces the internal multi-select set with the given
// indices and moves the selection cursor to cursor (negative indices are
// ignored, negative cursors become -1). Indices are not clamped to len(items)
// so the bridge may run before the List item effect syncs; selectedIndices and
// pruneSelection filter stale entries. Used by tree-style multi-select bridges;
// never fires the user-selection callback.
func (ls *listState[T, K]) setSelectionIndices(indices []int, cursor int) {
	clear(ls.selectedSet)
	for _, idx := range indices {
		if idx >= 0 {
			ls.selectedSet[idx] = struct{}{}
		}
	}
	if cursor < 0 {
		cursor = -1
	}
	ls.anchor = cursor
	if ls.selSig.Peek() != cursor {
		ls.selSig.Set(cursor)
	}
	ls.n.paintChanged()
}

func (ls *listState[T, K]) paintListSelection(e *Engine, s *Scene, clip Rect) {
	if len(ls.selectedSet) == 0 {
		return
	}
	cr := ls.n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	th := ls.n.resolvedTheme()
	col := th.Accent.WithAlpha(0.2)
	for _, slot := range ls.slots {
		if _, ok := ls.selectedSet[slot.idx]; !ok {
			continue
		}
		r := Rect{X: cr.X, Y: cr.Y + float64(slot.idx)*ls.rowH - ls.n.scrollY, W: cr.W, H: ls.rowH}
		if rectsOverlap(r, clip) {
			s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: r, Color: col})
		}
	}
}

func (ls *listState[T, K]) paintListFocusRing(n *Node, s *Scene) {
	if !n.focused || n.effectiveDisabled() {
		return
	}
	cr := n.contentRect()
	th := n.resolvedTheme()
	s.Ops = append(s.Ops, Op{
		Kind:   OpStrokeRect,
		Rect:   cr.Inset(1),
		Radius: n.st.Radius,
		Color:  th.Focus,
		Width:  1,
	})
}

// ---------------------------------------------------------------------------
// Public List chain and geometry methods on Node (only affect List nodes)
// ---------------------------------------------------------------------------

// RowHeight sets the fixed row height in points for a virtualized List. Heights
// <= 0 are ignored. Only affects List containers (created by List); other nodes
// are unchanged. Fixed row height gives O(1) offsets and exact scrollbar extent.
func (n *Node) RowHeight(h float64) *Node {
	if n != nil && n.inter != nil && n.inter.innerList != nil && n.listData() == nil {
		n.inter.innerList.RowHeight(h)
		return n
	}
	ls := listConfigOf(n)
	if ls == nil || h <= 0 || ls.rowHeightValue() == h {
		return n
	}
	ls.setRowHeight(h)
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, true)
	}
	return n
}

// Overscan sets how many extra rows beyond the visible window are mounted above
// and below (default 3; negative values clamp to 0). Only affects List.
func (n *Node) Overscan(count int) *Node {
	if ml := n.measuredListData(); ml != nil {
		ml.setOverscan(count)
		return n
	}
	ls := listConfigOf(n)
	if ls == nil {
		return n
	}
	if count < 0 {
		count = 0
	}
	ls.setOverscan(count)
	if n.engine != nil {
		if n.abs.H > 0 {
			ls.syncSlotsNow(n.contentRect())
		}
		n.engine.layoutNodeChanged(n, true)
	}
	return n
}

// Selection binds a List's active/selected index to sig (-1 means no active
// selection). In single-select mode it is the selected row index; in MultiSelect
// mode it is the keyboard cursor index while SelectedIndices reports the full
// selected set. Passing nil detaches external binding and uses an internal signal.
func (n *Node) Selection(sig *Signal[int]) *Node {
	ls := listConfigOf(n)
	if ls == nil {
		return n
	}
	if sig == nil {
		ls.bindSelectionSignal(NewSignal(-1))
	} else {
		ls.bindSelectionSignal(sig)
	}
	return n
}

// MultiSelect enables or disables multiple selection on a List (default true
// when called with no argument). In multi-select mode Shift+Click and
// Shift+Up/Down select ranges from the anchor, and Cmd/Ctrl+Click toggles rows.
func (n *Node) MultiSelect(on ...bool) *Node {
	ls := listConfigOf(n)
	if ls == nil {
		return n
	}
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	ls.setMultiSelect(v)
	if n.engine != nil {
		n.engine.invalidateNow()
	}
	return n
}

// SelectedIndices returns a sorted copy of the currently selected item indices
// in [0, len(items)). In single-select mode it contains 0 or 1 element.
func (n *Node) SelectedIndices() []int {
	ls := listConfigOf(n)
	if ls == nil {
		return []int{}
	}
	return ls.selectedIndices()
}

// CopyText sets the per-row text formatter used when copying selected rows of a
// List, Table/TableMulti or Tree/TreeMulti to the clipboard via Cmd/Ctrl+C or the
// built-in MenuActionCopy command. fn must be func(T) string matching the item
// type T of that component; passing nil restores the component default (Table
// joins column Value texts with tabs; Tree/TreeMulti uses label; string List uses
// the string item itself, while non-string List without CopyText is not copyable
// by row). Unsupported non-nil types are ignored. On a Table/Tree outer wrapper
// node it forwards to the inner List. Selected rows are joined in their current
// visual order with '\n' separators and no trailing newline.
func (n *Node) CopyText(fn any) *Node {
	if n == nil {
		return n
	}
	if n.listData() != nil {
		if ls := listConfigOf(n); ls != nil {
			ls.setCopyTextFn(fn)
		}
		return n
	}
	if n.inter != nil && n.inter.innerList != nil {
		n.inter.innerList.CopyText(fn)
	}
	return n
}

// Typeahead enables or disables type-ahead prefix jumping for a
// List, Table/TableMulti or Tree/TreeMulti (default off; calling with no argument
// enables it). On outer Table/Tree wrapper nodes it forwards to the inner List;
// other node types are unchanged.
//
// When enabled and the inner list is focused, printable text typed without
// Cmd/Ctrl/Alt jumps the keyboard cursor and selection to matching visible items
// using the same 700ms case-insensitive prefix buffer and repeated-character
// cycling rules as Select. Named keys (Up/Down/PageUp/PageDown/Home/End/Left/
// Right/Enter, etc.), focus changes and modifier shortcuts reset the buffer and
// are never consumed by typeahead; unmatched input leaves selection unchanged
// and clears the buffer. Match labels come from the row copy-text formatter
// (CopyText override first, else component default: string List item itself,
// Table tab-joined column values, Tree label; non-string List without CopyText
// falls back to fmt.Sprint). A match behaves like arrow-key navigation (single
// selection even in MultiSelect, selection signal sync and scroll-into-view).
func (n *Node) Typeahead(on ...bool) *Node {
	if n == nil {
		return n
	}
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	if ls := listConfigOf(n); ls != nil {
		ls.setTypeahead(v)
		if n.engine != nil {
			n.engine.invalidateNow()
		}
		return n
	}
	if n.inter != nil && n.inter.innerList != nil {
		n.inter.innerList.Typeahead(v)
	}
	return n
}

// EnsureVisible scrolls a List's vertical offset by the minimum amount needed
// so row index is inside the viewport (clamped to [0, len(items))). Does not
// change selection. Non-List nodes ignore it.
func (n *Node) EnsureVisible(index int) *Node {
	ls := listConfigOf(n)
	if ls == nil {
		return n
	}
	ls.setPendingScroll(listPendingEnsure, index)
	ls.applyPendingNow()
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, false)
	}
	return n
}

// ScrollToIndex scrolls a List so row index sits at the top of the viewport
// (clamped to valid scroll range) without changing selection. Non-List nodes
// ignore it.
func (n *Node) ScrollToIndex(index int) *Node {
	ls := listConfigOf(n)
	if ls == nil {
		return n
	}
	ls.setPendingScroll(listPendingScrollTo, index)
	ls.applyPendingNow()
	if n.engine != nil {
		n.engine.cancelSmoothScrollForNode(n)
		scrollbarActivity(n, scrollbarIdleDelay)
		n.engine.markProgrammaticScroll()
		n.engine.layoutNodeChanged(n, false)
	}
	return n
}

// listConfigOps abstracts configuration mutations for Node chain methods.
type listConfigOps interface {
	rowHeightValue() float64
	setRowHeight(h float64)
	setOverscan(count int)
	syncSlotsNow(cr Rect)
	bindSelectionSignal(sig *Signal[int])
	setMultiSelect(v bool)
	selectedIndices() []int
	setPendingScroll(mode, index int)
	applyPendingNow()
	setCopyTextFn(fn any)
	setTypeahead(v bool)
}

func listConfigOf(n *Node) listConfigOps {
	if n == nil || n.kind != kindScroll {
		return nil
	}
	ls, _ := n.listData().(listConfigOps)
	return ls
}

func (ls *listState[T, K]) setRowHeight(h float64) {
	ls.rowH = h
	for _, s := range ls.slots {
		s.node.st.Height = Dim{Mode: DimFixed, Value: h}
		s.node.layoutDirty = true
	}
}
func (ls *listState[T, K]) setOverscan(count int) { ls.overscan = count }
func (ls *listState[T, K]) setTypeahead(v bool) {
	ls.typeahead = v
	if !v && ls.n != nil && ls.n.engine != nil {
		ls.n.engine.clearTypeahead(ls.n)
	}
}
func (ls *listState[T, K]) syncSlotsNow(cr Rect) { ls.syncSlots(cr) }
func (ls *listState[T, K]) setMultiSelect(v bool) {
	ls.multi = v
	if !v {
		// Collapse selection to current active index (or none).
		clear(ls.selectedSet)
		cur := ls.selSig.Peek()
		if cur >= 0 && cur < len(ls.items) {
			ls.selectedSet[cur] = struct{}{}
			ls.anchor = cur
		} else {
			ls.anchor = -1
		}
	}
}
func (ls *listState[T, K]) selectedIndices() []int {
	out := make([]int, 0, len(ls.selectedSet))
	for k := range ls.selectedSet {
		if k >= 0 && k < len(ls.items) {
			out = append(out, k)
		}
	}
	sort.Ints(out)
	return out
}
func (ls *listState[T, K]) setPendingScroll(mode, index int) {
	ls.pendingMode = mode
	ls.pendingIndex = index
}
func (ls *listState[T, K]) applyPendingNow() {
	ls.applyPendingScroll(ls.n.contentRect())
}
func (ls *listState[T, K]) bindSelectionSignal(sig *Signal[int]) {
	ls.selSig = sig
	prev := captureContext()
	currentOwner = ls.n.owner
	curEngine = ls.n.engine
	initial := sig.Peek()
	if initial >= 0 && initial < len(ls.items) {
		ls.anchor = initial
	}
	NewEffect(func() {
		v := sig.Get()
		if !ls.multi {
			clear(ls.selectedSet)
			if v >= 0 && v < len(ls.items) {
				ls.selectedSet[v] = struct{}{}
			}
			if ls.anchor < 0 || ls.anchor >= len(ls.items) {
				ls.anchor = v
			}
		}
		ls.n.paintChanged()
	})
	prev.restore()
}

// listClickRowTarget finds the enclosing List and clicked row index for a mouse
// press. Inner interactive controls inside rows keep their own click/focus
// behavior; plain rows and List background clicks drive List selection.
func listClickRowTarget(e *Engine, x, y float64, hit *Node) (*Node, int, bool) {
	if hit == nil || hit.effectiveDisabled() {
		return nil, 0, false
	}
	for p := hit; p != nil; p = p.parent {
		if p.kind != kindScroll {
			continue
		}
		ls := p.listData()
		if ls == nil {
			continue
		}
		cr := p.contentRect()
		lx, ly := e.viewPointToLocal(p, x, y)
		if !cr.Contains(lx, ly) {
			return nil, 0, false
		}
		// If hit is an inner control with its own interaction (Button, Checkbox,
		// TextInput, etc.) other than the List container itself, let it handle.
		if hit != p && (hit.focusable() || hit.interactive() || hit.clickable()) {
			return nil, 0, false
		}
		// Prefer exact row node match when hit sits inside a row subtree.
		var rowNode *Node
		for q := hit; q != nil && q != p; q = q.parent {
			if q.parent == p {
				rowNode = q
				break
			}
		}
		if rowNode != nil {
			if idx, ok := rowNodeIndexInList(ls, rowNode); ok {
				return p, idx, true
			}
		}
		// Fallback by fixed row offset (covers clicks on List background with hit == p).
		total := ls.totalItemCount()
		if total == 0 || ls.rowHeightValue() <= 0 {
			return p, -1, true // just focus List without selecting
		}
		rowH := ls.rowHeightValue()
		idx := int(math.Floor((ly - cr.Y + p.scrollY) / rowH))
		if idx < 0 || idx >= total {
			return p, -1, true
		}
		return p, idx, true
	}
	return nil, 0, false
}

func rowNodeIndexInList(ls listBridge, row *Node) (int, bool) {
	idx, _, _, ok := ls.listRowMeta(row)
	return idx, ok
}
