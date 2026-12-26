package ui

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

type tableResizeRow struct {
	ID    int
	Name  string
	Score int
}

func tableResizeNear(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || tableAbsDiff(got, want) > tol {
		t.Fatalf("%s = %v, want %v (tol %v)", label, got, want, tol)
	}
}

func tableResizeOpX(t *testing.T, sc Scene, text string) float64 {
	t.Helper()
	for _, op := range sc.Ops {
		if op.Kind == OpText && op.Text == text {
			return op.X
		}
	}
	t.Fatalf("OpText %q not found in scene", text)
	return 0
}

func tableResizeItemsOf(listNode *Node) []tableResizeRow {
	ls := listNode.listData().(*listState[tableResizeRow, int])
	return ls.items
}

func tableResizeIDs(listNode *Node) []int {
	items := tableResizeItemsOf(listNode)
	ids := make([]int, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	return ids
}

func tableResizeFirstRowRects(t *testing.T, listNode *Node) []Rect {
	t.Helper()
	if len(listNode.children) == 0 {
		t.Fatal("expected at least one mounted table row")
	}
	row := listNode.children[0]
	out := make([]Rect, len(row.children))
	for i, ch := range row.children {
		out[i] = ch.Bounds()
	}
	return out
}

func TestTableResizeDragBoundarySyncAndMinClamp(t *testing.T) {
	rows := []tableResizeRow{
		{ID: 1, Name: "row-a", Score: 10},
		{ID: 2, Name: "row-b", Score: 20},
		{ID: 3, Name: "row-c", Score: 30},
	}
	cols := []TableColumn[tableResizeRow]{
		{Title: "Alpha", Weight: 1, Value: func(r tableResizeRow) string { return r.Name }, Sortable: true, Resizable: true},
		{Title: "Beta", Weight: 1, Value: func(r tableResizeRow) string { return fmt.Sprint(r.Score) }, Sortable: true, Resizable: true},
		{Title: "Gamma", Weight: 1, Value: func(r tableResizeRow) string { return "gamma-cell" }, Sortable: false},
	}
	var tn *Node
	tt := NewTester(func() {
		tn = Table(cols, rows, func(r tableResizeRow) int { return r.ID }, nil).Key("tbl").Width(600).Height(160)
	}, 640, 260)
	defer tt.Engine().Close()
	tt.Scene()

	tn = tt.FindKey("tbl")
	if tn == nil {
		t.Fatal("Table key not found")
	}
	header := tn.children[0]
	listNode := innerListOf(tn)
	lb := listNode.Bounds()
	hcr := header.contentRect()
	hb := header.Bounds()
	if lb.W <= 0 || hcr.W <= 0 {
		t.Fatalf("invalid table geometry: list W=%v header content W=%v", lb.W, hcr.W)
	}
	cy := hb.Y + hb.H/2

	scBefore := tt.Scene()
	rectsBefore := tableResizeFirstRowRects(t, listNode)
	if len(rectsBefore) != 3 {
		t.Fatalf("row cells = %d, want 3", len(rectsBefore))
	}
	c0Before, c1Before, c2Before := rectsBefore[0], rectsBefore[1], rectsBefore[2]
	alphaBefore := tableResizeOpX(t, scBefore, "Alpha")
	betaBefore := tableResizeOpX(t, scBefore, "Beta")
	gammaBefore := tableResizeOpX(t, scBefore, "Gamma")
	scoreCellBefore := tableResizeOpX(t, scBefore, "10")
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 2, 3}) {
		t.Fatalf("initial row order = %v, want [1 2 3]", ids)
	}

	// Drag column 0's right boundary +80px: col0 grows, col1 compensates by
	// shrinking, col2 and every column origin except col1 stay put.
	const dx = 80.0
	boundary := hcr.X + hcr.W/3
	tt.Drag(boundary, cy, boundary+dx, cy)
	if cap := tt.Engine().PointerCapture(); cap != nil {
		t.Fatalf("pointer capture leaked after drag: %p", cap)
	}
	scAfter := tt.Scene()
	rectsAfter := tableResizeFirstRowRects(t, listNode)
	c0After, c1After, c2After := rectsAfter[0], rectsAfter[1], rectsAfter[2]
	cellShift := dx * lb.W / hcr.W
	tableResizeNear(t, "col0 width +80", c0After.W, c0Before.W+cellShift, 0.8)
	tableResizeNear(t, "col0 X", c0After.X, c0Before.X, 0.5)
	tableResizeNear(t, "col1 X +80", c1After.X, c1Before.X+cellShift, 0.8)
	tableResizeNear(t, "col1 width -80", c1After.W, c1Before.W-cellShift, 0.8)
	tableResizeNear(t, "col1 adjacency", c1After.X, c0After.X+c0After.W, 0.5)
	tableResizeNear(t, "col2 X unchanged", c2After.X, c2Before.X, 0.5)
	tableResizeNear(t, "col2 width unchanged", c2After.W, c2Before.W, 0.5)

	betaAfter := tableResizeOpX(t, scAfter, "Beta")
	alphaAfter := tableResizeOpX(t, scAfter, "Alpha")
	gammaAfter := tableResizeOpX(t, scAfter, "Gamma")
	tableResizeNear(t, "Beta title X +80", betaAfter, betaBefore+dx, 0.8)
	tableResizeNear(t, "Alpha title X unchanged", alphaAfter, alphaBefore, 0.5)
	tableResizeNear(t, "Gamma title X unchanged", gammaAfter, gammaBefore, 0.5)
	tableResizeNear(t, "score cell text X +80", tableResizeOpX(t, scAfter, "10"), scoreCellBefore+cellShift, 0.8)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 2, 3}) {
		t.Fatalf("boundary drag triggered sorting: row order %v", ids)
	}
	assertNoBuiltinDiag(t, tt, "table resize drag")

	// Drag far left: column 0 clamps to default MinWidth 48 while column 1
	// absorbs the pair's remaining span and column 2 stays unchanged.
	pairSpan := c0After.W + c1After.W
	boundary = hcr.X + hcr.W*(c0After.W/lb.W)
	tt.Drag(boundary, cy, boundary-1000, cy)
	tt.Scene()
	rects := tableResizeFirstRowRects(t, listNode)
	minPx := tableMinWidth * lb.W / hcr.W
	tableResizeNear(t, "col0 clamped min", rects[0].W, minPx, 0.8)
	tableResizeNear(t, "col1 absorbs pair", rects[1].W, pairSpan-minPx, 0.8)
	tableResizeNear(t, "col2 width unchanged after left clamp", rects[2].W, c2After.W, 0.5)
	for i, r := range rects {
		if r.W < 0 || math.IsNaN(r.W) || math.IsInf(r.W, 0) {
			t.Fatalf("cell %d width invalid after left clamp: %v", i, r.W)
		}
		if i > 0 && tableAbsDiff(r.X, rects[i-1].X+rects[i-1].W) > 0.5 {
			t.Fatalf("cell %d misaligned after left clamp: %v vs prev %v", i, r, rects[i-1])
		}
	}

	// Drag far right from the clamped boundary: column 1 clamps to 48 and
	// column 0 grows to the pair span minus that minimum.
	boundary = hcr.X + hcr.W*(rects[0].W/lb.W)
	tt.Drag(boundary, cy, boundary+1000, cy)
	tt.Scene()
	rects = tableResizeFirstRowRects(t, listNode)
	tableResizeNear(t, "col1 clamped min", rects[1].W, minPx, 0.8)
	tableResizeNear(t, "col0 grows to pair span", rects[0].W, pairSpan-minPx, 0.8)
	tableResizeNear(t, "col2 width unchanged after right clamp", rects[2].W, c2After.W, 0.5)
	for i, r := range rects {
		if r.W < 0 || math.IsNaN(r.W) || math.IsInf(r.W, 0) {
			t.Fatalf("cell %d width invalid after right clamp: %v", i, r.W)
		}
	}
	if cap := tt.Engine().PointerCapture(); cap != nil {
		t.Fatalf("pointer capture leaked after clamp drag: %p", cap)
	}
}

func TestTableResizeNonResizableBoundariesAndSorting(t *testing.T) {
	rows := []tableResizeRow{
		{ID: 1, Name: "charlie", Score: 30},
		{ID: 2, Name: "alpha", Score: 10},
		{ID: 3, Name: "bravo", Score: 20},
	}
	cols := []TableColumn[tableResizeRow]{
		{Title: "Alpha", Weight: 1, Value: func(r tableResizeRow) string { return r.Name }, Sortable: true, Resizable: true},
		{Title: "Beta", Weight: 1, Value: func(r tableResizeRow) string { return fmt.Sprint(r.Score) }, Sortable: true, Resizable: false},
		{Title: "Gamma", Weight: 1, Value: func(r tableResizeRow) string { return "g" }, Sortable: false, Resizable: false},
		{Title: "Delta", Weight: 1, Value: func(r tableResizeRow) string { return "d" }, Sortable: false, Resizable: true},
	}
	var tn *Node
	tt := NewTester(func() {
		tn = Table(cols, rows, func(r tableResizeRow) int { return r.ID }, nil).Key("tbl").Width(800).Height(140)
	}, 840, 240)
	defer tt.Engine().Close()
	tt.Scene()

	tn = tt.FindKey("tbl")
	header := tn.children[0]
	listNode := innerListOf(tn)
	lb := listNode.Bounds()
	hcr := header.contentRect()
	hb := header.Bounds()
	cy := hb.Y + hb.H/2
	scBefore := tt.Scene()
	rectsBefore := tableResizeFirstRowRects(t, listNode)
	if len(rectsBefore) != 4 {
		t.Fatalf("row cells = %d, want 4", len(rectsBefore))
	}

	// Header center clicks still sort Sortable columns.
	tt.Click(hcr.X+hcr.W/8, cy)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{2, 3, 1}) {
		t.Fatalf("Name asc click IDs = %v, want [2 3 1]", ids)
	}
	tt.Click(hcr.X+hcr.W/8, cy)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 3, 2}) {
		t.Fatalf("Name desc click IDs = %v, want [1 3 2]", ids)
	}
	tn.TableSort(1)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{2, 3, 1}) {
		t.Fatalf("TableSort(1) IDs = %v, want [2 3 1]", ids)
	}
	tn.TableSort(1, true)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 3, 2}) {
		t.Fatalf("TableSort(1, true) IDs = %v, want [1 3 2]", ids)
	}

	// Dragging a non-Resizable column's right boundary must not resize any
	// column (exact boundary lands in the non-sortable neighbor).
	tt.Drag(hcr.X+hcr.W/2, cy, hcr.X+hcr.W/2+70, cy)
	tt.Drag(hcr.X+hcr.W*3/4, cy, hcr.X+hcr.W*3/4-50, cy)
	// The last column is Resizable=true but has no right neighbor, so its
	// right edge still cannot resize.
	lastEdge := hcr.X + hcr.W - 1
	tt.Drag(lastEdge, cy, lastEdge+80, cy)
	scAfter := tt.Scene()
	rectsAfter := tableResizeFirstRowRects(t, listNode)
	for i := range rectsBefore {
		tableResizeNear(t, fmt.Sprintf("cell %d X after non-resizable drags", i), rectsAfter[i].X, rectsBefore[i].X, 0.5)
		tableResizeNear(t, fmt.Sprintf("cell %d W after non-resizable drags", i), rectsAfter[i].W, rectsBefore[i].W, 0.5)
	}
	for _, title := range []string{"Alpha", "Beta", "Gamma", "Delta"} {
		tableResizeNear(t, fmt.Sprintf("%s title X unchanged", title), tableResizeOpX(t, scAfter, title), tableResizeOpX(t, scBefore, title), 0.5)
	}
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 3, 2}) {
		t.Fatalf("non-resizable boundary drags changed sort order: %v", ids)
	}

	// Disabled Table ignores resize drags.
	tn.Disabled(true)
	tt.Scene()
	tt.Drag(hcr.X+hcr.W/4, cy, hcr.X+hcr.W/4+80, cy)
	tt.Scene()
	disabledRects := tableResizeFirstRowRects(t, listNode)
	for i := range rectsBefore {
		tableResizeNear(t, fmt.Sprintf("disabled cell %d W", i), disabledRects[i].W, rectsBefore[i].W, 0.5)
	}
	tn.Disabled(false)
	tt.Scene()

	// Resizable column 0 boundary drags resize and must not toggle its sort.
	tt.Drag(hcr.X+hcr.W/4, cy, hcr.X+hcr.W/4+80, cy)
	tt.Scene()
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 3, 2}) {
		t.Fatalf("resizable boundary drag changed sort order: %v", ids)
	}
	resized := tableResizeFirstRowRects(t, listNode)
	cellShift := 80.0 * lb.W / hcr.W
	tableResizeNear(t, "col0 resized W", resized[0].W, rectsBefore[0].W+cellShift, 0.8)
	tableResizeNear(t, "col1 resized W", resized[1].W, rectsBefore[1].W-cellShift, 0.8)
	// A non-boundary header click still sorts after resizing.
	tt.Click(hcr.X+resized[0].W/2, cy)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{2, 3, 1}) {
		t.Fatalf("Name asc click after resize IDs = %v, want [2 3 1]", ids)
	}
	tn.TableSort(1, true)
	if ids := tableResizeIDs(listNode); !slices.Equal(ids, []int{1, 3, 2}) {
		t.Fatalf("TableSort after resize IDs = %v, want [1 3 2]", ids)
	}
	postSort := tableResizeFirstRowRects(t, listNode)
	tableResizeNear(t, "col0 W persists after sort", postSort[0].W, resized[0].W, 0.5)
	tableResizeNear(t, "col1 W persists after sort", postSort[1].W, resized[1].W, 0.5)
	assertNoBuiltinDiag(t, tt, "table resize interactions")
}

func TestTableResizeCustomMinWidthAndNarrowSafety(t *testing.T) {
	rows := []tableResizeRow{{ID: 1, Name: "a", Score: 1}, {ID: 2, Name: "b", Score: 2}}
	key := func(r tableResizeRow) int { return r.ID }
	cols := []TableColumn[tableResizeRow]{
		{Title: "Left", Weight: 1, Value: func(r tableResizeRow) string { return r.Name }, Resizable: true, MinWidth: 90},
		{Title: "Right", Weight: 1, Value: func(r tableResizeRow) string { return fmt.Sprint(r.Score) }, MinWidth: 70},
	}
	var tn *Node
	tt := NewTester(func() {
		tn = Table(cols, rows, key, nil).Key("tbl").Width(400).Height(100)
	}, 440, 160)
	defer tt.Engine().Close()
	tt.Scene()
	tn = tt.FindKey("tbl")
	header := tn.children[0]
	listNode := innerListOf(tn)
	lb := listNode.Bounds()
	hcr := header.contentRect()
	hb := header.Bounds()
	cy := hb.Y + hb.H/2
	rects := tableResizeFirstRowRects(t, listNode)
	pairSpan := rects[0].W + rects[1].W
	boundary := hcr.X + hcr.W*(rects[0].W/lb.W)

	// Far left: column 0 hits its custom 90pt minimum.
	tt.Drag(boundary, cy, boundary-1000, cy)
	tt.Scene()
	rects = tableResizeFirstRowRects(t, listNode)
	minLeft := 90.0 * lb.W / hcr.W
	tableResizeNear(t, "custom left MinWidth", rects[0].W, minLeft, 0.8)
	tableResizeNear(t, "right absorbs", rects[1].W, pairSpan-minLeft, 0.8)

	// Far right: column 1 hits its custom 70pt minimum.
	boundary = hcr.X + hcr.W*(rects[0].W/lb.W)
	tt.Drag(boundary, cy, boundary+1000, cy)
	tt.Scene()
	rects = tableResizeFirstRowRects(t, listNode)
	minRight := 70.0 * lb.W / hcr.W
	tableResizeNear(t, "custom right MinWidth", rects[1].W, minRight, 0.8)
	tableResizeNear(t, "left grows", rects[0].W, pairSpan-minRight, 0.8)

	// Too-narrow header: the pair span is below both minima, so the drag is
	// ignored safely without negative or NaN widths.
	var narrow *Node
	ttNarrow := NewTester(func() {
		narrow = Table(cols, rows, key, nil).Key("narrow").Width(70).Height(80)
	}, 100, 120)
	defer ttNarrow.Engine().Close()
	ttNarrow.Scene()
	narrow = ttNarrow.FindKey("narrow")
	hNarrow := narrow.children[0]
	lNarrow := innerListOf(narrow)
	hcrNarrow := hNarrow.contentRect()
	cyNarrow := hNarrow.Bounds().Y + hNarrow.Bounds().H/2
	b0 := hcrNarrow.X + hcrNarrow.W/2
	beforeNarrow := tableResizeFirstRowRects(t, lNarrow)
	ttNarrow.Drag(b0, cyNarrow, b0+40, cyNarrow)
	ttNarrow.Scene()
	afterNarrow := tableResizeFirstRowRects(t, lNarrow)
	for i, r := range afterNarrow {
		if r.W < 0 || math.IsNaN(r.W) || math.IsInf(r.W, 0) {
			t.Fatalf("narrow table cell %d width invalid: %v", i, r.W)
		}
		tableResizeNear(t, fmt.Sprintf("narrow cell %d W unchanged", i), r.W, beforeNarrow[i].W, 0.5)
	}
	if cap := ttNarrow.Engine().PointerCapture(); cap != nil {
		t.Fatalf("narrow table pointer capture leaked: %p", cap)
	}

	// Zero-width table must not panic or produce invalid widths when dragged.
	var zero *Node
	ttZero := NewTester(func() {
		zero = Table(cols, rows, key, nil).Key("zero").Width(0).Height(80)
	}, 100, 120)
	defer ttZero.Engine().Close()
	ttZero.Scene()
	if z := ttZero.FindKey("zero"); z != nil {
		zero = z
	}
	ttZero.Drag(5, 5, 60, 5)
	ttZero.Scene()
	if zero != nil {
		for _, b := range []Rect{zero.Bounds()} {
			if b.W < 0 || b.H < 0 || math.IsNaN(b.W) || math.IsNaN(b.H) {
				t.Fatalf("zero-width table bounds invalid: %+v", b)
			}
		}
	}
}

func TestTableResizePersistsAcrossSortSelectionInputAndScroll(t *testing.T) {
	rows := make([]tableResizeRow, 0, 30)
	for i := 1; i <= 30; i++ {
		rows = append(rows, tableResizeRow{
			ID:    i,
			Name:  fmt.Sprintf("row-%02d", i),
			Score: i * 10,
		})
	}
	items := NewSignalFunc[[]tableResizeRow](rows, nil)
	sel := NewSignal(1)
	cols := []TableColumn[tableResizeRow]{
		{Title: "Name", Weight: 1, Value: func(r tableResizeRow) string { return r.Name }, Sortable: true, Resizable: true},
		{Title: "Score", Weight: 1, Value: func(r tableResizeRow) string { return fmt.Sprint(r.Score) }, Less: func(a, b tableResizeRow) bool { return a.Score < b.Score }, Sortable: true, Resizable: true},
		{Title: "Fixed", Weight: 1, Value: func(r tableResizeRow) string { return "fixed" }, Sortable: false},
	}
	var tn *Node
	tt := NewTester(func() {
		tn = Table(cols, items, func(r tableResizeRow) int { return r.ID }, sel).Key("tbl").Width(600).Height(160)
	}, 640, 260)
	defer tt.Engine().Close()
	tt.Scene()
	tn = tt.FindKey("tbl")
	header := tn.children[0]
	listNode := innerListOf(tn)
	lb := listNode.Bounds()
	hcr := header.contentRect()
	hb := header.Bounds()
	cy := hb.Y + hb.H/2
	initial := tableResizeFirstRowRects(t, listNode)
	boundary := hcr.X + hcr.W/3
	const dx = 80.0
	tt.Drag(boundary, cy, boundary+dx, cy)
	tt.Scene()

	width0 := initial[0].W + dx*lb.W/hcr.W
	width1 := initial[1].W - dx*lb.W/hcr.W
	width2 := initial[2].W
	checkRowWidths := func(stage string) {
		t.Helper()
		tt.Scene()
		if len(listNode.children) == 0 {
			t.Fatalf("%s: no mounted rows after resize", stage)
		}
		for ri, row := range listNode.children {
			if len(row.children) != 3 {
				t.Fatalf("%s: row %d children = %d, want 3", stage, ri, len(row.children))
			}
			r0 := row.children[0].Bounds()
			r1 := row.children[1].Bounds()
			r2 := row.children[2].Bounds()
			tableResizeNear(t, fmt.Sprintf("%s row%d col0 W", stage, ri), r0.W, width0, 0.8)
			tableResizeNear(t, fmt.Sprintf("%s row%d col1 W", stage, ri), r1.W, width1, 0.8)
			tableResizeNear(t, fmt.Sprintf("%s row%d col2 W", stage, ri), r2.W, width2, 0.8)
			tableResizeNear(t, fmt.Sprintf("%s row%d col1 X", stage, ri), r1.X, r0.X+r0.W, 0.5)
			tableResizeNear(t, fmt.Sprintf("%s row%d col2 X", stage, ri), r2.X, r1.X+r1.W, 0.5)
		}
	}
	checkRowWidths("after drag")
	scoreHeaderX := func() float64 {
		sc := tt.Scene()
		return tableResizeOpX(t, sc, "Score")
	}
	headerScoreX := scoreHeaderX()
	assertNoBuiltinDiag(t, tt, "after drag")

	// Sorting keeps the adjusted widths and aligns visible virtual rows.
	tn.TableSort(1, true)
	if got := tableResizeItemsOf(listNode)[0].ID; got != 30 {
		t.Fatalf("Score desc first ID = %d, want 30", got)
	}
	checkRowWidths("after sort")
	tableResizeNear(t, "Score title X after sort", scoreHeaderX(), headerScoreX, 0.5)
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 29 {
		t.Fatalf("SelectedIndices after sort = %v, want [29]", si)
	}
	if listNode.scrollY <= 0 {
		t.Fatalf("expected scroll reveal after sort moved selection, scrollY=%v", listNode.scrollY)
	}
	assertNoBuiltinDiag(t, tt, "after sort")

	// External selection scrolls and keeps widths.
	sel.Set(5)
	tt.Scene()
	if sel.Peek() != 5 {
		t.Fatalf("selection overwritten: %v", sel.Peek())
	}
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 25 {
		t.Fatalf("SelectedIndices after sel.Set(5) = %v, want [25]", si)
	}
	checkRowWidths("after selection")
	tableResizeNear(t, "Score title X after selection", scoreHeaderX(), headerScoreX, 0.5)
	assertNoBuiltinDiag(t, tt, "after selection")

	// Input replacement mounts fresh rows that must pick up the resized weights.
	newRows := make([]tableResizeRow, 0, 8)
	for i := 1; i <= 8; i++ {
		newRows = append(newRows, tableResizeRow{
			ID:    100 + i,
			Name:  fmt.Sprintf("fresh-%02d", i),
			Score: i,
		})
	}
	items.Set(newRows)
	tt.Scene()
	checkRowWidths("after input change")
	if sel.Peek() != 5 {
		t.Fatalf("external selection changed when key disappeared: %v", sel.Peek())
	}
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("expected cleared highlight after key removal, got %v", si)
	}
	tableResizeNear(t, "Score title X after input change", scoreHeaderX(), headerScoreX, 0.5)
	assertNoBuiltinDiag(t, tt, "after input change")
	if tt.ViewRuns() != 1 {
		t.Fatalf("resize interactions re-ran the view: ViewRuns=%d", tt.ViewRuns())
	}
}
