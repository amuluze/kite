//go:build darwin && !ios

package macos

import "testing"

func TestMenuItemValidationCombinesStaticAndDynamicState(t *testing.T) {
	load()
	registerNativeClasses()
	target := alloc("KiteAppDelegate")
	if target == 0 {
		t.Fatal("KiteAppDelegate allocation failed")
	}
	defer release(target)

	dynamicOK := true
	specs := []MenuItemSpec{
		{Title: "Dynamic", OnClick: func() {}, Validate: func() bool { return dynamicOK }},
		{Title: "StaticOff", Disabled: true, OnClick: func() {}, Validate: func() bool { return true }},
		{Title: "CustomOn", OnClick: func() {}},
	}
	menu, tags := buildContextMenu(specs, target)
	defer release(menu)
	defer clearMenuTags(tags)

	item0 := send(menu, "itemAtIndex:", 0)
	item1 := send(menu, "itemAtIndex:", 1)
	item2 := send(menu, "itemAtIndex:", 2)

	// KiteAppDelegate implements validateMenuItem: natively.
	if !sendBool(target, "respondsToSelector:", uintptr(sel("validateMenuItem:"))) {
		t.Fatal("KiteAppDelegate must respond to validateMenuItem:")
	}

	if !sendBool(target, "validateMenuItem:", uintptr(item0)) || !sendBool(item0, "isEnabled") {
		t.Fatal("Dynamic item should validate enabled initially")
	}
	dynamicOK = false
	if sendBool(target, "validateMenuItem:", uintptr(item0)) || sendBool(item0, "isEnabled") {
		t.Fatal("Dynamic item should validate disabled after state flip")
	}
	dynamicOK = true
	if !sendBool(target, "validateMenuItem:", uintptr(item0)) || !sendBool(item0, "isEnabled") {
		t.Fatal("Dynamic item should re-enable")
	}

	// Static Disabled always wins over a true validator.
	if sendBool(target, "validateMenuItem:", uintptr(item1)) || sendBool(item1, "isEnabled") {
		t.Fatal("Static Disabled item must stay disabled during validation")
	}
	if !sendBool(target, "validateMenuItem:", uintptr(item2)) {
		t.Fatal("Plain custom item without validator should validate enabled")
	}

	// After tag cleanup, validation leaves isEnabled untouched and never runs stale closures.
	dynamicOK = false
	clearMenuTags(tags)
	validateMenuItemEnabled(item0)
	if !sendBool(item0, "isEnabled") {
		t.Fatal("cleaned tag item should keep last isEnabled state without invoking stale validator")
	}
}
