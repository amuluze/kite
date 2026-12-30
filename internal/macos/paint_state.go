//go:build darwin && !ios

package macos

import "github.com/amuluze/kite/ui"

// paintState mirrors CoreGraphics graphics-state attributes whose setters are
// expensive purego reflect.MakeFunc calls. Every SaveGState/RestoreGState and
// transparency-layer push/pop goes through save/restore/layerPop so the mirror
// stays bit-for-bit in sync with the real context stack.
type paintStateValues struct {
	fillValid, strokeValid                     bool
	lineWidthValid, charSpacingValid           bool
	textModeValid, lineCapValid, lineJoinValid bool
	fill, stroke                               ui.Color
	lineWidth, charSpacing                     float64
	textMode, lineCap, lineJoin                int32
}

type paintState struct {
	v     paintStateValues
	stack []paintStateValues

	// Counters of actual native setter invocations (for diagnostics and tests).
	fillCalls, strokeCalls, widthCalls int
}

func (ps *paintState) save(ctx uintptr) {
	ps.stack = append(ps.stack, ps.v)
	cgSaveGState(ctx)
}

func (ps *paintState) restore(ctx uintptr) {
	cgRestoreGState(ctx)
	if n := len(ps.stack); n > 0 {
		ps.v = ps.stack[n-1]
		ps.stack = ps.stack[:n-1]
	} else {
		ps.v = paintStateValues{}
	}
}

func (ps *paintState) layerPop(ctx uintptr) {
	cgEndTransparencyLayer(ctx)
	ps.restore(ctx)
}

func (ps *paintState) setFill(ctx uintptr, c ui.Color) {
	if !ps.v.fillValid || ps.v.fill != c {
		cgSetRGBFillColor(ctx, c.R, c.G, c.B, c.A)
		ps.v.fill, ps.v.fillValid = c, true
		ps.fillCalls++
	}
}

func (ps *paintState) setStroke(ctx uintptr, c ui.Color) {
	if !ps.v.strokeValid || ps.v.stroke != c {
		cgSetRGBStrokeColor(ctx, c.R, c.G, c.B, c.A)
		ps.v.stroke, ps.v.strokeValid = c, true
		ps.strokeCalls++
	}
}

func (ps *paintState) setLineWidth(ctx uintptr, w float64) {
	if !ps.v.lineWidthValid || ps.v.lineWidth != w {
		cgSetLineWidth(ctx, w)
		ps.v.lineWidth, ps.v.lineWidthValid = w, true
		ps.widthCalls++
	}
}

func (ps *paintState) setCharSpacing(ctx uintptr, s float64) {
	if !ps.v.charSpacingValid || ps.v.charSpacing != s {
		cgSetCharacterSpacing(ctx, s)
		ps.v.charSpacing, ps.v.charSpacingValid = s, true
	}
}

func (ps *paintState) setTextMode(ctx uintptr, mode int32) {
	if !ps.v.textModeValid || ps.v.textMode != mode {
		cgSetTextDrawingMode(ctx, mode)
		ps.v.textMode, ps.v.textModeValid = mode, true
	}
}

func (ps *paintState) setLineCap(ctx uintptr, cap int32) {
	if !ps.v.lineCapValid || ps.v.lineCap != cap {
		cgSetLineCap(ctx, cap)
		ps.v.lineCap, ps.v.lineCapValid = cap, true
	}
}

func (ps *paintState) setLineJoin(ctx uintptr, join int32) {
	if !ps.v.lineJoinValid || ps.v.lineJoin != join {
		cgSetLineJoin(ctx, join)
		ps.v.lineJoin, ps.v.lineJoinValid = join, true
	}
}
