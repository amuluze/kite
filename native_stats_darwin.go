//go:build darwin && !ios

package kite

import "github.com/amuluze/kite/internal/macos"

func nativeResourceStatsImpl() ResourceStats {
	s := macos.ResourceStats()
	return ResourceStats{
		OpenWindows:    s.OpenWindows,
		WindowRegistry: s.WindowRegistry,
		MenuItemTags:   s.MenuItemTags,
		CachedImages:   s.CachedImages,
	}
}
