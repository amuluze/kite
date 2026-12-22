package ui

import "math"

// Size is a width/height pair in points.
type Size struct {
	W, H float64
}

func (e *Engine) layout() {
	e.ensureBuilt()
	e.layoutDirty = false
	e.layoutGen++ // measurements memoized by the previous pass are stale
	// The synthetic root always fills the window and stacks top-level
	// widgets vertically, stretching their cross axis.
	e.root.abs = Rect{X: 0, Y: 0, W: e.width, H: e.height}
	cr := e.root.contentRect()
	e.placeChildren(e.root, cr)
}

// measure returns a node's natural outer size, honoring fixed dimensions.
func (e *Engine) measure(n *Node, maxW, maxH float64) Size {
	if n == nil {
		return Size{}
	}
	// A node is measured once per ancestor level and again when it is placed;
	// one memo per layout pass leaves one measure per node.
	if n.measuredGen == e.layoutGen && n.measuredMaxW == maxW && n.measuredMaxH == maxH {
		return n.measured
	}
	var w, h float64
	switch n.kind {
	case kindBox, kindRoot, kindDynamic:
		w, h = e.measureContainer(n, maxW, maxH) // includes n's own padding
	default:
		switch n.kind {
		case kindText:
			m := e.measureText(n.text, n.st.FontSize, n.st.FontWeight)
			w = m.Width
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindButton:
			m := e.measureText(n.text, n.st.FontSize, n.st.FontWeight)
			w = m.Width
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindTextInput:
			m := e.measureText(n.text, n.st.FontSize, n.st.FontWeight)
			w = math.Max(200-math.Max(0, n.padX()), m.Width) // natural field ~200pt outer
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindCheckbox:
			m := e.measureText(n.text, n.st.FontSize, n.st.FontWeight)
			line := math.Ceil(m.Ascent + m.Descent)
			if line <= 0 {
				line = n.st.FontSize
			}
			const box = 18.0
			if n.text != "" {
				w = box + 8 + m.Width
			} else {
				w = box
			}
			h = math.Max(box, line)
		case kindSlider:
			w = 180
			h = 22
		case kindDivider:
			w, h = 0, 1
		case kindSpacer:
			w, h = 0, 0
		}
		w += n.padX()
		h += n.padY()
	}
	s := applyDims(n, w, h)
	n.measured, n.measuredMaxW, n.measuredMaxH, n.measuredGen = s, maxW, maxH, e.layoutGen
	return s
}

// applyDims applies fixed dimensions to a natural size. Fill is left to
// placement: resolving it here would report the whole available space as a
// child's natural size and inflate every auto-sized ancestor.
func applyDims(n *Node, w, h float64) Size {
	if n.st.Width.Mode == DimFixed {
		w = n.st.Width.Value
	}
	if n.st.Height.Mode == DimFixed {
		h = n.st.Height.Value
	}
	return Size{W: max(0, w), H: max(0, h)}
}

func (e *Engine) measureContainer(n *Node, maxW, maxH float64) (w, h float64) {
	cw := math.Max(0, maxW-n.padX())
	ch := math.Max(0, maxH-n.padY())
	switch n.dir {
	case Vertical:
		for i, c := range n.children {
			cs := e.measure(c, cw, ch)
			if cs.W > w {
				w = cs.W
			}
			h += cs.H
			if i > 0 {
				h += n.st.Gap
			}
		}
	case Horizontal:
		for i, c := range n.children {
			cs := e.measure(c, cw, ch)
			w += cs.W
			if cs.H > h {
				h = cs.H
			}
			if i > 0 {
				w += n.st.Gap
			}
		}
	case Overlay:
		for _, c := range n.children {
			cs := e.measure(c, cw, ch)
			if cs.W > w {
				w = cs.W
			}
			if cs.H > h {
				h = cs.H
			}
		}
	}
	w += n.padX()
	h += n.padY()
	return w, h
}

// place assigns a node and its subtree their absolute frames.
func (e *Engine) place(n *Node, r Rect) {
	n.abs = r
	switch n.kind {
	case kindBox, kindRoot, kindDynamic:
		e.placeChildren(n, n.contentRect())
	}
}

func (e *Engine) placeChildren(parent *Node, cr Rect) {
	children := parent.children
	if len(children) == 0 {
		return
	}
	switch parent.dir {
	case Overlay:
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			cw := resolveDim(c.st.Width, nat.W, cr.W)
			ch := resolveDim(c.st.Height, nat.H, cr.H)
			ox, oy := crossOffset(parent.st.Align, cr.W-cw), mainOffset(parent.st.Justify, cr.H-ch)
			e.place(c, Rect{X: cr.X + ox, Y: cr.Y + oy, W: cw, H: ch})
		}
	case Vertical:
		flexCount := 0
		fixedMain := 0.0
		natSizes := make([]Size, len(children))
		flex := make([]bool, len(children))
		for i, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			natSizes[i] = nat
			if c.kind == kindSpacer && c.st.Height.Mode == DimAuto {
				flex[i] = true
				flexCount++
				continue
			}
			switch c.st.Height.Mode {
			case DimFixed:
				fixedMain += max(0, c.st.Height.Value)
			case DimFill:
				flex[i] = true
				flexCount++
			default:
				fixedMain += nat.H
			}
		}
		gapTotal := parent.st.Gap * float64(max(0, len(children)-1))
		extra := math.Max(0, cr.H-fixedMain-gapTotal)
		flexSize := 0.0
		if flexCount > 0 {
			flexSize = extra / float64(flexCount)
		}
		mainSizes := make([]float64, len(children))
		totalMain := 0.0
		for i, c := range children {
			if flex[i] {
				mainSizes[i] = flexSize
			} else {
				switch c.st.Height.Mode {
				case DimFixed:
					mainSizes[i] = max(0, c.st.Height.Value)
				default:
					mainSizes[i] = natSizes[i].H
				}
			}
			totalMain += mainSizes[i]
		}
		gap := parent.st.Gap
		startOffset := mainOffset(parent.st.Justify, cr.H-totalMain-gapTotal)
		if parent.st.Justify == JustifySpaceBetween && len(children) > 1 {
			gap = math.Max(gap, (cr.H-totalMain)/float64(len(children)-1))
			startOffset = 0
		}
		cursor := cr.Y + startOffset
		for i, c := range children {
			crossW := resolveCrossW(c, natSizes[i].W, cr.W, parent.st.Align)
			crossX := cr.X
			if c.kind != kindSpacer {
				crossX += crossOffset(parent.st.Align, cr.W-crossW)
			}
			e.place(c, Rect{X: crossX, Y: cursor, W: crossW, H: mainSizes[i]})
			cursor += mainSizes[i] + gap
		}
	case Horizontal:
		flexCount := 0
		fixedMain := 0.0
		natSizes := make([]Size, len(children))
		flex := make([]bool, len(children))
		for i, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			natSizes[i] = nat
			if c.kind == kindSpacer && c.st.Width.Mode == DimAuto {
				flex[i] = true
				flexCount++
				continue
			}
			switch c.st.Width.Mode {
			case DimFixed:
				fixedMain += max(0, c.st.Width.Value)
			case DimFill:
				flex[i] = true
				flexCount++
			default:
				fixedMain += nat.W
			}
		}
		gapTotal := parent.st.Gap * float64(max(0, len(children)-1))
		extra := math.Max(0, cr.W-fixedMain-gapTotal)
		flexSize := 0.0
		if flexCount > 0 {
			flexSize = extra / float64(flexCount)
		}
		mainSizes := make([]float64, len(children))
		totalMain := 0.0
		for i, c := range children {
			if flex[i] {
				mainSizes[i] = flexSize
			} else {
				switch c.st.Width.Mode {
				case DimFixed:
					mainSizes[i] = max(0, c.st.Width.Value)
				default:
					mainSizes[i] = natSizes[i].W
				}
			}
			totalMain += mainSizes[i]
		}
		gap := parent.st.Gap
		startOffset := mainOffset(parent.st.Justify, cr.W-totalMain-gapTotal)
		if parent.st.Justify == JustifySpaceBetween && len(children) > 1 {
			gap = math.Max(gap, (cr.W-totalMain)/float64(len(children)-1))
			startOffset = 0
		}
		cursor := cr.X + startOffset
		for i, c := range children {
			crossH := resolveCrossH(c, natSizes[i].H, cr.H, parent.st.Align)
			crossY := cr.Y + crossOffset(parent.st.Align, cr.H-crossH)
			e.place(c, Rect{X: cursor, Y: crossY, W: mainSizes[i], H: crossH})
			cursor += mainSizes[i] + gap
		}
	}
}

func resolveDim(d Dim, natural, available float64) float64 {
	switch d.Mode {
	case DimFixed:
		return max(0, d.Value)
	case DimFill:
		return available
	}
	return natural
}

func resolveCrossW(c *Node, natural, available float64, align AlignMode) float64 {
	switch c.st.Width.Mode {
	case DimFixed:
		return max(0, c.st.Width.Value)
	case DimFill:
		return available
	}
	if align == AlignStretch && c.kind != kindSpacer {
		return available
	}
	return natural
}

func resolveCrossH(c *Node, natural, available float64, align AlignMode) float64 {
	switch c.st.Height.Mode {
	case DimFixed:
		return max(0, c.st.Height.Value)
	case DimFill:
		return available
	}
	if align == AlignStretch && c.kind != kindSpacer {
		return available
	}
	return natural
}

func alignOffset(align AlignMode, slack float64) float64 {
	if slack <= 0 {
		return 0
	}
	switch align {
	case AlignCenter:
		return slack / 2
	case AlignEnd:
		return slack
	}
	return 0
}

func mainOffset(j JustifyMode, slack float64) float64 {
	if slack <= 0 {
		return 0
	}
	switch j {
	case JustifyCenter:
		return slack / 2
	case JustifyEnd:
		return slack
	}
	return 0
}

func crossOffset(align AlignMode, slack float64) float64 {
	if slack <= 0 {
		return 0
	}
	switch align {
	case AlignCenter:
		return slack / 2
	case AlignEnd:
		return slack
	}
	return 0
}
