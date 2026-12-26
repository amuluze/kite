//go:build darwin && !ios

package macos

import (
	"strconv"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

// axActions holds native action handlers and the owned (+1) accessibilityValue
// ObjC object (NSString or NSNumber) for one pooled KiteAXElement. Entries in
// axActionStore survive AX array rebuilds for as long as the element instance
// itself survives (the pool keeps surviving elements' ObjC identity stable).
type axActions struct {
	press     func() bool
	inc       func() bool
	dec       func() bool
	focus     func() bool
	setValue  func(string) bool
	isFocused func() bool
	// value holds a retained ObjC id (NSString or NSNumber) for accessibilityValue.
	value   id
	numeric bool
	// children holds a retained NSArray of child KiteAXElement pointers (owned
	// by this element's axActions; released on replacement and dealloc).
	children id
	// nodeRef is the current ui.Node target bound to this element instance.
	nodeRef *ui.Node
}

var (
	axClassOnce   sync.Once
	axActionStore sync.Map // map[uintptr]*axActions keyed by KiteAXElement pointer
	axNumOnce     sync.Once
	axNumFn       func(cls id, s objc.SEL, v float64) id
)

type axElemKey struct {
	node *ui.Node
	pos  int // index fallback when node == nil; -1 when node != nil
}

func axKeyForNode(a ui.AXNode, idx int) axElemKey {
	if a.Role == ui.AXRoleTab {
		// Multiple AXTab items share the Tabs group's Target(); PosInSet (ti+1)
		// distinguishes each tab slot so pooled instances stay unique.
		if t := a.Target(); t != nil {
			return axElemKey{node: t, pos: max(1, a.PosInSet)}
		}
		return axElemKey{node: nil, pos: idx + 100000}
	}
	if t := a.Target(); t != nil {
		return axElemKey{node: t, pos: -1}
	}
	return axElemKey{node: nil, pos: idx}
}

func registerAXClasses() {
	axClassOnce.Do(func() {
		registerClass("KiteAXElement", "NSAccessibilityElement", nil, []objc.MethodDef{
			method("accessibilityPerformPress", func(self id, _ objc.SEL) bool {
				return axRun(self, 0)
			}),
			method("accessibilityIncrement", func(self id, _ objc.SEL) {
				axRun(self, 1)
			}),
			method("accessibilityDecrement", func(self id, _ objc.SEL) {
				axRun(self, 2)
			}),
			method("accessibilityFocused", func(self id, _ objc.SEL) bool {
				v, ok := axActionStore.Load(uintptr(self))
				if !ok {
					return false
				}
				a := v.(*axActions)
				return a.isFocused != nil && a.isFocused()
			}),
			method("setAccessibilityFocused:", func(self id, _ objc.SEL, focused bool) {
				if !focused {
					return
				}
				v, ok := axActionStore.Load(uintptr(self))
				if !ok {
					return
				}
				a := v.(*axActions)
				if a.focus != nil {
					a.focus()
				}
			}),
			method("accessibilityChildren", func(self id, _ objc.SEL) id {
				if v, ok := axActionStore.Load(uintptr(self)); ok {
					if c := v.(*axActions).children; c != 0 {
						return send(retain(c), "autorelease")
					}
				}
				return 0
			}),
			// AppKit's AX server reads custom NSAccessibilityElement attributes
			// through -accessibilityAttributeValue:. The NSAccessibilityElement
			// base implementation does not map AXFocused to our overridden
			// accessibilityFocused selector (it reads false even when focused).
			// Handle AXFocused explicitly and delegate all other keys to super.
			method("accessibilityAttributeValue:", func(self id, _ objc.SEL, key id) id {
				if key != 0 && goString(key) == "AXFocused" {
					focused := false
					if v, ok := axActionStore.Load(uintptr(self)); ok {
						if fn := v.(*axActions).isFocused; fn != nil {
							focused = fn()
						}
					}
					return send(class("NSNumber"), "numberWithBool:", boolArg(focused))
				}
				return id(self.SendSuper(sel("accessibilityAttributeValue:"), key))
			}),
			method("accessibilityValue", func(self id, _ objc.SEL) id {
				return axCurrentValue(self)
			}),
			method("setAccessibilityValue:", func(self id, _ objc.SEL, val id) {
				axSetValue(self, val)
			}),
			method("dealloc", func(self id, cmd objc.SEL) {
				// Action closures survive while the element instance is alive so
				// assistive clients holding a reference can still invoke actions;
				// they are released here when the element itself is deallocated.
				if v, ok := axActionStore.LoadAndDelete(uintptr(self)); ok {
					a := v.(*axActions)
					release(a.value)
					a.value = 0
					release(a.children)
					a.children = 0
				}
				self.SendSuper(cmd)
			}),
		})
	})
}

func axRun(self id, op int) bool {
	v, ok := axActionStore.Load(uintptr(self))
	if !ok {
		return false
	}
	a := v.(*axActions)
	switch op {
	case 0:
		if a.press != nil {
			return a.press()
		}
	case 1:
		if a.inc != nil {
			return a.inc()
		}
	case 2:
		if a.dec != nil {
			return a.dec()
		}
	}
	return false
}

func axCurrentValue(self id) id {
	if v, ok := axActionStore.Load(uintptr(self)); ok {
		return v.(*axActions).value
	}
	return 0
}

// axSetValue handles native setAccessibilityValue: from AppKit AX clients. On a
// handled setValue callback, the element's accessible value is updated in place
// (retaining the new value before releasing the old one) so synchronous reads
// and subsequent AX queries see the new value.
func axSetValue(self id, val id) {
	v, ok := axActionStore.Load(uintptr(self))
	if !ok {
		return
	}
	a := v.(*axActions)
	if a.setValue == nil {
		return
	}
	s := ""
	if val != 0 {
		s = goString(send(val, "description"))
	}
	if a.setValue(s) {
		newObj := val
		if newObj != 0 {
			newObj = retain(newObj)
		}
		// Snapshot refresh during the writeback may already have installed the
		// latest value; keep the explicit writeback value for immediate readback.
		old := a.value
		a.value = newObj
		a.numeric = false
		release(old)
	}
}

func autoreleaseString(s string) id {
	return send(nsString(s), "autorelease")
}

func viewAXRole(self id) id {
	return autoreleaseString("AXGroup")
}

func axScreenRect(view id, b ui.Rect) NSRect {
	bounds := msgRect(view, sel("bounds"))
	r := NSRect{
		Origin: NSPoint{X: b.X, Y: bounds.Size.Height - (b.Y + b.H)},
		Size:   NSSize{Width: b.W, Height: b.H},
	}
	win := send(view, "window")
	if win == 0 {
		return r
	}
	inWin := msgConvertRectToView(view, sel("convertRect:toView:"), r, 0)
	return msgConvertRectToScreen(win, sel("convertRectToScreen:"), inWin)
}

// axPostNotification delivers an AX notification through NSAccessibilityPostNotification.
// It is a package variable so native smoke tests can capture posted notifications
// deterministically on the main thread.
var axPostNotification = defaultAXPostNotification

var (
	axPostOnce sync.Once
	axPostFn   func(element id, notification id)
	axPostOK   bool
	// AppKit's NSAccessibility*Notification C globals hold AX* notification
	// strings (e.g. NSAccessibilityValueChangedNotification -> "AXValueChanged"),
	// NOT their symbol names. Pass the exact AppKit global NSStrings to
	// NSAccessibilityPostNotification so external AXObserver clients receive
	// standard AX notifications (regression found by cross-process AX IPC test).
	axNSValueChanged  id
	axNSTitleChanged  id
	axNSLayoutChanged id
	axNSFocusedChange id
)

func defaultAXPostNotification(element id, notification string) {
	if element == 0 || notification == "" {
		return
	}
	axPostOnce.Do(func() {
		load()
		addr, err := purego.Dlsym(libAppKit, "NSAccessibilityPostNotification")
		if err != nil || addr == 0 {
			addr, err = purego.Dlsym(purego.RTLD_DEFAULT, "NSAccessibilityPostNotification")
		}
		if err != nil || addr == 0 {
			return
		}
		purego.RegisterFunc(&axPostFn, addr)
		axPostOK = axPostFn != nil
		axNSValueChanged = frameworkConst(libAppKit, "NSAccessibilityValueChangedNotification")
		axNSTitleChanged = frameworkConst(libAppKit, "NSAccessibilityTitleChangedNotification")
		axNSLayoutChanged = frameworkConst(libAppKit, "NSAccessibilityLayoutChangedNotification")
		axNSFocusedChange = frameworkConst(libAppKit, "NSAccessibilityFocusedUIElementChangedNotification")
	})
	if !axPostOK {
		return
	}
	var ns id
	switch notification {
	case axNotifValueChanged:
		ns = axNSValueChanged
	case axNotifTitleChanged:
		ns = axNSTitleChanged
	case axNotifLayoutChanged:
		ns = axNSLayoutChanged
	case axNotifFocusedChanged:
		ns = axNSFocusedChange
	}
	if ns != 0 {
		axPostFn(element, ns) // AppKit global is immortal; do not release
		return
	}
	owned := nsString(notification) // +1 fallback when caller passes custom name
	axPostFn(element, owned)
	release(owned)
}

const (
	// AppKit NSAccessibility*Notification string values (verified from AppKit C
	// globals: NSAccessibilityValueChangedNotification == "AXValueChanged", etc.).
	axNotifValueChanged   = "AXValueChanged"
	axNotifTitleChanged   = "AXTitleChanged"
	axNotifLayoutChanged  = "AXLayoutChanged"
	axNotifFocusedChanged = "AXFocusedUIElementChanged"
)

func makeAXValueObj(a ui.AXNode) id {
	if a.Value == "" {
		return 0
	}
	if a.NumericValue {
		axNumOnce.Do(func() {
			purego.RegisterFunc(&axNumFn, msgSendAddr)
		})
		if num := axNumFn(class("NSNumber"), sel("numberWithDouble:"), parseAXFloat(a.Value)); num != 0 {
			// numberWithDouble: is autoreleased (+0); retain to own (+1).
			return retain(num)
		}
	}
	return nsString(a.Value) // +1 owned
}

func parseAXFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

func axValueObjMatches(v id, numeric bool, a ui.AXNode) bool {
	if a.Value == "" {
		return v == 0
	}
	if v == 0 {
		return false
	}
	// Numeric values may still be stored as NSString from an explicit AX write;
	// compare both numeric flag and description string to be exact.
	if numeric {
		s := goString(send(v, "description"))
		return parseAXFloat(s) == parseAXFloat(a.Value)
	}
	return goString(send(v, "description")) == a.Value
}

// syncAXPoolEntries reconciles st.axPool with the current AX snapshot, reusing
// KiteAXElement ObjC instances for surviving node keys and updating properties,
// action closures and cached value objects in place. Removed keys are released
// from pool ownership; callers that hold older st.axArr/st.axElems references
// still hold their own references to any removed element instances.
//
// Returns the ordered slice of pooled element pointers matching `nodes` order.
// When emitNotifs is true (pool already existed), posts targeted diff
// notifications for value/title/membership/focus changes since the last sync.
func (st *viewState) syncAXPoolEntries(view id, nodes []ui.AXNode, emitNotifs bool) []id {
	registerAXClasses()
	load()
	if st.axPool == nil {
		st.axPool = make(map[axElemKey]id, len(nodes))
	}

	nextKeys := make(map[axElemKey]bool, len(nodes))
	ids := make([]id, 0, len(nodes))
	membershipChanged := false

	actFn := st.callbacks.OnAXAction
	nodeActFn := st.callbacks.OnAXNodeAction

	for i, a := range nodes {
		key := axKeyForNode(a, i)
		if nextKeys[key] {
			// Defensive: duplicate target key in a single snapshot should not
			// collapse two distinct positions onto one ObjC instance.
			key = axElemKey{node: nil, pos: i}
		}
		nextKeys[key] = true

		el := st.axPool[key]
		wasInPool := el != 0
		if !wasInPool {
			membershipChanged = true
			el = send(send(class("KiteAXElement"), "alloc"), "init")
			if el == 0 {
				continue
			}
			st.axPool[key] = el // pool owns this +1 retain
		}

		// Capture pre-update strings for diff notifications on surviving objects.
		oldLabel := ""
		oldValStr := ""
		oldNumeric := false
		if wasInPool && emitNotifs {
			oldLabel = goString(send(el, "accessibilityLabel"))
			if av, ok := axActionStore.Load(uintptr(el)); ok {
				act := av.(*axActions)
				oldValStr = axValueDescription(act.value)
				oldNumeric = act.numeric
			}
		}

		roleS := nsString(string(a.Role))
		send(el, "setAccessibilityRole:", uintptr(roleS))
		release(roleS)
		labelS := nsString(a.Label)
		send(el, "setAccessibilityLabel:", uintptr(labelS))
		release(labelS)
		frame := axScreenRect(view, a.Bounds)
		msgSetRect(el, sel("setAccessibilityFrame:"), frame)
		send(el, "setAccessibilityEnabled:", boolArg(a.Enabled))
		if a.Role == ui.AXRoleRow || a.Role == ui.AXRoleTab {
			send(el, "setAccessibilitySelected:", boolArg(a.Selected))
		}
		if a.PosInSet > 0 && sendBool(el, "respondsToSelector:", uintptr(sel("setAccessibilityIndex:"))) {
			send(el, "setAccessibilityIndex:", uintptr(a.PosInSet-1))
		}
		if a.Hint != "" {
			hintS := nsString(a.Hint)
			send(el, "setAccessibilityHelp:", uintptr(hintS))
			release(hintS)
		} else {
			send(el, "setAccessibilityHelp:", 0)
		}
		idS := nsString("kite-ax-" + strconv.Itoa(i))
		send(el, "setAccessibilityIdentifier:", uintptr(idS))
		release(idS)

		// Bind actions to the current node reference and current callbacks.
		actFnLocal := actFn
		nodeActFnLocal := nodeActFn
		nodeRef := a.Target()
		idx := i
		isTabItem := a.Role == ui.AXRoleTab
		callAction := func(action, val string) bool {
			// AXTab items share the Tabs group's nodeRef; dispatch via snapshot
			// index to reach Engine's per-tab subIndex routing.
			if isTabItem && actFnLocal != nil {
				return actFnLocal(idx, action)
			}
			if nodeActFnLocal != nil {
				return nodeActFnLocal(nodeRef, action, val)
			}
			return actFnLocal != nil && actFnLocal(idx, action)
		}
		selfPoolEl := el
		isFocusedFn := func() bool {
			focusFn := st.callbacks.OnAXFocusedNode
			if focusFn == nil || nodeRef == nil {
				return false
			}
			// Match the exact pool slot (pos -1), so AXTab child items that share
			// the group's nodeRef do not all report themselves as focused.
			return st.axPool[axElemKey{node: nodeRef, pos: -1}] == selfPoolEl && focusFn() == nodeRef
		}

		var actPtr *axActions
		if v, ok := axActionStore.Load(uintptr(el)); ok {
			actPtr = v.(*axActions)
		} else {
			actPtr = &axActions{}
			axActionStore.Store(uintptr(el), actPtr)
		}
		actPtr.press = func() bool { return callAction("press", "") }
		actPtr.inc = func() bool { return callAction("increment", "") }
		actPtr.dec = func() bool { return callAction("decrement", "") }
		actPtr.focus = func() bool { return callAction("focus", "") }
		actPtr.setValue = func(s string) bool { return callAction("setValue", s) }
		actPtr.isFocused = isFocusedFn
		actPtr.nodeRef = nodeRef

		if !axValueObjMatches(actPtr.value, actPtr.numeric, a) {
			newVal := makeAXValueObj(a) // +1 owned or 0
			oldVal := actPtr.value
			actPtr.value = newVal
			actPtr.numeric = a.NumericValue
			release(oldVal)
		} else {
			actPtr.numeric = a.NumericValue
		}

		if emitNotifs && wasInPool {
			if actPtr.value == 0 {
				if oldValStr != "" {
					axPostNotification(el, axNotifValueChanged)
				}
			} else if newStr := axValueDescription(actPtr.value); newStr != oldValStr || actPtr.numeric != oldNumeric {
				axPostNotification(el, axNotifValueChanged)
			}
			if a.Label != oldLabel {
				axPostNotification(el, axNotifTitleChanged)
			}
		}
		ids = append(ids, el)
	}

	// Release pool references for keys that disappeared from the snapshot.
	for key, el := range st.axPool {
		if !nextKeys[key] {
			membershipChanged = true
			delete(st.axPool, key)
			release(el)
		}
	}
	if emitNotifs && membershipChanged {
		axPostNotification(view, axNotifLayoutChanged)
	}

	if st.callbacks.OnAXFocusedNode != nil {
		curFocused := st.callbacks.OnAXFocusedNode()
		if emitNotifs && curFocused != st.axLastFocused {
			targetEl := id(0)
			if curFocused != nil {
				for _, el := range ids {
					if v, ok := axActionStore.Load(uintptr(el)); ok {
						if v.(*axActions).nodeRef == curFocused {
							targetEl = el
							break
						}
					}
				}
			}
			// Apple NSAccessibility.h: NSAccessibilityFocusedUIElementChangedNotification
			// always checks NSApp observers, and the provided element must be the
			// element that now has focus (delivered to AXObserver callbacks).
			if targetEl == 0 {
				targetEl = view
			}
			axPostNotification(targetEl, axNotifFocusedChanged)
		}
		st.axLastFocused = curFocused
	}
	return ids
}

func axValueDescription(v id) string {
	if v == 0 {
		return ""
	}
	return goString(send(v, "description"))
}

func axRectArea(r ui.Rect) float64 { return r.W * r.H }

func axRectContainsOuter(outer, inner ui.Rect, tol float64) bool {
	return inner.X >= outer.X-tol && inner.Y >= outer.Y-tol &&
		inner.X+inner.W <= outer.X+outer.W+tol && inner.Y+inner.H <= outer.Y+outer.H+tol
}

// buildAXHierarchy assigns AXRow elements to their enclosing AXList and AXTab
// elements to their AXTabGroup, sets accessibilityParent accordingly (roots
// point to view), updates each container's retained accessibilityChildren array
// and returns the ordered top-level root element slice. Caller holds pool.
func (st *viewState) buildAXHierarchy(view id, nodes []ui.AXNode) []id {
	n := len(nodes)
	parentOf := make([]int, n)
	isColl := make([]bool, n)
	var listIdxs, groupIdxs []int
	for i, a := range nodes {
		parentOf[i] = -1
		switch a.Role {
		case ui.AXRoleList:
			isColl[i] = true
			listIdxs = append(listIdxs, i)
		case ui.AXRoleTabGroup:
			isColl[i] = true
			groupIdxs = append(groupIdxs, i)
		}
	}
	els := make([]id, n)
	for i, a := range nodes {
		els[i] = st.axPool[axKeyForNode(a, i)]
	}
	for i, a := range nodes {
		switch a.Role {
		case ui.AXRoleTab:
			for _, g := range groupIdxs {
				t := a.Target()
				if t != nil && nodes[g].Target() == t && els[g] != 0 {
					parentOf[i] = g
					break
				}
			}
		case ui.AXRoleRow:
			bestArea := -1.0
			for _, l := range listIdxs {
				if els[l] == 0 || !axRectContainsOuter(nodes[l].Bounds, a.Bounds, 2.0) {
					continue
				}
				if area := axRectArea(nodes[l].Bounds); bestArea < 0 || area < bestArea {
					bestArea = area
					parentOf[i] = l
				}
			}
		}
	}

	roots := make([]id, 0, n)
	for i := range n {
		el := els[i]
		if el == 0 {
			continue
		}
		v, ok := axActionStore.Load(uintptr(el))
		if !ok {
			continue
		}
		act := v.(*axActions)
		if isColl[i] {
			arr := send(send(class("NSMutableArray"), "alloc"), "init") // +1 owned
			for j := range n {
				if parentOf[j] == i && els[j] != 0 {
					send(arr, "addObject:", uintptr(els[j]))
				}
			}
			// Also store child array on non-array fallback; old released after.
			old := act.children
			act.children = arr
			release(old)
		} else if act.children != 0 {
			old := act.children
			act.children = 0
			release(old)
		}
	}
	// Assign parents after container child arrays are built (two passes keep
	// everything consistent even if elements were partially pruned).
	for i := range n {
		el := els[i]
		if el == 0 {
			continue
		}
		pEl := view
		if parentOf[i] >= 0 && els[parentOf[i]] != 0 {
			pEl = els[parentOf[i]]
		}
		send(el, "setAccessibilityParent:", uintptr(pEl))
		if parentOf[i] == -1 {
			roots = append(roots, el)
		}
	}
	return roots
}

func viewAXChildren(view id) id {
	st := lookupView(view)
	if st == nil {
		return send(class("NSArray"), "array")
	}
	if st.axCacheValid && st.axArr != 0 {
		return send(retain(st.axArr), "autorelease")
	}
	snapFn := st.callbacks.OnAXSnapshot
	nodes := []ui.AXNode(nil)
	if snapFn != nil {
		nodes = snapFn()
	}

	withPool(func() {
		// Release the previous array/element-slice holds first; surviving pool
		// elements stay alive via the pool's own retain, and removed elements
		// either die here or after their pool release in syncAXPoolEntries.
		releaseViewAXArray(st)
		emitNotifs := len(st.axPool) > 0
		_ = st.syncAXPoolEntries(view, nodes, emitNotifs)
		roots := st.buildAXHierarchy(view, nodes)

		arr := send(send(class("NSMutableArray"), "alloc"), "init")
		st.axArr = arr
		st.axElems = st.axElems[:0]
		for _, el := range roots {
			send(arr, "addObject:", uintptr(el)) // NSArray retains internally
			retain(el)                           // st.axElems slice ownership
			st.axElems = append(st.axElems, el)
		}
	})
	st.axCacheValid = true
	return send(retain(st.axArr), "autorelease")
}

// refreshViewAXInvalidated is called on Invalidate/drawRect before marking the
// view dirty. It always marks axCacheValid false so the next accessibilityChildren
// call returns a fresh NSArray, while keeping pooled KiteAXElement instances
// alive and updating them in place (so assistive clients holding older element
// references immediately read current values/labels). When AX was never queried
// (empty pool) it costs nothing beyond the flag write.
func refreshViewAXInvalidated(st *viewState, view id) {
	if st == nil {
		return
	}
	st.axCacheValid = false
	if len(st.axPool) == 0 || st.axSyncing {
		return
	}
	if st.window != nil && st.window.closed.Load() {
		return
	}
	st.axSyncing = true
	defer func() { st.axSyncing = false }()
	snapFn := st.callbacks.OnAXSnapshot
	if snapFn == nil {
		return
	}
	withPool(func() {
		nodes := snapFn()
		// Update pool instances in place without replacing st.axArr/st.axElems
		// (the next accessibilityChildren call will rebuild the top-level NSArray
		// from the pool and post no duplicate diff notifications). Container
		// children arrays and parent links are refreshed in place as well.
		st.syncAXPoolEntries(view, nodes, true)
		_ = st.buildAXHierarchy(view, nodes)
	})
}

// viewAXFocusedElement implements -[KiteView accessibilityFocusedUIElement] so
// AppKit's accessibility server reports the engine's focused sub-element as the
// application/window AXFocusedUIElement (rather than the whole KiteView group),
// keeping AXFocused and AXFocusedUIElementChanged aligned for external clients.
func viewAXFocusedElement(view id) id {
	st := lookupView(view)
	if st == nil || st.callbacks.OnAXFocusedNode == nil {
		return 0
	}
	target := st.callbacks.OnAXFocusedNode()
	if target == nil {
		return 0
	}
	if el := st.axPool[axElemKey{node: target, pos: -1}]; el != 0 {
		return send(retain(el), "autorelease")
	}
	if st.callbacks.OnAXSnapshot != nil {
		_ = viewAXChildren(view)
		if el := st.axPool[axElemKey{node: target, pos: -1}]; el != 0 {
			return send(retain(el), "autorelease")
		}
	}
	return 0
}

// axHitTestElement implements -[KiteView accessibilityHitTest:] for screen-space
// point p. Returns an autoreleased element or 0 when nothing is hit.
func axHitTestElement(view id, p NSPoint) id {
	st := lookupView(view)
	if st == nil || st.callbacks.OnAXSnapshot == nil {
		return 0
	}
	_ = viewAXChildren(view) // ensures pool is current
	nodes := st.callbacks.OnAXSnapshot()
	// Snapshot is depth-first preorder: iterating backwards checks descendants
	// before their ancestors so overlapping children win.
	for i := len(nodes) - 1; i >= 0; i-- {
		r := axScreenRect(view, nodes[i].Bounds)
		if p.X >= r.Origin.X && p.X <= r.Origin.X+r.Size.Width &&
			p.Y >= r.Origin.Y && p.Y <= r.Origin.Y+r.Size.Height {
			if el := st.axPool[axKeyForNode(nodes[i], i)]; el != 0 {
				return send(retain(el), "autorelease")
			}
		}
	}
	return 0
}

// releaseViewAXArray releases the cached NSArray and st.axElems slice holds while
// leaving st.axPool intact. Used before rebuilding the array from the pool.
func releaseViewAXArray(st *viewState) {
	if st == nil {
		return
	}
	if st.axArr != 0 {
		release(st.axArr)
		st.axArr = 0
	}
	for _, el := range st.axElems {
		if el != 0 {
			release(el)
		}
	}
	st.axElems = nil
	st.axCacheValid = false
}

// cleanupViewAX releases cached accessibility arrays, pooled elements and their
// press/action closures (via element dealloc). Idempotent; call on the main thread
// at window teardown. External clients that still retain a KiteAXElement keep it
// alive (dealloc runs when the last reference drops).
func cleanupViewAX(st *viewState) {
	if st == nil {
		return
	}
	releaseViewAXArray(st)
	for k, el := range st.axPool {
		if el != 0 {
			release(el)
		}
		delete(st.axPool, k)
	}
	st.axPool = nil
	st.axLastFocused = nil
	st.axSyncing = false
}
