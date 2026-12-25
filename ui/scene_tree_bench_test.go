package ui

import (
	"fmt"
	"testing"
)

// benchScaledEngine builds rows of small node groups whose total Node count
// scales approximately with `nodes`, with one paint-only foreground binding.
func benchScaledEngine(b *testing.B, nodes int) (*Engine, *Signal[Color]) {
	b.Helper()
	color := NewSignal(RGB(10, 20, 30))
	e := NewEngine(func() {
		Column().Fill().Pad(8).Gap(2).Children(func() {
			rows := max(1, nodes/4)
			for r := range rows {
				Row().Gap(4).Children(func() {
					Text(fmt.Sprintf("item-%d", r)).FontSize(12)
					Text("label").FontSize(12)
					Text("value").FontSize(12).Foreground(color)
				})
			}
		})
	}, 640, 480)
	b.Cleanup(func() { e.Close() })
	e.Build()
	e.Scene(640, 480, 1)
	return e, color
}

func BenchmarkSceneCleanTreeScale(b *testing.B) {
	for _, n := range []int{100, 500, 2000} {
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			e, _ := benchScaledEngine(b, n)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_ = e.Scene(640, 480, 1)
			}
		})
	}
}

func BenchmarkScenePaintOnlyTreeScale(b *testing.B) {
	for _, n := range []int{100, 500, 2000} {
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			e, color := benchScaledEngine(b, n)
			colors := []Color{RGB(10, 20, 30), RGB(200, 100, 50)}
			i := 0
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				color.Set(colors[i&1])
				i++
				_ = e.Scene(640, 480, 1)
			}
		})
	}
}
