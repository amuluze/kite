package ui

import (
	"fmt"
	"math"
)

type pickerPart uint8

const (
	pickerPartNone pickerPart = iota
	pickerPartSV
	pickerPartHue
	pickerPartAlpha
	pickerPartSwatches
)

type colorPickerGeom struct {
	sv       Rect
	hueBar   Rect
	alphaBar Rect
	preview  Rect
	hexArea  Rect
	swatches []Rect
	cols     int
	lastBotY float64
}

// ColorPicker returns an inline HSV color picker bound to value. It supports
// pointer dragging on a saturation/value square and a hue bar, optional alpha
// editing (.Alpha()), preset swatches (.Swatches()), and keyboard editing. All
// chrome colors come from theme tokens; only the pickable color ramps and swatch
// data use explicit colors.
func ColorPicker(value *Signal[Color]) *Node {
	n := newElement(kindColorPicker)
	n.pickerSig = value
	n.st.PaddingLeft, n.st.PaddingRight = 10, 10
	n.st.PaddingTop, n.st.PaddingBottom = 10, 10
	n.st.Radius = 8
	n.st.FontSize = 12
	n.st.BorderWidth = 1
	n.applyTheme(n.resolvedTheme())
	n.pickerPart = pickerPartNone
	n.pickerSwatchFocus = 0
	if value != nil {
		n.syncPickerFromColor(value.Peek())
		Bind(value.Get, func(c Color) {
			if !n.syncingPicker {
				n.syncPickerFromColor(c)
				n.paintChanged()
			}
		})
	} else {
		n.pickerH, n.pickerS, n.pickerV, n.pickerA = 210, 0.8, 1, 1
	}
	return n
}

// Alpha enables an alpha bar and 8-digit #RRGGBBAA preview text on a
// ColorPicker. Without Alpha, user edits write opaque colors (A == 1).
func (n *Node) Alpha(on ...bool) *Node {
	if n == nil || n.kind != kindColorPicker {
		return n
	}
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	if n.pickerAlpha != v {
		n.pickerAlpha = v
		if !v && n.pickerPart == pickerPartAlpha {
			n.pickerPart = pickerPartHue
		}
		if n.engine != nil {
			n.engine.layoutNodeChanged(n, true)
		} else {
			n.paintChanged()
		}
	}
	return n
}

// Swatches sets preset color swatches drawn below the hex readout of a
// ColorPicker. Passing no colors (or an empty slice) removes the swatch grid.
// Swatches is reactive-friendly via Node.Update: re-calling it updates the
// node in place without rebuilding the view.
func (n *Node) Swatches(colors ...Color) *Node {
	if n == nil || n.kind != kindColorPicker {
		return n
	}
	cp := append([]Color(nil), colors...)
	if equalColorSlices(n.pickerSwatches, cp) {
		return n
	}
	n.pickerSwatches = cp
	if n.pickerSwatchFocus >= len(cp) {
		n.pickerSwatchFocus = 0
	}
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, true)
	} else {
		n.paintChanged()
	}
	return n
}

func equalColorSlices(a, b []Color) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func normalizePickerHue(h float64) float64 {
	if math.IsNaN(h) || math.IsInf(h, 0) {
		return 0
	}
	return clamp(h, 0, 360)
}

func hsvToRGB(h, s, v float64) (r, g, b float64) {
	h = normalizePickerHue(h)
	s = clamp(s, 0, 1)
	v = clamp(v, 0, 1)
	if s == 0 {
		return v, v, v
	}
	c := v * s
	hp := h / 60
	x := c * (1 - math.Abs(math.Mod(hp, 2)-1))
	m := v - c
	var r1, g1, b1 float64
	switch int(hp) % 6 {
	case 0:
		r1, g1, b1 = c, x, 0
	case 1:
		r1, g1, b1 = x, c, 0
	case 2:
		r1, g1, b1 = 0, c, x
	case 3:
		r1, g1, b1 = 0, x, c
	case 4:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}
	return r1 + m, g1 + m, b1 + m
}

func rgbToHSV(r, g, b float64) (h, s, v float64) {
	r, g, b = clamp(r, 0, 1), clamp(g, 0, 1), clamp(b, 0, 1)
	maxC := math.Max(r, math.Max(g, b))
	minC := math.Min(r, math.Min(g, b))
	v = maxC
	d := maxC - minC
	if maxC == 0 {
		return 0, 0, 0
	}
	s = d / maxC
	if d == 0 {
		return 0, 0, v
	}
	switch maxC {
	case r:
		h = 60 * math.Mod((g-b)/d, 6)
	case g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	return h, s, v
}

func pickerPureColor(h float64) Color {
	r, g, b := hsvToRGB(h, 1, 1)
	return Color{R: r, G: g, B: b, A: 1}
}

func (n *Node) currentPickerColor() Color {
	r, g, b := hsvToRGB(n.pickerH, n.pickerS, n.pickerV)
	a := n.pickerA
	if !n.pickerAlpha {
		a = 1
	}
	return Color{R: r, G: g, B: b, A: clamp(a, 0, 1)}
}

func (n *Node) syncPickerFromColor(c Color) {
	h, s, v := rgbToHSV(c.R, c.G, c.B)
	a := c.A
	if !n.pickerAlpha && a <= 0 {
		a = 1
	}
	n.pickerH, n.pickerS, n.pickerV, n.pickerA = h, s, v, clamp(a, 0, 1)
}

func (n *Node) pickerParts() []pickerPart {
	if n == nil {
		return nil
	}
	parts := []pickerPart{pickerPartSV, pickerPartHue}
	if n.pickerAlpha {
		parts = append(parts, pickerPartAlpha)
	}
	if len(n.pickerSwatches) > 0 {
		parts = append(parts, pickerPartSwatches)
	}
	return parts
}

func (n *Node) resolvedPickerPart() pickerPart {
	parts := n.pickerParts()
	for _, p := range parts {
		if p == n.pickerPart {
			return p
		}
	}
	if len(parts) > 0 {
		return parts[0]
	}
	return pickerPartNone
}

func colorPickerGeometry(n *Node, cr Rect) colorPickerGeom {
	var g colorPickerGeom
	w := cr.W
	if w <= 0 {
		g.lastBotY = cr.Y
		return g
	}
	svH := clamp(w*0.82, 56, 220)
	g.sv = Rect{X: cr.X, Y: cr.Y, W: w, H: svH}
	y := g.sv.Y + svH + 8
	g.hueBar = Rect{X: cr.X, Y: y, W: w, H: 14}
	y += 22
	if n.pickerAlpha {
		g.alphaBar = Rect{X: cr.X, Y: y, W: w, H: 14}
		y += 22
	}
	g.preview = Rect{X: cr.X, Y: y, W: 30, H: 20}
	g.hexArea = Rect{X: cr.X + 38, Y: y, W: max(0, w-38), H: 20}
	y += 20
	g.lastBotY = y

	if len(n.pickerSwatches) > 0 {
		y += 8
		const sw, gap = 16.0, 6.0
		g.cols = max(1, int(math.Floor((w+gap)/(sw+gap))))
		g.swatches = make([]Rect, len(n.pickerSwatches))
		for i := range n.pickerSwatches {
			col, row := i%g.cols, i/g.cols
			r := Rect{X: cr.X + float64(col)*(sw+gap), Y: y + float64(row)*(sw+gap), W: sw, H: sw}
			g.swatches[i] = r
			if bottom := r.Y + r.H; bottom > g.lastBotY {
				g.lastBotY = bottom
			}
		}
	}
	return g
}

func (n *Node) pickerNaturalContentHeight(contentW float64) float64 {
	cw := max(120, contentW)
	g := colorPickerGeometry(n, Rect{X: 0, Y: 0, W: cw, H: 10000})
	return g.lastBotY
}

func colorHexString(c Color, includeAlpha bool) string {
	b := func(v float64) int { return int(math.Round(clamp(v, 0, 1) * 255)) }
	if includeAlpha {
		return fmt.Sprintf("#%02X%02X%02X%02X", b(c.R), b(c.G), b(c.B), b(c.A))
	}
	return fmt.Sprintf("#%02X%02X%02X", b(c.R), b(c.G), b(c.B))
}

func mixColor(a, b Color, t float64) Color {
	t = clamp(t, 0, 1)
	return Color{
		R: a.R*(1-t) + b.R*t,
		G: a.G*(1-t) + b.G*t,
		B: a.B*(1-t) + b.B*t,
		A: a.A*(1-t) + b.A*t,
	}
}

func (n *Node) commitPickerColor(c Color) {
	if n.pickerSig != nil {
		n.syncingPicker = true
		n.pickerSig.Set(c)
		n.syncingPicker = false
	}
	n.paintChanged()
}

func (e *Engine) applyPickerHSVA(n *Node, h, s, v, a float64) {
	h = normalizePickerHue(h)
	s, v = clamp(s, 0, 1), clamp(v, 0, 1)
	if !n.pickerAlpha {
		a = 1
	} else {
		a = clamp(a, 0, 1)
	}
	r, g, b := hsvToRGB(h, s, v)
	n.pickerH, n.pickerS, n.pickerV, n.pickerA = h, s, v, a
	n.commitPickerColor(Color{R: r, G: g, B: b, A: a})
}

func (e *Engine) applyPickerSwatch(n *Node, idx int) {
	if idx < 0 || idx >= len(n.pickerSwatches) || n.effectiveDisabled() {
		return
	}
	c := n.pickerSwatches[idx]
	n.pickerSwatchFocus = idx
	n.pickerPart = pickerPartSwatches
	n.syncPickerFromColor(c)
	if !n.pickerAlpha {
		c.A = 1
	}
	n.commitPickerColor(c)
}

func (n *Node) bestSwatchIndex() int {
	if len(n.pickerSwatches) == 0 {
		return 0
	}
	cur := n.currentPickerColor()
	best, bestDist := 0, math.MaxFloat64
	for i, c := range n.pickerSwatches {
		d := math.Abs(c.R-cur.R) + math.Abs(c.G-cur.G) + math.Abs(c.B-cur.B) + math.Abs(c.A-cur.A)
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

func (e *Engine) pickerDragToPoint(n *Node, part pickerPart, x, y float64) {
	if n == nil || n.effectiveDisabled() {
		return
	}
	x, y = e.viewPointToLocal(n, x, y)
	g := colorPickerGeometry(n, n.contentRect())
	switch part {
	case pickerPartSV:
		if g.sv.W <= 0 || g.sv.H <= 0 {
			return
		}
		s := clamp((x-g.sv.X)/g.sv.W, 0, 1)
		v := clamp(1-(y-g.sv.Y)/g.sv.H, 0, 1)
		e.applyPickerHSVA(n, n.pickerH, s, v, n.pickerA)
	case pickerPartHue:
		if g.hueBar.W <= 0 {
			return
		}
		h := clamp((x-g.hueBar.X)/g.hueBar.W, 0, 1) * 360
		e.applyPickerHSVA(n, h, n.pickerS, n.pickerV, n.pickerA)
	case pickerPartAlpha:
		if !n.pickerAlpha || g.alphaBar.W <= 0 {
			return
		}
		a := clamp((x-g.alphaBar.X)/g.alphaBar.W, 0, 1)
		e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV, a)
	}
}

func (e *Engine) pickerPointerDown(n *Node, x, y float64) {
	if n == nil || n.detached || n.effectiveDisabled() {
		return
	}
	x, y = e.viewPointToLocal(n, x, y)
	e.setFocused(n)
	g := colorPickerGeometry(n, n.contentRect())
	switch {
	case g.sv.Contains(x, y):
		n.pickerPart = pickerPartSV
		e.dragPicker = n
		e.pickerDragToPoint(n, pickerPartSV, x, y)
	case g.hueBar.Contains(x, y):
		n.pickerPart = pickerPartHue
		e.dragPicker = n
		e.pickerDragToPoint(n, pickerPartHue, x, y)
	case n.pickerAlpha && g.alphaBar.W > 0 && g.alphaBar.Contains(x, y):
		n.pickerPart = pickerPartAlpha
		e.dragPicker = n
		e.pickerDragToPoint(n, pickerPartAlpha, x, y)
	default:
		for i, r := range g.swatches {
			if r.Contains(x, y) {
				e.applyPickerSwatch(n, i)
				e.invalidateNow()
				return
			}
		}
		if n.pickerPart == pickerPartNone {
			n.pickerPart = pickerPartSV
		}
	}
	e.invalidateNow()
}

func (e *Engine) pickerSwatchMove(n *Node, delta int) {
	count := len(n.pickerSwatches)
	if count == 0 {
		return
	}
	n.pickerSwatchFocus = int(clamp(float64(n.pickerSwatchFocus+delta), 0, float64(count-1)))
	e.applyPickerSwatch(n, n.pickerSwatchFocus)
}

func (e *Engine) handleColorPickerKey(n *Node, ev KeyEvent) bool {
	if n == nil || n.kind != kindColorPicker || n.effectiveDisabled() {
		return false
	}
	parts := n.pickerParts()
	part := n.resolvedPickerPart()
	if ev.Key == "Tab" {
		idx := 0
		for i, p := range parts {
			if p == part {
				idx = i
				break
			}
		}
		delta := 1
		if ev.Mods&ModShift != 0 {
			delta = -1
		}
		next := idx + delta
		if next < 0 || next >= len(parts) {
			e.moveFocus(delta)
			return true
		}
		n.pickerPart = parts[next]
		if parts[next] == pickerPartSwatches {
			n.pickerSwatchFocus = n.bestSwatchIndex()
		}
		e.invalidateNow()
		return true
	}

	switch part {
	case pickerPartSV:
		step := 0.01
		if ev.Mods&ModShift != 0 {
			step = 0.1
		}
		switch ev.Key {
		case "Left":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS-step, n.pickerV, n.pickerA)
			return true
		case "Right":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS+step, n.pickerV, n.pickerA)
			return true
		case "Down":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV-step, n.pickerA)
			return true
		case "Up":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV+step, n.pickerA)
			return true
		case "Home":
			e.applyPickerHSVA(n, n.pickerH, 0, 1, n.pickerA)
			return true
		case "End":
			e.applyPickerHSVA(n, n.pickerH, 1, 0, n.pickerA)
			return true
		}
	case pickerPartHue:
		step := 2.0
		if ev.Mods&ModShift != 0 {
			step = 10
		}
		switch ev.Key {
		case "Left", "Down":
			e.applyPickerHSVA(n, n.pickerH-step, n.pickerS, n.pickerV, n.pickerA)
			return true
		case "Right", "Up":
			e.applyPickerHSVA(n, n.pickerH+step, n.pickerS, n.pickerV, n.pickerA)
			return true
		case "Home":
			e.applyPickerHSVA(n, 0, n.pickerS, n.pickerV, n.pickerA)
			return true
		case "End":
			e.applyPickerHSVA(n, 360, n.pickerS, n.pickerV, n.pickerA)
			return true
		}
	case pickerPartAlpha:
		step := 0.01
		if ev.Mods&ModShift != 0 {
			step = 0.1
		}
		switch ev.Key {
		case "Left", "Down":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV, n.pickerA-step)
			return true
		case "Right", "Up":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV, n.pickerA+step)
			return true
		case "Home":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV, 0)
			return true
		case "End":
			e.applyPickerHSVA(n, n.pickerH, n.pickerS, n.pickerV, 1)
			return true
		}
	case pickerPartSwatches:
		g := colorPickerGeometry(n, n.contentRect())
		cols := max(1, g.cols)
		switch ev.Key {
		case "Left":
			e.pickerSwatchMove(n, -1)
			return true
		case "Right":
			e.pickerSwatchMove(n, 1)
			return true
		case "Up":
			e.pickerSwatchMove(n, -cols)
			return true
		case "Down":
			e.pickerSwatchMove(n, cols)
			return true
		case "Home":
			e.pickerSwatchMove(n, -len(n.pickerSwatches))
			return true
		case "End":
			e.pickerSwatchMove(n, len(n.pickerSwatches))
			return true
		case "Enter":
			if !ev.Repeat {
				e.applyPickerSwatch(n, n.pickerSwatchFocus)
			}
			return true
		case " ":
			if !ev.Repeat {
				e.applyPickerSwatch(n, n.pickerSwatchFocus)
			}
			return true
		case "":
			if ev.Text == " " && !ev.Repeat {
				e.applyPickerSwatch(n, n.pickerSwatchFocus)
			}
			return ev.Text == " "
		}
	}
	return false
}

func (e *Engine) paintColorPicker(n *Node, s *Scene) {
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	th := n.resolvedTheme()
	disabled := n.effectiveDisabled()
	g := colorPickerGeometry(n, cr)
	fg := n.st.Foreground
	if disabled {
		fg = th.Muted
	}

	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: cr})
	defer func() {
		s.Ops = append(s.Ops, Op{Kind: OpUnclip})
	}()

	drawSwatchChip := func(r Rect, c Color) {
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: r, Color: th.Field})
		if c.A < 1 {
			const sq = 5.0
			cols := int(math.Ceil(r.W / sq))
			rows := int(math.Ceil(r.H / sq))
			for row := 0; row < rows; row++ {
				for col := 0; col < cols; col++ {
					if (row+col)%2 == 0 {
						continue
					}
					crCell := Rect{
						X: r.X + float64(col)*sq,
						Y: r.Y + float64(row)*sq,
						W: min(sq, r.X+r.W-(r.X+float64(col)*sq)),
						H: min(sq, r.Y+r.H-(r.Y+float64(row)*sq)),
					}
					s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: crCell, Color: th.SurfaceAlt})
				}
			}
		}
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: r, Color: c})
		s.Ops = append(s.Ops, Op{Kind: OpStrokeRect, Rect: r.Inset(0.5), Color: th.Border, Width: 1})
	}

	// 1. Saturation/value field (solid color cells with integer-snapped abutting edges,
	// so adjacent fills share exact integer coordinates and never leave AA seams).
	const svCols, svRows = 40, 24
	for row := 0; row < svRows; row++ {
		y0 := math.Floor(float64(row) * g.sv.H / svRows)
		y1 := math.Floor(float64(row+1) * g.sv.H / svRows)
		val := 1 - (float64(row)+0.5)/svRows
		for col := 0; col < svCols; col++ {
			x0 := math.Floor(float64(col) * g.sv.W / svCols)
			x1 := math.Floor(float64(col+1) * g.sv.W / svCols)
			sat := (float64(col) + 0.5) / svCols
			r, gch, b := hsvToRGB(n.pickerH, sat, val)
			c := Color{R: r, G: gch, B: b, A: 1}
			if disabled {
				c = mixColor(c, th.Surface, 0.65)
			}
			rect := Rect{
				X: g.sv.X + x0,
				Y: g.sv.Y + y0,
				W: x1 - x0,
				H: y1 - y0,
			}
			s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: rect, Color: c})
		}
	}
	cur := n.currentPickerColor()
	svBorder := th.Border
	if n.focused && partActive(n, pickerPartSV) {
		svBorder = th.Focus
	}
	s.Ops = append(s.Ops, Op{Kind: OpStrokeRect, Rect: g.sv, Color: svBorder, Width: 1.5})

	// SV handle: dark outer halo, white ring, inner fill for contrast on any color.
	hx := g.sv.X + n.pickerS*g.sv.W
	hy := g.sv.Y + (1-n.pickerV)*g.sv.H
	for _, ring := range []struct {
		size  float64
		color Color
	}{{16, Color{R: 0, G: 0, B: 0, A: 0.75}}, {13, Color{R: 1, G: 1, B: 1, A: 1}}, {9, Color{R: cur.R, G: cur.G, B: cur.B, A: 1}}} {
		r := Rect{X: hx - ring.size/2, Y: hy - ring.size/2, W: ring.size, H: ring.size}
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: r, Radius: ring.size / 2, Color: ring.color})
	}

	// 2. Hue bar (solid hue strips with integer-snapped abutting edges).
	const hueStrips = 64
	for i := 0; i < hueStrips; i++ {
		h := (float64(i) + 0.5) / hueStrips * 360
		c := pickerPureColor(h)
		if disabled {
			c = mixColor(c, th.Surface, 0.65)
		}
		x0 := math.Floor(float64(i) * g.hueBar.W / hueStrips)
		x1 := math.Floor(float64(i+1) * g.hueBar.W / hueStrips)
		s.Ops = append(s.Ops, Op{
			Kind:  OpRect,
			Rect:  Rect{X: g.hueBar.X + x0, Y: g.hueBar.Y, W: x1 - x0, H: g.hueBar.H},
			Color: c,
		})
	}
	drawBarFocus := func(r Rect, active bool) {
		bc := th.Border
		if n.focused && active {
			bc = th.Focus
		}
		s.Ops = append(s.Ops, Op{Kind: OpStrokeRect, Rect: r, Color: bc, Width: 1})
	}
	drawBarKnob := func(rail Rect, frac float64) {
		frac = clamp(frac, 0, 1)
		kx := rail.X + frac*rail.W
		kr := Rect{X: kx - 4, Y: rail.Y - 2, W: 8, H: rail.H + 4}
		knobColor := th.Field
		if disabled {
			knobColor = th.SurfaceAlt
		}
		s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: kr, Radius: 3, Color: knobColor})
		s.Ops = append(s.Ops, Op{Kind: OpStrokeRect, Rect: kr, Radius: 3, Color: th.Text, Width: 1.2})
	}
	drawBarFocus(g.hueBar, partActive(n, pickerPartHue))
	drawBarKnob(g.hueBar, n.pickerH/360)

	// 3. Optional Alpha bar (checkerboard + alpha ramp).
	if n.pickerAlpha {
		drawChecker := func(r Rect) {
			s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: r, Color: th.Field})
			const sq = 7.0
			cols := int(math.Ceil(r.W / sq))
			rows := max(1, int(math.Ceil(r.H/sq)))
			for row := 0; row < rows; row++ {
				for col := 0; col < cols; col++ {
					if (row+col)%2 == 1 {
						continue
					}
					x0 := r.X + float64(col)*sq
					y0 := r.Y + float64(row)*sq
					cell := Rect{X: x0, Y: y0, W: min(sq, r.X+r.W-x0), H: min(sq, r.Y+r.H-y0)}
					s.Ops = append(s.Ops, Op{Kind: OpRect, Rect: cell, Color: th.SurfaceAlt})
				}
			}
		}
		drawChecker(g.alphaBar)
		const alphaStrips = 32
		for i := 0; i < alphaStrips; i++ {
			a := float64(i) / float64(alphaStrips-1)
			c := Color{R: cur.R, G: cur.G, B: cur.B, A: a}
			x0 := math.Floor(float64(i) * g.alphaBar.W / alphaStrips)
			x1 := math.Floor(float64(i+1) * g.alphaBar.W / alphaStrips)
			s.Ops = append(s.Ops, Op{
				Kind:  OpRect,
				Rect:  Rect{X: g.alphaBar.X + x0, Y: g.alphaBar.Y, W: x1 - x0, H: g.alphaBar.H},
				Color: c,
			})
		}
		drawBarFocus(g.alphaBar, partActive(n, pickerPartAlpha))
		drawBarKnob(g.alphaBar, n.pickerA)
	}

	// 4. Current color preview chip + hex string.
	drawSwatchChip(g.preview, cur)
	s.Ops = append(s.Ops, Op{Kind: OpClip, Rect: g.hexArea})
	e.emitText(s, n, colorHexString(cur, n.pickerAlpha), g.hexArea, TextStart, fg)
	s.Ops = append(s.Ops, Op{Kind: OpUnclip})

	// 5. Preset swatches.
	for i, r := range g.swatches {
		drawSwatchChip(r, n.pickerSwatches[i])
		if n.focused && partActive(n, pickerPartSwatches) && i == n.pickerSwatchFocus {
			s.Ops = append(s.Ops, Op{
				Kind:   OpStrokeRect,
				Rect:   Rect{X: r.X - 2.5, Y: r.Y - 2.5, W: r.W + 5, H: r.H + 5},
				Radius: 4,
				Color:  th.Focus,
				Width:  1.5,
			})
		}
	}
}

func partActive(n *Node, p pickerPart) bool {
	return n.resolvedPickerPart() == p
}
