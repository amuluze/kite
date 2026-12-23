package ui

import (
	"strconv"
	"strings"
)

// AXRole is a semantic role name (matching AppKit AX role strings so a native
// bridge can pass them directly to NSAccessibilityRole).
type AXRole string

const (
	AXRoleButton      AXRole = "AXButton"
	AXRoleCheckBox    AXRole = "AXCheckBox"
	AXRoleTextField   AXRole = "AXTextField"
	AXRoleTextArea    AXRole = "AXTextArea"
	AXRoleSlider      AXRole = "AXSlider"
	AXRolePopUpButton AXRole = "AXPopUpButton"
	AXRoleTabGroup    AXRole = "AXTabGroup"
	AXRoleStaticText  AXRole = "AXStaticText"
	AXRoleProgress    AXRole = "AXProgressIndicator"
	AXRoleColorWell   AXRole = "AXColorWell"
)

// AXNode describes one accessible widget for screen readers and other assistive
// technologies. Bounds are in view points (top-left origin); the native bridge
// converts them to screen coordinates. NumericValue indicates Value is a number
// for checkboxes/switches ("0", "1", "2" for mixed), sliders, or progress bars.
type AXNode struct {
	Role         AXRole
	Label        string
	Value        string
	Bounds       Rect
	Enabled      bool
	NumericValue bool
}

// AccessibilityLabel sets an explicit assistive-technology label on a node,
// overriding its default label/value label. Pass an empty string to clear the
// override and use the widget's built-in label rule again.
func (n *Node) AccessibilityLabel(label string) *Node {
	if n == nil {
		return n
	}
	if n.axLabel != label {
		n.axLabel = label
		if n.engine != nil {
			n.engine.invalidateNow()
		}
	}
	return n
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func richPlainText(n *Node) string {
	var b strings.Builder
	for _, sp := range n.spans {
		b.WriteString(sp.Text)
	}
	return b.String()
}

func (n *Node) selectedOptionLabel() string {
	if n.selectedIndex >= 0 && n.selectedIndex < len(n.options) {
		return n.options[n.selectedIndex]
	}
	return ""
}

func (n *Node) displayValueForSlider() string {
	return strconv.FormatFloat(n.sliderValue, 'g', -1, 64)
}

// AccessibilitySnapshot returns a flat, depth-first list of meaningful
// accessible nodes in the current laid-out, visible tree. Show-detached and
// Scroll-clipped subtrees are excluded. Disabled controls are included with
// Enabled=false so assistive technology can still announce them. Password
// TextInput values are masked as bullets. The snapshot also stores internal
// node targets consumed by AccessibilityAction(index, ...).
func (e *Engine) AccessibilitySnapshot() []AXNode {
	if e == nil || e.closed.Load() {
		return nil
	}
	e.ensureLayout()
	out := make([]AXNode, 0, 16)
	targets := make([]*Node, 0, 16)
	traverseVisible(e.root, nil, func(n *Node) {
		enabled := !n.effectiveDisabled()
		b := n.Bounds()
		appendNode := func(a AXNode) {
			out = append(out, a)
			targets = append(targets, n)
		}
		switch n.kind {
		case kindButton:
			appendNode(AXNode{Role: AXRoleButton, Label: firstNonEmpty(n.axLabel, n.text, "Button"), Enabled: enabled, Bounds: b})
		case kindCheckbox:
			v := "0"
			if n.checkedFlag {
				v = "1"
			}
			if n.indeterminate {
				v = "2"
			}
			appendNode(AXNode{Role: AXRoleCheckBox, Label: firstNonEmpty(n.axLabel, n.text, "Checkbox"), Value: v, NumericValue: true, Enabled: enabled, Bounds: b})
		case kindSwitch:
			v := "0"
			if n.checkedFlag {
				v = "1"
			}
			appendNode(AXNode{Role: AXRoleCheckBox, Label: firstNonEmpty(n.axLabel, n.text, "Switch"), Value: v, NumericValue: true, Enabled: enabled, Bounds: b})
		case kindTextInput:
			val := n.text
			if n.password {
				val = strings.Repeat("•", len([]rune(val)))
			}
			appendNode(AXNode{Role: AXRoleTextField, Label: firstNonEmpty(n.axLabel, n.placeholder, "Text input"), Value: val, Enabled: enabled, Bounds: b})
		case kindTextArea:
			appendNode(AXNode{Role: AXRoleTextArea, Label: firstNonEmpty(n.axLabel, n.placeholder, "Text area"), Value: n.text, Enabled: enabled, Bounds: b})
		case kindSlider:
			appendNode(AXNode{Role: AXRoleSlider, Label: firstNonEmpty(n.axLabel, n.text, "Slider"), Value: n.displayValueForSlider(), NumericValue: true, Enabled: enabled, Bounds: b})
		case kindColorPicker:
			appendNode(AXNode{Role: AXRoleColorWell, Label: firstNonEmpty(n.axLabel, "Color picker"), Value: colorHexString(n.currentPickerColor(), n.pickerAlpha), Enabled: enabled, Bounds: b})
		case kindSelect:
			appendNode(AXNode{Role: AXRolePopUpButton, Label: firstNonEmpty(n.axLabel, "Select"), Value: n.selectedOptionLabel(), Enabled: enabled, Bounds: b})
		case kindTabs:
			out = append(out, AXNode{Role: AXRoleTabGroup, Label: firstNonEmpty(n.axLabel, "Tabs"), Value: n.selectedOptionLabel(), Enabled: enabled, Bounds: b})
			targets = append(targets, n)
		case kindProgress:
			appendNode(AXNode{Role: AXRoleProgress, Label: firstNonEmpty(n.axLabel, "Progress"), Value: strconv.FormatFloat(n.progressVal, 'g', -1, 64), NumericValue: true, Enabled: enabled, Bounds: b})
		case kindText, kindWrap, kindRichText:
			lbl := n.axLabel
			if lbl == "" {
				if n.kind == kindRichText {
					lbl = richPlainText(n)
				} else {
					lbl = n.text
				}
			}
			if lbl != "" {
				appendNode(AXNode{Role: AXRoleStaticText, Label: lbl, Enabled: enabled, Bounds: b})
			}
		}
	})
	e.axTargets = targets
	return out
}

// AccessibilityAction performs an assistive-technology action on the element at
// index of the last AccessibilitySnapshot:
//   - "press": activates Button (via normal press/release click path), toggles
//     Checkbox/Switch, focuses TextInput/TextArea/Select (Select focuses without
//     opening a modal menu in programmatic calls). Returns true when handled.
//   - "increment" / "decrement": adjusts a Slider by one step (honoring .Step).
//
// Disabled, detached, or closed-engine elements reject all actions.
func (e *Engine) AccessibilityAction(index int, action string) bool {
	if e == nil || e.closed.Load() || index < 0 || index >= len(e.axTargets) {
		return false
	}
	n := e.axTargets[index]
	if n == nil || n.detached || n.effectiveDisabled() {
		return false
	}
	switch action {
	case "press":
		switch n.kind {
		case kindButton:
			r := n.contentRect()
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			e.HandleMouseDown(cx, cy, 0)
			e.HandleMouseUp(cx, cy, 0)
			return true
		case kindCheckbox, kindSwitch:
			e.setFocused(n)
			e.toggleCheckbox(n)
			return true
		case kindTextInput, kindTextArea, kindSelect, kindColorPicker:
			e.setFocused(n)
			e.invalidateNow()
			return true
		}
		return false
	case "increment", "decrement":
		if n.kind == kindColorPicker {
			dir := 2.0
			if action == "decrement" {
				dir = -2
			}
			e.applyPickerHSVA(n, n.pickerH+dir, n.pickerS, n.pickerV, n.pickerA)
			return true
		}
		if n.kind != kindSlider {
			return false
		}
		dir := 1.0
		if action == "decrement" {
			dir = -1
		}
		step := n.sliderStep
		if step <= 0 {
			step = (n.sliderMax - n.sliderMin) / 100
		}
		if step <= 0 {
			return false
		}
		e.setSliderValue(n, n.sliderValue+dir*step)
		return true
	default:
		return false
	}
}

// AccessibilityPerformPress is shorthand for AccessibilityAction(index, "press").
func (e *Engine) AccessibilityPerformPress(index int) bool {
	return e.AccessibilityAction(index, "press")
}
