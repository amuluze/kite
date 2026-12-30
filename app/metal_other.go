//go:build !darwin || ios

package app

// SetMetalRenderer opts the window into the pure-Go Metal GPU renderer on macOS.
// On unsupported platforms it returns false without effect.
func (w *Window) SetMetalRenderer(enabled bool) bool {
	return false
}
