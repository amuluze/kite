package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

type varyingRow struct {
	ID     int
	Height float64
	Label  string
}

func varyingRows(n int) []varyingRow {
	out := make([]varyingRow, n)
	for i := range n {
		out[i] = varyingRow{ID: i, Height: 20 + float64(i%5)*10, Label: fmt.Sprintf("row-%d", i)}
	}
	return out
}

func TestMeasuredListWindowHeightsAndScrollRange(t *testing.T) {
	items := make([]varyingRow, 40)
	for i := range items {
		items[i] = varyingRow{ID: i, Height: 30, Label: fmt.Sprintf("row-%d", i)}
	}
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			MeasuredList(items, func(r varyingRow) int { return r.ID }, func(row ListRow[varyingRow]) {
				it := row.Item()
				Column().Height(it.Height).Width(200).Children(func() {
					Text(func() string { return it.Label })
				})
			}).Overscan(2).RowGap(4).Width(240).Height(200).Key("list")
		})
	}, 320, 240)
	defer tt.Engine().Close()

	lst := tt.FindKey("list")
	if lst == nil {
		t.Fatal("list missing")
	}
	// Viewport 200 with 30pt rows and 4pt gaps: six rows intersect the viewport
	// plus two overscan rows on each side = 8 mounted, never all 40.
	if got := len(lst.children); got != 8 {
		t.Fatalf("mounted rows = %d, want 8", got)
	}
	if !tt.HasText("row-0") {
		t.Fatalf("first row not painted: %v", tt.Texts())
	}
	wantH := 40*30.0 + 39*4.0
	if math.Abs(lst.scrollMax-(wantH-200)) > 0.5 {
		t.Fatalf("scrollMax = %v, want %v", lst.scrollMax, wantH-200)
	}

	// Jump near the end: only rows around the end mount and the right label paints.
	lst.ScrollTo(lst.scrollMax)
	tt.Scene()
	if len(lst.children) != 8 {
		t.Fatalf("mounted rows after jump = %d, want 8", len(lst.children))
	}
	if !tt.HasText("row-39") {
		t.Fatalf("last row not painted after jumping to end: %v", tt.Texts())
	}
	if got := lst.ScrollOffset(); math.Abs(got-lst.scrollMax) > 0.5 {
		t.Fatalf("offset at end = %v, scrollMax %v", got, lst.scrollMax)
	}
}

func TestMeasuredListFollowsBottomAndKeepsAnchorOnAppend(t *testing.T) {
	items := varyingRows(30)
	hist := NewSignalFunc(items, nil)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			MeasuredList(hist, func(r varyingRow) int { return r.ID }, func(row ListRow[varyingRow]) {
				it := row.Item()
				Column().Height(func() float64 { return it.Height }).Width(200).Children(func() {
					Text(func() string { return it.Label })
				})
			}).EstimateRowHeight(40).Width(240).Height(180).Key("list").ScrollToBottom()
		})
	}, 320, 240)
	defer tt.Engine().Close()

	lst := tt.FindKey("list")
	first := lst.ScrollOffset()
	if first <= 0 {
		t.Fatalf("follow did not stick to bottom: offset=%v", first)
	}
	// Append rows: follow advances to the new bottom.
	items = append(append([]varyingRow(nil), items...), varyingRow{ID: 30, Height: 44, Label: "row-30"}, varyingRow{ID: 31, Height: 22, Label: "row-31"})
	hist.Set(items)
	tt.Scene()
	if got := lst.ScrollOffset(); got <= first {
		t.Fatalf("follow did not advance: %v -> %v", first, got)
	}

	// Wheel up disables follow; appending must not move the viewport.
	tt.ScrollKey("list", -120)
	up := lst.ScrollOffset()
	if up >= lst.scrollMax {
		t.Fatalf("wheel up did not scroll: %v", up)
	}
	topText := tt.Texts()[0]
	items = append(append([]varyingRow(nil), items...), varyingRow{ID: 32, Height: 30, Label: "row-32"})
	hist.Set(items)
	tt.Scene()
	if got := lst.ScrollOffset(); math.Abs(got-up) > 0.5 {
		t.Fatalf("append moved scrolled-up viewport: %v -> %v", up, got)
	}
	if got := tt.Texts()[0]; got != topText {
		t.Fatalf("append changed top visible row: %q -> %q", topText, got)
	}

	// Prepending changes offsets above the anchor; the same anchor row must stay
	// at the top of the viewport instead of the content jumping down.
	items = append([]varyingRow{{ID: 100, Height: 70, Label: "row-new"}}, items...)
	hist.Set(items)
	tt.Scene()
	if got := tt.Texts()[0]; got != topText {
		t.Fatalf("prepend moved anchor row off the top: %q -> %q", topText, got)
	}

	// Returning to the end re-arms follow.
	lst.ScrollToBottom()
	tt.Scene()
	atEnd := lst.ScrollOffset()
	items = append(append([]varyingRow(nil), items...), varyingRow{ID: 33, Height: 26, Label: "row-33"})
	hist.Set(items)
	tt.Scene()
	if got := lst.ScrollOffset(); got <= atEnd {
		t.Fatalf("ScrollToBottom did not re-arm follow: %v -> %v", atEnd, got)
	}
}

func TestMeasuredListResizePreservesAnchorFraction(t *testing.T) {
	items := make([]varyingRow, 20)
	for i := range items {
		items[i] = varyingRow{ID: i, Height: float64(40 + i%3*8), Label: fmt.Sprintf("row-%d", i)}
	}
	width := NewSignal(240.0)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			MeasuredList(items, func(r varyingRow) int { return r.ID }, func(row ListRow[varyingRow]) {
				it := row.Item()
				// Height follows the width so a resize reflows every row.
				Column().Width(func() float64 { return width.Get() - 40 }).Children(func() {
					Wrap(func() string { return it.Label + strings.Repeat("并排文本", 8) }).FillWidth()
				})
			}).Width(func() float64 { return width.Get() }).Height(160).Key("list")
		})
	}, 360, 240)
	defer tt.Engine().Close()

	lst := tt.FindKey("list")
	lst.ScrollTo(220)
	tt.Scene()
	before := firstVisibleRowText(tt)
	width.Set(320)
	tt.Scene()
	after := firstVisibleRowText(tt)
	if before == "" || after == "" {
		t.Fatalf("missing visible row text before=%q after=%q", before, after)
	}
	if before != after {
		t.Fatalf("resize moved reading anchor: %q -> %q", before, after)
	}
}

func firstVisibleRowText(tt *Tester) string {
	top := math.MaxFloat64
	best := ""
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpText && strings.HasPrefix(op.Text, "row-") && op.Y < top {
			top = op.Y
			if i := strings.Index(op.Text, "并"); i >= 0 {
				best = op.Text[:i]
			} else {
				best = op.Text
			}
		}
	}
	return best
}

func TestMeasuredListOverscanEstimateAndGap(t *testing.T) {
	items := varyingRows(12)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			MeasuredList(items, func(r varyingRow) int { return r.ID }, func(row ListRow[varyingRow]) {
				it := row.Item()
				Column().Height(it.Height).Children(func() { Text(it.Label) })
			}).EstimateRowHeight(80).RowGap(10).Overscan(0).Width(200).Height(100).Key("list")
		})
	}, 260, 160)
	defer tt.Engine().Close()
	lst := tt.FindKey("list")
	if len(lst.children) < 1 || len(lst.children) > 4 {
		t.Fatalf("mounted rows = %d, want only visible rows with overscan 0", len(lst.children))
	}
	// Row 0 (20pt) + gap + row 1 (30pt) + gap + row 2 (40pt) cross the 100pt
	// viewport; row 3 starts at 120pt and is not mounted with overscan 0.
	if len(lst.children) != 3 {
		t.Fatalf("mounted rows = %d, want 3 rows inside 100pt viewport", len(lst.children))
	}
	// ScrollToBottom with estimate 80 initially: once visible rows measure, the
	// exact end is reached and the last row paints.
	lst.ScrollToBottom()
	tt.Scene()
	if !tt.HasText("row-11") {
		t.Fatalf("last row missing at bottom: %v", tt.Texts())
	}
	if got := lst.ScrollOffset(); math.Abs(got-lst.scrollMax) > 0.5 {
		t.Fatalf("bottom offset = %v, scrollMax %v", got, lst.scrollMax)
	}
}
