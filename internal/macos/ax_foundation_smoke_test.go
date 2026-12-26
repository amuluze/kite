//go:build darwin && !ios

package macos

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

type axPostedRecord struct {
	elem id
	name string
}

// runAXFoundationBridgeSmoke runs on the OS main thread with a real hidden NSWindow
// and KiteView. It verifies AX element object identity persistence across
// invalidations and child insertion, live value/label updates on previously
// held element references, diff-based accessibility notifications without idle
// spam, two-way focused state bridging and screen-space accessibilityHitTest:.
func runAXFoundationBridgeSmoke(a *App, w *Window) error {
	savedCB := w.state.callbacks
	defer func() {
		cleanupViewAX(w.state)
		w.state.callbacks = savedCB
	}()

	savedPost := axPostNotification
	defer func() { axPostNotification = savedPost }()
	var posted []axPostedRecord
	axPostNotification = func(element id, notification string) {
		posted = append(posted, axPostedRecord{elem: element, name: notification})
	}
	hasNotif := func(elem id, name string) bool {
		for _, r := range posted {
			if (elem == 0 || r.elem == elem) && r.name == name {
				return true
			}
		}
		return false
	}
	countNotif := func(name string) int {
		n := 0
		for _, r := range posted {
			if r.name == name {
				n++
			}
		}
		return n
	}

	axValSig := ui.NewSignal("v1-initial-heap-value")
	showExtra := ui.NewSignal(false)
	var liveNode, btnNode, inputNode *ui.Node
	eng := ui.NewEngine(func() {
		ui.Column().Pad(6).Gap(6).Children(func() {
			ui.Show(showExtra, func() {
				ui.Column().Width(120).Height(22).Role(ui.AXRoleStaticText).AccessibilityLabel("ExtraInsertedNode")
			})
			liveNode = ui.Column().Width(180).Height(28).Role(ui.AXRoleGroup).
				AccessibilityLabel("LiveValueBox").AccessibilityValue(axValSig)
			btnNode = ui.Button("FocusButton").AccessibilityLabel("AXFocusButton").Width(140).Height(28)
			inputNode = ui.TextInput(ui.NewSignal("abc")).AccessibilityLabel("AXFocusInput").Width(160).Height(26)
		})
	}, 380, 260)
	defer eng.Close()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	eng.SetInvalidator(func() { w.Invalidate() })
	eng.Scene(380, 260, 1)

	w.state.callbacks.OnAXSnapshot = eng.AccessibilitySnapshot
	w.state.callbacks.OnAXNodeAction = func(node *ui.Node, action, value string) bool {
		if action == "setValue" {
			return eng.AccessibilityNodeAction(node, action, value)
		}
		return eng.AccessibilityNodeAction(node, action)
	}
	w.state.callbacks.OnAXFocusedNode = func() *ui.Node { return eng.Focused() }
	w.state.axCacheValid = false

	findByLabel := func(arr id, label string) id {
		n := sendInt(arr, "count")
		for i := 0; i < n; i++ {
			el := send(arr, "objectAtIndex:", uintptr(i))
			if goString(send(el, "accessibilityLabel")) == label {
				return el
			}
		}
		return 0
	}
	valueStr := func(el id) string {
		v := send(el, "accessibilityValue")
		if v == 0 {
			return ""
		}
		return goString(send(v, "description"))
	}

	// 1. Initial build creates pool elements.
	arr1 := send(w.view, "accessibilityChildren")
	liveEl1 := findByLabel(arr1, "LiveValueBox")
	btnEl1 := findByLabel(arr1, "AXFocusButton")
	inEl1 := findByLabel(arr1, "AXFocusInput")
	if liveEl1 == 0 || btnEl1 == 0 || inEl1 == 0 {
		tFail := fmt.Sprintf("live=%x btn=%x input=%x", liveEl1, btnEl1, inEl1)
		return fmt.Errorf("initial pool elements missing: %s", tFail)
	}
	initCount := int(sendInt(arr1, "count"))

	// 2. Application-driven value & label changes update HELD old element refs
	// before re-querying accessibilityChildren, and post targeted notifications.
	posted = nil
	axValSig.Set("v2-after-invalidate-heap-value")
	w.Invalidate()
	if got := valueStr(liveEl1); got != "v2-after-invalidate-heap-value" {
		return fmt.Errorf("held element ref stale value after app signal change = %q, want %q", got, "v2-after-invalidate-heap-value")
	}
	if !hasNotif(liveEl1, "NSAccessibilityValueChangedNotification") {
		return fmt.Errorf("expected NSAccessibilityValueChangedNotification on %x, posted=%+v", liveEl1, posted)
	}
	liveNode.AccessibilityLabel("LiveValueBoxRenamed")
	w.Invalidate()
	if got := goString(send(liveEl1, "accessibilityLabel")); got != "LiveValueBoxRenamed" {
		return fmt.Errorf("held element ref stale label = %q, want LiveValueBoxRenamed", got)
	}
	if !hasNotif(liveEl1, "NSAccessibilityTitleChangedNotification") {
		return fmt.Errorf("expected NSAccessibilityTitleChangedNotification on %x", liveEl1)
	}

	// Also verify the wake selector path (kiteInvalidate:) syncs pool in place.
	axValSig.Set("v3-from-kiteInvalidate-heap-value")
	send(w.view, "kiteInvalidate:", 0)
	if got := valueStr(liveEl1); got != "v3-from-kiteInvalidate-heap-value" {
		return fmt.Errorf("kiteInvalidate: path did not update held element value: got %q", got)
	}

	// Pool object identity persists across rebuild and conditional insertion.
	arr2 := send(w.view, "accessibilityChildren")
	liveEl2 := findByLabel(arr2, "LiveValueBoxRenamed")
	if uintptr(liveEl2) != uintptr(liveEl1) {
		return fmt.Errorf("AX element identity not stable across rebuild: before=%x after=%x", liveEl1, liveEl2)
	}
	posted = nil
	showExtra.Set(true)
	w.Invalidate()
	arr3 := send(w.view, "accessibilityChildren")
	if got := int(sendInt(arr3, "count")); got != initCount+1 {
		return fmt.Errorf("after inserting ExtraInsertedNode count=%d, want %d", got, initCount+1)
	}
	if findByLabel(arr3, "ExtraInsertedNode") == 0 {
		return fmt.Errorf("ExtraInsertedNode missing in rebuilt accessibilityChildren")
	}
	if findByLabel(arr3, "LiveValueBoxRenamed") == 0 || uintptr(findByLabel(arr3, "LiveValueBoxRenamed")) != uintptr(liveEl1) {
		return fmt.Errorf("surviving pool element replaced when sibling inserted")
	}
	if !hasNotif(w.view, "NSAccessibilityLayoutChangedNotification") {
		return fmt.Errorf("expected NSAccessibilityLayoutChangedNotification on view after child insertion")
	}

	// Removing inserted node prunes its pool entry, posts LayoutChanged and keeps surviving ids.
	posted = nil
	showExtra.Set(false)
	w.Invalidate()
	arrPruned := send(w.view, "accessibilityChildren")
	if !hasNotif(w.view, "NSAccessibilityLayoutChangedNotification") {
		return fmt.Errorf("expected LayoutChanged notification on child removal")
	}
	if findByLabel(arrPruned, "ExtraInsertedNode") != 0 {
		return fmt.Errorf("ExtraInsertedNode still present after Show(false)")
	}
	if len(w.state.axPool) != int(sendInt(arrPruned, "count")) {
		return fmt.Errorf("pool map size = %d, want equal to current children count %d", len(w.state.axPool), sendInt(arrPruned, "count"))
	}
	if got := findByLabel(arrPruned, "LiveValueBoxRenamed"); uintptr(got) != uintptr(liveEl1) {
		return fmt.Errorf("surviving pool element changed after sibling removal: %x -> %x", liveEl1, got)
	}

	// Idle invalidation with unchanged snapshot emits zero notifications.
	posted = nil
	w.Invalidate()
	w.Invalidate()
	_ = send(w.view, "accessibilityChildren")
	if len(posted) != 0 {
		return fmt.Errorf("unchanged idle invalidation posted %d notifications (want 0): %+v", len(posted), posted)
	}

	// 3. Two-way focus bridging: AX->Engine and Engine->AX on held refs.
	posted = nil
	btnAX := findByLabel(send(w.view, "accessibilityChildren"), "AXFocusButton")
	inAX := findByLabel(send(w.view, "accessibilityChildren"), "AXFocusInput")
	if sendBool(btnAX, "accessibilityFocused") {
		return fmt.Errorf("button AX unexpectedly focused initially")
	}
	send(btnAX, "setAccessibilityFocused:", boolArg(true))
	if eng.Focused() != btnNode {
		return fmt.Errorf("setAccessibilityFocused: did not move engine focus to button: focused=%v want %v", eng.Focused(), btnNode)
	}
	if !sendBool(btnAX, "accessibilityFocused") {
		return fmt.Errorf("accessibilityFocused false right after setAccessibilityFocused:YES")
	}
	if countNotif("NSAccessibilityFocusedUIElementChangedNotification") == 0 {
		return fmt.Errorf("expected FocusedUIElementChanged notification after AX focus set")
	}

	// App-driven focus change updates held AX refs and notifies VoiceOver.
	posted = nil
	inputNode.Focus()
	w.Invalidate()
	if eng.Focused() != inputNode {
		return fmt.Errorf("inputNode.Focus() did not focus input")
	}
	if sendBool(btnAX, "accessibilityFocused") || !sendBool(inAX, "accessibilityFocused") {
		return fmt.Errorf("held AX focus flags stale after app focus move: btn=%v in=%v",
			sendBool(btnAX, "accessibilityFocused"), sendBool(inAX, "accessibilityFocused"))
	}
	if !hasNotif(inAX, "NSAccessibilityFocusedUIElementChangedNotification") && !hasNotif(0, "NSAccessibilityFocusedUIElementChangedNotification") {
		return fmt.Errorf("expected FocusedUIElementChanged notification on focus move")
	}

	// Exercise real NSAccessibilityPostNotification C symbol once via purego (no crash).
	defaultAXPostNotification(liveEl1, axNotifValueChanged)

	// 4. accessibilityHitTest: with screen-space points.
	var hitFn func(obj id, s objc.SEL, p NSPoint) id
	purego.RegisterFunc(&hitFn, msgSendAddr)
	frame := msgRect(btnAX, sel("accessibilityFrame"))
	pt := NSPoint{X: frame.Origin.X + frame.Size.Width/2, Y: frame.Origin.Y + frame.Size.Height/2}
	hit := hitFn(w.view, sel("accessibilityHitTest:"), pt)
	if hit == 0 || goString(send(hit, "accessibilityLabel")) != "AXFocusButton" {
		lbl := ""
		if hit != 0 {
			lbl = goString(send(hit, "accessibilityLabel"))
		}
		return fmt.Errorf("accessibilityHitTest: at button center = %x label=%q, want AXFocusButton", hit, lbl)
	}
	liveFrame := msgRect(liveEl1, sel("accessibilityFrame"))
	livePt := NSPoint{X: liveFrame.Origin.X + liveFrame.Size.Width/2, Y: liveFrame.Origin.Y + liveFrame.Size.Height/2}
	liveHit := hitFn(w.view, sel("accessibilityHitTest:"), livePt)
	if liveHit == 0 || goString(send(liveHit, "accessibilityLabel")) != "LiveValueBoxRenamed" {
		return fmt.Errorf("accessibilityHitTest: at live box center hit wrong element: %x", liveHit)
	}
	outside := hitFn(w.view, sel("accessibilityHitTest:"), NSPoint{X: -999999, Y: -999999})
	if outside != 0 {
		return fmt.Errorf("accessibilityHitTest: far outside screen returned %x, want nil", outside)
	}

	_ = a
	return nil
}
