package ui

import (
	"math"
	"strings"
	"unicode"
)

// Size is a width/height pair in points.
type Size struct {
	W, H float64
}

const unconstrainedMain = math.MaxFloat64 / 4

func (e *Engine) layout() {
	e.ensureBuilt()
	e.prepareOverlays()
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
	e.placeOverlayLayer()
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
	if n.inter != nil && n.inter.placeFn != nil {
		n.inter.placeFn(e, n, n.contentRect())
		syncDynamicGroupBounds(n)
		return
	}
	if n.kind == kindTextArea {
		e.syncTextAreaScroll(n, n.textRevealCaret)
		n.textRevealCaret = false
	} else if n.kind == kindTextInput {
		e.syncTextInputScroll(n)
	} else if n.kind == kindTabs {
		e.syncTabsScroll(n)
	}
	switch n.kind {
	case kindBox, kindRoot, kindScroll, kindButton:
		e.placeChildren(n, n.contentRect())
	case kindCheckbox, kindSwitch, kindSlider:
		if len(n.children) > 0 {
			e.placeChildren(n, n.contentRect())
		}
	}
}

// layoutChildren returns the direct layout participants of n. Dynamic Show/Each
// containers are layout-transparent groups (like CSS display: contents): their
// leaf children participate directly in the nearest non-dynamic ancestor's axis
// and Gap. Nodes without dynamic children return their original slice unchanged.
func layoutChildren(n *Node) []*Node {
	direct := n.children
	needsFilter := false
	for _, c := range direct {
		if c.kind == kindDynamic || isOverlayLayerRoot(c) {
			needsFilter = true
			break
		}
	}
	if !needsFilter {
		return direct
	}
	return filterLayoutChildren(n, direct)
}

func isOverlayLayerRoot(n *Node) bool {
	return n != nil && n.inter != nil && n.inter.overlayLayerRoot
}

func filterLayoutChildren(n *Node, direct []*Node) []*Node {
	out := n.layoutKids[:0]
	for _, child := range direct {
		out = appendFlattened(out, child)
	}
	n.layoutKids = out
	return out
}

func appendFlattened(out []*Node, c *Node) []*Node {
	if isOverlayLayerRoot(c) {
		return out
	}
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

// multiLineHeight returns the shared Wrap/TextArea line box height: font ascent
// + descent rounded up, raised to Theme.Metrics.LineHeight when set.
func (e *Engine) multiLineHeight(n *Node) (float64, TextMetrics) {
	m := e.measureNodeText(n, "x")
	lh := math.Ceil(m.Ascent + m.Descent)
	if lh <= 0 {
		lh = n.st.FontSize
	}
	if minLH := n.resolvedTheme().Metrics.LineHeight; minLH > lh {
		lh = minLH
	}
	if n.inter != nil && n.inter.lineHeight > lh {
		lh = n.inter.lineHeight
	}
	return lh, m
}

// measure returns a node's natural outer size, honoring fixed dimensions and
// Min/Max constraints. Fill and Percent dimensions stay natural here so they do
// not inflate auto-sized ancestors.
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
	if n.inter != nil && n.inter.measureFn != nil {
		if mw, mh, ok := n.inter.measureFn(e, n, maxW, maxH); ok {
			w, h = mw+n.padX(), mh+n.padY()
			s := applyDims(n, w, h, maxW, maxH)
			n.measured, n.measuredMaxW, n.measuredMaxH = s, maxW, maxH
			n.measuredEpoch = e.measureEpoch
			n.measureDirty = false
			return s
		}
	}
	switch n.kind {
	case kindBox, kindRoot, kindDynamic:
		childMaxW, childMaxH := maxW, maxH
		if n.st.Width.Mode == DimFixed {
			childMaxW = n.st.Width.Value
		}
		if n.st.Height.Mode == DimFixed {
			childMaxH = n.st.Height.Value
		}
		w, h = e.measureContainer(n, childMaxW, childMaxH) // includes n's own padding
	case kindScroll:
		if ml := n.measuredListData(); ml != nil {
			// MeasuredList natural inner size follows the estimated content height
			// (capped at 240 pt when no explicit Height is set) without measuring
			// any unmounted row.
			contentH := ml.estimatedHeight()
			h = math.Min(contentH, 240)
			w = math.Max(0, 240-n.padX())
			if maxW > 0 && !math.IsInf(maxW, 0) {
				w = math.Max(0, math.Min(w, maxW-n.padX()))
			}
		} else if ls := n.listData(); ls != nil {
			// Virtual List natural inner size is bounded by content height (capped
			// at 240 pt when no explicit Height is set) without measuring 20k rows.
			contentH := float64(ls.totalItemCount()) * ls.rowHeightValue()
			h = math.Min(contentH, 240)
			w = math.Max(0, 240-n.padX())
			if maxW > 0 && !math.IsInf(maxW, 0) {
				w = math.Max(0, math.Min(w, maxW-n.padX()))
			}
		} else {
			childMaxW, childMaxH := maxW, maxH
			if n.st.Width.Mode == DimFixed {
				childMaxW = n.st.Width.Value
			}
			if n.st.Height.Mode == DimFixed {
				childMaxH = n.st.Height.Value
			}
			w, h = e.measureContainer(n, childMaxW, childMaxH)
		}
	default:
		switch n.kind {
		case kindText:
			m := e.measureNodeText(n, n.text)
			w = m.Width
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindButton:
			m := e.measureNodeText(n, n.text)
			lh := math.Ceil(m.Ascent + m.Descent)
			if lh <= 0 {
				lh = n.st.FontSize
			}
			if len(n.children) > 0 {
				cw, ch := e.measureContainer(n, maxW, maxH)
				w = math.Max(0, cw-n.padX())
				h = math.Max(0, ch-n.padY())
				if n.text != "" {
					if mw := m.Width; mw > w {
						w = mw
					}
					if lh > h {
						h = lh
					}
				}
			} else {
				w = m.Width
				h = lh
			}
			minInner := n.resolvedTheme().Metrics.ControlHeight - n.padY()
			if !n.isBare() && minInner > h {
				h = minInner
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
			lines := e.wrapNodeLines(n, maxWrap-n.padX())
			lineH, _ := e.multiLineHeight(n)
			for _, line := range lines {
				if lw := e.measureNodeText(n, line).Width; lw > w {
					w = lw
				}
			}
			h = float64(len(lines)) * lineH
		case kindTextInput:
			// Stable 200 pt outer natural width: long values scroll inside the
			// field instead of resizing siblings on every keystroke.
			w = math.Max(0, 200-n.padX())
			m := e.measureNodeText(n, "x")
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindTextArea:
			// Width has a stable 220 pt natural outer size. With soft wrap on by
			// default natural height follows wrapped visual line count; NoWrap
			// keeps explicit-newline height and clips/scrolls horizontally.
			w = math.Max(0, 220-n.padX())
			if n.st.Width.Mode == DimFixed {
				w = math.Max(0, n.st.Width.Value-n.padX())
			}
			lineH, _ := e.multiLineHeight(n)
			var vcount int
			if n.inter != nil && n.inter.taNoWrap {
				vcount = len(splitTextLines(n.text))
			} else {
				vLines, _ := e.textAreaVisualLinesWidth(n, n.text, w)
				vcount = len(vLines)
			}
			h = math.Max(60, float64(vcount)*lineH)
		case kindCheckbox:
			if len(n.children) > 0 {
				cw, ch := e.measureContainer(n, maxW, maxH)
				w, h = math.Max(0, cw-n.padX()), math.Max(0, ch-n.padY())
				break
			}
			m := e.measureNodeText(n, n.text)
			line := math.Ceil(m.Ascent + m.Descent)
			if line <= 0 {
				line = n.st.FontSize
			}
			const box = 18.0
			gap := n.resolvedTheme().Metrics.SpaceSM
			if n.text != "" {
				w = box + gap + m.Width
			} else {
				w = box
			}
			h = math.Max(box, line)
		case kindSlider:
			if len(n.children) > 0 {
				cw, ch := e.measureContainer(n, maxW, maxH)
				w, h = math.Max(0, cw-n.padX()), math.Max(0, ch-n.padY())
				break
			}
			if n.dir == Vertical {
				w, h = 22, 180
			} else {
				w, h = 180, 22
			}
		case kindColorPicker:
			cw := maxW - n.padX()
			if maxW <= 0 || math.IsInf(maxW, 0) || cw < 120 {
				cw = 176
			}
			w = cw
			h = n.pickerNaturalContentHeight(cw)
		case kindSwitch:
			if len(n.children) > 0 {
				cw, ch := e.measureContainer(n, maxW, maxH)
				w, h = math.Max(0, cw-n.padX()), math.Max(0, ch-n.padY())
				break
			}
			const trackW, trackH = 38.0, 22.0
			gap := n.resolvedTheme().Metrics.SpaceSM
			w = trackW
			if n.text != "" {
				w += gap + e.measureNodeText(n, n.text).Width
			}
			m := e.measureNodeText(n, "x")
			h = math.Max(trackH, math.Ceil(m.Ascent+m.Descent))
		case kindProgress:
			w = 180
			h = 8
		case kindTabs:
			w = 0
			for _, label := range n.options {
				w += e.tabItemWidthFor(n, label)
			}
			h = n.resolvedTheme().Metrics.RowHeight
		case kindSelect:
			maxText := 0.0
			for _, label := range n.options {
				if tw := e.measureNodeText(n, label).Width; tw > maxText {
					maxText = tw
				}
			}
			// Content width leaves ~30 pt on the right for the chevron.
			w = math.Max(math.Max(0, 120-n.padX()), maxText+30)
			m := e.measureNodeText(n, "x")
			h = math.Ceil(m.Ascent + m.Descent)
			if h <= 0 {
				h = n.st.FontSize
			}
		case kindRadio:
			m := e.measureNodeText(n, n.text)
			line := math.Ceil(m.Ascent + m.Descent)
			if line <= 0 {
				line = n.st.FontSize
			}
			const box = 18.0
			gap := n.resolvedTheme().Metrics.SpaceSM
			if n.text != "" {
				w = box + gap + m.Width
			} else {
				w = box
			}
			h = math.Max(box, line)
		case kindDivider:
			w, h = 0, 1
		case kindSpacer:
			w, h = 0, 0
		}
		w += n.padX()
		h += n.padY()
	}
	s := applyDims(n, w, h, maxW, maxH)
	n.measured, n.measuredMaxW, n.measuredMaxH = s, maxW, maxH
	n.measuredEpoch = e.measureEpoch
	n.measureDirty = false
	return s
}

func constraintValue(d Dim, percentBase float64) (float64, bool) {
	switch d.Mode {
	case DimFixed:
		return max(0, d.Value), true
	case DimPercent:
		if percentBase <= 0 || percentBase >= unconstrainedMain || math.IsInf(percentBase, 0) || math.IsNaN(percentBase) {
			return 0, false
		}
		return max(0, percentBase*d.Value/100), true
	}
	return 0, false
}

func applyConstraint(minD, maxD Dim, v, percentBase float64) float64 {
	if minD.Mode == DimAuto && maxD.Mode == DimAuto {
		return max(0, v)
	}
	return applyConstraintSlow(minD, maxD, v, percentBase)
}

func applyConstraintSlow(minD, maxD Dim, v, percentBase float64) float64 {
	if mx, ok := constraintValue(maxD, percentBase); ok && v > mx {
		v = mx
	}
	if mn, ok := constraintValue(minD, percentBase); ok && v < mn {
		v = mn
	}
	return max(0, v)
}

func applyDims(n *Node, w, h float64, maxW, maxH float64) Size {
	// Percent Min/Max resolve against the containing block's available size
	// (maxW/maxH), never against the node's own fixed Width/Height value.
	if n.st.Width.Mode == DimFixed {
		w = n.st.Width.Value
	}
	if n.st.Height.Mode == DimFixed {
		h = n.st.Height.Value
	}
	w = applyConstraint(n.st.MinWidth, n.st.MaxWidth, max(0, w), maxW)
	h = applyConstraint(n.st.MinHeight, n.st.MaxHeight, max(0, h), maxH)
	return Size{W: w, H: h}
}

type flowLine struct {
	start, end int
	cross      float64
	outerW     float64
}

func (e *Engine) flowItemOuter(n *Node, c *Node, nat Size, availW, availH float64, definiteH bool) (outerW, outerH float64) {
	w := nat.W
	switch c.st.Width.Mode {
	case DimFixed:
		w = c.st.Width.Value
	case DimPercent:
		w = availW * c.st.Width.Value / 100
	}
	w = applyConstraint(c.st.MinWidth, c.st.MaxWidth, max(0, w), availW)
	h := nat.H
	if c.st.Height.Mode == DimFixed {
		h = c.st.Height.Value
	} else if c.st.Height.Mode == DimPercent && definiteH {
		h = availH * c.st.Height.Value / 100
	}
	h = applyConstraint(c.st.MinHeight, c.st.MaxHeight, max(0, h), availH)
	return w + c.marginX(), h + c.marginY()
}

func (e *Engine) flowNaturalItemSize(c *Node, availW, availH float64) Size {
	maxW := availW
	if c.kind == kindWrap {
		// Keep natural main width independent of line breaks so wrapping to lines
		// matches placement of Flow items.
		maxW = unconstrainedMain
	}
	return e.measure(c, maxW, availH)
}

func (e *Engine) computeFlowLines(n *Node, children []*Node, availW, availH float64, out []flowLine) ([]flowLine, float64, float64) {
	out = out[:0]
	definiteH := n.st.Height.Mode != DimAuto
	start := 0
	lineW, lineCross := 0.0, 0.0
	maxLineW, totalH := 0.0, 0.0
	for i, c := range children {
		nat := e.flowNaturalItemSize(c, availW, availH)
		ow, oh := e.flowItemOuter(n, c, nat, availW, availH, definiteH)
		candidate := ow
		if i > start {
			candidate = lineW + n.st.Gap + ow
		}
		if i > start && candidate > availW {
			endCross := lineCross
			out = append(out, flowLine{start: start, end: i, cross: endCross, outerW: lineW})
			totalH += endCross + n.st.Gap
			if lineW > maxLineW {
				maxLineW = lineW
			}
			start = i
			lineW, lineCross = ow, oh
		} else {
			lineW = candidate
			if oh > lineCross {
				lineCross = oh
			}
		}
	}
	if len(children) > start {
		out = append(out, flowLine{start: start, end: len(children), cross: lineCross, outerW: lineW})
		totalH += lineCross
		if lineW > maxLineW {
			maxLineW = lineW
		}
	}
	return out, maxLineW, totalH
}

func (e *Engine) measureContainer(n *Node, maxW, maxH float64) (w, h float64) {
	cw := math.Max(0, maxW-n.padX())
	ch := math.Max(0, maxH-n.padY())
	children := layoutChildren(n)
	if len(children) == 0 {
		return n.padX(), n.padY()
	}
	if n.gridCols > 0 && n.kind != kindScroll {
		gw, gh := e.measureGrid(n, children, cw, ch)
		return gw + n.padX(), gh + n.padY()
	}
	if n.st.flowWrap && n.kind != kindScroll {
		lines, maxLineW, totalH := e.computeFlowLines(n, children, cw, ch, n.flowLines)
		n.flowLines = lines
		return maxLineW + n.padX(), totalH + n.padY()
	}
	switch n.dir {
	case Vertical:
		for i, c := range children {
			cs := e.measure(c, cw, ch)
			ow := cs.W + c.marginX()
			oh := cs.H + c.marginY()
			if ow > w {
				w = ow
			}
			h += oh
			if i > 0 {
				h += n.st.Gap
			}
		}
	case Horizontal:
		for i, c := range children {
			cs := e.measure(c, cw, ch)
			w += cs.W + c.marginX()
			if oh := cs.H + c.marginY(); oh > h {
				h = oh
			}
			if i > 0 {
				w += n.st.Gap
			}
		}
	case Overlay:
		for _, c := range children {
			cs := e.measure(c, cw, ch)
			if ow := cs.W + c.marginX(); ow > w {
				w = ow
			}
			if oh := cs.H + c.marginY(); oh > h {
				h = oh
			}
		}
	}
	w += n.padX()
	h += n.padY()
	return w, h
}

func itemAlign(c *Node, parent *Node) AlignMode {
	if c.st.alignSelfSet {
		return c.st.AlignSelf
	}
	return parent.st.Align
}

func mainDimOf(c *Node, horizontal bool) Dim {
	if horizontal {
		return c.st.Width
	}
	return c.st.Height
}

func mainMinMaxOf(c *Node, horizontal bool) (Dim, Dim) {
	if horizontal {
		return c.st.MinWidth, c.st.MaxWidth
	}
	return c.st.MinHeight, c.st.MaxHeight
}

func crossMinMaxOf(c *Node, horizontal bool) (Dim, Dim) {
	if horizontal {
		return c.st.MinHeight, c.st.MaxHeight
	}
	return c.st.MinWidth, c.st.MaxWidth
}

func (e *Engine) autoMinMainWidth(c *Node) float64 {
	switch c.kind {
	case kindButton, kindText:
		return e.measureNodeText(c, c.text).Width + c.padX()
	case kindWrap:
		return e.longestWordWidth(c) + c.padX()
	}
	return 0
}

func (e *Engine) longestWordWidth(c *Node) float64 {
	best := 0.0
	var word strings.Builder
	flush := func() {
		if word.Len() == 0 {
			return
		}
		if w := e.measureNodeText(c, word.String()).Width; w > best {
			best = w
		}
		word.Reset()
	}
	for _, r := range c.text {
		switch {
		case unicode.IsSpace(r):
			flush()
		case r >= 0x2E80:
			// CJK and wide runes break between characters in wrapText.
			flush()
			if w := e.measureNodeText(c, string(r)).Width; w > best {
				best = w
			}
		default:
			word.WriteRune(r)
		}
	}
	flush()
	return best
}

type flexItem struct {
	node        *Node
	base        float64
	main        float64
	min         float64
	max         float64
	grow        float64
	shrink      float64
	mBefore     float64
	mTotal      float64
	natCross    float64
	hasMax      bool
	explicitMin bool
	frozen      bool
}

func flexItemsFor(parent *Node, count int) []flexItem {
	buf := parent.flexItems
	if cap(buf) < count {
		buf = make([]flexItem, count)
	} else {
		buf = buf[:count]
	}
	// Every slot is fully overwritten before use; skip clear(buf) on the hot path.
	parent.flexItems = buf
	return buf
}

func clampItemMain(it *flexItem, v float64) float64 {
	if it.hasMax && v > it.max {
		v = it.max
	}
	if v < it.min {
		v = it.min
	}
	return v
}

// distributeFlex runs positive Grow distribution from remaining free space and
// negative Shrink distribution proportional to ShrinkWeight*Basis, freezing
// items that hit their min/max constraints and re-distributing the remainder.
func distributeFlex(e *Engine, items []flexItem, availMain, occupied float64, definite, horizontal bool) float64 {
	if definite && occupied < availMain-1e-9 {
		for i := range items {
			items[i].frozen = items[i].grow <= 0
		}
		for pass := 0; pass < len(items); pass++ {
			free := availMain - occupied
			if free <= 1e-9 {
				break
			}
			totalGrow := 0.0
			for i := range items {
				if !items[i].frozen {
					totalGrow += items[i].grow
				}
			}
			if totalGrow <= 0 {
				break
			}
			clampedAny := false
			for i := range items {
				it := &items[i]
				if it.frozen || it.grow <= 0 {
					continue
				}
				raw := it.main + free*(it.grow/totalGrow)
				nm := clampItemMain(it, raw)
				if nm != raw {
					it.frozen = true
					clampedAny = true
				}
				occupied += nm - it.main
				it.main = nm
			}
			if !clampedAny {
				break
			}
		}
	}

	if occupied > availMain+1e-9 {
		for i := range items {
			it := &items[i]
			if !it.explicitMin && horizontal {
				// Compute text/word min-content measurements only when shrinking.
				it.min = e.autoMinMainWidth(it.node)
			}
			it.frozen = it.shrink <= 0 || it.main <= it.min+1e-9
		}
		for pass := 0; pass <= len(items); pass++ {
			deficit := occupied - availMain
			if deficit <= 1e-9 {
				break
			}
			denom := 0.0
			for i := range items {
				if !items[i].frozen {
					denom += items[i].shrink * items[i].base
				}
			}
			if denom <= 0 {
				break
			}
			clampedAny := false
			for i := range items {
				it := &items[i]
				if it.frozen {
					continue
				}
				raw := it.main - deficit*((it.shrink*it.base)/denom)
				nm := clampItemMain(it, raw)
				if nm > raw {
					it.frozen = true
					clampedAny = true
				}
				occupied += nm - it.main
				it.main = nm
			}
			if !clampedAny {
				break
			}
		}
	}
	return occupied
}

// justifyMain returns the leading offset and effective gap between items after
// flex sizing, for main-axis free space = avail - occupied.
func justifyMain(j JustifyMode, count int, baseGap, freeSpace float64) (lead, gap float64) {
	space := math.Max(0, freeSpace)
	gap = baseGap
	switch j {
	case JustifyCenter:
		lead = space / 2
	case JustifyEnd:
		lead = space
	case JustifySpaceBetween:
		if count > 1 {
			gap = baseGap + space/float64(count-1)
		}
	case JustifyAround:
		if count > 0 {
			share := space / float64(count)
			lead = share / 2
			gap = baseGap + share
		}
	case JustifyEvenly:
		if count >= 0 {
			lead = space / float64(count+1)
			gap = baseGap + space/float64(count+1)
		}
	}
	return lead, gap
}

func resolveFlexBasis(d Dim, avail float64, natMain float64) float64 {
	switch d.Mode {
	case DimFixed:
		return max(0, d.Value)
	case DimPercent:
		return max(0, avail*d.Value/100)
	case DimFill:
		return max(0, avail)
	}
	return max(0, natMain)
}

func (e *Engine) placeChildren(parent *Node, cr Rect) {
	if parent.kind == kindScroll {
		if ml := parent.measuredListData(); ml != nil {
			ml.syncAndPlace(e, cr)
			return
		}
		if ls := parent.listData(); ls != nil {
			ls.syncAndPlaceList(e, cr)
			return
		}
	}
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
	if parent.gridCols > 0 {
		e.placeGridChildren(parent, cr, children)
		return
	}
	if parent.st.flowWrap {
		e.placeFlowChildren(parent, cr, children)
		return
	}
	switch parent.dir {
	case Overlay:
		for _, c := range children {
			nat := e.measure(c, cr.W, cr.H)
			availW := math.Max(0, cr.W-c.marginX())
			availH := math.Max(0, cr.H-c.marginY())
			cw := resolveCrossW(c, nat.W, availW, itemAlign(c, parent))
			ch := resolveDim(c.st.Height, nat.H, availH)
			cw = applyConstraint(c.st.MinWidth, c.st.MaxWidth, cw, availW)
			ch = applyConstraint(c.st.MinHeight, c.st.MaxHeight, ch, availH)
			ox := c.st.MarginLeft + crossOffset(itemAlign(c, parent), availW-cw)
			oy := c.st.MarginTop + mainOffset(parent.st.Justify, availH-ch)
			e.placeTree(c, Rect{X: cr.X + ox, Y: cr.Y + oy, W: cw, H: ch})
		}
	case Vertical:
		e.placeLinearFlex(parent, cr, children, false)
	case Horizontal:
		e.placeLinearFlex(parent, cr, children, true)
	}
}

func (e *Engine) placeLinearFlex(parent *Node, cr Rect, children []*Node, horizontal bool) {
	n := len(children)
	availMain := cr.H
	crossAvail := cr.W
	if horizontal {
		availMain, crossAvail = cr.W, cr.H
	}
	definite := parent.kind == kindRoot || mainDimOf(parent, horizontal).Mode != DimAuto
	gapTotal := parent.st.Gap * float64(max(0, n-1))
	items := flexItemsFor(parent, n)
	sumMainMargins := 0.0

	for i, c := range children {
		nat := e.measure(c, cr.W, cr.H)
		md := mainDimOf(c, horizontal)
		natMain := nat.H
		if horizontal {
			natMain = nat.W
		}
		base := natMain
		if c.st.Basis.Mode != DimAuto {
			base = resolveFlexBasis(c.st.Basis, availMain, natMain)
		} else if md.Mode == DimFixed {
			base = max(0, md.Value)
		} else if md.Mode == DimFill {
			if definite {
				base = 0
			}
		} else if md.Mode == DimPercent && definite {
			base = max(0, availMain*md.Value/100)
		} else if horizontal && c.kind == kindWrap && md.Mode == DimAuto {
			base = e.measure(c, unconstrainedMain, cr.H).W
		}

		minD, maxD := mainMinMaxOf(c, horizontal)
		minM, explicitMin := 0.0, minD.Mode != DimAuto
		if explicitMin {
			minM, _ = constraintValue(minD, availMain)
		}
		maxM, hasMax := 0.0, maxD.Mode != DimAuto
		if hasMax {
			maxM, _ = constraintValue(maxD, availMain)
			if maxM < minM {
				maxM = minM
			}
		}
		main := base
		if hasMax && main > maxM {
			main = maxM
		}
		if main < minM {
			main = minM
		}
		if main < 0 {
			main = 0
		}

		grow := 0.0
		if c.st.growSet {
			grow = c.st.GrowWeight
		} else if md.Mode == DimFill || c.kind == kindSpacer {
			grow = 1
		}
		shrink := 0.0
		if c.st.shrinkSet {
			shrink = c.st.ShrinkWeight
		} else if md.Mode != DimFixed {
			// DimFixed keeps its fixed size unless Shrink is declared; flexible
			// auto/fill/percent/basis items shrink by default weight 1.
			shrink = 1.0
		}

		mBefore, mTotal, natCross := c.st.MarginTop, c.marginY(), nat.W
		if horizontal {
			mBefore, mTotal, natCross = c.st.MarginLeft, c.marginX(), nat.H
		}
		items[i] = flexItem{
			node: c, base: base, main: main, min: minM, max: maxM,
			grow: grow, shrink: shrink, mBefore: mBefore, mTotal: mTotal, natCross: natCross,
			hasMax: hasMax, explicitMin: explicitMin, frozen: false,
		}
		sumMainMargins += main + mTotal
	}

	occupied := distributeFlex(e, items, availMain, sumMainMargins+gapTotal, definite, horizontal)
	lead, stepGap := justifyMain(parent.st.Justify, n, parent.st.Gap, availMain-occupied)

	originMain, originCross := cr.Y, cr.X
	if horizontal {
		originMain, originCross = cr.X, cr.Y
	}
	cursor := originMain + lead
	for i := range items {
		it := &items[i]
		c := it.node
		align := itemAlign(c, parent)
		if horizontal {
			mcB, mcA := c.st.MarginTop, c.st.MarginBottom
			innerCross := math.Max(0, crossAvail-mcB-mcA)
			crossH := resolveCrossH(c, it.natCross, innerCross, align)
			crossH = applyConstraint(c.st.MinHeight, c.st.MaxHeight, crossH, innerCross)
			crossY := originCross + mcB + crossOffset(align, innerCross-crossH)
			e.placeTree(c, Rect{X: cursor + it.mBefore, Y: crossY, W: it.main, H: crossH})
		} else {
			mcB, mcA := c.st.MarginLeft, c.st.MarginRight
			innerCross := math.Max(0, crossAvail-mcB-mcA)
			crossW := resolveCrossW(c, it.natCross, innerCross, align)
			crossW = applyConstraint(c.st.MinWidth, c.st.MaxWidth, crossW, innerCross)
			crossX := originCross + mcB
			if c.kind != kindSpacer {
				crossX += crossOffset(align, innerCross-crossW)
			}
			e.placeTree(c, Rect{X: crossX, Y: cursor + it.mBefore, W: crossW, H: it.main})
		}
		cursor += it.main + it.mTotal + stepGap
	}
}

func gridColumnWidth(parent *Node, availW float64) float64 {
	cols := parent.gridCols
	if cols < 1 {
		cols = 1
	}
	gapX := parent.st.Gap * float64(cols-1)
	return math.Max(0, (availW-gapX)/float64(cols))
}

func (e *Engine) gridRowHeight(children []*Node, start, end int, colW, availH float64) float64 {
	rowH := 0.0
	for i := start; i < end; i++ {
		c := children[i]
		innerW := math.Max(0, colW-c.marginX())
		nat := e.measure(c, innerW, availH)
		if oh := nat.H + c.marginY(); oh > rowH {
			rowH = oh
		}
	}
	return rowH
}

// measureGrid computes Grid's content size. In bounded width every column gets
// an equal share of the available width (so a Grid fills its containing
// column); on an unbounded axis the equal column width is the widest natural
// child outer width. Rows are implicit and sized by their tallest cell.
func (e *Engine) measureGrid(n *Node, children []*Node, availW, availH float64) (w, h float64) {
	cols := n.gridCols
	if cols < 1 {
		cols = 1
	}
	gapX := n.st.Gap * float64(cols-1)
	colW := gridColumnWidth(n, availW)
	if availW >= unconstrainedMain/2 || math.IsInf(availW, 0) || math.IsNaN(availW) {
		colW = 0
		for _, c := range children {
			nat := e.measure(c, unconstrainedMain, availH)
			if ow := nat.W + c.marginX(); ow > colW {
				colW = ow
			}
		}
	}
	rowCount := (len(children) + cols - 1) / cols
	totalH := 0.0
	for r := range rowCount {
		start := r * cols
		end := min(len(children), start+cols)
		rowH := e.gridRowHeight(children, start, end, colW, availH)
		if r > 0 {
			totalH += n.st.Gap
		}
		totalH += rowH
	}
	return float64(cols)*colW + gapX, totalH
}

// placeGridChildren positions Grid children in row-major equal-width cells.
// Row heights come from the tallest cell; Justify distributes rows vertically
// in any extra grid height, and Align/AlignSelf align the child horizontally
// inside its cell (Fill/Percent heights resolve against the row's inner height).
func (e *Engine) placeGridChildren(parent *Node, cr Rect, children []*Node) {
	cols := parent.gridCols
	if cols < 1 {
		cols = 1
	}
	gap := parent.st.Gap
	colW := gridColumnWidth(parent, cr.W)
	rowCount := (len(children) + cols - 1) / cols
	totalH := 0.0
	for r := range rowCount {
		start := r * cols
		end := min(len(children), start+cols)
		rowH := e.gridRowHeight(children, start, end, colW, cr.H)
		if r > 0 {
			totalH += gap
		}
		totalH += rowH
	}
	lead, stepGap := justifyMain(parent.st.Justify, rowCount, gap, cr.H-totalH)
	rowY := cr.Y + lead
	for r := range rowCount {
		start := r * cols
		end := min(len(children), start+cols)
		rowH := e.gridRowHeight(children, start, end, colW, cr.H)
		for i := start; i < end; i++ {
			c := children[i]
			col := i - start
			innerW := math.Max(0, colW-c.marginX())
			innerH := math.Max(0, rowH-c.marginY())
			nat := e.measure(c, innerW, cr.H)
			align := itemAlign(c, parent)
			cw := resolveCrossW(c, nat.W, innerW, align)
			cw = applyConstraint(c.st.MinWidth, c.st.MaxWidth, cw, innerW)
			ch := resolveCrossH(c, nat.H, innerH, AlignStart)
			ch = applyConstraint(c.st.MinHeight, c.st.MaxHeight, ch, innerH)
			x := cr.X + float64(col)*(colW+gap) + c.st.MarginLeft + crossOffset(align, innerW-cw)
			y := rowY + c.st.MarginTop
			e.placeTree(c, Rect{X: x, Y: y, W: cw, H: ch})
		}
		rowY += rowH + stepGap
	}
}

func (e *Engine) placeFlowChildren(parent *Node, cr Rect, children []*Node) {
	definiteH := parent.st.Height.Mode != DimAuto
	lines := parent.flowLines[:0]
	// Recompute line grouping with placement natural widths so measurement and
	// placement share the exact line-break rule.
	lines, _, _ = e.computeFlowLines(parent, children, cr.W, cr.H, lines)
	parent.flowLines = lines

	lineY := cr.Y
	for _, ln := range lines {
		// Horizontal line origin respects JustifyStart/Center/End.
		lead, _ := justifyMain(parent.st.Justify, ln.end-ln.start, 0, cr.W-ln.outerW)
		if parent.st.Justify == JustifySpaceBetween || parent.st.Justify == JustifyAround || parent.st.Justify == JustifyEvenly {
			lead = 0
		}
		x := cr.X + lead
		for idx := ln.start; idx < ln.end; idx++ {
			c := children[idx]
			nat := e.flowNaturalItemSize(c, cr.W, cr.H)
			ow, oh := e.flowItemOuter(parent, c, nat, cr.W, cr.H, definiteH)
			crossSpan := ln.cross
			itemOuterH := oh
			// Stretch auto-height items to fill the line's cross span.
			if itemAlign(c, parent) == AlignStretch && c.st.Height.Mode == DimAuto {
				stretchOuter := crossSpan
				itemOuterH = max(c.marginY(), stretchOuter)
			}
			itemW := ow - c.marginX()
			itemH := max(0, itemOuterH-c.marginY())
			y := lineY + c.st.MarginTop + crossOffset(itemAlign(c, parent), crossSpan-itemOuterH)
			e.placeTree(c, Rect{X: x + c.st.MarginLeft, Y: y, W: max(0, itemW), H: itemH})
			x += ow + parent.st.Gap
		}
		lineY += ln.cross + parent.st.Gap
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
		contentH += h + c.marginY()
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
		align := itemAlign(c, parent)
		innerCross := math.Max(0, cr.W-c.marginX())
		crossW := resolveCrossW(c, nat.W, innerCross, align)
		crossW = applyConstraint(c.st.MinWidth, c.st.MaxWidth, crossW, innerCross)
		crossX := cr.X + c.st.MarginLeft
		if c.kind != kindSpacer {
			crossX += crossOffset(align, innerCross-crossW)
		}
		e.placeTree(c, Rect{X: crossX, Y: cursor + c.st.MarginTop, W: crossW, H: h})
		cursor += c.st.MarginTop + h + c.st.MarginBottom + parent.st.Gap
	}
}

// placeHorizontalScrollChildren lays children left to right with no definite
// main width, so Width Fill and Percent degrade to natural width and long
// content scrolls.
func (e *Engine) placeHorizontalScrollChildren(parent *Node, cr Rect) {
	children := layoutChildren(parent)
	contentW := 0.0
	for i, c := range children {
		w := e.measure(c, unconstrainedMain, cr.H).W
		contentW += w + c.marginX()
		if i > 0 {
			contentW += parent.st.Gap
		}
	}
	parent.scrollXMax = math.Max(0, contentW-cr.W)
	parent.scrollX = clamp(parent.scrollX, 0, parent.scrollXMax)
	cursor := cr.X - parent.scrollX
	for _, c := range children {
		nat := e.measure(c, unconstrainedMain, cr.H)
		w := nat.W
		align := itemAlign(c, parent)
		innerCross := math.Max(0, cr.H-c.marginY())
		crossH := resolveCrossH(c, nat.H, innerCross, align)
		crossH = applyConstraint(c.st.MinHeight, c.st.MaxHeight, crossH, innerCross)
		crossY := cr.Y + c.st.MarginTop + crossOffset(align, innerCross-crossH)
		e.placeTree(c, Rect{X: cursor + c.st.MarginLeft, Y: crossY, W: w, H: crossH})
		cursor += c.st.MarginLeft + w + c.st.MarginRight + parent.st.Gap
	}
}

func resolveDim(d Dim, natural, available float64) float64 {
	switch d.Mode {
	case DimFixed:
		return max(0, d.Value)
	case DimFill:
		return max(0, available)
	case DimPercent:
		return max(0, available*d.Value/100)
	}
	return natural
}

func resolveCrossW(c *Node, natural, available float64, align AlignMode) float64 {
	switch c.st.Width.Mode {
	case DimFixed:
		return max(0, c.st.Width.Value)
	case DimFill, DimPercent:
		return resolveDim(c.st.Width, natural, available)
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
	case DimFill, DimPercent:
		return resolveDim(c.st.Height, natural, available)
	}
	if align == AlignStretch && c.kind != kindSpacer {
		return available
	}
	return natural
}

func mainOffset(j JustifyMode, slack float64) float64 {
	space := math.Max(0, slack)
	switch j {
	case JustifyCenter, JustifyAround, JustifyEvenly:
		return space / 2
	case JustifyEnd:
		return space
	}
	return 0
}

func crossOffset(align AlignMode, slack float64) float64 {
	space := math.Max(0, slack)
	switch align {
	case AlignCenter:
		return space / 2
	case AlignEnd:
		return space
	}
	return 0
}
