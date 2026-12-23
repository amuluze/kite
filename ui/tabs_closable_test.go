package ui

import "testing"

func TestTabsSetOptionsDynamicAndSelectedSync(t *testing.T) {
	sel := NewSignal("Beta")
	tt := NewTester(func() {
		Tabs([]string{"Alpha", "Beta", "Gamma"}, sel).Key("t").Width(180)
	}, 260, 60)
	tabs := tt.FindKey("t")
	tt.Scene()
	if tabs.selectedIndex != 1 {
		t.Fatalf("initial selectedIndex = %d, want 1", tabs.selectedIndex)
	}

	in := []string{"One", "Two"}
	tabs.SetOptions(in)
	in[0] = "MUTATED"
	if tabs.options[0] != "One" || len(tabs.options) != 2 {
		t.Fatalf("SetOptions did not copy options: %v", tabs.options)
	}
	// Unmatched selected falls back to display index 0 without rewriting signal.
	if tabs.selectedIndex != 0 || sel.Peek() != "Beta" {
		t.Fatalf("unmatched selected after SetOptions: index=%d sig=%q", tabs.selectedIndex, sel.Peek())
	}
	tabs.SetOptions([]string{"Zero", "Beta"})
	if tabs.selectedIndex != 1 {
		t.Fatalf("SetOptions with matching label selectedIndex = %d, want 1", tabs.selectedIndex)
	}
	// Unbound Tabs (value nil) clamps selectedIndex into valid range and clears to -1 for empty.
	u := Tabs([]string{"A", "B"}, nil)
	u.selectedIndex = 1
	u.SetOptions([]string{"Only"})
	if u.selectedIndex != 0 {
		t.Fatalf("unbound SetOptions clamp = %d, want 0", u.selectedIndex)
	}
	u.SetOptions(nil)
	if u.selectedIndex != -1 {
		t.Fatalf("empty SetOptions selectedIndex = %d, want -1", u.selectedIndex)
	}
	Text("x").SetOptions([]string{"y"}).Closable(func(string, int) {})
}

func TestTabsCloseButtonClickSelectionIsolationAndCrossIcon(t *testing.T) {
	labels := []string{"One", "Two", "Three"}
	sel := NewSignal("One")
	var closedLabels []string
	var closedIdx []int
	var tabsRef *Node

	tt := NewTester(func() {
		tabsRef = Tabs(labels, sel).Key("t").Width(400).Pad(0).Closable(func(label string, idx int) {
			closedLabels = append(closedLabels, label)
			closedIdx = append(closedIdx, idx)
			// Owner of options updates state and syncs node via SetOptions.
			next := append(append([]string(nil), labels[:idx]...), labels[idx+1:]...)
			labels = next
			tabsRef.SetOptions(next)
		})
	}, 460, 80)
	tabs := tt.FindKey("t")
	tt.Scene()
	eng := tt.Engine()

	// Cross (X) icon drawn as 2 diagonal OpLines per visible tab.
	diagonals := 0
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpLine && op.X2 != op.X && op.Y2 != op.Y {
			diagonals++
		}
	}
	if diagonals != 2*len(labels) {
		t.Fatalf("expected %d diagonal cross lines for 3 tabs, got %d", 2*len(labels), diagonals)
	}

	// Click close button on tab index 2 ("Three") while tab 0 ("One") is selected.
	rects := eng.tabItemRects(tabs)
	box2 := tabCloseBox(rects[2])
	tt.Click(box2.X+box2.W/2, box2.Y+box2.H/2)

	if len(closedLabels) != 1 || closedLabels[0] != "Three" || closedIdx[0] != 2 {
		t.Fatalf("close callback got labels=%v idx=%v, want [Three] [2]", closedLabels, closedIdx)
	}
	if len(tabs.options) != 2 || sel.Peek() != "One" || tabs.selectedIndex != 0 {
		t.Fatalf("close button side effects wrong: options=%v sel=%q idx=%d", tabs.options, sel.Peek(), tabs.selectedIndex)
	}

	// Clicking tab label body still selects tab normally.
	rects = eng.tabItemRects(tabs)
	r0 := rects[0]
	tt.Click(r0.X+10, r0.Y+r0.H/2)
	if sel.Peek() != "One" {
		t.Fatalf("clicking tab body after SetOptions = %q, want One", sel.Peek())
	}

	// Disable Closable via nil callback removes cross icons.
	diagonalsBefore := diagonals
	tabs.Closable(nil)
	diagonals = 0
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpLine && op.X2 != op.X && op.Y2 != op.Y {
			diagonals++
		}
	}
	if diagonals != 0 || tabs.tabsClosable {
		t.Fatalf("Closable(nil) did not remove close buttons: diagonals %d -> %d", diagonalsBefore, diagonals)
	}
}

func TestTabsCloseReleaseOutsideKeyboardRepeatDisabledAndDetach(t *testing.T) {
	labels := []string{"A", "B", "C"}
	sel := NewSignal("A")
	count := 0
	lastIdx := -1
	showFlag := NewSignal(true)
	tt := NewTester(func() {
		Show(showFlag, func() {
			Tabs(labels, sel).Key("ct").Width(400).Pad(0).Closable(func(label string, idx int) {
				count++
				lastIdx = idx
			})
		})
	}, 460, 80)
	tabs := tt.FindKey("ct")
	eng := tt.Engine()
	tt.Scene()

	rects := eng.tabItemRects(tabs)
	b0 := tabCloseBox(rects[0])
	b2 := tabCloseBox(rects[2])
	cx0, cy0 := b0.X+b0.W/2, b0.Y+b0.H/2

	// Press close 0, release outside -> no call.
	eng.HandleMouseDown(cx0, cy0, 0)
	eng.HandleMouseMove(b0.X-80, cy0)
	eng.HandleMouseUp(b0.X-80, cy0, 0)
	// Press close 0, release on close 2 -> no call.
	eng.HandleMouseDown(cx0, cy0, 0)
	eng.HandleMouseUp(b2.X+b2.W/2, b2.Y+b2.H/2, 0)
	if count != 0 {
		t.Fatalf("cancelled close press fired %d times, want 0", count)
	}
	if tabs.tabCloseDownIdx != -1 || eng.dragTabClose != nil {
		t.Fatal("tabCloseDownIdx or dragTabClose not reset after cancel")
	}

	// Press close 0, remove Show branch before release -> no call and drag cleared.
	eng.HandleMouseDown(cx0, cy0, 0)
	showFlag.Set(false)
	tt.Scene()
	eng.HandleMouseUp(cx0, cy0, 0)
	if count != 0 {
		t.Fatalf("closing branch mid close-press fired callback: %d", count)
	}

	// Re-show, focus via Tab, keyboard Delete triggers close for selected tab but ignores repeat.
	showFlag.Set(true)
	tabs = tt.FindKey("ct") // re-query live node rebuilt by Show
	tt.Scene()
	tt.Press("Tab")
	if tt.FocusedKey() != "ct" {
		t.Fatalf("Tab did not focus Tabs, got %q", tt.FocusedKey())
	}
	eng.HandleKey(KeyEvent{Key: "Delete", Repeat: true})
	if count != 0 {
		t.Fatal("repeated Delete key must not close tabs")
	}
	eng.HandleKey(KeyEvent{Key: "Backspace"})
	if count != 1 || lastIdx != 0 {
		t.Fatalf("Backspace on selected tab = count %d idx %d, want 1 and 0", count, lastIdx)
	}

	// Disabled Tabs ignores close button and Delete key.
	tabs.Disabled(true)
	eng.HandleKey(KeyEvent{Key: "Delete"})
	// Click at close box also ignored (disabled skipped by hitTest).
	rects = eng.tabItemRects(tabs)
	b0 = tabCloseBox(rects[0])
	tt.Click(b0.X+b0.W/2, b0.Y+b0.H/2)
	if count != 1 {
		t.Fatalf("disabled Tabs processed close: count=%d", count)
	}
}
