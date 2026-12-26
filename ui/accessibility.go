package ui

import (
	"fmt"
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

	// Additional roles for custom components (v0.3.0).
	AXRoleSwitch AXRole = "AXSwitch"
	AXRoleGroup  AXRole = "AXGroup"
	AXRoleTab    AXRole = "AXTab"
	AXRoleLink   AXRole = "AXLink"

	// Virtualized List roles (v0.5.0).
	AXRoleList AXRole = "AXList"
	AXRoleRow  AXRole = "AXRow"

	// Priority-1 composite widget roles (Experimental semantics).
	AXRoleRadioButton AXRole = "AXRadioButton"
	AXRoleRadioGroup  AXRole = "AXRadioGroup"
	AXRoleSplitter    AXRole = "AXSplitter"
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
	// Hint is optional assistive help text (mapped to native accessibilityHelp).
	Hint string

	// List row state (v0.5.0): Selected maps to native AXSelected on rows.
	// PosInSet is the 1-based position in the logical collection (0 when not a
	// positioned row); SetSize is the total logical item count (0 when unknown).
	// The native bridge maps PosInSet-1 to 0-based AXIndex.
	Selected bool
	PosInSet int
	SetSize  int

	target *Node
}

// Target returns the stable engine node identity that produced this snapshot
// entry, suitable for node-ref actions via Engine.AccessibilityNodeAction even
// after later snapshots reorder indices. It may point to a detached node if the
// branch was removed since; actions on detached nodes are rejected.
func (a AXNode) Target() *Node { return a.target }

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

// Role sets an explicit assistive-technology role on n, overriding built-in or
// container default roles in AccessibilitySnapshot. An empty role clears the
// override. Nodes with an explicit leaf role are atomic in the snapshot (their
// decorative child Text nodes are not emitted as separate static-text items).
func (n *Node) Role(role AXRole) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	inter.axRole = role
	inter.axRoleSet = role != ""
	n.paintChanged()
	return n
}

// AccessibilityValue sets an explicit AX value on n from a string, func() string,
// *Signal[string] or *Memo[string] (panics on other types). When v is a
// *Signal[string], AX SetValue actions ("setValue" on AccessibilityNodeAction or
// native setAccessibilityValue:) also write back into that signal automatically
// (unless OnAXSetValue is set).
func (n *Node) AccessibilityValue(v any) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	inter.axValueSet = true
	switch x := v.(type) {
	case *Signal[string]:
		inter.axSetValue = func(s string) { x.Set(s) }
		layer := x.Get
		Bind(layer, func(s string) {
			inter.axValue = s
			n.paintChanged()
		})
	case *Memo[string]:
		inter.axSetValue = nil
		Bind(x.Get, func(s string) {
			inter.axValue = s
			n.paintChanged()
		})
	case func() string:
		inter.axSetValue = nil
		Bind(x, func(s string) {
			inter.axValue = s
			n.paintChanged()
		})
	case string:
		inter.axSetValue = nil
		inter.axValue = x
		n.paintChanged()
	default:
		panic(fmt.Sprintf("ui: AccessibilityValue: unsupported value type %T", v))
	}
	return n
}

// AccessibilityHint sets optional assistive help text for n (bridged to native
// accessibilityHelp). Empty string clears it.
func (n *Node) AccessibilityHint(hint string) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	inter.axHint = hint
	n.paintChanged()
	return n
}

// OnAXSetValue sets a custom handler for AX "setValue" actions on n. When set,
// the handler is called first and its return value is returned; when nil, the
// built-in text fields write their bound signal and nodes with
// AccessibilityValue(*Signal[string]) write that signal.
func (n *Node) OnAXSetValue(fn func(string) bool) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().onSetValue = fn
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

func childTextLabels(n *Node) string {
	if n == nil {
		return ""
	}
	var parts []string
	for _, c := range n.children {
		if c.detached {
			continue
		}
		if c.kind == kindText || c.kind == kindWrap {
			if s := strings.TrimSpace(c.text); s != "" {
				parts = append(parts, s)
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func axRoleIsContainer(role AXRole) bool {
	return role == AXRoleGroup || role == AXRoleTabGroup || role == AXRoleRadioGroup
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
// TextInput values are masked as bullets.
//
// Explicit Node.Role takes priority. Without an explicit role, ordinary Box
// containers with OnClick default to AXButton and Focusable containers to
// AXGroup. Each AXNode carries its stable Target() node ref for
// AccessibilityNodeAction; AXNode.Target is also stored internally so index-based
// AccessibilityAction keeps working for the latest snapshot. Tabs emits its
// AXTabGroup entry followed by one visible AXRoleTab child per visible tab label
// (each AXTab's Target() is the group node; use index-based AccessibilityAction
// on an AXTab's snapshot index to press/focus that specific tab).
func (e *Engine) AccessibilitySnapshot() []AXNode {
	if e == nil || e.closed.Load() {
		return nil
	}
	e.ensureLayout()
	out := make([]AXNode, 0, 16)
	targets := make([]*Node, 0, 16)
	subIdx := make([]int, 0, 16)
	add := func(a AXNode, n *Node) {
		if n != nil && n.inter != nil {
			if n.inter.axHint != "" {
				a.Hint = n.inter.axHint
			}
			if n.inter.axValueSet {
				a.Value = n.inter.axValue
			}
		}
		a.target = n
		out = append(out, a)
		targets = append(targets, n)
		subIdx = append(subIdx, -1)
	}

	var walk func(n *Node, clip *Rect)
	walk = func(n *Node, clip *Rect) {
		if n == nil || n.detached {
			return
		}
		if clip != nil && !rectsOverlap(*clip, n.abs) {
			return
		}
		enabled := !n.effectiveDisabled()
		b := e.mapRectToView(n, n.Bounds())
		emitted := false
		explicitLeaf := false
		prevLen := len(out)

		if n.kind == kindScroll {
			if ls := n.listData(); ls != nil {
				next := clip
				cr := n.contentRect()
				if clip != nil {
					if inter, ok := intersectClipRect(*clip, cr); ok {
						next = &inter
					} else {
						return
					}
				} else {
					next = &cr
				}
				role := AXRoleList
				if n.inter != nil && n.inter.axRoleSet && n.inter.axRole != "" {
					role = n.inter.axRole
				}
				add(AXNode{Role: role, Label: firstNonEmpty(n.axLabel, "List"), Enabled: enabled, Bounds: b}, n)
				for _, child := range n.children {
					if child == nil || child.detached || !rectsOverlap(*next, child.abs) {
						continue
					}
					if idx, selRow, setSize, okRow := ls.listRowMeta(child); okRow {
						lbl := firstNonEmpty(child.axLabel, childTextLabels(child))
						if lbl == "" && (child.kind == kindText || child.kind == kindWrap) {
							lbl = child.text
						}
						add(AXNode{Role: AXRoleRow, Label: lbl, Enabled: !child.effectiveDisabled(), Bounds: child.Bounds(), Selected: selRow, PosInSet: idx + 1, SetSize: setSize}, child)
					}
					for _, gc := range child.children {
						walk(gc, next)
					}
				}
				return
			}
		}

		switch n.kind {
		case kindButton:
			add(AXNode{Role: AXRoleButton, Label: firstNonEmpty(n.axLabel, n.text, childTextLabels(n), "Button"), Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindCheckbox:
			v := "0"
			if n.checkedFlag {
				v = "1"
			}
			if n.indeterminate {
				v = "2"
			}
			add(AXNode{Role: AXRoleCheckBox, Label: firstNonEmpty(n.axLabel, n.text, "Checkbox"), Value: v, NumericValue: true, Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindRadio:
			v := "0"
			if n.checkedFlag {
				v = "1"
			}
			add(AXNode{Role: AXRoleRadioButton, Label: firstNonEmpty(n.axLabel, n.text, "Radio"), Value: v, NumericValue: true, Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindSwitch:
			v := "0"
			if n.checkedFlag {
				v = "1"
			}
			add(AXNode{Role: AXRoleCheckBox, Label: firstNonEmpty(n.axLabel, n.text, "Switch"), Value: v, NumericValue: true, Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindTextInput:
			val := n.text
			if n.password {
				val = strings.Repeat("•", len([]rune(val)))
			}
			add(AXNode{Role: AXRoleTextField, Label: firstNonEmpty(n.axLabel, n.placeholder, "Text input"), Value: val, Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindTextArea:
			add(AXNode{Role: AXRoleTextArea, Label: firstNonEmpty(n.axLabel, n.placeholder, "Text area"), Value: n.text, Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindSlider:
			add(AXNode{Role: AXRoleSlider, Label: firstNonEmpty(n.axLabel, n.text, "Slider"), Value: n.displayValueForSlider(), NumericValue: true, Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindColorPicker:
			add(AXNode{Role: AXRoleColorWell, Label: firstNonEmpty(n.axLabel, "Color picker"), Value: colorHexString(n.currentPickerColor(), n.pickerAlpha), Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindSelect:
			add(AXNode{Role: AXRolePopUpButton, Label: firstNonEmpty(n.axLabel, "Select"), Value: n.selectedOptionLabel(), Enabled: enabled, Bounds: b}, n)
			emitted = true
		case kindTabs:
			add(AXNode{Role: AXRoleTabGroup, Label: firstNonEmpty(n.axLabel, "Tabs"), Value: n.selectedOptionLabel(), Enabled: enabled, Bounds: b}, n)
			emitted = true
			cr := n.contentRect()
			rects := e.tabItemRects(n)
			for ti, label := range n.options {
				if ti >= len(rects) {
					break
				}
				r := rects[ti]
				x1 := max(r.X, cr.X)
				x2 := min(r.X+r.W, cr.X+cr.W)
				if x2 <= x1 {
					continue // fully outside horizontal tab viewport
				}
				tb := e.mapRectToView(n, Rect{X: x1, Y: r.Y, W: x2 - x1, H: r.H})
				add(AXNode{
					Role: AXRoleTab, Label: label, Enabled: enabled, Bounds: tb,
					Selected: ti == n.selectedIndex, PosInSet: ti + 1, SetSize: len(n.options),
				}, n)
				out[len(out)-1].Value = ""
				subIdx[len(subIdx)-1] = ti
			}
		case kindProgress:
			add(AXNode{Role: AXRoleProgress, Label: firstNonEmpty(n.axLabel, "Progress"), Value: strconv.FormatFloat(n.progressVal, 'g', -1, 64), NumericValue: true, Enabled: enabled, Bounds: b}, n)
			emitted = true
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
				add(AXNode{Role: AXRoleStaticText, Label: lbl, Enabled: enabled, Bounds: b}, n)
				emitted = true
			}
		}

		if n.inter != nil && n.inter.axRoleSet && n.inter.axRole != "" {
			r := n.inter.axRole
			if emitted && len(out) > prevLen {
				// Override only the entry appended for this exact node.
				out[prevLen].Role = r
			} else if !emitted {
				val, num := "", false
				if n.inter.axValueSet {
					val = n.inter.axValue
				}
				add(AXNode{Role: r, Label: firstNonEmpty(n.axLabel, n.text, childTextLabels(n)), Value: val, NumericValue: num, Enabled: enabled, Bounds: b}, n)
			}
			explicitLeaf = !axRoleIsContainer(r)
		} else if !emitted && n.kind == kindBox {
			if n.onClick != nil {
				val := ""
				if n.inter != nil && n.inter.axValueSet {
					val = n.inter.axValue
				}
				add(AXNode{Role: AXRoleButton, Label: firstNonEmpty(n.axLabel, n.text, childTextLabels(n)), Value: val, Enabled: enabled, Bounds: b}, n)
			} else if n.focusable() {
				val := ""
				if n.inter != nil && n.inter.axValueSet {
					val = n.inter.axValue
				}
				add(AXNode{Role: AXRoleGroup, Label: n.axLabel, Value: val, Enabled: enabled, Bounds: b}, n)
			}
		}

		next := clip
		if n.kind == kindScroll {
			cr := n.contentRect()
			if clip != nil {
				inter := Rect{
					X: max(clip.X, cr.X),
					Y: max(clip.Y, cr.Y),
					W: min(clip.X+clip.W, cr.X+cr.W) - max(clip.X, cr.X),
					H: min(clip.Y+clip.H, cr.Y+cr.H) - max(clip.Y, cr.Y),
				}
				if inter.W <= 0 || inter.H <= 0 {
					return
				}
				next = &inter
			} else {
				next = &cr
			}
		}
		if explicitLeaf {
			return
		}
		for _, c := range n.children {
			walk(c, next)
		}
	}
	walk(e.root, nil)
	if e.overlayLayer != nil && len(e.overlayLayer.children) > 0 {
		walk(e.overlayLayer, nil)
	}
	e.axTargets = targets
	e.axSubIndex = subIdx
	return out
}

// AccessibilityNodeAction performs an assistive-technology action on a specific
// node ref obtained from AXNode.Target() (or directly from a Node handle).
// Unlike index-based actions it is immune to snapshot index reordering.
// Supported actions:
//   - "press": built-in activation (button click, Checkbox/Switch toggle, focus
//     TextInput/TextArea/Select/ColorPicker); for custom nodes calls OnClick when
//     set, otherwise delivers Enter through the node's OnKey bubble chain.
//   - "increment" / "decrement": adjusts Slider/ColorPicker (honoring Step) or
//     delivers "Right" / "Left" through the custom node's OnKey chain.
//   - "setValue" with value[0]: calls OnAXSetValue when set, else updates built-in
//     text fields or the AccessibilityValue(*Signal[string]) signal.
//   - "focus": moves keyboard focus to target when it is focusable (or to its
//     parent virtualized List when target is a list row); returns false and
//     leaves focus unchanged for non-focusable targets.
//
// Disabled, detached, foreign-engine, unmounted or closed-engine targets reject
// all actions and return false.
func (e *Engine) AccessibilityNodeAction(target *Node, action string, value ...string) bool {
	if e == nil || e.closed.Load() || target == nil || target.engine != e ||
		target.detached || target.effectiveDisabled() || !nodeAttached(e.root, target) {
		return false
	}
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	switch action {
	case "focus":
		if target.focusable() {
			e.setFocused(target)
			e.invalidateNow()
			return true
		}
		if target.parent != nil && target.parent.kind == kindScroll && target.parent.listData() != nil {
			e.setFocused(target.parent)
			e.invalidateNow()
			return true
		}
		return false

	case "press":
		if target.parent != nil && target.parent.kind == kindScroll {
			if ls := target.parent.listData(); ls != nil && ls.pressListRowNode(target) {
				return true
			}
		}
		switch target.kind {
		case kindButton:
			r := target.contentRect()
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			e.HandleMouseDown(cx, cy, 0)
			e.HandleMouseUp(cx, cy, 0)
			return true
		case kindCheckbox, kindSwitch:
			e.setFocused(target)
			e.toggleCheckbox(target)
			return true
		case kindRadio:
			e.setFocused(target)
			if target.inter != nil && target.inter.radioActivate != nil {
				target.inter.radioActivate()
			}
			return true
		case kindTextInput, kindTextArea, kindSelect, kindColorPicker:
			e.setFocused(target)
			e.invalidateNow()
			return true
		}
		if target.onClick != nil {
			target.onClick()
			e.invalidateNow()
			return true
		}
		if target.keyHandler() != nil || hasAncestorKeyHandler(target) {
			if target.focusable() {
				e.setFocused(target)
			}
			handled := e.bubbleKey(target, KeyEvent{Key: "Enter"})
			e.invalidateNow()
			return handled
		}
		if target.focusable() {
			e.setFocused(target)
			e.invalidateNow()
			return true
		}
		return false

	case "increment", "decrement":
		if target.kind == kindColorPicker {
			dir := 2.0
			if action == "decrement" {
				dir = -2
			}
			e.applyPickerHSVA(target, target.pickerH+dir, target.pickerS, target.pickerV, target.pickerA)
			return true
		}
		if target.kind == kindSlider {
			dir := 1.0
			if action == "decrement" {
				dir = -1
			}
			step := target.sliderStep
			if step <= 0 {
				step = (target.sliderMax - target.sliderMin) / 100
			}
			if step <= 0 {
				return false
			}
			e.setSliderValue(target, target.sliderValue+dir*step)
			return true
		}
		if target.keyHandler() != nil || hasAncestorKeyHandler(target) {
			key := "Right"
			if action == "decrement" {
				key = "Left"
			}
			handled := e.bubbleKey(target, KeyEvent{Key: key})
			if handled {
				e.invalidateNow()
			}
			return handled
		}
		return false

	case "setValue":
		if len(value) == 0 {
			return false
		}
		v := value[0]
		if target.inter != nil && target.inter.onSetValue != nil {
			ok := target.inter.onSetValue(v)
			if ok {
				e.invalidateNow()
			}
			return ok
		}
		if target.kind == kindTextInput || target.kind == kindTextArea {
			if target.kind == kindTextInput {
				v = strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", " "), "\n", " ")
				v = strings.ReplaceAll(v, "\r", " ")
			}
			e.setTextValue(target, v)
			target.caret = len([]rune(target.text))
			target.selAnchor = target.caret
			target.markNodeChanged()
			e.invalidateNow()
			return true
		}
		if target.inter != nil && target.inter.axSetValue != nil {
			target.inter.axSetValue(v)
			e.invalidateNow()
			return true
		}
		return false
	}
	return false
}

func hasAncestorKeyHandler(n *Node) bool {
	for p := n; p != nil; p = p.parent {
		if p.keyHandler() != nil {
			return true
		}
	}
	return false
}

func (n *Node) markNodeChanged() {
	if n.kind == kindTextInput {
		n.engine.markNodeLayout(n, false)
	} else {
		n.engine.markNodeLayout(n, true)
	}
}

// AccessibilityAction performs an assistive-technology action on the element at
// index of the last AccessibilitySnapshot. Ordinary entries delegate to
// AccessibilityNodeAction using the stored node target. AXTab entries (whose
// Target is their Tabs group) support "press" (selects that tab and focuses the
// group) and "focus" (focuses the group); disabled groups, other actions and
// out-of-range indices return false.
func (e *Engine) AccessibilityAction(index int, action string) bool {
	if e == nil || e.closed.Load() || index < 0 || index >= len(e.axTargets) {
		return false
	}
	if index < len(e.axSubIndex) {
		if ti := e.axSubIndex[index]; ti >= 0 {
			group := e.axTargets[index]
			if group == nil || group.detached || group.effectiveDisabled() || group.kind != kindTabs || !nodeAttached(e.root, group) {
				return false
			}
			switch action {
			case "press":
				if !e.selectTab(group, ti) {
					return false
				}
				e.setFocused(group)
				e.invalidateNow()
				return true
			case "focus":
				if group.focusable() {
					e.setFocused(group)
					e.invalidateNow()
					return true
				}
				return false
			default:
				return false
			}
		}
	}
	return e.AccessibilityNodeAction(e.axTargets[index], action)
}

// AccessibilityPerformPress is shorthand for AccessibilityAction(index, "press").
func (e *Engine) AccessibilityPerformPress(index int) bool {
	return e.AccessibilityAction(index, "press")
}
