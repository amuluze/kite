//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

func TestRealNSEventKeyDownCmdQDeliveredToOnKey(t *testing.T) {
	load()
	registerViewClass()

	msgSendRaw := mustSym(purego.RTLD_DEFAULT, "objc_msgSend")
	var makeKeyEvent func(cls id, s objc.SEL, typ int, loc NSPoint, flags uint, ts float64, winNum int, ctx id, chars, charsIgn id, isRep bool, code uint16) id
	purego.RegisterFunc(&makeKeyEvent, msgSendRaw)

	// keyCode 12 = 'q', NSEventTypeKeyDown = 10.
	cStr := nsString("q")
	defer release(cStr)
	ev := makeKeyEvent(class("NSEvent"), sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"),
		10, NSPoint{X: 10, Y: 10}, nsKeyMaskCmd, 0, 0, 0, cStr, cStr, false, 12)
	if ev == 0 {
		t.Fatal("failed to synthesize NSEvent Cmd+Q")
	}
	defer release(ev)

	view := msgInitRect(send(class("KiteView"), "alloc"), sel("initWithFrame:"), NSRect{Size: NSSize{Width: 200, Height: 100}})
	if view == 0 {
		t.Fatal("KiteView init failed")
	}
	defer release(view)

	var keys []ui.KeyEvent
	st := &viewState{}
	st.callbacks.OnKey = func(k ui.KeyEvent) { keys = append(keys, k) }
	viewStates.Store(uintptr(view), st)
	defer viewStates.Delete(uintptr(view))

	// If the old hardcoded activeApp.Quit() were still in keyDown: (or nil guard), either app terminates
	// or keys slice stays empty. Expect exactly one OnKey delivery with ModCmd and text "q".
	send(view, "keyDown:", uintptr(ev))
	if len(keys) != 1 || keys[0].Mods&ui.ModCmd == 0 || keys[0].Text != "q" {
		t.Fatalf("real NSEvent Cmd+Q not delivered to OnKey cleanly: %+v", keys)
	}

	// flagsChanged: with real NSEvent modifierFlags — construct flagsChanged NSEvent (type 12 = NSFlagsChanged).
	// Use pure uint ObjC object for flagsChanged modifierFlags (float return not needed).
	var gotMods []ui.Modifiers
	st.callbacks.OnModifiers = func(m ui.Modifiers) { gotMods = append(gotMods, m) }
	fev := makeFlagsEvent(nsKeyMaskShift | nsKeyMaskCmd)
	defer release(fev)
	send(view, "flagsChanged:", uintptr(fev))
	if len(gotMods) != 1 || gotMods[0]&ui.ModShift == 0 || gotMods[0]&ui.ModCmd == 0 {
		t.Fatalf("flagsChanged modifiers not synced: %+v", gotMods)
	}
}

func makeFlagsEvent(flags uint) id {
	msgSendRaw := mustSym(purego.RTLD_DEFAULT, "objc_msgSend")
	var makeKeyEvent func(cls id, s objc.SEL, typ int, loc NSPoint, f uint, ts float64, winNum int, ctx id, chars, charsIgn id, isRep bool, code uint16) id
	purego.RegisterFunc(&makeKeyEvent, msgSendRaw)
	c := nsString("")
	defer release(c)
	return makeKeyEvent(class("NSEvent"), sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"),
		12, NSPoint{}, flags, 0, 0, 0, c, c, false, 0)
}
