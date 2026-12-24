package ui

import "math"

const (
	tabMinItemW = 64.0
	tabItemPadX = 12.0
)

// Tabs returns a horizontal single-selection tab strip. options are labels
// and selection keys; selected binds the currently selected label. An empty
// or non-matching signal value displays the first option without writing the
// signal until the user selects a tab (or calls keyboard navigation).
func Tabs(options []string, selected *Signal[string]) *Node {
	n := newElement(kindTabs)
	n.options = append([]string(nil), options...)
	n.tabCloseDownIdx = -1
	n.st.FontSize = n.resolvedTheme().Metrics.FontSizeBody
	n.st.Foreground = n.resolvedTheme().Text
	n.selectedIndex = -1
	if len(n.options) > 0 {
		n.selectedIndex = 0
	}
	n.value = selected
	if selected != nil {
		n.selectedIndex = tabIndexForLabel(n.options, selected.Peek())
		n.tabsReveal = n.selectedIndex
		n.tabsRevealSet = true
		bindString(selected, func(label string) {
			n.selectedIndex = tabIndexForLabel(n.options, label)
			if n.engine != nil {
				n.tabsReveal = n.selectedIndex
				n.tabsRevealSet = true
				n.engine.layoutNodeChanged(n, false)
			} else {
				n.paintChanged()
			}
		})
	}
	return n
}

func tabIndexForLabel(options []string, label string) int {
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

const tabCloseExtra = 22.0

// Closable shows a close button on each tab. A non-nil onClose callback
// receives the clicked tab's current label and index and is expected to
// update its own options state (calling SetOptions with the new slice).
// Passing nil disables close buttons and clears the callback. Clicking a
// close button never changes tab selection by itself.
func (n *Node) Closable(onClose func(label string, index int)) *Node {
	if n == nil || n.kind != kindTabs {
		return n
	}
	n.tabsClosable = onClose != nil
	n.tabOnClose = onClose
	if !n.tabsClosable {
		n.tabCloseDownIdx = -1
		if n.engine != nil && n.engine.dragTabClose == n {
			n.engine.dragTabClose = nil
		}
	}
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, true)
	}
	return n
}

// SetOptions replaces a Tabs node's option labels (copied from options) and
// re-syncs selectedIndex from the bound selected signal (or clamps the current
// index when unbound). An unmatched selected signal still falls back to index 0
// display without rewriting the signal, matching initial construction.
func (n *Node) SetOptions(options []string) *Node {
	if n == nil || n.kind != kindTabs {
		return n
	}
	n.options = append([]string(nil), options...)
	switch {
	case len(n.options) == 0:
		n.selectedIndex = -1
	case n.value != nil:
		n.selectedIndex = tabIndexForLabel(n.options, n.value.Peek())
	default:
		if n.selectedIndex < 0 {
			n.selectedIndex = 0
		} else if n.selectedIndex >= len(n.options) {
			n.selectedIndex = len(n.options) - 1
		}
	}
	n.tabCloseDownIdx = -1
	if n.engine != nil {
		n.tabsReveal = n.selectedIndex
		n.tabsRevealSet = true
		n.engine.layoutNodeChanged(n, true)
	}
	return n
}

func (e *Engine) tabItemWidth(label string, fontSize float64, weight FontWeight) float64 {
	w := e.measureText(label, fontSize, weight).Width + 2*tabItemPadX
	return math.Max(tabMinItemW, w)
}

func (e *Engine) tabItemWidthFor(n *Node, label string) float64 {
	w := e.tabItemWidth(label, n.st.FontSize, n.st.FontWeight)
	if n.tabsClosable {
		w += tabCloseExtra
	}
	return w
}

func tabCloseBox(r Rect) Rect {
	return Rect{X: r.X + r.W - tabCloseExtra + 2, Y: r.Y + (r.H-18)/2, W: tabCloseExtra - 4, H: 18}
}

func (e *Engine) tabCloseAtPoint(n *Node, x, y float64) int {
	if n == nil || n.kind != kindTabs || !n.tabsClosable {
		return -1
	}
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 || !cr.Contains(x, y) {
		return -1
	}
	rects := e.tabItemRects(n)
	for i, r := range rects {
		box := tabCloseBox(r)
		if x >= box.X && x < box.X+box.W && y >= box.Y && y < box.Y+box.H {
			return i
		}
	}
	return -1
}

func (e *Engine) tabItemRects(n *Node) []Rect {
	cr := n.contentRect()
	rects := make([]Rect, len(n.options))
	cursor := cr.X - n.scrollX
	for i, label := range n.options {
		w := e.tabItemWidthFor(n, label)
		rects[i] = Rect{X: cursor, Y: cr.Y, W: w, H: cr.H}
		cursor += w
	}
	return rects
}

func (e *Engine) tabIndexAtPoint(n *Node, x, y float64) int {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 || !cr.Contains(x, y) {
		return -1
	}
	rects := e.tabItemRects(n)
	for i, r := range rects {
		if x >= r.X && x < r.X+r.W {
			return i
		}
	}
	return -1
}

func (e *Engine) selectTab(n *Node, index int) bool {
	if n == nil || n.kind != kindTabs || n.effectiveDisabled() || index < 0 || index >= len(n.options) {
		return false
	}
	n.selectedIndex = index
	if n.value != nil {
		n.value.Set(n.options[index])
	}
	n.paintChanged()
	return true
}

func (e *Engine) moveTabSelection(n *Node, target int) {
	if n == nil || len(n.options) == 0 {
		return
	}
	if target < 0 {
		target = 0
	} else if target >= len(n.options) {
		target = len(n.options) - 1
	}
	if target != n.selectedIndex {
		e.selectTab(n, target)
	}
	if n.engine != nil {
		n.tabsReveal = target
		n.tabsRevealSet = true
		n.engine.layoutNodeChanged(n, false)
	}
}

func (e *Engine) syncTabsScroll(n *Node) {
	cr := n.contentRect()
	contentW := 0.0
	for _, label := range n.options {
		contentW += e.tabItemWidthFor(n, label)
	}
	n.scrollXMax = math.Max(0, contentW-cr.W)
	if n.tabsRevealSet {
		n.tabsRevealSet = false
		idx := n.tabsReveal
		if idx >= 0 && idx < len(n.options) && cr.W > 0 {
			x := 0.0
			for i := 0; i < idx; i++ {
				x += e.tabItemWidthFor(n, n.options[i])
			}
			w := e.tabItemWidthFor(n, n.options[idx])
			if x < n.scrollX {
				n.scrollX = x
			} else if x+w > n.scrollX+cr.W {
				n.scrollX = x + w - cr.W
			}
		}
	}
	n.scrollX = clamp(n.scrollX, 0, n.scrollXMax)
}

func (e *Engine) paintTabs(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	// Baseline across the whole strip.
	s.Ops = append(s.Ops, Op{
		Kind: OpLine, X: cr.X, Y: cr.Y + cr.H - 1, X2: cr.X + cr.W, Y2: cr.Y + cr.H - 1, Width: 1, Color: th.Border,
	})
	rects := e.tabItemRects(n)
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	for i, r := range rects {
		selected := i == n.selectedIndex && len(n.options) > 0
		labelW := r.W
		if n.tabsClosable {
			labelW = max(0, r.W-tabCloseExtra)
		}
		labelRect := Rect{X: r.X, Y: r.Y, W: labelW, H: max(0, r.H-2)}
		if selected && !disabled {
			s.Ops = append(s.Ops, Op{
				Kind: OpRect, Rect: Rect{X: r.X + 1, Y: r.Y, W: max(0, r.W-2), H: labelRect.H}, Radius: 4, Color: th.SurfaceAlt,
			})
		}
		if selected {
			underlineColor := th.Accent
			if disabled {
				underlineColor = th.Track
			}
			s.Ops = append(s.Ops, Op{
				Kind: OpRect, Rect: Rect{X: r.X + 4, Y: cr.Y + cr.H - 2, W: max(0, r.W-8), H: 2}, Radius: 1, Color: underlineColor,
			})
		}
		fg := n.st.Foreground
		if !selected || disabled {
			fg = th.Muted
		}
		e.emitText(s, n, n.options[i], labelRect, TextCenter, fg)
		if n.tabsClosable {
			box := tabCloseBox(r)
			if n.tabCloseDownIdx == i {
				s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: box, Radius: 4, Color: th.Pressed})
			}
			col := th.Muted
			if selected && !disabled {
				col = th.Text
			}
			x0, y0 := box.X+4.5, box.Y+4.5
			x1, y1 := box.X+box.W-4.5, box.Y+box.H-4.5
			s.Ops = append(s.Ops,
				Op{Kind: OpLine, X: x0, Y: y0, X2: x1, Y2: y1, Width: 1.5, Color: col},
				Op{Kind: OpLine, X: x0, Y: y1, X2: x1, Y2: y0, Width: 1.5, Color: col},
			)
		}
	}
	if n.focused && !disabled {
		ringRect := cr
		if n.selectedIndex >= 0 && n.selectedIndex < len(rects) {
			ringRect = rects[n.selectedIndex]
		}
		s.Ops = append(s.Ops, Op{
			Kind: OpStrokeRect, Rect: ringRect.Inset(1.5), Radius: 5, Width: 1.5, Color: th.Focus,
		})
	}
	s.Ops = append(s.Ops, Op{Kind: OpUnclip})
}
