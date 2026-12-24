package ui

import "math"

func (e *Engine) paintSwitch(n *Node, s *Scene) {
	if n.isBare() && len(n.children) > 0 {
		return
	}
	cr := n.contentRect()
	const trackW, trackH, thumbSize = 38.0, 22.0, 18.0
	tx := cr.X
	ty := cr.Y + (cr.H-trackH)/2
	trackRect := Rect{X: tx, Y: ty, W: trackW, H: trackH}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	on := n.checkedFlag

	trackColor := th.Field
	if on {
		trackColor = th.Accent
	}
	if !disabled && on {
		if n.pressed {
			trackColor = th.AccentPressed
		} else if n.hovered {
			trackColor = th.AccentHover
		}
	}
	if disabled {
		if on {
			trackColor = th.Track
		} else {
			trackColor = th.SurfaceAlt
		}
	}
	s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: trackRect, Radius: trackH / 2, Color: trackColor})
	if !on && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind: OpStrokeRect, Rect: trackRect.Inset(0.5), Radius: trackH/2 - 0.5, Width: 1, Color: th.Border,
		})
	}

	thumbX := tx + 2
	if on {
		thumbX = tx + trackW - 2 - thumbSize
	}
	thumbRect := Rect{X: thumbX, Y: ty + (trackH-thumbSize)/2, W: thumbSize, H: thumbSize}
	thumbColor := th.OnAccent
	if disabled {
		thumbColor = th.Muted
	}
	s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: thumbRect, Radius: thumbSize / 2, Color: thumbColor})
	if !on && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind: OpStrokeRect, Rect: thumbRect.Inset(0.5), Radius: thumbSize/2 - 0.5, Width: 1, Color: th.Border,
		})
	}

	if n.focused && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind: OpStrokeRect, Rect: Rect{X: tx - 3, Y: ty - 3, W: trackW + 6, H: trackH + 6}, Radius: 14, Width: 2, Color: th.Focus,
		})
	}
	gap := th.Metrics.SpaceSM
	if n.text != "" && cr.W > trackW+gap {
		labelRect := Rect{X: tx + trackW + gap, Y: cr.Y, W: cr.W - trackW - gap, H: cr.H}
		fg := n.st.Foreground
		if disabled {
			fg = th.Muted
		}
		e.emitText(s, n, n.text, labelRect, TextStart, fg)
	}
}

func (e *Engine) paintProgress(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	trackColor := th.Track
	if disabled {
		trackColor = th.SurfaceAlt
	}
	s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: cr, Radius: cr.H / 2, Color: trackColor})
	ratio := 0.0
	if n.progressMax > n.progressMin {
		ratio = (n.progressVal - n.progressMin) / (n.progressMax - n.progressMin)
	}
	ratio = math.Max(0, math.Min(1, ratio))
	if ratio > 0 {
		fillColor := th.Accent
		if disabled {
			fillColor = th.Muted
		}
		s.Ops = append(s.Ops, Op{
			Kind: OpRect, Rect: Rect{X: cr.X, Y: cr.Y, W: cr.W * ratio, H: cr.H}, Radius: cr.H / 2, Color: fillColor,
		})
	}
}
