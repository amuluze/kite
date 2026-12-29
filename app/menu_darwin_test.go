//go:build darwin && !ios

package app

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestNativeMenuItemsPassesDefaultMenuKeyAndSelector(t *testing.T) {
	menus := DefaultMainMenu()
	specs := nativeMenuItems(menus[0].Items, nil, nil)
	foundQuit := false
	for _, sp := range specs {
		if sp.Key == "app.quit" {
			foundQuit = sp.Selector == "terminate:" && sp.Shortcut == "q"
		}
	}
	if !foundQuit {
		t.Fatal("nativeMenuItems dropped Key or Selector from default menu")
	}
}

func TestNativeMenuItemConversionPreservesSubmenuSemantics(t *testing.T) {
	called := false
	// Empty non-nil Items slice is an explicit (possibly empty) submenu, not a
	// leaf command, and must stay non-nil after conversion.
	items := []MenuItem{
		{Title: "Leaf", Shortcut: "s", Modifiers: ui.ModAlt, Checked: true, Disabled: true, OnClick: func() { called = true }},
		{Title: "Empty Sub", Items: []MenuItem{}},
	}
	got := nativeMenuItems(items, nil, nil)
	if got[0].Items != nil || got[0].OnClick == nil || got[0].Modifiers != ui.ModAlt || !got[0].Checked || !got[0].Disabled || got[0].Shortcut != "s" {
		t.Fatalf("leaf conversion mismatch: %+v", got[0])
	}
	if got[1].Items == nil {
		t.Fatal("non-nil empty submenu Items became nil during conversion")
	}
	got[0].OnClick()
	if !called {
		t.Fatal("callback was not preserved by conversion")
	}

	var nilApp *App
	if err := nilApp.SetMenu(); err == nil {
		t.Fatal("nil root App.SetMenu should return an error")
	}
	if err := (&App{}).SetMenu(); err == nil {
		t.Fatal("uninitialized root App.SetMenu should return an error")
	}
}

func TestMenuItemActionConversionAndPrecedence(t *testing.T) {
	var dispatched []ui.MenuAction
	customCalled := 0
	items := []MenuItem{
		{Title: "Copy", Action: ui.MenuActionCopy, OnClick: func() { customCalled += 100 }},
		{Title: "Custom", OnClick: func() { customCalled++ }},
		{Title: "Sub", Items: []MenuItem{{Title: "Paste", Action: ui.MenuActionPaste}}},
	}
	allowAction := false
	specs := nativeMenuItems(items,
		func(a ui.MenuAction) { dispatched = append(dispatched, a) },
		func(a ui.MenuAction) bool { return allowAction })
	if specs[0].Validate == nil || specs[0].Validate() || specs[1].Validate != nil || specs[2].Items[0].Validate == nil {
		t.Fatal("built-in Action items should carry dynamic validators and custom items should not")
	}
	allowAction = true
	if !specs[0].Validate() || !specs[2].Items[0].Validate() {
		t.Fatal("validators did not observe enabled state")
	}
	specs[0].OnClick() // Action overrides explicit OnClick
	specs[1].OnClick() // Non-Action item keeps OnClick
	specs[2].Items[0].OnClick()

	if customCalled != 1 {
		t.Fatalf("custom callbacks count = %d, want 1", customCalled)
	}
	if len(dispatched) != 2 || dispatched[0] != ui.MenuActionCopy || dispatched[1] != ui.MenuActionPaste {
		t.Fatalf("dispatched actions = %v, want [Copy Paste]", dispatched)
	}
}
