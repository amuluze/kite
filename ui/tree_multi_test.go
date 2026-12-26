package ui

import (
	"slices"
	"testing"
)

func treeMultiClickRow(tt *Tester, listNode *Node, idx int) {
	tt.Scene()
	r := listNode.children[idx].Bounds()
	tt.Click(r.X+r.W-30, r.Y+r.H/2)
}

func treeMultiClickRowMods(tt *Tester, listNode *Node, idx int, mods Modifiers) {
	tt.Scene()
	r := listNode.children[idx].Bounds()
	tt.ClickWithMods(r.X+r.W-30, r.Y+r.H/2, mods)
}

func TestTreeMultiClickToggleShiftAndDisclosure(t *testing.T) {
	sel := NewSignalFunc[[]string](nil, slices.Equal)
	var tr *Node
	tt := NewTester(func() {
		tr = TreeMulti(sampleTreeNodes(), func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel)
	}, 320, 320)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	if !tt.HasText("Root1") || !tt.HasText("Root2") || tt.HasText("Child1") {
		t.Fatalf("initial visibility wrong: %v", tt.Texts())
	}
	if got := sel.Peek(); len(got) != 0 {
		t.Fatalf("initial selected = %v, want empty", got)
	}
	// Disclosure click expands without selecting.
	b := treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	if !tt.HasText("Child1") || !tt.HasText("Child2") {
		t.Fatalf("expand failed: %v", tt.Texts())
	}
	if got := sel.Peek(); len(got) != 0 {
		t.Fatalf("disclosure click changed selected: %v", got)
	}
	// Plain click replaces selection with one row.
	treeMultiClickRow(tt, listNode, 1) // Child1
	if got := sel.Peek(); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("plain click selected = %v, want [c1]", got)
	}
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1}) {
		t.Fatalf("SelectedIndices = %v, want [1]", si)
	}
	// Visible order after expanding Root1: r1(0), c1(1), c2(2), r2(3).
	// Cmd click toggles another row on in visible order.
	treeMultiClickRowMods(tt, listNode, 2, ModCmd) // Child2
	if got := sel.Peek(); !slices.Equal(got, []string{"c1", "c2"}) {
		t.Fatalf("cmd toggle selected = %v, want [c1 c2]", got)
	}
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1, 2}) {
		t.Fatalf("SelectedIndices after cmd = %v, want [1 2]", si)
	}
	// Ctrl click toggles off.
	treeMultiClickRowMods(tt, listNode, 1, ModCtrl)
	if got := sel.Peek(); !slices.Equal(got, []string{"c2"}) {
		t.Fatalf("ctrl toggle off selected = %v, want [c2]", got)
	}
	// Shift click selects range from anchor (anchor stayed at row 1 from plain click).
	treeMultiClickRow(tt, listNode, 0) // Root1 resets anchor 0
	treeMultiClickRowMods(tt, listNode, 2, ModShift)
	if got := sel.Peek(); !slices.Equal(got, []string{"r1", "c1", "c2"}) {
		t.Fatalf("shift range selected = %v, want [r1 c1 c2]", got)
	}
	// Disclosure click while multi-selected leaves selection untouched.
	b2 := treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b2.X+b2.W/2, b2.Y+b2.H/2)
	if got := sel.Peek(); !slices.Equal(got, []string{"r1", "c1", "c2"}) {
		t.Fatalf("disclosure click changed multi selection: %v", got)
	}
	if tt.HasText("Child1") {
		t.Fatal("disclosure click should have collapsed Root1")
	}
	// Collapsing hides Child1/Child2 (Root1 itself stays visible): internal
	// highlight is pruned to visible rows while the external value is kept.
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{0}) {
		t.Fatalf("hidden rows highlight = %v, want [0]", si)
	}
	if got := sel.Peek(); !slices.Equal(got, []string{"r1", "c1", "c2"}) {
		t.Fatalf("collapse overwrote external selected: %v", got)
	}
	// ExpandAll reveals again and restores highlight from external signal.
	tr.ExpandAll()
	tt.Scene()
	if !tt.HasText("Grand1") {
		t.Fatalf("ExpandAll failed: %v", tt.Texts())
	}
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{0, 1, 3}) {
		t.Fatalf("ExpandAll SelectedIndices = %v, want [0 1 3]; sel=%v texts=%v", si, sel.Peek(), tt.Texts())
	}
	// CollapseAll works on TreeMulti and clears visibility.
	tr.CollapseAll()
	tt.Scene()
	if tt.HasText("Child1") || !tt.HasText("Root1") || !tt.HasText("Root2") {
		t.Fatalf("CollapseAll visibility wrong: %v", tt.Texts())
	}
	// Multi-select still works after CollapseAll.
	sel.Set([]string(nil))
	treeMultiClickRow(tt, listNode, 1) // Root2
	if got := sel.Peek(); !slices.Equal(got, []string{"r2"}) {
		t.Fatalf("after CollapseAll click selected = %v, want [r2]", got)
	}
}

func TestTreeMultiExternalSelectionSync(t *testing.T) {
	sel := NewSignalFunc[[]string](nil, slices.Equal)
	rootsSig := NewSignalFunc[[]treeNode](sampleTreeNodes(), nil)
	var tr *Node
	tt := NewTester(func() {
		tr = TreeMulti(rootsSig, func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel)
	}, 320, 320)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	tr.ExpandAll()
	tt.Scene()
	// Flattened order: r1(0), c1(1), g1(2), c2(3), r2(4).
	sel.Set([]string{"g1", "r2", "unknown", "g1"})
	tt.Scene()
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{2, 4}) {
		t.Fatalf("external sync SelectedIndices = %v, want [2 4]", si)
	}
	// Cursor is first matching visible row.
	ls := listNode.listData().(*listState[treeVisibleItem[treeNode, string], string])
	if cur := ls.selSig.Peek(); cur != 2 {
		t.Fatalf("external cursor = %d, want 2", cur)
	}
	// Clearing external selection clears highlight and cursor.
	sel.Set([]string{})
	tt.Scene()
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("cleared external selection still highlighted: %v", si)
	}
	if cur := ls.selSig.Peek(); cur != -1 {
		t.Fatalf("cleared external cursor = %d, want -1", cur)
	}
	// Collapsing away a selected item prunes highlight but preserves external value.
	sel.Set([]string{"g1", "r2"})
	tt.Scene()
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{2, 4}) {
		t.Fatalf("pre-collapse highlight = %v", si)
	}
	tr.CollapseAll()
	tt.Scene()
	if got := sel.Peek(); !slices.Equal(got, []string{"g1", "r2"}) {
		t.Fatalf("CollapseAll changed external selected: %v", got)
	}
	// r2 (index 1) remains visible; hidden g1 is pruned from the highlight.
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1}) {
		t.Fatalf("post-collapse highlight = %v, want [1]", si)
	}
	if cur := ls.selSig.Peek(); cur != 1 {
		t.Fatalf("post-collapse cursor = %d, want 1", cur)
	}
	// Selecting only a hidden key clears highlight and cursor, keeps external.
	sel.Set([]string{"g1"})
	tt.Scene()
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("hidden key highlighted: %v", si)
	}
	if cur := ls.selSig.Peek(); cur != -1 {
		t.Fatalf("hidden key cursor = %d, want -1", cur)
	}
	if got := sel.Peek(); !slices.Equal(got, []string{"g1"}) {
		t.Fatalf("hidden key changed external selected: %v", got)
	}
	// ExpandAll re-reveals hidden selected keys from the external signal.
	tr.ExpandAll()
	tt.Scene()
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{2}) {
		t.Fatalf("re-expanded highlight = %v, want [2]", si)
	}
	// Roots update removing a selected key clears its highlight, keeps external value.
	sel.Set([]string{"r2"})
	tt.Scene()
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{4}) {
		t.Fatalf("selected r2 highlight = %v, want [4]", si)
	}
	rootsSig.Set([]treeNode{{ID: "r3", Label: "Root3"}})
	tt.Scene()
	if !tt.HasText("Root3") || tt.HasText("Root2") {
		t.Fatalf("roots update not reflected: %v", tt.Texts())
	}
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("removed root still highlighted: %v", si)
	}
	if got := sel.Peek(); !slices.Equal(got, []string{"r2"}) {
		t.Fatalf("roots update changed external selected: %v", got)
	}
}

func TestTreeMultiKeyboardNavigation(t *testing.T) {
	sel := NewSignalFunc[[]string](nil, slices.Equal)
	var tr *Node
	tt := NewTester(func() {
		tr = TreeMulti(sampleTreeNodes(), func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel).Height(300)
	}, 340, 320)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	tr.ExpandAll()
	tt.Scene()
	// Click r1 to focus list and anchor at row 0.
	treeMultiClickRow(tt, listNode, 0)
	if got := sel.Peek(); !slices.Equal(got, []string{"r1"}) {
		t.Fatalf("initial click selected = %v", got)
	}
	// Down moves cursor and replaces selection.
	tt.Press("Down")
	if got := sel.Peek(); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("Down selected = %v, want [c1]", got)
	}
	// Shift+Down extends range from the anchor set by the last plain move (c1).
	tt.PressWithMods("Down", ModShift)
	if got := sel.Peek(); !slices.Equal(got, []string{"c1", "g1"}) {
		t.Fatalf("Shift+Down selected = %v, want [c1 g1]", got)
	}
	// End moves to last row; Home back to first.
	tt.Press("End")
	if got := sel.Peek(); !slices.Equal(got, []string{"r2"}) {
		t.Fatalf("End selected = %v, want [r2]", got)
	}
	tt.Press("Up")
	if got := sel.Peek(); !slices.Equal(got, []string{"c2"}) {
		t.Fatalf("Up selected = %v, want [c2]", got)
	}
	tt.Press("Home")
	if got := sel.Peek(); !slices.Equal(got, []string{"r1"}) {
		t.Fatalf("Home selected = %v, want [r1]", got)
	}
	// Right expands and moves into first child, Left collapses and moves to parent.
	tr.CollapseAll()
	tt.Scene()
	treeMultiClickRow(tt, listNode, 0)
	tt.Press("Right") // expand r1, stay r1
	if got := sel.Peek(); !slices.Equal(got, []string{"r1"}) || !tt.HasText("Child1") {
		t.Fatalf("Right expand failed: sel=%v texts=%v", got, tt.Texts())
	}
	tt.Press("Right") // move into c1
	if got := sel.Peek(); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("Right into child selected = %v, want [c1]", got)
	}
	tt.Press("Right") // expand c1
	if !tt.HasText("Grand1") {
		t.Fatal("Right on c1 should expand Grand1")
	}
	if got := sel.Peek(); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("Right expand changed selection: %v", got)
	}
	tt.Press("Left") // collapse c1, stay c1
	if tt.HasText("Grand1") || !slices.Equal(sel.Peek(), []string{"c1"}) {
		t.Fatalf("Left collapse failed: sel=%v texts=%v", sel.Peek(), tt.Texts())
	}
	tt.Press("Left") // move to parent r1
	if got := sel.Peek(); !slices.Equal(got, []string{"r1"}) {
		t.Fatalf("Left to parent selected = %v, want [r1]", got)
	}
}

func TestTreeMultiCycleSafetyAndDiagnostics(t *testing.T) {
	cyc := treeNode{ID: "a", Label: "A"}
	cyc.Children = []treeNode{{ID: "b", Label: "B"}}
	nodes := []treeNode{cyc}
	sel := NewSignalFunc[[]string](nil, slices.Equal)
	show := NewSignal(true)
	e := NewEngine(func() {
		Show(show, func() {
			TreeMulti(nodes, func(n treeNode) []treeNode {
				if n.ID == "b" {
					return []treeNode{{ID: "a", Label: "A"}}
				}
				return n.Children
			}, func(n treeNode) string { return n.ID }, treeLabelOf, sel).Height(150).ExpandAll()
		})
	}, 300, 250)
	defer e.Close()
	e.Build()
	e.Scene(300, 250, 1)
	for i := range 5 {
		show.Set(i%2 == 0)
		e.Scene(300, 250, 1)
	}
	show.Set(true)
	e.Scene(300, 250, 1)
	base := e.Diagnostics()
	for range 30 {
		show.Set(false)
		e.Scene(300, 250, 1)
		show.Set(true)
		e.Scene(300, 250, 1)
	}
	after := e.Diagnostics()
	if after != base {
		t.Fatalf("TreeMulti Show leak: base %+v != after %+v", base, after)
	}
}

func TestTreeMultiInternalOnlySelection(t *testing.T) {
	var tr *Node
	tt := NewTester(func() {
		tr = TreeMulti(sampleTreeNodes(), func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, nil)
	}, 320, 320)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	b := treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	tt.Scene()
	treeMultiClickRow(tt, listNode, 1)             // Child1
	treeMultiClickRowMods(tt, listNode, 2, ModCmd) // Child2
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1, 2}) {
		t.Fatalf("nil selected SelectedIndices = %v, want [1 2]", si)
	}
	// Collapsing Root1 hides Child1/Child2: internal highlight pruned.
	b = treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	tt.Scene()
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("hidden internal selection highlighted: %v", si)
	}
	// Re-expanding restores internal key selection to visible rows.
	b = treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	tt.Scene()
	if si := listNode.SelectedIndices(); !slices.Equal(si, []int{1, 2}) {
		t.Fatalf("re-expanded internal SelectedIndices = %v, want [1 2]", si)
	}
}

func TestTreeMultiTesterDiagnosticsAndViewRuns(t *testing.T) {
	sel := NewSignalFunc[[]string](nil, slices.Equal)
	var tr *Node
	tt := NewTester(func() {
		tr = TreeMulti(sampleTreeNodes(), func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel)
	}, 320, 320)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	tr.ExpandAll()
	tt.Scene()
	treeMultiClickRow(tt, listNode, 1)
	treeMultiClickRowMods(tt, listNode, 3, ModShift)
	sel.Set([]string{"r1", "c2"})
	tt.Scene()
	tt.Press("Down")
	tt.PressWithMods("Down", ModShift)
	tr.CollapseAll()
	tt.Scene()
	tr.ExpandAll()
	tt.Scene()
	if got := tt.ViewRuns(); got != 1 {
		t.Fatalf("ViewRuns = %d, want 1", got)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) != 0 || len(w) != 0 || len(s) != 0 {
		t.Fatalf("tester diagnostics non-empty: Untracked=%v OwnedWrites=%v StaticEffects=%v", u, w, s)
	}
}
