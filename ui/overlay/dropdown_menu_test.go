package overlay

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestDropdownMenuOpenSelectKeyboardAndFocus(t *testing.T) {
	selected := []string{}
	opts := DropdownMenuOptions{
		Items: []DropdownMenuItem{
			{Key: "item-disabled", Label: "Disabled", Disabled: true, OnSelect: func() { selected = append(selected, "disabled") }},
			{Key: "item-a", Label: "Alpha", OnSelect: func() { selected = append(selected, "a") }},
			{Separator: true},
			{Key: "item-c", Label: "Gamma", OnSelect: func() { selected = append(selected, "c") }},
		},
	}
	tt := ui.NewTester(func() {
		trigger := ui.Button("Actions").Key("menu-trigger")
		DropdownMenu(trigger, nil, opts)
	}, 600, 400)
	defer tt.Engine().Close()

	if !tt.ClickKey("menu-trigger") {
		t.Fatal("failed to click menu trigger")
	}
	tt.Pump()
	if tt.FindKey(dropdownMenuKey) == nil {
		t.Fatal("menu panel not mounted")
	}
	if !tt.HasText("Alpha") || !tt.HasText("Gamma") || !tt.HasText("Disabled") {
		t.Fatalf("menu items missing: %v", tt.Texts())
	}
	if got := tt.FocusedKey(); got != "item-a" {
		t.Fatalf("initial focus = %q, want item-a (skipping disabled)", got)
	}
	if ax := tt.FindAX(ui.AXRoleButton, "Alpha"); len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("enabled item AX = %+v", ax)
	}
	if ax := tt.FindAX(ui.AXRoleButton, "Disabled"); len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled item AX = %+v", ax)
	}

	tt.Press("Down")
	if got := tt.FocusedKey(); got != "item-c" {
		t.Fatalf("after Down focus = %q", got)
	}
	tt.Press("Down")
	if got := tt.FocusedKey(); got != "item-a" {
		t.Fatalf("Down should wrap to first enabled, got %q", got)
	}
	tt.Press("Up")
	if got := tt.FocusedKey(); got != "item-c" {
		t.Fatalf("Up should wrap to last enabled, got %q", got)
	}
	tt.Press("Home")
	if got := tt.FocusedKey(); got != "item-a" {
		t.Fatalf("Home focus = %q", got)
	}
	tt.Press("End")
	if got := tt.FocusedKey(); got != "item-c" {
		t.Fatalf("End focus = %q", got)
	}
	tt.Press("Tab")
	if got := tt.FocusedKey(); got != "item-a" {
		t.Fatalf("Tab focus = %q", got)
	}
	tt.PressWithMods("Tab", ui.ModShift)
	if got := tt.FocusedKey(); got != "item-c" {
		t.Fatalf("Shift+Tab focus = %q", got)
	}

	// Disabled item click does nothing and keeps the menu open.
	if !tt.ClickKey("item-disabled") {
		t.Fatal("click on disabled item could not be dispatched")
	}
	tt.Pump()
	if len(selected) != 0 || tt.FindKey(dropdownMenuKey) == nil {
		t.Fatalf("disabled item activated: selected=%v menuOpen=%v", selected, tt.FindKey(dropdownMenuKey) != nil)
	}

	// Enter activates the focused item and closes the menu before callback.
	tt.FindKey("item-c").RequestFocus()
	tt.Press("Enter")
	tt.Pump()
	if len(selected) != 1 || selected[0] != "c" {
		t.Fatalf("Enter selection = %v", selected)
	}
	if tt.FindKey(dropdownMenuKey) != nil || tt.HasText("Gamma") {
		t.Fatal("menu overlay leaked after selection")
	}

	// Reopen and select by pointer click.
	tt.ClickKey("menu-trigger")
	tt.Pump()
	if !tt.ClickKey("item-a") {
		t.Fatal("click on menu item failed")
	}
	tt.Pump()
	if len(selected) != 2 || selected[1] != "a" || tt.FindKey(dropdownMenuKey) != nil {
		t.Fatalf("pointer selection = %v, menuOpen=%v", selected, tt.FindKey(dropdownMenuKey) != nil)
	}

	// Reopen and activate through accessibility action.
	tt.ClickKey("menu-trigger")
	tt.Pump()
	if !tt.PressAX(ui.AXRoleButton, "Gamma") {
		t.Fatal("AX press on Gamma failed")
	}
	tt.Pump()
	if len(selected) != 3 || selected[2] != "c" || tt.FindKey(dropdownMenuKey) != nil {
		t.Fatalf("AX selection = %v, menuOpen=%v", selected, tt.FindKey(dropdownMenuKey) != nil)
	}
}

func TestDropdownMenuEscapeOutsideAndDisabledItems(t *testing.T) {
	t.Run("escape and outside close", func(t *testing.T) {
		opts := DropdownMenuOptions{Items: []DropdownMenuItem{{Key: "item-a", Label: "Alpha"}}}
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				trigger := ui.Button("Actions").Key("menu-trigger")
				DropdownMenu(trigger, nil, opts)
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("menu-trigger")
		tt.Pump()
		tt.Press("Escape")
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil || tt.FindKey("item-a") != nil {
			t.Fatal("Escape did not close menu")
		}

		tt.ClickKey("menu-trigger")
		tt.Pump()
		tt.Click(580, 380)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil || tt.FindKey("item-a") != nil {
			t.Fatal("outside press did not close menu")
		}
	})

	t.Run("disable close policies", func(t *testing.T) {
		opts := DropdownMenuOptions{
			Items:               []DropdownMenuItem{{Key: "item-a", Label: "Alpha"}},
			DisableEscapeClose:  true,
			DisableOutsideClose: true,
		}
		tt := ui.NewTester(func() {
			trigger := ui.Button("Actions").Key("menu-trigger")
			DropdownMenu(trigger, nil, opts)
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("menu-trigger")
		tt.Pump()
		tt.Press("Escape")
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) == nil {
			t.Fatal("DisableEscapeClose must keep menu open")
		}
		tt.Click(580, 380)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) == nil {
			t.Fatal("DisableOutsideClose must keep menu open on outside press")
		}
		if !tt.ClickKey("item-a") {
			t.Fatal("click item failed")
		}
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil {
			t.Fatal("item selection should still close menu")
		}
	})

	t.Run("all items disabled stays open", func(t *testing.T) {
		selected := 0
		opts := DropdownMenuOptions{Items: []DropdownMenuItem{
			{Key: "item-a", Label: "Alpha", Disabled: true, OnSelect: func() { selected++ }},
			{Key: "item-b", Label: "Beta", Disabled: true, OnSelect: func() { selected++ }},
		}}
		tt := ui.NewTester(func() {
			trigger := ui.Button("Actions").Key("menu-trigger")
			DropdownMenu(trigger, nil, opts)
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("menu-trigger")
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) == nil {
			t.Fatal("menu should open even when all items are disabled")
		}
		if got := tt.FocusedKey(); got != "menu-trigger" {
			t.Fatalf("no enabled item should receive focus, got %q", got)
		}
		for _, key := range []string{"Down", "Up", "Home", "End", "Tab"} {
			tt.Press(key)
		}
		if selected != 0 || tt.FocusedKey() != "menu-trigger" {
			t.Fatalf("all-disabled nav changed state: selected=%d focus=%q", selected, tt.FocusedKey())
		}
		tt.ClickKey("item-a")
		tt.Pump()
		if selected != 0 || tt.FindKey(dropdownMenuKey) == nil {
			t.Fatal("disabled item must not activate or close menu")
		}
		tt.Press("Escape")
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil {
			t.Fatal("Escape should close all-disabled menu")
		}
	})
}

func TestDropdownMenuSignalControlledCustomContentAndDisabled(t *testing.T) {
	t.Run("caller open signal leaves trigger click alone", func(t *testing.T) {
		open := ui.NewSignal(false)
		triggerClicks := 0
		tt := ui.NewTester(func() {
			trigger := ui.Button("Actions").Key("menu-trigger").OnClick(func() { triggerClicks++ })
			DropdownMenu(trigger, open, DropdownMenuOptions{
				Items:   []DropdownMenuItem{{Key: "item-a", Label: "Alpha"}},
				Content: func() { ui.Text("Custom menu content").Key("custom-content") },
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("menu-trigger")
		tt.Pump()
		if triggerClicks != 1 || tt.FindKey(dropdownMenuKey) != nil {
			t.Fatalf("trigger click should not toggle caller signal: clicks=%d menu=%v", triggerClicks, tt.FindKey(dropdownMenuKey))
		}
		open.Set(true)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) == nil || !tt.HasText("Custom menu content") {
			t.Fatalf("signal open did not show menu/content: %v", tt.Texts())
		}
		open.Set(false)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil || tt.FindKey("custom-content") != nil {
			t.Fatal("signal close leaked menu overlay")
		}
	})

	t.Run("toggle on click when requested", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			trigger := ui.Button("Actions").Key("menu-trigger")
			DropdownMenu(trigger, open, DropdownMenuOptions{
				Items:         []DropdownMenuItem{{Key: "item-a", Label: "Alpha"}},
				ToggleOnClick: true,
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("menu-trigger")
		tt.Pump()
		if !open.Peek() || tt.FindKey(dropdownMenuKey) == nil {
			t.Fatal("ToggleOnClick did not open menu")
		}
		tt.ClickKey("menu-trigger")
		tt.Pump()
		if open.Peek() || tt.FindKey(dropdownMenuKey) != nil {
			t.Fatal("ToggleOnClick did not close menu")
		}
	})

	t.Run("disabled menu never opens", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			trigger := ui.Button("Actions").Key("menu-trigger")
			DropdownMenu(trigger, open, DropdownMenuOptions{
				Items:    []DropdownMenuItem{{Key: "item-a", Label: "Alpha"}},
				Disabled: true,
			})
		}, 600, 400)
		defer tt.Engine().Close()

		tt.ClickKey("menu-trigger")
		tt.Pump()
		open.Set(true)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil {
			t.Fatal("disabled menu opened")
		}
	})

	t.Run("nil trigger returns anchor host", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				host := DropdownMenu(nil, open, DropdownMenuOptions{
					Items: []DropdownMenuItem{{Key: "item-a", Label: "Alpha"}},
				})
				if host == nil {
					t.Fatal("DropdownMenu(nil trigger) returned nil")
				}
			})
		}, 600, 400)
		defer tt.Engine().Close()

		open.Set(true)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) == nil || !tt.HasText("Alpha") {
			t.Fatal("signal-driven menu did not mount")
		}
		open.Set(false)
		tt.Pump()
		if tt.FindKey(dropdownMenuKey) != nil {
			t.Fatal("signal-driven menu leaked")
		}
	})
}
