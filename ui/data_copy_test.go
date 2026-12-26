package ui

import (
	"slices"
	"testing"
)

func TestDataCopyTableDefaultTSVAndCustomCopyText(t *testing.T) {
	cols := []TableColumn[tableRowItem]{
		{Title: "Name", Weight: 1, Value: func(r tableRowItem) string { return r.Name }, Sortable: true},
		{Title: "Empty", Weight: 1, Value: nil},
		{Title: "Score", Weight: 1, Value: func(r tableRowItem) string { return string(rune('0' + r.Score)) }},
	}
	rows := []tableRowItem{{1, "alpha", 3}, {2, "beta", 1}, {3, "gamma", 2}}
	cb := &memoryClipboard{}
	var tn *Node
	tt := NewTester(func() {
		tn = Table(cols, rows, func(r tableRowItem) int { return r.ID }, nil).Width(500)
	}, 560, 300)
	defer tt.Engine().Close()
	tt.Engine().SetClipboard(cb)
	tt.Scene()
	listNode := innerListOf(tn)

	// Single-select Table copies its single selected row with TSV (empty field for nil Value).
	tableMultiClickRow(tt, listNode, 0, 0)
	tt.PressWithMods("c", ModCmd)
	if cb.text != "alpha\t\t3" {
		t.Fatalf("single-row TSV copy = %q, want %q", cb.text, "alpha\t\t3")
	}
	// MenuActionCopy via PerformMenuAction also writes and reports true; CanPerformMenuAction is true.
	cb.text = ""
	if !tt.Engine().CanPerformMenuAction(MenuActionCopy) {
		t.Fatal("CanPerformMenuAction(Copy) = false with selected Table row")
	}
	if !tt.Engine().PerformMenuAction(MenuActionCopy) {
		t.Fatal("PerformMenuAction(Copy) = false with selected Table row")
	}
	if cb.text != "alpha\t\t3" {
		t.Fatalf("menu copy text = %q", cb.text)
	}

	// Multi-select TableMulti: copy respects sorted display order and empty fields.
	rowsM := []tableRowItem{{1, "alpha", 3}, {2, "beta", 1}, {3, "gamma", 2}}
	mSel := NewSignalFunc[[]int](nil, slices.Equal)
	var tmn *Node
	ttm := NewTester(func() {
		tmn = TableMulti(cols, rowsM, func(r tableRowItem) int { return r.ID }, mSel).Width(500)
	}, 560, 300)
	defer ttm.Engine().Close()
	ttm.Engine().SetClipboard(cb)
	mList := innerListOf(tmn)
	tableMultiClickRow(ttm, mList, 0, 0)      // alpha(3)
	tableMultiClickRow(ttm, mList, 2, ModCmd) // gamma(2)
	// Sort by column 2 (Value '1'/'2'/'3'): ascending -> beta(1), gamma(2), alpha(3).
	tmn.TableSort(2)
	ttm.Pump()
	cb.text = ""
	ttm.PressWithMods("c", ModCmd)
	if cb.text != "gamma\t\t2\nalpha\t\t3" {
		t.Fatalf("TableMulti sorted TSV copy = %q, want gamma+alpha sorted order", cb.text)
	}

	// .CopyText on outer Table node forwards to inner List and overrides default TSV; CopyText(nil) restores default.
	tmn.CopyText(func(r tableRowItem) string { return "ID:" + string(rune('0'+r.ID)) })
	cb.text = ""
	ttm.PressWithMods("c", ModCmd)
	if cb.text != "ID:3\nID:1" {
		t.Fatalf("custom TableMulti CopyText = %q, want ID:3\\nID:1", cb.text)
	}
	tmn.CopyText(nil)
	cb.text = ""
	ttm.PressWithMods("c", ModCmd)
	if cb.text != "gamma\t\t2\nalpha\t\t3" {
		t.Fatalf("CopyText(nil) did not restore TSV default: %q", cb.text)
	}

	// Unsupported CopyText type is ignored (keeps default behavior).
	tmn.CopyText(123)
	cb.text = ""
	ttm.PressWithMods("c", ModCmd)
	if cb.text != "gamma\t\t2\nalpha\t\t3" {
		t.Fatalf("unsupported CopyText type should be ignored: %q", cb.text)
	}
}

func TestDataCopyListTreeAndGuards(t *testing.T) {
	// Plain string List default copies strings joined by newline.
	cb := &memoryClipboard{}
	var ln *Node
	tt := NewTester(func() {
		ln = List([]string{"one", "two", "three", "four"}, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).MultiSelect(true).Height(200).Width(200)
	}, 240, 240)
	defer tt.Engine().Close()
	tt.Engine().SetClipboard(cb)
	tt.Scene()

	// Click row 1, shift click row 2, copy.
	tableMultiClickRow(tt, ln, 1, 0)
	tableMultiClickRow(tt, ln, 2, ModShift)
	tt.PressWithMods("c", ModCmd)
	if cb.text != "two\nthree" {
		t.Fatalf("string List copy = %q, want two\\nthree", cb.text)
	}

	// Custom struct List without CopyText is NOT copyable by default (no struct fmt.Sprint garbage).
	type item struct{ Name string }
	cb2 := &memoryClipboard{text: "untouched"}
	var cln *Node
	tt2 := NewTester(func() {
		cln = List([]item{{"x"}, {"y"}}, func(v item) string { return v.Name }, func(r ListRow[item]) {
			Text(r.Item().Name).Height(24)
		}).Height(200).Width(200)
	}, 240, 240)
	defer tt2.Engine().Close()
	tt2.Engine().SetClipboard(cb2)
	tt2.Scene()
	tableMultiClickRow(tt2, cln, 0, 0)
	tt2.PressWithMods("c", ModCmd)
	if cb2.text != "untouched" {
		t.Fatalf("unconfigured struct List must not overwrite clipboard, got %q", cb2.text)
	}
	if tt2.Engine().CanPerformMenuAction(MenuActionCopy) || tt2.Engine().PerformMenuAction(MenuActionCopy) {
		t.Fatal("unconfigured struct List must not support MenuActionCopy")
	}
	cln.CopyText(func(v item) string { return v.Name })
	tt2.PressWithMods("c", ModCmd)
	if cb2.text != "x" {
		t.Fatalf("configured List.CopyText failed: %q", cb2.text)
	}

	// Tree / TreeMulti default label copy in visible order; collapsed rows are not in internal highlight.
	cb3 := &memoryClipboard{}
	type tnode struct {
		ID   string
		Name string
		Kids []tnode
	}
	roots := []tnode{{"r1", "RootOne", []tnode{{"c1", "ChildOne", nil}, {"c2", "ChildTwo", nil}}}, {"r2", "RootTwo", nil}}
	sel := NewSignalFunc[[]string](nil, slices.Equal)
	var tm *Node
	tt3 := NewTester(func() {
		tm = TreeMulti(roots, func(n tnode) []tnode { return n.Kids }, func(n tnode) string { return n.ID }, func(n tnode) string { return n.Name }, sel).Height(240).Width(240)
	}, 280, 280)
	defer tt3.Engine().Close()
	tt3.Engine().SetClipboard(cb3)
	tm.ExpandAll()
	tt3.Pump()
	listNode := innerListOf(tm)
	tableMultiClickRow(tt3, listNode, 1, 0)      // ChildOne
	tableMultiClickRow(tt3, listNode, 3, ModCmd) // RootTwo (visible indices: r1=0, c1=1, c2=2, r2=3)
	tt3.PressWithMods("c", ModCtrl)
	if cb3.text != "ChildOne\nRootTwo" {
		t.Fatalf("TreeMulti default copy = %q, want ChildOne\\nRootTwo", cb3.text)
	}
	tm.CopyText(func(n tnode) string { return n.ID })
	cb3.text = ""
	tt3.PressWithMods("c", ModCmd)
	if cb3.text != "c1\nr2" {
		t.Fatalf("TreeMulti custom CopyText = %q, want c1\\nr2", cb3.text)
	}
	// Unsupported callback type (including Tree inner type mismatch) is ignored.
	tm.CopyText("bad-type")
	cb3.text = ""
	tt3.PressWithMods("c", ModCmd)
	if cb3.text != "c1\nr2" {
		t.Fatalf("unsupported TreeMulti CopyText type must be ignored, got %q", cb3.text)
	}

	// Single-select Tree also copies label via Cmd+C and custom .CopyText via wrapper node.
	cb4 := &memoryClipboard{}
	sSel := NewSignal("")
	tt4 := NewTester(func() {
		Tree(roots, func(n tnode) []tnode { return n.Kids }, func(n tnode) string { return n.ID }, func(n tnode) string { return n.Name }, sSel).
			RowHeight(28).Height(200).Width(220)
	}, 260, 240)
	defer tt4.Engine().Close()
	tt4.Engine().SetClipboard(cb4)
	tt4.Scene()
	treeNode := tt4.Engine().root.children[0]
	tList := innerListOf(treeNode)
	tableMultiClickRow(tt4, tList, 0, 0) // collapsed roots: 0 = RootOne
	tt4.PressWithMods("c", ModCmd)
	if cb4.text != "RootOne" {
		t.Fatalf("Tree single-select copy = %q, want RootOne", cb4.text)
	}
	treeNode.CopyText(func(n tnode) string { return "#" + n.ID })
	cb4.text = ""
	tt4.PressWithMods("c", ModCmd)
	if cb4.text != "#r1" {
		t.Fatalf("Tree custom CopyText = %q, want #r1", cb4.text)
	}
}

func TestDataCopyRightClickAndStaticTextGuards(t *testing.T) {
	t.Run("RightClickKeepsSelection", func(t *testing.T) {
		cb := &memoryClipboard{}
		rows := []string{"a", "b", "c"}
		var ln *Node
		tt := NewTester(func() {
			ln = List(rows, func(s string) string { return s }, func(r ListRow[string]) {
				Text(r.Item()).Height(24)
			}).MultiSelect(true).Height(120).Width(200).ContextMenu(
				MenuItem{Title: "复制", Action: MenuActionCopy, Shortcut: "C", Modifiers: ModCmd},
			)
		}, 240, 160)
		defer tt.Engine().Close()
		tt.Engine().SetClipboard(cb)
		tt.Scene()

		tableMultiClickRow(tt, ln, 0, 0)
		if got := ln.SelectedIndices(); !slices.Equal(got, []int{0}) {
			t.Fatalf("left click selection = %v, want [0]", got)
		}
		// Right-click on row 2 must NOT change selection.
		r2 := ln.children[2].Bounds()
		tt.Engine().HandleMouseDown(r2.X+5, r2.Y+5, 1)
		tt.Pump()
		if got := ln.SelectedIndices(); !slices.Equal(got, []int{0}) {
			t.Fatalf("right-click changed selection: %v, want [0]", got)
		}
		cm := tt.Engine().ContextMenuAt(r2.X+5, r2.Y+5)
		if len(cm) != 1 || cm[0].Action != MenuActionCopy {
			t.Fatalf("ContextMenuAt = %+v, want MenuActionCopy item", cm)
		}
		if !tt.Engine().CanPerformMenuAction(MenuActionCopy) || !tt.Engine().PerformMenuAction(MenuActionCopy) || cb.text != "a" {
			t.Fatalf("context menu copy failed: text=%q", cb.text)
		}
	})

	t.Run("SelectableTextKeepsCopyPriority", func(t *testing.T) {
		cb := &memoryClipboard{}
		rows := []string{"alpha", "beta"}
		var ln *Node
		tt := NewTester(func() {
			ln = List(rows, func(s string) string { return s }, func(r ListRow[string]) {
				Row().FillWidth().Children(func() {
					Text(r.Item()).Width(40).Selectable().Height(24)
					Spacer().Grow(1).Height(24)
				}).Height(24)
			}).MultiSelect(true).Height(120).Width(200)
		}, 240, 160)
		defer tt.Engine().Close()
		tt.Engine().SetClipboard(cb)
		tt.Scene()

		// Select row 0 via right-side spacer (row background click -> focuses List and selects row).
		r0 := ln.children[0].Bounds()
		tt.Click(r0.X+r0.W-10, r0.Y+r0.H/2)
		if got := ln.SelectedIndices(); !slices.Equal(got, []int{0}) {
			t.Fatalf("row spacer click selected = %v, want [0]", got)
		}
		// Focus selectable Text inside row and select all its text.
		lbl := tt.FindText("beta")
		if lbl == nil {
			t.Fatal("beta label not found")
		}
		lb := lbl.Bounds()
		tt.Engine().HandleMouseDown(lb.X+2, lb.Y+lb.H/2, 0)
		tt.Engine().HandleMouseUp(lb.X+2, lb.Y+lb.H/2, 0)
		tt.PressWithMods("a", ModCmd)
		tt.Engine().HandleKey(KeyEvent{Text: "c", Mods: ModCmd})
		if cb.text != "beta" {
			t.Fatalf("selectable Text with active text selection copied %q, want label text %q", cb.text, "beta")
		}
	})

	Button("OK").CopyText(func(s string) string { return s }) // no-op on non-List nodes
	var nilEng *Engine
	if nilEng.PerformMenuAction(MenuActionCopy) || nilEng.CanPerformMenuAction(MenuActionCopy) {
		t.Fatal("nil Engine menu actions must return false")
	}
}

func TestContextMenuAtFindsOverlayDialogTreeCopy(t *testing.T) {
	open := NewSignal(true)
	cb := &memoryClipboard{}
	var tn *Node
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Text("host").Key("host-under-dialog")
		}).Dialog(open, DialogOptions{Title: "Pick"}, func() {
			Tree([]string{"leaf-a", "leaf-b"}, nil, func(s string) string { return s }, func(s string) string { return s }, nil).
				Height(160).Width(200).Key("dlg-tree").ContextMenu(
				MenuItem{Title: "复制节点", Action: MenuActionCopy},
			)
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.Engine().SetClipboard(cb)
	tt.Scene()
	tn = tt.FindKey("dlg-tree")
	b := tn.Bounds()
	// Select first tree row via click inside the Dialog overlay.
	tt.Click(b.X+b.W/2, b.Y+14)
	cm := tt.Engine().ContextMenuAt(b.X+b.W/2, b.Y+14)
	if len(cm) != 1 || cm[0].Action != MenuActionCopy {
		t.Fatalf("ContextMenuAt inside Dialog = %+v, want MenuActionCopy item", cm)
	}
	if !tt.Engine().PerformMenuAction(MenuActionCopy) || cb.text != "leaf-a" {
		t.Fatalf("Dialog Tree copy via menu action failed: %q", cb.text)
	}
}

func TestDataCopyMenuSelectAllGuardsAndTextPriority(t *testing.T) {
	// 1) MenuActionSelectAll on multi-select TableMulti and single-select Table.
	items := []tableRowItem{{1, "a", 1}, {2, "b", 2}, {3, "c", 3}}
	sel := NewSignalFunc[[]int](nil, slices.Equal)
	var tm *Node
	tt := NewTester(func() {
		tm = TableMulti(tableTestCols(), items, func(r tableRowItem) int { return r.ID }, sel).Width(400).Key("tm")
	}, 440, 260)
	defer tt.Engine().Close()
	cb := &memoryClipboard{}
	tt.Engine().SetClipboard(cb)
	tt.Scene()

	// Not focused yet: CanPerformMenuAction false.
	if tt.Engine().CanPerformMenuAction(MenuActionSelectAll) {
		t.Fatal("SelectAll should not be enabled when nothing data-focused")
	}
	listNode := innerListOf(tm)
	listNode.RequestFocus()
	tt.Pump()
	if !tt.Engine().CanPerformMenuAction(MenuActionSelectAll) {
		t.Fatal("SelectAll should be enabled on focused multi-select table")
	}
	if !tt.Engine().PerformMenuAction(MenuActionSelectAll) {
		t.Fatal("PerformMenuAction(SelectAll) = false on multi-select table")
	}
	if got := sel.Peek(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("SelectAll selected = %v, want [1 2 3]", got)
	}

	// Empty selection: copy disabled. Clear selection via external signal -> highlight cleared.
	sel.Set(nil)
	tt.Pump()
	if tt.Engine().CanPerformMenuAction(MenuActionCopy) || tt.Engine().PerformMenuAction(MenuActionCopy) {
		t.Fatal("Copy must be disabled when selection is empty")
	}

	// Disabled container: copy disabled even when rows selected.
	sel.Set([]int{1})
	tt.Pump()
	tm.Disabled(true)
	if tt.Engine().CanPerformMenuAction(MenuActionCopy) || tt.Engine().PerformMenuAction(MenuActionCopy) {
		t.Fatal("Copy must be disabled when container is disabled")
	}
	tm.Disabled(false)
	// Nil clipboard: copy reports false.
	tt.Engine().SetClipboard(nil)
	if tt.Engine().CanPerformMenuAction(MenuActionCopy) || tt.Engine().PerformMenuAction(MenuActionCopy) {
		t.Fatal("Copy must report false when no clipboard backend is attached")
	}

	// Single-select Table does not support SelectAll menu action.
	singleSel := NewSignal(1)
	var singleT *Node
	tt2 := NewTester(func() {
		singleT = Table(tableTestCols(), items, func(r tableRowItem) int { return r.ID }, singleSel).Width(400)
	}, 440, 260)
	defer tt2.Engine().Close()
	innerListOf(singleT).RequestFocus()
	tt2.Pump()
	if tt2.Engine().CanPerformMenuAction(MenuActionSelectAll) || tt2.Engine().PerformMenuAction(MenuActionSelectAll) {
		t.Fatal("SelectAll must not be enabled on single-select Table")
	}
	if si := innerListOf(singleT).SelectedIndices(); !slices.Equal(si, []int{0}) {
		t.Fatalf("single-select highlight changed on SelectAll: %v", si)
	}

	// 2) TextInput inside a row keeps its own Cmd+C and MenuActionCopy priority.
	ti := NewSignal("hello")
	cb3 := &memoryClipboard{}
	tt3 := NewTester(func() {
		List([]int{0}, func(v int) int { return v }, func(r ListRow[int]) {
			Row().Children(func() {
				TextInput(ti).Key("row-input").Width(120)
				Text("row label").Height(24)
			}).Height(24)
		}).CopyText(func(v int) string { return "ROW-COPY" }).Height(120).Width(300)
	}, 320, 160)
	defer tt3.Engine().Close()
	tt3.Engine().SetClipboard(cb3)
	tt3.Scene()
	tt3.ClickKey("row-input")
	tt3.PressWithMods("a", ModCmd) // select all text in input
	tt3.PressWithMods("c", ModCmd)
	if cb3.text != "hello" {
		t.Fatalf("focused TextInput Cmd+C copied %q, want input selection 'hello' (not row copy)", cb3.text)
	}
	cb3.text = ""
	if !tt3.Engine().PerformMenuAction(MenuActionCopy) || cb3.text != "hello" {
		t.Fatalf("focused TextInput MenuActionCopy copied %q, want 'hello'", cb3.text)
	}
}
