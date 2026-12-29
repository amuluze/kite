package overlay

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestPopconfirmConfirmCancelAndCallbacks(t *testing.T) {
	var confirms, cancels int
	var reasons []ui.PopoverCloseReason
	opts := PopconfirmOptions{
		Title:       "Delete branch?",
		Description: "This cannot be undone.",
		OnConfirm:   func() { confirms++ },
		OnCancel:    func() { cancels++ },
		OnClose:     func(r ui.PopoverCloseReason) { reasons = append(reasons, r) },
	}
	tt := ui.NewTester(func() {
		trigger := ui.Button("Delete").Key("pop-trigger")
		Popconfirm(trigger, nil, opts)
	}, 600, 400)
	defer tt.Engine().Close()

	if tt.FindKey(popconfirmConfirmKey) != nil {
		t.Fatal("closed Popconfirm must not render")
	}
	if !tt.ClickKey("pop-trigger") {
		t.Fatal("failed to click popconfirm trigger")
	}
	tt.Pump()
	if !tt.HasText("Delete branch?") || !tt.HasText("This cannot be undone.") {
		t.Fatalf("popconfirm content missing: %v", tt.Texts())
	}
	if tt.FindKey(popconfirmConfirmKey) == nil || tt.FindKey(popconfirmCancelKey) == nil {
		t.Fatal("popconfirm buttons missing stable keys")
	}

	if !tt.ClickKey(popconfirmConfirmKey) {
		t.Fatal("failed to click confirm")
	}
	tt.Pump()
	if confirms != 1 || cancels != 0 || len(reasons) != 1 || reasons[0] != ui.PopoverClosedProgrammatic {
		t.Fatalf("confirm close: confirms=%d cancels=%d reasons=%v", confirms, cancels, reasons)
	}
	if tt.FindKey(popconfirmConfirmKey) != nil || tt.HasText("Delete branch?") {
		t.Fatal("Popconfirm overlay leaked after confirm")
	}

	// Reopen and cancel by button.
	tt.ClickKey("pop-trigger")
	tt.Pump()
	if !tt.ClickKey(popconfirmCancelKey) {
		t.Fatal("failed to click cancel")
	}
	tt.Pump()
	if confirms != 1 || cancels != 1 || len(reasons) != 2 || reasons[1] != ui.PopoverClosedProgrammatic {
		t.Fatalf("cancel close: confirms=%d cancels=%d reasons=%v", confirms, cancels, reasons)
	}
	if tt.FindKey(popconfirmConfirmKey) != nil {
		t.Fatal("Popconfirm overlay leaked after cancel")
	}
}

func TestPopconfirmKeyboardAccessibilityAndConfirmDisabled(t *testing.T) {
	confirmed := 0
	tt := ui.NewTester(func() {
		trigger := ui.Button("Delete").Key("pop-trigger")
		Popconfirm(trigger, nil, PopconfirmOptions{
			Title:           "Delete branch?",
			ConfirmDisabled: true,
			OnConfirm:       func() { confirmed++ },
		})
	}, 600, 400)
	defer tt.Engine().Close()

	tt.ClickKey("pop-trigger")
	tt.Pump()
	ax := tt.FindAX(ui.AXRoleButton, "Confirm")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled confirm AX = %+v", ax)
	}
	if cancelAX := tt.FindAX(ui.AXRoleButton, "Cancel"); len(cancelAX) != 1 || !cancelAX[0].Enabled {
		t.Fatalf("cancel AX = %+v", cancelAX)
	}
	tt.ClickKey(popconfirmConfirmKey)
	tt.Pump()
	if confirmed != 0 || tt.FindKey(popconfirmConfirmKey) == nil {
		t.Fatal("disabled confirm must not activate or close popconfirm")
	}

	// Escape closes and reports cancel semantics.
	tt.Press("Escape")
	tt.Pump()
	if tt.FindKey(popconfirmConfirmKey) != nil {
		t.Fatal("Escape did not close Popconfirm")
	}
}

func TestPopconfirmEscapeOutsideDisabledAndSignal(t *testing.T) {
	t.Run("escape and outside close report cancel", func(t *testing.T) {
		cancels := 0
		var reasons []ui.PopoverCloseReason
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				ui.Button("Background").Key("bg").OnClick(func() {})
				trigger := ui.Button("Delete").Key("pop-trigger")
				Popconfirm(trigger, open, PopconfirmOptions{
					Title:               "Delete?",
					OnCancel:            func() { cancels++ },
					OnClose:             func(r ui.PopoverCloseReason) { reasons = append(reasons, r) },
					DisableOutsideClose: true,
				})
			})
		}, 600, 400)
		defer tt.Engine().Close()

		open.Set(true)
		tt.Pump()
		tt.Press("Escape")
		tt.Pump()
		if open.Peek() || cancels != 1 || len(reasons) != 1 || reasons[0] != ui.PopoverClosedEscape {
			t.Fatalf("escape: open=%v cancels=%d reasons=%v", open.Peek(), cancels, reasons)
		}
		if tt.FindKey(popconfirmConfirmKey) != nil {
			t.Fatal("overlay leaked after Escape")
		}

		open.Set(true)
		tt.Pump()
		tt.Click(580, 380)
		tt.Pump()
		if !open.Peek() || tt.FindKey(popconfirmConfirmKey) == nil {
			t.Fatal("DisableOutsideClose must keep popconfirm open")
		}

		// Second popconfirm with outside close enabled, escape disabled.
		cancel2 := 0
		open2 := ui.NewSignal(false)
		tt2 := ui.NewTester(func() {
			trigger := ui.Button("Delete").Key("pop-trigger")
			Popconfirm(trigger, open2, PopconfirmOptions{
				DisableEscapeClose: true,
				OnCancel:           func() { cancel2++ },
			})
		}, 600, 400)
		defer tt2.Engine().Close()
		open2.Set(true)
		tt2.Pump()
		tt2.Press("Escape")
		tt2.Pump()
		if !open2.Peek() || tt2.FindKey(popconfirmConfirmKey) == nil {
			t.Fatal("DisableEscapeClose must keep popconfirm open")
		}
		tt2.Click(580, 380)
		tt2.Pump()
		if open2.Peek() || cancel2 != 1 || tt2.FindKey(popconfirmConfirmKey) != nil {
			t.Fatalf("outside close: open=%v cancel=%d", open2.Peek(), cancel2)
		}
	})

	t.Run("disabled stays closed", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			trigger := ui.Button("Delete").Key("pop-trigger")
			Popconfirm(trigger, open, PopconfirmOptions{Title: "Delete?", Disabled: true})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("pop-trigger")
		tt.Pump()
		open.Set(true)
		tt.Pump()
		if tt.FindKey(popconfirmConfirmKey) != nil {
			t.Fatal("disabled Popconfirm opened")
		}
	})

	t.Run("toggle and destructive tokens", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			trigger := ui.Button("Delete").Key("pop-trigger")
			Popconfirm(trigger, open, PopconfirmOptions{
				Title:         "Delete?",
				Destructive:   true,
				ToggleOnClick: true,
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("pop-trigger")
		tt.Pump()
		if !open.Peek() || tt.FindKey(popconfirmConfirmKey) == nil {
			t.Fatal("toggle did not open Popconfirm")
		}
		confirm := tt.FindKey(popconfirmConfirmKey)
		b := confirm.Bounds()
		found := false
		for _, op := range tt.Scene().Ops {
			if op.Kind == ui.OpRect && op.Color == ui.DefaultTheme.Error &&
				op.Rect.X <= b.X+b.W/2 && op.Rect.X+op.Rect.W >= b.X+b.W/2 &&
				op.Rect.Y <= b.Y+b.H/2 && op.Rect.Y+op.Rect.H >= b.Y+b.H/2 {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("destructive confirm did not use ThemeError at %+v", b)
		}
		tt.ClickKey("pop-trigger")
		tt.Pump()
		if open.Peek() || tt.FindKey(popconfirmConfirmKey) != nil {
			t.Fatal("toggle did not close Popconfirm")
		}
	})

	t.Run("nil trigger host", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			host := Popconfirm(nil, open, PopconfirmOptions{Title: "Delete?"})
			if host == nil {
				t.Fatal("Popconfirm(nil trigger) returned nil")
			}
		}, 600, 400)
		defer tt.Engine().Close()
		if tt.FindKey(popconfirmConfirmKey) == nil {
			t.Fatal("signal-driven Popconfirm did not mount")
		}
		open.Set(false)
		tt.Pump()
		if tt.FindKey(popconfirmConfirmKey) != nil {
			t.Fatal("signal-driven Popconfirm leaked")
		}
	})
}
