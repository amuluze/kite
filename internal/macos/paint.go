//go:build darwin && !ios

package macos

import (
	"math"

	"github.com/amuluze/kite/ui"
)

// PaintScene draws a UI display list into a CoreGraphics context whose user
// space is in points. The context belongs to an AppKit view with a bottom-left
// origin; the scene uses a top-left origin, so Y is flipped here.
func PaintScene(ctx uintptr, viewW, viewH float64, scene ui.Scene) {
	if ctx == 0 {
		return
	}
	withPool(func() {
		cgSaveGState(ctx)
		defer cgRestoreGState(ctx)
		cgSetLineCap(ctx, 1) // round
		for _, op := range scene.Ops {
			switch op.Kind {
			case ui.OpRect:
				cgSetRGBFillColor(ctx, op.Color.R, op.Color.G, op.Color.B, op.Color.A)
				r := toCGRect(op.Rect, viewH)
				if op.Radius > 0 && op.Rect.W > 0 && op.Rect.H > 0 {
					rad := math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2)
					path := cgPathCreateRounded(r, rad, rad, nil)
					if path != 0 {
						cgAddPath(ctx, path)
						cgFillPath(ctx)
						cgPathRelease(path)
						continue
					}
				}
				cgFillRect(ctx, r)
			case ui.OpStrokeRect:
				if op.Width <= 0 || op.Color.A <= 0 {
					continue
				}
				cgSetRGBStrokeColor(ctx, op.Color.R, op.Color.G, op.Color.B, op.Color.A)
				cgSetLineWidth(ctx, op.Width)
				r := toCGRect(op.Rect, viewH)
				rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
				path := cgPathCreateRounded(r, rad, rad, nil)
				if path != 0 {
					cgAddPath(ctx, path)
					cgStrokePath(ctx)
					cgPathRelease(path)
				}
			case ui.OpLine:
				if op.Width <= 0 || op.Color.A <= 0 {
					continue
				}
				cgSetRGBStrokeColor(ctx, op.Color.R, op.Color.G, op.Color.B, op.Color.A)
				cgSetLineWidth(ctx, op.Width)
				cgMoveToPoint(ctx, op.X, viewH-op.Y)
				cgAddLineToPoint(ctx, op.X2, viewH-op.Y2)
				cgStrokePath(ctx)
			case ui.OpText:
				if op.Text == "" || op.Color.A <= 0 {
					continue
				}
				line := lineFor(op.Text, op.FontSize, op.FontWeight, op.Color)
				if line == 0 {
					continue
				}
				cgSetTextPosition(ctx, op.X, viewH-op.Y)
				ctLineDraw(line, ctx)
			case ui.OpClip:
				cgSaveGState(ctx)
				cgClipToRect(ctx, toCGRect(op.Rect, viewH))
			case ui.OpUnclip:
				cgRestoreGState(ctx)
			}
		}
	})
}

func toCGRect(r ui.Rect, viewH float64) NSRect {
	return NSRect{
		Origin: NSPoint{X: r.X, Y: viewH - r.Y - r.H},
		Size:   NSSize{Width: r.W, Height: r.H},
	}
}
