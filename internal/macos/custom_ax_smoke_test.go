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

	var findElemByLabel func(arr id, label string) id
	findElemByLabel = func(arr id, label string) id {
		if arr == 0 {
			return 0
		}
		n := sendInt(arr, "count")
		for i := 0; i < n; i++ {
			el := send(arr, "objectAtIndex:", uintptr(i))
			if goString(send(el, "accessibilityLabel")) == label {
				return el
			}
		}
		// Recurse into nested container children (AXList/AXRow, AXTabGroup/AXTab).
		for i := 0; i < n; i++ {
			el := send(arr, "objectAtIndex:", uintptr(i))
			if hit := findElemByLabel(send(el, "accessibilityChildren"), label); hit != 0 {
				return hit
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

	// Native flagsChanged: selector forwards modifierFlags through OnModifiers.
	{
		if !sendBool(w.view, "respondsToSelector:", uintptr(sel("flagsChanged:"))) {
			return fmt.Errorf("KiteView does not respond to flagsChanged:")
		}
		nsApp := send(class("NSApplication"), "sharedApplication")
		if nsApp != 0 && sendBool(nsApp, "respondsToSelector:", uintptr(sel("modifierFlags"))) {
			modCalls := 0
			lastMods := ui.Modifiers(0)
			w.state.callbacks.OnModifiers = func(m ui.Modifiers) {
				modCalls++
				lastMods = m
			}
			send(w.view, "flagsChanged:", uintptr(nsApp))
			if modCalls != 1 || lastMods != modifiersFromFlags(msgUint(nsApp, sel("modifierFlags"))) {
				return fmt.Errorf("flagsChanged: OnModifiers wiring failed: calls=%d mods=%v", modCalls, lastMods)
			}
			w.state.callbacks.OnModifiers = nil
		}
	}

	// Virtual List native bridge: AXList/AXRow roles, AXSelected and 0-based AXIndex
	// on KiteAXElement plus native accessibilityPerformPress selection routing.
	{
		items := make([]string, 500)
		for i := range items {
			items[i] = fmt.Sprintf("log-row-%d", i)
		}
		selL := ui.NewSignal(2)
		engL := ui.NewEngine(func() {
			ui.List(items, func(s string) string { return s }, func(lr ui.ListRow[string]) {
				ui.Text(lr.Item)
			}).RowHeight(20).Overscan(2).Selection(selL).Width(240).Height(100)
		}, 400, 320)
		defer engL.Close()
		engL.SetTextMeasurer(TextMeasurer{})
		engL.SetTheme(ui.DefaultTheme)
		engL.SetInvalidator(func() { w.Invalidate() })
		engL.Scene(400, 320, 1)

		w.state.callbacks.OnAXSnapshot = engL.AccessibilitySnapshot
		w.state.callbacks.OnAXNodeAction = func(node *ui.Node, action, value string) bool {
			return engL.AccessibilityNodeAction(node, action, value)
		}
		w.state.axCacheValid = false

		arrL := send(w.view, "accessibilityChildren")
		listFound := false
		row2, row3, row4 := id(0), id(0), id(0)
		var listEl id
		for i := 0; i < int(sendInt(arrL, "count")); i++ {
			el := send(arrL, "objectAtIndex:", uintptr(i))
			if elemRole(el) == string(ui.AXRoleList) {
				listFound = true
				listEl = el
				break
			}
		}
		// AXRow elements are nested children of AXList (not top-level roots).
		rowsArr := id(0)
		if listEl != 0 {
			rowsArr = send(listEl, "accessibilityChildren")
		}
		nL := sendInt(rowsArr, "count")
		if nL > 30 || nL < 3 {
			return fmt.Errorf("native AXList row children count = %d, want window-bounded (3..30)", nL)
		}
		for i := 0; i < nL; i++ {
			el := send(rowsArr, "objectAtIndex:", uintptr(i))
			if elemRole(el) == string(ui.AXRoleRow) {
				if uintptr(send(el, "accessibilityParent")) != uintptr(listEl) {
					return fmt.Errorf("nested AXRow accessibilityParent does not point to containing AXList")
				}
				switch lbl := goString(send(el, "accessibilityLabel")); lbl {
				case "log-row-2":
					row2 = el
				case "log-row-3":
					row3 = el
				case "log-row-4":
					row4 = el
				}
			}
		}
		isSelNative := func(el id) bool {
			if el == 0 {
				return false
			}
			if sendBool(el, "respondsToSelector:", uintptr(sel("isAccessibilitySelected"))) {
				return sendBool(el, "isAccessibilitySelected")
			}
			return sendBool(el, "accessibilitySelected")
		}
		if !listFound || row2 == 0 || row3 == 0 || row4 == 0 {
			return fmt.Errorf("native List AX elements missing: list=%v row2=%x row3=%x row4=%x count=%d", listFound, row2, row3, row4, nL)
		}
		if !isSelNative(row2) || isSelNative(row3) {
			return fmt.Errorf("native AXSelected initial mismatch: row2=%v row3=%v want true,false", isSelNative(row2), isSelNative(row3))
		}
		if sendBool(row2, "respondsToSelector:", uintptr(sel("setAccessibilityIndex:"))) {
			if idxVal := sendInt(row2, "accessibilityIndex"); idxVal != 2 {
				return fmt.Errorf("native AXIndex for row index 2 = %d, want 0-based 2", idxVal)
			}
		}

		// Native press on row 4 selects index 4 and updates native AXSelected.
		if !sendBool(row4, "accessibilityPerformPress") || selL.Peek() != 4 {
			return fmt.Errorf("native press on AXRow-4 failed: sel=%d want 4", selL.Peek())
		}
		w.state.axCacheValid = false
		arrL2 := send(w.view, "accessibilityChildren")
		row4New := findElemByLabel(arrL2, "log-row-4")
		row2New := findElemByLabel(arrL2, "log-row-2")
		if row4New == 0 || row2New == 0 || !isSelNative(row4New) || isSelNative(row2New) {
			return fmt.Errorf("native AXSelected after press mismatch: row4=%v row2=%v (want true,false)", isSelNative(row4New), isSelNative(row2New))
		}
	}

	return nil
}
