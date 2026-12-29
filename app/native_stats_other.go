//go:build !darwin || ios

package app

func nativeResourceStatsImpl() ResourceStats {
	return ResourceStats{}
}
