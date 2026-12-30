//go:build darwin && !ios

package macos

import (
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

func TestRetainedPainterScalesAlphaAndTransform(t *testing.T) {
	for _, scale := range []float64{1.0, 1.25, 2.0} {
		t.Run(fmt.Sprintf("scale=%.2f", scale), func(t *testing.T) {
			loadRetainedFuncs()
			const w, h = 300.0, 180.0
			pw, ph := int(w*scale+0.5), int(h*scale+0.5)
			dst := newNativeBitmap(t, pw, ph)
			defer dst.release()
			ref := newNativeBitmap(t, pw, ph)
			defer ref.release()
			cgScaleCTM(dst.ctx, scale, scale)
			cgScaleCTM(ref.ctx, scale, scale)

			label := ui.NewSignal("Item 0")
			cardW := ui.NewSignal(140.0)
			eng := ui.NewEngine(func() {
				ui.Column().Fill().Background(ui.Hex("#20242C")).Pad(16).Gap(12).Children(func() {
					ui.Column().Width(cardW).Height(60).Pad(8).Opacity(0.85).Radius(8).Background(ui.Hex("#3A5078")).Children(func() {
						ui.Text(label).FontSize(15)
					})
					ui.Column().Width(120).Height(36).Background(ui.Hex("#B04040")).Radius(6).Transform(ui.Scale(1.08, 1.08)).Children(func() {
						ui.Text("Scaled")
					})
				})
			}, w, h)
			eng.SetTextMeasurer(TextMeasurer{})
			defer eng.Close()

			rp := newRetainedPainter()
			defer rp.Close()

			check := func(step int) {
				t.Helper()
				clearTestBitmap(t, ref.ctx, int(w*scale), int(h*scale))
				PaintScene(ref.ctx, w, h, eng.Scene(w, h, scale))
				if d := countBitmapDiff(dst.pixels, ref.pixels); d != 0 {
					t.Fatalf("scale %.2f step %d: %d differing pixels", scale, step, d)
				}
			}
			rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
			check(0)

			// Same-op-count text mutation (may intersect transform/clips; still must be pixel-exact).
			label.Set("Item 1")
			rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
			check(1)

			// Card width change (Op count unchanged or changed; must match full redraw).
			cardW.Set(175)
			rp.Paint(dst.ctx, w, h, scale, eng.Scene(w, h, scale))
			check(3)
		})
	}
}

type benchSurface struct {
	ctx     uintptr
	pixels  []byte
	cleanup func()
}

func newBenchSurface(b *testing.B, w, h int) benchSurface {
	b.Helper()
	load()
	var bmpCreate func(data uintptr, width, height, bitsPerComp, bytesPerRow, space uintptr, bitmapInfo uint32) uintptr
	purego.RegisterLibFunc(&bmpCreate, libCG, "CGBitmapContextCreate")
	pixels := make([]byte, w*h*4)
	pinner := &runtime.Pinner{}
	pinner.Pin(&pixels[0])
	ctx := bmpCreate(uintptr(unsafe.Pointer(&pixels[0])), uintptr(w), uintptr(h), 8, uintptr(w*4), cgColorSpace, bitmapByteOrder32BigPremulLast)
	if ctx == 0 {
		b.Fatal("CGBitmapContextCreate failed")
	}
	return benchSurface{ctx: ctx, pixels: pixels, cleanup: func() {
		purego.SyscallN(cgReleaseContextAddr, ctx)
		pinner.Unpin()
	}}
}

func benchLabelEngine(label *ui.Signal[string], rows int) *ui.Engine {
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Background(ui.Hex("#1E2028")).Pad(24).Gap(10).Children(func() {
			for r := range rows {
				rowLabel := label
				if r > 0 {
					rowLabel = ui.NewSignal("Static row label")
				}
				ui.Row().Gap(12).Children(func() {
					ui.Text("Field label").FontSize(14).Width(140)
					ui.TextInput(rowLabel).Width(220).Height(26)
				})
			}
		})
	}, 640, 420)
	eng.SetTextMeasurer(TextMeasurer{})
	return eng
}

func BenchmarkLabelChangeSmall(b *testing.B) {
	runLabelChangeBench(b, 6, true)
}
func BenchmarkLabelChangeLarge(b *testing.B) {
	runLabelChangeBench(b, 60, true)
}
func BenchmarkFullPaintSmall(b *testing.B) {
	runLabelChangeBench(b, 6, false)
}
func BenchmarkFullPaintLarge(b *testing.B) {
	runLabelChangeBench(b, 60, false)
}

func runLabelChangeBench(b *testing.B, rows int, retained bool) {
	b.Helper()
	loadRetainedFuncs()
	const w, h, scale = 640.0, 420.0, 2.0
	s := newBenchSurface(b, int(w*scale), int(h*scale))
	defer s.cleanup()
	cgScaleCTM(s.ctx, scale, scale)

	names := []string{"Value: 100", "Value: 101"}
	label := ui.NewSignal(names[0])
	eng := benchLabelEngine(label, rows)
	defer eng.Close()
	sc := eng.Scene(w, h, scale)
	b.Logf("scene ops=%d", len(sc.Ops))

	rp := newRetainedPainter()
	defer rp.Close()
	rp.Paint(s.ctx, w, h, scale, sc)

	b.ResetTimer()
	b.ReportAllocs()
	idx := 0
	for b.Loop() {
		idx = 1 - idx
		label.Set(names[idx])
		scene := eng.Scene(w, h, scale)
		if retained {
			rp.Paint(s.ctx, w, h, scale, scene)
		} else {
			PaintScene(s.ctx, w, h, scene)
		}
	}
}
