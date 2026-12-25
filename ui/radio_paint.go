package ui

// paintRadio draws the circular radio indicator, focus ring and bound label
// for kindRadio nodes (selection/dot behavior is wired by RadioGroup).
func (e *Engine) paintRadio(n *Node, s *Scene) {
	cr := n.contentRect()
	const box = 18.0
	bx := cr.X
	by := cr.Y + (cr.H-box)/2
	boxRect := Rect{X: bx, Y: by, W: box, H: box}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	radius := box / 2

	field, border, accent, mark := th.Field, th.Border, th.Accent, th.OnAccent
	if disabled {
		accent = th.Track
		mark = th.Muted
	}
	if n.checkedFlag {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: boxRect, Radius: radius, Color: accent})
		inner := boxRect.Inset(5)
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: inner, Radius: inner.W / 2, Color: mark})
	} else {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: boxRect, Radius: radius, Color: field})
		s.Ops = append(s.Ops, Op{Kind: OpStrokeRect, Rect: boxRect.Inset(0.5), Radius: radius - 0.5, Width: 1, Color: border})
	}
	if n.focused && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   boxRect.Inset(-2.5),
			Radius: radius + 2.5,
			Color:  th.Focus,
			Width:  2,
		})
	}
	if n.text != "" {
		label := Rect{X: bx + box + th.Metrics.SpaceSM, Y: cr.Y, W: max(0, cr.W-box-th.Metrics.SpaceSM), H: cr.H}
		color := n.paintFg()
		if disabled {
			color = th.Muted
		}
		e.emitText(s, n, n.text, label, TextStart, color)
	}
}
