//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestBuildMenuBarStructureActionsAndCleanup(t *testing.T) {
	load()
	registerNativeClasses()
	target := alloc("KiteAppDelegate")
	if target == 0 {
		t.Fatal("KiteAppDelegate allocation failed")
	}
	defer release(target)

	var clicked, subClicked int
	menus := []MenuSpec{
		{
			Title: "Kite",
			Items: []MenuItemSpec{
				{Title: "New", Shortcut: "n", OnClick: func() { clicked++ }},
				{Separator: true},
				{
					Title: "Recent",
					Items: []MenuItemSpec{
						{Title: "First", OnClick: func() { subClicked++ }},
					},
				},
				{
					Title:     "Bold",
					Shortcut:  "b",
					Modifiers: ui.ModCmd | ui.ModShift,
					Checked:   true,
					Disabled:  true,
					OnClick:   func() { clicked += 10 },
				},
			},
		},
	}
	bar, tags := buildMenuBar(menus, target)
	defer release(bar)
	defer clearMenuTags(tags)

	if bar == 0 || sendInt(bar, "numberOfItems") != 1 {
		t.Fatalf("menu bar items = %d, want 1", sendInt(bar, "numberOfItems"))
	}
	top := send(bar, "itemAtIndex:", 0)
	rootMenu := send(top, "submenu")
	if rootMenu == 0 || goString(send(rootMenu, "title")) != "Kite" {
		t.Fatalf("top submenu title = %q, want Kite", goString(send(rootMenu, "title")))
	}
	if !sendBool(rootMenu, "autoenablesItems") {
		t.Fatal("menu autoenablesItems must be true so validateMenuItem: drives menu validation")
	}
	if sendInt(rootMenu, "numberOfItems") != 4 {
		t.Fatalf("root submenu items = %d, want 4", sendInt(rootMenu, "numberOfItems"))
	}

	newItem := send(rootMenu, "itemAtIndex:", 0)
	if goString(send(newItem, "title")) != "New" || goString(send(newItem, "keyEquivalent")) != "n" {
		t.Fatalf("New item title/key mismatch")
	}
	if mask := sendInt(newItem, "keyEquivalentModifierMask"); mask != nsKeyMaskCmd {
		t.Fatalf("default shortcut mask = %#x, want Command %#x", mask, uintptr(nsKeyMaskCmd))
	}
	if !sendBool(newItem, "isEnabled") || sendInt(newItem, "state") != 0 {
		t.Fatal("New item should be enabled and unchecked")
	}
	// Action dispatch invokes the Go callback on the delegate target.
	send(target, "kiteMenuItemAction:", uintptr(newItem))
	if clicked != 1 {
		t.Fatalf("menu action callback clicked count = %d, want 1", clicked)
	}

	sep := send(rootMenu, "itemAtIndex:", 1)
	if !sendBool(sep, "isSeparatorItem") {
		t.Fatal("index 1 is not a separator item")
	}
	send(target, "kiteMenuItemAction:", uintptr(sep))
	if clicked != 1 {
		t.Fatal("separator triggered action")
	}

	recentItem := send(rootMenu, "itemAtIndex:", 2)
	recentMenu := send(recentItem, "submenu")
	if recentMenu == 0 || sendInt(recentMenu, "numberOfItems") != 1 {
		t.Fatal("nested submenu missing items")
	}
	firstSub := send(recentMenu, "itemAtIndex:", 0)
	send(target, "kiteMenuItemAction:", uintptr(firstSub))
	if subClicked != 1 {
		t.Fatalf("submenu action not called: subClicked=%d", subClicked)
	}

	bold := send(rootMenu, "itemAtIndex:", 3)
	mask := sendInt(bold, "keyEquivalentModifierMask")
	if mask != nsKeyMaskCmd|nsKeyMaskShift {
		t.Fatalf("Bold shortcut mask = %#x, want Cmd+Shift", mask)
	}
	if sendInt(bold, "state") != 1 || sendBool(bold, "isEnabled") {
		t.Fatalf("Bold item state/enabled = %d/%v, want checked=1 disabled=false", sendInt(bold, "state"), sendBool(bold, "isEnabled"))
	}
	// Programmatic dispatch still routes the tag; AppKit blocks disabled items in UI.
	send(target, "kiteMenuItemAction:", uintptr(bold))
	if clicked != 11 {
		t.Fatalf("bold action count = %d, want 11", clicked)
	}

	// Clearing a replaced menu's tags stops old items from invoking callbacks.
	clearMenuTags(tags)
	send(target, "kiteMenuItemAction:", uintptr(newItem))
	if clicked != 11 {
		t.Fatal("cleared menu callback still invoked")
	}
}

func TestNativeSetMenuRejectsUninitializedAndNonMainThread(t *testing.T) {
	load()
	registerNativeClasses()
	var nilApp *App
	if err := nilApp.SetMenu(nil); err == nil {
		t.Fatal("nil App.SetMenu should fail")
	}
	if err := (&App{}).SetMenu(nil); err == nil {
		t.Fatal("zero App.SetMenu should fail")
	}
	if !isMainThread() {
		// Non-main thread fails before touching the opaque app pointer.
		fake := &App{app: 1}
		if err := fake.SetMenu(nil); err == nil {
			t.Fatal("non-main SetMenu should fail before calling AppKit")
		}
	}
}
