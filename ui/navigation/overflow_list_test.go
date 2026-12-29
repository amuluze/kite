package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestOverflowListVisibleOverflowMenuAndSelection(t *testing.T) {
	var selected []int
	tt := ui.NewTester(func() {
		OverflowList(OverflowListOptions{
			Key:        "ov",
			MaxVisible: 2,
			OnSelect: func(index int, _ OverflowListItem) {
				selected = append(selected, index)
			},
			Items: []OverflowListItem{
				{Label: "One"},
				{Label: "Two"},
				{Label: "Three"},
				{Label: "Four"},
				{Label: "Five"},
			},
		})
	}, 520, 360)
	defer tt.Engine().Close()

	for _, want := range []string{"One", "Two", "+3"} {
		if !tt.HasText(want) {
			t.Fatalf("inline overflow list text %q missing: %v", want, tt.Texts())
		}
	}
	for _, hidden := range []string{"Three", "Four", "Five"} {
		if tt.HasText(hidden) {
			t.Fatalf("overflow item %q must stay collapsed initially: %v", hidden, tt.Texts())
		}
	}
	if tt.FindKey("ov-item-2") != nil {
		t.Fatal("item beyond MaxVisible should not be inline")
	}
	more := tt.FindKey("ov-more")
	moreAX := axByTarget(t, tt, more)
	if moreAX.Label != "3 more items" || moreAX.Value != "collapsed" || !moreAX.Enabled || moreAX.Role != ui.AXRoleButton {
		t.Fatalf("overflow button AX = %+v", moreAX)
	}

	// Inline items keep their original indices and are clickable.
	tt.ClickKey("ov-item-1")
	if len(selected) != 1 || selected[0] != 1 {
		t.Fatalf("inline item click = %v, want [1]", selected)
	}

	// Open the overflow menu; every remaining item is present and keyed by
	// its original index. Clicking one selects it and closes the popover.
	tt.ClickKey("ov-more")
	if ax := axByTarget(t, tt, more); ax.Value != "expanded" {
		t.Fatalf("expanded overflow AX value = %q", ax.Value)
	}
	for _, want := range []string{"Three", "Four", "Five"} {
		if !tt.HasText(want) {
			t.Fatalf("overflow menu text %q missing: %v", want, tt.Texts())
		}
	}
	for i := 2; i < 5; i++ {
		if tt.FindKey(indexedKey("ov", "overflow", i)) == nil {
			t.Fatalf("overflow entry %d missing from popover", i)
		}
	}
	tt.ClickKey("ov-overflow-3")
	if len(selected) != 2 || selected[1] != 3 {
		t.Fatalf("overflow click = %v, want [1 3]", selected)
	}
	if tt.FindKey("ov-overflow-3") != nil || tt.FindKey("ov-overflow-4") != nil {
		t.Fatal("selecting an overflow item must close the popover")
	}
	if ax := axByTarget(t, tt, more); ax.Value != "collapsed" {
		t.Fatalf("closed overflow AX value = %q, want collapsed", ax.Value)
	}
	// Underlying clicks are not swallowed after the menu closes.
	tt.ClickKey("ov-item-0")
	if len(selected) != 3 || selected[2] != 0 {
		t.Fatalf("inline click after popover = %v, want [1 3 0]", selected)
	}

	// Escape closes the menu and returns to inline content.
	tt.ClickKey("ov-more")
	if tt.FindKey("ov-overflow-4") == nil {
		t.Fatal("popover did not reopen")
	}
	tt.FindKey("ov-more").RequestFocus()
	tt.Press("Escape")
	if tt.FindKey("ov-overflow-4") != nil || tt.HasText("Five") {
		t.Fatalf("Escape should close overflow popover: %v", tt.Texts())
	}
	// Keyboard activation on inline item and overflow toggle.
	tt.ClickKey("ov-item-0")
	if len(selected) != 4 || selected[3] != 0 {
		t.Fatalf("inline click after close = %v", selected)
	}
	tt.Press(" ")
	if len(selected) != 5 || selected[4] != 0 {
		t.Fatalf("Space activation failed after popover close: %v", selected)
	}
	tt.FindKey("ov-more").RequestFocus()
	tt.Press("Enter")
	if tt.FindKey("ov-overflow-2") == nil {
		t.Fatal("Enter on overflow button should open the menu")
	}
	// An outside click closes the non-modal popover and still reaches the
	// underlying inline item (no swallowed clicks).
	tt.ClickKey("ov-item-1")
	if len(selected) != 6 || selected[4] != 0 || selected[5] != 1 {
		t.Fatalf("outside press under open popover = %v, want click on item 1", selected)
	}
	if tt.FindKey("ov-overflow-2") != nil {
		t.Fatal("outside press should close the overflow popover")
	}
}

func TestOverflowListDisabledItemAndModelBounds(t *testing.T) {
	var selected []int
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			OverflowList(OverflowListOptions{
				Key:        "dis",
				MaxVisible: 1,
				OnSelect:   func(index int, _ OverflowListItem) { selected = append(selected, index) },
				Items: []OverflowListItem{
					{Label: "Visible", Disabled: true},
					{Label: "Locked", Disabled: true},
					{Label: "Open"},
				},
			})
			OverflowList(OverflowListOptions{
				Key:        "all",
				MaxVisible: 5,
				Items:      []OverflowListItem{{Label: "A1"}, {Label: "A2"}, {Label: "A3"}},
			})
			OverflowList(OverflowListOptions{
				Key:        "unbounded",
				MaxVisible: 0,
				Items:      []OverflowListItem{{Label: "B1"}, {Label: "B2"}, {Label: "B3"}},
			})
			OverflowList(OverflowListOptions{
				Key:        "off",
				Disabled:   true,
				MaxVisible: 1,
				OnSelect:   func(int, OverflowListItem) { t.Fatal("disabled overflow list fired OnSelect") },
				Items:      []OverflowListItem{{Label: "C1"}, {Label: "C2"}},
			})
		})
	}, 620, 420)
	defer tt.Engine().Close()

	visibleDisabled := tt.FindKey("dis-item-0")
	if ax := axByTarget(t, tt, visibleDisabled); ax.Enabled {
		t.Fatalf("disabled inline item AX = %+v", ax)
	}
	tt.ClickKey("dis-item-0")
	if len(selected) != 0 {
		t.Fatalf("disabled inline item clicked: %v", selected)
	}
	tt.ClickKey("dis-more")
	if tt.FindKey("dis-overflow-1") == nil || tt.FindKey("dis-overflow-2") == nil {
		t.Fatal("overflow entries missing when max visible=1")
	}
	locked := tt.FindKey("dis-overflow-1")
	if ax := axByTarget(t, tt, locked); ax.Enabled {
		t.Fatalf("disabled overflow entry AX = %+v", ax)
	}
	tt.ClickKey("dis-overflow-1")
	tt.Engine().AccessibilityNodeAction(locked, "press")
	if len(selected) != 0 {
		t.Fatalf("disabled overflow entry selected: %v", selected)
	}
	tt.ClickKey("dis-overflow-2")
	if len(selected) != 1 || selected[0] != 2 {
		t.Fatalf("enabled overflow entry selection = %v, want [2]", selected)
	}

	if tt.FindKey("all-more") != nil {
		t.Fatal("MaxVisible >= item count should render no overflow button")
	}
	if tt.FindKey("unbounded-more") != nil {
		t.Fatal("MaxVisible <= 0 should render all items without overflow button")
	}
	for _, want := range []string{"A1", "A2", "A3", "B1", "B2", "B3"} {
		if !tt.HasText(want) {
			t.Fatalf("model bound item %q missing: %v", want, tt.Texts())
		}
	}
	offItem := tt.FindKey("off-item-0")
	if ax := axByTarget(t, tt, offItem); ax.Enabled {
		t.Fatalf("disabled overflow item AX = %+v", ax)
	}
	offMore := tt.FindKey("off-more")
	if ax := axByTarget(t, tt, offMore); ax.Enabled {
		t.Fatalf("disabled overflow button AX = %+v", ax)
	}
	tt.ClickKey("off-more")
	if tt.FindKey("off-overflow-1") != nil {
		t.Fatal("disabled overflow button must not open popover")
	}
	if ax := axByTarget(t, tt, tt.FindKey("off")); ax.Enabled {
		t.Fatalf("disabled overflow root AX = %+v", ax)
	}
}
