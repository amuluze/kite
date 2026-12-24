//go:build darwin && !ios

package macos

// ResourceStatsSnapshot is a read-only snapshot of native global registries and
// caches used to assert leak baselines after window/menu/image churn.
type ResourceStatsSnapshot struct {
	OpenWindows     int
	WindowRegistry  int
	ViewRegistry    int
	MenuItemTags    int
	CachedImages    int
	ImageCacheBytes int
}

// ResourceStats returns current native registry and cache counts.
func ResourceStats() ResourceStatsSnapshot {
	var s ResourceStatsSnapshot
	if activeApp != nil {
		s.OpenWindows = len(activeApp.openWindowsSnapshot())
	}
	windowStates.Range(func(_, _ any) bool {
		s.WindowRegistry++
		return true
	})
	viewStates.Range(func(_, _ any) bool {
		s.ViewRegistry++
		return true
	})
	menuCallbackMu.Lock()
	s.MenuItemTags = len(menuEntries)
	menuCallbackMu.Unlock()

	cgImageCache.mu.Lock()
	s.CachedImages = len(cgImageCache.entries)
	s.ImageCacheBytes = cgImageCache.bytes
	cgImageCache.mu.Unlock()
	return s
}
