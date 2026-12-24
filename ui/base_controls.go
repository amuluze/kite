package ui

// ButtonBase returns a behavior-complete button container with no button chrome.
// It reuses kindButton focus, click/Enter/Space activation and AXButton behavior,
// lays out custom Children horizontally as its natural content size, and paints
// no default background, border or focus ring unless you style it (via BaseStyle,
// Style or StyleWhen). Put user styles after BaseStyle to override defaults.
func ButtonBase() *Node {
	n := newElement(kindButton)
	n.dir = Horizontal
	n.st.Align = AlignCenter
	n.ensureInter().bare = true
	n.BaseStyle(
		Background(ColorClear),
		Radius(0),
		BorderWidth(0),
		Padding(0),
	)
	return n
}

// CheckboxBase returns a toggle checkbox bound to value with minimal built-in
// appearance. Without Children it paints a small 18x18 indicator box; with
// Children it renders your custom indicator instead and sizes to them. Click and
// Space toggle the bound signal and toggle behavior/AX actions are reused.
func CheckboxBase(value *Signal[bool]) *Node {
	n := Checkbox(value, "")
	n.ensureInter().bare = true
	n.dir = Horizontal
	n.st.Align = AlignCenter
	return n
}

// SwitchBase returns a toggle switch bound to value with AXRoleSwitch role and
// minimal chrome. Without Children it paints the standard track/thumb switch;
// with Children it renders your custom content and sizes to it.
func SwitchBase(value *Signal[bool]) *Node {
	n := Switch(value)
	n.ensureInter().bare = true
	n.dir = Horizontal
	n.st.Align = AlignCenter
	n.Role(AXRoleSwitch)
	return n
}

// SliderBase returns a slider bound to value in [min, max] with minimal chrome.
// Horizontal by default; call .Vertical() for a vertical slider (maximum at top).
// Without Children it paints track/thumb; with Children it renders your custom
// indicator and sizes to it. Click/drag and arrow/Page/Home/End keys still work.
func SliderBase(value *Signal[float64], min, max float64) *Node {
	n := Slider(value, min, max)
	n.ensureInter().bare = true
	n.dir = Horizontal
	return n
}

// TextFieldBase returns a single-line text field bound to value with transparent
// background, no border/radius and minimal padding. It reuses the exact TextInput
// text editing, selection, undo and IME state machine; style it with BaseStyle,
// Style or StyleWhen (for example Focused() border).
func TextFieldBase(value *Signal[string]) *Node {
	n := TextInput(value)
	n.ensureInter().bare = true
	n.BaseStyle(
		Background(ColorClear),
		BorderWidth(0),
		Radius(0),
		PaddingXY(4, 4),
	)
	return n
}

func (n *Node) isBare() bool {
	return n != nil && n.inter != nil && n.inter.bare
}
