package ui

import (
	"testing"
)

type treeNode struct {
	ID       string
	Label    string
	Children []treeNode
}

func sampleTreeNodes() []treeNode {
	return []treeNode{
		{ID: "r1", Label: "Root1", Children: []treeNode{
			{ID: "c1", Label: "Child1", Children: []treeNode{{ID: "g1", Label: "Grand1"}}},
			{ID: "c2", Label: "Child2"},
		}},
		{ID: "r2", Label: "Root2"},
	}
}

func treeLabelOf(n treeNode) string { return n.Label }

func treeDisclosureBtn(t *testing.T, listNode *Node, rowIdx int) *Node {
	t.Helper()
	if rowIdx < 0 || rowIdx >= len(listNode.children) {
		t.Fatalf("rowIdx %d out of mounted range %d", rowIdx, len(listNode.children))
	}
	for _, c := range listNode.children[rowIdx].children {
		if c.kind == kindButton {
			return c
		}
	}
	t.Fatalf("row %d has no disclosure button", rowIdx)
	return nil
}

func TestTreeInitialExpandCollapseAndSelection(t *testing.T) {
	sel := NewSignal("")
	var tr *Node
	tt := NewTester(func() {
		tr = Tree(sampleTreeNodes(), func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel)
	}, 300, 300)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	if !tt.HasText("Root1") || !tt.HasText("Root2") {
		t.Fatalf("root labels missing: %v", tt.Texts())
	}
	if tt.HasText("Child1") || tt.HasText("Child2") {
		t.Fatalf("children should start collapsed: %v", tt.Texts())
	}

	// Click root1 disclosure -> expands without selecting.
	b := treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b.X+b.W/2, b.Y+b.H/2)
	if !tt.HasText("Child1") || !tt.HasText("Child2") {
		t.Fatalf("expected children visible after disclosure click: %v", tt.Texts())
	}
	if sel.Peek() != "" {
		t.Fatalf("disclosure click changed selected to %q", sel.Peek())
	}

	// Click Child1 label area (row 1) -> selects c1, does not expand/collapse.
	row1 := listNode.children[1].Bounds()
	tt.Click(row1.X+row1.W-30, row1.Y+row1.H/2)
	if sel.Peek() != "c1" {
		t.Fatalf("row click selected = %q, want c1", sel.Peek())
	}
	if tt.HasText("Grand1") {
		t.Fatal("row click should not expand node")
	}

	// Expand Child1 via its disclosure -> Grand1 appears; then collapse Root1 -> subtree hidden.
	b1 := treeDisclosureBtn(t, listNode, 1).Bounds()
	tt.Click(b1.X+b1.W/2, b1.Y+b1.H/2)
	if !tt.HasText("Grand1") {
		t.Fatalf("Child1 disclosure did not reveal Grand1: %v", tt.Texts())
	}
	b0 := treeDisclosureBtn(t, listNode, 0).Bounds()
	tt.Click(b0.X+b0.W/2, b0.Y+b0.H/2)
	if tt.HasText("Child1") || tt.HasText("Grand1") {
		t.Fatalf("collapsing Root1 left descendants visible: %v", tt.Texts())
	}
	if sel.Peek() != "c1" {
		t.Fatalf("collapse overwrote external selected: %q", sel.Peek())
	}
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("collapsed-away selection should have no highlighted row, got %v", si)
	}
}

func TestTreeKeyboardNavigation(t *testing.T) {
	sel := NewSignal("")
	var tr *Node
	tt := NewTester(func() {
		tr = Tree(sampleTreeNodes(), func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel).Height(250)
	}, 320, 300)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	// Click root1 row to focus List and select r1.
	row0 := listNode.children[0].Bounds()
	tt.Click(row0.X+row0.W-20, row0.Y+row0.H/2)
	if sel.Peek() != "r1" {
		t.Fatalf("initial click sel = %q", sel.Peek())
	}
	tt.Press("Right") // expand r1, stay on r1
	if sel.Peek() != "r1" || !tt.HasText("Child1") {
		t.Fatalf("Right expand failed: sel=%q texts=%v", sel.Peek(), tt.Texts())
	}
	tt.Press("Right") // move into first child c1
	if sel.Peek() != "c1" {
		t.Fatalf("Right into first child sel = %q, want c1", sel.Peek())
	}
	tt.Press("Right") // expand c1
	if !tt.HasText("Grand1") {
		t.Fatal("Right on c1 should expand Grand1")
	}
	tt.Press("Down") // move to g1
	if sel.Peek() != "g1" {
		t.Fatalf("Down sel = %q, want g1", sel.Peek())
	}
	tt.Press("Up") // back to c1
	if sel.Peek() != "c1" {
		t.Fatalf("Up sel = %q, want c1", sel.Peek())
	}
	tt.Press("Left") // collapse c1, stay on c1
	if tt.HasText("Grand1") || sel.Peek() != "c1" {
		t.Fatalf("Left collapse failed: sel=%q", sel.Peek())
	}
	tt.Press("Left") // move to parent r1
	if sel.Peek() != "r1" {
		t.Fatalf("Left to parent sel = %q, want r1", sel.Peek())
	}
}

func TestTreeExpandCollapseAllExternalSelectionAndRootsUpdate(t *testing.T) {
	sel := NewSignal("")
	rootsSig := NewSignalFunc[[]treeNode](sampleTreeNodes(), nil)
	var tr *Node
	tt := NewTester(func() {
		tr = Tree(rootsSig, func(n treeNode) []treeNode { return n.Children },
			func(n treeNode) string { return n.ID }, treeLabelOf, sel)
		tr.RowHeight(42)
	}, 300, 320)
	defer tt.Engine().Close()
	tt.Scene()
	listNode := innerListOf(tr)
	if got := listNode.listData().rowHeightValue(); got != 42 {
		t.Fatalf("Tree RowHeight = %v, want 42", got)
	}

	tr.ExpandAll()
	tt.Scene()
	if !tt.HasText("Grand1") {
		t.Fatalf("ExpandAll should reveal deep leaf: %v", tt.Texts())
	}
	// External selected key inside expanded region highlights matching row.
	sel.Set("g1")
	tt.Scene()
	// Flattened order with all expanded: r1(0), c1(1), g1(2), c2(3), r2(4).
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 2 {
		t.Fatalf("external sel.Set(g1) SelectedIndices = %v, want [2]", si)
	}
	// Selecting an invisible/collapsed-away key after CollapseAll clears highlight, keeps key.
	tr.CollapseAll()
	tt.Scene()
	if tt.HasText("Child1") || tt.HasText("Grand1") || !tt.HasText("Root1") {
		t.Fatalf("CollapseAll visibility wrong: %v", tt.Texts())
	}
	if sel.Peek() != "g1" {
		t.Fatalf("CollapseAll modified selected key: %q", sel.Peek())
	}
	if si := listNode.SelectedIndices(); len(si) != 0 {
		t.Fatalf("expected no highlighted row after CollapseAll, got %v", si)
	}
	// Selecting a visible root key externally works.
	sel.Set("r2")
	tt.Scene()
	if si := listNode.SelectedIndices(); len(si) != 1 || si[0] != 1 {
		t.Fatalf("external sel.Set(r2) SelectedIndices = %v, want [1]", si)
	}

	// roots signal replacement refreshes visible labels.
	rootsSig.Set([]treeNode{{ID: "r3", Label: "Root3"}})
	tt.Scene()
	if !tt.HasText("Root3") || tt.HasText("Root1") {
		t.Fatalf("roots signal update not reflected: %v", tt.Texts())
	}

	// Non-Tree nodes and nil ignore ExpandAll/CollapseAll safely.
	col := Column()
	col.ExpandAll().CollapseAll()
	var nilN *Node
	nilN.ExpandAll().CollapseAll()
}

func TestTreeCycleSafetyAndShowLifecycle(t *testing.T) {
	cyc := treeNode{ID: "a", Label: "A"}
	cyc.Children = []treeNode{{ID: "b", Label: "B"}}
	nodes := []treeNode{cyc}
	show := NewSignal(true)
	e := NewEngine(func() {
		Show(show, func() {
			Tree(nodes, func(n treeNode) []treeNode {
				if n.ID == "b" {
					// Cycle back to root key a; cycle guard must prevent infinite loop.
					return []treeNode{{ID: "a", Label: "A"}}
				}
				return n.Children
			}, func(n treeNode) string { return n.ID }, treeLabelOf, nil).Height(150).ExpandAll()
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
		t.Fatalf("Tree Show leak: base %+v != after %+v", base, after)
	}
}
