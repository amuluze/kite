//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestMenuSelectorItemsAndInPlaceUpdatesAndGeneration(t *testing.T) {
	load()
	registerNativeClasses()
	// Build standalone NSMenu bar objects (never mutate NSApplication.mainMenu off main thread).
	a := &App{}
	clicked := 0
	specs := []MenuSpec{{
		Title: "Kite",
		Items: []MenuItemSpec{
			{Title: "Quit", Selector: "terminate:", Shortcut: "q", Modifiers: ui.ModCmd, Key: "quit"},
			{Title: "Toggle", Shortcut: "t", Checked: false, Key: "toggle", OnClick: func() { clicked++ }},
			{Title: "Plain", Shortcut: "p", OnClick: func() { clicked += 10 }},
		},
	}}
	bar, tags, keyItems, retained := buildMenuBarWithKeys(specs, 0)
	defer release(bar)
	a.swapMenuRegistry(tags, keyItems, retained)

	gen := a.MenuGeneration()
	if gen == 0 {
		t.Fatal("menu generation should be non-zero after registry swap")
	}
	if !a.HasMenuItemKey(gen, "toggle") || a.HasMenuItemKey(gen+1, "toggle") || a.HasMenuItemKey(gen, "missing") {
		t.Fatal("HasMenuItemKey generation or key check failed")
	}

	sub := send(send(bar, "itemAtIndex:", 0), "submenu")
	qItem := send(sub, "itemAtIndex:", 0)
	if send(qItem, "target") != 0 || send(qItem, "action") != id(sel("terminate:")) {
		t.Fatalf("Quit selector item target=%v action mismatch", send(qItem, "target"))
	}
	if msgUint(qItem, sel("keyEquivalentModifierMask"))&nsKeyMaskCmd == 0 {
		t.Fatal("Quit selector item missing Cmd mask")
	}

	// In-place updates via generation-checked App methods.
	if !a.SetMenuItemChecked(gen, "toggle", true) {
		t.Fatal("SetMenuItemChecked returned false")
	}
	tItem := send(sub, "itemAtIndex:", 1)
	if sendInt(tItem, "state") != 1 {
		t.Fatalf("NSMenuItem state = %d, want 1 after SetChecked", sendInt(tItem, "state"))
	}
	if !a.SetMenuItemDisabled(gen, "toggle", true) {
		t.Fatal("SetMenuItemDisabled returned false")
	}
	if sendBool(sub, "autoenablesItems") != true {
		t.Fatal("expected autoenablesItems true for validation check")
	}
	if sendBool(0, "isEnabled") {
		// unreachable guard
	}
	// Use target-less validation function directly on the item with a delegate implementing validateMenuItem:.
	load()
	registerNativeClasses()
	delegateObj := alloc("KiteAppDelegate")
	defer release(delegateObj)
	if validateMenuItemEnabled(tItem) || sendBool(delegateObj, "validateMenuItem:", uintptr(tItem)) {
		t.Fatal("validateMenuItem: re-enabled an item disabled via MenuHandle SetDisabled")
	}
	if !a.SetMenuItemTitle(gen, "toggle", "Toggled") || goString(send(tItem, "title")) != "Toggled" {
		t.Fatalf("SetTitle failed, title=%q", goString(send(tItem, "title")))
	}

	// Second swap (SetMenu registry path): old generation handles must be rejected and old tags removed.
	oldToggleTag := sendInt(tItem, "tag")
	if oldToggleTag <= 0 {
		t.Fatal("toggle item had no menu callback tag")
	}
	bar2, tags2, ki2, ret2 := buildMenuBarWithKeys([]MenuSpec{{Title: "New", Items: []MenuItemSpec{{Title: "Only", OnClick: func() {}}}}}, 0)
	defer release(bar2)
	a.swapMenuRegistry(tags2, ki2, ret2)
	newGen := a.MenuGeneration()
	if newGen == gen {
		t.Fatal("menu generation did not change on second swap")
	}
	if a.SetMenuItemTitle(gen, "toggle", "Stale") || a.SetMenuItemChecked(gen, "toggle", false) || a.SetMenuItemDisabled(gen, "toggle", false) {
		t.Fatal("old-generation MenuHandle operations succeeded after menu replacement")
	}
	if a.HasMenuItemKey(newGen, "toggle") {
		t.Fatal("old menu key mapping leaked into new menu generation")
	}
	menuCallbackMu.Lock()
	_, oldTagStillLive := menuEntries[oldToggleTag]
	menuCallbackMu.Unlock()
	if oldTagStillLive {
		t.Fatal("old menu tag entry still present in menuEntries after menu replacement")
	}
	// Clean up registry entries created by this test.
	a.swapMenuRegistry(nil, nil, nil)
}
