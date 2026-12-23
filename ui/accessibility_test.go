package ui

import "testing"

func TestAccessibilitySnapshotRolesValuesPasswordAndVisibility(t *testing.T) {
	pw := NewSignal("s3cret")
	chk := NewSignal(false)
	eng := NewEngine(func() {
		Column().Pad(8).Gap(4).Children(func() {
			Button("Run").Key("btn")
			Checkbox(chk, "Opt in").Key("chk")
			TextInput(pw).Password().Placeholder("Password").Key("pw")
			Slider(NewSignal(5.0), 0, 10).Step(1).Key("sl")
			Select([]string{"Red", "Blue"}, NewSignal("Blue")).Key("sel")
			Text("Static label").Key("st")
			Button("Disabled").Disabled(true).Key("dis")
			Show(NewSignal(false), func() { Button("HiddenButton").Key("hid") })
		})
	}, 360, 420)
	eng.Scene(360, 420, 1)
	nodes := eng.AccessibilitySnapshot()

	findByRoleLabel := func(r AXRole, label string) (AXNode, bool) {
		for _, a := range nodes {
			if a.Role == r && a.Label == label {
				return a, true
			}
		}
		return AXNode{}, false
	}
	if _, ok := findByRoleLabel(AXRoleButton, "Run"); !ok {
		t.Fatalf("missing AXButton 'Run': %+v", nodes)
	}
	cb, ok := findByRoleLabel(AXRoleCheckBox, "Opt in")
	if !ok || cb.Value != "0" || !cb.NumericValue || !cb.Enabled {
		t.Fatalf("checkbox AX node mismatch: %+v", cb)
	}
	pwNode, ok := findByRoleLabel(AXRoleTextField, "Password")
	if !ok || pwNode.Value != "••••••" || pwNode.Value == "s3cret" {
		t.Fatalf("password AX value must be 6 masked bullets: %+v", pwNode)
	}
	slNode, ok := findByRoleLabel(AXRoleSlider, "Slider")
	if !ok || slNode.Value != "5" || !slNode.NumericValue {
		t.Fatalf("slider AX node mismatch: %+v", slNode)
	}
	selNode, ok := findByRoleLabel(AXRolePopUpButton, "Select")
	if !ok || selNode.Value != "Blue" {
		t.Fatalf("select AX value = %q, want Blue", selNode.Value)
	}
	if _, ok := findByRoleLabel(AXRoleStaticText, "Static label"); !ok {
		t.Fatal("missing static text in AX snapshot")
	}
	disNode, ok := findByRoleLabel(AXRoleButton, "Disabled")
	if !ok || disNode.Enabled {
		t.Fatalf("disabled button should be included with Enabled=false: %+v", disNode)
	}
	for _, a := range nodes {
		if a.Label == "HiddenButton" {
			t.Fatal("Show(false) hidden button must not appear in AX snapshot")
		}
	}
}

func TestAccessibilityPressAndAdjustActionsAndLabelOverride(t *testing.T) {
	clicks := 0
	chk := NewSignal(false)
	slider := NewSignal(20.0)
	selPopupCalls := 0
	eng := NewEngine(func() {
		Column().Pad(4).Gap(4).Children(func() {
			Button("Act").Key("b").OnClick(func() { clicks++ }).AccessibilityLabel("Execute action")
			Checkbox(chk, "Tick").Key("c")
			Slider(slider, 0, 100).Step(5).Key("s")
			Select([]string{"A", "B"}, NewSignal("A")).Key("sel")
		})
	}, 300, 240)
	eng.Scene(300, 240, 1)
	eng.SetSelectPopupHandler(func(Rect, int, []string) (int, bool) { selPopupCalls++; return 0, false })

	nodes := eng.AccessibilitySnapshot()
	idxOf := func(label string) int {
		for i, a := range nodes {
			if a.Label == label {
				return i
			}
		}
		return -1
	}

	bi := idxOf("Execute action")
	if bi < 0 {
		t.Fatalf("AccessibilityLabel override not applied: %+v", nodes)
	}
	if ok := eng.AccessibilityPerformPress(bi); !ok || clicks != 1 {
		t.Fatalf("AX press on button: handled=%v clicks=%d, want true/1", ok, clicks)
	}

	ci := idxOf("Tick")
	if !eng.AccessibilityPerformPress(ci) || !chk.Peek() {
		t.Fatalf("AX press on checkbox should toggle signal: %v", chk.Peek())
	}

	si := idxOf("Slider")
	if !eng.AccessibilityAction(si, "increment") || slider.Peek() != 25 {
		t.Fatalf("AX increment slider by step 5 = %v, want 25", slider.Peek())
	}
	if !eng.AccessibilityAction(si, "decrement") || slider.Peek() != 20 {
		t.Fatalf("AX decrement slider = %v, want 20", slider.Peek())
	}
	if eng.AccessibilityAction(bi, "increment") {
		t.Fatal("increment on non-slider should return false")
	}

	seli := idxOf("Select")
	if !eng.AccessibilityPerformPress(seli) || eng.focused == nil || eng.focused.kind != kindSelect {
		t.Fatal("AX press on Select should focus it")
	}
	if selPopupCalls != 0 {
		t.Fatalf("programmatic AX press on Select must not open modal popup, calls=%d", selPopupCalls)
	}

	if eng.AccessibilityPerformPress(len(nodes) + 10) {
		t.Fatal("out-of-range AX index should return false")
	}
	eng.Close()
	if eng.AccessibilitySnapshot() != nil || eng.AccessibilityPerformPress(0) {
		t.Fatal("closed engine should reject AX snapshot and actions")
	}
}
