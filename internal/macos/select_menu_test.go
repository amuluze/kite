//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestSelectMenuSpecsRegistrationAndAnchor(t *testing.T) {
	load()
	registerNativeClasses()
	if msgPopUpMenu == nil {
		t.Fatal("msgPopUpMenu typed function was not registered")
	}
	if !sendBool(class("NSMenu"), "instancesRespondToSelector:", uintptr(sel("popUpMenuPositioningItem:atLocation:inView:"))) {
		t.Fatal("NSMenu lacks popUpMenuPositioningItem:atLocation:inView: selector")
	}
	pt := selectMenuAnchor(200, ui.Rect{X: 12, Y: 30, W: 100, H: 28})
	if pt.X != 12 || pt.Y != 142 {
		t.Fatalf("select anchor point = %+v, want X=12 Y=142", pt)
	}

	target := alloc("KiteAppDelegate")
	defer release(target)
	chosen, picked := -1, false
	specs := selectMenuSpecs([]string{"Alpha", "Beta", "Gamma"}, 1, func(i int) {
		chosen, picked = i, true
	})
	menu, tags := buildContextMenu(specs, target)
	defer release(menu)
	defer clearMenuTags(tags)
	if menu == 0 || sendInt(menu, "numberOfItems") != 3 {
		t.Fatalf("select menu item count = %d, want 3", sendInt(menu, "numberOfItems"))
	}
	for i := 0; i < 3; i++ {
		item := send(menu, "itemAtIndex:", uintptr(i))
		wantState := 0
		if i == 1 {
			wantState = 1
		}
		if got := sendInt(item, "state"); got != wantState {
			t.Fatalf("item %d state = %d, want %d", i, got, wantState)
		}
	}
	item2 := send(menu, "itemAtIndex:", 2)
	send(target, "kiteMenuItemAction:", uintptr(item2))
	if !picked || chosen != 2 {
		t.Fatalf("select menu item callback = chosen %d picked %v, want 2/true", chosen, picked)
	}

	var nilW *Window
	if idx, ok := nilW.ShowSelectMenu(ui.Rect{}, []string{"A"}, 0); ok || idx != 0 {
		t.Fatalf("nil Window.ShowSelectMenu = %d/%v, want 0/false", idx, ok)
	}
}
