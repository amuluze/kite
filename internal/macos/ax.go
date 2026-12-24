//go:build darwin && !ios

package macos

import (
	"strconv"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

type axActions struct {
	press    func() bool
	inc      func() bool
	dec      func() bool
	setValue func(string) bool
	// value holds a retained ObjC id (NSString or NSNumber) for accessibilityValue.
	value id
}

var (
	axClassOnce   sync.Once
	axActionStore sync.Map // map[uintptr]*axActions keyed by KiteAXElement pointer
)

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
			method("accessibilityValue", func(self id, _ objc.SEL) id {
				return axCurrentValue(self)
			}),
			method("setAccessibilityValue:", func(self id, _ objc.SEL, val id) {
				axSetValue(self, val)
			}),
			method("dealloc", func(self id, cmd objc.SEL) {
				// Action closures survive AX array cache rebuilds so assistive clients
				// holding a cached element ref can still invoke actions; they are
				// released here when the element itself is deallocated.
				if v, ok := axActionStore.LoadAndDelete(uintptr(self)); ok {
					release(v.(*axActions).value)
				}
				self.SendSuper(cmd)
			}),
		})
	})
}

func axRun(self id, op int) bool {
	if v, ok := axActionStore.Load(uintptr(self)); ok {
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
		old := a.value
		a.value = retain(val)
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

func viewAXChildren(view id) id {
	st := lookupView(view)
	if st == nil {
		return send(class("NSArray"), "array")
	}
	if st.axCacheValid && st.axArr != 0 {
		return send(retain(st.axArr), "autorelease")
	}
	cleanupViewAX(st)
	registerAXClasses()
	load()

	snapFn := st.callbacks.OnAXSnapshot
	actFn := st.callbacks.OnAXAction
	nodeActFn := st.callbacks.OnAXNodeAction
	nodes := []ui.AXNode(nil)
	if snapFn != nil {
		nodes = snapFn()
	}

	arr := send(send(class("NSMutableArray"), "alloc"), "init")
	st.axArr = arr

	var numFn func(cls id, s objc.SEL, v float64) id
	purego.RegisterFunc(&numFn, msgSendAddr)

	withPool(func() {
		for i, a := range nodes {
			frame := axScreenRect(view, a.Bounds)
			roleS := nsString(string(a.Role))
			labelS := nsString(a.Label)
			el := send(send(class("KiteAXElement"), "alloc"), "init")
			if el == 0 {
				release(roleS)
				release(labelS)
				continue
			}
			send(el, "setAccessibilityRole:", uintptr(roleS))
			send(el, "setAccessibilityLabel:", uintptr(labelS))
			msgSetRect(el, sel("setAccessibilityFrame:"), frame)
			send(el, "setAccessibilityParent:", uintptr(view))
			release(roleS)
			release(labelS)
			// Retain initial value into axActions without calling our overridden
			// setAccessibilityValue: (initial snapshot must not write back to app signals).
			var initialVal id
			if a.Value != "" {
				if a.NumericValue {
					if num, err := strconv.ParseFloat(a.Value, 64); err == nil {
						initialVal = numFn(class("NSNumber"), sel("numberWithDouble:"), num)
						retain(initialVal)
					}
				} else {
					// nsString returns an owned (+1) reference already; axActions
					// takes ownership of that single reference and dealloc releases it.
					initialVal = nsString(a.Value)
				}
			}
			send(el, "setAccessibilityEnabled:", boolArg(a.Enabled))
			if a.Role == ui.AXRoleRow {
				send(el, "setAccessibilitySelected:", boolArg(a.Selected))
			}
			if a.PosInSet > 0 && sendBool(el, "respondsToSelector:", uintptr(sel("setAccessibilityIndex:"))) {
				send(el, "setAccessibilityIndex:", uintptr(a.PosInSet-1))
			}
			if a.Hint != "" {
				hintS := nsString(a.Hint)
				send(el, "setAccessibilityHelp:", uintptr(hintS))
				release(hintS)
			}
			idS := nsString("kite-ax-" + strconv.Itoa(i))
			send(el, "setAccessibilityIdentifier:", uintptr(idS))
			release(idS)

			// Bind actions to the stable node reference and node-identity callback
			// rather than snapshot index i (which can be stale relative to later
			// snapshots or tree reorders). Legacy index callbacks only serve tests
			// or embedders that do not install OnAXNodeAction.
			actFnLocal := actFn
			nodeActFnLocal := nodeActFn
			nodeRef := a.Target()
			idx := i
			callAction := func(action, val string) bool {
				if nodeActFnLocal != nil {
					return nodeActFnLocal(nodeRef, action, val)
				}
				return actFnLocal != nil && actFnLocal(idx, action)
			}
			axActionStore.Store(uintptr(el), &axActions{
				value: initialVal,
				press: func() bool {
					return callAction("press", "")
				},
				inc: func() bool {
					return callAction("increment", "")
				},
				dec: func() bool {
					return callAction("decrement", "")
				},
				setValue: func(s string) bool {
					return callAction("setValue", s)
				},
			})
			send(arr, "addObject:", uintptr(el))
			st.axElems = append(st.axElems, el)
		}
	})
	st.axCacheValid = true
	return send(retain(st.axArr), "autorelease")
}

// cleanupViewAX releases cached accessibility arrays and elements and removes
// their press/action closures. Idempotent; call on the main thread.
func cleanupViewAX(st *viewState) {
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
