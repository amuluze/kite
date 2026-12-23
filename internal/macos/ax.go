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
	press func() bool
	inc   func() bool
	dec   func() bool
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
			if a.Value != "" {
				if a.NumericValue {
					if num, err := strconv.ParseFloat(a.Value, 64); err == nil {
						numObj := numFn(class("NSNumber"), sel("numberWithDouble:"), num)
						send(el, "setAccessibilityValue:", uintptr(numObj))
					}
				} else {
					valS := nsString(a.Value)
					send(el, "setAccessibilityValue:", uintptr(valS))
					release(valS)
				}
			}
			send(el, "setAccessibilityEnabled:", boolArg(a.Enabled))
			idS := nsString("kite-ax-" + strconv.Itoa(i))
			send(el, "setAccessibilityIdentifier:", uintptr(idS))
			release(idS)

			actFnLocal := actFn
			idx := i
			axActionStore.Store(uintptr(el), &axActions{
				press: func() bool {
					return actFnLocal != nil && actFnLocal(idx, "press")
				},
				inc: func() bool {
					return actFnLocal != nil && actFnLocal(idx, "increment")
				},
				dec: func() bool {
					return actFnLocal != nil && actFnLocal(idx, "decrement")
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
			axActionStore.Delete(uintptr(el))
			release(el)
		}
	}
	st.axElems = nil
	st.axCacheValid = false
}
