//go:build darwin && !ios

package macos

// PerformWindowDrag runs AppKit's native window drag tracking for a real
// left-mouse-down NSEvent on the main thread. It blocks until the drag gesture
// ends and must not be called with a nil/zero event.
func (w *Window) PerformWindowDrag(event uintptr) {
	if w == nil || w.closed.Load() || w.ns == 0 || event == 0 || !isMainThread() {
		return
	}
	send(w.ns, "performWindowDragWithEvent:", event)
}
