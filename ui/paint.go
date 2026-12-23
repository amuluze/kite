package ui

import "math"

// OpKind identifies a draw command in a Scene.
type OpKind uint8

const (
	// OpRect fills a (possibly rounded) rectangle.
	OpRect OpKind = iota
	// OpStrokeRect strokes a rounded rectangle border.
	OpStrokeRect
	// OpText draws a single-line string at the baseline point (X, Y).
	OpText
	// OpLine draws a stroked line segment from (X, Y) to (X2, Y2).
	OpLine
	// OpClip intersects the clip region with Rect and saves the graphics state.
	OpClip
	// OpUnclip restores the graphics state saved by the matching OpClip.
	OpUnclip
)

// Op is one backend-independent drawing command. Coordinates are in points
// with a top-left origin.
type Op struct {
	Kind       OpKind
	Rect       Rect
	Radius     float64
	Color      Color
	Width      float64
	X, Y       float64
	X2, Y2     float64
	Text       string
	FontSize   float64
	FontWeight FontWeight
}

// Scene is the display list produced by a UI tree for one frame. Ops belongs
// to the engine that built it; see Engine.Scene.
type Scene struct {
	Width, Height float64
	Ops           []Op
}

func (e *Engine) buildScene() Scene {
	// Two buffers alternate, so a scene a caller still holds survives the
	// next build, which writes the other one.
	i := e.sceneFlip
	e.sceneFlip ^= 1
	s := Scene{Width: e.width, Height: e.height, Ops: e.sceneBufs[i][:0]}
	e.paintNode(e.root, &s)
	e.sceneBufs[i] = s.Ops
	e.scene = s
	e.paintDirty = false
	return s
}

func (e *Engine) paintNode(n *Node, s *Scene) {
	// Background and border first, then widget-specific content, then children.
	// Every clickable node answers hover and press: primary buttons with the
	// accent pair, everything else with Hover and Pressed.
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	bg := n.st.Background
	if disabled && n.kind == kindButton {
		bg = th.SurfaceAlt
	}
	if !disabled && n.clickable() {
		pressed, hovered := th.Pressed, th.Hover
		if n.kind == kindButton && n.primary {
			pressed, hovered = th.AccentPressed, th.AccentHover
		}
		switch {
		case n.pressed:
			bg = pressed
		case n.hovered:
			bg = hovered
		}
	}
	if bg.A > 0 {
		s.Ops = append(s.Ops, Op{
			Kind:   OpRect,
			Rect:   n.abs,
			Radius: n.st.Radius,
			Color:  bg,
		})
	}
	if n.st.BorderWidth > 0 && n.st.BorderColor.A > 0 {
		border := n.st.BorderColor
		if (n.kind == kindTextInput || n.kind == kindTextArea || n.kind == kindSelect || n.kind == kindColorPicker) && n.focused && !disabled {
			border = th.Focus
		}
		w := n.st.BorderWidth
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   n.abs.Inset(w / 2),
			Radius: math.Max(0, n.st.Radius-w/2),
			Color:  border,
			Width:  w,
		})
	}

	if n.kind == kindButton && n.focused && !disabled {
		ring := th.Focus
		if n.primary {
			ring = th.OnAccent
		}
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   n.abs.Inset(1.5),
			Radius: math.Max(0, n.st.Radius-1.5),
			Color:  ring,
			Width:  2,
		})
	}
	if e.fileDropTarget == n && n.onDropFiles != nil && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   n.abs.Inset(1.5),
			Radius: math.Max(0, n.st.Radius-1),
			Color:  th.Accent,
			Width:  2.5,
		})
	}
	fg := n.st.Foreground
	if disabled {
		fg = th.Muted
	}
	switch n.kind {
	case kindRichText:
		e.paintRichText(n, s)
	case kindText:
		e.paintStaticSelection(n, s)
		cr := n.contentRect()
		if n.maxLines > 0 {
			display := n.text
			if n.ellipsis {
				display = e.truncateLineEllipsis(display, cr.W, n.st.FontSize, n.st.FontWeight, false, n.ellipsisMarker())
			}
			s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
			e.emitText(s, n, display, cr, n.st.TextAlign, fg)
			s.Ops = append(s.Ops, Op{Kind: OpUnclip})
		} else {
			e.emitText(s, n, n.text, cr, n.st.TextAlign, fg)
		}
	case kindWrap:
		e.paintWrap(n, s)
	case kindButton:
		e.emitText(s, n, n.text, n.contentRect(), TextCenter, fg)
	case kindTextInput:
		e.paintTextInput(n, s)
	case kindTextArea:
		e.paintTextArea(n, s)
	case kindCheckbox:
		e.paintCheckbox(n, s)
	case kindSlider:
		e.paintSlider(n, s)
	case kindSwitch:
		e.paintSwitch(n, s)
	case kindProgress:
		e.paintProgress(n, s)
	case kindTabs:
		e.paintTabs(n, s)
	case kindSelect:
		e.paintSelect(n, s)
	case kindColorPicker:
		e.paintColorPicker(n, s)
	}
	if n.kind == kindScroll {
		cr := n.contentRect()
		s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
		for _, c := range n.children {
			e.paintNode(c, s)
		}
		s.Ops = append(s.Ops, Op{Kind: OpUnclip})
		e.paintScrollbars(n, th, s)
		return
	}
	for _, c := range n.children {
		e.paintNode(c, s)
	}
}

func (e *Engine) paintWrap(n *Node, s *Scene) {
	cr := n.contentRect()
	if n.text == "" || cr.W <= 0 {
		return
	}
	e.paintStaticSelection(n, s)
	th := n.resolvedTheme()
	color := n.st.Foreground
	if n.effectiveDisabled() {
		color = th.Muted
	}
	lines := e.wrapLines(n.text, n.st.FontSize, n.st.FontWeight, cr.W, n.maxLines, n.ellipsis, n.ellipsisMarker())
	if len(lines) == 0 {
		return
	}
	if n.maxLines > 0 {
		s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	}
	m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	if lineH <= 0 {
		lineH = n.st.FontSize
	}
	for i, line := range lines {
		if line == "" {
			continue
		}
		lm := e.measureText(line, n.st.FontSize, n.st.FontWeight)
		x := cr.X
		switch n.st.TextAlign {
		case TextCenter:
			x += (cr.W - lm.Width) / 2
		case TextEnd:
			x += cr.W - lm.Width
		}
		s.Ops = append(s.Ops, Op{
			Kind:       OpText,
			X:          x,
			Y:          cr.Y + float64(i)*lineH + m.Ascent,
			Text:       line,
			FontSize:   n.st.FontSize,
			FontWeight: n.st.FontWeight,
			Color:      color,
		})
	}
	if n.maxLines > 0 {
		s.Ops = append(s.Ops, Op{Kind: OpUnclip})
	}
}

func (e *Engine) emitText(s *Scene, n *Node, text string, cr Rect, align TextAlign, color Color) {
	if text == "" || cr.W <= 0 {
		return
	}
	m := e.measureText(text, n.st.FontSize, n.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	if lineH <= 0 {
		lineH = n.st.FontSize
	}
	baseline := cr.Y + (cr.H-lineH)/2 + m.Ascent
	x := cr.X
	switch align {
	case TextCenter:
		x += (cr.W - m.Width) / 2
	case TextEnd:
		x += cr.W - m.Width
	}
	s.Ops = append(s.Ops, Op{
		Kind:       OpText,
		X:          x,
		Y:          baseline,
		Text:       text,
		FontSize:   n.st.FontSize,
		FontWeight: n.st.FontWeight,
		Color:      color,
	})
}

func (e *Engine) paintTextInput(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 {
		return
	}
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	fg := n.st.Foreground
	if disabled {
		fg = th.Muted
	}
	focused := n.focused && !disabled
	baseX := cr.X - n.scrollX
	display, caret, compStart, compEnd := e.textInputDisplay(n)
	if display == "" && n.placeholder != "" {
		e.emitText(s, n, n.placeholder, cr, TextStart, th.Muted)
	}
	if focused && n.marked == "" {
		runes := []rune(n.text)
		start, end := n.selectionBounds(len(runes))
		if start < end {
			x1 := baseX + e.measureText(runePrefix(n.text, start), n.st.FontSize, n.st.FontWeight).Width
			x2 := baseX + e.measureText(runePrefix(n.text, end), n.st.FontSize, n.st.FontWeight).Width
			if x2 > x1 {
				s.Ops = append(s.Ops, Op{
					Kind:  OpRect,
					Rect:  Rect{X: x1, Y: cr.Y + 1, W: x2 - x1, H: cr.H - 2},
					Color: th.Accent.WithAlpha(0.25),
				})
			}
		}
	}
	textRect := cr
	textRect.X = baseX
	e.emitText(s, n, display, textRect, TextStart, fg)
	if focused && n.marked != "" && !n.password {
		if compEnd > compStart {
			x1 := baseX + e.measureText(runePrefix(display, compStart), n.st.FontSize, n.st.FontWeight).Width
			x2 := baseX + e.measureText(runePrefix(display, compEnd), n.st.FontSize, n.st.FontWeight).Width
			s.Ops = append(s.Ops, Op{
				Kind:  OpLine,
				X:     x1,
				Y:     cr.Y + cr.H - 1.5,
				X2:    x2,
				Y2:    cr.Y + cr.H - 1.5,
				Width: 1,
				Color: th.Accent,
			})
		}
		s.Ops = append(s.Ops, Op{Kind: OpUnclip})
		return
	}
	if focused {
		runes := []rune(display)
		if caret < 0 {
			caret = 0
		}
		if caret > len(runes) {
			caret = len(runes)
		}
		prefix := runePrefix(display, caret)
		m := e.measureText(prefix, n.st.FontSize, n.st.FontWeight)
		x := baseX + m.Width
		s.Ops = append(s.Ops, Op{
			Kind:  OpLine,
			X:     x,
			Y:     cr.Y + 2,
			X2:    x,
			Y2:    cr.Y + cr.H - 2,
			Width: 1,
			Color: fg,
		})
	}
	s.Ops = append(s.Ops, Op{Kind: OpUnclip})
}

func (e *Engine) paintTextArea(n *Node, s *Scene) {
	cr := n.contentRect()
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	fg := n.st.Foreground
	if disabled {
		fg = th.Muted
	}
	focused := n.focused && !disabled
	m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
	lineH := math.Ceil(m.Ascent + m.Descent)
	if lineH <= 0 {
		lineH = n.st.FontSize
	}
	display := n.text
	compStart, compEnd := -1, -1
	if focused && n.marked != "" {
		display, compStart, compEnd = n.composedText()
	}
	lines := splitTextLines(display)
	if display == "" && n.placeholder != "" {
		for i, pl := range splitTextLines(n.placeholder) {
			if pl == "" {
				continue
			}
			lm := e.measureText(pl, n.st.FontSize, n.st.FontWeight)
			x := cr.X
			switch n.st.TextAlign {
			case TextCenter:
				x += (cr.W - lm.Width) / 2
			case TextEnd:
				x += cr.W - lm.Width
			}
			s.Ops = append(s.Ops, Op{
				Kind:       OpText,
				X:          x,
				Y:          cr.Y + float64(i)*lineH + m.Ascent,
				Text:       pl,
				FontSize:   n.st.FontSize,
				FontWeight: n.st.FontWeight,
				Color:      th.Muted,
			})
		}
	}
	if focused {
		runes := []rune(display)
		start, end := compStart, compEnd
		if n.marked == "" {
			start, end = n.selectionBounds(len(runes))
		}
		if start < end {
			accent := th.Accent.WithAlpha(0.25)
			lineStart := 0
			for i, line := range lines {
				lineLen := len([]rune(line))
				lineEnd := lineStart + lineLen
				a, b := max(start, lineStart), min(end, lineEnd)
				if b > a {
					lm := e.measureText(line, n.st.FontSize, n.st.FontWeight)
					base := cr.X - n.scrollX
					switch n.st.TextAlign {
					case TextCenter:
						base += (cr.W - lm.Width) / 2
					case TextEnd:
						base += cr.W - lm.Width
					}
					x1 := base + e.measureText(string(runes[lineStart:a]), n.st.FontSize, n.st.FontWeight).Width
					x2 := base + e.measureText(string(runes[lineStart:b]), n.st.FontSize, n.st.FontWeight).Width
					if x2 > x1 {
						top := cr.Y + float64(i)*lineH - n.scrollY
						s.Ops = append(s.Ops, Op{
							Kind:  OpRect,
							Rect:  Rect{X: x1, Y: top + 1, W: x2 - x1, H: lineH - 2},
							Color: accent,
						})
					}
				}
				lineStart = lineEnd + 1
			}
		}
	}
	for i, line := range lines {
		if line == "" {
			continue
		}
		lm := e.measureText(line, n.st.FontSize, n.st.FontWeight)
		x := cr.X - n.scrollX
		switch n.st.TextAlign {
		case TextCenter:
			x += (cr.W - lm.Width) / 2
		case TextEnd:
			x += cr.W - lm.Width
		}
		s.Ops = append(s.Ops, Op{
			Kind:       OpText,
			X:          x,
			Y:          cr.Y + float64(i)*lineH - n.scrollY + m.Ascent,
			Text:       line,
			FontSize:   n.st.FontSize,
			FontWeight: n.st.FontWeight,
			Color:      fg,
		})
	}
	if focused && n.marked == "" {
		runes := []rune(n.text)
		caret := n.caret
		if caret < 0 {
			caret = 0
		}
		if caret > len(runes) {
			caret = len(runes)
		}
		lineIdx, col := caretLineCol(runes, caret)
		lineText := ""
		if lineIdx >= 0 && lineIdx < len(lines) {
			lineText = lines[lineIdx]
		}
		prefix := runePrefix(lineText, col)
		lm := e.measureText(prefix, n.st.FontSize, n.st.FontWeight)
		lineWidth := e.measureText(lineText, n.st.FontSize, n.st.FontWeight).Width
		x := cr.X - n.scrollX
		switch n.st.TextAlign {
		case TextCenter:
			x += (cr.W - lineWidth) / 2
		case TextEnd:
			x += cr.W - lineWidth
		}
		x += lm.Width
		top := cr.Y + float64(lineIdx)*lineH - n.scrollY
		s.Ops = append(s.Ops, Op{
			Kind:  OpLine,
			X:     x,
			Y:     top + 2,
			X2:    x,
			Y2:    top + lineH - 2,
			Width: 1,
			Color: fg,
		})
	}
	s.Ops = append(s.Ops, Op{Kind: OpUnclip})
}

func (e *Engine) paintCheckbox(n *Node, s *Scene) {
	cr := n.contentRect()
	const box = 18.0
	bx := cr.X
	by := cr.Y + (cr.H-box)/2
	boxRect := Rect{X: bx, Y: by, W: box, H: box}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	accent, checkmark, field, border := th.Accent, th.CheckMark, th.Field, th.Border
	if disabled {
		accent, checkmark = th.Track, th.Muted
	}
	if n.indeterminate {
		s.Ops = append(s.Ops,
			Op{Kind: OpRect, Rect: boxRect, Radius: 4, Color: accent},
			Op{Kind: OpLine, X: bx + 4, Y: by + 9, X2: bx + 14, Y2: by + 9, Width: 2, Color: checkmark},
		)
	} else if n.checkedFlag {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: boxRect, Radius: 4, Color: accent})
		// checkmark
		s.Ops = append(s.Ops,
			Op{Kind: OpLine, X: bx + 4, Y: by + 9.5, X2: bx + 8, Y2: by + 13.5, Width: 2, Color: checkmark},
			Op{Kind: OpLine, X: bx + 8, Y: by + 13.5, X2: bx + 14.5, Y2: by + 5.5, Width: 2, Color: checkmark},
		)
	} else {
		s.Ops = append(s.Ops,
			Op{Kind: OpRect, Rect: boxRect, Radius: 4, Color: field},
			Op{Kind: OpStrokeRect, Rect: boxRect.Inset(0.5), Radius: 3.5, Width: 1, Color: border},
		)
	}
	if n.focused && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   Rect{X: bx - 2.5, Y: by - 2.5, W: box + 5, H: box + 5},
			Radius: 6.5,
			Color:  th.Focus,
			Width:  2,
		})
	}
	if n.text != "" {
		label := Rect{X: bx + box + 8, Y: cr.Y, W: cr.W - box - 8, H: cr.H}
		color := n.st.Foreground
		if disabled {
			color = th.Muted
		}
		e.emitText(s, n, n.text, label, TextStart, color)
	}
}

func (e *Engine) paintSlider(n *Node, s *Scene) {
	cr := n.contentRect()
	const thumb = 16.0
	trackX := cr.X + thumb/2
	trackW := cr.W - thumb
	if trackW <= 0 {
		return
	}
	cy := cr.Y + cr.H/2
	lo, hi := n.sliderMin, n.sliderMax
	frac := 0.0
	if hi > lo {
		frac = clamp((n.sliderValue-lo)/(hi-lo), 0, 1)
	}
	tx := trackX + frac*trackW
	th := n.resolvedTheme()
	fill, knob := th.Accent, th.Accent
	if n.effectiveDisabled() {
		fill, knob = th.Track, th.Border
	}
	s.Ops = append(s.Ops, Op{
		Kind:   OpRect,
		Rect:   Rect{X: trackX, Y: cy - 2, W: trackW, H: 4},
		Radius: 2,
		Color:  th.Track,
	})
	if tx > trackX {
		s.Ops = append(s.Ops, Op{
			Kind:   OpRect,
			Rect:   Rect{X: trackX, Y: cy - 2, W: tx - trackX, H: 4},
			Radius: 2,
			Color:  fill,
		})
	}
	s.Ops = append(s.Ops, Op{
		Kind:   OpRect,
		Rect:   Rect{X: tx - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb},
		Radius: thumb / 2,
		Color:  knob,
	})
	if n.focused && !n.effectiveDisabled() {
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   Rect{X: tx - thumb/2 - 3, Y: cy - thumb/2 - 3, W: thumb + 6, H: thumb + 6},
			Radius: (thumb + 6) / 2,
			Color:  th.Focus,
			Width:  2,
		})
	}
}

func runePrefix(s string, idx int) string {
	if idx <= 0 {
		return ""
	}
	i := 0
	for pos := range s {
		if i == idx {
			return s[:pos]
		}
		i++
	}
	return s
}
