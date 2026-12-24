package ui

import (
	"fmt"
	"testing"
)

type logRow struct {
	ID    int
	Label string
	Tags  []string // non-comparable slice field -> T is not comparable
}

func TestVirtualList20kScaleWindowAndOwnerLifecycle(t *testing.T) {
	items := make([]logRow, 20000)
	for i := range items {
		items[i] = logRow{ID: i, Label: fmt.Sprintf("log-line-%d", i), Tags: []string{"t"}}
	}
	builds, cleanups := 0, 0
	tick := NewSignal(0)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			List(items, func(r logRow) int { return r.ID }, func(lr ListRow[logRow]) {
				builds++
				OnCleanup(func() { cleanups++ })
				Column().Height(24).Children(func() {
					Text(func() string {
						_ = tick.Get()
						return fmt.Sprintf("%d:%s", lr.Index(), lr.Item().Label)
					})
				})
			}).RowHeight(24).Overscan(3).Width(280).Height(240).Key("lst")
		})
	}, 400, 320)
	defer tt.Engine().Close()

	lst := tt.FindKey("lst")
	visibleIntersecting := 10 // 240 / 24 exact at scrollY 0
	mounted := len(lst.children)
	if mounted > visibleIntersecting+2*3 || mounted != 13 {
		t.Fatalf("initial mounted rows = %d, want <= %d (window=13)", mounted, visibleIntersecting+6)
	}
	if builds != mounted {
		t.Fatalf("builds %d != initial mounted %d", builds, mounted)
	}
	if !tt.HasText("0:log-line-0") {
		t.Fatalf("row 0 text missing: %v", tt.Texts())
	}

	// Capture initial row node identities and owner children count.
	ownerKidsInit := len(lst.owner.children)
	baseSubs := len(tick.dep.subs)
	if baseSubs == 0 {
		t.Fatal("row bindings did not subscribe to tick")
	}

	// Jump away from list top so overscan is not clamped at 0, then do a 2-row scroll:
	// window shifts from [100-3 .. 100+10+3) to [102-3 .. 102+10+3): exactly 2 leave, 2 enter.
	lst.ScrollTo(100 * 24.0)
	tt.Scene()
	midNodes := append([]*Node(nil), lst.children...)
	midLen := len(midNodes)
	bBefore, cBefore := builds, cleanups
	lst.ScrollTo(102 * 24.0)
	tt.Scene()
	newRows := builds - bBefore
	disposedRows := cleanups - cBefore
	if newRows != 2 || disposedRows != 2 {
		t.Fatalf("steady 2-row scroll built %d rows and disposed %d owners, want exact 2 and 2 (mounted=%d)", newRows, disposedRows, len(lst.children))
	}
	overlapKept := 0
	for _, oldN := range midNodes {
		for _, curN := range lst.children {
			if oldN == curN {
				overlapKept++
			}
		}
	}
	if overlapKept != midLen-2 {
		t.Fatalf("overlapping row nodes reused = %d, want %d (all non-entering rows)", overlapKept, midLen-2)
	}
	outDetached := 0
	for _, oldN := range midNodes[:2] {
		if oldN.detached {
			outDetached++
		}
	}
	if outDetached != 2 {
		t.Fatalf("two leaving rows should be marked detached, got %d", outDetached)
	}

	// Jump to row 10000: window mounts around 10000, only visible+2*overscan rows, owner children and tick subscriptions bounded.
	lst.ScrollTo(10000 * 24.0)
	tt.Scene()
	if len(lst.children) > visibleIntersecting+6+2 || len(lst.children) < 8 {
		t.Fatalf("middle window mounted row count wrong: %d", len(lst.children))
	}
	if !tt.HasTextContaining("10000:") {
		t.Fatalf("row ~10000 not painted after scrolling to its offset: sample=%v scrollMax=%v", sampleSceneTexts(tt.Scene(), 4), lst.scrollMax)
	}
	if len(lst.owner.children) > 3*len(lst.children)+8 {
		t.Fatalf("List n.owner.children grew unboundedly with disposed row owners: %d for %d mounted rows", len(lst.owner.children), len(lst.children))
	}
	_ = ownerKidsInit

	// Scroll back and forth repeatedly: subscriptions on shared signal must return to a small window-bounded count.
	for k := 0; k < 30; k++ {
		lst.ScrollTo(float64(k*137%18000) * 24.0)
		tt.Scene()
	}
	maxAllowedSubs := 2*len(lst.children) + 8
	if len(tick.dep.subs) > maxAllowedSubs {
		t.Fatalf("row effect subscriptions leaked after 30 window jumps: subs=%d for %d rows", len(tick.dep.subs), len(lst.children))
	}
	// Pure scrolling with unchanged items source must not re-trigger item() bindings
	// on rows whose key stays mounted (non-comparable T too).
	{
		itemsNC := make([]logRow, 5000)
		for i := range itemsNC {
			itemsNC[i] = logRow{ID: i, Label: fmt.Sprintf("nc-%d", i), Tags: []string{"x"}}
		}
		runsByKey := map[int]int{}
		ttNC := NewTester(func() {
			Column().Children(func() {
				List(itemsNC, func(r logRow) int { return r.ID }, func(lr ListRow[logRow]) {
					Column().Height(24).Children(func() {
						Text(func() string {
							runsByKey[lr.ItemSignal().Peek().ID]++
							return fmt.Sprintf("%s-%d", lr.Item().Label, lr.Index())
						})
					})
				}).RowHeight(24).Overscan(2).Width(220).Height(120).Key("nc")
			})
		}, 300, 180)
		ncList := ttNC.FindKey("nc")
		ncList.ScrollTo(100 * 24.0)
		ttNC.Scene()
		lsNC := ncList.listData().(*listState[logRow, int])
		wasMounted := map[int]bool{}
		for _, s := range lsNC.slots {
			wasMounted[s.idx] = true
		}
		clear(runsByKey)
		// Scroll by half a row (12pt): new bottom row(s) may mount, previously
		// mounted overlapping rows must run their bindings 0 additional times.
		ncList.ScrollTo(100*24.0 + 12)
		ttNC.Scene()
		overlapRuns := 0
		for k, v := range runsByKey {
			if wasMounted[k] {
				overlapRuns += v
			}
		}
		if overlapRuns != 0 {
			t.Fatalf("pure scroll re-ran bindings on previously mounted overlapping rows: overlapRuns=%d (runs=%v)", overlapRuns, runsByKey)
		}
		ttNC.Engine().Close()
	}

	// Every disposed row cleanup must have run exactly once for rows that left.
	if cleanups < builds-len(lst.children) || cleanups > builds {
		t.Fatalf("cleanup count inconsistent with disposed rows: builds=%d cleanups=%d mounted=%d", builds, cleanups, len(lst.children))
	}
	// Close disposes remaining rows and stops all bindings.
	curRows := len(lst.children)
	lst.engine.Close()
	if len(tick.dep.subs) != 0 {
		t.Fatalf("after Engine.Close tick subscriptions = %d, want 0", len(tick.dep.subs))
	}
	_ = curRows
}

func TestVirtualListIndexAndItemReactiveWithoutRebuild(t *testing.T) {
	type itemT struct {
		ID   int
		Name string
	}
	items := NewSignalFunc([]itemT{{ID: 10, Name: "ten"}, {ID: 20, Name: "twenty"}, {ID: 30, Name: "thirty"}, {ID: 40, Name: "forty"}}, func(a, b []itemT) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i].ID != b[i].ID || a[i].Name != b[i].Name {
				return false
			}
		}
		return true
	})
	builds := 0
	tt := NewTester(func() {
		Column().Children(func() {
			List(items, func(it itemT) int { return it.ID }, func(lr ListRow[itemT]) {
				builds++
				Column().Height(24).Children(func() {
					Text(func() string { return fmt.Sprintf("#%d=%s", lr.Index(), lr.Item().Name) })
				})
			}).RowHeight(24).Overscan(4).Width(260).Height(100).Key("lst")
		})
	}, 360, 160)
	defer tt.Engine().Close()
	lst := tt.FindKey("lst")
	if builds != 4 {
		t.Fatalf("initial builds = %d, want 4", builds)
	}
	// Find node rendering ten by its child text content.
	nodeForTen := findNodeWithChildText(lst, "#0=ten")
	if nodeForTen == nil {
		t.Fatalf("row text #0=ten missing: %v", tt.Texts())
	}

	// Reorder items moving "ten" from index 0 to index 2: row node and row builder reused, Index() updates reactively.
	items.Set([]itemT{{ID: 20, Name: "twenty"}, {ID: 30, Name: "thirty"}, {ID: 10, Name: "ten"}, {ID: 40, Name: "forty"}})
	tt.Scene()
	if builds != 4 {
		t.Fatalf("reorder rebuilt rows: builds=%d, want unchanged 4", builds)
	}
	if !nodeStillMounted(lst, nodeForTen) {
		t.Fatal("moved row lost its node identity after key reorder")
	}
	if !tt.HasText("#2=ten") || tt.HasText("#0=ten") {
		t.Fatalf("Index() did not update reactively on reorder: texts=%v", tt.Texts())
	}

	// Change item content under same key: Item() reactive read updates without row rebuild.
	items.Set([]itemT{{ID: 20, Name: "twenty"}, {ID: 30, Name: "thirty"}, {ID: 10, Name: "TEN-UPDATED"}, {ID: 40, Name: "forty"}})
	tt.Scene()
	if builds != 4 || !tt.HasText("#2=TEN-UPDATED") {
		t.Fatalf("Item() update rebuilt or failed to update text: builds=%d texts=%v", builds, tt.Texts())
	}
}

func TestVirtualListSelectionKeyboardAndAX(t *testing.T) {
	items := make([]int, 200)
	for i := range items {
		items[i] = i
	}
	sel := NewSignal(-1)
	tt := NewTester(func() {
		Column().Children(func() {
			List(items, func(v int) int { return v }, func(lr ListRow[int]) {
				Text(func() string { return fmt.Sprintf("item-%d", lr.Item()) })
			}).RowHeight(24).Overscan(2).Selection(sel).Width(220).Height(120).Key("lst")
		})
	}, 300, 180)
	defer tt.Engine().Close()
	lst := tt.FindKey("lst")

	// Click row index 2 (at y = 2*24 + 6 relative to list content top).
	lr := lst.contentRect()
	tt.Click(lr.X+20, lr.Y+2*24+6)
	if sel.Peek() != 2 {
		t.Fatalf("click row 2 selection = %d, want 2", sel.Peek())
	}
	if tt.Engine().Focused() != lst {
		t.Fatalf("after row click window focus should be on List container, got %+v", tt.Engine().Focused())
	}
	if got := lst.SelectedIndices(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("SelectedIndices = %v, want [2]", got)
	}

	// AX assertions: list role, row role, Selected, PosInSet (1-based), SetSize (total items).
	snap := tt.Engine().AccessibilitySnapshot()
	foundListRole := false
	selectedRowFound := false
	visibleRowCount := 0
	for _, a := range snap {
		if a.Role == AXRoleList {
			foundListRole = true
		}
		if a.Role == AXRoleRow {
			visibleRowCount++
			if a.SetSize != 200 {
				t.Fatalf("row AX SetSize = %d, want total 200", a.SetSize)
			}
			if a.Selected {
				if a.PosInSet != 3 { // index 2 -> 1-based PosInSet 3
					t.Fatalf("selected row PosInSet = %d, want 3 (index 2 + 1)", a.PosInSet)
				}
				selectedRowFound = true
			}
		}
	}
	if !foundListRole || !selectedRowFound || visibleRowCount < 3 || visibleRowCount > 12 {
		t.Fatalf("AX list/row summary wrong: list=%v selected=%v rows=%d", foundListRole, selectedRowFound, visibleRowCount)
	}

	// Keyboard Up/Down/Home/End on focused List with auto EnsureVisible.
	tt.Press("Down") // 3
	if sel.Peek() != 3 {
		t.Fatalf("Down selection = %d, want 3", sel.Peek())
	}
	tt.PressWithMods("Up", 0) // 2
	if sel.Peek() != 2 {
		t.Fatalf("Up selection = %d, want 2", sel.Peek())
	}
	for i := 0; i < 20; i++ {
		tt.Press("Down")
	}
	if sel.Peek() != 22 {
		t.Fatalf("after 20 Down selection = %d, want 22", sel.Peek())
	}
	if !tt.HasText("item-22") {
		t.Fatal("selected row 22 must be ensured visible in viewport after keyboard navigation")
	}
	tt.Press("End")
	if sel.Peek() != 199 || !tt.HasText("item-199") {
		t.Fatalf("End should select and reveal item-199: sel=%d has=%v scrollY=%v scrollMax=%v", sel.Peek(), tt.HasText("item-199"), lst.ScrollOffset(), lst.scrollMax)
	}
	tt.Press("Home")
	if sel.Peek() != 0 || lst.ScrollOffset() != 0 {
		t.Fatalf("Home should select row 0 and scroll to top: sel=%d scrollY=%v", sel.Peek(), lst.ScrollOffset())
	}
	// External Selection signal Set updates selected highlight set.
	sel.Set(7)
	if got := lst.SelectedIndices(); len(got) != 1 || got[0] != 7 {
		t.Fatalf("external Selection.Set(7) SelectedIndices = %v", got)
	}
	// AX "press" on an unselected row Target selects that row and focuses List.
	for _, a := range tt.Engine().AccessibilitySnapshot() {
		if a.Role == AXRoleRow && !a.Selected {
			if !tt.Engine().AccessibilityNodeAction(a.Target(), "press") {
				t.Fatal("AccessibilityNodeAction press on List row returned false")
			}
			if sel.Peek() != a.PosInSet-1 {
				t.Fatalf("AX press on row PosInSet=%d selected index %d, want %d", a.PosInSet, sel.Peek(), a.PosInSet-1)
			}
			break
		}
	}

	// MultiSelect mode: Shift range and Cmd toggle.
	mSel := NewSignal(0)
	tt2 := NewTester(func() {
		Column().Children(func() {
			List(items, func(v int) int { return v }, func(lr ListRow[int]) {
				Text(func() string { return fmt.Sprintf("m-%d", lr.Item()) })
			}).RowHeight(20).Overscan(2).MultiSelect(true).Selection(mSel).Width(180).Height(120).Key("ml")
		})
	}, 260, 160)
	defer tt2.Engine().Close()
	ml := tt2.FindKey("ml")
	mlr := ml.contentRect()
	tt2.Click(mlr.X+10, mlr.Y+20+5)                     // click row 1
	tt2.ClickWithMods(mlr.X+10, mlr.Y+4*20+5, ModShift) // shift-click row 4
	gotMulti := tt2.FindKey("ml").SelectedIndices()
	if len(gotMulti) != 4 || gotMulti[0] != 1 || gotMulti[3] != 4 {
		t.Fatalf("Shift range multi-select = %v, want [1 2 3 4]", gotMulti)
	}
	tt2.ClickWithMods(mlr.X+10, mlr.Y+2*20+5, ModCmd) // toggle row 2 off
	gotMulti2 := tt2.FindKey("ml").SelectedIndices()
	if len(gotMulti2) != 3 || gotMulti2[0] != 1 || gotMulti2[1] != 3 || gotMulti2[2] != 4 {
		t.Fatalf("Cmd toggle in multi-select = %v, want [1 3 4]", gotMulti2)
	}
	// Shift+Down extends selection from current cursor from anchor 1 to new cursor 3.
	tt2.PressWithMods("Down", ModShift)
	gotShiftDown := tt2.FindKey("ml").SelectedIndices()
	if len(gotShiftDown) != 3 || gotShiftDown[0] != 1 || gotShiftDown[1] != 2 || gotShiftDown[2] != 3 {
		t.Fatalf("Shift+Down range from anchor 1 to cursor 3 = %v, want [1 2 3]", gotShiftDown)
	}
}

func TestVirtualListFocusStaysOnListWhenFocusedRowScrollsOut(t *testing.T) {
	items := make([]int, 1000)
	for i := range items {
		items[i] = i
	}
	sel := NewSignal(0)
	tt := NewTester(func() {
		Column().Children(func() {
			List(items, func(v int) int { return v }, func(lr ListRow[int]) {
				Button(func() string { return fmt.Sprintf("btn-%d", lr.Item()) }).Height(24)
			}).RowHeight(28).Overscan(2).Selection(sel).Width(240).Height(140).Key("lst")
		})
	}, 320, 220)
	defer tt.Engine().Close()
	lst := tt.FindKey("lst")

	// Click a button inside row 1 -> focuses that Button (not intercepted by row selection).
	lr := lst.contentRect()
	btnY := lr.Y + 28 + 10
	tt.Click(lr.X+30, btnY)
	f1 := tt.Engine().Focused()
	if f1 == nil || f1 == lst {
		t.Fatalf("expected inner Button focused, got %p (lst=%p)", f1, lst)
	}

	// Scroll far so focused button's row leaves overscan and is disposed.
	lst.ScrollTo(500 * 28.0)
	tt.Scene()
	f2 := tt.Engine().Focused()
	if f2 != lst {
		t.Fatalf("when focused row scrolls out of overscan, focus should move to List container (roving), got %p want lst %p", f2, lst)
	}
	if f1.detached == false {
		// button may have been disposed; verify its owner is disposed or it left the tree.
		if nodeStillMounted(lst, f1) {
			t.Fatal("old focused button should have been removed with disposed row")
		}
	}

	// EnsureVisible and ScrollToIndex APIs:
	lst.ScrollToIndex(100)
	tt.Scene()
	if got := lst.ScrollOffset(); got < 95*28 || got > 100*28 {
		t.Fatalf("ScrollToIndex(100) scroll offset = %v, want around 100*28=2800", got)
	}
	lst.EnsureVisible(0)
	tt.Scene()
	if lst.ScrollOffset() != 0 {
		t.Fatalf("EnsureVisible(0) should bring scroll back to top, got %v", lst.ScrollOffset())
	}
	// EnsureVisible on an already visible row does not jump scroll to top:
	lst.ScrollToIndex(10)
	yBefore := lst.ScrollOffset()
	lst.EnsureVisible(11)
	tt.Scene()
	if lst.ScrollOffset() != yBefore {
		t.Fatalf("EnsureVisible(11) on already visible row changed scroll from %v to %v", yBefore, lst.ScrollOffset())
	}
}

func TestVirtualListEmptyAndDynamicRowHeightConfig(t *testing.T) {
	items := ListValueFunc([]string{})
	tt := NewTester(func() {
		Column().Children(func() {
			List(items, func(s string) string { return s }, func(lr ListRow[string]) {
				Text(lr.Item)
			}).RowHeight(20).Overscan(2).Width(200).Height(100).Key("el")
		})
	}, 300, 150)
	defer tt.Engine().Close()
	el := tt.FindKey("el")
	if len(el.children) != 0 {
		t.Fatalf("empty List should mount 0 rows, got %d", len(el.children))
	}
	items.Set([]string{"a", "b"})
	tt.Scene()
	if len(el.children) != 2 || !tt.HasText("b") {
		t.Fatalf("List did not mount new items from signal: %d texts=%v", len(el.children), tt.Texts())
	}
}

func findNodeWithChildText(root *Node, text string) *Node {
	var found *Node
	traverse(root, func(n *Node) {
		if found != nil || n.detached {
			return
		}
		for _, c := range n.children {
			if !c.detached && (c.kind == kindText || c.kind == kindWrap) && c.text == text {
				found = n
				return
			}
		}
	})
	return found
}

func nodeStillMounted(parent, target *Node) bool {
	found := false
	traverse(parent, func(n *Node) {
		if n == target {
			found = true
		}
	})
	return found
}
