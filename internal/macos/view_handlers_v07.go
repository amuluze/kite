//go:build darwin && !ios

package macos

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// Pure-Go KiteView event handlers extracted from ObjC method closures so their
// routing and math can be tested deterministically without IMP float returns.

func viewHandleMagnify(st *viewState, x, y, magnification float64) {
	if st == nil || st.callbacks.OnMagnify == nil || math.IsNaN(magnification) {
		return
	}
	st.callbacks.OnMagnify(x, y, magnification)
}

func viewHandleSwipe(st *viewState, dx, dy float64) {
	if st == nil || st.callbacks.OnSwipe == nil {
		return
	}
	st.callbacks.OnSwipe(dx, dy)
}

func viewHandleScroll(st *viewState, x, y, rawDX, rawDY float64, precise bool, momentumPhase uint) {
	if st == nil {
		return
	}
	ndx, ndy := normalizeScrollDelta(rawDX, precise), normalizeScrollDelta(rawDY, precise)
	if st.callbacks.OnScrollPhase != nil {
		st.callbacks.OnScrollPhase(x, y, ndx, ndy, momentumPhase)
	} else if st.callbacks.OnScroll != nil {
		st.callbacks.OnScroll(x, y, ndx, ndy)
	}
}

func viewHandleMouseDown(st *viewState, self id, x, y float64, clickCount int, mods ui.Modifiers, window *Window) {
	if st == nil {
		return
	}
	// macOS standard: Control+click acts as right-click context menu trigger.
	if mods&ui.ModCtrl != 0 {
		if st.callbacks.OnRightMouseDown != nil {
			st.callbacks.OnRightMouseDown(x, y, 0)
		}
		return
	}
	if st.callbacks.OnWindowDragAt != nil && st.callbacks.OnWindowDragAt(x, y, 0) {
		return
	}
	if window != nil && window.ns != 0 {
		send(window.ns, "makeFirstResponder:", uintptr(self))
	}
	if st.callbacks.OnMouseDown != nil {
		if clickCount < 1 {
			clickCount = 1
		}
		st.callbacks.OnMouseDown(x, y, clickCount, mods)
	}
}
