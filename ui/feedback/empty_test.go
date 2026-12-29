package feedback

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestEmptyNormalActionKeyboardAndAX(t *testing.T) {
	clicks := 0
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Empty(EmptyOptions{
			Title:       "No items",
			Description: "Add your first item to get started.",
			ActionLabel: "New item",
			OnAction:    func() { clicks++ },
		})
	}, 420, 280)
	b := requireBounds(t, node)
	if b.W <= 100 {
		t.Fatalf("empty state should fill available width, got %+v", b)
	}
	if !tt.HasTextContaining("No items") || !tt.HasTextContaining("Add your first item") {
		t.Fatalf("missing empty title/description, texts=%v", tt.Texts())
	}

	axTitles := tt.FindAX(ui.AXRoleStaticText, "No items")
	if len(axTitles) != 1 {
		t.Fatalf("expected empty title AX static text, got %+v", axTitles)
	}
	axButtons := tt.FindAX(ui.AXRoleButton, "New item")
	if len(axButtons) != 1 || !axButtons[0].Enabled {
		t.Fatalf("expected enabled action button AX node, got %+v", axButtons)
	}

	btn := tt.FindText("New item")
	if btn == nil {
		t.Fatal("action button not found by text")
	}
	tt.Press("Tab")
	if tt.Engine().Focused() != btn {
		t.Fatal("Tab should focus the empty state action button")
	}
	tt.Press("Enter")
	if clicks != 1 {
		t.Fatalf("Enter on focused action should invoke OnAction, clicks=%d", clicks)
	}
	if !tt.ClickText("New item") || clicks != 2 {
		t.Fatalf("click action failed, clicks=%d", clicks)
	}
}

func TestEmptyDisabledAndNoFakeAction(t *testing.T) {
	t.Run("disabled action", func(t *testing.T) {
		clicks := 0
		var node *ui.Node
		tt := ui.NewTester(func() {
			node = Empty(EmptyOptions{
				Title:       "Unavailable",
				ActionLabel: "Retry",
				OnAction:    func() { clicks++ },
				Disabled:    true,
			})
		}, 320, 200)
		requireBounds(t, node)
		axButtons := tt.FindAX(ui.AXRoleButton, "Retry")
		if len(axButtons) != 1 || axButtons[0].Enabled {
			t.Fatalf("disabled empty action should be disabled in AX, got %+v", axButtons)
		}
		tt.Press("Tab")
		if tt.Engine().Focused() != nil {
			t.Fatal("disabled empty action must not enter Tab focus chain")
		}
		tt.Press("Enter")
		ab := axButtons[0].Bounds
		tt.Click(ab.X+ab.W/2, ab.Y+ab.H/2)
		if clicks != 0 {
			t.Fatalf("disabled empty action was invoked %d times", clicks)
		}
	})

	t.Run("label without handler", func(t *testing.T) {
		tt := ui.NewTester(func() {
			Empty(EmptyOptions{Title: "Nothing", ActionLabel: "Retry"})
		}, 300, 160)
		if len(tt.FindAX(ui.AXRoleButton, "")) != 0 {
			t.Fatal("ActionLabel without OnAction must not render a fake button")
		}
		if tt.HasText("Retry") {
			t.Fatal("ActionLabel without OnAction must not render button text")
		}
	})

	t.Run("handler without label", func(t *testing.T) {
		tt := ui.NewTester(func() {
			Empty(EmptyOptions{Title: "Nothing", OnAction: func() {}})
		}, 300, 160)
		if len(tt.FindAX(ui.AXRoleButton, "")) != 0 {
			t.Fatal("OnAction without ActionLabel must not render a fake button")
		}
	})

	t.Run("all empty", func(t *testing.T) {
		var node *ui.Node
		tt := ui.NewTester(func() { node = Empty(EmptyOptions{}) }, 300, 160)
		requireBounds(t, node)
		if len(tt.FindAX(ui.AXRoleButton, "")) != 0 {
			t.Fatal("empty options must not render a fake button")
		}
	})
}
