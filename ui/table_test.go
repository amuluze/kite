package ui

import (
	"fmt"
	"strings"
	"testing"
)

type tableRowItem struct {
	ID    int
	Name  string
	Score int
}

func tableTestCols() []TableColumn[tableRowItem] {
	return []TableColumn[tableRowItem]{
		{Title: "Name", Weight: 1, Value: func(r tableRowItem) string { return r.Name }, Sortable: true},
		{Title: "Score", Weight: 3, Value: func(r tableRowItem) string { return fmt.Sprint(r.Score) }, Less: func(a, b tableRowItem) bool { return a.Score < b.Score }, Sortable: true},
		{Title: "Fixed", Weight: 2, Value: func(r tableRowItem) string { return "f" }, Sortable: false},
	}
}

func innerListOf(n *Node) *Node {
	return n.ensureInter().innerList
}

func sortedItemsOf(listNode *Node) []tableRowItem {
	ls := listNode.listData().(*listState[tableRowItem, int])
	return ls.items
}

func TestTableColumnWidthsAndCellAlignment(t *testing.T) {
	rows := []tableRowItem{{1, "alpha", 10}, {2, "beta", 20}}
	tt := NewTester(func() {
		Table(tableTestCols(), rows, func(r tableRowItem) int { return r.ID }, nil).Width(600)
	}, 640, 300)
	defer tt.Engine().Close()
	tt.Scene()
	tn := tt.Engine().root.children[0]
	header := tn.children[0]
	listNode := innerListOf(tn)
	hb := header.Bounds()
	lb := listNode.Bounds()
	if hb.H != tt.Engine().theme.Metrics.ControlHeight {
		t.Fatalf("header height = %v, want ControlHeight %v", hb.H, tt.Engine().theme.Metrics.ControlHeight)
	}
	if len(listNode.children) == 0 {
		t.Fatal("no mounted rows")
	}
	row0 := listNode.children[0]
	if len(row0.children) != 3 {
		t.Fatalf("row children = %d, want 3", len(row0.children))
	}
	c0 := row0.children[0].Bounds()
	c1 := row0.children[1].Bounds()
	// Weights 1:3:2 -> fractions 1/6, 3/6, 2/6 of content width.
	want0 := lb.W / 6
	want1 := lb.W * 0.5
	if tableAbsDiff(c0.W, want0) > 0.5 || tableAbsDiff(c1.W, want1) > 0.5 {
		t.Fatalf("cell widths = %v, %v want %v, %v", c0.W, c1.W, want0, want1)
	}
	if tableAbsDiff(c1.X-(c0.X+c0.W), 0) > 0.5 {
		t.Fatalf("cell1 X = %v, expected adjacent after cell0 at %v", c1.X, c0.X+c0.W)
	}
	// Header weight-proportional columns share the exact same origin and width.
	col0Start := hb.X
	col1Start := hb.X + hb.W/6
	if tableAbsDiff(c0.X, col0Start) > 0.5 || tableAbsDiff(c1.X, col1Start) > 0.5 {
		t.Fatalf("header column starts (%v, %v) != cell starts (%v, %v)", col0Start, col1Start, c0.X, c1.X)
	}
}

func tableAbsDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestTableSelectionBridgingSortAndDisappear(t *testing.T) {
	rows := []tableRowItem{{1, "b", 20}, {2, "a", 30}, {3, "c", 10}}
	itemsSig := NewSignalFunc[[]tableRowItem](rows, nil)
	sel := NewSignal(0)
	tt := NewTester(func() {
		Table(tableTestCols(), itemsSig, func(r tableRowItem) int { return r.ID }, sel).Height(120)
	}, 400, 300)
	defer tt.Engine().Close()
	tt.Scene()
	tn := tt.Engine().root.children[0]
	listNode := innerListOf(tn)
	lb := listNode.Bounds()
	rowH := listNode.listData().rowHeightValue()

	// Click row index 1 (key 2, "a") -> selected becomes 2.
	tt.Click(lb.X+30, lb.Y+rowH*1.5)
	if sel.Peek() != 2 {
		t.Fatalf("after row click sel = %d, want 2", sel.Peek())
	}

	// Header click on Name (col 0, weight 1 of total 6): first asc -> a,b,c (IDs 2,1,3).
	hb := tn.children[0].Bounds()
	tt.Click(hb.X+hb.W/12, hb.Y+hb.H/2)
	got := sortedItemsOf(listNode)
	if got[0].Name != "a" || got[1].Name != "b" || got[2].Name != "c" {
		t.Fatalf("asc sort order = %+v", got)
	}
	// Selected key 2 must stay selected at its new position 0.
	if sel.Peek() != 2 {
		t.Fatalf("sort changed selected key to %d", sel.Peek())
	}
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 0 {
		t.Fatalf("SelectedIndices after asc sort = %v, want [0]", si)
	}

	// Second header click -> descending b? desc: c,b,a -> IDs 3,1,2 at index 2.
	tt.Click(hb.X+hb.W/12, hb.Y+hb.H/2)
	got = sortedItemsOf(listNode)
	if got[0].Name != "c" || got[2].Name != "a" {
		t.Fatalf("desc sort order = %+v", got)
	}
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 2 {
		t.Fatalf("SelectedIndices after desc sort = %v, want [2]", si)
	}

	// External selected.Set to existing key selects its new index.
	sel.Set(3)
	tt.Scene()
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 0 {
		t.Fatalf("external sel.Set(3) SelectedIndices = %v, want [0]", si)
	}

	// Remove selected key from items: selected signal must keep value, highlight cleared.
	itemsSig.Set([]tableRowItem{{2, "a", 30}, {4, "d", 40}})
	tt.Scene()
	if sel.Peek() != 3 {
		t.Fatalf("selected overwritten on removal: %d", sel.Peek())
	}
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("expected empty highlight after key removed, got %v", si)
	}
}

func TestTableHeaderSortRulesAndTableSort(t *testing.T) {
	// Lexicographical Value sort without Less vs numeric Less.
	cols := []TableColumn[tableRowItem]{
		{Title: "NumStr", Weight: 1, Value: func(r tableRowItem) string { return fmt.Sprint(r.Score) }, Sortable: true},
		{Title: "NumLess", Weight: 1, Value: func(r tableRowItem) string { return fmt.Sprint(r.Score) }, Less: func(a, b tableRowItem) bool { return a.Score < b.Score }, Sortable: true},
		{Title: "NoSort", Weight: 1, Value: func(r tableRowItem) string { return r.Name }, Sortable: false},
		{Title: "NilVal", Weight: 1, Value: nil, Sortable: false},
	}
	rows := []tableRowItem{{1, "b", 2}, {2, "a", 10}, {3, "c", 1}}
	orig := append([]tableRowItem(nil), rows...)
	sel := NewSignal(0)
	tt := NewTester(func() {
		Table(cols, rows, func(r tableRowItem) int { return r.ID }, sel).Height(200)
	}, 500, 300)
	defer tt.Engine().Close()
	tt.Scene()
	tn := tt.Engine().root.children[0]
	listNode := innerListOf(tn)
	hb := tn.children[0].Bounds()

	// Col 0 default string Value sort: "1"(score1), "10"(score10), "2"(score2) -> scores 1,10,2.
	tt.Click(hb.X+hb.W/8, hb.Y+10)
	got := sortedItemsOf(listNode)
	if got[0].Score != 1 || got[1].Score != 10 || got[2].Score != 2 {
		t.Fatalf("Value string sort = %v,%v,%v", got[0].Score, got[1].Score, got[2].Score)
	}
	// Col 1 numeric Less sort -> 1,2,10.
	tt.Click(hb.X+hb.W*3/8, hb.Y+10)
	got = sortedItemsOf(listNode)
	if got[0].Score != 1 || got[1].Score != 2 || got[2].Score != 10 {
		t.Fatalf("Less numeric sort = %v,%v,%v", got[0].Score, got[1].Score, got[2].Score)
	}
	// Non-sortable col 2 header click does not change order.
	tt.Click(hb.X+hb.W*5/8, hb.Y+10)
	got = sortedItemsOf(listNode)
	if got[0].Score != 1 || got[1].Score != 2 || got[2].Score != 10 {
		t.Fatalf("non-sortable header click changed order: %+v", got)
	}
	// Nil Value column is safe and sorts as empty strings (stable original order).
	tn.TableSort(3, true)
	got = sortedItemsOf(listNode)
	if len(got) != 3 {
		t.Fatalf("expected 3 rows with nil Value column")
	}
	// TableSort ignores Sortable=false: programmatic sort col 2 by Name asc.
	tn.TableSort(2)
	got = sortedItemsOf(listNode)
	if got[0].Name != "a" || got[1].Name != "b" || got[2].Name != "c" {
		t.Fatalf("programmatic TableSort on non-Sortable column failed: %+v", got)
	}
	// TableSort desc and default descending=false.
	tn.TableSort(2, true)
	got = sortedItemsOf(listNode)
	if got[0].Name != "c" {
		t.Fatalf("TableSort desc failed: %+v", got)
	}
	tn.TableSort(2)
	if sortedItemsOf(listNode)[0].Name != "a" {
		t.Fatal("TableSort default descending should be false")
	}
	// Out-of-range / negative TableSort and non-Table TableSort ignored safely.
	before := sortedItemsOf(listNode)
	tn.TableSort(99)
	tn.TableSort(-1)
	Column().TableSort(0, true)
	var nilN *Node
	nilN.TableSort(0)
	if sortedItemsOf(listNode)[0].ID != before[0].ID {
		t.Fatal("out-of-range TableSort mutated order")
	}
	// Caller slice not mutated.
	for i := range rows {
		if rows[i] != orig[i] {
			t.Fatalf("caller slice mutated at %d: %+v != %+v", i, rows[i], orig[i])
		}
	}
}

func TestTableScrollRevealRowHeightDisabledAndClip(t *testing.T) {
	var many []tableRowItem
	for i := range 40 {
		many = append(many, tableRowItem{ID: i + 1, Name: fmt.Sprintf("item-%02d", i+1), Score: i})
	}
	sel := NewSignal(0)
	tt := NewTester(func() {
		Table([]TableColumn[tableRowItem]{
			{Title: "Long", Weight: 1, Value: func(r tableRowItem) string {
				return r.Name + "-very-long-suffix-that-should-be-truncated-with-ellipsis"
			}, Sortable: true},
		}, many, func(r tableRowItem) int { return r.ID }, sel).Width(120).RowHeight(48)
	}, 200, 180)
	defer tt.Engine().Close()
	tt.Scene()
	tn := tt.Engine().root.children[0]
	listNode := innerListOf(tn)
	if got := listNode.listData().rowHeightValue(); got != 48 {
		t.Fatalf("forwarded RowHeight = %v, want 48", got)
	}
	if lb := listNode.Bounds(); lb.H <= 0 {
		t.Fatalf("list bounds height = %v", lb.H)
	}
	// External selection far down the list scrolls it into view.
	sel.Set(35)
	tt.Scene()
	if listNode.scrollY <= 0 {
		t.Fatalf("expected scrollY > 0 after selecting far row, got %v", listNode.scrollY)
	}
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 34 {
		t.Fatalf("SelectedIndices after reveal = %v, want [34]", si)
	}
	// Long text truncated (ellipsis or clipped), not emitted full.
	sc := tt.Scene()
	ellipsisOrClip := false
	for _, op := range sc.Ops {
		if op.Kind == OpClip {
			ellipsisOrClip = true
		}
		if op.Kind == OpText && strings.HasSuffix(op.Text, "…") {
			ellipsisOrClip = true
		}
		if strings.Contains(op.Text, "very-long-suffix-that-should-be-truncated-with-ellipsis") {
			t.Fatalf("unclipped full long text painted: %q", op.Text)
		}
	}
	if !ellipsisOrClip {
		t.Fatal("expected OpClip or ellipsis text for long cell")
	}

	// Disabled Table ignores row and header clicks.
	tn.Disabled(true)
	tt.Scene()
	sel.Set(1)
	tt.Scene()
	lb := listNode.Bounds()
	tt.Click(lb.X+20, lb.Y+24)
	if sel.Peek() != 1 {
		t.Fatalf("disabled Table row click changed selection to %d", sel.Peek())
	}
	hb := tn.children[0].Bounds()
	prevFirst := sortedItemsOf(listNode)[0].ID
	tt.Click(hb.X+10, hb.Y+10)
	if sortedItemsOf(listNode)[0].ID != prevFirst {
		t.Fatal("disabled Table header click sorted rows")
	}
}

func TestTableShowLifecycleNoLeak(t *testing.T) {
	show := NewSignal(true)
	rows := []tableRowItem{{1, "a", 1}, {2, "b", 2}, {3, "c", 3}}
	sel := NewSignal(1)
	e := NewEngine(func() {
		Show(show, func() {
			Table(tableTestCols(), rows, func(r tableRowItem) int { return r.ID }, sel).Height(150)
		})
	}, 400, 300)
	defer e.Close()
	e.Build()
	e.Scene(400, 300, 1)
	for i := range 5 {
		show.Set(i%2 == 0)
		e.Scene(400, 300, 1)
	}
	show.Set(true)
	e.Scene(400, 300, 1)
	base := e.Diagnostics()
	for range 30 {
		show.Set(false)
		e.Scene(400, 300, 1)
		show.Set(true)
		e.Scene(400, 300, 1)
	}
	after := e.Diagnostics()
	if after != base {
		t.Fatalf("Table Show leak: base %+v != after %+v", base, after)
	}
}
