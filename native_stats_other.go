//go:build !darwin || ios

package kite

func nativeResourceStatsImpl() ResourceStats {
	return ResourceStats{}
}
