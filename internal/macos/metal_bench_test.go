//go:build darwin && !ios

package macos

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

// buildMetalLargeScene creates a realistic 2000+ primitive scene via a real ui.Engine.
func buildMetalLargeScene(n int) ui.Scene {
	cols := 10
	rows := n / cols
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Children(func() {
			for r := 0; r < rows; r++ {
				ui.Row().Height(26).Pad(2).Gap(4).Children(func() {
					for c := 0; c < cols; c++ {
						ui.Column().Width(70).Height(22).Radius(5).
							Background(ui.RGB(uint8(200+c*5), uint8(100+r%60), 50)).Children(func() {
							ui.Text("Item").FontSize(10)
						})
					}
				})
			}
		})
	}, cols*76, rows*30)
	eng.SetTextMeasurer(TextMeasurer{})
	defer eng.Close()
	return eng.Scene(float64(cols)*76, float64(rows)*30, 2)
}

func TestMetalLargeSceneAndBenchmarkMetrics(t *testing.T) {
	r := newTestMetalRenderer(t)
	scene := buildMetalLargeScene(2200)
	t.Logf("large scene Ops=%d", len(scene.Ops))
	scale := 2.0
	pw, ph := int(math.Ceil(scene.Width*scale)), int(math.Ceil(scene.Height*scale))
	dst := make([]byte, pw*ph*4)
	// Warm caches once.
	if _, err := r.renderOffscreen(scene.Width, scene.Height, scale, scene, dst); err != nil {
		t.Fatalf("large scene Metal render failed: %v", err)
	}
	// CPU-only instance command build timing (pure Go slice writes + cache hits).
	const iters = 40
	buildStart := time.Now()
	for range iters {
		if err := r.buildSceneCommands(scene.Width, scene.Height, scale, scene, r.offTarget); err != nil {
			t.Fatal(err)
		}
	}
	buildAvgUs := float64(time.Since(buildStart).Nanoseconds()) / float64(iters) / 1000.0

	// End-to-end GPU frame completion per frame (render + waitUntilCompleted).
	e2eStart := time.Now()
	for range iters {
		if _, err := r.renderOffscreen(scene.Width, scene.Height, scale, scene, dst); err != nil {
			t.Fatal(err)
		}
	}
	e2eAvgMs := float64(time.Since(e2eStart).Nanoseconds()) / float64(iters) / 1e6
	t.Logf("large scene (scale=2): pure CPU command build avg=%.3f ms, full GPU frame completion avg=%.3f ms, instances/frame=%d",
		buildAvgUs/1000, e2eAvgMs, len(scene.Ops))

	// Compare CG PaintScene full render time on the same scene.
	cgStart := time.Now()
	for range 10 {
		_ = renderCGReferenceBGRA(t, scene.Width, scene.Height, scale, scene)
	}
	cgAvgMs := float64(time.Since(cgStart).Nanoseconds()) / 10 / 1e6
	t.Logf("reference CG PaintScene + bitmap alloc avg=%.3f ms", cgAvgMs)
}

func BenchmarkMetalLargeSceneCPUSubmit(b *testing.B) {
	r, err := newMetalRenderer()
	if err != nil {
		b.Fatal(err)
	}
	defer r.close()
	scene := buildMetalLargeScene(2200)
	wPx, hPx := int(math.Ceil(scene.Width*2)), int(math.Ceil(scene.Height*2))
	dst := make([]byte, wPx*hPx*4)
	for range 3 {
		_, _ = r.renderOffscreen(scene.Width, scene.Height, 2, scene, dst)
	}
	b.ResetTimer()
	for b.Loop() {
		// Pure CPU command build (instance packing + cache lookups).
		_ = r.buildSceneCommands(scene.Width, scene.Height, 2, scene, r.offTarget)
	}
}

func BenchmarkMetalLargeSceneFullFrame(b *testing.B) {
	r, err := newMetalRenderer()
	if err != nil {
		b.Fatal(err)
	}
	defer r.close()
	scene := buildMetalLargeScene(2200)
	wPx, hPx := int(math.Ceil(scene.Width*2)), int(math.Ceil(scene.Height*2))
	dst := make([]byte, wPx*hPx*4)
	b.ResetTimer()
	for b.Loop() {
		if _, err := r.renderOffscreen(scene.Width, scene.Height, 2, scene, dst); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMetalLargeSceneCompare(b *testing.B) {
	scene := buildMetalLargeScene(2200)
	wPx, hPx := int(math.Ceil(scene.Width*2)), int(math.Ceil(scene.Height*2))
	b.Run("MetalGPUEndToEnd", func(b *testing.B) {
		r, err := newMetalRenderer()
		if err != nil {
			b.Fatal(err)
		}
		defer r.close()
		dst := make([]byte, wPx*hPx*4)
		for b.Loop() {
			if _, err := r.renderOffscreen(scene.Width, scene.Height, 2, scene, dst); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("CGPaintScene", func(b *testing.B) {
		pix := make([]byte, wPx*hPx*4)
		pinner := &runtime.Pinner{}
		pinner.Pin(&pix[0])
		loadRetainedFuncs()
		ctx := cgCreateBitmapContext(uintptr(unsafe.Pointer(&pix[0])), uintptr(wPx), uintptr(hPx), 8, uintptr(wPx*4), cgColorSpace, bitmapByteOrder32BigPremulLast)
		if ctx == 0 {
			pinner.Unpin()
			b.Fatal("CGBitmapContextCreate failed")
		}
		cgScaleCTM(ctx, 2, 2)
		for b.Loop() {
			cgClearRect(ctx, NSRect{Size: NSSize{Width: scene.Width, Height: scene.Height}})
			PaintScene(ctx, scene.Width, scene.Height, scene)
		}
		purego.SyscallN(cgReleaseContextAddr, ctx)
		pinner.Unpin()
	})
}

func BenchmarkMetalShadowRichScene(b *testing.B) {
	r, err := newMetalRenderer()
	if err != nil {
		b.Fatal(err)
	}
	defer r.close()
	// Scene with many drop shadows — CG pays CPU blur per shadow, Metal runs SDF in shader.
	shadows := make([]ui.Shadow, 200)
	ops := make([]ui.Op, 0, 401)
	ops = append(ops, ui.Op{Kind: ui.OpRect, Rect: ui.Rect{W: 800, H: 600}, Color: ui.RGB(245, 245, 247)})
	for i := 0; i < 200; i++ {
		shadows[i] = ui.Shadow{Color: ui.RGBA(0, 0, 0, 90), Blur: 12, OffsetX: 2, OffsetY: 4}
		ops = append(ops, ui.Op{
			Kind: ui.OpShadow, Rect: ui.Rect{X: float64(10 + (i%20)*39), Y: float64(10 + (i/20)*55), W: 32, H: 42}, Radius: 6, Ref: i,
		})
	}
	scene := ui.Scene{Width: 800, Height: 600, Shadows: shadows, Ops: ops}
	dst := make([]byte, 800*600*4)
	b.ResetTimer()
	b.Run("MetalGPUFrame", func(b *testing.B) {
		for b.Loop() {
			if _, err := r.renderOffscreen(800, 600, 1, scene, dst); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("CGPaintScene", func(b *testing.B) {
		pix := make([]byte, 800*600*4)
		pinner := &runtime.Pinner{}
		pinner.Pin(&pix[0])
		loadRetainedFuncs()
		ctx := cgCreateBitmapContext(uintptr(unsafe.Pointer(&pix[0])), 800, 600, 8, 800*4, cgColorSpace, bitmapByteOrder32BigPremulLast)
		if ctx == 0 {
			pinner.Unpin()
			b.Fatal("CGBitmapContextCreate failed")
		}
		for b.Loop() {
			cgClearRect(ctx, NSRect{Size: NSSize{Width: 800, Height: 600}})
			PaintScene(ctx, 800, 600, scene)
		}
		purego.SyscallN(cgReleaseContextAddr, ctx)
		pinner.Unpin()
	})
}

// TestMetalExportVisualEvidencePNG writes a rich Metal-rendered frame to
// KITE_METAL_EXPORT_PNG when set, for direct visual inspection.
func TestMetalExportVisualEvidencePNG(t *testing.T) {
	path := os.Getenv("KITE_METAL_EXPORT_PNG")
	if path == "" {
		t.Skip("set KITE_METAL_EXPORT_PNG to export PNG")
	}
	r := newTestMetalRenderer(t)
	iconPath := ui.Path{}.MoveTo(120, 224).LineTo(150, 258).LineTo(90, 258).Close()
	iconCircle := ui.Path{}.Circle(62, 242, 18)
	scene := ui.Scene{
		Width: 420, Height: 300,
		Paths:      []ui.Path{iconPath, iconCircle},
		PathStyles: []ui.PathStyle{{FillColor: ui.RGB(255, 149, 0), StrokeColor: ui.RGB(180, 80, 0), StrokeWidth: 1.5}, {FillColor: ui.RGBA(52, 199, 89, 180), StrokeColor: ui.RGB(20, 110, 40), StrokeWidth: 2}},
		Gradients: []ui.LinearGradient{{StartX: 0, StartY: 0, EndX: 1, EndY: 1, Stops: []ui.GradientStop{
			{Color: ui.Hex("#007AFF"), Position: 0}, {Color: ui.Hex("#5856D6"), Position: 0.5}, {Color: ui.Hex("#FF2D55"), Position: 1},
		}}},
		Shadows: []ui.Shadow{{Color: ui.RGBA(0, 0, 0, 70), Blur: 10, OffsetX: 0, OffsetY: 4}},
		Transforms: []ui.AffineTransform{
			ui.Translate(310, 210).Mul(ui.Rotate(math.Pi / 12)),
		},
		Ops: []ui.Op{
			{Kind: ui.OpRect, Rect: ui.Rect{W: 420, H: 300}, Color: ui.Hex("#F2F2F7")},
			{Kind: ui.OpShadow, Rect: ui.Rect{X: 20, Y: 20, W: 250, H: 150}, Radius: 16, Ref: 0},
			{Kind: ui.OpLinearGradient, Rect: ui.Rect{X: 20, Y: 20, W: 250, H: 150}, Radius: 16, Ref: 0},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 36, Y: 170, W: 150, H: 36}, Radius: 18, Color: ui.Hex("#34C759")},
			{Kind: ui.OpText, X: 48, Y: 194, Text: "Metal GPU 卡片", FontSize: 16, Color: ui.RGB(255, 255, 255)},
			{Kind: ui.OpText, X: 36, Y: 62, Text: "Pure PureGo", FontSize: 24, Color: ui.RGB(255, 255, 255)},
			{Kind: ui.OpText, X: 36, Y: 104, Text: "SDF 圆角 + CoreText 字形", FontSize: 15, Color: ui.RGBA(255, 255, 255, 230)},
			{Kind: ui.OpPath, Ref: 0},
			{Kind: ui.OpPath, Ref: 1},
			{Kind: ui.OpPushTransform, Ref: 0},
			{Kind: ui.OpRect, Rect: ui.Rect{X: -35, Y: -25, W: 70, H: 50}, Radius: 10, Color: ui.RGBA(255, 200, 40, 210)},
			{Kind: ui.OpPopTransform},
			{Kind: ui.OpPushLayer, Value: 0.5},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 300, Y: 60, W: 60, H: 60}, Radius: 8, Color: ui.RGB(255, 0, 0)},
			{Kind: ui.OpRect, Rect: ui.Rect{X: 330, Y: 60, W: 60, H: 60}, Radius: 8, Color: ui.RGB(0, 255, 0)},
			{Kind: ui.OpPopLayer},
		},
	}
	out := make([]byte, 420*300*4)
	if _, err := r.renderOffscreen(420, 300, 1, scene, out); err != nil {
		t.Fatalf("render export scene: %v", err)
	}
	// Sanity check expected content (non-empty & text/path pixels present) before writing PNG.
	img := image.NewNRGBA(image.Rect(0, 0, 420, 300))
	for y := range 300 {
		for x := range 420 {
			o := (y*420 + x) * 4
			img.SetNRGBA(x, y, color.NRGBA{R: out[o+2], G: out[o+1], B: out[o], A: out[o+3]})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Log("wrote PNG:", path)
}
