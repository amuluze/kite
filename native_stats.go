package kite

// ResourceStats is a read-only snapshot of macOS native registries and caches
// (open windows, native window registry entries, menu item tag entries and
// cached native images). On non-darwin platforms all counts are zero.
type ResourceStats struct {
	OpenWindows    int
	WindowRegistry int
	MenuItemTags   int
	CachedImages   int
}

// NativeResourceStats returns current native window/menu/image registry counts
// for leak-baseline diagnostics.
func NativeResourceStats() ResourceStats {
	return nativeResourceStatsImpl()
}
