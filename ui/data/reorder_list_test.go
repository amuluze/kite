package data

import (
	"slices"
	"testing"

	"github.com/amuluze/kite/ui"
)

func testReorderItems() []ReorderItem {
	return []ReorderItem{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Bravo"},
		{ID: "c", Label: "Charlie"},
	}
}

func TestReorderListDragKeyboardAndAX(t *testing.T) {
	items := testReorderItems()
	order := ui.ListValueFunc([]string{"a", "b", "c"})
	var (
		root      *ui.Node
		callbacks [][]string
	)
	tt := ui.NewTester(func() {
		root = ReorderList(items, order, ReorderListOptions{
			OnReorder: func(next []string) {
				callbacks = append(callbacks, append([]string(nil), next...))
			},
		}).Width(320)
	}, 420, 260)
	defer tt.Engine().Close()
	tt.Scene()

	rowStep := ui.DefaultTheme.Metrics.RowHeight + ui.DefaultTheme.Metrics.SpaceXS
	testNear(t, "list width", root.Bounds().W, 320, 0.01)
	testNear(t, "list height", root.Bounds().H, 3*rowStep-ui.DefaultTheme.Metrics.SpaceXS, 0.01)
	if got := tt.Texts(); !slices.Equal(got, []string{"Alpha", "Bravo", "Charlie"}) {
		t.Fatalf("initial texts = %v", got)
	}
	if got := len(tt.FindAX(ui.AXRoleGroup, "Reorder list")); got != 1 {
		t.Fatalf("list group AX count = %d, want 1", got)
	}
	if got := len(tt.FindAX(ui.AXRoleRow, "")); got != 3 {
		t.Fatalf("item AX count = %d, want 3", got)
	}
	alphaAX := tt.FindAX(ui.AXRoleRow, "Alpha")
	if len(alphaAX) != 1 || alphaAX[0].Value != "1 of 3" || !alphaAX[0].Enabled || alphaAX[0].Hint == "" {
		t.Fatalf("Alpha AX = %+v", alphaAX)
	}
	bravoAX := tt.FindAX(ui.AXRoleRow, "Bravo")
	if len(bravoAX) != 1 || bravoAX[0].Value != "2 of 3" {
		t.Fatalf("Bravo AX = %+v", bravoAX)
	}
	if alphaAX[0].Bounds.Y >= bravoAX[0].Bounds.Y {
		t.Fatalf("Alpha should be above Bravo: %v vs %v", alphaAX[0].Bounds, bravoAX[0].Bounds)
	}

	// Keyboard: Tab focuses the first item; Down/Up move it by one slot.
	tt.Press("Tab")
	if got := tt.FocusedKey(); got != reorderListItemKey("a") {
		t.Fatalf("Tab focused %q, want Alpha item", got)
	}
	tt.Press("Down")
	if got := order.Peek(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("order after Down = %v, want [b a c]", got)
	}
	if len(callbacks) != 1 || !slices.Equal(callbacks[0], []string{"b", "a", "c"}) {
		t.Fatalf("callbacks after Down = %v", callbacks)
	}
	if got := tt.Texts(); !slices.Equal(got, []string{"Bravo", "Alpha", "Charlie"}) {
		t.Fatalf("texts after Down = %v", got)
	}
	if got := tt.FocusedKey(); got != reorderListItemKey("a") {
		t.Fatalf("focus after Down = %q, want Alpha item preserved", got)
	}
	if got := tt.FindAX(ui.AXRoleRow, "Alpha")[0].Value; got != "2 of 3" {
		t.Fatalf("Alpha AX position after Down = %q, want 2 of 3", got)
	}
	tt.Press("Up")
	if got := order.Peek(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("order after Up = %v, want [a b c]", got)
	}
	if len(callbacks) != 2 {
		t.Fatalf("callback count after Up = %d, want 2", len(callbacks))
	}
	// Up at the top boundary is consumed without a change or callback.
	tt.Press("Up")
	if got := order.Peek(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("top boundary Up changed order: %v", got)
	}
	if len(callbacks) != 2 {
		t.Fatalf("top boundary Up fired callback: %d", len(callbacks))
	}

	// AX increment/decrement map to Right/Left and reorder the focused item.
	eng := tt.Engine()
	target := tt.FindAX(ui.AXRoleRow, "Alpha")[0].Target()
	if !eng.AccessibilityNodeAction(target, "increment") {
		t.Fatal("AX increment on Alpha failed")
	}
	if got := order.Peek(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("order after AX increment = %v, want [b a c]", got)
	}
	if !eng.AccessibilityNodeAction(target, "decrement") {
		t.Fatal("AX decrement on Alpha failed")
	}
	if got := order.Peek(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("order after AX decrement = %v, want [a b c]", got)
	}

	// Pointer drag with capture reorders live: drag Alpha to Charlie's slot.
	alphaBounds := tt.FindAX(ui.AXRoleRow, "Alpha")[0].Bounds
	charlieBounds := tt.FindAX(ui.AXRoleRow, "Charlie")[0].Bounds
	ax, ay := rectCenter(alphaBounds)
	cx, cy := rectCenter(charlieBounds)
	tt.Drag(ax, ay, cx, cy)
	if eng.PointerCapture() != nil {
		t.Fatal("pointer capture leaked after list drag")
	}
	if got := order.Peek(); !slices.Equal(got, []string{"b", "c", "a"}) {
		t.Fatalf("order after drag = %v, want [b c a]", got)
	}
	if got := tt.Texts(); !slices.Equal(got, []string{"Bravo", "Charlie", "Alpha"}) {
		t.Fatalf("texts after drag = %v", got)
	}
	if got := tt.FindAX(ui.AXRoleRow, "Alpha")[0].Value; got != "3 of 3" {
		t.Fatalf("Alpha AX position after drag = %q, want 3 of 3", got)
	}

	// Drag Charlie (now second) up to the first slot.
	callbacksBefore := len(callbacks)
	charlieBounds = tt.FindAX(ui.AXRoleRow, "Charlie")[0].Bounds
	ax, ay = rectCenter(charlieBounds)
	tt.Drag(ax, ay, ax, root.Bounds().Y+5)
	if got := order.Peek(); !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Fatalf("order after upward drag = %v, want [c b a]", got)
	}
	if len(callbacks) != callbacksBefore+1 {
		t.Fatalf("callback count after upward drag = %d, want %d", len(callbacks), callbacksBefore+1)
	}

	// Boundary drags do not change order or fire callbacks.
	callbacksBefore = len(callbacks)
	firstBounds := tt.FindAX(ui.AXRoleRow, "Charlie")[0].Bounds
	ax, ay = rectCenter(firstBounds)
	tt.Drag(ax, ay, ax, ay-10)
	lastBounds := tt.FindAX(ui.AXRoleRow, "Alpha")[0].Bounds
	ax, ay = rectCenter(lastBounds)
	tt.Drag(ax, ay, ax, root.Bounds().Y+root.Bounds().H+30)
	if got := order.Peek(); !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Fatalf("boundary drags changed order: %v", got)
	}
	if len(callbacks) != callbacksBefore {
		t.Fatalf("boundary drags fired callback: %d vs %d", len(callbacks), callbacksBefore)
	}
	if eng.PointerCapture() != nil {
		t.Fatal("pointer capture leaked after boundary drags")
	}

	// Escape releases capture; stale pointer moves must not reorder afterwards.
	charlieBounds = tt.FindAX(ui.AXRoleRow, "Charlie")[0].Bounds
	ax, ay = rectCenter(charlieBounds)
	bravoBounds := tt.FindAX(ui.AXRoleRow, "Bravo")[0].Bounds
	bx, by := rectCenter(bravoBounds)
	eng.HandleMouseMove(ax, ay)
	eng.HandleMouseDown(ax, ay, 0)
	if eng.PointerCapture() != tt.FindAX(ui.AXRoleRow, "Charlie")[0].Target() {
		t.Fatal("list item did not capture pointer")
	}
	eng.HandleMouseMove(bx, by)
	tt.Scene()
	if got := order.Peek(); !slices.Equal(got, []string{"b", "c", "a"}) {
		t.Fatalf("live drag move order = %v, want [b c a]", got)
	}
	eng.HandleKey(ui.KeyEvent{Key: "Escape"})
	if eng.PointerCapture() != nil {
		t.Fatal("Escape did not release list item capture")
	}
	// Hovering over the dragged item without a press must not resize/reorder.
	cb := len(callbacks)
	charlieBounds = tt.FindAX(ui.AXRoleRow, "Charlie")[0].Bounds
	eng.HandleMouseMove(charlieBounds.X+charlieBounds.W/2, charlieBounds.Y+charlieBounds.H/2)
	tt.Scene()
	if got := order.Peek(); !slices.Equal(got, []string{"b", "c", "a"}) {
		t.Fatalf("stale hover changed order: %v", got)
	}
	if len(callbacks) != cb {
		t.Fatalf("stale hover fired callback: %d vs %d", len(callbacks), cb)
	}

	// External signal writes reorder layout without firing OnReorder.
	cb = len(callbacks)
	order.Set([]string{"a", "c", "b"})
	tt.Scene()
	if got := tt.Texts(); !slices.Equal(got, []string{"Alpha", "Charlie", "Bravo"}) {
		t.Fatalf("texts after external order = %v", got)
	}
	if got := tt.FindAX(ui.AXRoleRow, "Bravo")[0].Value; got != "3 of 3" {
		t.Fatalf("Bravo AX after external order = %q, want 3 of 3", got)
	}
	if len(callbacks) != cb {
		t.Fatalf("external order fired OnReorder: %d vs %d", len(callbacks), cb)
	}
}

func TestReorderListDisabled(t *testing.T) {
	items := testReorderItems()
	order := ui.ListValueFunc([]string{"a", "b", "c"})
	disabled := ui.NewSignal(true)
	count := 0
	tt := ui.NewTester(func() {
		ReorderList(items, order, ReorderListOptions{
			Disabled:  disabled,
			OnReorder: func([]string) { count++ },
		}).Width(320)
	}, 420, 260)
	defer tt.Engine().Close()
	tt.Scene()

	tt.Press("Tab")
	if got := tt.FocusedKey(); got != "" {
		t.Fatalf("disabled ReorderList focused %q", got)
	}
	alphaAX := tt.FindAX(ui.AXRoleRow, "Alpha")
	if len(alphaAX) != 1 || alphaAX[0].Enabled {
		t.Fatalf("disabled Alpha AX = %+v, want Enabled false", alphaAX)
	}
	if tt.Engine().AccessibilityNodeAction(alphaAX[0].Target(), "increment") {
		t.Fatal("disabled list row accepted AX increment")
	}
	charlieAX := tt.FindAX(ui.AXRoleRow, "Charlie")
	ax, ay := rectCenter(alphaAX[0].Bounds)
	cx, cy := rectCenter(charlieAX[0].Bounds)
	tt.Drag(ax, ay, cx, cy)
	if tt.Engine().PointerCapture() != nil {
		t.Fatal("disabled ReorderList captured pointer")
	}
	if got := order.Peek(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("disabled drag changed order: %v", got)
	}
	if count != 0 {
		t.Fatalf("disabled drag fired OnReorder %d times", count)
	}
	tt.Press("Down")
	if got := order.Peek(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("disabled key changed order: %v", got)
	}

	disabled.Set(false)
	tt.Scene()
	tt.Press("Tab")
	if got := tt.FocusedKey(); got != reorderListItemKey("a") {
		t.Fatalf("re-enabled Tab focused %q", got)
	}
	tt.Press("Down")
	if got := order.Peek(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("re-enabled Down order = %v, want [b a c]", got)
	}
	if count != 1 {
		t.Fatalf("re-enabled callback count = %d, want 1", count)
	}

	// Disabling mid-drag releases capture and blocks the remaining move.
	alphaAX = tt.FindAX(ui.AXRoleRow, "Alpha")
	ax, ay = rectCenter(alphaAX[0].Bounds)
	eng := tt.Engine()
	eng.HandleMouseMove(ax, ay)
	eng.HandleMouseDown(ax, ay, 0)
	if eng.PointerCapture() != alphaAX[0].Target() {
		t.Fatal("re-enabled list row did not capture pointer")
	}
	disabled.Set(true)
	tt.Scene()
	if eng.PointerCapture() != nil {
		t.Fatal("disabling mid-drag did not release capture")
	}
	eng.HandleMouseMove(ax, rootTopY(tt))
	tt.Scene()
	if got := order.Peek(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("move after mid-drag disable changed order: %v", got)
	}
}

func rootTopY(tt *ui.Tester) float64 {
	// Pointer y inside the top row; any in-bounds position works after disable.
	return tt.FindAX(ui.AXRoleRow, "Bravo")[0].Bounds.Y + 5
}

func TestReorderListValidationSanitizeAndNilOrder(t *testing.T) {
	// Duplicate and empty IDs fail fast.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("duplicate ReorderItem IDs should panic")
			}
		}()
		ReorderList([]ReorderItem{{ID: "a"}, {ID: "a"}}, nil)
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("empty ReorderItem ID should panic")
			}
		}()
		ReorderList([]ReorderItem{{ID: ""}}, nil)
	}()

	// Unknown and duplicate order IDs are filtered; missing catalog items are
	// appended in catalog order, and a reorder writes the normalized order back.
	items := []ReorderItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Bravo"}}
	order := ui.ListValueFunc([]string{"ghost", "a", "a"})
	var got []string
	var last []string
	tt := ui.NewTester(func() {
		ReorderList(items, order, ReorderListOptions{
			OnReorder: func(next []string) {
				got = append([]string(nil), next...)
			},
		}).Width(220)
	}, 300, 160)
	defer tt.Engine().Close()
	tt.Scene()
	if texts := tt.Texts(); !slices.Equal(texts, []string{"Alpha", "Bravo"}) {
		t.Fatalf("sanitized texts = %v", texts)
	}
	if rows := tt.FindAX(ui.AXRoleRow, ""); len(rows) != 2 {
		t.Fatalf("sanitized row count = %d, want 2", len(rows))
	}
	tt.Press("Tab")
	tt.Press("Down")
	if !slices.Equal(order.Peek(), []string{"b", "a"}) || !slices.Equal(got, []string{"b", "a"}) {
		t.Fatalf("normalized order = %v, callback = %v, want [b a]", order.Peek(), got)
	}
	last = append(last, got...)
	_ = last

	// Nil order uses internal state but still reports changes through OnReorder.
	var nilOrderCallback []string
	tt2 := ui.NewTester(func() {
		ReorderList(testReorderItems(), nil, ReorderListOptions{
			OnReorder: func(next []string) {
				nilOrderCallback = append([]string(nil), next...)
			},
		}).Width(260)
	}, 340, 220)
	defer tt2.Engine().Close()
	tt2.Scene()
	tt2.Press("Tab")
	tt2.Press("Down")
	if !slices.Equal(nilOrderCallback, []string{"b", "a", "c"}) {
		t.Fatalf("nil order callback = %v, want [b a c]", nilOrderCallback)
	}
	if texts := tt2.Texts(); !slices.Equal(texts, []string{"Bravo", "Alpha", "Charlie"}) {
		t.Fatalf("nil order texts after reorder = %v", texts)
	}
}

func TestReorderListEmptySingleAndCustomRowHeight(t *testing.T) {
	// Empty list renders nothing and accepts input without panicking.
	tt := ui.NewTester(func() {
		ReorderList(nil, nil)
	}, 300, 160)
	defer tt.Engine().Close()
	tt.Scene()
	if rows := tt.FindAX(ui.AXRoleRow, ""); len(rows) != 0 {
		t.Fatalf("empty list AX rows = %d", len(rows))
	}
	tt.Press("Tab")
	tt.Press("Down")
	if tt.FocusedKey() != "" {
		t.Fatalf("empty list focused %q", tt.FocusedKey())
	}

	// Single item: boundaries are no-ops and AX reports 1 of 1.
	oneOrder := ui.ListValueFunc([]string{"only"})
	callbacks := 0
	var oneRoot *ui.Node
	tt2 := ui.NewTester(func() {
		oneRoot = ReorderList([]ReorderItem{{ID: "only", Label: "Only"}}, oneOrder, ReorderListOptions{
			RowHeight: 24,
			OnReorder: func([]string) { callbacks++ },
		}).Width(180)
	}, 260, 180)
	defer tt2.Engine().Close()
	tt2.Scene()
	testNear(t, "single item root height", oneRoot.Bounds().H, 24, 0.01)
	tt2.Press("Tab")
	if got := tt2.FocusedKey(); got != reorderListItemKey("only") {
		t.Fatalf("single item Tab focused %q", got)
	}
	ax := tt2.FindAX(ui.AXRoleRow, "Only")
	if len(ax) != 1 || ax[0].Value != "1 of 1" {
		t.Fatalf("single item AX = %+v", ax)
	}
	axX, axY := rectCenter(ax[0].Bounds)
	tt2.Drag(axX, axY, axX, axY-20)
	tt2.Press("Down")
	tt2.Press("Up")
	if callbacks != 0 || !slices.Equal(oneOrder.Peek(), []string{"only"}) {
		t.Fatalf("single item boundaries changed: callbacks=%d order=%v", callbacks, oneOrder.Peek())
	}
}
