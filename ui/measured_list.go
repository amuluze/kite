package ui

import (
	"math"
	"sort"
)

// measuredListBridge is the non-generic surface of a MeasuredList stored in
// nodeInteraction and used by layout and the Node chain methods.
type measuredListBridge interface {
	estimatedHeight() float64
	syncAndPlace(e *Engine, cr Rect)
	setOverscan(count int)
	setRowGap(gap float64)
	setEstimate(h float64)
}

type measuredSlot[T any, K comparable] struct {
	key      K
	idx      int
	node     *Node
	ro       *owner
	indexSig *Signal[int]
	itemSig  *Signal[T]
	itemsGen uint64
}

// measuredListState is a virtualized vertical list whose row heights are
// measured from the mounted rows and reused by key. Unmeasured rows use the
// average of the measured ones (or EstimateRowHeight before any measurement),
// so the full list never has to be laid out to compute offsets.
type measuredListState[T any, K comparable] struct {
	n          *Node
	keyOf      func(T) K
	rowBuilder func(ListRow[T])
	items      []T
	itemsGen   uint64

	overscan    int
	gap         float64
	estimate    float64
	estimateSet bool

	width       float64
	widthKnown  bool
	measured    map[K]float64
	measuredSum float64
	measuredNum int
	measureEp   uint64
	epochKnown  bool

	slots     []*measuredSlot[T, K]
	next      []*measuredSlot[T, K]
	byKey     map[K]*measuredSlot[T, K]
	nextByKey map[K]*measuredSlot[T, K]
	used      []bool

	hs    []float64 // height of each row in the current pass
	offs  []float64 // top offset of each row; offs[total] is the content height
	total float64

	lastScrollY  float64
	anchorRow    int
	anchorInto   float64
	anchorFrac   float64
	haveAnchor   bool
	anchorKey    K
	anchorKeySet bool
	anchorGen    uint64
	laidOut      bool
}

// Experimental: MeasuredList creates a virtualized vertical list whose rows
// may have different, content-measured heights. Only rows intersecting the
// viewport plus overscan extra rows above and below are mounted; row heights
// are remembered by key and unmeasured rows are estimated from the measured
// average, so a long list never lays out every row. Pass []T, func() []T,
// *Signal[[]T] or *Memo[[]T]; key names row identity and row builds one row
// per newly mounted key (ListRow keeps Index/Item reactive across reorders and
// item updates). The returned node is a kindScroll container, so ScrollTo,
// ScrollToBottom, ScrollOffset, wheel routing and scrollbars work like Scroll.
func MeasuredList[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(ListRow[T])) *Node {
	if key == nil {
		panic("ui: MeasuredList key function must not be nil")
	}
	if row == nil {
		panic("ui: MeasuredList row builder must not be nil")
	}
	n := newElement(kindScroll)
	n.dir = Vertical
	estimate := 24.0
	if th := n.resolvedTheme(); th != nil && th.Metrics.RowHeight > 0 {
		estimate = th.Metrics.RowHeight
	}
	ls := &measuredListState[T, K]{
		n:          n,
		keyOf:      key,
		rowBuilder: row,
		overscan:   3,
		estimate:   estimate,
		measured:   make(map[K]float64),
		byKey:      make(map[K]*measuredSlot[T, K]),
		nextByKey:  make(map[K]*measuredSlot[T, K]),
		slots:      make([]*measuredSlot[T, K], 0, 16),
		next:       make([]*measuredSlot[T, K], 0, 16),
		anchorRow:  -1,
	}
	n.ensureInter().measuredList = ls

	switch x := any(items).(type) {
	case []T:
		ls.items = x
	case func() []T:
		ls.bindReactiveItems(n, x)
	case *Signal[[]T]:
		ls.bindReactiveItems(n, x.Get)
	case *Memo[[]T]:
		ls.bindReactiveItems(n, x.Get)
	}
	return n
}

func (ls *measuredListState[T, K]) bindReactiveItems(n *Node, read func() []T) {
	prev := captureContext()
	currentOwner = n.owner
	curEngine = n.engine
	NewEffect(func() {
		ls.items = read()
		ls.itemsGen++
		ls.laidOut = false
		if n.engine != nil {
			n.engine.layoutNodeChanged(n, true)
		}
	})
	prev.restore()
}

func (ls *measuredListState[T, K]) setOverscan(count int) {
	if count < 0 {
		count = 0
	}
	if ls.overscan == count {
		return
	}
	ls.overscan = count
	if ls.n.engine != nil {
		ls.n.engine.layoutNodeChanged(ls.n, false)
	}
}

func (ls *measuredListState[T, K]) setRowGap(gap float64) {
	if gap < 0 {
		gap = 0
	}
	if ls.gap == gap {
		return
	}
	ls.gap = gap
	if ls.n.engine != nil {
		ls.n.engine.layoutNodeChanged(ls.n, false)
	}
}

func (ls *measuredListState[T, K]) setEstimate(h float64) {
	if h <= 0 {
		return
	}
	ls.estimate = h
	ls.estimateSet = true
	if ls.n.engine != nil {
		ls.n.engine.layoutNodeChanged(ls.n, false)
	}
}

func (ls *measuredListState[T, K]) estimatedHeight() float64 {
	total := len(ls.items)
	if total == 0 {
		return 0
	}
	if ls.laidOut {
		return ls.total
	}
	return ls.estimateHeight() * float64(total)
}

func (ls *measuredListState[T, K]) estimateHeight() float64 {
	if !ls.estimateSet && ls.measuredNum > 0 && ls.measuredSum > 0 {
		return ls.measuredSum / float64(ls.measuredNum)
	}
	return ls.estimate
}

func (ls *measuredListState[T, K]) resetHeights() {
	if len(ls.measured) > 0 {
		clear(ls.measured)
	}
	ls.measuredSum = 0
	ls.measuredNum = 0
	ls.laidOut = false
}

func (ls *measuredListState[T, K]) setMeasuredHeight(key K, h float64) {
	if old, ok := ls.measured[key]; ok {
		ls.measuredSum += h - old
	} else {
		ls.measuredNum++
		ls.measuredSum += h
	}
	ls.measured[key] = h
}

// fillOffsets recomputes each row height (measured or estimated) and top
// offset for the current items list. It reuses the receiver's scratch slices.
func (ls *measuredListState[T, K]) fillOffsets(total int, gap float64) {
	if cap(ls.hs) < total {
		ls.hs = make([]float64, total)
	} else {
		ls.hs = ls.hs[:total]
	}
	if cap(ls.offs) < total+1 {
		ls.offs = make([]float64, total+1)
	} else {
		ls.offs = ls.offs[:total+1]
	}
	est := ls.estimateHeight()
	ls.offs[0] = 0
	for i := range total {
		h, ok := ls.measured[ls.keyOf(ls.items[i])]
		if !ok {
			h = est
		}
		if h < 0 {
			h = 0
		}
		ls.hs[i] = h
		next := ls.offs[i] + h
		if i+1 < total {
			next += gap
		}
		ls.offs[i+1] = next
	}
	ls.total = ls.offs[total]
}

// rowAtOffset reports the anchor row whose top is at or before y and how far
// y is into that row (including the gap after it).
func (ls *measuredListState[T, K]) rowAtOffset(y float64, total int) (int, float64) {
	if total <= 0 || len(ls.offs) < total+1 {
		return -1, 0
	}
	if y <= ls.offs[0] {
		return 0, 0
	}
	i := sort.Search(total, func(i int) bool { return ls.offs[i] > y }) - 1
	if i < 0 {
		i = 0
	}
	if i >= total {
		i = total - 1
	}
	into := y - ls.offs[i]
	if into < 0 {
		into = 0
	}
	if h := ls.hs[i]; h > 0 && into > h {
		into = h
	}
	return i, into
}

// visibleRange returns the half-open row window to mount for the current
// scroll offset, including overscan rows on both sides.
func (ls *measuredListState[T, K]) visibleRange(total int, viewportH float64) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	y := ls.n.scrollY
	first := sort.Search(total, func(i int) bool {
		return ls.offs[i]+ls.hs[i] > y+1e-9
	})
	if first >= total {
		first = total - 1
	}
	lastEx := first
	if viewportH > 0 {
		lastEx = sort.Search(total, func(i int) bool {
			return ls.offs[i] >= y+viewportH-1e-9
		})
		if lastEx < first {
			lastEx = first
		}
	} else {
		lastEx = first + 1
	}
	start := max(0, first-ls.overscan)
	end := min(total, lastEx+ls.overscan)
	return start, end
}

func (ls *measuredListState[T, K]) applyScrollTarget(n *Node, cr Rect, total int, resized bool) {
	viewportH := math.Max(0, cr.H)
	maxY := math.Max(0, ls.total-viewportH)
	if n.scrollFollow {
		n.scrollY = maxY
		return
	}
	if !ls.haveAnchor || ls.anchorRow < 0 || ls.anchorRow >= total {
		n.scrollY = clamp(n.scrollY, 0, maxY)
		return
	}
	if resized && ls.anchorRow < len(ls.hs) {
		h := ls.hs[ls.anchorRow]
		ls.anchorInto = clamp(ls.anchorFrac*h, 0, max(0, h))
	}
	if ls.anchorRow < len(ls.offs) {
		n.scrollY = clamp(ls.offs[ls.anchorRow]+ls.anchorInto, 0, maxY)
	} else {
		n.scrollY = clamp(n.scrollY, 0, maxY)
	}
}

func (ls *measuredListState[T, K]) buildSlot(idx int, item T, key K) *measuredSlot[T, K] {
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
		rowNode = &Node{kind: kindBox, dir: Vertical, engine: n.engine, theme: n.theme, owner: ro, st: defaultStyleFor(n.theme), layoutDirty: true, measureDirty: true}
		rowNode.parent = n
		rowNode.children = built
		for _, c := range rowNode.children {
			c.parent = rowNode
		}
	}
	return &measuredSlot[T, K]{key: key, idx: idx, node: rowNode, ro: ro, indexSig: indexSig, itemSig: itemSig, itemsGen: ls.itemsGen}
}

// syncWindow mounts the rows in [start, end) and measures each mounted row at
// the viewport width, updating the height cache. It reports whether any row's
// measured height differs from the height the current offsets used.
func (ls *measuredListState[T, K]) syncWindow(e *Engine, cr Rect, start, end, total int) bool {
	n := ls.n
	changed := false
	if cap(ls.used) < len(ls.slots) {
		ls.used = make([]bool, len(ls.slots))
	} else {
		ls.used = ls.used[:len(ls.slots)]
		clear(ls.used)
	}
	clear(ls.nextByKey)
	next := ls.next[:0]

	for i := start; i < end; i++ {
		item := ls.items[i]
		k := ls.keyOf(item)
		_, dupKey := ls.nextByKey[k]
		var slot *measuredSlot[T, K]
		if !dupKey {
			for j, old := range ls.slots {
				if ls.used[j] || old.key != k {
					continue
				}
				slot = old
				ls.used[j] = true
				break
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
		} else {
			slot = ls.buildSlot(i, item, k)
		}
		nat := e.measure(slot.node, cr.W, cr.H)
		h := nat.H + slot.node.marginY()
		if h < 0 {
			h = 0
		}
		if i >= len(ls.hs) || math.Abs(ls.hs[i]-h) > 0.01 {
			changed = true
		}
		ls.setMeasuredHeight(k, h)
		next = append(next, slot)
		if _, exists := ls.nextByKey[k]; !exists {
			ls.nextByKey[k] = slot
		}
	}

	// Dispose rows that left the window; move focus to the list if it was in
	// one of them.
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

	out := ls.n.children[:0]
	for _, s := range next {
		s.node.parent = n
		s.node.detached = false
		out = append(out, s.node)
	}
	ls.n.children = out

	oldBacking := ls.slots
	clear(oldBacking)
	ls.next = oldBacking[:0]
	ls.slots = next

	oldByKey := ls.byKey
	ls.byKey = ls.nextByKey
	ls.nextByKey = oldByKey
	clear(ls.nextByKey)

	if e != nil {
		e.dropDetached()
		n.paintChanged()
	}
	return changed
}

func (ls *measuredListState[T, K]) clearSlots(e *Engine) {
	for _, old := range ls.slots {
		if e != nil && e.focused != nil && nodeWithinSubtree(old.node, e.focused) {
			e.setFocused(ls.n)
		}
		markDetached(old.node)
		old.ro.dispose()
	}
	clear(ls.slots[:0])
	ls.slots = ls.slots[:0]
	clear(ls.byKey)
	ls.n.children = ls.n.children[:0]
	if e != nil {
		e.dropDetached()
		ls.n.paintChanged()
	}
}

func (ls *measuredListState[T, K]) syncAndPlace(e *Engine, cr Rect) {
	n := ls.n
	total := len(ls.items)
	if total == 0 {
		ls.clearSlots(e)
		n.scrollMax = 0
		n.scrollXMax = 0
		n.scrollX = 0
		n.scrollY = 0
		ls.total = 0
		ls.haveAnchor = false
		ls.anchorRow = -1
		ls.anchorInto = 0
		ls.anchorFrac = 0
		ls.lastScrollY = 0
		ls.laidOut = true
		return
	}

	viewportH := math.Max(0, cr.H)
	gap := math.Max(0, ls.gap)

	resized := false
	if cr.W > 0 {
		if ls.widthKnown && math.Abs(cr.W-ls.width) > 0.5 {
			resized = ls.haveAnchor
			ls.resetHeights()
		}
		ls.width = cr.W
		ls.widthKnown = true
	}
	if !ls.epochKnown || ls.measureEp != e.measureEpoch {
		if ls.epochKnown {
			resized = ls.haveAnchor
			ls.resetHeights()
		}
		ls.measureEp = e.measureEpoch
		ls.epochKnown = true
	}

	// Items inserted or removed above the anchor renumber rows; look the
	// anchor up by its stable key so the reader keeps the same message.
	if ls.haveAnchor && ls.anchorKeySet && ls.anchorGen != ls.itemsGen {
		ls.anchorGen = ls.itemsGen
		for i := range total {
			if ls.keyOf(ls.items[i]) == ls.anchorKey {
				ls.anchorRow = i
				break
			}
		}
	}

	// Pick the anchor that must stay put when the offset was changed by a
	// wheel/scrollbar/programmatic scroll instead of by layout above it.
	if !n.scrollFollow {
		if resized && ls.haveAnchor {
			if ls.anchorRow >= total {
				ls.anchorRow = total - 1
			}
		} else if !ls.haveAnchor || n.scrollY != ls.lastScrollY || ls.anchorRow < 0 || ls.anchorRow >= total {
			ls.fillOffsets(total, gap)
			ls.anchorRow, ls.anchorInto = ls.rowAtOffset(n.scrollY, total)
			ls.haveAnchor = true
			if ls.anchorRow >= 0 && ls.anchorRow < len(ls.hs) && ls.hs[ls.anchorRow] > 0 {
				ls.anchorFrac = clamp(ls.anchorInto/ls.hs[ls.anchorRow], 0, 1)
			} else {
				ls.anchorFrac = 0
			}
		}
	}

	// Converge: offsets -> scroll target -> mounted window -> measured heights.
	for range 6 {
		ls.fillOffsets(total, gap)
		ls.applyScrollTarget(n, cr, total, resized)
		start, end := ls.visibleRange(total, viewportH)
		if !ls.syncWindow(e, cr, start, end, total) {
			break
		}
		// Heights changed: next pass recomputes offsets, the anchor target and
		// possibly a larger window. The width fraction anchor is applied again
		// against the now-measured height.
	}
	ls.fillOffsets(total, gap)
	ls.applyScrollTarget(n, cr, total, resized)
	start, end := ls.visibleRange(total, viewportH)
	ls.syncWindow(e, cr, start, end, total)

	n.scrollMax = math.Max(0, ls.total-viewportH)
	n.scrollXMax = 0
	n.scrollX = 0
	n.scrollY = clamp(n.scrollY, 0, n.scrollMax)
	if n.scrollFollow {
		ls.haveAnchor = false
		ls.anchorKeySet = false
	} else {
		ls.anchorRow, ls.anchorInto = ls.rowAtOffset(n.scrollY, total)
		if ls.anchorRow >= 0 && ls.anchorRow < len(ls.hs) && ls.hs[ls.anchorRow] > 0 {
			ls.anchorFrac = clamp(ls.anchorInto/ls.hs[ls.anchorRow], 0, 1)
		} else {
			ls.anchorFrac = 0
		}
		ls.haveAnchor = ls.anchorRow >= 0
		if ls.anchorRow >= 0 && ls.anchorRow < total {
			ls.anchorKey = ls.keyOf(ls.items[ls.anchorRow])
			ls.anchorKeySet = true
			ls.anchorGen = ls.itemsGen
		}
	}
	ls.lastScrollY = n.scrollY
	ls.laidOut = true

	// Place every mounted row at its offset minus the scroll position.
	for _, slot := range ls.slots {
		idx := slot.idx
		if idx < 0 || idx >= total || idx >= len(ls.hs) || idx >= len(ls.offs) {
			continue
		}
		rowNode := slot.node
		outerH := ls.hs[idx]
		mx, my := rowNode.marginX(), rowNode.marginY()
		r := Rect{
			X: cr.X + rowNode.st.MarginLeft,
			Y: cr.Y + ls.offs[idx] - n.scrollY + rowNode.st.MarginTop,
			W: max(0, cr.W-mx),
			H: max(0, outerH-my),
		}
		e.placeTree(rowNode, r)
	}
}

func (n *Node) measuredListData() measuredListBridge {
	if n == nil || n.inter == nil {
		return nil
	}
	return n.inter.measuredList
}

// Experimental: EstimateRowHeight sets the height used for a MeasuredList's
// rows before any has been measured. Without it the average of the measured
// rows is used (falling back to the theme's RowHeight). Non-positive values
// and other nodes are ignored.
func (n *Node) EstimateRowHeight(h float64) *Node {
	if ml := n.measuredListData(); ml != nil && h > 0 {
		ml.setEstimate(h)
	}
	return n
}

// Experimental: RowGap sets the vertical gap between the rows of a
// MeasuredList. Negative values clamp to zero. Other nodes are unchanged.
func (n *Node) RowGap(gap float64) *Node {
	if ml := n.measuredListData(); ml != nil {
		ml.setRowGap(gap)
	}
	return n
}
