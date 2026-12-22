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
	return s
}

func (e *Engine) paintNode(n *Node, s *Scene) {
	// Background and border first, then widget-specific content, then children.
	// Every clickable node answers hover and press: primary buttons with the
	// accent pair, everything else with Hover and Pressed.
	bg := n.st.Background
	if n.clickable() {
		pressed, hovered := DefaultTheme.Pressed, DefaultTheme.Hover
		if n.kind == kindButton && n.primary {
			pressed, hovered = DefaultTheme.AccentPressed, DefaultTheme.AccentHover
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
		if n.kind == kindTextInput && n.focused {
			border = DefaultTheme.Focus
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

	switch n.kind {
	case kindText:
		e.emitText(s, n, n.text, n.contentRect(), n.st.TextAlign, n.st.Foreground)
	case kindButton:
		e.emitText(s, n, n.text, n.contentRect(), TextCenter, n.st.Foreground)
	case kindTextInput:
		e.paintTextInput(n, s)
	case kindCheckbox:
		e.paintCheckbox(n, s)
	case kindSlider:
		e.paintSlider(n, s)
	}
	for _, c := range n.children {
		e.paintNode(c, s)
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
	e.emitText(s, n, n.text, cr, TextStart, n.st.Foreground)
	if n.focused {
		prefix := runePrefix(n.text, n.caret)
		m := e.measureText(prefix, n.st.FontSize, n.st.FontWeight)
		x := cr.X + m.Width
		s.Ops = append(s.Ops, Op{
			Kind:  OpLine,
			X:     x,
			Y:     cr.Y + 2,
			X2:    x,
			Y2:    cr.Y + cr.H - 2,
			Width: 1,
			Color: n.st.Foreground,
		})
	}
}

func (e *Engine) paintCheckbox(n *Node, s *Scene) {
	cr := n.contentRect()
	const box = 18.0
	bx := cr.X
	by := cr.Y + (cr.H-box)/2
	boxRect := Rect{X: bx, Y: by, W: box, H: box}
	if n.checkedFlag {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: boxRect, Radius: 4, Color: DefaultTheme.Accent})
		// checkmark
		s.Ops = append(s.Ops,
			Op{Kind: OpLine, X: bx + 4, Y: by + 9.5, X2: bx + 8, Y2: by + 13.5, Width: 2, Color: DefaultTheme.CheckMark},
			Op{Kind: OpLine, X: bx + 8, Y: by + 13.5, X2: bx + 14.5, Y2: by + 5.5, Width: 2, Color: DefaultTheme.CheckMark},
		)
	} else {
		s.Ops = append(s.Ops,
			Op{Kind: OpRect, Rect: boxRect, Radius: 4, Color: DefaultTheme.Field},
			Op{Kind: OpStrokeRect, Rect: boxRect.Inset(0.5), Radius: 3.5, Width: 1, Color: DefaultTheme.Border},
		)
	}
	if n.text != "" {
		label := Rect{X: bx + box + 8, Y: cr.Y, W: cr.W - box - 8, H: cr.H}
		e.emitText(s, n, n.text, label, TextStart, n.st.Foreground)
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
	s.Ops = append(s.Ops, Op{
		Kind:   OpRect,
		Rect:   Rect{X: trackX, Y: cy - 2, W: trackW, H: 4},
		Radius: 2,
		Color:  DefaultTheme.Track,
	})
	if tx > trackX {
		s.Ops = append(s.Ops, Op{
			Kind:   OpRect,
			Rect:   Rect{X: trackX, Y: cy - 2, W: tx - trackX, H: 4},
			Radius: 2,
			Color:  DefaultTheme.Accent,
		})
	}
	s.Ops = append(s.Ops, Op{
		Kind:   OpRect,
		Rect:   Rect{X: tx - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb},
		Radius: thumb / 2,
		Color:  DefaultTheme.Accent,
	})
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
