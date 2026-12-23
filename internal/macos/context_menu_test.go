//go:build darwin && !ios

package macos

import "testing"

func TestContextMenuBuilderAndRightMouseSelector(t *testing.T) {
	load()
	registerNativeClasses()
	if !sendBool(class("KiteView"), "instancesRespondToSelector:", uintptr(sel("rightMouseDown:"))) {
		t.Fatal("KiteView does not implement rightMouseDown:")
	}
	target := alloc("KiteAppDelegate")
	defer release(target)
	called := 0
	specs := []MenuItemSpec{
		{Title: "Inspect", OnClick: func() { called++ }},
		{Separator: true},
	}
	menu, tags := buildContextMenu(specs, target)
	defer release(menu)
	defer clearMenuTags(tags)
	if menu == 0 || sendInt(menu, "numberOfItems") != 2 {
		t.Fatalf("context menu items = %d, want 2", sendInt(menu, "numberOfItems"))
	}
	item0 := send(menu, "itemAtIndex:", 0)
	if goString(send(item0, "title")) != "Inspect" {
		t.Fatalf("context menu title = %q", goString(send(item0, "title")))
	}
	send(target, "kiteMenuItemAction:", uintptr(item0))
	if called != 1 {
		t.Fatalf("context menu action calls = %d, want 1", called)
	}
}
