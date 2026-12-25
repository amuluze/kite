//go:build darwin && !ios

package macos

import (
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

func benchCoreTextTree(b *testing.B, nodes int) (*ui.Engine, *ui.Signal[ui.Color]) {
	b.Helper()
	load()
	color := ui.NewSignal(ui.RGB(10, 20, 30))
	e := ui.NewEngine(func() {
		ui.Column().Fill().Pad(8).Gap(2).Children(func() {
			rows := max(1, nodes/4)
			for r := range rows {
				ui.Row().Gap(4).Children(func() {
					ui.Text(fmt.Sprintf("item-%d", r)).FontSize(12)
					ui.Text("label").FontSize(12)
					ui.Text("value").FontSize(12).Foreground(color)
				})
			}
		})
	}, 640, 480)
	b.Cleanup(func() { e.Close() })
	e.SetTextMeasurer(TextMeasurer{})
	e.Build()
	e.Scene(640, 480, 1)
	return e, color
}

// BenchmarkPaintSceneTreeScale measures pure CoreGraphics display-list replay
// of an already built Scene (no engine relayout or display-list rebuild).
func BenchmarkPaintSceneTreeScale(b *testing.B) {
	for _, n := range []int{100, 500, 2000} {
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			e, _ := benchCoreTextTree(b, n)
			scene := e.Scene(640, 480, 1)
			canvas := newBitmapCanvas(640, 480)
			b.Cleanup(canvas.release)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				PaintScene(canvas.ctx, 640, 480, scene)
			}
		})
	}
}

// BenchmarkSceneAndPaintTreeScale measures full paint-only update cost: signal
// change + display-list rebuild + CoreGraphics CoreText paint.
func BenchmarkSceneAndPaintTreeScale(b *testing.B) {
	for _, n := range []int{100, 500, 2000} {
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			e, color := benchCoreTextTree(b, n)
			canvas := newBitmapCanvas(640, 480)
			b.Cleanup(canvas.release)
			colors := []ui.Color{ui.RGB(10, 20, 30), ui.RGB(200, 100, 50)}
			i := 0
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				color.Set(colors[i&1])
				i++
				scene := e.Scene(640, 480, 1)
				PaintScene(canvas.ctx, 640, 480, scene)
			}
		})
	}
}
