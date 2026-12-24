//go:build darwin && !ios

package macos

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

func menuEntriesCountForTest() int {
	menuCallbackMu.Lock()
	defer menuCallbackMu.Unlock()
	return len(menuEntries)
}

func runV07DesktopIntegrationSmoke(a *App, sw *Window, pumpRunLoop func(float64)) error {
	// 1) StatusItem creation, menu replacement tag cleanup and Close idempotency.
	beforeTags := menuEntriesCountForTest()
	si, err := a.NewStatusItem(StatusItemOptions{
		Title:   "KiteSB",
		Tooltip: "Kite status",
		Menus:   []MenuSpec{{Title: "Tray", Items: []MenuItemSpec{{Title: "Act", Shortcut: "s", OnClick: func() {}}}}},
	})
	if err != nil {
		return fmt.Errorf("NewStatusItem failed: %w", err)
	}
	if si.Handle() == 0 || menuEntriesCountForTest() != beforeTags+1 {
		si.Close()
		return fmt.Errorf("StatusItem created with handle=%v tag count=%d (want %d)", si.Handle(), menuEntriesCountForTest(), beforeTags+1)
	}
	si.SetTitle("KiteSB2")
	if btn := send(si.si, "button"); btn == 0 || goString(send(btn, "title")) != "KiteSB2" {
		si.Close()
		return fmt.Errorf("StatusItem SetTitle did not update button title")
	}
	// Replace menu with 2 items: old tag cleared, new count = before+2.
	if err := si.SetMenu([]MenuSpec{{Items: []MenuItemSpec{
		{Title: "A2", OnClick: func() {}},
		{Title: "B2", OnClick: func() {}},
	}}}); err != nil {
		si.Close()
		return err
	}
	if got := menuEntriesCountForTest(); got != beforeTags+2 {
		si.Close()
		return fmt.Errorf("StatusItem menu replacement leaked old tags: menuEntries=%d want %d", got, beforeTags+2)
	}
	si.Close()
	si.Close() // idempotent
	if si.Handle() != 0 || menuEntriesCountForTest() != beforeTags {
		return fmt.Errorf("StatusItem Close did not release item/tags: handle=%v tags=%d (base %d)", si.Handle(), menuEntriesCountForTest(), beforeTags)
	}
	if err := si.SetMenu([]MenuSpec{{Title: "X"}}); err == nil {
		return fmt.Errorf("closed StatusItem SetMenu should return error")
	}

	// 2) PickColor target-action configuration and change callback without leaving visible panel on screen.
	if err := sw.PickColor(ui.RGB(200, 100, 50), nil); err == nil {
		return fmt.Errorf("PickColor with nil onChange must error")
	}
	var gotColor ui.Color
	colorCalls := 0
	if err := sw.PickColor(ui.RGB(200, 100, 50), func(c ui.Color) { colorCalls++; gotColor = c }); err != nil {
		return fmt.Errorf("PickColor failed: %w", err)
	}
	panel := send(class("NSColorPanel"), "sharedColorPanel")
	// Order out immediately in same runloop turn before any display cycle.
	send(panel, "orderOut:", 0)
	if send(panel, "target") != a.delegate || send(panel, "action") != id(sel("kiteColorPanelChanged:")) {
		return fmt.Errorf("PickColor target/action mismatch: target=%v action=%v", send(panel, "target"), send(panel, "action"))
	}
	if sendBool(panel, "isVisible") {
		return fmt.Errorf("color panel remained visible after orderOut before runloop")
	}
	msgSetColor(panel, sel("setColor:"), nsColor(ui.RGB(10, 200, 30)))
	send(a.delegate, "kiteColorPanelChanged:", uintptr(panel))
	if colorCalls < 1 || gotColor.G < 0.65 || gotColor.R > 0.2 || gotColor.B > 0.3 {
		return fmt.Errorf("PickColor change callback got calls=%d color=%+v, want green-dominant color", colorCalls, gotColor)
	}
	callsBeforeClear := colorCalls
	ClearColorPanelCallback(sw)
	send(a.delegate, "kiteColorPanelChanged:", uintptr(panel))
	if colorCalls != callsBeforeClear {
		return fmt.Errorf("color callback fired after ClearColorPanelCallback: before=%d after=%d", callsBeforeClear, colorCalls)
	}

	// 3) File drag-out argument & prior-event guards (no session started without mouse event).
	if err := sw.StartFileDrag(nil, ""); err == nil {
		return fmt.Errorf("StartFileDrag(nil) must error")
	}
	if err := sw.StartFileDrag([]string{""}, ""); err == nil {
		return fmt.Errorf("StartFileDrag with empty path must error")
	}
	if err := sw.StartFileDrag([]string{"/tmp/v07-file.txt"}, ""); err == nil || !strings.Contains(err.Error(), "mouse press") {
		return fmt.Errorf("StartFileDrag without prior mouse press must error mentioning mouse press, got %v", err)
	}

	// 4) Invoke custom preview imageComponentsProvider block through native block ABI to verify components array.
	items, err := buildFileDragItems([]string{"/tmp/v07-a.txt", "/tmp/v07-b.txt"}, "2 files")
	if err != nil {
		return err
	}
	defer release(items)
	it0 := send(items, "objectAtIndex:", 0)
	msgSendAddrLocal := mustSym(purego.RTLD_DEFAULT, "objc_msgSend")
	var msgObjAsPtr func(obj id, s objc.SEL) unsafe.Pointer
	purego.RegisterFunc(&msgObjAsPtr, msgSendAddrLocal)
	bptr := msgObjAsPtr(it0, sel("imageComponentsProvider"))
	if bptr == nil {
		return fmt.Errorf("custom preview item missing provider block")
	}
	// Block ABI: function pointer at offset 16; invoke with block as first arg.
	invokeFn := *(*uintptr)(unsafe.Add(bptr, 16))
	r, _, _ := purego.SyscallN(invokeFn, uintptr(bptr))
	arr := id(r)
	if arr == 0 {
		return fmt.Errorf("imageComponentsProvider block returned nil array")
	}
	// Returned object from provider block may be autoreleased or retained depending on call; retain/release symmetric check via count only.
	count := sendInt(arr, "count")
	if count < 1 {
		return fmt.Errorf("imageComponentsProvider block returned %d components, want >= 1", count)
	}
	pumpRunLoop(0.03)
	return nil
}
