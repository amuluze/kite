//go:build darwin && !ios

package macos

import (
	"fmt"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

// runCustomAXBridgeSmoke runs on the OS main thread with a real hidden NSWindow
// and KiteView. It verifies native KiteAXElement roles, help/value, native
// setAccessibilityValue: writeback without initial side effects, node-ref action
// routing against stale cached arrays after snapshot index reorder, and native
// focus-loss release of custom pointer capture.
func runCustomAXBridgeSmoke(a *App, w *Window) error {
	savedCB := w.state.callbacks
	defer func() {
		cleanupViewAX(w.state)
		w.state.callbacks = savedCB
	}()

	customToggle := ui.NewSignal(false)
	toggleText := ui.NewSignal("0")
	textSig := ui.NewSignal("initial long AX string value to avoid tagged pointer")
	cfRetainCountFn := func(uintptr) int64 { return 0 }
	purego.RegisterFunc(&cfRetainCountFn, mustSym(purego.RTLD_DEFAULT, "CFGetRetainCount"))
	showEarly := ui.NewSignal(false)
	alwaysClicks, earlyClicks := 0, 0
	setCalls, lastSet := 0, ""
	setInitial := ui.NewSignal("initial")

	var customCaptureNode *ui.Node
	eng := ui.NewEngine(func() {
		ui.Column().Pad(4).Gap(4).Children(func() {
			ui.Show(showEarly, func() {
				ui.Column().Width(80).Height(24).Key("earlyBox").AccessibilityLabel("EarlyNode").OnClick(func() { earlyClicks++ })
			})
			ui.Column().Width(80).Height(24).Key("alwaysBox").AccessibilityLabel("AlwaysNode").OnClick(func() { alwaysClicks++ })
			ui.Column().Width(120).Height(26).Role(ui.AXRoleGroup).AccessibilityLabel("HintNode").AccessibilityHint("Custom help text")
			ui.Column().Width(120).Height(26).
				Role(ui.AXRoleSwitch).AccessibilityLabel("CustomToggle").
				AccessibilityValue(toggleText).
				OnClick(func() {
					customToggle.Update(func(v bool) bool { return !v })
					if customToggle.Peek() {
						toggleText.Set("1")
					} else {
						toggleText.Set("0")
					}
				})
			ui.Column().Width(160).Height(26).
				Role(ui.AXRoleTextField).AccessibilityLabel("CustomText").
				AccessibilityValue(textSig)
			ui.Column().Width(160).Height(26).
				Role(ui.AXRoleTextField).AccessibilityLabel("CountSetValue").
				AccessibilityValue(setInitial).
				OnAXSetValue(func(s string) bool {
					setCalls++
					lastSet = s
					setInitial.Set(s)
					return true
				})
			customCaptureNode = ui.Column().Width(90).Height(30).
				OnPointerDown(func(ev ui.PointerEvent) bool { return true })
		})
	}, 400, 320)
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	eng.SetInvalidator(func() { w.Invalidate() })
	eng.Scene(400, 320, 1)

	w.state.callbacks.OnAXSnapshot = eng.AccessibilitySnapshot
	w.state.callbacks.OnAXAction = eng.AccessibilityAction // set on purpose: production node-ref closures must prefer OnAXNodeAction
	w.state.callbacks.OnAXNodeAction = func(node *ui.Node, action, value string) bool {
		if action == "setValue" {
			return eng.AccessibilityNodeAction(node, action, value)
		}
		return eng.AccessibilityNodeAction(node, action)
	}
	w.state.callbacks.OnFocusLoss = func() { eng.HandleFocusLoss() }
	w.state.axCacheValid = false

	findElemByLabel := func(arr id, label string) id {
		n := sendInt(arr, "count")
		for i := 0; i < n; i++ {
			el := send(arr, "objectAtIndex:", uintptr(i))
			if goString(send(el, "accessibilityLabel")) == label {
				return el
			}
		}
		return 0
	}
	elemRole := func(el id) string { return goString(send(el, "accessibilityRole")) }

	arr1 := send(w.view, "accessibilityChildren")
	if arr1 == 0 {
		return fmt.Errorf("custom AX smoke: initial accessibilityChildren is nil")
	}
	if setCalls != 0 {
		return fmt.Errorf("custom AX smoke: initial build invoked SetValue callback %d times", setCalls)
	}

	swElem := findElemByLabel(arr1, "CustomToggle")
	txtElem := findElemByLabel(arr1, "CustomText")
	setElem := findElemByLabel(arr1, "CountSetValue")
	alwaysElem := findElemByLabel(arr1, "AlwaysNode")
	if swElem == 0 || txtElem == 0 || setElem == 0 || alwaysElem == 0 {
		return fmt.Errorf("custom AX smoke: expected accessible elements missing (sw=%x txt=%x set=%x always=%x)", swElem, txtElem, setElem, alwaysElem)
	}
	if r := elemRole(swElem); r != string(ui.AXRoleSwitch) {
		return fmt.Errorf("native AXSwitch role = %q, want AXSwitch", r)
	}
	if r := elemRole(txtElem); r != "AXTextField" {
		return fmt.Errorf("custom AXTextField role = %q, want AXTextField", r)
	}
	if initVal := send(txtElem, "accessibilityValue"); initVal == 0 || cfRetainCountFn(uintptr(initVal)) != 1 {
		var rc int64 = -1
		if initVal != 0 {
			rc = cfRetainCountFn(uintptr(initVal))
		}
		return fmt.Errorf("initial AX string value CFRetainCount = %d, want 1 (no extra retain leak)", rc)
	}
	if h := goString(send(swElem, "accessibilityHelp")); h != "" {
		// Hint not set on toggle -> help should be nil/empty.
		return fmt.Errorf("unexpected help text on toggle: %q", h)
	}

	if !sendBool(swElem, "accessibilityPerformPress") || !customToggle.Peek() {
		return fmt.Errorf("native press on custom AXSwitch failed: on=%v", customToggle.Peek())
	}
	swElem2 := findElemByLabel(send(w.view, "accessibilityChildren"), "CustomToggle")
	if swElem2 == 0 || goString(send(swElem2, "accessibilityValue")) != "1" {
		return fmt.Errorf("native toggle value not updated to 1 after press")
	}

	// Native setAccessibilityValue: on string value signal node (long heap string).
	wantSetVal := "typed via AX long string value"
	s1 := nsString(wantSetVal)
	send(txtElem, "setAccessibilityValue:", uintptr(s1))
	release(s1)
	if textSig.Peek() != wantSetVal {
		return fmt.Errorf("native setAccessibilityValue: did not write text signal: %q", textSig.Peek())
	}
	gotVal := send(txtElem, "accessibilityValue")
	if got := goString(gotVal); got != wantSetVal {
		return fmt.Errorf("immediate accessibilityValue readback = %q, want %q", got, wantSetVal)
	}
	if rc := cfRetainCountFn(uintptr(gotVal)); rc != 1 {
		return fmt.Errorf("post-setValue AX string value CFRetainCount = %d, want 1", rc)
	}
	// Signal write invalidated native AX cache via engine invalidator.
	if w.state.axCacheValid {
		return fmt.Errorf("native setAccessibilityValue: did not invalidate AX cache")
	}
	// Custom OnAXSetValue handler node.
	s2 := nsString("handler-value")
	send(setElem, "setAccessibilityValue:", uintptr(s2))
	release(s2)
	if setCalls != 1 || lastSet != "handler-value" || goString(send(setElem, "accessibilityValue")) != "handler-value" {
		return fmt.Errorf("OnAXSetValue bridge mismatch: calls=%d last=%q axVal=%q", setCalls, lastSet, goString(send(setElem, "accessibilityValue")))
	}

	// Hint propagation via setAccessibilityHelp:/accessibilityHelp.
	hintElem := findElemByLabel(send(w.view, "accessibilityChildren"), "HintNode")
	if hintElem == 0 || goString(send(hintElem, "accessibilityHelp")) != "Custom help text" {
		tHint := ""
		if hintElem != 0 {
			tHint = goString(send(hintElem, "accessibilityHelp"))
		}
		return fmt.Errorf("native accessibilityHelp hint mismatch: got %q", tHint)
	}

	// Node-ref stability against cached native element after snapshot reorder.
	arrFresh := send(w.view, "accessibilityChildren")
	alwaysCached := findElemByLabel(arrFresh, "AlwaysNode")
	if alwaysCached == 0 {
		return fmt.Errorf("rebuilt AlwaysNode element missing")
	}
	showEarly.Set(true) // inserts EarlyNode BEFORE AlwaysNode in tree and snapshot
	// Keep native AX cache pinned on the pre-toggle cached array/elements while
	// refreshing engine's internal index table by taking a snapshot directly.
	w.state.axCacheValid = true
	_ = eng.AccessibilitySnapshot()
	if !sendBool(alwaysCached, "accessibilityPerformPress") || alwaysClicks != 1 || earlyClicks != 0 {
		return fmt.Errorf("node-ref AX press on stale cached element hit wrong node: always=%d early=%d (want 1/0)", alwaysClicks, earlyClicks)
	}

	// Native focus loss releases custom pointer capture (both resignFirstResponder and windowDidResignKey:).
	eng2FocusCount := 0
	w.state.callbacks.OnFocusLoss = func() {
		eng2FocusCount++
		eng.HandleFocusLoss()
	}
	capBounds := customCaptureNode.Bounds()
	eng.HandleMouseDown(capBounds.X+5, capBounds.Y+5, 0)
	if eng.PointerCapture() != customCaptureNode {
		return fmt.Errorf("precondition custom pointer capture failed")
	}
	send(w.view, "resignFirstResponder")
	if eng.PointerCapture() != nil || eng2FocusCount != 1 {
		return fmt.Errorf("resignFirstResponder did not release capture: cap=%v focusCalls=%d", eng.PointerCapture(), eng2FocusCount)
	}

	eng.HandleMouseDown(capBounds.X+5, capBounds.Y+5, 0)
	if eng.PointerCapture() != customCaptureNode {
		return fmt.Errorf("re-acquire custom pointer capture failed")
	}
	noteS := nsString("NSWindowDidResignKeyNotification")
	note := send(class("NSNotification"), "notificationWithName:object:", uintptr(noteS), uintptr(w.ns))
	release(noteS)
	if note != 0 {
		send(a.delegate, "windowDidResignKey:", uintptr(note))
	}
	if eng.PointerCapture() != nil || eng2FocusCount < 2 {
		return fmt.Errorf("windowDidResignKey: did not release capture: cap=%v focusCalls=%d note=%x", eng.PointerCapture(), eng2FocusCount, note)
	}

	return nil
}
