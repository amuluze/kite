package overlay

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAlertDialogConfirmCancelAndCallbacks(t *testing.T) {
	open := ui.NewSignal(false)
	var confirms, cancels int
	var reasons []ui.DialogCloseReason
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			AlertDialog(open, AlertDialogOptions{
				Title:        "Delete file",
				Description:  "This cannot be undone.",
				ConfirmLabel: "Delete",
				CancelLabel:  "Keep",
				OnConfirm:    func() { confirms++ },
				OnCancel:     func() { cancels++ },
				OnClose:      func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
			})
		})
	}, 600, 400)
	defer tt.Engine().Close()

	if tt.FindKey(alertDialogConfirmKey) != nil || tt.HasText("Delete file") {
		t.Fatal("closed AlertDialog must not render")
	}

	open.Set(true)
	tt.Pump()
	if !tt.HasText("Delete file") || !tt.HasText("This cannot be undone.") {
		t.Fatalf("dialog title/description missing: %v", tt.Texts())
	}
	if tt.FindKey(alertDialogDescriptionKey) == nil || tt.FindKey(alertDialogConfirmKey) == nil || tt.FindKey(alertDialogCancelKey) == nil {
		t.Fatal("dialog controls missing stable keys")
	}
	if got := tt.FocusedKey(); got != alertDialogCancelKey {
		t.Fatalf("initial focused key = %q, want %q", got, alertDialogCancelKey)
	}

	// Tab moves between cancel and confirm; Shift+Tab returns.
	tt.Press("Tab")
	if got := tt.FocusedKey(); got != alertDialogConfirmKey {
		t.Fatalf("after Tab focused key = %q", got)
	}
	tt.PressWithMods("Tab", ui.ModShift)
	if got := tt.FocusedKey(); got != alertDialogCancelKey {
		t.Fatalf("after Shift+Tab focused key = %q", got)
	}

	// Activate confirm with Enter.
	tt.Press("Tab")
	tt.Press("Enter")
	tt.Pump()
	if open.Peek() || confirms != 1 || cancels != 0 || len(reasons) != 1 || reasons[0] != ui.DialogClosedProgrammatic {
		t.Fatalf("confirm close: open=%v confirms=%d cancels=%d reasons=%v", open.Peek(), confirms, cancels, reasons)
	}
	if tt.FindKey(alertDialogConfirmKey) != nil || tt.HasText("Delete file") {
		t.Fatal("AlertDialog overlay leaked after confirm")
	}

	// Reopen and cancel by click.
	open.Set(true)
	tt.Pump()
	if !tt.ClickKey(alertDialogCancelKey) {
		t.Fatal("failed to click cancel")
	}
	tt.Pump()
	if open.Peek() || confirms != 1 || cancels != 1 || len(reasons) != 2 || reasons[1] != ui.DialogClosedProgrammatic {
		t.Fatalf("cancel close: open=%v cancels=%d reasons=%v", open.Peek(), cancels, reasons)
	}
	if tt.FindKey(alertDialogCancelKey) != nil {
		t.Fatal("AlertDialog overlay leaked after cancel")
	}
}

func TestAlertDialogBodyAndAccessibilityAction(t *testing.T) {
	open := ui.NewSignal(true)
	confirmed := 0
	tt := ui.NewTester(func() {
		AlertDialog(open, AlertDialogOptions{
			Title:       "Confirm",
			Description: "Proceed?",
			Body: func() {
				ui.Text("extra-body").Key("alert-extra")
			},
			HideCancel: true,
			OnConfirm:  func() { confirmed++ },
		})
	}, 600, 400)
	defer tt.Engine().Close()

	if !tt.HasText("extra-body") {
		t.Fatalf("custom Body not rendered: %v", tt.Texts())
	}
	if tt.FindKey(alertDialogCancelKey) != nil {
		t.Fatal("HideCancel must omit cancel button")
	}
	ax := tt.FindAX(ui.AXRoleButton, "Confirm")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("confirm AX node = %+v", ax)
	}
	if !tt.PressAX(ui.AXRoleButton, "Confirm") {
		t.Fatal("AX press on confirm failed")
	}
	tt.Pump()
	if confirmed != 1 || open.Peek() || tt.FindKey(alertDialogConfirmKey) != nil {
		t.Fatalf("AX confirm: confirmed=%d open=%v", confirmed, open.Peek())
	}
}

func TestAlertDialogEscapeScrimPolicies(t *testing.T) {
	t.Run("escape closes and counts as cancel", func(t *testing.T) {
		open := ui.NewSignal(true)
		var cancels int
		var reasons []ui.DialogCloseReason
		tt := ui.NewTester(func() {
			AlertDialog(open, AlertDialogOptions{
				Title:    "Confirm",
				OnCancel: func() { cancels++ },
				OnClose:  func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.Press("Escape")
		tt.Pump()
		if open.Peek() || cancels != 1 || len(reasons) != 1 || reasons[0] != ui.DialogClosedEscape {
			t.Fatalf("escape: open=%v cancels=%d reasons=%v", open.Peek(), cancels, reasons)
		}
		if tt.FindKey(alertDialogConfirmKey) != nil {
			t.Fatal("overlay leaked after Escape")
		}
	})

	t.Run("disable escape keeps open", func(t *testing.T) {
		open := ui.NewSignal(true)
		var cancels int
		tt := ui.NewTester(func() {
			AlertDialog(open, AlertDialogOptions{
				Title:         "Confirm",
				DisableEscape: true,
				OnCancel:      func() { cancels++ },
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.Press("Escape")
		tt.Pump()
		if !open.Peek() || cancels != 0 || tt.FindKey(alertDialogConfirmKey) == nil {
			t.Fatalf("DisableEscape must keep dialog open: open=%v cancels=%d", open.Peek(), cancels)
		}
		open.Set(false)
		tt.Pump()
		if cancels != 0 || tt.FindKey(alertDialogConfirmKey) != nil {
			t.Fatal("programmatic close must not call OnCancel or leak overlay")
		}
	})

	for _, closeOnScrim := range []bool{false, true} {
		name := "scrim stays open"
		if closeOnScrim {
			name = "scrim closes"
		}
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(true)
			bgClicks := 0
			var cancels int
			var reasons []ui.DialogCloseReason
			tt := ui.NewTester(func() {
				ui.Column().Children(func() {
					ui.Button("Background").Key("alert-bg").Width(120).Height(40).OnClick(func() { bgClicks++ })
					AlertDialog(open, AlertDialogOptions{
						Title:        "Confirm",
						CloseOnScrim: closeOnScrim,
						OnCancel:     func() { cancels++ },
						OnClose:      func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
					})
				})
			}, 600, 400)
			defer tt.Engine().Close()

			tt.Click(5, 5)
			tt.Pump()
			if bgClicks != 0 {
				t.Fatalf("modal scrim must swallow background clicks, got %d", bgClicks)
			}
			if closeOnScrim {
				if open.Peek() || cancels != 1 || len(reasons) != 1 || reasons[0] != ui.DialogClosedScrim {
					t.Fatalf("scrim close: open=%v cancels=%d reasons=%v", open.Peek(), cancels, reasons)
				}
				if tt.FindKey(alertDialogConfirmKey) != nil {
					t.Fatal("overlay leaked after scrim close")
				}
			} else if !open.Peek() || cancels != 0 || tt.FindKey(alertDialogConfirmKey) == nil {
				t.Fatalf("scrim must keep dialog open: open=%v cancels=%d", open.Peek(), cancels)
			}
		})
	}

	t.Run("destructive confirm uses error token", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			AlertDialog(open, AlertDialogOptions{Title: "Delete?", Destructive: true})
		}, 600, 400)
		defer tt.Engine().Close()

		confirm := tt.FindKey(alertDialogConfirmKey)
		if confirm == nil {
			t.Fatal("missing confirm button")
		}
		b := confirm.Bounds()
		found := false
		for _, op := range tt.Scene().Ops {
			if op.Kind == ui.OpRect && op.Color == ui.DefaultTheme.Error && op.Rect.X <= b.X+b.W/2 && op.Rect.X+op.Rect.W >= b.X+b.W/2 &&
				op.Rect.Y <= b.Y+b.H/2 && op.Rect.Y+op.Rect.H >= b.Y+b.H/2 {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("destructive confirm did not paint ThemeError background at %+v", b)
		}
	})
}

func TestAlertDialogNilOpenInert(t *testing.T) {
	host := AlertDialog(nil, AlertDialogOptions{Title: "Ignored"})
	if host == nil {
		t.Fatal("nil open should return an inert host node")
	}
}
