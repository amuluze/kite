package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestItem(t *testing.T) {
	clicks := 0
	selected := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Width(260).Gap(6).Children(func() {
			Item("Settings", ItemOptions{
				Key:            "settings",
				Description:    "Configure the app",
				SelectedSignal: selected,
				OnClick:        func() { clicks++ },
			})
			Item("Disabled", ItemOptions{
				Key:      "disabled",
				Disabled: true,
				OnClick:  func() { clicks += 100 },
			})
			Item("Static", ItemOptions{Key: "static", Selected: true, Leading: "★", Trailing: "12"})
		})
	}, 300, 200)

	s := tt.Scene()
	for _, text := range []string{"Settings", "Configure the app", "Disabled", "Static", "★", "12"} {
		if !tt.HasText(text) {
			t.Fatalf("Item missing text %q: %v", text, tt.Texts())
		}
	}
	if countTextOp(s, "✓") != 1 {
		t.Fatalf("only statically selected item should show a check, got %d", countTextOp(s, "✓"))
	}
	node := tt.FindKey("settings")
	if node == nil || node.Bounds().W <= 0 || node.Bounds().H <= 0 {
		t.Fatalf("item not laid out")
	}
	if !hasFillColorInRect(s, node.Bounds(), ui.DefaultTheme.Background) &&
		len(fillsInRect(s, node.Bounds())) == 0 {
		t.Fatalf("item has no background")
	}
	ax := tt.FindAX(ui.AXRoleButton, "Settings")
	if len(ax) != 1 || !ax[0].Enabled || ax[0].Hint != "Configure the app" {
		t.Fatalf("item AX = %+v", ax)
	}
	if ax[0].Value != "" {
		t.Fatalf("unselected item AX value = %q, want empty", ax[0].Value)
	}

	if !tt.ClickKey("settings") || clicks != 1 {
		t.Fatalf("item click failed: clicks=%d", clicks)
	}
	tt.Scene()
	if !selected.Peek() {
		t.Fatalf("item click did not update selection signal")
	}
	if countTextOp(tt.Scene(), "✓") != 2 {
		t.Fatalf("clicked item did not gain check marker")
	}
	ax = tt.FindAX(ui.AXRoleButton, "Settings")
	if len(ax) != 1 || ax[0].Value != "selected" {
		t.Fatalf("selected item AX value = %+v, want selected", ax)
	}

	// Keyboard activation.
	if tt.FocusedKey() != "settings" {
		t.Fatalf("click did not focus item: %q", tt.FocusedKey())
	}
	tt.Press("Enter")
	if clicks != 2 {
		t.Fatalf("Enter did not activate item: clicks=%d", clicks)
	}
	tt.PressWithMods(" ", 0)
	if clicks != 3 {
		t.Fatalf("Space did not activate item: clicks=%d", clicks)
	}

	// Disabled item must not react to pointer, keyboard, or AX.
	tt.ClickKey("disabled")
	if clicks != 3 {
		t.Fatalf("disabled item activated by click: clicks=%d", clicks)
	}
	disabledAX := tt.FindAX(ui.AXRoleButton, "Disabled")
	if len(disabledAX) != 1 || disabledAX[0].Enabled {
		t.Fatalf("disabled item AX = %+v, want disabled entry", disabledAX)
	}
	if tt.PressAX(ui.AXRoleButton, "Disabled") || clicks != 3 {
		t.Fatalf("disabled item activated via AX: clicks=%d", clicks)
	}
	// Tab cycles from the enabled item; disabled item is never focused.
	tt.Press("Escape")
	tt.Press("Tab")
	if tt.FocusedKey() == "disabled" {
		t.Fatalf("disabled item entered tab chain")
	}

	// Sampling re-click with the static checked item leaves check count at 2.
	if !tt.ClickKey("static") {
		t.Fatalf("click static item failed")
	}
}

func TestItemReactiveSelectionAndAXPress(t *testing.T) {
	sel := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			Item("Server", ItemOptions{
				Key:            "server",
				SelectedSignal: sel,
				OnClick:        func() { clicks++ },
			})
		})
	}, 240, 120)
	if tt.HasText("✓") {
		t.Fatalf("initially unselected item shows check")
	}
	sel.Set(true)
	tt.Scene()
	if !tt.HasText("✓") {
		t.Fatalf("item check did not follow external selection signal: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleButton, "Server") || clicks != 1 {
		t.Fatalf("AX press on item failed: clicks=%d", clicks)
	}
	sel.Set(false)
	tt.Scene()
	if tt.HasText("✓") {
		t.Fatalf("item check did not clear after signal change")
	}
}
