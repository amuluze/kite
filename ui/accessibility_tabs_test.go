package ui

import (
	"testing"
)

func TestAccessibilityTabsSnapshotAndTabActions(t *testing.T) {
	sel := NewSignal("B")
	var tabsNode *Node
	tt := NewTester(func() {
		tabsNode = Tabs([]string{"A", "B", "C"}, sel).Width(360).Height(34)
	}, 400, 100)
	defer tt.Engine().Close()
	tt.Scene()
	e := tt.Engine()

	snap := e.AccessibilitySnapshot()
	groupIdx := -1
	var tabIndices []int
	for i, a := range snap {
		if a.Role == AXRoleTabGroup && groupIdx == -1 {
			groupIdx = i
		}
		if a.Role == AXRoleTab {
			tabIndices = append(tabIndices, i)
		}
	}
	if groupIdx < 0 || len(tabIndices) != 3 {
		t.Fatalf("expected 1 AXTabGroup and 3 AXTab items, got group=%d tabs=%d", groupIdx, len(tabIndices))
	}
	labels := []string{"A", "B", "C"}
	for k, idx := range tabIndices {
		a := snap[idx]
		if a.Label != labels[k] {
			t.Fatalf("AXTab[%d] label = %q, want %q", k, a.Label, labels[k])
		}
		if a.PosInSet != k+1 || a.SetSize != 3 {
			t.Fatalf("AXTab[%d] PosInSet/SetSize = %d/%d, want %d/3", k, a.PosInSet, a.SetSize, k+1)
		}
		wantSel := k == 1 // initial selected is "B" (index 1)
		if a.Selected != wantSel {
			t.Fatalf("AXTab[%d] Selected = %v, want %v", k, a.Selected, wantSel)
		}
		if a.Target() != tabsNode || a.Bounds.W <= 0 || a.Bounds.H <= 0 {
			t.Fatalf("AXTab[%d] target/bounds invalid: target=%p bounds=%+v", k, a.Target(), a.Bounds)
		}
	}

	// Press tab 2 ("C") via index-based AccessibilityAction routes to exact tab.
	if !e.AccessibilityAction(tabIndices[2], "press") {
		t.Fatal("AccessibilityAction press on AXTab[2] returned false")
	}
	if sel.Peek() != "C" {
		t.Fatalf("selected signal after pressing tab 2 = %q, want C", sel.Peek())
	}
	snap2 := e.AccessibilitySnapshot()
	for k, idx := range tabIndices {
		if snap2[idx].Selected != (k == 2) {
			t.Fatalf("after pressing C, AXTab[%d] Selected = %v, want %v", k, snap2[idx].Selected, k == 2)
		}
	}

	// Focus on a tab item focuses the Tabs group.
	if !e.AccessibilityAction(tabIndices[0], "focus") || e.Focused() != tabsNode {
		t.Fatalf("AccessibilityAction focus on AXTab did not focus Tabs group: focused=%v", e.Focused())
	}

	// Disabled Tabs rejects per-tab press without changing selection.
	tabsNode.Disabled(true)
	selBefore := sel.Peek()
	if e.AccessibilityAction(tabIndices[1], "press") {
		t.Fatal("disabled Tabs accepted AXTab press")
	}
	if sel.Peek() != selBefore {
		t.Fatal("disabled Tabs AXTab press mutated selected signal")
	}
	tabsNode.Disabled(false)

	// Out-of-range snapshot index safely returns false.
	if e.AccessibilityAction(-1, "press") || e.AccessibilityAction(len(snap2)+100, "press") {
		t.Fatal("out-of-range AccessibilityAction index must return false")
	}
}
