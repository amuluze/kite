package ui

import "testing"

func benchmarkEngine(b *testing.B) (*Engine, *Signal[Color], *Signal[int]) {
	b.Helper()
	color := NewSignal(RGB(0, 0, 0))
	count := NewSignal(0)
	view := func() {
		Column().Fill().Pad(16).Gap(4).Children(func() {
			Textf("Count: %d", count).Key("count").Foreground(color)
			for i := 0; i < 40; i++ {
				Textf("Row %02d", i).FontSize(14)
			}
		})
	}
	e := NewEngine(view, 480, 320)
	e.Build()
	e.Scene(480, 320, 1)
	return e, color, count
}

func BenchmarkSceneClean(b *testing.B) {
	e, _, _ := benchmarkEngine(b)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Scene(480, 320, 1)
	}
}

func BenchmarkScenePaintOnlyChange(b *testing.B) {
	e, color, _ := benchmarkEngine(b)
	colors := []Color{RGB(0, 0, 0), RGB(255, 255, 255)}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		color.Set(colors[i&1])
		i++
		e.Scene(480, 320, 1)
	}
}

func BenchmarkSceneLayoutChange(b *testing.B) {
	e, _, count := benchmarkEngine(b)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		count.Set(i)
		i++
		e.Scene(480, 320, 1)
	}
}
