package ui

import (
	"slices"
	"testing"
)

func tableMultiClickRow(tt *Tester, listNode *Node, idx int, mods Modifiers) {
	tt.Scene()
	r := listNode.children[idx].Bounds()
	tt.ClickWithMods(r.X+r.W/2, r.Y+r.H/2, mods)
}

func TestTableMultiClickToggleShiftAndSortOrder(t *testing.T) {
	items := []tableRowItem{{1, "alpha", 30}, {2, "beta", 10}, {3, "gamma", 20}, {4, "delta", 40}}
	sel := NewSignalFunc[[]int](nil, slices.Equal)
	var tn *Node
	tt := NewTester(func() {
		tn = TableMulti(tableTestCols(), items, func(r tableRowItem) int { return r.ID }, sel).Width(600)
	}, 640, 360)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tn)
	if listNode == nil {
		t.Fatal("TableMulti innerList missing")
	}

	// Plain click replaces selection and moves anchor.
	tableMultiClickRow(tt, listNode, 0, 0)
	if got := sel.Peek(); !slices.Equal(got, []int{1}) {
		t.Fatalf("plain click selected = %v, want [1]", got)
	}
	// Cmd click toggles another row on; Ctrl click toggles off.
	tableMultiClickRow(tt, listNode, 2, ModCmd)
	if got := sel.Peek(); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("cmd toggle on selected = %v, want [1 3]", got)
	}
	tableMultiClickRow(tt, listNode, 0, ModCtrl)
	if got := sel.Peek(); !slices.Equal(got, []int{3}) {
		t.Fatalf("ctrl toggle off selected = %v, want [3]", got)
	}
	// Shift click from anchor (row 2 from toggle, or explicit plain click anchor 0) selects contiguous range.
	tableMultiClickRow(tt, listNode, 0, 0) // anchor = 0
	tableMultiClickRow(tt, listNode, 2, ModShift)
	if got := sel.Peek(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("shift range selected = %v, want [1 2 3]", got)
	}

	// Sort by Score ascending via TableSort (works on TableMulti like Table): beta(10), gamma(20), alpha(30), delta(40).
	tn.TableSort(1)
	tt.Pump()
	// Selected IDs 1(alpha,30),2(beta,10),3(gamma,20) all remain selected; reordering does not drop keys.
	// Note: selected external signal only reorders on next user writeback or external bridge; internal selectedIndices follow sorted indices.
	si := listNode.SelectedIndices()
	if !slices.Equal(si, []int{0, 1, 2}) {
		t.Fatalf("after sort selected visible indices = %v, want [0 1 2]", si)
	}

	// Plain click on sorted row 0 (beta, ID 2) replaces selection.
	tableMultiClickRow(tt, listNode, 0, 0)
	if got := sel.Peek(); !slices.Equal(got, []int{2}) {
		t.Fatalf("sorted plain click selected = %v, want [2]", got)
	}
	// Keyboard Shift+Down extends from anchor 0 to index 1 (gamma, ID 3) in current sorted order.
	tt.PressWithMods("Down", ModShift)
	if got := sel.Peek(); !slices.Equal(got, []int{2, 3}) {
		t.Fatalf("shift+down selected = %v, want [2 3] in visible order", got)
	}

	// Cmd+A selects all visible rows in current sorted order.
	tt.PressWithMods("a", ModCmd)
	if got := sel.Peek(); !slices.Equal(got, []int{2, 3, 1, 4}) {
		t.Fatalf("cmd+A selected = %v, want [2 3 1 4] sorted order", got)
	}
}

func TestTableMultiExternalSyncSortAndRemoval(t *testing.T) {
	items := NewSignalFunc[[]tableRowItem]([]tableRowItem{
		{1, "alpha", 30}, {2, "beta", 10}, {3, "gamma", 20},
	}, nil)
	sel := NewSignalFunc[[]int]([]int{3, 2}, slices.Equal) // external order deliberately non-sorted
	var tn *Node
	tt := NewTester(func() {
		tn = TableMulti(tableTestCols(), items, func(r tableRowItem) int { return r.ID }, sel).Width(500)
	}, 560, 300)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tn)

	// External keys highlight matching visible rows in visible order (alpha(0) not in set, beta(1), gamma(2)).
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1, 2}) {
		t.Fatalf("initial external visible indices = %v, want [1 2]", si)
	}

	// User click writes back in visible order (deduplicated).
	tableMultiClickRow(tt, listNode, 0, ModCmd) // toggles alpha on -> visible order beta(1), gamma(2) + alpha -> indices [0 1 2] IDs [1 2 3]
	if got := sel.Peek(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("after cmd click on row 0, writeback = %v, want [1 2 3] visible order", got)
	}

	// External signal removes all but ID 3 -> highlight only gamma row; external signal value preserved.
	sel.Set([]int{3})
	tt.Pump()
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{2}) {
		t.Fatalf("external sel=[3] visible indices = %v, want [2]", si)
	}

	// Removing item 3 from items clears internal highlight but must NOT overwrite external sel back to [].
	items.Set([]tableRowItem{{1, "alpha", 30}, {2, "beta", 10}})
	tt.Pump()
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("removed selected item highlight indices = %v, want empty", si)
	}
	if got := sel.Peek(); !slices.Equal(got, []int{3}) {
		t.Fatalf("external selected mutated on item removal: got %v, want [3] preserved", got)
	}
}

func TestTableMultiInternalOnlySelectionAndNonTableSafety(t *testing.T) {
	items := []tableRowItem{{1, "alpha", 30}, {2, "beta", 10}}
	var tn *Node
	tt := NewTester(func() {
		tn = TableMulti(tableTestCols(), items, func(r tableRowItem) int { return r.ID }, nil).Width(400)
	}, 440, 240)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tn)

	tableMultiClickRow(tt, listNode, 1, 0)
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1}) {
		t.Fatalf("internal-only selected indices = %v, want [1]", si)
	}
	// Keyboard Ctrl+A with nil external signal still works.
	tt.PressWithMods("a", ModCtrl)
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{0, 1}) {
		t.Fatalf("internal-only cmd/ctrl+A indices = %v, want [0 1]", si)
	}
	// .TableSort on plain Table, Column and nil must remain safe; on TableMulti sorts via shared controller.
	tn.TableSort(1)
	tt.Pump()
	var plain *Node
	tt2 := NewTester(func() { plain = Column().Width(100) }, 200, 100)
	defer tt2.Engine().Close()
	plain.TableSort(0) // no-op on non-table node
	var nilNode *Node
	nilNode.TableSort(0) // no-op on nil
}
