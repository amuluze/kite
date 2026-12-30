//go:build darwin && !ios

package macos

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/amuluze/kite/ui"
)

// Bounded CF handle caches for frequently repeated paint payloads. All entries
// are owned by their LRU and released on eviction via CFRelease. A cached handle
// is borrowed by callers and must never be released by the caller.
const (
	maxCachedPaintColors    = 256
	maxCachedPaintGradients = 256
)

var (
	paintColorLRU    = newLRUCache[ui.Color](maxCachedPaintColors)
	paintGradientLRU = newLRUCache[paintGradientKey](maxCachedPaintGradients)
)

type paintGradientKey struct {
	hash  uint64
	count int
}

// gradientCacheKey hashes raw (unclamped/unsorted) stops so cache hits never call
// EffectiveStops (which allocates and sorts a copy). Two raw stop lists that
// normalize to the same effective stops simply occupy two entries harmlessly.
func gradientCacheKey(stops []ui.GradientStop) (uint64, int) {
	const fnvOffset64 = 14695981039346656037
	const fnvPrime64 = 1099511628211
	h := uint64(fnvOffset64) ^ uint64(len(stops))*0x9e3779b97f4a7c15
	var buf [8]byte
	for _, s := range stops {
		vals := [5]uint64{
			math.Float64bits(s.Position),
			math.Float64bits(s.Color.R),
			math.Float64bits(s.Color.G),
			math.Float64bits(s.Color.B),
			math.Float64bits(s.Color.A),
		}
		for _, v := range vals {
			for i := range 8 {
				buf[i] = byte(v >> (8 * i))
			}
			for _, b := range buf {
				h ^= uint64(b)
				h *= fnvPrime64
			}
		}
	}
	return h, len(stops)
}

func cachedColorRef(c ui.Color) uintptr {
	return paintColorLRU.getOrAdd(c, func() uintptr {
		comps := [4]float64{c.R, c.G, c.B, c.A}
		var pinner runtime.Pinner
		pinner.Pin(&comps[0])
		defer pinner.Unpin()
		return cgColorCreate(cgColorSpace, uintptr(unsafe.Pointer(&comps[0])))
	}, func(ref uintptr) { cfRelease(ref) })
}

func cachedGradientRef(g ui.LinearGradient) uintptr {
	h, n := gradientCacheKey(g.Stops)
	return paintGradientLRU.getOrAdd(paintGradientKey{hash: h, count: n}, func() uintptr {
		stops := g.EffectiveStops()
		if len(stops) == 0 {
			return 0
		}
		comps := make([]float64, len(stops)*4)
		locs := make([]float64, len(stops))
		for i, s := range stops {
			comps[i*4] = s.Color.R
			comps[i*4+1] = s.Color.G
			comps[i*4+2] = s.Color.B
			comps[i*4+3] = s.Color.A
			locs[i] = s.Position
		}
		var pinner runtime.Pinner
		pinner.Pin(&comps[0])
		pinner.Pin(&locs[0])
		grad := cgGradientCreateWithColors(cgColorSpace, uintptr(unsafe.Pointer(&comps[0])), uintptr(unsafe.Pointer(&locs[0])), uintptr(len(stops)))
		pinner.Unpin()
		runtime.KeepAlive(comps)
		runtime.KeepAlive(locs)
		return grad
	}, func(ref uintptr) { cfRelease(ref) })
}
