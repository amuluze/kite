package ui

import (
	"fmt"
	"testing"
)

type benchRowItem struct {
	ID    int
	Title string
	Sub   string
}

func benchItems20k() []benchRowItem {
	items := make([]benchRowItem, 20000)
	for i := range items {
		items[i] = benchRowItem{ID: i, Title: fmt.Sprintf("Row %d title", i), Sub: "subtitle"}
	}
	return items
}

func BenchmarkList20kFirstScreen(b *testing.B) {
	items := benchItems20k()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		eng := NewEngine(func() {
			Column().Fill().Children(func() {
				List(items, func(it benchRowItem) int { return it.ID }, func(lr ListRow[benchRowItem]) {
					Row().Width(300).Height(28).Children(func() {
						Text(func() string { return lr.Item().Title })
						Text(func() string { return fmt.Sprintf("#%d", lr.Index()) })
					})
				}).RowHeight(28).Overscan(3).Width(300).Height(600)
			})
		}, 360, 640)
		eng.Scene(360, 640, 1)
		eng.Close()
	}
}

func BenchmarkList20kScroll10k(b *testing.B) {
	items := benchItems20k()
	eng := NewEngine(func() {
		Column().Fill().Children(func() {
			List(items, func(it benchRowItem) int { return it.ID }, func(lr ListRow[benchRowItem]) {
				Row().Width(300).Height(28).Children(func() {
					Text(func() string { return lr.Item().Title })
				})
			}).RowHeight(28).Overscan(3).Width(300).Height(600).Key("l")
		})
	}, 360, 640)
	defer eng.Close()
	eng.Scene(360, 640, 1)
	lst := findKeyNode(eng.root, "l")

	// Pre-position near row 9990 and scroll into 10000 so steady incremental layout/scene is measured.
	lst.ScrollTo(9990 * 28.0)
	eng.Scene(360, 640, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		lst.ScrollTo(10000 * 28.0)
		eng.Scene(360, 640, 1)
		lst.ScrollTo(9990 * 28.0)
		eng.Scene(360, 640, 1)
	}
}

func BenchmarkList20kScrollJump10k(b *testing.B) {
	items := benchItems20k()
	eng := NewEngine(func() {
		Column().Fill().Children(func() {
			List(items, func(it benchRowItem) int { return it.ID }, func(lr ListRow[benchRowItem]) {
				Text(func() string { return lr.Item().Title })
			}).RowHeight(28).Overscan(3).Width(300).Height(600).Key("l")
		})
	}, 360, 640)
	defer eng.Close()
	eng.Scene(360, 640, 1)
	lst := findKeyNode(eng.root, "l")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		lst.ScrollToIndex(10000)
		eng.Scene(360, 640, 1)
		lst.ScrollToIndex(0)
		eng.Scene(360, 640, 1)
	}
}

func BenchmarkList20kSingleRowTextChange(b *testing.B) {
	src := benchItems20k()
	sig := ListValueFunc(src)
	eng := NewEngine(func() {
		Column().Fill().Children(func() {
			List(sig, func(it benchRowItem) int { return it.ID }, func(lr ListRow[benchRowItem]) {
				Text(func() string { return lr.Item().Title })
			}).RowHeight(28).Overscan(3).Width(300).Height(600)
		})
	}, 360, 640)
	defer eng.Close()
	eng.Scene(360, 640, 1)
	cur := sig.Peek()
	origTitle := cur[5].Title
	defer func() { cur[5].Title = origTitle }()
	changedTitle := fmt.Sprintf("Row 5 changed %d", 1)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		// In-place single element update + Notify avoids copying 20,000 items
		// inside the measured loop so we time Kite's binding/layout/scene only.
		cur[5].Title = changedTitle
		sig.Notify()
		eng.Scene(360, 640, 1)
		cur[5].Title = origTitle
		sig.Notify()
		eng.Scene(360, 640, 1)
	}
}
