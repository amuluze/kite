package ui

import (
	"fmt"
	"math"
)

// Column returns a vertical container. Chain .Fill() to fill the window or
// .Children to add children inline.
func Column() *Node {
	n := newElement(kindBox)
	n.dir = Vertical
	return n
}

// Row returns a horizontal container. Children never wrap implicitly; use Flow
// for a horizontal wrapping container.
func Row() *Node {
	n := newElement(kindBox)
	n.dir = Horizontal
	return n
}

// Flow returns a horizontal wrapping container. Items flow left to right and
// wrap to a new line when the next item's outer width (including margins) plus
// Gap would exceed the content width. Gap applies both between items on a line
// and between lines. Inside a line, Align (or per-item AlignSelf) aligns items
// vertically; JustifyStart/Center/End position the line horizontally.
func Flow() *Node {
	n := newElement(kindBox)
	n.dir = Horizontal
	n.st.flowWrap = true
	return n
}

// Center returns a container that centers its children on both axes. Chain
// .Fill() to center inside the available area; otherwise it sizes to its
// children and fills only the parent's constraints.
func Center() *Node {
	n := newElement(kindBox)
	n.dir = Vertical
	n.st.Align = AlignCenter
	n.st.Justify = JustifyCenter
	return n
}

// Stack returns an overlay container whose children are drawn on top of each
// other and placed by the container's Align and Justify. Chain .Fill() to
// cover the whole area.
func Stack() *Node {
	n := newElement(kindBox)
	n.dir = Overlay
	return n
}

// Grid returns a container that lays its children out in a fixed number of
// equal-width columns and implicit auto-height rows, in source order (row
// major). columns must be at least 1. Gap spaces columns and rows alike; each
// row's height is the tallest cell's outer height. Align/AlignSelf control
// horizontal alignment inside a cell (AlignStretch fills the cell width);
// Vertical Fill/Percent heights resolve against the row height. Justify
// distributes the grid's rows vertically when the grid has extra height.
// Dynamic Show/Each fragments participate like Column/Row.
func Grid(columns int) *Node {
	if columns < 1 {
		panic("ui: Grid columns must be >= 1")
	}
	n := newElement(kindBox)
	n.dir = Vertical
	n.gridCols = columns
	return n
}

// Text displays a string bound to a signal, memo or function. Plain strings do
// not create a binding.
func Text[V StringValue](v V) *Node {
	n := newElement(kindText)
	bindString(v, n.setText)
	return n
}

// Wrap displays text broken into lines that fit the node's content width.
// Explicit newlines are preserved; Latin text prefers word boundaries and CJK
// breaks between runes. Pass a string, signal, memo or function.
func Wrap[V StringValue](v V) *Node {
	n := newElement(kindWrap)
	bindString(v, n.setText)
	return n
}

// MaxLines limits the number of lines drawn by Wrap (Text always draws one
// line). By default a truncated line ends with "…" and does not exceed the
// content width; pass ellipsis=false to omit the ellipsis and hard-clip instead.
// lines <= 0 removes the limit. It only affects Text and Wrap nodes.
func (n *Node) MaxLines(lines int, ellipsis ...bool) *Node {
	if n == nil || (n.kind != kindWrap && n.kind != kindText && n.kind != kindRichText) {
		return n
	}
	changedLines := lines
	if lines <= 0 {
		changedLines = 0
	} else if n.kind == kindText {
		changedLines = 1
	}
	showEllipsis := changedLines > 0
	if changedLines > 0 && len(ellipsis) > 0 {
		showEllipsis = ellipsis[0]
	}
	if n.maxLines == changedLines && n.ellipsis == showEllipsis {
		return n
	}
	n.maxLines, n.ellipsis = changedLines, showEllipsis
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, n.kind != kindText)
	} else {
		n.paintChanged()
	}
	return n
}

// Ellipsis sets the custom truncation marker used when MaxLines enables
// ellipsis (for Text, Wrap, and RichText). An empty string resets the marker to
// the default "…". Changing only the marker when MaxLines is off has no effect
// until ellipsis truncation is active.
func (n *Node) Ellipsis(symbol string) *Node {
	if n == nil || (n.kind != kindText && n.kind != kindWrap && n.kind != kindRichText) {
		return n
	}
	if n.ellipsisText != symbol {
		n.ellipsisText = symbol
		if n.engine != nil {
			n.engine.layoutNodeChanged(n, true)
		} else {
			n.paintChanged()
		}
	}
	return n
}

func (n *Node) ellipsisMarker() string {
	if n != nil && n.ellipsisText != "" {
		return n.ellipsisText
	}
	return "…"
}

// Textf formats text with fmt.Sprintf, reading reactive arguments (signals and
// memos, which implement fmt.Formatter) and following them. When no argument
// implements fmt.Formatter the formatted string is computed once directly
// without allocating a static Effect that could never re-run.
func Textf(format string, args ...any) *Node {
	n := newElement(kindText)
	hasReactive := false
	for i := range args {
		if _, ok := args[i].(fmt.Formatter); ok {
			hasReactive = true
			break
		}
	}
	if !hasReactive {
		n.setText(fmt.Sprintf(format, args...))
		return n
	}
	NewEffect(func() {
		n.setText(fmt.Sprintf(format, args...))
	})
	return n
}

// Button returns a standard button whose label follows label.
func Button[V StringValue](label V) *Node {
	return newButton(label, false)
}

// PrimaryButton returns an accent-colored button.
func PrimaryButton[V StringValue](label V) *Node {
	return newButton(label, true)
}

func newButton[V StringValue](label V, primary bool) *Node {
	n := newElement(kindButton)
	n.primary = primary
	th := n.resolvedTheme()
	n.st.PaddingLeft, n.st.PaddingRight = th.Metrics.SpaceMD, th.Metrics.SpaceMD
	n.st.PaddingTop, n.st.PaddingBottom = 7, 7
	n.st.Radius = th.Metrics.RadiusControl
	n.st.FontSize = th.Metrics.FontSizeBody
	n.st.FontWeight = WeightMedium
	n.st.TextAlign = TextCenter
	if primary {
		n.st.Background = th.Accent
		n.st.Foreground = th.OnAccent
	} else {
		n.st.Background = th.SurfaceAlt
		n.st.Foreground = th.Text
	}
	bindString(label, n.setText)
	return n
}

// TextInput returns a single-line text field bound to value. Clicking it
// focuses it; typed characters and Backspace edit the signal.
func TextInput(value *Signal[string]) *Node {
	n := newElement(kindTextInput)
	n.value = value
	th := n.resolvedTheme()
	n.st.PaddingLeft, n.st.PaddingRight = 9, 9
	n.st.PaddingTop, n.st.PaddingBottom = 7, 7
	n.st.Radius = th.Metrics.RadiusControl
	n.st.Background = th.Field
	n.st.Foreground = th.Text
	n.st.BorderWidth = 1
	n.st.BorderColor = th.Border
	n.st.FontSize = th.Metrics.FontSizeBody
	if value != nil {
		bindString(value, n.setText)
	}
	return n
}

// TextField is an alias for TextInput.
func TextField(value *Signal[string]) *Node { return TextInput(value) }

// Placeholder sets the hint text drawn when a TextInput or TextArea is empty.
func (n *Node) Placeholder(text string) *Node {
	if n == nil {
		return n
	}
	if n.kind != kindTextInput && n.kind != kindTextArea {
		return n
	}
	if n.placeholder != text {
		n.placeholder = text
		n.paintChanged()
	}
	return n
}

// Password enables bullet masking and disables copy/cut of the value for a
// TextInput (calling with no arguments enables it). Paste remains enabled.
func (n *Node) Password(mask ...bool) *Node {
	v := true
	if len(mask) > 0 {
		v = mask[0]
	}
	if n == nil || n.password == v {
		return n
	}
	n.password = v
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, false)
	} else {
		n.paintChanged()
	}
	return n
}

// TextArea returns a multi-line text field bound to value. Enter inserts a
// newline; Cmd/Ctrl+Enter triggers OnSubmit. Long content scrolls vertically
// inside a fixed-height area, and long lines are clipped.
func TextArea(value *Signal[string]) *Node {
	n := newElement(kindTextArea)
	n.value = value
	th := n.resolvedTheme()
	n.st.PaddingLeft, n.st.PaddingRight = 9, 9
	n.st.PaddingTop, n.st.PaddingBottom = 7, 7
	n.st.Radius = th.Metrics.RadiusControl
	n.st.Background = th.Field
	n.st.Foreground = th.Text
	n.st.BorderWidth = 1
	n.st.BorderColor = th.Border
	n.st.FontSize = th.Metrics.FontSizeBody
	if value != nil {
		bindString(value, n.setText)
	}
	return n
}

// Checkbox returns a checkbox bound to value with a bound label.
func Checkbox[V StringValue](value *Signal[bool], label V) *Node {
	n := newElement(kindCheckbox)
	n.checked = value
	n.st.Foreground = n.resolvedTheme().Text
	n.st.FontSize = n.resolvedTheme().Metrics.FontSizeBody
	if value != nil {
		bindBool(value, func(b bool) {
			n.checkedFlag = b
			n.paintChanged()
		})
	}
	bindString(label, n.setText)
	return n
}

// Indeterminate sets the mixed-state indicator on a Checkbox (default true).
// While indeterminate the box draws a horizontal dash; user toggling clears the
// mixed state and checks the box. Non-Checkbox nodes ignore Indeterminate. For
// reactive sources use .Style(ui.Indeterminate(sig)).
func (n *Node) Indeterminate(v ...bool) *Node {
	if n == nil || n.kind != kindCheckbox {
		return n
	}
	n.claimStyleProp(stylePropIndeterminate)
	b := true
	if len(v) > 0 {
		b = v[0]
	}
	if n.indeterminate != b {
		n.indeterminate = b
		n.paintChanged()
	}
	return n
}

// Slider returns a horizontal slider bound to value in [min, max]. When min > max
// the bounds are swapped, matching Progress. Use Step to snap user input to a
// fixed increment anchored at min.
func Slider(value *Signal[float64], min, max float64) *Node {
	if max < min {
		min, max = max, min
	}
	n := newElement(kindSlider)
	n.dir = Horizontal
	n.slider = value
	n.sliderMin, n.sliderMax = min, max
	n.sliderValue = min
	if value != nil {
		n.sliderValue = clamp(value.Peek(), min, max)
		Bind(func() float64 { return clamp(value.Get(), min, max) }, func(v float64) {
			n.sliderValue = v
			n.paintChanged()
		})
	}
	return n
}

// Step sets the increment for user-driven Slider changes (arrow keys, PageUp/
// PageDown, track clicks, and dragging). A step <= 0 or non-finite value clears
// the step and restores continuous range-based movement. External signal writes
// are clamped to [min, max] for display but are not rewritten to the signal.
func (n *Node) Step(step float64) *Node {
	if n == nil || n.kind != kindSlider {
		return n
	}
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		n.sliderStep = 0
		return n
	}
	n.sliderStep = step
	return n
}

// Switch returns a toggle switch bound to value. The optional label is a
// plain string; clicking the track or label toggles the bound bool signal.
func Switch(value *Signal[bool], label ...string) *Node {
	n := newElement(kindSwitch)
	n.checked = value
	if len(label) > 0 {
		n.text = label[0]
	}
	n.st.FontSize = n.resolvedTheme().Metrics.FontSizeBody
	n.st.Foreground = n.resolvedTheme().Text
	if value != nil {
		n.checkedFlag = value.Peek()
		bindBool(value, func(b bool) {
			n.checkedFlag = b
			n.paintChanged()
		})
	}
	return n
}

// Progress returns a non-interactive progress bar bound to value in [min, max]
// (values outside the range are clamped). If min > max, bounds are swapped.
func Progress[V NumberValue](value V, min, max float64) *Node {
	if max < min {
		min, max = max, min
	}
	n := newElement(kindProgress)
	n.progressMin, n.progressMax = min, max
	n.progressVal = min
	bindNumber(value, func(v float64) {
		n.progressVal = clamp(v, n.progressMin, n.progressMax)
		n.paintChanged()
	})
	return n
}

// Divider returns a one-point horizontal rule filling its parent width.
func Divider() *Node {
	n := newElement(kindDivider)
	n.st.Width = FillDim
	n.st.Height = Px(1)
	n.st.Background = n.resolvedTheme().Border
	return n
}

// Spacer expands along its parent's main axis to push siblings apart.
func Spacer() *Node {
	return newElement(kindSpacer)
}

// Scroll returns a vertically scrollable container. Its children are laid out
// top to bottom at their natural heights and clipped to the container's content
// rectangle. Chain .Fill() or set a fixed height to give it a viewport.
func Scroll() *Node {
	n := newElement(kindScroll)
	n.dir = Vertical
	return n
}

// HorizontalScroll returns a horizontally scrollable container. Children are
// laid out left to right at their natural (or fixed) widths and clipped to the
// viewport. Chain .Fill() or set a fixed width to give it a viewport.
func HorizontalScroll() *Node {
	n := Scroll()
	n.dir = Horizontal
	return n
}

// Show builds then when cond is true and otherwise (when provided) when it is
// false. It rebuilds that branch whenever cond changes and disposes the old
// branch's bindings and OnCleanup callbacks. Show is layout-transparent: its
// children participate directly in the nearest non-dynamic parent's axis and
// Gap (like CSS display: contents). Bounds is the union of current child bounds.
// Put Padding/Gap/Fill on an inner container or on the branch children.
func Show[V BoolValue](cond V, then func(), otherwise ...func()) *Node {
	n := newElement(kindDynamic)
	n.dir = Vertical
	n.dyn = &dynamicState{render: func(show bool) {
		if show {
			then()
		} else if len(otherwise) > 0 && otherwise[0] != nil {
			otherwise[0]()
		}
	}}
	bindBool(cond, n.renderDynamic)
	return n
}

// helper clamp
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
