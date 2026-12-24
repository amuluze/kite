package ui

import "math"

// SelectPopupHandler presents options for a Select (typically as a native
// popup menu) and returns the chosen option index and whether the user picked
// one. It runs synchronously on the UI thread. Custom backends and tests can
// install a handler with Engine.SetSelectPopupHandler.
type SelectPopupHandler func(anchor Rect, current int, options []string) (index int, ok bool)

// Select returns a dropdown selector bound to a string signal. Like Tabs, an
// unmatched external string displays the first option without overwriting the
// signal until the user chooses an option. Opening the popup delegates to the
// platform handler installed by Engine.SetSelectPopupHandler.
func Select(options any, selected *Signal[string]) *Node {
	n := newElement(kindSelect)
	n.st.PaddingLeft, n.st.PaddingRight = 10, 10
	n.st.PaddingTop, n.st.PaddingBottom = 6, 6
	th := n.resolvedTheme()
	n.st.Radius = th.Metrics.RadiusControl
	n.st.FontSize = th.Metrics.FontSizeBody
	n.st.Background = th.Field
	n.st.Foreground = th.Text
	n.st.BorderWidth = 1
	n.st.BorderColor = th.Border

	n.value = selected
	applyOptionsInput(n, options)
	n.selectedIndex = -1
	if len(n.options) > 0 {
		n.selectedIndex = 0
	}
	if selected != nil {
		n.selectedIndex = optionIndexForLabel(n.options, selected.Peek())
		bindString(selected, func(label string) {
			n.selectedIndex = optionIndexForLabel(n.options, label)
			n.paintChanged()
		})
	}
	return n
}

// SetSelectPopupHandler installs the platform presenter used by Select popups.
// Passing nil disables popups while keeping keyboard direct selection active.
func (e *Engine) SetSelectPopupHandler(fn SelectPopupHandler) {
	if e != nil {
		e.selectPopup = fn
	}
}

func optionIndexForLabel(options []string, label string) int {
	for i, option := range options {
		if option == label {
			return i
		}
	}
	if len(options) > 0 {
		return 0
	}
	return -1
}

func (e *Engine) selectOptionIndex(n *Node, index int) bool {
	if n == nil || n.kind != kindSelect || n.effectiveDisabled() || index < 0 || index >= len(n.options) {
		return false
	}
	n.selectedIndex = index
	if n.value != nil {
		n.value.Set(n.options[index])
	}
	n.paintChanged()
	return true
}

func (e *Engine) moveSelectIndex(n *Node, target int) {
	if n == nil || len(n.options) == 0 {
		return
	}
	if target < 0 {
		target = 0
	} else if target >= len(n.options) {
		target = len(n.options) - 1
	}
	if target != n.selectedIndex {
		e.selectOptionIndex(n, target)
	}
}

func (e *Engine) openSelectPopup(n *Node) {
	if n == nil || n.kind != kindSelect || n.effectiveDisabled() || len(n.options) == 0 {
		return
	}
	e.clearTypeahead(n)
	// Clear transient pressed/hover visual before modal menu runs.
	n.setPressFlag(false)
	n.paintChanged()
	if e.selectPopup == nil {
		return
	}
	options := append([]string(nil), n.options...)
	chosen, ok := e.selectPopup(n.contentRect(), n.selectedIndex, options)
	if ok {
		e.selectOptionIndex(n, chosen)
	}
}

func (e *Engine) paintSelect(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	// Hover/press tint overlays the default Field background (explicit Background wins).
	if !disabled && (n.pressed || n.hovered) && !n.hasStyleProp(stylePropBackground) {
		tint := th.Hover
		if n.pressed {
			tint = th.Pressed
		}
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: cr, Radius: math.Max(0, n.st.Radius-1), Color: tint})
	}

	label := ""
	if n.selectedIndex >= 0 && n.selectedIndex < len(n.options) {
		label = n.options[n.selectedIndex]
	}
	fg := n.st.Foreground
	chevronColor := th.Muted
	if disabled {
		fg = th.Muted
	}
	labelRect := Rect{X: cr.X, Y: cr.Y, W: max(0, cr.W-20), H: cr.H}
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	e.emitText(s, n, label, labelRect, TextStart, fg)
	cx := cr.X + cr.W - 10
	cy := cr.Y + cr.H/2
	s.Ops = append(s.Ops,
		Op{Kind: OpLine, X: cx - 4, Y: cy - 2, X2: cx, Y2: cy + 2, Width: 1.5, Color: chevronColor},
		Op{Kind: OpLine, X: cx, Y: cy + 2, X2: cx + 4, Y2: cy - 2, Width: 1.5, Color: chevronColor},
	)
	s.Ops = append(s.Ops, Op{Kind: OpUnclip})
}
