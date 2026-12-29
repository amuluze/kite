package feedback

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestResultKindTokensContentAndAction(t *testing.T) {
	clicks := 0
	var node *ui.Node
	tt := ui.NewTester(func() {
		node = Result(ResultOptions{
			Kind:        KindError,
			Title:       "Deploy failed",
			Description: "Check the build log and retry.",
			ActionLabel: "Retry",
			OnAction:    func() { clicks++ },
		})
	}, 420, 300)
	b := requireBounds(t, node)
	if b.W <= 100 {
		t.Fatalf("result should fill available width, got %+v", b)
	}
	if !tt.HasTextContaining("Deploy failed") || !tt.HasTextContaining("Check the build log") {
		t.Fatalf("missing result title/description, texts=%v", tt.Texts())
	}
	if !tt.HasText("Error") {
		t.Fatalf("result should show semantic status label, texts=%v", tt.Texts())
	}
	scene := tt.Scene()
	if !hasOp(scene, ui.OpText, func(op ui.Op) bool {
		return op.Text == "Error" && op.Color == ui.DefaultTheme.Error
	}) {
		t.Fatal("result status label should use ThemeError token")
	}
	axButtons := tt.FindAX(ui.AXRoleButton, "Retry")
	if len(axButtons) != 1 || !axButtons[0].Enabled {
		t.Fatalf("expected enabled result action, got %+v", axButtons)
	}
	btn := tt.FindText("Retry")
	tt.Press("Tab")
	if tt.Engine().Focused() != btn {
		t.Fatal("Tab should focus result action button")
	}
	tt.Press("Enter")
	if clicks != 1 {
		t.Fatalf("Enter should invoke result action, clicks=%d", clicks)
	}
	if !tt.ClickText("Retry") || clicks != 2 {
		t.Fatalf("click result action failed, clicks=%d", clicks)
	}
}

func TestResultDisabledFallbacksAndNoFakeAction(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		clicks := 0
		var node *ui.Node
		tt := ui.NewTester(func() {
			node = Result(ResultOptions{
				Kind:        KindSuccess,
				Title:       "Done",
				ActionLabel: "Continue",
				OnAction:    func() { clicks++ },
				Disabled:    true,
			})
		}, 320, 220)
		requireBounds(t, node)
		axButtons := tt.FindAX(ui.AXRoleButton, "Continue")
		if len(axButtons) != 1 || axButtons[0].Enabled {
			t.Fatalf("disabled result action should be disabled in AX, got %+v", axButtons)
		}
		tt.Press("Tab")
		if tt.Engine().Focused() != nil {
			t.Fatal("disabled result action must not receive focus")
		}
		ab := axButtons[0].Bounds
		tt.Click(ab.X+ab.W/2, ab.Y+ab.H/2)
		if clicks != 0 {
			t.Fatalf("disabled result action invoked %d times", clicks)
		}
	})

	t.Run("unknown kind fallback and empty fields", func(t *testing.T) {
		var node *ui.Node
		tt := ui.NewTester(func() {
			node = Result(ResultOptions{Kind: Kind(200), ActionLabel: "Go"})
		}, 300, 160)
		requireBounds(t, node)
		if !tt.HasText("Info") {
			t.Fatalf("unknown result kind should fall back to Info, texts=%v", tt.Texts())
		}
		if len(tt.FindAX(ui.AXRoleButton, "")) != 0 {
			t.Fatal("ActionLabel without OnAction must not render a fake result button")
		}
	})

	t.Run("handler without label", func(t *testing.T) {
		tt := ui.NewTester(func() {
			Result(ResultOptions{Title: "Done", OnAction: func() {}})
		}, 300, 160)
		if len(tt.FindAX(ui.AXRoleButton, "")) != 0 {
			t.Fatal("OnAction without ActionLabel must not render a fake result button")
		}
	})
}
