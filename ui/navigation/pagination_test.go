package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestPaginationNavigationBoundsAndBinding(t *testing.T) {
	var changes []int
	tt := ui.NewTester(func() {
		Pagination(PaginationOptions{
			Key:         "pg",
			TotalPages:  3,
			DefaultPage: 1,
			OnChange:    func(page int) { changes = append(changes, page) },
		})
	}, 520, 240)
	defer tt.Engine().Close()

	for _, want := range []string{"Previous", "1", "2", "3", "Next", "Page 1 of 3"} {
		if !tt.HasText(want) {
			t.Fatalf("pagination text %q missing: %v", want, tt.Texts())
		}
	}
	root := tt.FindKey("pg")
	rootAX := axByTarget(t, tt, root)
	if rootAX.Role != ui.AXRoleGroup || rootAX.Value != "Page 1 of 3" || rootAX.Label != "Pagination" {
		t.Fatalf("root AX = %+v", rootAX)
	}
	prev := tt.FindKey("pg-prev")
	next := tt.FindKey("pg-next")
	if ax := axByTarget(t, tt, prev); ax.Enabled {
		t.Fatalf("Previous must be disabled on first page: %+v", ax)
	}
	if ax := axByTarget(t, tt, next); !ax.Enabled {
		t.Fatalf("Next must be enabled on first page: %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("pg-page-1")); ax.Value != "current" {
		t.Fatalf("page 1 AX = %+v, want current", ax)
	}
	// Active page uses a heavier weight than inactive pages.
	op1, ok1 := textOp(tt, "1")
	op2, ok2 := textOp(tt, "2")
	if !ok1 || !ok2 || op1.FontWeight != ui.WeightSemibold || op2.FontWeight == ui.WeightSemibold {
		t.Fatalf("active page weight mismatch: page1=%v page2=%v", op1.FontWeight, op2.FontWeight)
	}

	tt.ClickKey("pg-prev")
	tt.Engine().AccessibilityNodeAction(prev, "press")
	if len(changes) != 0 {
		t.Fatalf("disabled Previous fired changes: %v", changes)
	}

	tt.ClickKey("pg-next")
	if len(changes) != 1 || changes[0] != 2 || !tt.HasText("Page 2 of 3") {
		t.Fatalf("Next: changes=%v texts=%v", changes, tt.Texts())
	}
	if ax := axByTarget(t, tt, tt.FindKey("pg-page-2")); ax.Value != "current" {
		t.Fatalf("page 2 AX after Next = %+v", ax)
	}
	tt.ClickKey("pg-page-3")
	if len(changes) != 2 || changes[1] != 3 || !tt.HasText("Page 3 of 3") {
		t.Fatalf("page 3 click: changes=%v", changes)
	}
	if ax := axByTarget(t, tt, next); ax.Enabled {
		t.Fatalf("Next must be disabled on last page: %+v", ax)
	}
	if ax := axByTarget(t, tt, prev); !ax.Enabled {
		t.Fatalf("Previous must be enabled on last page: %+v", ax)
	}
	tt.ClickKey("pg-next")
	tt.Engine().AccessibilityNodeAction(next, "press")
	if len(changes) != 2 || !tt.HasText("Page 3 of 3") {
		t.Fatalf("disabled Next reacted: changes=%v", changes)
	}
	tt.ClickKey("pg-page-1")
	if len(changes) != 3 || changes[2] != 1 || !tt.HasText("Page 1 of 3") {
		t.Fatalf("page 1 click: changes=%v", changes)
	}
}

func TestPaginationBoundSignalClampKeyboardAndDisabled(t *testing.T) {
	page := ui.NewSignal(0)
	var changes []int
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			Pagination(PaginationOptions{
				Key:        "bound",
				TotalPages: 4,
				Page:       page,
				OnChange:   func(p int) { changes = append(changes, p) },
			})
			Pagination(PaginationOptions{
				Key:        "zero",
				TotalPages: 0,
			})
			Pagination(PaginationOptions{
				Key:        "off",
				TotalPages: 3,
				Disabled:   true,
				OnChange:   func(int) { t.Fatal("disabled pagination fired OnChange") },
			})
		})
	}, 620, 320)
	defer tt.Engine().Close()

	if !tt.HasText("Page 1 of 4") {
		t.Fatalf("page 0 should clamp display to 1: %v", tt.Texts())
	}
	page.Set(99)
	tt.Scene()
	if !tt.HasText("Page 4 of 4") {
		t.Fatalf("page 99 should clamp display to 4: %v", tt.Texts())
	}
	if ax := axByTarget(t, tt, tt.FindKey("bound-next")); ax.Enabled {
		t.Fatalf("Next should be disabled at clamped last page: %+v", ax)
	}
	page.Set(-3)
	tt.Scene()
	if !tt.HasText("Page 1 of 4") {
		t.Fatalf("negative page should clamp display to 1 of 4: %v", tt.Texts())
	}

	// Keyboard: Tab from first focusable (Previous disabled at page 1) lands on page 1.
	tt.FindKey("bound-page-1").RequestFocus()
	tt.Press("Tab")
	if tt.FocusedKey() != "bound-page-2" {
		t.Fatalf("Tab from page1 = %q, want bound-page-2", tt.FocusedKey())
	}
	tt.Press("Enter")
	if len(changes) != 1 || changes[0] != 2 || !tt.HasText("Page 2 of 4") {
		t.Fatalf("Enter on page 2: changes=%v", changes)
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "bound-page-3" {
		t.Fatalf("Tab to page3 = %q", tt.FocusedKey())
	}
	tt.Press(" ")
	if len(changes) != 2 || changes[1] != 3 || !tt.HasText("Page 3 of 4") {
		t.Fatalf("Space on page 3: changes=%v", changes)
	}

	// TotalPages below 1 clamps to one page with both boundaries disabled.
	if !tt.HasText("Page 1 of 1") {
		t.Fatalf("zero total pages should render 1 of 1: %v", tt.Texts())
	}
	zeroRoot := tt.FindKey("zero")
	if ax := axByTarget(t, tt, zeroRoot); ax.Value != "Page 1 of 1" {
		t.Fatalf("zero total root AX = %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("zero-prev")); ax.Enabled {
		t.Fatalf("zero-total Previous should be disabled: %+v", ax)
	}
	if ax := axByTarget(t, tt, tt.FindKey("zero-next")); ax.Enabled {
		t.Fatalf("zero-total Next should be disabled: %+v", ax)
	}
	// Disabled pagination exposes Enabled=false and rejects clicks.
	offRoot := tt.FindKey("off")
	if ax := axByTarget(t, tt, offRoot); ax.Enabled {
		t.Fatalf("disabled pagination group AX = %+v", ax)
	}
	offPage2 := tt.FindKey("off-page-2")
	if ax := axByTarget(t, tt, offPage2); ax.Enabled {
		t.Fatalf("disabled page button AX = %+v", ax)
	}
	tt.ClickKey("off-page-2")
	tt.Engine().AccessibilityNodeAction(offPage2, "press")
}
