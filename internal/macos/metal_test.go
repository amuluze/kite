//go:build darwin && !ios

package macos

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

// renderCGReferenceBGRA renders scene via existing CG PaintScene into a fresh
// CGBitmapContext and returns top-left-origin BGRA bytes for pixel comparison.
func renderCGReferenceBGRA(t *testing.T, viewW, viewH, scale float64, scene ui.Scene) []byte {
	t.Helper()
	load()
	loadRetainedFuncs()
	pw := int(math.Ceil(viewW * scale))
	ph := int(math.Ceil(viewH * scale))
	pix := make([]byte, pw*ph*4)
	pinner := &runtime.Pinner{}
	pinner.Pin(&pix[0])
	ctx := cgCreateBitmapContext(uintptr(unsafe.Pointer(&pix[0])), uintptr(pw), uintptr(ph), 8, uintptr(pw*4), cgColorSpace, bitmapByteOrder32BigPremulLast)
	if ctx == 0 {
		pinner.Unpin()
		t.Fatal("CGBitmapContextCreate failed")
	}
	cgScaleCTM(ctx, scale, scale)
	// Clear background to opaque white to match non-clear scenes cleanly.
	PaintScene(ctx, viewW, viewH, scene)
	purego.SyscallN(cgReleaseContextAddr, ctx)
	pinner.Unpin()
	// Stored memory is RGBA (premul last big-endian label verified in RetainedPainter); swap R/B to BGRA.
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
	}
	return pix
}

func pixelDiffStats(a, b []byte) (matchWithin6 float64, meanAbs float64) {
	n := len(a) / 4
	if n == 0 {
		return 0, 0
	}
	ok := 0
	var sum float64
	for i := 0; i < n; i++ {
		var pd int
		for c := 0; c < 4; c++ {
			d := int(a[i*4+c]) - int(b[i*4+c])
			if d < 0 {
				d = -d
			}
			if d > pd {
				pd = d
			}
			sum += float64(d)
		}
		if pd <= 6 {
			ok++
		}
	}
	return float64(ok) / float64(n), sum / float64(len(a))
}

func TestMetalInstanceLayoutSize(t *testing.T) {
	if sz := unsafe.Sizeof(gpuInstance{}); sz != 112 {
		t.Fatalf("gpuInstance size = %d, want 112", sz)
	}
}

func TestMetalInitAndSolidShapesPixels(t *testing.T) {
	r, err := newMetalRenderer()
	if err != nil {
		t.Fatalf("newMetalRenderer: %v", err)
	}
	defer r.close()

	scene := ui.Scene{
		Width: 200, Height: 160,
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{X: 0, Y: 0, W: 200, H: 160}, Color: ui.RGB(245, 247, 250)},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 20, Y: 20, W: 90, H: 60}, Radius: 12, Color: ui.Hex("#007AFF")},
			{Kind: ui.OpStrokeRect, Rect: ui.Rect{X: 120, Y: 25, W: 50, H: 50}, Radius: 10, Width: 4, Color: ui.RGB(220, 40, 60)},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 40, Y: 50, W: 80, H: 50}, Radius: 8, Color: ui.RGBA(40, 200, 90, 140)},
			{Kind: ui.OpLine, X: 20, Y: 130, X2: 180, Y2: 110, Width: 5, Color: ui.RGB(120, 60, 180)},
		},
	}
	for _, scale := range []float64{1, 2} {
		wPx := int(scene.Width * scale)
		hPx := int(scene.Height * scale)
		dst := make([]byte, wPx*hPx*4)
		st, err := r.renderOffscreen(scene.Width, scene.Height, scale, scene, dst)
		if err != nil {
			t.Fatalf("renderOffscreen scale=%.1f: %v", scale, err)
		}
		if st.DrawCalls == 0 || st.Instances == 0 {
			t.Fatalf("expected GPU draw calls, stats=%+v", st)
		}
		ref := renderCGReferenceBGRA(t, scene.Width, scene.Height, scale, scene)
		ratio, meanDiff := pixelDiffStats(dst, ref)
		t.Logf("scale=%.1f stats=%+v matchWithin6=%.4f meanAbsDiff=%.3f", scale, st, ratio, meanDiff)
		if ratio < 0.98 || meanDiff > 2.5 {
			t.Fatalf("solid shapes mismatch CG at scale %.1f: ratio=%.4f meanDiff=%.3f", scale, ratio, meanDiff)
		}
	}

	// Rotated rect via OpPushTransform
	s2 := ui.Scene{
		Width: 160, Height: 160,
		Transforms: []ui.AffineTransform{ui.ScaleAround(1, 1, 80, 80).Mul(ui.Rotate(math.Pi / 7).Mul(ui.Translate(0, 0)))},
	}
	s2.Transforms = []ui.AffineTransform{
		ui.Translate(80, 80).Mul(ui.Rotate(0.5)).Mul(ui.Translate(-40, -30)),
	}
	s2.Ops = []ui.Op{
		{Kind: ui.OpRect, Rect: ui.Rect{W: 160, H: 160}, Color: ui.RGB(255, 255, 255)},
		{Kind: ui.OpPushTransform, Ref: 0},
		{Kind: ui.OpRect, Rect: ui.Rect{W: 80, H: 60}, Radius: 10, Color: ui.RGB(255, 80, 0)},
		{Kind: ui.OpPopTransform},
	}
	dst := make([]byte, 160*160*4)
	if _, err := r.renderOffscreen(160, 160, 1, s2, dst); err != nil {
		t.Fatalf("rotated render: %v", err)
	}
	ref := renderCGReferenceBGRA(t, 160, 160, 1, s2)
	ratio, meanDiff := pixelDiffStats(dst, ref)
	t.Logf("rotated rect matchWithin6=%.4f meanDiff=%.3f", ratio, meanDiff)
	if ratio < 0.98 || meanDiff > 2.5 {
		t.Fatalf("rotated SDF mismatch CG: ratio=%.4f meanDiff=%.3f", ratio, meanDiff)
	}

	r.close() // idempotent
}
