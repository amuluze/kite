package ui

import "math"

// Size is a width/height pair in points.
type Size struct {
	W, H float64
}

func (e *Engine) layout() {
	e.ensureBuilt()
	e.layoutDirty = false
	e.paintDirty = true
	e.layoutGen++
	e.layoutVisits = 0
	if !e.laidOut {
		e.laidOut = true
		traverse(e.root, func(n *Node) {
			n.layoutDirty = true
			n.measureDirty = true
		})
	}
	e.root.measureDirty = false
	// The synthetic root always fills the window and stacks top-level
	// widgets vertically, stretching their cross axis.
	e.placeTree(e.root, Rect{X: 0, Y: 0, W: e.width, H: e.height})
}

// placeTree updates the dirty part of the tree. Clean subtrees are skipped when
// their assigned rectangle is unchanged; pure translations shift the stored
// absolute frames without re-running layout inside the subtree.
func (e *Engine) placeTree(n *Node, r Rect) {
	if n == nil {
		return
	}
	if !n.layoutDirty && n.abs == r {
		return
	}
	if !n.layoutDirty && n.abs.W == r.W && n.abs.H == r.H {
		e.translateSubtree(n, r.X-n.abs.X, r.Y-n.abs.Y)
		return
	}
	e.layoutVisits++
	n.abs = r
	n.layoutDirty = false
	if n.kind == kindTextArea {
		e.syncTextAreaScroll(n, n.textRevealCaret)
		n.textRevealCaret = false
	} else if n.kind == kindTextInput {
		e.syncTextInputScroll(n)
	} else if n.kind == kindTabs {
		e.syncTabsScroll(n)
	}
	switch n.kind {
	case kindBox, kindRoot, kindScroll:
		e.placeChildren(n, n.contentRect())
	}
}

// layoutChildren returns the direct layout participants of n. Dynamic Show/Each
// containers are layout-transparent groups (like CSS display: contents): their
// leaf children participate directly in the nearest non-dynamic ancestor's axis
// and Gap. Nodes without dynamic children return their original slice unchanged.
func layoutChildren(n *Node) []*Node {
	direct := n.children
	for _, c := range direct {
		if c.kind == kindDynamic {
			out := n.layoutKids[:0]
			for _, child := range direct {
				out = appendFlattened(out, child)
			}
			n.layoutKids = out
			return out
		}
	}
	return direct
}

func appendFlattened(out []*Node, c *Node) []*Node {
	if c.kind == kindDynamic {
		for _, child := range c.children {
			out = appendFlattened(out, child)
		}
		return out
	}
	return append(out, c)
}

// syncDynamicGroupBounds updates each direct dynamic group's abs to the union
// of its laid-out descendants (post-order so nested fragments have bounds too).
func syncDynamicGroupBounds(parent *Node) {
	for _, c := range parent.children {
		if c.kind == kindDynamic {
			syncDynamicNodeBounds(c)
		}
	}
}

func syncDynamicNodeBounds(n *Node) {
	for _, c := range n.children {
		if c.kind == kindDynamic {
			syncDynamicNodeBounds(c)
		}
	}
	var r Rect
	found := false
	for _, c := range n.children {
		cr := c.abs
		if !found {
			r, found = cr, true
			continue
		}
		x0 := min(r.X, cr.X)
		y0 := min(r.Y, cr.Y)
		r.W = max(r.X+r.W, cr.X+cr.W) - x0
		r.H = max(r.Y+r.H, cr.Y+cr.H) - y0
		r.X, r.Y = x0, y0
	}
	if !found {
		r = Rect{}
	}
	n.abs = r
}

func (e *Engine) translateSubtree(n *Node, dx, dy float64) {
	if n == nil || (dx == 0 && dy == 0) {
		return
	}
	n.abs.X += dx
	n.abs.Y += dy
	for _, c := range n.children {
		e.translateSubtree(c, dx, dy)
	}
}

// measure returns a node's natural outer size, honoring fixed dimensions.
func (e *Engine) measure(n *Node, maxW, maxH float64) Size {
	if n == nil {
		return Size{}
	}
	// A node is measured once per ancestor level and again when it is placed;
	// one memo per layout pass leaves one measure per node.
	if !n.measureDirty && n.measuredEpoch == e.measureEpoch &&
		n.measuredMaxW == maxW && n.measuredMaxH == maxH {
		return n.measured
	}
	var w, h float64
	switch n.kind {
	case kindBox, kindRoot, kindDynamic, kindScroll:
		childMaxW, childMaxH := maxW, maxH
		if n.st.Width.Mode == DimFixed {
			childMaxW = n.st.Width.Value
		}
		if n.st.Height.Mode == DimFixed {
			childMaxH = n.st.Height.Value
		}
		w, h = e.measureContainer(n, childMaxW, childMaxH) // includes n's own padding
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
		case kindRichText:
			maxWrap := maxW
			if n.st.Width.Mode == DimFixed {
				maxWrap = n.st.Width.Value - n.padX()
			}
			lines := e.richLines(n, maxWrap)
			var lineSum float64
			for _, line := range lines {
				lineSum += line.ascent + line.descent
				if line.width > w {
					w = line.width
				}
			}
			h = lineSum
		case kindWrap:
			maxWrap := maxW
			if n.st.Width.Mode == DimFixed {
				maxWrap = n.st.Width.Value
			}
			lines := e.wrapLines(n.text, n.st.FontSize, n.st.FontWeight, maxWrap-n.padX(), n.maxLines, n.ellipsis, n.ellipsisMarker())
			m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
			lineH := math.Ceil(m.Ascent + m.Descent)
			if lineH <= 0 {
				lineH = n.st.FontSize
			}
			for _, line := range lines {
				if lw := e.measureText(line, n.st.FontSize, n.st.FontWeight).Width; lw > w {
					w = lw
				}
			}
			h = float64(len(lines)) * lineH
		case kindTextInput:
			// Stable 200 pt outer natural width: long values scroll inside the
			// field instead of resizing siblings on every keystroke.
			w = math.Max(0, 200-n.padX())
			m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindTextArea:
			// Long lines are clipped; width is a stable 220 pt outer natural
			// size while only explicit newlines change the natural height.
			w = math.Max(0, 220-n.padX())
			lines := splitTextLines(n.text)
			m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
			lineH := math.Ceil(m.Ascent + m.Descent)
			if lineH <= 0 {
				lineH = n.st.FontSize
			}
			h = math.Max(60, float64(len(lines))*lineH)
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
		case kindColorPicker:
			cw := maxW - n.padX()
			if maxW <= 0 || math.IsInf(maxW, 0) || cw < 120 {
				cw = 176
			}
			w = cw
			h = n.pickerNaturalContentHeight(cw)
		case kindSwitch:
			const trackW, trackH = 38.0, 22.0
			w = trackW
			if n.text != "" {
				w += 8 + e.measureText(n.text, n.st.FontSize, n.st.FontWeight).Width
			}
			m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
			h = math.Max(trackH, math.Ceil(m.Ascent+m.Descent))
		case kindProgress:
			w = 180
			h = 8
		case kindTabs:
			w = 0
			for _, label := range n.options {
				w += e.tabItemWidthFor(n, label)
			}
			h = tabStripHeight
		case kindSelect:
			maxText := 0.0
			for _, label := range n.options {
				if tw := e.measureText(label, n.st.FontSize, n.st.FontWeight).Width; tw > maxText {
					maxText = tw
				}
			}
			// Content width leaves ~30 pt on the right for the chevron.
			w = math.Max(math.Max(0, 120-n.padX()), maxText+30)
			m := e.measureText("x", n.st.FontSize, n.st.FontWeight)
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindDivider:
			w, h = 0, 1
		case kindSpacer:
			w, h = 0, 0
		}
		w += n.padX()
		h += n.padY()
	}
	s := applyDims(n, w, h)
	n.measured, n.measuredMaxW, n.measuredMaxH = s, maxW, maxH
	n.measuredEpoch = e.measureEpoch
	n.measureDirty = false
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
	children := layoutChildren(n)
	switch n.dir {
	case Vertical:
		for i, c := range children {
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
		for i, c := range children {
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
		for _, c := range children {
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

func (e *Engine) placeChildren(parent *Node, cr Rect) {
	children := layoutChildren(parent)
	defer syncDynamicGroupBounds(parent)
	if len(children) == 0 {
		if parent.kind == kindScroll {
			parent.scrollMax = 0
			parent.scrollXMax = 0
			parent.scrollY = 0
			parent.scrollX = 0
		}
		return
	}
	if parent.kind == kindScroll {
		e.placeScrollChildren(parent, cr)
		return
	}
	switch parent.dir {
	case Overlay:
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			cw := resolveCrossW(c, nat.W, cr.W, parent.st.Align)
			ch := resolveDim(c.st.Height, nat.H, cr.H)
			ox, oy := crossOffset(parent.st.Align, cr.W-cw), mainOffset(parent.st.Justify, cr.H-ch)
			e.placeTree(c, Rect{X: cr.X + ox, Y: cr.Y + oy, W: cw, H: ch})
		}
	case Vertical:
		definite := parent.kind == kindRoot || parent.st.Height.Mode != DimAuto
		flexCount := 0
		fixedMain := 0.0
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			if flexMainHeight(c, definite) {
				flexCount++
				continue
			}
			if c.st.Height.Mode == DimFixed {
				fixedMain += max(0, c.st.Height.Value)
			} else {
				fixedMain += nat.H
			}
		}
		gapTotal := parent.st.Gap * float64(max(0, len(children)-1))
		extra := math.Max(0, cr.H-fixedMain-gapTotal)
		flexSize := 0.0
		if flexCount > 0 {
			flexSize = extra / float64(flexCount)
		}
		totalMain := 0.0
		for _, c := range children {
			main := 0.0
			if flexMainHeight(c, definite) {
				main = flexSize
			} else if c.st.Height.Mode == DimFixed {
				main = max(0, c.st.Height.Value)
			} else {
				main = e.measure(c, cr.W, cr.H).H
			}
			totalMain += main
		}
		gap := parent.st.Gap
		startOffset := mainOffset(parent.st.Justify, cr.H-totalMain-gapTotal)
		if parent.st.Justify == JustifySpaceBetween && len(children) > 1 {
			gap = math.Max(gap, (cr.H-totalMain)/float64(len(children)-1))
			startOffset = 0
		}
		cursor := cr.Y + startOffset
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			main := 0.0
			if flexMainHeight(c, definite) {
				main = flexSize
			} else if c.st.Height.Mode == DimFixed {
				main = max(0, c.st.Height.Value)
			} else {
				main = nat.H
			}
			crossW := resolveCrossW(c, nat.W, cr.W, parent.st.Align)
			crossX := cr.X
			if c.kind != kindSpacer {
				crossX += crossOffset(parent.st.Align, cr.W-crossW)
			}
			e.placeTree(c, Rect{X: crossX, Y: cursor, W: crossW, H: main})
			cursor += main + gap
		}
	case Horizontal:
		definite := parent.kind == kindRoot || parent.st.Width.Mode != DimAuto
		flexCount := 0
		fixedMain := 0.0
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			if flexMainWidth(c, definite) {
				flexCount++
				continue
			}
			if c.st.Width.Mode == DimFixed {
				fixedMain += max(0, c.st.Width.Value)
			} else {
				fixedMain += nat.W
			}
		}
		gapTotal := parent.st.Gap * float64(max(0, len(children)-1))
		extra := math.Max(0, cr.W-fixedMain-gapTotal)
		flexSize := 0.0
		if flexCount > 0 {
			flexSize = extra / float64(flexCount)
		}
		totalMain := 0.0
		for _, c := range children {
			main := 0.0
			if flexMainWidth(c, definite) {
				main = flexSize
			} else if c.st.Width.Mode == DimFixed {
				main = max(0, c.st.Width.Value)
			} else {
				main = e.measure(c, cr.W, cr.H).W
			}
			totalMain += main
		}
		gap := parent.st.Gap
		startOffset := mainOffset(parent.st.Justify, cr.W-totalMain-gapTotal)
		if parent.st.Justify == JustifySpaceBetween && len(children) > 1 {
			gap = math.Max(gap, (cr.W-totalMain)/float64(len(children)-1))
			startOffset = 0
		}
		cursor := cr.X + startOffset
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			main := 0.0
			if flexMainWidth(c, definite) {
				main = flexSize
			} else if c.st.Width.Mode == DimFixed {
				main = max(0, c.st.Width.Value)
			} else {
				main = nat.W
			}
			crossH := resolveCrossH(c, nat.H, cr.H, parent.st.Align)
			crossY := cr.Y + crossOffset(parent.st.Align, cr.H-crossH)
			e.placeTree(c, Rect{X: cursor, Y: crossY, W: main, H: crossH})
			cursor += main + gap
		}
	}
}

// placeScrollChildren lays children out as an auto-height vertical column, then
// shifts them by the clamped scroll offset. Fill main sizes degrade to their
// natural height because the content itself has no definite height.
func (e *Engine) placeScrollChildren(parent *Node, cr Rect) {
	if parent.dir == Horizontal {
		e.placeHorizontalScrollChildren(parent, cr)
		return
	}
	children := layoutChildren(parent)
	contentH := 0.0
	for i, c := range children {
		h := e.measure(c, cr.W, cr.H).H
		if c.st.Height.Mode == DimFixed {
			h = max(0, c.st.Height.Value)
		}
		contentH += h
		if i > 0 {
			contentH += parent.st.Gap
		}
	}
	parent.scrollMax = math.Max(0, contentH-cr.H)
	if parent.scrollFollow {
		parent.scrollY = parent.scrollMax
	} else {
		parent.scrollY = clamp(parent.scrollY, 0, parent.scrollMax)
	}
	cursor := cr.Y - parent.scrollY
	for _, c := range children {
		nat := e.measure(c, cr.W, cr.H)
		h := nat.H
		if c.st.Height.Mode == DimFixed {
			h = max(0, c.st.Height.Value)
		}
		crossW := resolveCrossW(c, nat.W, cr.W, parent.st.Align)
		crossX := cr.X
		if c.kind != kindSpacer {
			crossX += crossOffset(parent.st.Align, cr.W-crossW)
		}
		e.placeTree(c, Rect{X: crossX, Y: cursor, W: crossW, H: h})
		cursor += h + parent.st.Gap
	}
}

// placeHorizontalScrollChildren lays children left to right with no definite
// main width, so Width Fill degrades to natural width and long content scrolls.
func (e *Engine) placeHorizontalScrollChildren(parent *Node, cr Rect) {
	children := layoutChildren(parent)
	const unconstrainedW = math.MaxFloat64 / 4
	contentW := 0.0
	for i, c := range children {
		w := e.measure(c, unconstrainedW, cr.H).W
		if c.st.Width.Mode == DimFixed {
			w = max(0, c.st.Width.Value)
		}
		contentW += w
		if i > 0 {
			contentW += parent.st.Gap
		}
	}
	parent.scrollXMax = math.Max(0, contentW-cr.W)
	parent.scrollX = clamp(parent.scrollX, 0, parent.scrollXMax)
	cursor := cr.X - parent.scrollX
	for _, c := range children {
		nat := e.measure(c, unconstrainedW, cr.H)
		w := nat.W
		if c.st.Width.Mode == DimFixed {
			w = max(0, c.st.Width.Value)
		}
		crossH := resolveCrossH(c, nat.H, cr.H, parent.st.Align)
		crossY := cr.Y
		if c.kind != kindSpacer {
			crossY += crossOffset(parent.st.Align, cr.H-crossH)
		}
		e.placeTree(c, Rect{X: cursor, Y: crossY, W: w, H: crossH})
		cursor += w + parent.st.Gap
	}
}
func flexMainHeight(c *Node, definite bool) bool {
	return definite && (c.st.Height.Mode == DimFill || (c.kind == kindSpacer && c.st.Height.Mode == DimAuto))
}

func flexMainWidth(c *Node, definite bool) bool {
	return definite && (c.st.Width.Mode == DimFill || (c.kind == kindSpacer && c.st.Width.Mode == DimAuto))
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
