package ui_test

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestExternalTesterFindsAndClicksOverlayWidgets(t *testing.T) {
	open := ui.NewSignal(false)
	popOpen := ui.NewSignal(false)
	clicks := 0
	toastDismissed := false
	tr := ui.NewTester(func() {
		ui.Column().Pad(12).Children(func() {
			host := ui.Button("Open").Key("open-btn").OnClick(func() { open.Set(true) })
			host.Dialog(open, ui.DialogOptions{Title: "Create Branch", Width: 360}, func() {
				ui.Column().Children(func() {
					ui.TextInput(ui.NewSignal("")).Key("dlg-input").Width(240)
					ui.Button("ConfirmOverlay").Key("dlg-ok").OnClick(func() { clicks++ })
				})
			})
			ui.Button("PopoverAnchor").Key("pop-anchor").Popover(popOpen, ui.PopoverOptions{}, func() {
				ui.Button("InsidePopover").Key("pop-btn").OnClick(func() { clicks += 10 })
			})
		})
	}, 640, 480)

	tr.ClickKey("open-btn")
	tr.Pump()
	if !tr.HasText("Create Branch") {
		t.Fatal("dialog title not visible after opening")
	}
	if tr.FindKey("dlg-input") == nil {
		t.Fatal("external Tester cannot FindKey inside Dialog overlay")
	}
	if !tr.ClickKey("dlg-ok") || clicks != 1 {
		t.Fatalf("ClickKey on Dialog button failed: ok/clicks=%v/%d", clicks == 1, clicks)
	}
	tr.Press("Escape")
	tr.Pump()
	if open.Peek() {
		t.Fatal("Escape did not close dialog")
	}
	if tr.FindKey("dlg-ok") != nil {
		t.Fatal("closed dialog button still found by FindKey")
	}

	// Popover via anchor click or signal; signal opens after pump.
	popOpen.Set(true)
	tr.Pump()
	if !tr.ClickKey("pop-btn") || clicks != 11 {
		t.Fatalf("ClickKey on Popover button failed: clicks=%d", clicks)
	}

	// Toast dismiss button via public key contract.
	toast := ui.NewToaster(tr.FindKey("pop-anchor"))
	id := toast.Push("Saved!", ui.ToastOptions{Kind: ui.ToastSuccess})
	tr.Pump()
	if !tr.ClickKey("ui-toast-dismiss-"+id) || toast.Count() != 0 || toastDismissed {
		_ = toastDismissed
	}
	if toast.Count() != 0 {
		t.Fatalf("toast close button click did not dismiss toast, count=%d", toast.Count())
	}
}
