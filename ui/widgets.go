package ui

import "fmt"

// Column returns a vertical container. Chain .Fill() to fill the window or
// .Children to add children inline.
func Column() *Node {
	n := newElement(kindBox)
	n.dir = Vertical
	return n
}

// Row returns a horizontal container.
func Row() *Node {
	n := newElement(kindBox)
	n.dir = Horizontal
	return n
}

// Stack returns an overlay container whose children share the same area.
func Stack() *Node {
	n := newElement(kindBox)
	n.dir = Overlay
	return n
}

// Text displays a string bound to a signal, memo or function. Plain strings do
// not create a binding.
func Text[V StringValue](v V) *Node {
	n := newElement(kindText)
	bindString(v, n.setText)
	return n
}

// Textf formats text with fmt.Sprintf, reading reactive arguments and
// following them.
func Textf(format string, args ...any) *Node {
	n := newElement(kindText)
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
	n.st.PaddingLeft, n.st.PaddingRight = 14, 14
	n.st.PaddingTop, n.st.PaddingBottom = 7, 7
	n.st.Radius = 7
	n.st.FontSize = 14
	n.st.FontWeight = WeightMedium
	n.st.TextAlign = TextCenter
	if primary {
		n.st.Background = DefaultTheme.Accent
		n.st.Foreground = DefaultTheme.OnAccent
	} else {
		n.st.Background = DefaultTheme.SurfaceAlt
		n.st.Foreground = DefaultTheme.Text
	}
	bindString(label, n.setText)
	return n
}

// TextInput returns a single-line text field bound to value. Clicking it
// focuses it; typed characters and Backspace edit the signal.
func TextInput(value *Signal[string]) *Node {
	n := newElement(kindTextInput)
	n.value = value
	n.st.PaddingLeft, n.st.PaddingRight = 9, 9
	n.st.PaddingTop, n.st.PaddingBottom = 7, 7
	n.st.Radius = 6
	n.st.Background = DefaultTheme.Field
	n.st.Foreground = DefaultTheme.Text
	n.st.BorderWidth = 1
	n.st.BorderColor = DefaultTheme.Border
	n.st.FontSize = 14
	if value != nil {
		bindString(value, n.setText)
	}
	return n
}

// TextField is an alias for TextInput.
func TextField(value *Signal[string]) *Node { return TextInput(value) }

// Checkbox returns a checkbox bound to value with a bound label.
func Checkbox[V StringValue](value *Signal[bool], label V) *Node {
	n := newElement(kindCheckbox)
	n.checked = value
	n.st.Foreground = DefaultTheme.Text
	n.st.FontSize = 14
	if value != nil {
		bindBool(value, func(b bool) {
			n.checkedFlag = b
			n.styleChanged()
		})
	}
	bindString(label, n.setText)
	return n
}

// Slider returns a horizontal slider bound to value in [min, max].
func Slider(value *Signal[float64], min, max float64) *Node {
	n := newElement(kindSlider)
	n.slider = value
	n.sliderMin, n.sliderMax = min, max
	n.sliderValue = min
	if value != nil {
		n.sliderValue = clamp(value.Peek(), min, max)
		Bind(func() float64 { return clamp(value.Get(), min, max) }, func(v float64) {
			n.sliderValue = v
			n.styleChanged()
		})
	}
	return n
}

// Divider returns a one-point horizontal rule filling its parent width.
func Divider() *Node {
	n := newElement(kindDivider)
	n.st.Width = FillDim
	n.st.Height = Px(1)
	n.st.Background = DefaultTheme.Border
	return n
}

// Spacer expands along its parent's main axis to push siblings apart.
func Spacer() *Node {
	return newElement(kindSpacer)
}

// Show builds then when cond is true and otherwise (when provided) when it is
// false. It rebuilds that branch whenever cond changes and disposes the old
// branch's bindings.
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
