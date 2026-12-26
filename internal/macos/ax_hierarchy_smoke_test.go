//go:build darwin && !ios

package macos

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

// runAXHierarchyBridgeSmoke verifies native AppKit collection hierarchy:
// KiteView exposes AXTabGroup/AXList containers at top level, each container's
// accessibilityChildren holds AXTab/AXRow elements whose accessibilityParent
// points back to the container, pooled identities survive rebuilds, pressing an
// AXTab activates that exact tab in Engine state, and hit testing finds AXTab.
func runAXHierarchyBridgeSmoke(a *App, w *Window) error {
	savedCB := w.state.callbacks
	defer func() {
		cleanupViewAX(w.state)
		w.state.callbacks = savedCB
	}()

	tabSel := ui.NewSignal("T-One")
	listSel := ui.NewSignal(0)
	items := []string{"item-a", "item-b", "item-c", "item-d", "item-e"}
	eng := ui.NewEngine(func() {
		ui.Column().Pad(6).Gap(8).Children(func() {
			ui.Tabs([]string{"T-One", "T-Two", "T-Three"}, tabSel).Width(360).Height(34).Key("axh-tabs")
			ui.List(items, func(s string) string { return s }, func(r ui.ListRow[string]) {
				ui.Text(r.Item()).Height(24)
			}).RowHeight(24).Height(140).Width(220).Selection(listSel).Key("axh-list")
		})
	}, 420, 260)
	defer eng.Close()
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	eng.SetInvalidator(func() { w.Invalidate() })
	eng.Scene(420, 260, 1)

	w.state.callbacks.OnAXSnapshot = eng.AccessibilitySnapshot
	w.state.callbacks.OnAXAction = eng.AccessibilityAction
	w.state.callbacks.OnAXNodeAction = func(node *ui.Node, action, value string) bool {
		if action == "setValue" {
			return eng.AccessibilityNodeAction(node, action, value)
		}
		return eng.AccessibilityNodeAction(node, action)
	}
	w.state.callbacks.OnAXFocusedNode = func() *ui.Node { return eng.Focused() }
	w.state.axCacheValid = false

	elemRole := func(el id) string { return goString(send(el, "accessibilityRole")) }
	childArray := func(el id) id { return send(el, "accessibilityChildren") }
	findRoleTop := func(role ui.AXRole) id {
		arr := send(w.view, "accessibilityChildren")
		n := int(sendInt(arr, "count"))
		for i := 0; i < n; i++ {
			el := send(arr, "objectAtIndex:", uintptr(i))
			if elemRole(el) == string(role) {
				return el
			}
		}
		return 0
	}
	isSel := func(el id) bool {
		if sendBool(el, "respondsToSelector:", uintptr(sel("isAccessibilitySelected"))) {
			return sendBool(el, "isAccessibilitySelected")
		}
		return sendBool(el, "accessibilitySelected")
	}

	// 1. Top-level view children expose containers, NOT loose AXTab/AXRow leaves.
	topArr := send(w.view, "accessibilityChildren")
	for i := 0; i < int(sendInt(topArr, "count")); i++ {
		el := send(topArr, "objectAtIndex:", uintptr(i))
		r := elemRole(el)
		if r == string(ui.AXRoleTab) || r == string(ui.AXRoleRow) {
			return fmt.Errorf("AXTab/AXRow leaked at top-level KiteView children: role=%s label=%q", r, goString(send(el, "accessibilityLabel")))
		}
	}
	groupEl := findRoleTop(ui.AXRoleTabGroup)
	listEl := findRoleTop(ui.AXRoleList)
	if groupEl == 0 || listEl == 0 {
		return fmt.Errorf("missing AXTabGroup or AXList at top level: group=%x list=%x", groupEl, listEl)
	}

	// 2. AXList contains AXRow children with matching accessibilityParent backref.
	rowsArr := childArray(listEl)
	rowCount := int(sendInt(rowsArr, "count"))
	if rowCount < 4 {
		return fmt.Errorf("AXList accessibilityChildren count = %d, want >= 4 visible rows", rowCount)
	}
	for i := 0; i < rowCount; i++ {
		rel := send(rowsArr, "objectAtIndex:", uintptr(i))
		if elemRole(rel) != string(ui.AXRoleRow) {
			return fmt.Errorf("AXList child %d role = %s, want AXRow", i, elemRole(rel))
		}
		p := send(rel, "accessibilityParent")
		if uintptr(p) != uintptr(listEl) {
			return fmt.Errorf("row accessibilityParent = %x, want containing AXList %x", p, listEl)
		}
	}

	// 3. AXTabGroup contains 3 distinct pooled AXTab children with selected state.
	tabsArr := childArray(groupEl)
	if int(sendInt(tabsArr, "count")) != 3 {
		return fmt.Errorf("AXTabGroup accessibilityChildren count = %d, want 3", sendInt(tabsArr, "count"))
	}
	tab0 := send(tabsArr, "objectAtIndex:", 0)
	tab1 := send(tabsArr, "objectAtIndex:", 1)
	tab2 := send(tabsArr, "objectAtIndex:", 2)
	if tab0 == 0 || tab1 == 0 || tab2 == 0 || tab0 == tab1 || tab1 == tab2 || tab0 == tab2 {
		return fmt.Errorf("AXTab elements not distinct non-nil pool instances: %x %x %x", tab0, tab1, tab2)
	}
	wantLabels := []string{"T-One", "T-Two", "T-Three"}
	for i, el := range []id{tab0, tab1, tab2} {
		if elemRole(el) != string(ui.AXRoleTab) || goString(send(el, "accessibilityLabel")) != wantLabels[i] {
			return fmt.Errorf("AXTab[%d] role/label mismatch: role=%s label=%q", i, elemRole(el), goString(send(el, "accessibilityLabel")))
		}
		if uintptr(send(el, "accessibilityParent")) != uintptr(groupEl) {
			return fmt.Errorf("AXTab[%d] accessibilityParent not pointing to AXTabGroup", i)
		}
		if isSel(el) != (i == 0) {
			return fmt.Errorf("initial AXTab[%d] selected = %v, want %v", i, isSel(el), i == 0)
		}
	}

	// 4. Pressing the third AXTab via native action switches engine signal to T-Three
	// and updates Selected state on the exact pooled tab instances.
	if !sendBool(tab2, "accessibilityPerformPress") {
		return fmt.Errorf("AXTab[2] accessibilityPerformPress returned false")
	}
	if tabSel.Peek() != "T-Three" {
		tFatal := fmt.Sprintf("after AXTab[2] press tabSel = %q, want T-Three", tabSel.Peek())
		return fmt.Errorf("%s", tFatal)
	}
	w.state.axCacheValid = false
	tabsArr2 := childArray(groupEl)
	nt0 := send(tabsArr2, "objectAtIndex:", 0)
	nt1 := send(tabsArr2, "objectAtIndex:", 1)
	nt2 := send(tabsArr2, "objectAtIndex:", 2)
	if uintptr(nt0) != uintptr(tab0) || uintptr(nt1) != uintptr(tab1) || uintptr(nt2) != uintptr(tab2) {
		return fmt.Errorf("pooled AXTab instances changed identity after rebuild: before=%x/%x/%x after=%x/%x/%x", tab0, tab1, tab2, nt0, nt1, nt2)
	}
	if isSel(tab0) || isSel(tab1) || !isSel(tab2) {
		return fmt.Errorf("AXTab selected state after selecting T-Three mismatch: t0=%v t1=%v t2=%v", isSel(tab0), isSel(tab1), isSel(tab2))
	}

	// 5. Row press inside AXList still routes to the right List row via node ref.
	row3 := send(childArray(listEl), "objectAtIndex:", 3)
	if !sendBool(row3, "accessibilityPerformPress") || listSel.Peek() != 3 {
		return fmt.Errorf("AXList child row press failed: listSel=%d want 3", listSel.Peek())
	}

	// 6. Screen-space hit test on AXTab[1] center returns that tab element.
	frame := msgRect(tab1, sel("accessibilityFrame"))
	pt := NSPoint{X: frame.Origin.X + frame.Size.Width/2, Y: frame.Origin.Y + frame.Size.Height/2}
	var hitFn func(obj id, s objc.SEL, p NSPoint) id
	purego.RegisterFunc(&hitFn, msgSendAddr)
	hit := hitFn(w.view, sel("accessibilityHitTest:"), pt)
	if hit == 0 || goString(send(hit, "accessibilityLabel")) != "T-Two" || elemRole(hit) != string(ui.AXRoleTab) {
		lbl, role := "", ""
		if hit != 0 {
			lbl = goString(send(hit, "accessibilityLabel"))
			role = elemRole(hit)
		}
		return fmt.Errorf("accessibilityHitTest on AXTab[1] hit %x role=%q label=%q, want AXTab T-Two", hit, role, lbl)
	}

	_ = a
	return nil
}
