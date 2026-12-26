package ui

import "testing"

func TestAccessibilityFocusAction(t *testing.T) {
	var btn, ti, listNode *Node
	tt := NewTester(func() {
		Column().Gap(4).Children(func() {
			btn = Button("FocusMe").Key("ax-focus-btn")
			ti = TextInput(NewSignal("hello")).Width(160)
			listNode = List([]string{"r0", "r1"}, func(s string) string { return s }, func(r ListRow[string]) {
				Text(r.Item())
			}).Height(80).Width(200)
			Column().Role(AXRoleGroup).AccessibilityLabel("PlainGroup").Width(80).Height(20)
		})
	}, 300, 300)
	defer tt.Engine().Close()
	tt.Scene()
	e := tt.Engine()

	if !e.AccessibilityNodeAction(btn, "focus") || e.Focused() != btn {
		t.Fatalf("focus action on Button failed: focused=%v want btn", e.Focused())
	}

	snap := e.AccessibilitySnapshot()
	var rowTarget *Node
	var groupTarget *Node
	for i := range snap {
		if snap[i].Role == AXRoleRow && rowTarget == nil {
			rowTarget = snap[i].Target()
		}
		if snap[i].Role == AXRoleGroup && snap[i].Label == "PlainGroup" {
			groupTarget = snap[i].Target()
		}
	}
	if rowTarget == nil {
		t.Fatal("expected an AXRoleRow in AccessibilitySnapshot")
	}
	if !e.AccessibilityNodeAction(rowTarget, "focus") || e.Focused() != listNode {
		t.Fatalf("focus on virtual row should focus inner List: got %v want %v", e.Focused(), listNode)
	}
	if groupTarget == nil {
		t.Fatal("expected PlainGroup in snapshot")
	}
	if e.AccessibilityNodeAction(groupTarget, "focus") {
		t.Fatal("focus on non-focusable explicit group must return false")
	}
	if e.Focused() != listNode {
		t.Fatal("rejected focus action must leave prior focus unchanged")
	}

	btn.Disabled(true)
	if e.AccessibilityNodeAction(btn, "focus") {
		t.Fatal("disabled button must reject focus action")
	}
	btn.Disabled(false)
	if e.AccessibilityNodeAction(nil, "focus") {
		t.Fatal("nil target must reject focus action")
	}
	other := NewEngine(func() {}, 100, 100)
	defer other.Close()
	if other.AccessibilityNodeAction(btn, "focus") {
		t.Fatal("foreign engine must reject focus action")
	}
	if !e.AccessibilityNodeAction(ti, "focus") || e.Focused() != ti {
		t.Fatalf("focus action on TextInput failed: focused=%v", e.Focused())
	}
}
