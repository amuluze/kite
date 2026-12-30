//go:build darwin && !ios

package macos

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestPaintResourceCachesReuseAndBound(t *testing.T) {
	load()
	paintColorLRU.reset(cfRelease)
	paintGradientLRU.reset(cfRelease)
	t.Cleanup(func() {
		paintColorLRU.reset(cfRelease)
		paintGradientLRU.reset(cfRelease)
	})

	// Color cache returns identical live CF handle for identical colors and keeps bounded size.
	c1 := ui.Color{R: 0.2, G: 0.4, B: 0.6, A: 1}
	r1 := cachedColorRef(c1)
	if r1 == 0 {
		t.Fatal("cachedColorRef returned 0")
	}
	if r2 := cachedColorRef(c1); r2 != r1 {
		t.Fatalf("expected color cache hit to return same handle %x, got %x", r1, r2)
	}
	for i := range maxCachedPaintColors + 32 {
		c := ui.Color{R: float64(i%97) / 97, G: float64(i%53) / 53, B: float64(i%31) / 31, A: float64((i%89)+1) / 90}
		cachedColorRef(c)
	}
	if got := paintColorLRU.len(); got > maxCachedPaintColors {
		t.Fatalf("color cache exceeded capacity: got %d, cap %d", got, maxCachedPaintColors)
	}

	// Gradient cache reuses handle by stops content and ignores slice allocation on hit.
	g := ui.LinearGradient{
		StartX: 0, StartY: 0, EndX: 1, EndY: 0,
		Stops: []ui.GradientStop{
			{Position: 0, Color: ui.Hex("#112233")},
			{Position: 0.5, Color: ui.Hex("#446688")},
			{Position: 1, Color: ui.Hex("#AABBCC")},
		},
	}
	gr1 := cachedGradientRef(g)
	if gr1 == 0 {
		t.Fatal("cachedGradientRef returned 0")
	}
	if gr2 := cachedGradientRef(g); gr2 != gr1 {
		t.Fatalf("expected gradient cache hit to return same handle %x, got %x", gr1, gr2)
	}
	gDiff := g
	gDiff.Stops = append([]ui.GradientStop(nil), g.Stops...)
	gDiff.Stops[1].Position = 0.6
	if grDiff := cachedGradientRef(gDiff); grDiff == 0 || grDiff == gr1 {
		t.Fatalf("expected distinct handle for changed stop position, got %x vs %x", grDiff, gr1)
	}
	for i := range maxCachedPaintGradients + 16 {
		gi := g
		gi.Stops = append([]ui.GradientStop(nil), g.Stops...)
		gi.Stops[0].Position = math.Mod(float64(i)*0.013, 1)
		cachedGradientRef(gi)
	}
	if got := paintGradientLRU.len(); got > maxCachedPaintGradients {
		t.Fatalf("gradient cache exceeded capacity: got %d, cap %d", got, maxCachedPaintGradients)
	}

	// Gradient key must be deterministic and distinguish stop fields.
	k1, k1n := gradientCacheKey(g.Stops)
	k2, k2n := gradientCacheKey(g.Stops)
	if k1 != k2 || k1n != k1n || k1n != len(g.Stops) {
		t.Fatalf("unstable gradient key: (%x,%d) vs (%x,%d)", k1, k1n, k2, k2n)
	}
}
