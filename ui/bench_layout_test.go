package ui

import "testing"

// BenchmarkLayout measures a full layout + measure pass over 1,000 leaf text
// nodes (40 rows x 25 cells) plus their 41 container nodes. Run with:
//
//	go test -run=^$ -bench=BenchmarkLayout -benchmem -count=5 ./ui
func BenchmarkLayout(b *testing.B) {
	e := NewEngine(func() {
		Column().Fill().Children(func() {
			for range 40 {
				Row().Children(func() {
					for range 25 {
						Text("cell").FontSize(14)
					}
				})
			}
		})
	}, 1200, 1200)
	e.textMeasure = heuristicMeasurer{}
	e.Build()
	e.layout()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.markAllLayoutDirty()
		e.layout()
	}
}
