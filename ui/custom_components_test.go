package ui

import (
	"fmt"
	"testing"
)

func TestCustomStarRatingRoadmapAcceptance(t *testing.T) {
	stars := NewSignal(2)
	labelSig := NewSignal("Rating: 2 of 5")
	disabled := NewSignal(false)
	show := NewSignal(true)
	var starNode *Node
	hoverCalls := 0
	pressedFlag := false
	setStars := func(v int) {
		if v < 0 {
			v = 0
		}
		if v > 5 {
			v = 5
		}
		stars.Set(v)
		labelSig.Set(fmt.Sprintf("Rating: %d of 5", v))
	}

	tt := NewTester(func() {
		Column().Children(func() {
			Show(show, func() {
				starNode = Column().Key("stars").Width(100).Height(28).
					Focusable().
					Style(Disabled(disabled)).
					OnKey(func(ev KeyEvent) bool {
						switch ev.Key {
						case "Right", "Up":
							setStars(stars.Peek() + 1)
							return true
						case "Left", "Down":
							setStars(stars.Peek() - 1)
							return true
						case "Enter":
							setStars(5)
							return true
						}
						return false
					}).
					OnPointerDown(func(ev PointerEvent) bool {
						pressedFlag = true
						starNode.RequestFocus()
						setStars(int(ev.LocalX/20) + 1)
						return true
					}).
					OnPointerMove(func(ev PointerEvent) bool {
						if pressedFlag {
							setStars(int(ev.LocalX/20) + 1)
						}
						return pressedFlag
					}).
					OnPointerUp(func(ev PointerEvent) bool {
						pressedFlag = false
						return true
					}).
					OnHover(func(in bool) {
						if in {
							hoverCalls++
						}
					}).
					Role(AXRole("AXRating")).
					AccessibilityLabel("Stars").
					AccessibilityValue(labelSig).
					AccessibilityHint("Use Left and Right arrows to rate from 0 to 5").
					Style(StyleWhen(Hovered(), Background(Hex("#3355aa")))).
					Children(func() {
						Text("★").FontSize(20)
					})
			})
		})
	}, 400, 300)

	eng := tt.Engine()
	// Tab focuses custom control; child Text inside custom focusable container does not steal Tab target.
	tt.Press("Tab")
	if tt.FocusedKey() != "stars" || !starNode.FocusedSig().Peek() {
		t.Fatalf("Tab should focus star rating: focused=%q sig=%v", tt.FocusedKey(), starNode.FocusedSig().Peek())
	}
	tt.Press("Right")
	tt.Press("Right")
	tt.Press("Right")
	tt.Press("Left")
	if stars.Peek() != 4 {
		t.Fatalf("Right/Left keys should adjust rating 2 -> 4, got %d", stars.Peek())
	}

	// AX snapshot exposes custom Role, Value, Hint, Enabled and stable node target.
	snap := eng.AccessibilitySnapshot()
	foundIdx := -1
	var found AXNode
	for i, a := range snap {
		if a.Role == AXRole("AXRating") && a.Label == "Stars" {
			found, foundIdx = a, i
		}
	}
	if foundIdx < 0 || found.Value != labelSig.Peek() || found.Hint == "" || !found.Enabled || found.Target() != starNode {
		t.Fatalf("star AX entry mismatch (idx=%d): %+v", foundIdx, found)
	}
	if !eng.AccessibilityAction(foundIdx, "increment") || stars.Peek() != 5 {
		t.Fatalf("AX increment on custom rating failed: stars=%d", stars.Peek())
	}
	if !eng.AccessibilityNodeAction(starNode, "decrement") || stars.Peek() != 4 {
		t.Fatalf("AX decrement via node action failed: stars=%d", stars.Peek())
	}
	if !eng.AccessibilityNodeAction(starNode, "press") || stars.Peek() != 5 {
		t.Fatalf("AX press via OnKey Enter failed: stars=%d", stars.Peek())
	}

	// Click hit on star 1 and drag outside node bounds still captured by star control.
	b := starNode.Bounds()
	eng.HandleMouseDown(b.X+5, b.Y+10, 0)
	if stars.Peek() != 1 || eng.PointerCapture() != starNode {
		t.Fatalf("click on star 1 failed: stars=%d cap=%p want=%p", stars.Peek(), eng.PointerCapture(), starNode)
	}
	eng.HandleMouseMove(b.X+b.W+30, b.Y+10) // localX = 130 -> clamped star 5, capture persists
	if eng.PointerCapture() != starNode || stars.Peek() != 5 {
		t.Fatalf("outside-bounds drag move not delivered to capture: cap=%v stars=%d", eng.PointerCapture(), stars.Peek())
	}
	eng.HandleMouseUp(b.X+5, b.Y+10, 0)
	if eng.PointerCapture() != nil || starNode.pressed {
		t.Fatalf("MouseUp did not release capture/pressed: cap=%v pressed=%v", eng.PointerCapture(), starNode.pressed)
	}

	// effectiveDisabled blocks focus, pointer, key and AX actions.
	disabled.Set(true)
	tt.Scene()
	eng.HandleMouseDown(b.X+5, b.Y+5, 0)
	if eng.PointerCapture() != nil {
		t.Fatal("disabled star captured pointer")
	}
	starNode.RequestFocus()
	eng.HandleKey(KeyEvent{Key: "Left"})
	if stars.Peek() != 5 {
		t.Fatalf("disabled star changed value: %d", stars.Peek())
	}
	snapDis := eng.AccessibilitySnapshot()
	disIdx := -1
	for i, a := range snapDis {
		if a.Label == "Stars" {
			disIdx = i
			if a.Enabled {
				t.Fatal("disabled star AX Enabled should be false")
			}
		}
	}
	if eng.AccessibilityAction(disIdx, "increment") || eng.AccessibilityNodeAction(starNode, "press") {
		t.Fatal("disabled star accepted AX action")
	}

	// Re-enable, capture pointer, hide Show branch: capture must clear.
	disabled.Set(false)
	tt.Scene()
	eng.HandleMouseDown(b.X+5, b.Y+5, 0)
	if eng.PointerCapture() != starNode {
		t.Fatal("re-enabled star failed to capture")
	}
	show.Set(false)
	tt.Scene()
	if eng.PointerCapture() != nil || hoverCalls == 0 {
		t.Fatalf("detach failed to release capture or hover never fired: cap=%v hoverCalls=%d", eng.PointerCapture(), hoverCalls)
	}
}

func TestAXRolesAndDefaultsAndSetValue(t *testing.T) {
	if AXRoleSwitch != "AXSwitch" || AXRoleGroup != "AXGroup" || AXRoleTab != "AXTab" || AXRoleLink != "AXLink" || AXRoleCheckBox != "AXCheckBox" {
		t.Fatalf("AXRole constant strings mismatch: %q %q %q %q %q", AXRoleSwitch, AXRoleGroup, AXRoleTab, AXRoleLink, AXRoleCheckBox)
	}
	textSig := NewSignal("hello")
	handlerSig := NewSignal("orig")
	clicksA := 0
	var customSetCalls []string
	handlerRet := true
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("clickable").Width(100).Height(30).OnClick(func() { clicksA++ })
			Column().Key("fg").Width(100).Height(30).Focusable()
			Column().Key("lnk").Width(120).Height(30).Role(AXRoleLink).AccessibilityLabel("Docs").AccessibilityHint("Opens docs").AccessibilityValue("v1").Children(func() {
				Text("decorative")
			})
			Column().Key("txt").Width(150).Height(30).Role(AXRoleTextField).Focusable().AccessibilityValue(textSig)
			Column().Key("htxt").Width(150).Height(30).Role(AXRoleTextField).AccessibilityValue(handlerSig).OnAXSetValue(func(v string) bool {
				customSetCalls = append(customSetCalls, v)
				return handlerRet
			})
		})
	}, 400, 300)
	eng := tt.Engine()
	snap := eng.AccessibilitySnapshot()

	clickNode := tt.FindKey("clickable")
	clickOK := false
	for _, a := range snap {
		if a.Target() == clickNode {
			clickOK = a.Role == AXRoleButton
		}
	}
	if !clickOK {
		t.Fatalf("clickable container without explicit Role should default to AXButton: %+v", snap)
	}
	fgNode := tt.FindKey("fg")
	fgGroup := false
	for _, a := range snap {
		if a.Target() == fgNode && a.Role == AXRoleGroup {
			fgGroup = true
		}
	}
	if !fgGroup {
		t.Fatal("Focusable container without OnClick should default to AXGroup")
	}
	lnkFound := false
	for _, a := range snap {
		if a.Label == "Docs" {
			lnkFound = a.Role == AXRoleLink && a.Hint == "Opens docs" && a.Value == "v1"
		}
		if a.Label == "decorative" {
			t.Fatalf("leaf role custom control must not emit decorative child StaticText in AX: %+v", snap)
		}
	}
	if !lnkFound {
		t.Fatalf("explicit AXLink with hint/value missing: %+v", snap)
	}

	if !eng.AccessibilityNodeAction(clickNode, "press") || clicksA != 1 {
		t.Fatalf("AX Press on custom clickable node did not call OnClick: %d", clicksA)
	}

	// Without OnAXSetValue, SetValue writes the AccessibilityValue *Signal[string] automatically.
	txtNode := tt.FindKey("txt")
	if !eng.AccessibilityNodeAction(txtNode, "setValue", "world") || textSig.Peek() != "world" {
		t.Fatalf("SetValue to AccessibilityValue signal failed: val=%q", textSig.Peek())
	}
	// Snapshot value follows signal update immediately.
	snap2 := eng.AccessibilitySnapshot()
	txtValueUpdated := false
	for _, a := range snap2 {
		if a.Target() == txtNode {
			txtValueUpdated = a.Value == "world"
		}
	}
	if !txtValueUpdated {
		t.Fatalf("AX snapshot did not reflect signal after SetValue: %+v", snap2)
	}

	// OnAXSetValue takes precedence when registered; its return value is returned directly.
	htxtNode := tt.FindKey("htxt")
	if !eng.AccessibilityNodeAction(htxtNode, "setValue", "custom1") || handlerSig.Peek() != "orig" || len(customSetCalls) != 1 {
		t.Fatalf("OnAXSetValue true path wrong: sig=%q calls=%v", handlerSig.Peek(), customSetCalls)
	}
	handlerRet = false
	if eng.AccessibilityNodeAction(htxtNode, "setValue", "custom2") || len(customSetCalls) != 2 {
		t.Fatalf("OnAXSetValue false return should propagate as unhandled: calls=%v", customSetCalls)
	}
	htxtNode.Disabled(true)
	if eng.AccessibilityNodeAction(htxtNode, "setValue", "nope") || len(customSetCalls) != 2 {
		t.Fatal("disabled custom text accepted SetValue")
	}
}

func TestAXNodeRefIdentityReorderPress(t *testing.T) {
	showEarly := NewSignal(false)
	clicksAlways, clicksEarly := 0, 0
	eng := NewEngine(func() {
		Column().Children(func() {
			Show(showEarly, func() {
				Column().Width(100).Height(30).OnClick(func() { clicksEarly++ })
			})
			Column().Width(100).Height(30).OnClick(func() { clicksAlways++ })
		})
	}, 200, 100)
	eng.Scene(200, 100, 1)
	snap1 := eng.AccessibilitySnapshot()
	alwaysRef := snap1[0].Target()
	showEarly.Set(true)
	eng.Scene(200, 100, 1)
	snap2 := eng.AccessibilitySnapshot()
	if snap2[0].Target() == alwaysRef {
		t.Fatal("expected reordered snapshot")
	}
	if !eng.AccessibilityNodeAction(alwaysRef, "press") || clicksAlways != 1 || clicksEarly != 0 {
		t.Fatalf("node-ref Press hit wrong node: always=%d early=%d", clicksAlways, clicksEarly)
	}
	// Detached node rejected.
	showEarly.Set(false)
	eng.Scene(200, 100, 1)
	if eng.AccessibilityNodeAction(snap2[0].Target(), "press") {
		t.Fatal("detached node should be rejected by node-ref action")
	}

	sig := NewSignal("a")
	eng2 := NewEngine(func() { TextInput(sig).Key("ti") }, 200, 50)
	eng2.Scene(200, 50, 1)
	var ti *Node
	traverse(eng2.root, func(n *Node) {
		if n.key == "ti" {
			ti = n
		}
	})
	if !eng2.AccessibilityNodeAction(ti, "setValue", "hello") || sig.Peek() != "hello" {
		t.Fatalf("built-in TextInput SetValue failed: %q", sig.Peek())
	}
}
