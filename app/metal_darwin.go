//go:build darwin && !ios

package app

// SetMetalRenderer opts the window into the pure-Go Metal GPU renderer for its
// CoreGraphics scenes (experimental opt-in, G8 additive). It is off by default.
// Passing false disables Metal and returns drawing to CoreGraphics. When Metal
// cannot initialize it returns false; individual frames with unsupported ops
// automatically render through the CoreGraphics path instead. Must be called on
// the main UI thread.
func (w *Window) SetMetalRenderer(enabled bool) bool {
	if w == nil || w.native == nil {
		return false
	}
	return w.native.SetMetalRendererEnabled(enabled)
}
