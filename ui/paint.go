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
	// v0.6 appended OpKinds — existing values above must never be reordered.
	OpPath
	OpImage
	OpShadow
	OpLinearGradient
	OpPushLayer
	OpPopLayer
	OpPushTransform
	OpPopTransform
	// OpTextMono draws a single-line string with a monospaced font at the
	// baseline point (X, Y).
	//
	// Experimental: not covered by the 1.0 frozen API contract.
	OpTextMono
)

// Op is one backend-independent drawing command with a top-left origin. The
// meaning of fields depends on Kind: OpRect and OpStrokeRect use Rect, Radius,
// Color and (for stroke) Width; OpLine uses X, Y, X2, Y2, Width, Color; OpText
// and OpTextMono use X, Y (baseline), Text, Color, FontSize, FontWeight,
// LetterSpacing; OpClip uses Rect; OpUnclip takes no payload.
//
// v0.6 frozen layout contract (§4.4): the first twelve fields keep their
// historical order and types, and Ref, Value, LetterSpacing are the final three
// fields; Op is frozen for 1.0. New OpKind values append after existing ones,
// and new type-specific payloads go in Scene table slices indexed by Op.Ref
// rather than adding fields to Op:
//   - OpPath: Ref indexes Scene.Paths and parallel Scene.PathStyles (same index).
//   - OpImage: Rect is destination bounds, Radius corner clip radius, Ref indexes Scene.Images.
//   - OpShadow: Rect is shape bounds, Radius corner radius, Ref indexes Scene.Shadows.
//   - OpLinearGradient: Rect is fill bounds, Radius corner radius, Ref indexes Scene.Gradients.
//   - OpPushLayer: Value is group opacity clamped to [0,1], closed by OpPopLayer.
//   - OpPopLayer: closes the most recent unmatched OpPushLayer.
//   - OpPushTransform: Ref indexes Scene.Transforms, closed by OpPopTransform.
//   - OpPopTransform: closes the most recent unmatched OpPushTransform.
//   - OpTextMono: like OpText but drawn with the platform monospaced font.
type Op struct {
	Kind          OpKind
	Rect          Rect
	Radius        float64
	Color         Color
	Width         float64
	X, Y          float64
	X2, Y2        float64
	Text          string
	FontSize      float64
	FontWeight    FontWeight
	Ref           int
	Value         float64
	LetterSpacing float64
}

// Scene is the display list produced by a UI tree for one frame. Ops and all
// type-specific table slices (Paths, PathStyles, Images, Gradients, Shadows,
// Transforms) belong to the engine and share Engine.Scene's two-buffer
// lifetime: a Scene stays intact until the second rebuilding Scene call after
// it. Copy slices to keep a Scene longer.
type Scene struct {
	Width, Height float64
	Ops           []Op
	Paths         []Path
	PathStyles    []PathStyle
	Images        []ImageOp
	Gradients     []LinearGradient
	Shadows       []Shadow
	Transforms    []AffineTransform
}

// sceneTables holds the type-specific payload slices paired with one Op buffer
// so Op and all table slices rotate and reset together.
type sceneTables struct {
	paths      []Path
	pathStyles []PathStyle
	images     []ImageOp
	gradients  []LinearGradient
	shadows    []Shadow
	transforms []AffineTransform
}

func (e *Engine) buildScene() Scene {
	// Two buffers alternate, so a scene a caller still holds survives the
	// next build, which writes the other one.
	i := e.sceneFlip
	e.sceneFlip ^= 1
	t := &e.sceneTables[i]
	s := Scene{
		Width:      e.width,
		Height:     e.height,
		Ops:        e.sceneBufs[i][:0],
		Paths:      t.paths[:0],
		PathStyles: t.pathStyles[:0],
		Images:     t.images[:0],
		Gradients:  t.gradients[:0],
		Shadows:    t.shadows[:0],
		Transforms: t.transforms[:0],
	}
	e.paintNode(e.root, &s)
	if e.overlayLayer != nil && len(e.overlayLayer.children) > 0 {
		e.paintNode(e.overlayLayer, &s)
	}
	e.sceneBufs[i] = s.Ops
	t.paths = s.Paths
	t.pathStyles = s.PathStyles
	t.images = s.Images
	t.gradients = s.Gradients
	t.shadows = s.Shadows
	t.transforms = s.Transforms
	e.scene = s
	e.paintDirty = false
	return s
}

func (e *Engine) paintNode(n *Node, s *Scene) {
	e.paintNodeClipped(n, s, Rect{}, false)
}

// intersectClipRect returns the intersection of a with b and whether it has
// positive area.
func intersectClipRect(a, b Rect) (Rect, bool) {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.W, b.X+b.W)
	y1 := min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return Rect{}, false
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, true
}

// canCullChildBounds reports whether child c's c.abs safely bounds its painted
// content within a non-Overlay parent. Overlay/Stack containers and widgets that
// intentionally draw outside their own box (Tabs overflow) are not bounds-culled.
func canCullChildBounds(parent, c *Node) bool {
	if parent == nil || c == nil || parent.dir == Overlay || parent.kind == kindTabs || c.kind == kindTabs || isOverlayLayerRoot(c) {
		return false
	}
	return c.abs.W > 0 && c.abs.H > 0
}

func (e *Engine) paintNodeClipped(n *Node, s *Scene, clip Rect, hasClip bool) {
	// Subtree-level opacity group and affine transform wrap n's own background
	// and all descendants. A single deferred unwind guarantees matching pops
	// on every return path (including Scroll's early return and panics).
	layerPushed := false
	nodeAlpha := 1.0
	if ov, ok := n.transitionOpacityOverride(); ok {
		nodeAlpha = ov
	} else if n.inter != nil && n.inter.opacitySet {
		nodeAlpha = clampAlpha(n.inter.opacity)
	}
	if nodeAlpha < 1 {
		s.Ops = append(s.Ops, Op{Kind: OpPushLayer, Value: clampAlpha(nodeAlpha)})
		layerPushed = true
	}
	tfPushed := false
	tf := nodeTransform(n)
	if !tf.IsIdentity() {
		idx := len(s.Transforms)
		s.Transforms = append(s.Transforms, tf)
		s.Ops = append(s.Ops, Op{Kind: OpPushTransform, Ref: idx})
		tfPushed = true
	}
	defer func() {
		if tfPushed {
			s.Ops = append(s.Ops, Op{Kind: OpPopTransform})
		}
		if layerPushed {
			s.Ops = append(s.Ops, Op{Kind: OpPopLayer})
		}
	}()
	e.paintNodeInner(n, s, clip, hasClip)
}

func (e *Engine) paintNodeInner(n *Node, s *Scene, clip Rect, hasClip bool) {
	// Background and border first, then widget-specific content, then children.
	// Every clickable node answers hover and press: primary buttons with the
	// accent pair, everything else with Hover and Pressed.
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	bg := n.st.Background
	if disabled && n.kind == kindButton {
		bg = th.SurfaceAlt
	}
	if !disabled && n.clickable() && !n.isBare() && !n.hasStyleProp(stylePropBackground) {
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
	if ov, ok := n.transitionColorOverride(TransitionBackground); ok {
		bg = ov
	}
	if bg.A > 0 {
		s.Ops = append(s.Ops, Op{
			Kind:   OpRect,
			Rect:   n.abs,
			Radius: n.st.Radius,
			Color:  bg,
		})
	}
	if n.st.BorderWidth > 0 {
		border := n.st.BorderColor
		if (n.kind == kindTextInput || n.kind == kindTextArea || n.kind == kindSelect || n.kind == kindColorPicker) && n.focused && !disabled {
			border = th.Focus
		}
		if ov, ok := n.transitionColorOverride(TransitionBorderColor); ok {
			border = ov
		}
		if border.A > 0 {
			w := n.st.BorderWidth
			s.Ops = append(s.Ops, Op{
				Kind:   OpStrokeRect,
				Rect:   n.abs.Inset(w / 2),
				Radius: math.Max(0, n.st.Radius-w/2),
				Color:  border,
				Width:  w,
			})
		}
	}

	if n.kind == kindButton && n.focused && !disabled && !n.isBare() {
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
	fg := n.paintFg()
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
				display = e.truncateLineEllipsisMode(display, cr.W, n.st.FontSize, n.st.FontWeight, false, n.st.Monospace, n.ellipsisMarker())
			}
			s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
			e.emitText(s, n, display, cr, n.st.TextAlign, fg)
			s.Ops = append(s.Ops, Op{Kind: OpUnclip})
		} else {
			e.emitText(s, n, n.text, cr, n.st.TextAlign, fg)
		}
	case kindWrap:
		e.paintWrapVisible(n, s, clip, hasClip)
	case kindButton:
		e.emitText(s, n, n.text, n.contentRect(), TextCenter, fg)
	case kindTextInput:
		e.paintTextInput(n, s)
	case kindTextArea:
		e.paintTextAreaVisible(n, s, clip, hasClip)
	case kindCheckbox:
		e.paintCheckbox(n, s)
	case kindRadio:
		e.paintRadio(n, s)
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
	if n.inter != nil && n.inter.drawFn != nil {
		e.runCanvasCallback(n, s, n.inter.drawFn)
	}
	if n.kind == kindScroll {
		cr := n.contentRect()
		s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
		nextClip, ok := cr, true
		if hasClip {
			nextClip, ok = intersectClipRect(clip, cr)
		}
		if ok {
			if ls := n.listData(); ls != nil {
				ls.paintListSelection(e, s, nextClip)
			}
			for _, c := range n.children {
				if c == nil || c.detached {
					continue
				}
				// A child of Scroll is culled by its bounds intersected with the
				// current viewport clip (stack value passing, zero allocation).
				if !canCullChildBounds(n, c) || rectsOverlap(c.abs, nextClip) {
					e.paintNodeClipped(c, s, nextClip, true)
				}
			}
		}
		s.Ops = append(s.Ops, Op{Kind: OpUnclip})
		if ls := n.listData(); ls != nil {
			ls.paintListFocusRing(n, s)
		}
		e.paintScrollbars(n, th, s)
		if n.inter != nil && n.inter.drawOverFn != nil {
			e.runCanvasCallback(n, s, n.inter.drawOverFn)
		}
		return
	}
	for _, c := range n.children {
		if c == nil || c.detached {
			continue
		}
		if hasClip && canCullChildBounds(n, c) && !rectsOverlap(c.abs, clip) {
			continue
		}
		e.paintNodeClipped(c, s, clip, hasClip)
	}
	if n.inter != nil && n.inter.drawOverFn != nil {
		e.runCanvasCallback(n, s, n.inter.drawOverFn)
	}
}

// visibleLineIndexRange returns the inclusive index range [lo, hi] of visual
// lines (line pitch lineH, originY at index 0) intersecting [clipTop, clipBottom),
// without iterating offscreen lines. ok is false when nothing is visible.
func visibleLineIndexRange(originY, lineH, clipTop, clipBottom float64, total int) (lo, hi int, ok bool) {
	if total <= 0 || lineH <= 0 || clipBottom <= clipTop {
		return 0, -1, false
	}
	lo = int(math.Floor((clipTop - originY) / lineH))
	if lo < 0 {
		lo = 0
	}
	hi = int(math.Floor((clipBottom - originY - 1e-6) / lineH))
	if hi >= total {
		hi = total - 1
	}
	if lo > hi || lo >= total {
		return 0, -1, false
	}
	return lo, hi, true
}

func (e *Engine) paintWrapVisible(n *Node, s *Scene, clip Rect, hasClip bool) {
	cr := n.contentRect()
	if n.text == "" || cr.W <= 0 {
		return
	}
	clipTop, clipBottom := cr.Y, cr.Y+cr.H
	if hasClip {
		r, ok := intersectClipRect(cr, clip)
		if !ok {
			return
		}
		clipTop, clipBottom = r.Y, r.Y+r.H
	}
	e.paintStaticSelectionVisible(n, s, clipTop, clipBottom)
	th := n.resolvedTheme()
	color := n.paintFg()
	if n.effectiveDisabled() {
		color = th.Muted
	}
	lines := e.wrapLinesMode(n.text, n.st.FontSize, n.st.FontWeight, cr.W, n.maxLines, n.ellipsis, n.st.Monospace, n.ellipsisMarker())
	if len(lines) == 0 {
		return
	}
	if n.maxLines > 0 {
		s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	}
	lineH, m := e.multiLineHeight(n)
	lo, hi, ok := visibleLineIndexRange(cr.Y, lineH, clipTop, clipBottom, len(lines))
	if !ok {
		if n.maxLines > 0 {
			s.Ops = append(s.Ops, Op{Kind: OpUnclip})
		}
		return
	}
	for i := lo; i <= hi; i++ {
		line := lines[i]
		if line == "" {
			continue
		}
		lm := e.measureTrackedText(line, n.st.FontSize, n.st.FontWeight, n.letterSpacing(), n.st.Monospace)
		x := cr.X
		switch n.st.TextAlign {
		case TextCenter:
			x += (cr.W - lm.Width) / 2
		case TextEnd:
			x += cr.W - lm.Width
		}
		s.Ops = append(s.Ops, Op{
			Kind:          textOpKind(n.st.Monospace),
			X:             x,
			Y:             cr.Y + float64(i)*lineH + m.Ascent,
			Text:          line,
			FontSize:      n.st.FontSize,
			FontWeight:    n.st.FontWeight,
			Color:         color,
			LetterSpacing: n.letterSpacing(),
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
	ls := n.letterSpacing()
	m := e.measureTrackedText(text, n.st.FontSize, n.st.FontWeight, ls, n.st.Monospace)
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
		Kind:          textOpKind(n.st.Monospace),
		X:             x,
		Y:             baseline,
		Text:          text,
		FontSize:      n.st.FontSize,
		FontWeight:    n.st.FontWeight,
		Color:         color,
		LetterSpacing: ls,
	})
}

func (e *Engine) measureTrackedText(text string, size float64, weight FontWeight, ls float64, mono bool) TextMetrics {
	m := e.measureTextMode(text, size, weight, mono)
	return measureTracked(text, m, ls)
}

func textOpKind(mono bool) OpKind {
	if mono {
		return OpTextMono
	}
	return OpText
}

func (e *Engine) paintTextInput(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 {
		return
	}
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	fg := n.paintFg()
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
			x1 := baseX + e.measureNodeText(n, runePrefix(n.text, start)).Width
			x2 := baseX + e.measureNodeText(n, runePrefix(n.text, end)).Width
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
			x1 := baseX + e.measureNodeText(n, runePrefix(display, compStart)).Width
			x2 := baseX + e.measureNodeText(n, runePrefix(display, compEnd)).Width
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
		m := e.measureNodeText(n, prefix)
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
	e.paintTextAreaVisible(n, s, Rect{}, false)
}

func (e *Engine) paintTextAreaVisible(n *Node, s *Scene, clip Rect, hasClip bool) {
	cr := n.contentRect()
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	fg := n.paintFg()
	if disabled {
		fg = th.Muted
	}
	focused := n.focused && !disabled
	lineH, m := e.multiLineHeight(n)
	display := n.text
	compStart, compEnd := -1, -1
	if focused && n.marked != "" {
		display, compStart, compEnd = n.composedText()
	}
	vLines := e.textAreaVisualLines(n, display)
	clipTop, clipBottom := cr.Y, cr.Y+cr.H
	if hasClip {
		if r, ok := intersectClipRect(cr, clip); ok {
			clipTop, clipBottom = r.Y, r.Y+r.H
		} else {
			s.Ops = append(s.Ops, Op{Kind: OpUnclip})
			return
		}
	}
	// Visible lines start at scrollY below cr.Y: convert viewport clip band into
	// line-index coordinates via originY = cr.Y - scrollY.
	lo, hi, hasVis := visibleLineIndexRange(cr.Y-n.scrollY, lineH, clipTop, clipBottom, len(vLines))
	if display == "" && n.placeholder != "" {
		plLines := splitTextLines(n.placeholder)
		pLo, pHi, pOk := visibleLineIndexRange(cr.Y-n.scrollY, lineH, clipTop, clipBottom, len(plLines))
		for i := pLo; pOk && i <= pHi; i++ {
			pl := plLines[i]
			if pl == "" {
				continue
			}
			lm := e.measureNodeText(n, pl)
			x := cr.X
			switch n.st.TextAlign {
			case TextCenter:
				x += (cr.W - lm.Width) / 2
			case TextEnd:
				x += cr.W - lm.Width
			}
			s.Ops = append(s.Ops, Op{
				Kind:       textOpKind(n.st.Monospace),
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
		start, end := compStart, compEnd
		if n.marked == "" {
			start, end = n.selectionBounds(len([]rune(display)))
		}
		if start < end && hasVis {
			accent := th.Accent.WithAlpha(0.25)
			for i := lo; i <= hi; i++ {
				vl := vLines[i]
				a, b := max(start, vl.startRune), min(end, vl.endRune)
				if b <= a {
					continue
				}
				ca := max(0, min(a-vl.startRune, vl.runes))
				cb := max(0, min(b-vl.startRune, vl.runes))
				if cb <= ca {
					continue
				}
				lm := e.measureNodeText(n, vl.text)
				base := cr.X - n.scrollX + textAreaLineBaseOffset(cr.W, lm.Width, n.st.TextAlign)
				x1 := base + e.measureNodeText(n, runePrefix(vl.text, ca)).Width
				x2 := base + e.measureNodeText(n, runePrefix(vl.text, cb)).Width
				if x2 > x1 {
					top := cr.Y + float64(i)*lineH - n.scrollY
					s.Ops = append(s.Ops, Op{
						Kind:  OpRect,
						Rect:  Rect{X: x1, Y: top + 1, W: x2 - x1, H: lineH - 2},
						Color: accent,
					})
				}
			}
		}
	}
	for i := lo; hasVis && i <= hi; i++ {
		vl := vLines[i]
		if vl.text == "" {
			continue
		}
		lm := e.measureNodeText(n, vl.text)
		x := cr.X - n.scrollX + textAreaLineBaseOffset(cr.W, lm.Width, n.st.TextAlign)
		s.Ops = append(s.Ops, Op{
			Kind:       textOpKind(n.st.Monospace),
			X:          x,
			Y:          cr.Y + float64(i)*lineH - n.scrollY + m.Ascent,
			Text:       vl.text,
			FontSize:   n.st.FontSize,
			FontWeight: n.st.FontWeight,
			Color:      fg,
		})
	}
	if focused && n.marked == "" {
		offX, _, topInContent := e.textAreaCaretGeometry(n, vLines, float64(n.caret), lineH)
		x := cr.X - n.scrollX + offX
		top := cr.Y - n.scrollY + topInContent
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
	if n.isBare() && len(n.children) > 0 {
		return
	}
	cr := n.contentRect()
	const box = 18.0
	bx := cr.X
	by := cr.Y + (cr.H-box)/2
	boxRect := Rect{X: bx, Y: by, W: box, H: box}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	boxRadius := th.Metrics.RadiusSmall
	if n.hasStyleProp(stylePropRadius) {
		boxRadius = n.st.Radius
	}
	gap := th.Metrics.SpaceSM
	accent, checkmark, field, border := th.Accent, th.CheckMark, th.Field, th.Border
	if disabled {
		accent, checkmark = th.Track, th.Muted
	}
	if n.indeterminate {
		s.Ops = append(s.Ops,
			Op{Kind: OpRect, Rect: boxRect, Radius: boxRadius, Color: accent},
			Op{Kind: OpLine, X: bx + 4, Y: by + 9, X2: bx + 14, Y2: by + 9, Width: 2, Color: checkmark},
		)
	} else if n.checkedFlag {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: boxRect, Radius: boxRadius, Color: accent})
		// checkmark
		s.Ops = append(s.Ops,
			Op{Kind: OpLine, X: bx + 4, Y: by + 9.5, X2: bx + 8, Y2: by + 13.5, Width: 2, Color: checkmark},
			Op{Kind: OpLine, X: bx + 8, Y: by + 13.5, X2: bx + 14.5, Y2: by + 5.5, Width: 2, Color: checkmark},
		)
	} else {
		s.Ops = append(s.Ops,
			Op{Kind: OpRect, Rect: boxRect, Radius: boxRadius, Color: field},
			Op{Kind: OpStrokeRect, Rect: boxRect.Inset(0.5), Radius: math.Max(0, boxRadius-0.5), Width: 1, Color: border},
		)
	}
	if n.focused && !disabled {
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   Rect{X: bx - 2.5, Y: by - 2.5, W: box + 5, H: box + 5},
			Radius: boxRadius + 2.5,
			Color:  th.Focus,
			Width:  2,
		})
	}
	if n.text != "" {
		label := Rect{X: bx + box + gap, Y: cr.Y, W: cr.W - box - gap, H: cr.H}
		color := n.paintFg()
		if disabled {
			color = th.Muted
		}
		e.emitText(s, n, n.text, label, TextStart, color)
	}
}

func (e *Engine) paintSlider(n *Node, s *Scene) {
	if n.isBare() && len(n.children) > 0 {
		return
	}
	track, thumbR, fillR, ok := sliderGeometry(n)
	if !ok {
		return
	}
	th := n.resolvedTheme()
	fill, knob := th.Accent, th.Accent
	if n.effectiveDisabled() {
		fill, knob = th.Track, th.Border
	}
	s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: track, Radius: 2, Color: th.Track})
	if (n.dir != Vertical && fillR.W > 0) || (n.dir == Vertical && fillR.H > 0) {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: fillR, Radius: 2, Color: fill})
	}
	s.Ops = append(s.Ops, Op{
		Kind: OpRect, Rect: thumbR, Radius: thumbR.W / 2, Color: knob,
	})
	if n.focused && !n.effectiveDisabled() {
		s.Ops = append(s.Ops, Op{
			Kind:   OpStrokeRect,
			Rect:   thumbR.Inset(-3),
			Radius: (thumbR.W + 6) / 2,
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
