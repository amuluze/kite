package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAnchorSelectionStylingAndAX(t *testing.T) {
	active := ui.NewSignal(1)
	type pick struct {
		index int
		label string
	}
	var picks []pick
	tt := ui.NewTester(func() {
		Anchor(AnchorOptions{
			Key:    "toc",
			Active: active,
			OnSelect: func(index int, item AnchorItem) {
				picks = append(picks, pick{index, item.Label})
			},
			Items: []AnchorItem{
				{Label: "Overview"},
				{Label: "Usage"},
				{Label: "Disabled", Disabled: true},
				{Label: "API"},
			},
		})
	}, 280, 260)
	defer tt.Engine().Close()

	if !tt.HasText("Overview") || !tt.HasText("Usage") || !tt.HasText("API") {
		t.Fatalf("anchor labels missing: %v", tt.Texts())
	}
	// Active item 1 shows filled marker and semibold weight; item 0 hollow.
	if op, ok := textOp(tt, "●"); !ok || op.X <= 0 {
		t.Fatalf("active marker ● missing: %+v", op)
	}
	if op, ok := textOp(tt, "○"); !ok || op.X <= 0 {
		t.Fatalf("inactive marker ○ missing: %+v", op)
	}
	usage, okUsage := textOp(tt, "Usage")
	overview, okOverview := textOp(tt, "Overview")
	if !okUsage || !okOverview || usage.FontWeight != ui.WeightSemibold || overview.FontWeight == ui.WeightSemibold {
		t.Fatalf("active weight mismatch: usage=%v overview=%v", usage.FontWeight, overview.FontWeight)
	}

	item1 := tt.FindKey("toc-item-1")
	if ax := axByTarget(t, tt, item1); ax.Role != ui.AXRoleLink || ax.Label != "Usage" || ax.Value != "current" || !ax.Enabled {
		t.Fatalf("active item AX = %+v", ax)
	}
	item0 := tt.FindKey("toc-item-0")
	if ax := axByTarget(t, tt, item0); ax.Value != "" {
		t.Fatalf("inactive entry should have empty AX value: %+v", ax)
	}
	disabled := tt.FindKey("toc-item-2")
	if ax := axByTarget(t, tt, disabled); ax.Enabled || ax.Role != ui.AXRoleLink {
		t.Fatalf("disabled entry AX = %+v", ax)
	}

	// Click selects and fires callback.
	tt.ClickKey("toc-item-0")
	if active.Peek() != 0 || len(picks) != 1 || picks[0] != (pick{0, "Overview"}) {
		t.Fatalf("click selection = active:%d picks:%v", active.Peek(), picks)
	}
	// Disabled item ignores click and AX press.
	tt.ClickKey("toc-item-2")
	tt.Engine().AccessibilityNodeAction(disabled, "press")
	if active.Peek() != 0 || len(picks) != 1 {
		t.Fatalf("disabled item changed selection: active=%d picks=%v", active.Peek(), picks)
	}

	// External signal update changes active marker/AX.
	active.Set(3)
	tt.Scene()
	if ax := axByTarget(t, tt, tt.FindKey("toc-item-3")); ax.Value != "current" {
		t.Fatalf("external active update not reflected in AX: %+v", ax)
	}

	// Keyboard roving: Tab focuses first enabled; Down moves to second;
	// Down skips disabled item 2 to item 3; Home/Up behave.
	tt.FindKey("toc-item-0").RequestFocus()
	tt.Press("Down")
	if tt.FocusedKey() != "toc-item-1" || active.Peek() != 1 {
		t.Fatalf("Down = focus:%q active:%d", tt.FocusedKey(), active.Peek())
	}
	tt.Press("Down")
	if tt.FocusedKey() != "toc-item-3" || active.Peek() != 3 {
		t.Fatalf("Down across disabled = focus:%q active:%d", tt.FocusedKey(), active.Peek())
	}
	tt.Press("Up")
	if tt.FocusedKey() != "toc-item-1" || active.Peek() != 1 {
		t.Fatalf("Up = focus:%q active:%d", tt.FocusedKey(), active.Peek())
	}
	tt.Press("Home")
	if tt.FocusedKey() != "toc-item-0" || active.Peek() != 0 {
		t.Fatalf("Home = focus:%q active:%d", tt.FocusedKey(), active.Peek())
	}
	tt.Press("End")
	if tt.FocusedKey() != "toc-item-3" || active.Peek() != 3 {
		t.Fatalf("End = focus:%q active:%d", tt.FocusedKey(), active.Peek())
	}
	before := len(picks)
	tt.Press("Up")
	tt.Press("Enter")
	if len(picks) < before+2 {
		t.Fatalf("keyboard selection should fire OnSelect: picks=%v", picks)
	}
}

func TestAnchorBoundsEmptyAndDisabled(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			Anchor(AnchorOptions{Key: "clamp-high", DefaultActive: 99, Items: []AnchorItem{{Label: "A"}, {Label: "B"}}})
			Anchor(AnchorOptions{Key: "clamp-low", DefaultActive: -4, Items: []AnchorItem{{Label: "C"}, {Label: "D"}}})
			Anchor(AnchorOptions{Key: "empty"})
			Anchor(AnchorOptions{
				Key:      "off",
				Disabled: true,
				OnSelect: func(int, AnchorItem) { t.Fatal("disabled anchor fired OnSelect") },
				Items:    []AnchorItem{{Label: "X"}, {Label: "Y"}},
			})
		})
	}, 280, 320)
	defer tt.Engine().Close()

	highA := axByTarget(t, tt, tt.FindKey("clamp-high-item-1"))
	if highA.Value != "current" {
		t.Fatalf("DefaultActive above range should clamp to last: %+v", highA)
	}
	lowA := axByTarget(t, tt, tt.FindKey("clamp-low-item-0"))
	if lowA.Value != "current" {
		t.Fatalf("DefaultActive below range should clamp to first: %+v", lowA)
	}
	if !tt.HasText("No entries") {
		t.Fatal("empty anchor should render placeholder text")
	}
	off := tt.FindKey("off-item-0")
	if ax := axByTarget(t, tt, off); ax.Enabled {
		t.Fatalf("disabled anchor item should be disabled in AX: %+v", ax)
	}
	tt.ClickKey("off-item-0")
	tt.Engine().AccessibilityNodeAction(off, "press")
	// Root disabled so Tab must not land on any item.
	tt.Press("Tab")
	if tt.FocusedKey() == "off-item-0" || tt.FocusedKey() == "off-item-1" {
		t.Fatalf("disabled anchor items should not be focusable: %q", tt.FocusedKey())
	}
}
